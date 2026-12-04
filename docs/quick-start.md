---
title: Quick Start
description: Install Kero, open a project and start your first agent session.
---

# Quick Start

Install Kero, open a project, and run your first agent in a session that keeps going after you quit.

## Install

Download the latest Kero from the [releases page](https://github.com/egoist/kero/releases). On macOS, drag **Kero.app** into your Applications folder; on Windows, run the **Kero Setup** installer, which needs no administrator rights.

On Windows, sessions run in PowerShell 7 when it is installed, else Windows PowerShell; choose another shell, such as `cmd` or Git Bash's `bash`, in **Settings › Shell**. Kero needs Windows 10 1809 or later, for its pseudo consoles.

## Open a project

Press <kbd>⌘</kbd> <kbd>O</kbd> and choose a folder. Kero adds it to the sidebar as a project and opens a session there.

## Start an agent

Run your agent in the session the way you would in any terminal:

```sh
claude
```

While the agent works, its session shows as **working**. When it stops to ask you something, it turns to **waiting** and Kero notifies you. Press <kbd>⌘</kbd> <kbd>J</kbd> to jump to it.

## Quit and come back

Press <kbd>⌘</kbd> <kbd>Q</kbd>. Kero asks first if a program is still running, as quitting ends it. Open Kero again and your sessions are all there, in their folders, with their scrollback.

## Next steps

- [Panes](./panes.md): split a session to run a dev server beside your agent
