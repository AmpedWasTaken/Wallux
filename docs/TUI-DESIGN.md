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
80 columns is a comfortable minimum. 120 is ideal. Compact mode remains
available down to 38 × 12. Lip Gloss handles terminal color profile conversion.
Mono and Transparent preserve the terminal foreground and background. NO_COLOR suppresses styling.

## Responsive components

The same panel geometry controls painting, focus, scrolling and hit testing. At 80 columns the sidebar becomes available. At 100 columns an inspector can share the view. Full record details, focus mode and compact layouts reclaim panel space. The navigation viewport follows the active view or the keyboard cursor. The complete Connections label fits the sidebar.

The shared frame renderer colors the two vertical edges separately from a label. The same border tone applies to top, bottom and sides in normal, hover, press, focus and disabled states. Header separators, metric cards and table dividers use the grid renderer. Unsupported rule actions are dimmed. A hover hint describes the missing capability. Shortcuts collapse at action boundaries.

Searchable selects keep the modal dimensions stable and translate filtered choices back to their original indices. The command palette prioritizes contiguous matches over abbreviations. Right-clicking a rule scopes commands to that occurrence. The displayed value and cursor use terminal cell widths. Paste remains data and never confirms a transaction.

## Traffic

Use the full content pane for one selected interface. The graph shows measured RX and TX with a shared vertical scale. The displayed endpoints are sample timestamps. Time windows represent 60, 300, 900 or 3,600 one-second slots. A display bucket containing missing data stays empty. Wide terminals use large meters when they fit. Compact views prioritize the measured values. Enter or a click on Compare opens a fixed sample across interfaces. A narrow comparison stacks RX and TX beneath the interface name. Escape returns to the chart with its pause and history position intact. The graph design draws inspiration from [Flow](https://github.com/programmersd21/flow). The renderer is implemented locally.

## Regression checks

The test matrix covers 38×12, 80×24, 100×30, 120×40, 160×50 and 300×66. The golden suite fingerprints actual rendered ANSI frames for every workspace and theme. The demo capture pipeline also exercises overlays, the builder, focus, pressed buttons and marked rows. See [architecture and test commands](ARCHITECTURE.md).

### Visual review refinements

Minimal now uses a #595959 border and #a3a3a3 secondary text for legibility. Overview has responsive metric cards and policy/audit tables. The rule inspector is a concise summary; Enter retains full original details. Builder focus is confined to the actual control, with narrower fields and an expanded preview pane on wide terminals. The screenshot renderer paints terminal Braille, box drawing and block glyphs on the cell grid rather than depending on font coverage. Captures contain explicitly synthetic examples and do not read host inventory.

### Interaction states

Rule rows distinguish cursor (▸), marks ([x]) and pointer hover (subtle surface). Marks are inspection-only, capped at 256, not a bulk firewall action. Sorting preserves the occurrence reference; filtering clears the cursor if the same rule is hidden. Structural refresh invalidates marks and cursor. Toolbar buttons execute only on matching mouse release; dragging away, keyboard input, resize and focus loss cancel the press. The active navigation tab uses a bold label and a subtle background in color themes. Mono and Transparent use underlining.

### Borders and control states

Use a single frame style for all four edges. Buttons and form fields draw the label separately so that text weight and background stop inside the frame. The default frame uses the border color, hover uses secondary text color and keyboard focus or a press uses the primary color. Keep dividers muted even when the row is highlighted. On taller terminals, leave one row between the toolbar and the table header. The table header height also determines pointer and paging offsets.

Modal dialogs dim the underlying workspace. The active dialog retains the theme contrast. Keep keyboard hints above the bottom panel border and shortcut labels inside their click targets.

### v2 runtime

Bubble Tea v2.2.0 and Lip Gloss v2.1.1 require Go 1.26. The declarative View enables alternate screen, full mouse motion and focus reporting. A normalized pointer event preserves shared hit testing; paste events never invoke shortcuts. Explicit y copies the displayed original rule via OSC 52. The Light theme uses a high-contrast palette. Interface sampling runs as a single in-flight command, ignores stale results after inventory refresh, and fills skipped one-second slots with gaps. Graphs show peak RX/TX with a shared scale. Narrow plots aggregate the selected window. Command palette, staged deletion and select menus now share composited floating layers and exclusive pointer routing. The search and active text fields use native cursor positioning when visible; search matches use bold underline without changing row width.

### Pane navigation and asynchronous local I/O

F7 / Shift+F7 switch visible workspace panes; active pane borders are bright, navigation has a separate cursor, inspector scrolling is independent. F1 and toolbar hover show a passive contextual hint. Non-workspace focus consumes rule action shortcuts. Modal controls retain exclusive input. Preferences writes capture an immutable value and complete through a message; recovery polling and explicit decisions each allow only one in-flight command, with transaction-ID checks on completion. Recovery service logic is unchanged. Initial preference loading is synchronous before starting the TUI.
