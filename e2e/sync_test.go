package e2e

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// upstreamClone returns a second clone used to publish commits as if another
// person had pushed them.
func (r *repo) upstreamClone() string {
	r.t.Helper()
	path := filepath.Join(filepath.Dir(r.Root), "upstream")
	r.runIn(filepath.Dir(r.Root), "", "git", "clone", "-q", r.Origin, path)
	return path
}

func (r *repo) pushRemoteCommit(clone, message string) {
	r.t.Helper()
	r.runIn(clone, "", "git", "commit", "-q", "--allow-empty", "-m", message)
	res := r.runIn(clone, "", "git", "push", "-q", "origin", "main")
	if res.Code != 0 {
		r.t.Fatalf("pushing to origin failed: %s%s", res.Stdout, res.Stderr)
	}
}

func TestSyncFastForwardsTrunk(t *testing.T) {
	r := newRepoWithRemote(t)
	buildStack(r, "api", "service")
	clone := r.upstreamClone()
	r.pushRemoteCommit(clone, "remote one")
	r.pushRemoteCommit(clone, "remote two")

	out := r.stk("--no-interactive", "sync", "--no-cleanup")
	requireContains(t, out, "Fetching origin")
	requireContains(t, out, "main fast-forwarded by 2 commit(s)")
	requireEqual(t, r.sha("main"), r.sha("origin/main"), "trunk matches the remote")

	// The stack was rebased onto the new trunk.
	requireContains(t, strings.Join(r.log("api"), "\n"), "remote two")
	requireEqual(t, r.log("service")[1], "api", "service still sits on api")
	requireEqual(t, r.baseOf("api"), r.sha("main"), "api base is the new trunk tip")
}

func TestSyncStopsOnDivergedTrunk(t *testing.T) {
	r := newRepoWithRemote(t)
	buildStack(r, "api")
	clone := r.upstreamClone()
	r.pushRemoteCommit(clone, "remote work")

	// Add a local-only commit to trunk so the two have diverged.
	r.git("checkout", "-q", "main")
	r.git("commit", "-q", "--allow-empty", "-m", "local only")
	localTip := r.sha("main")

	out := r.stkFail("--no-interactive", "sync")
	requireContains(t, out, "has diverged from origin/main")
	requireContains(t, out, "will not overwrite")
	requireEqual(t, r.sha("main"), localTip, "diverged trunk left untouched")
}

func TestSyncDetectsMergedBranches(t *testing.T) {
	r := newRepoWithRemote(t)
	r.stk("create", "merged")
	r.commit("m.txt", "m\n", "merged work")
	r.git("push", "-q", "origin", "merged:main")
	r.stk("checkout", "main")

	out := r.stk("--no-interactive", "sync", "--no-restack")
	requireContains(t, out, "The following branches add nothing to main:")
	requireContains(t, out, "merged")
	requireContains(t, out, "re-run with --cleanup")
	if !r.branchExists("merged") {
		t.Fatal("non-interactive sync deleted a branch without --cleanup")
	}
}

func TestSyncCleanupPromptDeclined(t *testing.T) {
	r := newRepoWithRemote(t)
	r.stk("create", "merged")
	r.commit("m.txt", "m\n", "merged work")
	r.git("push", "-q", "origin", "merged:main")
	r.stk("checkout", "main")

	res := r.stkAt(r.Root, "n\n", "--interactive", "sync", "--no-restack")
	requireEqual(t, res.Code, 0, "exit code")
	requireContains(t, res.All(), "Remove these 1 local branches?")
	requireContains(t, res.All(), "Leaving them in place.")
	if !r.branchExists("merged") {
		t.Fatal("branch deleted after declining cleanup")
	}
}

func TestSyncCleanupPromptAccepted(t *testing.T) {
	r := newRepoWithRemote(t)
	r.stk("create", "merged")
	r.commit("m.txt", "m\n", "merged work")
	r.git("push", "-q", "origin", "merged:main")
	r.stk("checkout", "main")

	res := r.stkAt(r.Root, "y\n", "--interactive", "sync", "--no-restack")
	requireEqual(t, res.Code, 0, "exit code")
	requireContains(t, res.All(), "Removed merged")
	if r.branchExists("merged") {
		t.Fatal("branch survived accepted cleanup")
	}
	if r.tracked("merged") {
		t.Fatal("metadata survived cleanup")
	}
	if strings.Contains(r.git("for-each-ref", "refs/stk/base"), "merged") {
		t.Fatal("base ref survived cleanup")
	}
}

