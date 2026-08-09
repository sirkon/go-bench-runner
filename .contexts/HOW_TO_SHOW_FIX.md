Refactor the rendering logic in the attached `matrix.go` file. The current implementation is broken because it incorrectly uses `bytes.Buffer` and manual string concatenation for layouts.

You must strictly rewrite the `RenderTable` and all adjacent rendering code to use ONLY the `://github.com` package for grid construction.

STRICT CONSTRAINT: The use of `bytes.Buffer`, `strings.Builder`, or manual string repetition for padding/borders inside the rendering logic is FORBIDDEN. Every single row and cell must be fed into a `table.New()` instance.

Apply these exact structural and style configurations:

1. System Metadata Block (Pre-table):
    - Render the environment block (os, arch, cpu, package) using a standard lipgloss style using lipgrall table.
    - Set a bottom margin of exactly 1 line using `.MarginBottom(1)`. This block is a separate string printed before the main table.

2. Table Initialization & Typography via `lipgloss/table`:
    - Initialize the grid using `t := table.New()`.
    - Headers Style: Pass the Column Headers (Specs) to `t.Headers(...)`. Apply an inherited style to all header cells that enforces italic text via `.StyleFunc` or header styles: `lipgloss.NewStyle().Italic(true).Padding(0, 1)`.
    - Rows Insertion: Feed all valid Group rows into `t.Row(...)` or `t.Rows(...)`.
    - First Column Style (Row Headers): For every row, the very first cell (the Group label) must be explicitly styled with bold text: `lipgloss.NewStyle().Bold(true).Padding(0, 1)`.

3. Pivot Cell Logic, Column Compactness, & TrueColor Shading:
    - Column Compactness: Before rendering, evaluate each Column (Spec). If BytesPerOp AND AllocsPerOp are exactly 0 across ALL rows for this specific column, switch this column to "Compact Mode".
    - In Compact Mode, render ONLY the human-readable duration value string (e.g., "1.07ms") without any prefixes or memory strings.
    - In Full Mode, render the text layout: `C:<NsPerOp> M:<BytesPerOp> A:<AllocsPerOp>`. The 'C:', 'M:', and 'A:' prefixes must be individually styled with a muted gray color using `lipgloss.Color("#7F7F7F")`.
    - Cell Performance Shading: Apply background or foreground styles to the entire metrics container cell text based on performance weights:
        * Weight [1.0, 1.05]: Bright green style (matching `style.happy`).
        * Weight (1.05, 1.5]: Default reset style.
        * Weight > 1.5: Bright red style (matching `style.failed`).

4. Validation Fallback Visuals:
    - If spec collision validation fails, clear the matrix pipeline, build a standard sequential flat list using a separate `table.New()` instance (with original or remapped "<group>/<spec>" names), and render it.
    - Directly underneath this fallback table, print the error block enclosed inside a dedicated lipgloss container with a bold, rounded red border: `.Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("9")).Padding(1)`.

Execute this refactoring by replacing the raw-string rendering code with clean, idiomatically structured `lipgloss/table` API calls. Do not touch the core map-filtering and parsing logic.
