# Potaco Design System

## 1. Atmosphere & Identity

Potaco feels like a compact creative console: direct, precise, and image-native without becoming flashy. The signature is a teal focus rail on a charcoal terminal surface, with quiet captions and decisive selection states.

## 2. Color

| Role | Token | Terminal | Usage |
|------|-------|----------|-------|
| Surface/primary | `potaco-surface` | ANSI 0 | Terminal background |
| Text/primary | `potaco-text` | ANSI 15 | Body text and entered values |
| Text/secondary | `potaco-muted` | ANSI 8 | Help text and captions |
| Accent/primary | `potaco-accent` | ANSI 42 | Prompt titles and success |
| Accent/secondary | `potaco-focus` | ANSI 6 | Active selection and input prompt |
| Status/error | `potaco-error` | ANSI 203 | Empty and destructive states |

## 3. Typography

Terminal typography uses the user's monospace font. Prompt titles and helper keystrokes are bold, options are regular, and helper text is muted. No negative tracking or decorative glyphs.

## 4. Spacing & Layout

All TUI prompts use one leading blank line, single-line titles aligned to the option/input text column, one blank line before controls, and one blank line before help. Prompt steps render in the alternate screen so completing one step replaces it with the next instead of appending below it. Lists use a two-cell cursor gutter with a Nerd Font chevron so selected and unselected rows never shift.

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
- **Structure**: title, yes/no segmented choice, help row.
- **Variants**: neutral and destructive copy.
- **States**: yes focused, no focused, submitted, cancelled.
- **Accessibility**: arrows, tab, space, `y`, `n`, enter, `esc`, and `ctrl+c`.
- **Motion**: none.

## 6. Motion & Interaction

Terminal prompts do not animate. State changes are immediate and visible through color, bold text, and cursor position.

## 7. Depth & Surface

Depth strategy is tonal-shift only. The TUI uses text hierarchy, muted captions, and focused accent color instead of boxes, shadows, or decorative borders.