func TestSyncNoCleanupSkipsDetection(t *testing.T) {
	r := newRepoWithRemote(t)
	r.stk("create", "merged")
	r.commit("m.txt", "m\n", "merged work")
	r.git("push", "-q", "origin", "merged:main")
	r.stk("checkout", "main")

	out := r.stk("--no-interactive", "sync", "--no-cleanup", "--no-restack")
	requireNotContains(t, out, "fully contained")
	if !r.branchExists("merged") {
		t.Fatal("--no-cleanup deleted a branch")
	}
}

func TestSyncPrunesMergedBranchAndReparentsDescendant(t *testing.T) {
	r := newRepoWithRemote(t)
	r.stk("create", "a")
	r.commit("a.txt", "a\n", "a")
	r.stk("create", "b")
	r.commit("b.txt", "b\n", "b")
	// a lands on trunk; b does not.
	r.git("push", "-q", "origin", "a:main")
	r.stk("checkout", "b")

	out := r.stk("--no-interactive", "sync", "--cleanup")
	requireContains(t, out, "Reparented b onto main")
	requireContains(t, out, "Removed a")
	if r.branchExists("a") {
		t.Fatal("merged branch survived cleanup")
	}
	requireEqual(t, r.parentOf("b"), "main", "descendant reparented onto trunk")
	requireEqual(t, r.baseOf("b"), r.sha("main"), "descendant base updated by the restack")
	requireEqual(t, r.log("b")[0], "b", "b keeps its own commit")
	requireEqual(t, r.log("b")[1], "a", "b now sits directly on trunk")
}

func TestSyncRestacksEveryStack(t *testing.T) {
	r := newRepoWithRemote(t)
	// Two independent stacks off trunk.
	r.stk("create", "one/api")
	r.commit("one-api.txt", "1\n", "one api")
	r.stk("create", "one/ui")
	r.commit("one-ui.txt", "1\n", "one ui")
	r.stk("checkout", "main")
	r.stk("create", "two/api")
	r.commit("two-api.txt", "2\n", "two api")
	r.stk("create", "two/ui")
	r.commit("two-ui.txt", "2\n", "two ui")
	r.stk("checkout", "main")

	clone := r.upstreamClone()
	r.pushRemoteCommit(clone, "remote work")

	out := r.stk("--no-interactive", "sync", "--no-cleanup")
	for _, name := range []string{"one/api", "one/ui", "two/api", "two/ui"} {
		requireContains(t, out, name)
	}
	for _, name := range []string{"one/api", "two/api"} {
		requireContains(t, strings.Join(r.log(name), "\n"), "remote work")
	}
	requireEqual(t, r.log("one/ui")[1], "one api", "one/ui still on one/api")
	requireEqual(t, r.log("two/ui")[1], "two api", "two/ui still on two/api")
}

// twoStacksBehindTrunk builds stacks one and two side by side, then publishes
// a commit to the remote trunk that neither has, leaving two checked out.
func twoStacksBehindTrunk(r *repo) {
	r.stk("create", "one")
	r.commit("one.txt", "1\n", "one")
	r.stk("checkout", "main")
	r.stk("create", "two")
	r.commit("two.txt", "2\n", "two")

	clone := r.upstreamClone()
	r.pushRemoteCommit(clone, "remote work")
}

func TestSyncRestacksOnlyTheCurrentStack(t *testing.T) {
	r := newRepoWithRemote(t)
	twoStacksBehindTrunk(r)
	oneTip := r.sha("one")

	out := r.stk("--no-interactive", "sync", "--no-cleanup")

	requireEqual(t, r.sha("main"), r.sha("origin/main"), "trunk still pulled")
	requireEqual(t, r.sha("one"), oneTip, "the other stack was left alone")
	requireContains(t, strings.Join(r.log("two"), "\n"), "remote work")
	requireContains(t, out, "Restacking the stack containing two")
	requireContains(t, out, "Other stacks are out of date and were left alone: one")
	requireContains(t, out, "stk sync --all")
}

