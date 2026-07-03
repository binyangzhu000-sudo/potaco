# Potaco Design System

## 1. Atmosphere & Identity

Potaco feels like a compact creative console: direct, precise, and image-native without becoming flashy. The signature is a quiet terminal surface with clear replacement prompts, muted helper explanations, and decisive success or failure messages.

## 2. Color

| Role | Token | Terminal | Usage |
|------|-------|----------|-------|
| Surface/primary | `potaco-surface` | terminal default | Terminal background |
| Text/primary | `potaco-text` | terminal default | Titles, body text, options, keystrokes, entered values |
| Text/secondary | `potaco-muted` | ANSI 240 | Helper action explanations, placeholders, and captions |
| Status/success | `potaco-success` | ANSI 42 | Completed action messages only |
| Status/error | `potaco-error` | ANSI 203 | Failed, empty, destructive, and cancelled states |

## 3. Typography

Terminal typography uses the user's monospace font. Prompt titles are bold, options and helper keystrokes are regular white/default text, and helper action explanations are muted. No negative tracking or decorative glyphs.

## 4. Spacing & Layout

TUI flows follow the compact redraw pattern used by Vercel's `skills` CLI: one active prompt surface, stable row replacement, explicit completion/cancel states, and no scrollback pile-up while a multi-step flow is running. All prompts use one leading blank line, single-line titles aligned to the option/input text column, one blank line before controls, and one blank line before help. Prompt steps render in the alternate screen so completing one step replaces it with the next instead of appending below it. Lists use a two-cell cursor gutter with a Nerd Font chevron so selected and unselected rows never shift. Layout decisions must use display-cell width, not byte count, because ANSI styling and Nerd Font glyphs should not move columns.

## 5. Components

### Prompt Select
- **Structure**: title, option list, help row.
- **Variants**: standard provider/model selection and destructive provider removal selection.
- **States**: default option, focused option, empty option list, cancelled.
- **Accessibility**: arrow keys and vim-style `ctrl+n`/`ctrl+p`; `esc` and `ctrl+c` cancel.
- **Motion**: none.

### Prompt Input
- **Structure**: title, input line, help row.
- **Variants**: plain text and password mask.
- **States**: empty, filled, submitted, cancelled.
- **Accessibility**: keyboard-only; typed CJK text is preserved as runes.
- **Motion**: none.

### Prompt Confirm
- **Structure**: inline title plus `[Y/n]` typed answer input, help row.
- **Variants**: neutral and destructive copy.
- **States**: empty default yes, typed yes, typed no, submitted, cancelled.
- **Accessibility**: `y`, `n`, backspace, enter, `esc`, and `ctrl+c`.
- **Motion**: none.

## 6. Motion & Interaction

Terminal prompts do not animate. State changes are immediate and visible through replacement, bold titles, cursor position, and status lines.

## 7. Depth & Surface

Depth strategy is tonal-shift only. The TUI uses text hierarchy and muted captions instead of boxes, shadows, accent-heavy styling, or decorative borders.
