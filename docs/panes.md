---
title: Panes
description: Split a session into panes to run a dev server, tests or an editor side by side.
---

# Panes

Split a session to run things side by side: an editor on the left, its dev server on the right, a test watcher below.

| Action             | Shortcut                                          |
| ------------------ | ------------------------------------------------- |
| Split right        | <kbd>⌘</kbd> <kbd>D</kbd>                         |
| Split down         | <kbd>⌘</kbd> <kbd>⇧</kbd> <kbd>D</kbd>            |
| Zoom pane          | <kbd>⌘</kbd> <kbd>⇧</kbd> <kbd>↩</kbd>            |
| Next / previous pane | <kbd>⌘</kbd> <kbd>]</kbd> / <kbd>[</kbd>        |
| Move between panes | <kbd>⌘</kbd> <kbd>⌥</kbd> <kbd>←</kbd> <kbd>→</kbd> <kbd>↑</kbd> <kbd>↓</kbd> |
| Restart pane       | <kbd>⌘</kbd> <kbd>⇧</kbd> <kbd>R</kbd>            |
| Close pane         | <kbd>⌘</kbd> <kbd>W</kbd>                         |

**Zoom** fills the session with one pane; press it again to bring the others back.

In the sidebar, a split session's row shows how many panes it has, after its name. Click the count to list the panes under the row, each with its program, its name, its branch or folder when it differs, and a mark once its shell exited. Click a pane there to go to it, or right-click it to zoom or close it. Click the count again to fold them back.

When a pane's program exits, the pane stays so you can read its output. **Restart Pane** starts its shell again in the same directory. If the pane follows its project's default command, **Restart Pane** re-runs the project's current default command; if it has its own startup command, **Restart Pane** re-runs that command instead. When a default command exits back to a local shell prompt with no foreground program running, you can reconnect and re-run it in place with the button that shows over the bottom of its terminal, or from the context menu or command palette, keeping the pane's scrollback without opening a new tab. WSL panes cannot detect when their command exits while the shell stays alive, so reconnect those from a new tab instead.
