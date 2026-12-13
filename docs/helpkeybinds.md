Here is a new version of `docs/helpkeybinds.md` based on the keybindings found in `tuiloop.go`.

```markdown
# Keyboard Shortcuts

Use the following keybindings to navigate and interact with the Orchard TUI.

## General Controls
| Shortcut | Action |
| --- | --- |
| `Ctrl+Q` | **Quit** - Cancel current generation (if running) and exit the application. |
| `Ctrl+C` | **Cancel** - Stop the current generation. If no activity is running, shows a notification. |
| `Ctrl+Z` | **Suspend** - Suspend the current process. |
| `Shift+Enter` | **New Line** - Insert a newline character into the textarea. |
| `Ctrl+X` | **Clear** - Reset the current textarea input. |
| `Ctrl+V` | **Paste** - Paste from the system clipboard. (Detects and handles images if applicable). |

## Navigation & View
| Shortcut | Action |
| --- | --- |
| `Ctrl+1` | **Page 1** - Switch to the first page (Chat). |
| `Ctrl+2` | **Page 2** - Switch to the second page. |
| `Ctrl+3` | **Page 3** - Switch to the third page. |
| `Ctrl+4` | **Page 4** - Switch to the fourth page. |
| `Ctrl+5` | **Page 5** - Switch to the fifth page. |
| `Ctrl+Right` | **Next Page** - Advance to the next view page. |
| `Ctrl+Left` | **Prev Page** - Return to the previous view page. |
| `Ctrl+Tab` | **Toggle Sidebar** - Show or hide the sidebar. |
| `Shift+Tab` | **Toggle Rendering** - Toggle Markdown rendering styles. |

## Scrolling
| Key | Action |
| --- | --- |
| `Up` / `PgUp` | Scroll view up and unlock "Sticky Bottom". |
| `Down` / `PgDn` | Scroll view down. |
| `Home` | Scroll to the top of the view (if cursor is at the start). |
| `End` | Scroll to the bottom and lock "Sticky Bottom". |
| `Mouse Wheel` | Standard vertical scrolling. |

## Input
| Key | Action |
| --- | --- |
| `Enter` | **Submit** - Send the current textarea content as a message (or execute a command if it starts with `/`). |
| `Backspace` | Standard backspace functionality. |
| `Paste` | Standard paste functionality (handled by the textarea). |
```