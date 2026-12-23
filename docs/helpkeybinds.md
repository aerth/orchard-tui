Here is the new version of `docs/helpkeybinds.md` based on `tuiloop.go`:

```markdown
# ⌨️ Keybinds & Shortcuts

Orchard uses a set of keyboard shortcuts for navigation, editing, and control.
Most shortcuts are handled globally in the main event loop (`RealUpdate`).

---

## 🚪 Quit & Suspend

| Key | Action | Description |
| :--- | :--- | :--- |
| `ctrl+q` | Quit | Cancels any in-flight generation and exits the TUI. |
| `ctrl+z` | Suspend | Suspends the session (resume with `fg` in your shell). |

## 📄 Page Navigation

Pages are cycled via `syncpage()`. The chat pages (`0`, `1`) show the
conversation viewport plus the input textarea; other pages show page content
with a hint: *"Press ctrl+1 to return to chat"*.

| Key | Action | Description |
| :--- | :--- | :--- |
| `ctrl+1` … `ctrl+5` | Jump to page | Directly switch to page N (pages 0–1 are the chat view). |
| `ctrl+right` | Next page | Advances to the next page (max page 5). |
| `ctrl+left` | Previous page | Goes to the previous page; from the chat pages it wraps to page 4. |

## ✍️ Input & Editing

| Key | Action | Description |
| :--- | :--- | :--- |
| `enter` | Send message | Sends the textarea content (see notes below). If the textarea isn't focused, `enter` focuses it first. |
| `shift+enter` | New line | Inserts a newline into the textarea instead of sending. |
| `ctrl+v` | Paste from clipboard | Reads the system clipboard; image content is attached as a pending image attachment, text is inserted into the textarea. |
| `ctrl+x` | Clear input | Resets (clears) the textarea. |
| `backspace` / letters | Edit text | Normal typing and deletion go straight to the textarea. |
| *(terminal paste)* | Paste | Bracketed paste is supported; pastes larger than 10,000 chars are rejected with an error. |

### Sending a message (`enter`)

- If the input is empty/whitespace, nothing happens.
- If the input is a **command word** (e.g. a slash command), it's routed to the
  slash-command handler and the textarea is cleared.
- Otherwise the message is sent, any pending image attachments are attached,
  and generation starts. If image attachment fails, your draft is restored in
  the textarea so it isn't lost.

## 🛑 Cancellation

| Key | Action | Description |
| :--- | :--- | :--- |
| `ctrl+c` / `esc` | Cancel | Cancels the current generation and clears pending image attachments. If nothing is running (or nothing was focused/attached), it shows a hint instead: *"There are no activity to cancel. Press Ctrl+Q to quit"* / *"Run cancelled. Press Ctrl+Q to quit"*. |

## 🖱️ Scrolling & Viewport

| Key | Action | Description |
| :--- | :--- | :--- |
| `up` / `pgup` | Scroll up | Scrolls the viewport and disables sticky-bottom. |
| `down` / `pgdown` | Scroll down | Scrolls the viewport; sticky-bottom is re-enabled if you reach the bottom. |
| `end` | Jump to bottom | Goes to the bottom and enables **sticky-bottom** (auto-follow new output). |
| `home` | Jump to top | Goes to the top of the viewport (if the cursor isn't at column 0, it moves the textarea cursor first). |
| *mouse wheel* | Scroll | Wheel-down keeps sticky-bottom when at the bottom; wheel-up disables sticky-bottom. |

## 🎨 Display

| Key | Action | Description |
| :--- | :--- | :--- |
| `ctrl+tab` | Toggle sidebar | Toggles the sidebar between hidden (width 0) and visible (width 20). |
| `shift+tab` | Toggle markdown | Toggles markdown rendering (respects the detected dark/light background). |

---

### Notes

- **Sticky-bottom**: after `end` (or wheel-scrolling at the bottom), the view
  auto-follows streaming output.
- **Theme awareness**: light/dark background detection automatically adjusts
  textarea styles; `shift+tab` toggles markdown rendering on top of that.
- **Paste size limit**: bracketed pastes over 10,000 characters are rejected.
```

Want me to also add a section for slash commands, or split the docs into separate files per page?