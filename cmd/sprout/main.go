package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"

	"github.com/W3C-BENJI/sprout/internal/git"
	"github.com/W3C-BENJI/sprout/internal/ui"
)

const version = "0.1.0"

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		runDefault()
		return
	}

	switch args[0] {
	case "status":
		cmdStatus(args[1:])
	case "stage", "add":
		cmdStage(args[1:])
	case "unstage", "reset":
		cmdUnstage(args[1:])
	case "commit":
		cmdCommit(args[1:])
	case "log":
		cmdLog(args[1:])
	case "diff":
		cmdDiff(args[1:])
	case "branch":
		cmdBranch(args[1:])
	case "switch", "checkout":
		cmdSwitch(args[1:])
	case "sync":
		cmdSync(args[1:])
	case "fetch":
		cmdFetch(args[1:])
	case "pull":
		cmdPull(args[1:])
	case "push":
		cmdPush(args[1:])
	case "clone":
		cmdClone(args[1:])
	case "init":
		cmdInit(args[1:])
	case "uncommit":
		cmdUncommit(args[1:])
	case "version", "--version", "-v":
		fmt.Printf("sprout %s\n", version)
	case "help", "--help", "-h":
		printHelp()
	default:
		fmt.Fprintf(os.Stderr, "%s unknown command %q\n\n", ui.Red("sprout:"), args[0])
		printHelp()
		os.Exit(1)
	}
}

func newFlagSet(name, usage string) *flag.FlagSet {
	fs := flag.NewFlagSet(name, flag.ExitOnError)
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, usage)
		fs.PrintDefaults()
	}
	return fs
}

func openRepo() *git.Repo {
	repo, err := git.Open(".")
	if err != nil {
		fail(err)
	}
	return repo
}

func fail(err error) {
	fmt.Fprintf(os.Stderr, "%s %v\n", ui.Red("sprout:"), err)
	os.Exit(1)
}

func runDefault() {
	if _, err := git.Open("."); err != nil {
		printHelp()
		return
	}
	cmdStatus(nil)
}

func cmdStatus(args []string) {
	fs := newFlagSet("status", "usage: sprout status")
	fs.Parse(args)

	status, err := openRepo().Status()
	if err != nil {
		fail(err)
	}
	renderStatus(status)
}

func cmdStage(args []string) {
	fs := newFlagSet("stage", "usage: sprout stage [-a] [path...]")
	all := fs.Bool("a", false, "stage all changes")
	fs.Parse(args)

	if !*all && fs.NArg() == 0 {
		fail(fmt.Errorf("nothing to stage (pass paths or -a)"))
	}
	if err := openRepo().Stage(fs.Args(), *all); err != nil {
		fail(err)
	}
	fmt.Println(ui.Green("✓") + " staged")
}

func cmdUnstage(args []string) {
	fs := newFlagSet("unstage", "usage: sprout unstage [-a] [path...]")
	all := fs.Bool("a", false, "unstage everything")
	fs.Parse(args)

	if !*all && fs.NArg() == 0 {
		fail(fmt.Errorf("nothing to unstage (pass paths or -a)"))
	}
	if err := openRepo().Unstage(fs.Args(), *all); err != nil {
		fail(err)
	}
	fmt.Println(ui.Green("✓") + " unstaged")
}

func cmdCommit(args []string) {
	fs := newFlagSet("commit", "usage: sprout commit -m <message> [--amend]")
	message := fs.String("m", "", "commit message")
	amend := fs.Bool("amend", false, "amend the previous commit")
	fs.Parse(args)

	gitArgs := []string{"commit"}
	if *message != "" {
		gitArgs = append(gitArgs, "-m", *message)
	}
	if *amend {
		gitArgs = append(gitArgs, "--amend")
	}
	gitArgs = append(gitArgs, fs.Args()...)

	if err := openRepo().Run(gitArgs...); err != nil {
		fail(err)
	}
}

func cmdLog(args []string) {
	fs := newFlagSet("log", "usage: sprout log [-n <count>]")
	limit := fs.Int("n", 15, "number of commits to show")
	fs.Parse(args)

	commits, err := openRepo().Log(*limit)
	if err != nil {
		fail(err)
	}
	if len(commits) == 0 {
		fmt.Println(ui.Dim("No commits yet."))
		return
	}
	renderLog(commits)
}

func cmdDiff(args []string) {
	staged := false
	var paths []string
	for _, arg := range args {
		if arg == "--staged" || arg == "--cached" {
			staged = true
			continue
		}
		paths = append(paths, arg)
	}

	gitArgs := []string{"diff", "--color=auto"}
	if staged {
		gitArgs = append(gitArgs, "--cached")
	}
	gitArgs = append(gitArgs, "--")
	gitArgs = append(gitArgs, paths...)

	if err := openRepo().Run(gitArgs...); err != nil {
		fail(err)
	}
}

