---
title: Introduction
description: Kero is a terminal for coding agents. Sessions come back where you left them, and the sidebar shows which ones need you.
---

# Introduction

Kero is a terminal for macOS, Windows and Linux built for working with coding agents. You run Claude Code, Codex, a dev server or a test watcher in its own **session**. Kero groups sessions by project in a sidebar that shows which are working, which need you and which are done.

## Sessions that come back

Sessions run inside Kero. Quitting it ends what runs in them; open it again and every session and pane starts again in its folder, under its scrollback.

::: tip
Quitting Kero (<kbd>⌘</kbd> <kbd>Q</kbd>) asks first while a program is running in a session, as it ends with Kero. To end your sessions for good, so that they don't start again, use **Kero › Quit and End All Sessions…** (<kbd>⌘</kbd> <kbd>⌥</kbd> <kbd>Q</kbd>).
:::

## Built for agents

- **Status at a glance.** Each pane is *working*, *waiting*, *idle*, *error* or *exited*. A session that needs you rises to the top of your attention, and <kbd>⌘</kbd> <kbd>J</kbd> jumps straight to it.
- **Notifications when it matters.** Kero notifies you when an agent finishes, fails or is blocked on you while you're looking elsewhere.
- **Ghostty under the hood.** Terminals render with libghostty, so Ghostty themes, fonts and configuration keys behave the way you expect.

## Next steps

- [Quick Start](./quick-start.md): install Kero and open your first session
- [Sessions & Projects](./sessions.md): how Kero organizes your work
- [Coding Agents](./agents.md): teach your agents to use Kero
