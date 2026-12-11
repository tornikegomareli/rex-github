# rex-github

The pull requests and issues of the repository you work in, beside your agents in [Rex](https://www.superlogical.com/rex/docs). Each pull request shows the pane whose agent works on its branch. One key sends its review comments, failing checks or conflicts to that agent, starts an agent that reviews it, merges it, or cleans up after it.

## Install

```sh
rexd install tornikegomareli/rex-github
```

[rexd](https://github.com/tornikegomareli/rexd) builds a small Go helper, so you need Go and the Xcode command line tools. You also need the [GitHub CLI](https://cli.github.com), logged in with `gh auth login`.

## Use

Press `ctrl+alt+shift+o` in a pane. A pane opens on the right with that pane's repository: its open pull requests, the newest first, as GitHub lists them. If you press the key in another pane while it is open, it switches to that pane's repository. A pane outside a clone shows only your pull requests.

With a leader key, the key is the leader and then `o`:

```sh
rexd set tornikegomareli.rex-github leader=ctrl+p
```

| Tab | Filters, with `f` | |
| --- | --- | --- |
| Pull requests | All, Yours, Assigned to you, Review requested | All open in the repository |
| Issues | All, Yours, Assigned to you | All open in the repository |
| All repos | Yours, Review requested | Every repository on GitHub |

Each pull request shows its checks, who opened it, its review, its open review threads, a conflict with its base, and the pane that works on its branch: a pane whose folder is a clone of the repository on that branch, with the agent that runs there.

| | Keys |
| --- | --- |
| Next tab, or click it | `tab` |
| Next filter, or click it | `f` |
| Open the diff | `enter` `d` |
| Send to an agent | `s` |
| Go to the pane on the branch, or check it out in a new one | `c` |
| An agent reviews it, then shows what it found | `R` |
| Merge, or turn auto-merge on or off | `m` |
| Clean up what merged pull requests left | `x` |
| Open on GitHub | `o`, and `enter` on an issue |
| Search by title, branch, author, label or number | `/` |
| Read GitHub now | `r` |
| All keys | `?` |

## Send to an agent

`s` collects what the pull request asks to fix: a conflict with its base, the checks that failed, with the end of each GitHub Actions log, the review threads not resolved, the reviews that request changes, and the comments since the last commit. It shows all of it, and where it goes, before anything is sent. `n` adds a note of your own, and `enter` sends it.

- **An agent runs in the pane.** The feedback goes in as a paste. An agent that is busy gets it when its turn ends. An agent that waits for your answer, such as a permission, gets nothing until you answer it.
- **The pane shows a shell.** Claude Code starts there with the feedback. If a Claude Code session in that folder ended on the branch, it resumes that session.

`s` on an issue sends its description and comments to an agent in a clone of its repository: one that waits for work, or else Claude Code in a new pane beside it, in a git worktree of its own, so it does not touch the files of agents already there. `t` picks another target, such as an agent that works now, which gets the issue when its turn ends.

A Claude Code that starts logs in to the same account as a Claude Code in that pane or in another pane of the same Rex session, as the [claude-accounts](https://github.com/tornikegomareli/rex-claude-accounts) plugin sets it.

Comments and issues come from anyone who can write them, and an agent may act on what they say. Read them before you send.

## Check out, review, merge, clean up

`c` makes a git worktree of the pull request's branch with `gh pr checkout`, from a clone that a pane has open, and opens your shell there in a new pane. A fork's branch can be pushed to as well. The worktrees go in `~/.local/state/rex-github/worktrees`, outside your clones. If a pane is on the branch already, `c` goes to it.

`R` starts Claude Code in a new pane, in a worktree of the branch, to review it. It may not edit files, commit, push or run `gh`. When it ends, the row shows how many problems it found, and `R` lists them: `space` picks, and `p` posts the picked ones to GitHub as one review from you, after you say yes. A finding on a line of the diff becomes a comment on that line; the rest go in the review's text.

`m` asks before it merges, with your default merge method. A pull request that only waits for required checks or reviews gets auto-merge instead, where the repository allows it. A draft, a conflict or a branch behind its base gets the reason instead.

When pull requests merge, their branches, worktrees and panes stay in your clones. The filters' line then says how many can go, and `x` lists them. `enter` closes the panes, removes the worktrees and deletes the branches. A branch with commits that did not merge, one checked out in the clone's own folder, a worktree with changes, and a pane whose agent still works all stay.

## How it works

The diff opens in a floating pane, from a clone that a pane has open. If the clone lacks the commits, they are fetched without changing a branch. Without a clone, the diff opens on GitHub.

The inbox reads GitHub once a minute with `gh`, and keeps the last read in `~/.local/state/rex-github`, so it opens at once. It reads the 50 newest open pull requests and issues of the repository; the tabs show how many are open.

While the pane opens, rex-github turns off the Rex app's Autobalance Splits and Animation Style, and turns them back on a second later, so the pane opens at its width and stays still.

## License

MIT
