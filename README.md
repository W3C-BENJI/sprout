# sprout

A git client for the terminal — status, staging, commits, branches, and sync in one small Go binary.

```console
$ sprout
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
- **Undo** — `sprout uncommit` moves `HEAD` back one commit and keeps the changes staged.
- **Branches** — list, switch, and create branches.
- **Sync** — fetch, fast-forward from the upstream, and push (setting the upstream on the first push).
- **Colored output** — automatic on a terminal, disabled with `NO_COLOR`.

`sprout` uses the `git` you already have installed, so your existing config, credentials, and hooks all apply. It stores no credentials of its own.

## Install

Requires Go 1.22+ and git (branch switching uses `git switch`, git 2.23+).

```sh
go install github.com/W3C-BENJI/sprout/cmd/sprout@latest
```

Or build from a checkout:

```sh
go build -o sprout ./cmd/sprout
```

## Usage

Run `sprout` with no arguments inside a repository to see its status.

```
sprout status                 Branch, upstream and working tree changes
sprout stage [-a] [path...]   Stage files
sprout unstage [-a] [path...] Unstage files
sprout commit -m <msg>        Commit staged changes (--amend to amend)
sprout log [-n <count>]       Show recent commits
sprout diff [--staged] [path...]
                           Show changes
sprout branch [name]          List branches, or create and switch to one
sprout switch [-c] <name>     Switch branches (-c creates one)
sprout sync                   Fetch and fast-forward from the upstream
sprout fetch                  Fetch all remotes
sprout pull                   Fast-forward pull
sprout push                   Push (sets upstream on first push)
sprout clone <url> [dir]      Clone a repository
sprout init [dir]             Create a repository
sprout uncommit               Undo the last commit, keeping changes staged
sprout version                Print the version
```

## How it works

`sprout` is a thin, opinionated layer over the git CLI. Read commands parse git's machine-readable output (porcelain status, `for-each-ref`, formatted logs); write commands and anything interactive (diffs, clones, pushes) run git directly with the terminal attached.

## License

[MIT](LICENSE)
