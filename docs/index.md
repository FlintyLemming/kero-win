---
title: Introduction
description: Kero is a terminal whose sessions come back where you left them, grouped by project in a sidebar.
---

# Introduction

Kero is a terminal for macOS, Windows and Linux. You run a shell, an editor, a dev server or a test watcher in its own **session**, and Kero groups sessions by project in a sidebar.

## Sessions that come back

Sessions run inside Kero. Quitting it ends what runs in them; open it again and every session and pane starts again in its folder, under its scrollback.

::: tip
Quitting Kero (<kbd>⌘</kbd> <kbd>Q</kbd>) asks first while a program is running in a session, as it ends with Kero. To end your sessions for good, so that they don't start again, use **Kero › Quit and End All Sessions…** (<kbd>⌘</kbd> <kbd>⌥</kbd> <kbd>Q</kbd>).
:::

## What's inside

- **Sessions by project.** The sidebar lists sessions under their project; split a session into panes to run things side by side.
- **Git at a glance.** Each session shows its branch and changes, and the right sidebar lists them file by file beside the panes.
- **Ghostty under the hood.** Terminals render with libghostty, so Ghostty themes, fonts and configuration keys behave the way you expect.

## Next steps

- [Quick Start](./quick-start.md): install Kero and open your first session
- [Sessions & Projects](./sessions.md): how Kero organizes your work
- [Notifications](./notifications.md): what programs tell you while you look elsewhere
