# Orchard TUI — Keybindings Reference

Generated from `tuiloop.go`. These are the active keybindings handled by the TUI's `Update` loop.

## Quit & System

| Key | Action |
|-----|--------|
| `Ctrl+Q` | Quit the interface (cancels any running generation first) |
| `Ctrl+Z` | Suspend the TUI (send to background) |

## Page Navigation

The TUI has multiple pages. Page `1` is the main chat view.

| Key | Action |
|-----|--------|
| `Ctrl+Right` | Go to the next page (wraps at page 5) |
| `Ctrl+Left` | Go to the previous page |
| `Ctrl+1` | Jump to page 1 (chat) |
| `Ctrl+2` | Jump to page 2 |
| `Ctrl+3` | Jump to page 3 |
| `Ctrl+4` | Jump to page 4 |
| `Ctrl+5` | Jump to page 5 |

> From any non-chat page, the status line reminds you: *"Press ctrl+1 to return to chat"*

## Messaging

| Key | Action |
|-----|--------|
| `Enter` | Focus the textarea (if not focused), or send the current message as a user message. If the text is a slash command, it is handled by the slash-command dispatcher instead. |
| `Shift+Enter` | Insert a newline into the textarea (multiline input) without sending |
| `Ctrl+X` | Clear/reset the current textarea draft |
| `Ctrl+V` | Paste from the system clipboard. If the clipboard contains image data, it is attached as a pending image; otherwise the text is inserted into the textarea. |

## Textarea / Editing

| Key | Action |
|-----|--------|
| `Home` | Move to the start of the line in the textarea; if already at column 0, scroll the viewport to the top |
| `End` | Scroll the viewport to the bottom |
| `Up` / `PgUp` | Scroll the viewport up (disables sticky-bottom mode) |
| `Down` / `PgDown` | Scroll the viewport down |
| `Shift+Tab` | Toggle markdown rendering on/off |
| `Tab` | Slash-command completion: shows matching `/commands` above the input; each press cycles to the next match, filling the textarea. Typing `/` filters live. |

## Mouse

| Action | Behavior |
|--------|----------|
| Mouse wheel | Scroll the conversation viewport. Wheel-down re-enables sticky-bottom when already at the bottom. |
| Mouse click | Fold or unfold the message at the clicked position |

## Cancellation

| Key | Action |
|-----|--------|
| `Ctrl+C` or `Esc` | Cancel an in-progress generation and clear pending attachments. If nothing is running, shows a hint to press `Ctrl+Q` to quit. Repeated presses while idle will not quit — use `Ctrl+Q` to exit. |

## Notes

- Any single printable character or `Backspace` is forwarded directly to the textarea for editing.
- The textarea auto-focuses when the terminal reports a background color change (if no generation is running).
- While a generation is streaming, the cursor blinks in the viewport; it stops when the stream completes and focus returns to the textarea.
