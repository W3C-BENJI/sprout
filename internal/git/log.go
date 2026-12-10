package git

import (
	"strconv"
	"strings"
)

// Commit is one entry from the log.
type Commit struct {
	Hash    string
	Short   string
	Author  string
	Email   string
	Date    string
	Refs    []string
	Subject string
}

func (r *Repo) Log(limit int) ([]Commit, error) {
	if limit < 1 {
		limit = 15
	}

	format := "%H%x1f%h%x1f%an%x1f%ae%x1f%aI%x1f%D%x1f%s%x1e"
	out, err := r.Capture("log", "--pretty=format:"+format, "-n", strconv.Itoa(limit))
	if err != nil {
		if strings.Contains(err.Error(), "does not have any commits") || strings.Contains(err.Error(), "unknown revision") {
			return nil, nil
		}
		return nil, err
	}

	var commits []Commit
	for _, record := range strings.Split(out, "\x1e") {
		record = strings.TrimSpace(record)
		if record == "" {
			continue
		}

		fields := strings.Split(record, "\x1f")
		if len(fields) < 7 {
			continue
		}

		commit := Commit{
			Hash:    fields[0],
			Short:   fields[1],
			Author:  fields[2],
			Email:   fields[3],
			Date:    fields[4],
			Subject: fields[6],
		}

		if fields[5] != "" {
			for _, ref := range strings.Split(fields[5], ", ") {
				if ref != "" {
					commit.Refs = append(commit.Refs, ref)
				}
			}
		}

		commits = append(commits, commit)
	}

	return commits, nil
}