func TestSyncStackStillLimitsRestackToTheCurrentStack(t *testing.T) {
	r := newRepoWithRemote(t)
	twoStacksBehindTrunk(r)
	oneTip := r.sha("one")

	r.stk("--no-interactive", "sync", "--stack", "--no-cleanup")

	requireEqual(t, r.sha("one"), oneTip, "the other stack was left alone")
	requireContains(t, strings.Join(r.log("two"), "\n"), "remote work")
}

func TestSyncAllRestacksEveryStack(t *testing.T) {
	r := newRepoWithRemote(t)
	twoStacksBehindTrunk(r)

	out := r.stk("--no-interactive", "sync", "--all", "--no-cleanup")

	requireContains(t, strings.Join(r.log("one"), "\n"), "remote work")
	requireContains(t, strings.Join(r.log("two"), "\n"), "remote work")
	requireNotContains(t, out, "left alone")
	requireEqual(t, r.currentBranch(), "two", "still on the original branch")
}

func TestSyncFromTrunkRestacksEveryStack(t *testing.T) {
	r := newRepoWithRemote(t)
	twoStacksBehindTrunk(r)
	r.stk("checkout", "main")

	r.stk("--no-interactive", "sync", "--no-cleanup")

	requireContains(t, strings.Join(r.log("one"), "\n"), "remote work")
	requireContains(t, strings.Join(r.log("two"), "\n"), "remote work")
}

func TestSyncRejectsAllWithStack(t *testing.T) {
	r := newRepoWithRemote(t)
	buildStack(r, "api")
	requireContains(t, r.stkFail("sync", "--all", "--stack"), "not both")
}

func TestCheckoutOfAStaleStackSaysToRestack(t *testing.T) {
	r := newRepoWithRemote(t)
	twoStacksBehindTrunk(r)
	r.stk("--no-interactive", "sync", "--no-cleanup")
	oneTip := r.sha("one")

	out := r.stkAt(r.Root, "", "--no-interactive", "checkout", "one").All()
	requireContains(t, out, "The stack containing one is out of date.")
	requireContains(t, out, "Run stk restack")
	requireEqual(t, r.sha("one"), oneTip, "nothing restacked without asking")
	requireEqual(t, r.currentBranch(), "one", "switched")
}

func TestCheckoutOfAStaleStackOffersARestack(t *testing.T) {
	r := newRepoWithRemote(t)
	twoStacksBehindTrunk(r)
	r.stk("--no-interactive", "sync", "--no-cleanup")

	res := r.stkAt(r.Root, "y\n", "--interactive", "checkout", "one")
	requireEqual(t, res.Code, 0, "exit code")
	requireContains(t, res.All(), "Restack it now?")
	requireContains(t, strings.Join(r.log("one"), "\n"), "remote work")
	requireEqual(t, r.baseOf("one"), r.sha("main"), "one sits on the new trunk")
	requireEqual(t, r.currentBranch(), "one", "still on the branch switched to")
}

func TestCheckoutOfAStaleStackRestackDeclined(t *testing.T) {
	r := newRepoWithRemote(t)
	twoStacksBehindTrunk(r)
	r.stk("--no-interactive", "sync", "--no-cleanup")
	oneTip := r.sha("one")

	res := r.stkAt(r.Root, "n\n", "--interactive", "checkout", "one")
	requireEqual(t, res.Code, 0, "exit code")
	requireContains(t, res.All(), "Leaving it as it is")
	requireEqual(t, r.sha("one"), oneTip, "declined restack left the branch alone")
	requireEqual(t, r.currentBranch(), "one", "switched")
}

func TestMovingWithinAStaleStackDoesNotAsk(t *testing.T) {
	r := newRepoWithRemote(t)
	r.stk("create", "one")
	r.commit("one.txt", "1\n", "one")
	r.stk("create", "two")
	r.commit("b.txt", "b\n", "b")
	r.stk("checkout", "one")
	r.amend("one.txt", "1 rewritten\n", "one rewritten")

	out := r.stkAt(r.Root, "", "--interactive", "up").All()
	requireNotContains(t, out, "out of date")
	requireEqual(t, r.currentBranch(), "two", "moved up")
}

func TestCheckoutOfAnUpToDateStackSaysNothing(t *testing.T) {
	r := newRepoWithRemote(t)
	twoStacksBehindTrunk(r)
	r.stk("--no-interactive", "sync", "--all", "--no-cleanup")

	out := r.stkAt(r.Root, "", "--interactive", "checkout", "one").All()
	requireNotContains(t, out, "out of date")
}

