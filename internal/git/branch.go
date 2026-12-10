package git

import "strings"

// Branch is one local branch.
type Branch struct {
	Name     string
	Current  bool
	Upstream string
	Date     string
}

func (r *Repo) Branches() ([]Branch, error) {
	format := "%(refname:short)%09%(committerdate:iso-strict)%09%(upstream:short)%09%(HEAD)"
	out, err := r.Capture("for-each-ref", "--format="+format, "refs/heads")
	if err != nil {
		return nil, err
	}

	var branches []Branch
	for _, line := range strings.Split(out, "\n") {
		if line == "" {
			continue
		}

		parts := strings.Split(line, "\t")
		if len(parts) < 4 {
			continue
		}

		branches = append(branches, Branch{
			Name:     parts[0],
			Date:     parts[1],
			Upstream: parts[2],
			Current:  parts[3] == "*",
		})
	}

	return branches, nil
}
