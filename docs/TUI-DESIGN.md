# Minimal TUI design system

Inspired by Vercel and Linear. A quiet near-black workspace with white typography,
a single blue accent, and semantic colors for status only.

| Role | Hex | ANSI 256 |
| --- | --- | --- |
| Background | #0a0a0a | 232 |
| Foreground | #ededed | 255 |
| Primary | #ffffff | 15 |
| Secondary | #a3a3a3 | nearest |
| Accent | #0070f3 | 33 |
| Success | #00c853 | 41 |
| Warning | #f5a623 | 214 |
| Error | #ee0000 | 196 |
| Muted | #555555 | 240 |
| Surface | #1a1a1a | 234 |
| Border | #595959 | nearest |

Use bold section headings, single-line box drawing, a subtle focus surface with
a single-width selector, muted metadata, and consistent left alignment. No emoji
or animated transitions. Use neutral colors for data and reserve semantic colors for status. Prefer responsive layouts over fixed-width content.
80 columns is the normal minimum target; 120 is ideal. Compact mode remains
available down to 38 × 12. Lip Gloss handles terminal color profile conversion.
The Mono theme preserves the terminal's own palette. NO_COLOR suppresses styling.

## Traffic

Use the full content pane for a selected interface. Show measured receive and
transmit rates, packet rates, mirrored Braille area plots with a shared linear vertical scale,
and a bounded sample window. The horizontal axis represents sample slots, not
exact elapsed seconds. Missing/reset samples break lines rather than becoming
zero. Never sum bridge/virtual interface counters or generate real traffic in
demo mode. Reduce plot height and fall back to sparklines on compact displays.

The mirrored waveform layout is inspired by [Flow](https://github.com/programmersd21/flow) (MIT). Wallux implements its own renderer using its existing Braille canvas conventions; no Flow source or assets are copied. RX rises above the zero axis; TX extends below it. The optional line and ASCII modes use the same measured samples. Linear interpolation preserves endpoints and gaps, unlike visually smoothed or nonlinear graphs.

## Further refinement

Compact plain-text wordmark is used instead of a multi-row figlet banner to
preserve space and stable mouse hit targets. Full form-specific borders, persistent
theme preferences, spinner polish, precise timestamp axes and visual review in
actual SSH/tmux/Windows Terminal sessions remain follow-up work.

### Visual review refinements

Minimal now uses a #595959 border and #a3a3a3 secondary text for legibility. Overview has responsive metric cards and policy/audit tables. The rule inspector is a concise summary; Enter retains full original details. Builder focus is confined to the actual control, with narrower fields and an expanded preview pane on wide terminals. The screenshot renderer paints terminal Braille, box drawing and block glyphs on the cell grid rather than depending on font coverage. Captures contain explicitly synthetic examples and do not read host inventory.

### Interaction states

Rule rows distinguish cursor (▸), marks ([x]) and pointer hover (subtle surface). Marks are inspection-only, capped at 256, not a bulk firewall action. Sorting preserves the occurrence reference; filtering clears the cursor if the same rule is hidden. Structural refresh invalidates marks and cursor. Toolbar buttons execute only on matching mouse release; dragging away, keyboard input, resize and focus loss cancel the press. The active navigation tab uses a bold label and a subtle background in color themes. Mono and Transparent use underlining.

### Borders and control states

Use a single frame style for all four edges. Buttons and form fields draw the label separately so that text weight and background stop inside the frame. The default frame uses the border color, hover uses secondary text color and keyboard focus or a press uses the primary color. Keep dividers muted even when the row is highlighted. On taller terminals, leave one row between the toolbar and the table header. The table header height also determines pointer and paging offsets.

Modal dialogs dim the underlying workspace. The active dialog retains the theme contrast. Keep keyboard hints above the bottom panel border and shortcut labels inside their click targets.

### v2 runtime

Bubble Tea v2.2.0 and Lip Gloss v2.1.1 require Go 1.26. The declarative View enables alternate screen, full mouse motion and focus reporting. A normalized pointer event preserves shared hit testing; paste events never invoke shortcuts. Explicit y copies the displayed original rule via OSC 52. The Light theme uses a high-contrast palette. Interface sampling runs as a single in-flight command, ignores stale results after inventory refresh, and fills skipped one-second slots with gaps. Graphs show peak RX/TX and shared scale; narrower plots show a shorter visible window. Command palette, staged deletion and select menus now share composited floating layers and exclusive pointer routing. The search and active text fields use native cursor positioning when visible; search matches use bold underline without changing row width.

### Pane navigation and asynchronous local I/O

F7 / Shift+F7 switch visible workspace panes; active pane borders are bright, navigation has a separate cursor, inspector scrolling is independent. F1 and toolbar hover show a passive contextual hint. Non-workspace focus consumes rule action shortcuts. Modal controls retain exclusive input. Preferences writes capture an immutable value and complete through a message; recovery polling and explicit decisions each allow only one in-flight command, with transaction-ID checks on completion. Recovery service logic is unchanged. Initial preference loading is synchronous before starting the TUI.