func TestSyncNoRestackLeavesBranchesAlone(t *testing.T) {
	r := newRepoWithRemote(t)
	buildStack(r, "api")
	clone := r.upstreamClone()
	r.pushRemoteCommit(clone, "remote work")
	tip := r.sha("api")

	r.stk("--no-interactive", "sync", "--no-restack", "--no-cleanup")
	requireEqual(t, r.sha("main"), r.sha("origin/main"), "trunk still updated")
	requireEqual(t, r.sha("api"), tip, "feature branch untouched")
}

func TestSyncNeverPushes(t *testing.T) {
	r := newRepoWithRemote(t)
	r.stk("create", "api")
	r.commit("a.txt", "a\n", "a")

	r.stk("--no-interactive", "sync", "--no-cleanup")
	requireNotContains(t, r.git("ls-remote", "--heads", "origin"), "refs/heads/api")
}

func TestSyncCleansUpASquashMergedBranch(t *testing.T) {
	r := newRepoWithRemote(t)
	buildStack(r, "api", "service")
	r.git("push", "-q", "origin", "api", "service")

	// A squash merge: the content lands on trunk under a commit of its own,
	// so api is no ancestor of main and ancestry alone cannot see the merge.
	r.stk("checkout", "main")
	r.git("merge", "-q", "--squash", "api")
	r.git("commit", "-q", "-m", "Add api (#1)")
	r.git("push", "-q", "origin", "main")
	r.git("checkout", "-q", "service")
	requireEqual(t, r.runIn(r.Root, "", "git", "merge-base", "--is-ancestor", "api", "main").Code, 1,
		"api is deliberately not an ancestor of main")

	// One sync is enough: the branch is gone and service sits on trunk.
	out := r.stk("--no-interactive", "sync", "--cleanup")
	requireContains(t, out, "add nothing to main")
	requireContains(t, out, "Removed api")
	requireContains(t, out, "Reparented service onto main")
	requireEqual(t, r.branchExists("api"), false, "the squash-merged branch is gone")
	requireEqual(t, r.parentOf("service"), "main", "service was reparented")
	requireEqual(t, r.log("service")[0], "service", "service kept its own commit")
	requireEqual(t, r.log("service")[1], "Add api (#1)", "service sits on the squashed commit")
}

func TestSyncRefusesDirtyWorktreeWithNoAutostash(t *testing.T) {
	r := newRepoWithRemote(t)
	buildStack(r, "api")
	r.write("api.txt", "dirty\n")
	out := r.stkFail("--no-interactive", "sync", "--no-autostash")
	requireContains(t, out, "uncommitted changes")
}

// publishedBranch creates a tracked branch with one commit and pushes it.
func publishedBranch(r *repo, name string) {
	r.t.Helper()
	r.stk("create", name)
	r.commit(name+".txt", name+"\n", name+" work")
	r.git("push", "-q", "-u", "origin", name)
	r.stk("checkout", "main")
}

func TestSyncOffersToRemoveABranchWhoseRemoteIsGone(t *testing.T) {
	r := newRepoWithRemote(t)
	publishedBranch(r, "api")
	// Somebody merged and deleted the branch on the remote.
	r.git("push", "-q", "origin", "--delete", "api")

	res := r.stkAt(r.Root, "y\n", "--interactive", "sync", "--no-restack")
	requireEqual(t, res.Code, 0, "exit code")
	requireContains(t, res.All(), "The following branches are finished on the remote:")
	requireContains(t, res.All(), "origin/api is gone, 1 commit(s) kept nowhere else")
	requireContains(t, res.All(), "nothing proves their commits reached main")
	requireContains(t, res.All(), "Removed api")
	requireEqual(t, r.branchExists("api"), false, "the branch was removed")
}

func TestSyncKeepsABranchWhoseRemoteIsGoneWhenDeclined(t *testing.T) {
	r := newRepoWithRemote(t)
	publishedBranch(r, "api")
	r.git("push", "-q", "origin", "--delete", "api")

	res := r.stkAt(r.Root, "n\n", "--interactive", "sync", "--no-restack")
	requireEqual(t, res.Code, 0, "exit code")
	requireContains(t, res.All(), "Leaving them in place.")
	requireEqual(t, r.branchExists("api"), true, "the branch survives a no")
}

