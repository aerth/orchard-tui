# Keyboard & Mouse Reference

*Generated from `tuiloop.go` (`model.RealUpdate`, `model.viewPage1`). The code is the source of truth; if this drifts, fix the code, then this file.*

The Orchard TUI is a Bubble Tea v2 app running in an alternate screen with the title **"Orchard AI"**. Cell-motion mouse reporting is always on.

Most keys are handled in a single `switch` on `tea.KeyPressMsg`, so bindings are exact-string matches — `ctrl+c` and `esc` are the same binding, `ctrl+1` is distinct from `1`, and so on.

---

## Exit & lifecycle

| Key | Action |
| --- | --- |
| `ctrl+q` | Cancel any in-flight generation, then quit. Handled *before* page dispatch, so it works from every page. |
| `ctrl+z` | Suspend the process (`tea.Suspend`). |

> **Quit is never destructive.** `ctrl+q` only tears down the generation; your draft stays in the textarea.

## Pages

Pages are numbered `0`–`5`; **page 1 is the chat page**.

| Key | Action |
| --- | --- |
| `ctrl+1` … `ctrl+5` | Jump directly to page *N*. |
| `ctrl+right` | Next page (clamped at `5`). |
| `ctrl+left` | Previous page — see the wrap note below. |
| `ctrl+tab` | Toggle the sidebar (width `0` ↔ `20` columns) and re-run the layout pass. |

> **Wrap quirk:** on the chat page, `ctrl+left` lands on **page 4**, not page 0. This is intentional-ish and marked `TODO` in the source pending completion of page 5.
>
> **Non-chat pages** render a footer: `Page:<name> - Press ctrl+1 to return to chat`.
>
> **Page 5 is special-cased:** all input is routed through `m.updatePage` and short-circuits the normal handler.

## Composer (the textarea)

| Key | Action |
| --- | --- |
| `enter` | Submit. If the textarea is unfocused (home state), the first `enter` just focuses it. Blank/whitespace input is ignored. |
| `shift+enter` | Insert a newline (soft wrap). |
| `ctrl+x` | Clear the composer. |
| `ctrl+v` | Paste from the system clipboard. Image payloads become attachments (see *Attachments*); text is inserted at the cursor. |
| `tab` | Cycle the slash-command overlay (`/command…`). |
| `home` | Move to column 0; if already there, jump the viewport to the top. |
| `end` | Move to end of the draft; if already there, jump the viewport to the bottom and re-enable sticky scroll. |
| any printable char / `backspace` | Routed straight to the textarea; height changes mark the layout dirty for the next tick. |

### Submitting a message

On `enter` the input is checked against the command table first:

1. **Slash command** — input matching a command word runs `SlashCommandHandler` and clears the composer.
2. **Normal message** — the draft is kept in the textarea until the message is fully accepted (attached images resolved, conversation appended), then cleared. A failure mid-attach restores your draft instead of losing it.
3. After a successful send, the placeholder switches to the "generating" prompt and generation starts in the background.

## Attachments

| Key | Action |
| --- | --- |
| `ctrl+v` | Paste an image from the clipboard → appended to the pending image-bytes list; the `[N image]` counter in the status line refreshes. |
| `enter` | Pending image paths and byte payloads are attached to the outgoing message and cleared. |
| `ctrl+c` / `esc` | Discards pending attachments (and refocuses the composer). |

## Cancellation

| Key | Action |
| --- | --- |
| `ctrl+c` | Cancel the running generation. |
| `esc` | Same binding as `ctrl+c`. |

Cancellation is *advisory and reversible*:

- Nothing running and the composer is clean → the keypress is swallowed silently.
- Nothing running but there *are* attachments → they are dropped, no message is added.
- Idle otherwise → `There are no activity to cancel. Press Ctrl+Q to quit`
- Cancelling a run → `Run cancelled. Press Ctrl+Q to quit`

So `ctrl+c` is never a hard quit; you are always pointed at `ctrl+q`.

## Scrolling

| Key / input | Action |
| --- | --- |
| `down`, `pgdown` | Scroll the viewport down. Auto-stick is re-enabled once you reach the bottom. |
| `up`, `pgup` | Scroll up; disables sticky-bottom immediately. |
| `end` | Jump to the bottom and re-enable sticky-bottom. |
| `home` | Jump to the top; disables sticky-bottom. |
| mouse wheel | Scrolls the viewport. Any non-`wheeldown` wheel event breaks sticky-bottom; `wheeldown` re-enables it when you hit the bottom. |

**Sticky-bottom** keeps the newest streamed content in view. Scrolling up turns it off; scrolling back down to the very bottom turns it back on automatically — you do not have to press `end`.

## Mouse

| Input | Action |
| --- | --- |
| click | Fold/unfold the message at the cursor position. |
| wheel up / wheel down | Scroll (see above). |
| motion | Cell-motion reporting is enabled, but motion events are currently a no-op (`TODO`). |

---

## Quick cheat sheet

```
ctrl+q        quit            ctrl+c / esc   cancel generation
ctrl+z        suspend         ctrl+tab       toggle sidebar
ctrl+1..5     go to page      shift+tab      toggle markdown rendering
ctrl+left/right  prev/next page               enter         send / focus
shift+enter   newline         ctrl+x         clear draft
tab           cycle /commands ctrl+v         paste (images -> attachments)
up / pgup     scroll up       down / pgdown  scroll down
home / end    top / bottom    click          fold/unfold message
```

## Notes & gotchas

- **`shift+tab`** toggles markdown rendering in the renderer (raw vs. formatted output). It is *not* reverse-focus navigation.
- **Streaming**: while a response streams, the status line blinks. Cursor-blink ticks deliberately never touch the blink flag or force a viewport repaint, so terminal text selection keeps working.
- **Focus** is restored to the composer when a stream finishes, and `enter` on an unfocused composer focuses it rather than sending.
- **Bracketed paste** over 10 000 characters is rejected with a `paste too large` error rather than being inserted.
- **Context overflow**: on a context-size error the app appends a hint with a suggested `/truncate <half-the-conversation>` value.
- **Resize** is debounced through the tick chain — resizing the window while idle still reflows the viewport.