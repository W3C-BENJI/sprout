package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/W3C-BENJI/sprout/internal/git"
	"github.com/W3C-BENJI/sprout/internal/ui"
)

func renderStatus(status *git.Status) {
	if status.Branch == "" {
		fmt.Printf("%s %s\n", ui.Dim("On"), ui.Yellow("detached HEAD"))
	} else {
		fmt.Printf("%s %s\n", ui.Dim("On branch"), ui.Bold(ui.Cyan(status.Branch)))
	}

	if status.Upstream != "" {
		counts := ""
		if status.Ahead > 0 {
			counts += " " + ui.Green(fmt.Sprintf("↑%d", status.Ahead))
		}
		if status.Behind > 0 {
			counts += " " + ui.Yellow(fmt.Sprintf("↓%d", status.Behind))
		}
		if counts == "" {
			counts = " " + ui.Dim("up to date")
		}
		fmt.Printf("%s %s%s\n", ui.Dim("Upstream"), ui.Cyan(status.Upstream), counts)
	} else if status.Branch != "" {
		fmt.Println(ui.Dim("No upstream configured"))
	}
	fmt.Println()

	if len(status.Files) == 0 {
		fmt.Println(ui.Green("✓") + " Nothing to commit, working tree clean")
		return
	}

	var staged, unstaged, untracked []git.FileStatus
	for _, file := range status.Files {
		if file.Staged {
			staged = append(staged, file)
		}
		if file.Unstaged {
			unstaged = append(unstaged, file)
		}
		if file.Untracked {
			untracked = append(untracked, file)
		}
	}

	if len(staged) > 0 {
		printFileGroup("Staged", staged, true)
	}
	if len(unstaged) > 0 {
		printFileGroup("Unstaged", unstaged, false)
	}
	if len(untracked) > 0 {
		printFileGroup("Untracked", untracked, false)
	}

	var summary []string
	if len(staged) > 0 {
		summary = append(summary, fmt.Sprintf("%d staged", len(staged)))
	}
	if len(unstaged) > 0 {
		summary = append(summary, fmt.Sprintf("%d unstaged", len(unstaged)))
	}
	if len(untracked) > 0 {
		summary = append(summary, fmt.Sprintf("%d untracked", len(untracked)))
	}
	fmt.Println(ui.Dim(strings.Join(summary, " · ")))
}

func printFileGroup(title string, files []git.FileStatus, staged bool) {
	fmt.Println(ui.Bold(title))
	for _, file := range files {
		code := file.Worktree
		if staged {
			code = file.Index
		}
		if file.Untracked {
			code = '?'
		}

		name := file.Path
		if file.OrigPath != "" {
			name = file.OrigPath + " → " + file.Path
		}
		fmt.Printf("  %s %s\n", badgeFor(code), name)
	}
	fmt.Println()
}

func badgeFor(code byte) string {
	letter := string(code)
	switch code {
	case 'A':
		return ui.Green(letter)
	case 'M':
		return ui.Yellow(letter)
	case 'D':
		return ui.Red(letter)
	case 'R', 'C':
		return ui.Cyan(letter)
	case '?', 'U':
		return ui.Magenta(letter)
	default:
		return ui.Gray(letter)
	}
}

func renderLog(commits []git.Commit) {
	for _, commit := range commits {
		line := ui.Yellow(commit.Short) + "  "
		if len(commit.Refs) > 0 {
			line += ui.Cyan("("+strings.Join(commit.Refs, ", ")+")") + "  "
		}
		line += ui.Bold(commit.Subject)
		fmt.Println(line)
		fmt.Printf("  %s\n", ui.Dim(commit.Author+" · "+relativeTime(commit.Date)))
	}
}

func renderBranches(branches []git.Branch) {
	for _, branch := range branches {
		marker := " "
		name := branch.Name
		if branch.Current {
			marker = ui.Green("*")
			name = ui.Bold(ui.Green(name))
		}

		line := marker + " " + name
		if branch.Upstream != "" {
			line += "  " + ui.Dim(branch.Upstream)
		}
		if date := relativeTime(branch.Date); date != "" {
			line += "  " + ui.Dim(date)
		}
		fmt.Println(line)
	}
}

func relativeTime(value string) string {
	if value == "" {
		return ""
	}
	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return ""
	}

	elapsed := time.Since(parsed)
	switch {
	case elapsed < time.Minute:
		return "just now"
	case elapsed < time.Hour:
		return fmt.Sprintf("%dm ago", int(elapsed.Minutes()))
	case elapsed < 24*time.Hour:
		return fmt.Sprintf("%dh ago", int(elapsed.Hours()))
	case elapsed < 30*24*time.Hour:
		return fmt.Sprintf("%dd ago", int(elapsed.Hours()/24))
	case elapsed < 365*24*time.Hour:
		return fmt.Sprintf("%dmo ago", int(elapsed.Hours()/24/30))
	default:
		return fmt.Sprintf("%dy ago", int(elapsed.Hours()/24/365))
	}
}