func TestSyncDefaultsToKeepingABranchWithNoProof(t *testing.T) {
	r := newRepoWithRemote(t)
	publishedBranch(r, "api")
	r.git("push", "-q", "origin", "--delete", "api")

	// An empty answer takes the default, which for an unproven branch is no.
	res := r.stkAt(r.Root, "\n", "--interactive", "sync", "--no-restack")
	requireEqual(t, res.Code, 0, "exit code")
	requireContains(t, res.All(), "Remove these 1 local branches? (y/N)")
	requireEqual(t, r.branchExists("api"), true, "the default kept the branch")
}

func TestSyncRemovesABranchWhosePullRequestMerged(t *testing.T) {
	r := newRepoWithRemote(t)
	r.stubGH()
	r.useGitHubURL()
	publishedBranch(r, "api")
	r.mergedPullRequest(1, "api", "main", "Add api")

	out := r.stk("--no-interactive", "sync", "--cleanup", "--no-restack")
	requireContains(t, out, "Checking pull requests...")
	requireContains(t, out, "The following branches add nothing to main:")
	requireContains(t, out, "#1 merged")
	requireContains(t, out, "Removed api")
	requireEqual(t, r.branchExists("api"), false, "the merged branch is gone")
}

func TestSyncAsksAboutABranchWhosePullRequestClosed(t *testing.T) {
	r := newRepoWithRemote(t)
	r.stubGH()
	r.useGitHubURL()
	publishedBranch(r, "api")
	r.existingPullRequest(1, "api", "main", "Add api")
	r.setPullRequestState(1, "CLOSED")

	res := r.stkAt(r.Root, "y\n", "--interactive", "sync", "--no-restack")
	requireEqual(t, res.Code, 0, "exit code")
	requireContains(t, res.All(), "The following branches are finished on the remote:")
	requireContains(t, res.All(), "#1 closed, 1 commit(s) kept nowhere else")
	requireContains(t, res.All(), "Removed api")
	requireEqual(t, r.branchExists("api"), false, "the closed branch is gone")
}

func TestSyncSeparatesProvenBranchesFromUnprovenOnes(t *testing.T) {
	r := newRepoWithRemote(t)
	r.stubGH()
	r.useGitHubURL()
	publishedBranch(r, "landed")
	publishedBranch(r, "abandoned")
	r.existingPullRequest(1, "abandoned", "main", "Abandoned")
	r.setPullRequestState(1, "CLOSED")
	// landed really is in trunk, so git alone can prove it.
	r.git("push", "-q", "origin", "landed:main")

	// Yes to the proven list, no to the unproven one.
	res := r.stkAt(r.Root, "y\nn\n", "--interactive", "sync", "--no-restack")
	requireEqual(t, res.Code, 0, "exit code")
	requireContains(t, res.All(), "landed   already in main")
	requireContains(t, res.All(), "abandoned   #1 closed")
	requireEqual(t, r.branchExists("landed"), false, "the merged branch is gone")
	requireEqual(t, r.branchExists("abandoned"), true, "the closed branch was kept")
}

func TestSyncNoPullsNeverAsksTheForge(t *testing.T) {
	r := newRepoWithRemote(t)
	r.stubGH()
	r.useGitHubURL()
	publishedBranch(r, "api")
	r.mergedPullRequest(1, "api", "main", "Add api")

	out := r.stk("--no-interactive", "sync", "--cleanup", "--no-pulls", "--no-restack")
	requireNotContains(t, out, "Checking pull requests...")
	requireEqual(t, r.ghCallLog(), "", "no gh call was made")
	requireEqual(t, r.branchExists("api"), true, "nothing was removed without the forge")
}

func TestSyncPrunesTheBranchCheckedOutHere(t *testing.T) {
	r := newRepoWithRemote(t)
	r.stk("create", "a")
	r.commit("a.txt", "a\n", "a work")
	r.stk("create", "b")
	r.commit("b.txt", "b\n", "b work")
	// a lands on trunk while it is the branch this worktree is standing on.
	r.git("push", "-q", "origin", "a:main")
	r.stk("checkout", "a")

	out := r.stk("--no-interactive", "sync", "--cleanup")
	requireContains(t, out, "Switched to main")
	requireContains(t, out, "Reparented b onto main")
	requireContains(t, out, "Removed a")
	requireEqual(t, r.branchExists("a"), false, "the branch checked out here was pruned")
	requireEqual(t, r.currentBranch(), "main", "HEAD stepped off before the delete")
	requireEqual(t, r.parentOf("b"), "main", "the survivor was reparented")
}

