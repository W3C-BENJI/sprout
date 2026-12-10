package git

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

// Repo is a handle to a git working tree.
type Repo struct {
	Dir string
}

// Open resolves the repository containing dir, walking up parent directories.
func Open(dir string) (*Repo, error) {
	out, err := capture(dir, "rev-parse", "--show-toplevel")
	if err != nil {
		return nil, errors.New("not a git repository (run `sprout init` to create one)")
	}
	return &Repo{Dir: strings.TrimSpace(out)}, nil
}

func capture(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		if msg := strings.TrimSpace(stderr.String()); msg != "" {
			return stdout.String(), errors.New(msg)
		}
		return stdout.String(), err
	}
	return stdout.String(), nil
}

// Capture runs git and returns its trimmed stdout.
func (r *Repo) Capture(args ...string) (string, error) {
	out, err := capture(r.Dir, args...)
	return strings.TrimSpace(out), err
}

// Run executes git with the terminal attached, so progress and paging work.
func (r *Repo) Run(args ...string) error {
	cmd := exec.Command("git", append([]string{"-C", r.Dir}, args...)...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

// RunQuiet executes git, keeping its output off the terminal.
func (r *Repo) RunQuiet(args ...string) error {
	cmd := exec.Command("git", append([]string{"-C", r.Dir}, args...)...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		if msg := strings.TrimSpace(stderr.String()); msg != "" {
			return errors.New(msg)
		}
		return err
	}
	return nil
}

func (r *Repo) Branch() string {
	out, err := r.Capture("symbolic-ref", "--short", "-q", "HEAD")
	if err != nil {
		return ""
	}
	return out
}

func (r *Repo) Upstream() string {
	out, err := r.Capture("rev-parse", "--abbrev-ref", "--symbolic-full-name", "@{upstream}")
	if err != nil {
		return ""
	}
	return out
}

func (r *Repo) HasUpstream() bool {
	return r.Upstream() != ""
}

// AheadBehind reports how many commits HEAD is ahead of and behind its upstream.
func (r *Repo) AheadBehind() (ahead, behind int) {
	if !r.HasUpstream() {
		return 0, 0
	}
	out, err := r.Capture("rev-list", "--left-right", "--count", "@{upstream}...HEAD")
	if err != nil {
		return 0, 0
	}
	parts := strings.Fields(out)
	if len(parts) != 2 {
		return 0, 0
	}
	behind, _ = strconv.Atoi(parts[0])
	ahead, _ = strconv.Atoi(parts[1])
	return ahead, behind
}

// Stage adds paths to the index. With all set, every change is staged.
func (r *Repo) Stage(paths []string, all bool) error {
	if all {
		return r.RunQuiet("add", "-A")
	}
	return r.RunQuiet(append([]string{"add", "--"}, paths...)...)
}

// Unstage removes paths from the index, falling back to `rm --cached` on an
// unborn branch where HEAD does not exist yet.
func (r *Repo) Unstage(paths []string, all bool) error {
	if _, err := r.Capture("rev-parse", "--verify", "-q", "HEAD"); err != nil {
		args := []string{"rm", "-r", "-q", "--cached", "--ignore-unmatch", "--"}
		if all {
			args = append(args, ".")
		} else {
			args = append(args, paths...)
		}
		return r.RunQuiet(args...)
	}

	args := []string{"reset", "-q", "HEAD", "--"}
	if all {
		args = append(args, ".")
	} else {
		args = append(args, paths...)
	}
	return r.RunQuiet(args...)
}
