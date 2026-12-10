package git

import "strings"

// FileStatus is one entry from `git status --porcelain`.
type FileStatus struct {
	Path      string
	OrigPath  string
	Index     byte
	Worktree  byte
	Staged    bool
	Unstaged  bool
	Untracked bool
}

// Status is a parsed view of the working tree.
type Status struct {
	Branch   string
	Upstream string
	Ahead    int
	Behind   int
	Files    []FileStatus
}

func (r *Repo) Status() (*Status, error) {
	// Capture the raw output: the first entry of porcelain output can start
	// with a space, which trimming would destroy.
	out, err := capture(r.Dir, "status", "--porcelain=v1", "-z", "--untracked-files=all")
	if err != nil {
		return nil, err
	}

	status := &Status{Branch: r.Branch(), Upstream: r.Upstream()}
	status.Ahead, status.Behind = r.AheadBehind()

	tokens := strings.Split(out, "\x00")
	for i := 0; i < len(tokens); i++ {
		entry := tokens[i]
		if len(entry) < 3 {
			continue
		}

		file := FileStatus{Path: entry[3:], Index: entry[0], Worktree: entry[1]}
		if file.Index == 'R' || file.Index == 'C' {
			if i+1 < len(tokens) {
				file.OrigPath = tokens[i+1]
				i++
			}
		}

		file.Staged = file.Index != ' ' && file.Index != '?' && file.Index != '!'
		file.Unstaged = file.Worktree != ' ' && file.Worktree != '?' && file.Worktree != '!'
		file.Untracked = file.Index == '?'

		status.Files = append(status.Files, file)
	}

	return status, nil
}