func cmdBranch(args []string) {
	fs := newFlagSet("branch", "usage: sprout branch [name]")
	fs.Parse(args)

	repo := openRepo()
	if fs.NArg() > 0 {
		if fs.NArg() > 1 {
			fail(fmt.Errorf("expected a single branch name"))
		}
		if err := repo.Run("switch", "-c", fs.Arg(0)); err != nil {
			fail(err)
		}
		return
	}

	branches, err := repo.Branches()
	if err != nil {
		fail(err)
	}
	renderBranches(branches)
}

func cmdSwitch(args []string) {
	fs := newFlagSet("switch", "usage: sprout switch [-c] <branch>")
	create := fs.Bool("c", false, "create the branch before switching")
	fs.Parse(args)

	if fs.NArg() != 1 {
		fs.Usage()
		os.Exit(2)
	}

	repo := openRepo()
	gitArgs := []string{"switch"}
	if *create {
		gitArgs = append(gitArgs, "-c")
	}
	gitArgs = append(gitArgs, fs.Arg(0))

	if err := repo.Run(gitArgs...); err != nil {
		fail(err)
	}
}

func cmdSync(args []string) {
	fs := newFlagSet("sync", "usage: sprout sync")
	fs.Parse(args)

	repo := openRepo()
	if err := repo.Run("fetch", "--all", "--prune"); err != nil {
		fail(err)
	}

	if !repo.HasUpstream() {
		branch := repo.Branch()
		if branch == "" {
			fmt.Println(ui.Dim("Fetched remotes; HEAD is detached."))
			return
		}
		fmt.Printf("%s\n", ui.Dim("Fetched remotes; no upstream configured for "+branch+"."))
		return
	}

	if _, behind := repo.AheadBehind(); behind > 0 {
		if err := repo.Run("pull", "--ff-only"); err != nil {
			fail(err)
		}
	}

	ahead, behind := repo.AheadBehind()
	upstream := repo.Upstream()
	switch {
	case ahead == 0 && behind == 0:
		fmt.Printf("%s up to date with %s\n", ui.Green("✓"), ui.Cyan(upstream))
	case ahead > 0:
		fmt.Printf("%s %d commit(s) ahead of %s\n", ui.Green("↑"), ahead, ui.Cyan(upstream))
	default:
		fmt.Printf("%s %d commit(s) behind %s\n", ui.Yellow("↓"), behind, ui.Cyan(upstream))
	}
}

func cmdFetch(args []string) {
	fs := newFlagSet("fetch", "usage: sprout fetch")
	fs.Parse(args)

	if err := openRepo().Run("fetch", "--all", "--prune"); err != nil {
		fail(err)
	}
}

func cmdPull(args []string) {
	fs := newFlagSet("pull", "usage: sprout pull")
	fs.Parse(args)

	if err := openRepo().Run("pull", "--ff-only"); err != nil {
		fail(err)
	}
}

func cmdPush(args []string) {
	fs := newFlagSet("push", "usage: sprout push")
	fs.Parse(args)

	repo := openRepo()
	gitArgs := []string{"push"}
	if !repo.HasUpstream() {
		branch := repo.Branch()
		if branch == "" {
			fail(fmt.Errorf("cannot push: HEAD is detached"))
		}
		gitArgs = []string{"push", "-u", "origin", branch}
	}

	if err := repo.Run(gitArgs...); err != nil {
		fail(err)
	}
}

func cmdClone(args []string) {
	fs := newFlagSet("clone", "usage: sprout clone <url> [directory]")
	fs.Parse(args)

	if fs.NArg() < 1 {
		fs.Usage()
		os.Exit(2)
	}
	if err := runGit(append([]string{"clone"}, fs.Args()...)...); err != nil {
		fail(err)
	}
}

func cmdInit(args []string) {
	fs := newFlagSet("init", "usage: sprout init [directory]")
	fs.Parse(args)

	if err := runGit(append([]string{"init"}, fs.Args()...)...); err != nil {
		fail(err)
	}
}

func cmdUncommit(args []string) {
	fs := newFlagSet("uncommit", "usage: sprout uncommit")
	fs.Parse(args)

	if err := openRepo().Run("reset", "--soft", "HEAD~1"); err != nil {
		fail(err)
	}
	fmt.Println(ui.Dim("HEAD moved back one commit; the changes remain staged."))
}

func runGit(args ...string) error {
	cmd := exec.Command("git", args...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func printHelp() {
	fmt.Print(`sprout ` + version + ` — a git client for the terminal

Usage:
  sprout <command> [flags]

Run sprout with no arguments inside a repository to see its status.

Commands:
  status                 Branch, upstream and working tree changes
  stage [-a] [path...]   Stage files
  unstage [-a] [path...] Unstage files
  commit -m <msg>        Commit staged changes (--amend to amend)
  log [-n <count>]       Show recent commits
  diff [--staged] [path...]
                         Show changes
  branch [name]          List branches, or create and switch to one
  switch [-c] <name>     Switch branches (-c creates one)
  sync                   Fetch and fast-forward from the upstream
  fetch                  Fetch all remotes
  pull                   Fast-forward pull
  push                   Push (sets upstream on first push)
  clone <url> [dir]      Clone a repository
  init [dir]             Create a repository
  uncommit               Undo the last commit, keeping changes staged
  version                Print the version

Environment:
  NO_COLOR               Disable colored output
`)
}
