---
title: Notifications
description: How Kero shows the notifications programs post, and what a pane shows once its program exits.
---

# Notifications

A program in a session can post a desktop notification, as it would in any terminal, with OSC 9, OSC 777 or OSC 99:

```sh
printf '\e]9;%s\e\\' "Build finished"
```

Kero shows it while you're not looking at that session: another session is shown, or Kero isn't the app you're in. Click the notification to go to its session.

Turn on **Play a sound** in Settings › Notifications, or set `notify-sound = true`, for a sound with each one. **Send a Test Notification** there shows whether notifications reach you; on macOS, only a packaged Kero can post them.

## When a program exits

A pane whose shell exited keeps its output, and its header says so, with the exit code. Its session's row in the sidebar, or its tab, shows a faint ring with a cross. **Restart Pane** (<kbd>⌘</kbd> <kbd>⇧</kbd> <kbd>R</kbd>) starts its shell again in the same directory, or re-runs the project's current default command when the pane follows it. When a default command exits back to a local shell prompt with no foreground program running (except WSL, which can't detect command exit while the shell stays alive), the pane header says so, a button over the bottom of the terminal runs it again, and **Restart Pane** also reconnects and re-runs it in place.
