---
title: Sessions & Projects
description: How Kero groups terminal sessions by project and starts them again when it opens.
---

# Sessions & Projects

Kero organizes your work in two levels: projects (folders) hold sessions (tasks), and every session keeps running until you close it or quit Kero.

## Sessions

A **session** is a unit of work: one task, one agent, one long-running process. It holds one or more [panes](./panes.md), each running a shell or a program.

| Action                     | Shortcut                                     |
| -------------------------- | -------------------------------------------- |
| New session                | <kbd>⌘</kbd> <kbd>T</kbd>                    |
| New session in home folder | <kbd>⌘</kbd> <kbd>⇧</kbd> <kbd>T</kbd>       |
| Go to session…             | <kbd>⌘</kbd> <kbd>P</kbd>                    |
| Resume a conversation…     | <kbd>⌘</kbd> <kbd>⇧</kbd> <kbd>O</kbd>       |
| Jump to session needing you | <kbd>⌘</kbd> <kbd>J</kbd>                   |
| Next / previous session    | <kbd>⌘</kbd> <kbd>⇧</kbd> <kbd>]</kbd> / <kbd>[</kbd> |
| Rename session             | <kbd>⌘</kbd> <kbd>R</kbd>                    |
| Close session              | <kbd>⌘</kbd> <kbd>⇧</kbd> <kbd>W</kbd>       |

Double-click the empty part of the sidebar to start a new session, as <kbd>⌘</kbd> <kbd>T</kbd> does.

Name sessions after their task, such as `fix-login-redirect` or `review-pr-42`, so you can find them in the sidebar.

### Where a new session starts

The `new-session-directory` setting picks the folder:

- `current` (default): the directory of the session you're in
- `project`: the project's root folder
- `home`: your home folder
- a folder of yours, such as `new-session-directory = ~/Developer`, or **Custom…** in Settings › General. If the folder is gone, sessions start in your home.

### How an unnamed session is named

Until you or an agent name a session, the `session-name` setting (**Name sessions after** in Settings) picks what the sidebar shows:

- `focused` (default): the title of the program in the pane you're in. A pane running only its shell defers to the pane that needs you most.
- `lead`: the title of the program in the pane that needs you most, such as an agent that's working or waiting on you
- `folder`: the first pane's folder, whatever runs in it

## Projects

A **project** is a folder. Kero groups sessions under their project in the sidebar. Open one with <kbd>⌘</kbd> <kbd>O</kbd>, or drag folders from your file manager into the sidebar. Dropping folders opens one session per unique project; folders already registered reuse their project. Files and inaccessible folders are rejected. On macOS, file packages such as `.app` bundles are rejected too, matching the Open Project folder picker.

To change the order of projects, drag a project's header up or down in the sidebar, or use **Move** in its context menu: Move Up, Move Down, Move to Top or Move to Bottom. The order is kept across restarts.

## When Kero quits

Sessions run inside Kero:

- Quitting Kero ends what runs in every session. While a program other than the shell runs, Kero asks first; turn this off with `confirm-close = false`.
- Opening Kero again starts your sessions again in their directories, scrollback included. Turn this off with `restore-sessions = false`.
- A pane that was running Claude Code, Codex, Pi, OMP or OpenCode resumes its conversation, as the agent's own resume option would, once [Kero's skill](./agents.md#install-the-skill) is set up for that agent. Other programs don't start again unasked: their pane comes back at a shell. Turn this off with `resume-agents = false`.

**Kero › Quit and End All Sessions…** ends them for good: they don't start again when Kero opens.

## Past conversations

Kero remembers the conversations of Claude Code, Codex, Pi, OMP and OpenCode that ran in its panes, once [Kero's skill](./agents.md#install-the-skill) is set up for the agent, so you can pick one up after its session is closed.

- <kbd>⌘</kbd> <kbd>P</kbd> lists the last few under **Recent Conversations**, and finds older ones as you type.
- **Session › Resume Conversation…** (<kbd>⌘</kbd> <kbd>⇧</kbd> <kbd>O</kbd>) lists them all.

Picking one starts a session in the directory and project it ran in, under the name its session had, and resumes it as the agent's own resume option would. A conversation a pane still runs takes you to that pane instead. Each conversation shows by its session's name, else by its title: Claude Code's own, or what the agent showed as the pane's title.

Kero keeps the last 200, in `conversations.json` beside its state.

<a id="ended-sessions"></a>

### In the sidebar

Turn on Settings › General › **Session history**, or `session-history = true`, to list them at the bottom of the sidebar too. **Ended** has the conversations no pane runs now, newest first: the five newest, then **Show all**. Click its header to unfold it.

- Click one to resume it, as the palette does.
- Hover one and click the archive button to move it to **Archived**, below, where it can still be resumed. It leaves Archived when it runs again.
- Right-click one to resume, archive or restore it, copy its id or folder, show the folder, or delete it, which only Kero forgets. Right-click **Ended** to archive them all, or **Archived** to delete them all.
