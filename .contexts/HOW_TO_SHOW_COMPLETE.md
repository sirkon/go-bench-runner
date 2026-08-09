Update the implementation in `matrix.go` in the `benchmark` package to implement an advanced table renderer supporting both Flat and Pivot layout modes based on the following requirements:

1. Unified System Header (Pre-pended to both modes):
    - Before rendering any data table, prepend a clean, compact metadata block showing environment and hardware details.
    - Extract these parameters (using Go's `runtime` package or parsing the initial Go test output stream):
      os:      <Operating System Name/Distro>
      arch:    <System Architecture>
      cpu:     <Processor Model Name / Brand String>
      package: <Package / Microarchitecture details, or fallback gracefully>
    - Set a bottom margin of exactly 1 line after this block using `.MarginBottom(1)`.

2. CLI Mode Switching & Filtering Rules:
    - Parse the provided configuration filter string (e.g., "Base=BaseFilter:Group1=Group1Filter") to separate display labels from benchmark filters. "Base" is the case-sensitive Master group.
    - If NO configuration filter string is provided via CLI:
        * Default strictly to "Flat Mode" and render ALL collected benchmark results with original names.
    - If a configuration filter string IS provided:
        * Map `Result.Name` against the parsed filters using an adaptive regex matching strategy (if a filter contains explicit `(?P<group>` and `(?P<spec>`, use it directly; otherwise compile: "^(?P<group>" + regexp.QuoteMeta(filter) + ")/(?P<spec>.+)$").
        * For "Pivot Mode": Build the 2D grid containing ONLY the records that successfully passed the filters. Completely exclude any unmatched benchmark results.
        * For "Flat Mode" (triggered as a Fallback if Pivot mode fails validation due to spec overlaps): Render ALL collected benchmark results. If a record passed one of the filters, format its displayed name in the table as "<group>/<spec>". Otherwise, render its original `Result.Name`.
    - Fallback Trigger: If validation fails due to duplicate spec overlaps in the same group, print the results using the filtered Flat Mode first, render a bright red alert frame using `://github.com` or lipgloss, and call `os.Exit(1)`.

3. Typography & Table Structure Rules (via Lipgloss):
    - DO NOT calculate cell padding or column widths manually using `fmt.Sprintf` padding flags.
    - Table Headers: All column header cells (in both Flat and Pivot modes) must be styled with italic text (`.Italic(true)`).
    - First Column (Row Headers): The first column of the table (containing Group names or Benchmark names), excluding the header cell itself, must be styled with bold text (`.Bold(true)`).
    - Base Cell Padding: Define a shared cell style with explicitly controlled side paddings: `.PaddingLeft(1).PaddingRight(1)`.
    - Layout Math: Wrap all width calculations strictly around `lipgloss.Width(cellText)` so hidden ANSI codes do not break alignment.

4. Mode A: Flat Table Layout (Default / Fallback Mode)
    - Render a sequential flat list of all collected benchmark results as a structured terminal table using the `://github.com` package:

      | Benchmark Name | Iters | Ns/Op | Mem Bytes/Op | Allocs/Op |
    - Format values cleanly: convert Ns/Op using `time.Duration(NsPerOp).String()`.

5. Mode B: Pivot Table Layout (Matrix Mode with Compact Columns)
    - Enforce "LEFT OUTER JOIN" against the fixed Base group schema: column schemas are strictly locked to the Specs present in the "Base" row.
    - Column Compactness Check: For each Column (Spec), check all valid rows. If BytesPerOp AND AllocsPerOp are exactly 0 across ALL rows for this specific column, switch this column to "Compact Mode".
    - In Compact Mode, do not display the 'C:', 'M:', or 'A:' components, and do not show memory metrics. Instead, render ONLY the human-readable duration value itself (e.g., "1.07ms", "181.4ns") without any trailing "ns/op" literal or gray prefixes.
    - If at least one row in the column has non-zero memory metrics, render the full metrics layout: `C:<NsPerOp> M:<BytesPerOp> A:<AllocsPerOp>`. Explicitly style the 'C:', 'M:', and 'A:' prefixes with a muted gray color using `lipgloss.Color("#7F7F7F")`.
    - Apply performance tier colorizing to the final text container of the cell based on calculated weights against the column's minimum Ns/Op:
        * Weight [1.0, 1.05]: Bright green style (matching `style.happy`).
        * Weight (1.05, 1.5]: Default reset/white style (no color).
        * Weight > 1.5: Bright red style (matching `style.failed`).

6. Validation Fallback Visuals:
    - If validation fails, render the Flat mode lipgloss table first. Directly underneath it, print the error box using a dedicated lipgloss style with a bold, rounded red border: `.Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("9")).Padding(1)`.

7. Testing Requirements:
    - Write synchronous unit tests in `benchmark_test.go` without using channels or separate goroutines.
    - Implement `TestFlatTableRendering` to verify sequential layout alignment, italic headers, bold first column, and correct "<group>/<spec>" name remapping.
    - Implement `TestPivotMatrixAlignment` to verify that ONLY filtered records are rendered in matrix mode, row anchoring works, and that a column where all memory metrics are zero automatically condenses to the single duration value (drops gray prefixes).
    - Implement `TestPivotMatrixValidationFallback` to guarantee that spec collisions accurately trigger the remapped flat table rendering followed by the red error box execution path.
