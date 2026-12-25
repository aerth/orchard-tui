# ⌨️ Keybinds & Shortcuts

Navigation and editing shortcuts for the Orchard TUI, derived from the main event loop in [`tuiloop.go`](../tuiloop.go) (`model.RealUpdate`, `model.Update`, `model.viewPage1`).

Most shortcuts are handled globally. Plain typing and `backspace` always go straight to the input textarea. The window title is set to **"Orchard AI"** and mouse cell-motion tracking is enabled.

> **Exception:** on page 5 (the debug page), every key event except `ctrl+q` is routed to that page's own handler (`m.updatePage`), so the shortcuts below do not apply there.

## 🚪 Quit & Suspend

| Key | Action |
| :-- | :-- |
| `ctrl+q` | Quit. Cancels any in-flight generation and exits the TUI. Checked first, before page routing, so it works from any page. |
| `ctrl+z` | Suspend the TUI (send it to the background; resume with `fg`). |

## 📄 Page Navigation

Pages are switched via `syncpage()`. Chat pages (`0` and `1`) render the conversation viewport plus the input textarea; every other page shows a footer hint: *"Page:&lt;name&gt; — Press ctrl+1 to return to chat"*.

| Key | Action |
| :-- | :-- |
| `ctrl+1` … `ctrl+5` | Jump directly to page N (`ctrl+1` returns to chat). |
| `ctrl+right` | Next page (capped at page 5). |
| `ctrl+left` | Previous page; from the chat pages it wraps to page 4. |

## ✍️ Input & Editing

| Key | Action |
| :-- | :-- |
| *(any printable key / `backspace`)* | Typed into the input textarea. A textarea height change flags a re-layout for the next frame. |
| `enter` | Focus the textarea if unfocused; otherwise send the message (see below). |
| `shift+enter` | Insert a newline into the textarea instead of sending. |
| `ctrl+v` | Paste from the system clipboard. Content is sniffed: images (`image/*`) become pending image attachments; text is inserted into the input. |
| `ctrl+x` | Clear (reset) the input textarea. |
| *(bracketed paste)* | `ctrl+v`-style paste events are inserted into the input. Pastes over **10,000 characters** are rejected with an error. |

### Sending a message (`enter`)

1. If the textarea isn't focused, `enter` just focuses it (home-page behavior).
2. Empty or whitespace-only input does nothing.
3. Input that is a **command word** (e.g. a slash command) is cleared from the textarea and routed to the slash-command handler (`SlashCommandHandler`). Use `/help` for available commands.
4. Otherwise the message is sent: pending image attachments (paths and clipboard image bytes) are attached, the conversation grows, streaming starts, and the textarea resets. The draft is restored if image attachment fails, so your message is never lost.

## 🛑 Cancellation

| Key | Action |
| :-- | :-- |
| `ctrl+c` / `esc` | Cancel the in-flight generation and drop pending image attachments. If nothing was running (or the textarea was already focused with no attachments), a hint line is shown instead: *"There are no activity to cancel. Press Ctrl+Q to quit"* / *"Run cancelled. Press Ctrl+Q to quit"*. |

## 🖱️ Mouse

Works on all pages except page 5 (debug).

| Action | Effect |
| :-- | :-- |
| Wheel up | Scroll the viewport up; disables sticky-bottom. |
| Wheel down | Scroll down; sticky-bottom re-enables once you reach the bottom. |
| Click | Fold/unfold the message at the click position. |
| Motion | Ignored. |

## 🖱️ Scrolling & Viewport

| Key | Action |
| :-- | :-- |
| `up` / `pgup` | Scroll up; disables sticky-bottom. |
| `down` / `pgdown` | Scroll down (sticky-bottom re-enables at the bottom). |
| `end` | Jump to the bottom and enable **sticky-bottom** (auto-follow streaming output). |
| `home` | If the textarea cursor is past column 0, `home` moves it there; otherwise jump to the top of the viewport and disable sticky-bottom. |

## 🎨 Display

| Key | Action |
| :-- | :-- |
| `ctrl+tab` | Toggle the sidebar (width `20` ↔ `0`), then re-layout. |
| `shift+tab` | Toggle markdown rendering on/off. |

---

## Notes

- **Sticky-bottom**: after `end`, or wheel-scrolling back down to the bottom, the view auto-follows new streaming output. Scrolling up (wheel, `up`, `pgup`, `home`) detaches it.
- **Theme awareness**: terminal background color reporting (`tea.BackgroundColorMsg`) drives dark/light textarea styling and the renderer's dark-mode flag automatically.
- **Focus handling**: focus/blur events are tracked; when a generation ends, focus returns to the textarea.
- **OS signals**: e.g. `SIGTERM`/`SIGINT` delivered to the process cancel the running generation, same as `ctrl+c`.
- **Cursor blinking**: handled per tick and per textarea blink message; the blink indicator stops once streaming completes.

### Quick reference

| Goal | Keys |
| :-- | :-- |
| Send message | `enter` |
| Newline in input | `shift+enter` |
| Cancel generation | `ctrl+c` or `esc` |
| Quit | `ctrl+q` |
| Suspend | `ctrl+z` |
| Paste / attach image | `ctrl+v` |
| Clear input | `ctrl+x` |
| Toggle sidebar | `ctrl+tab` |
| Toggle markdown rendering | `shift+tab` |
| Follow output | `end` |
| Jump between pages | `ctrl+1` … `ctrl+5`, `ctrl+left`, `ctrl+right` |