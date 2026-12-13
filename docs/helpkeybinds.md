Based on the `tuiloop.go` file, here is a new version of `docs/helpkeybinds.md`.

```markdown
# Help - Keybinds

This document provides a list of available keybinds and shortcuts for Orchard.

## Navigation & Interface

| Keybind | Action | Description |
| :--- | :--- | :--- |
| `ctrl+1` | Jump to Page 1 | Return to the chat page. |
| `ctrl+2` | Jump to Page 2 | Jump to page 2. |
| `ctrl+3` | Jump to Page 3 | Jump to page 3. |
| `ctrl+4` | Jump to Page 4 | Jump to page 4. |
| `ctrl+5` | Jump to Page 5 | Jump to page 5. |
| `ctrl+left` | Previous Page | Move to the previous page (minimum page 4). |
| `ctrl+right` | Next Page | Move to the next page (maximum page 5). |
| `ctrl+tab` | Toggle Sidebar | Toggle the width of the sidebar. |
| `shift+tab` | Toggle Markdown | Toggle Markdown rendering. |

## Editing & Text Input

| Keybind | Action | Description |
| :--- | :--- | :--- |
| `enter` | Send Message | Send the entered message (triggers generation if not empty). |
| `shift+enter` | Insert New Line | Insert a newline character without sending the message. |
| `ctrl+v` | Paste from Clipboard | Paste content from your system clipboard. |
| `ctrl+x` | Reset Textarea | Clear the current text input. |
| `backspace` | Delete Character | Standard backspace input. |

## Controls & Execution

| Keybind | Action | Description |
| :--- | :--- | :--- |
| `ctrl+c` | Cancel Generation | Stop the current generation process. |
| `ctrl+q` | Quit | Exit the Orchard TUI application. |
| `ctrl+z` | Suspend | Suspend the current session. |

## Scrolling & Viewport

| Keybind | Action | Description |
| :--- | :--- | :--- |
| `up` / `pgup` | Scroll Up | Scroll the viewport upwards. |
| `down` / `pgdown` | Scroll Down | Scroll the viewport downwards. |
| `home` | Go to Top | Jump to the top of the viewport (if focused on content). |
| `end` | Go to Bottom | Jump to the bottom of the viewport. |
| `mousewheel` | Scroll | Scroll through the conversation history. |
```