func TestSyncRetargetsASurvivorsPullRequest(t *testing.T) {
	r := newRepoWithRemote(t)
	r.stubGH()
	r.useGitHubURL()
	r.stk("create", "a")
	r.commit("a.txt", "a\n", "a work")
	r.stk("create", "b")
	r.commit("b.txt", "b\n", "b work")
	r.stk("--no-interactive", "submit", "--stack", "--pull", "--no-prompt")
	requireEqual(t, r.pullRequestBase(2), "a", "b starts out proposed onto a")

	// a lands on trunk, so cleanup removes it and b moves down onto main.
	r.git("push", "-q", "origin", "a:main")
	r.stk("checkout", "b")

	out := r.stk("--no-interactive", "sync", "--cleanup")
	requireContains(t, out, "Removed a")
	requireContains(t, out, "Retargeted #2 from a onto main")
	requireEqual(t, r.pullRequestBase(2), "main", "the survivor's pull request follows the graph")
}

func TestSyncRetargetsAfterTheRemoteBranchBelowIsDeleted(t *testing.T) {
	r := newRepoWithRemote(t)
	r.stubGH()
	r.useGitHubURL()
	r.stk("create", "a")
	r.commit("a.txt", "a\n", "a work")
	r.stk("create", "b")
	r.commit("b.txt", "b\n", "b work")
	r.stk("--no-interactive", "submit", "--stack", "--pull", "--no-prompt")
	// Somebody deleted a on the remote without it reaching main, so nothing
	// proves where its commits went; b is still open on top of it.
	r.git("push", "-q", "origin", "--delete", "a")
	r.stk("checkout", "main")

	res := r.stkAt(r.Root, "y\n", "--interactive", "sync", "--no-restack")
	requireEqual(t, res.Code, 0, "exit code")
	requireContains(t, res.All(), "Removed a")
	requireContains(t, res.All(), "Retargeted #2 from a onto main")
	requireEqual(t, r.pullRequestBase(2), "main", "b is no longer proposed onto a branch that is gone")
}

func TestSyncNoPullsLeavesPullRequestBasesAlone(t *testing.T) {
	r := newRepoWithRemote(t)
	r.stubGH()
	r.useGitHubURL()
	r.stk("create", "a")
	r.commit("a.txt", "a\n", "a work")
	r.stk("create", "b")
	r.commit("b.txt", "b\n", "b work")
	r.stk("--no-interactive", "submit", "--stack", "--pull", "--no-prompt")
	r.git("push", "-q", "origin", "a:main")
	r.stk("checkout", "b")

	out := r.stk("--no-interactive", "sync", "--cleanup", "--no-pulls")
	requireContains(t, out, "Removed a")
	requireNotContains(t, out, "Retargeted")
	requireEqual(t, r.pullRequestBase(2), "a", "--no-pulls asks the forge nothing, and changes nothing there")
}

func TestSyncNeverDeletesARemoteBranch(t *testing.T) {
	r := newRepoWithRemote(t)
	r.stubGH()
	r.useGitHubURL()
	publishedBranch(r, "api")
	r.mergedPullRequest(1, "api", "main", "Add api")

	r.stk("--no-interactive", "sync", "--cleanup", "--no-restack")
	requireEqual(t, r.branchExists("api"), false, "the local branch went")
	requireContains(t, r.git("ls-remote", "--heads", "origin"), "refs/heads/api")
}

// brokenOtherStack builds a stack one/a -> one/b whose restack conflicts, and a
// clean stack two alongside it, then leaves two checked out.
func brokenOtherStack(r *repo) {
	r.stk("create", "one/a")
	r.commit("shared.txt", "a\n", "one a")
	r.stk("create", "one/b")
	r.commit("shared.txt", "b\n", "one b")
	r.stk("checkout", "one/a")
	r.amend("shared.txt", "a rewritten\n", "one a rewritten")
	r.stk("checkout", "main")
	r.stk("create", "two")
	r.commit("two.txt", "2\n", "two")
}

