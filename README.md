# pop

A git client for the terminal — status, staging, commits, branches, and sync in one small Go binary.

```console
$ pop
On branch main
Upstream origin/main ↑1

Staged
  M README.md

Untracked
  ? notes.txt

1 staged · 1 untracked
```

## Features

- **Readable status** — branch, upstream, ahead/behind counts, and changes grouped into staged, unstaged, and untracked.
- **Staging** — stage and unstage individual paths or everything at once.
- **Commits** — commit with `-m`, or omit it to use your editor; amend when needed.
- **Undo** — `pop uncommit` moves `HEAD` back one commit and keeps the changes staged.
- **Branches** — list, switch, and create branches.
- **Sync** — fetch, fast-forward from the upstream, and push (setting the upstream on the first push).
- **Colored output** — automatic on a terminal, disabled with `NO_COLOR`.

`pop` uses the `git` you already have installed, so your existing config, credentials, and hooks all apply. It stores no credentials of its own.

## Install

Requires Go 1.22+ and git (branch switching uses `git switch`, git 2.23+).

```sh
go install github.com/W3C-BENJI/pop/cmd/pop@latest
```

Or build from a checkout:

```sh
go build -o pop ./cmd/pop
```

## Usage

Run `pop` with no arguments inside a repository to see its status.

```
pop status                 Branch, upstream and working tree changes
pop stage [-a] [path...]   Stage files
pop unstage [-a] [path...] Unstage files
pop commit -m <msg>        Commit staged changes (--amend to amend)
pop log [-n <count>]       Show recent commits
pop diff [--staged] [path...]
                           Show changes
pop branch [name]          List branches, or create and switch to one
pop switch [-c] <name>     Switch branches (-c creates one)
pop sync                   Fetch and fast-forward from the upstream
pop fetch                  Fetch all remotes
pop pull                   Fast-forward pull
pop push                   Push (sets upstream on first push)
pop clone <url> [dir]      Clone a repository
pop init [dir]             Create a repository
pop uncommit               Undo the last commit, keeping changes staged
pop version                Print the version
```

## How it works

`pop` is a thin, opinionated layer over the git CLI. Read commands parse git's machine-readable output (porcelain status, `for-each-ref`, formatted logs); write commands and anything interactive (diffs, clones, pushes) run git directly with the terminal attached.

## License

[MIT](LICENSE)
