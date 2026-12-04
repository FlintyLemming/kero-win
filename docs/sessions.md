---
title: Sessions & Projects
description: How Kero groups terminal sessions by project and starts them again when it opens.
---

# Sessions & Projects

Kero organizes your work in two levels: projects (folders) hold sessions (tasks), and every session keeps running until you close it or quit Kero.

## Sessions

A **session** is a unit of work: one task, one long-running process. It holds one or more [panes](./panes.md), each running a shell or a program.

| Action                     | Shortcut                                     |
| -------------------------- | -------------------------------------------- |
| New session                | <kbd>⌘</kbd> <kbd>T</kbd>                    |
| New session in home folder | <kbd>⌘</kbd> <kbd>⇧</kbd> <kbd>T</kbd>       |
| Go to session…             | <kbd>⌘</kbd> <kbd>P</kbd>                    |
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

Until you name a session, the `session-name` setting (**Name sessions after** in Settings) picks what the sidebar shows:

- `focused` (default): the title of the program in the pane you're in, else its folder
- `folder`: the first pane's folder, whatever runs in it

## Projects

A **project** is a folder. Kero groups sessions under their project in the sidebar. Open one with <kbd>⌘</kbd> <kbd>O</kbd>, or drag folders from your file manager into the sidebar. Dropping folders opens one session per unique project; folders already registered reuse their project. Files and inaccessible folders are rejected. On macOS, file packages such as `.app` bundles are rejected too, matching the Open Project folder picker.

To change the order of projects, drag a project's header up or down in the sidebar, or use **Move** in its context menu: Move Up, Move Down, Move to Top or Move to Bottom. The order is kept across restarts.

## When Kero quits

Sessions run inside Kero:

- Quitting Kero ends what runs in every session. While a program other than the shell runs, Kero asks first; turn this off with `confirm-close = false`.
- Opening Kero again starts your sessions again in their directories, scrollback included. Turn this off with `restore-sessions = false`.
- A pane that started with its project's default command runs it again. Other programs don't start again unasked: their pane comes back at a shell.

**Kero › Quit and End All Sessions…** ends them for good: they don't start again when Kero opens.