func TestSyncIsNotBlockedByAConflictOnAnotherStack(t *testing.T) {
	r := newRepoWithRemote(t)
	brokenOtherStack(r)
	clone := r.upstreamClone()
	r.pushRemoteCommit(clone, "remote work")
	bTip := r.sha("one/b")

	res := r.stkAt(r.Root, "", "--no-interactive", "sync", "--all", "--no-cleanup")
	requireEqual(t, res.Code, 0, "sync exit code")
	out := res.All()
	requireContains(t, out, "one/b blocked: conflict while rebasing onto one/a")
	requireContains(t, out, "Check it out and run stk restack")
	requireNotContains(t, out, "stk continue")
	requireContains(t, out, "1 stack(s) could not be restacked cleanly and need restacking by hand: one/b")

	requireContains(t, strings.Join(r.log("two"), "\n"), "remote work")
	requireEqual(t, r.sha("one/b"), bTip, "the conflicting branch was left as it was")
	requireEqual(t, r.currentBranch(), "two", "original branch restored")
	if out := r.git("status", "--porcelain"); out != "" {
		t.Fatalf("working tree not clean after sync:\n%s", out)
	}
	if _, err := os.Stat(filepath.Join(r.Root, ".git", "stk", "operations", "current.json")); !os.IsNotExist(err) {
		t.Fatal("sync left an operation journal behind")
	}
}

func TestSyncStillPausesOnAConflictInTheCurrentStack(t *testing.T) {
	r := newRepoWithRemote(t)
	brokenOtherStack(r)
	r.stk("checkout", "one/b")

	res := r.stkAt(r.Root, "", "--no-interactive", "sync", "--no-cleanup")
	requireEqual(t, res.Code, 1, "conflict exit code")
	requireContains(t, res.All(), "Conflict encountered.")
	r.stk("abort")
}

func TestRestackFromTrunkReportsAConflictingStack(t *testing.T) {
	r := newRepo(t)
	brokenOtherStack(r)
	r.stk("checkout", "main")
	r.commit("main.txt", "main moved\n", "main moved")
	bTip := r.sha("one/b")

	out := r.stkAt(r.Root, "", "restack").All()
	requireContains(t, out, "one/b blocked: conflict while rebasing onto one/a")
	requireContains(t, out, "need restacking by hand: one/b")
	requireEqual(t, r.log("two")[1], "main moved", "the other stack was restacked")
	requireEqual(t, r.sha("one/b"), bTip, "the conflicting branch was left as it was")
	requireEqual(t, r.currentBranch(), "main", "original branch restored")
}

// A branch moved onto origin/main by hand, or tracked before stk compared
// against the remote trunk, keeps a base below commits already on trunk. Sync
// moves it up, so later ranges stop claiming those commits as the branch's.
func TestSyncRepairsABaseBelowCommitsAlreadyOnTrunk(t *testing.T) {
	r := newRepoWithRemote(t)
	buildStack(r, "api")
	stale := r.baseOf("api")
	r.pushRemoteCommit(r.upstreamClone(), "landed elsewhere")
	r.git("fetch", "-q", "origin")
	landed := r.sha("refs/remotes/origin/main")
	r.git("rebase", "-q", "origin/main", "api")
	requireEqual(t, r.baseOf("api"), stale, "base left behind by the rebase")

	out := r.stk("--no-interactive", "sync", "--no-cleanup")
	requireContains(t, out, "Moved the base of api up to")
	requireEqual(t, r.baseOf("api"), landed, "base repaired")
	requireEqual(t, len(r.log("api")) > 0, true, "branch kept its commits")

	// Nothing left to repair the second time.
	requireNotContains(t, r.stk("--no-interactive", "sync", "--no-cleanup"), "Moved the base")
}

func TestSyncDryRunOnlyReportsAStaleBase(t *testing.T) {
	r := newRepoWithRemote(t)
	buildStack(r, "api")
	stale := r.baseOf("api")
	r.pushRemoteCommit(r.upstreamClone(), "landed elsewhere")
	r.git("fetch", "-q", "origin")
	r.git("rebase", "-q", "origin/main", "api")

	out := r.stk("--no-interactive", "--dry-run", "sync", "--no-cleanup")
	requireContains(t, out, "would move the base of api up to")
	requireEqual(t, r.baseOf("api"), stale, "base untouched")
}

func TestSyncLeavesTheBaseOfALandedBranchToCleanup(t *testing.T) {
	r := newRepoWithRemote(t)
	buildStack(r, "api")
	r.git("push", "-q", "origin", "api:main")

	requireNotContains(t, r.stk("--no-interactive", "sync", "--no-cleanup"), "Moved the base")
}
