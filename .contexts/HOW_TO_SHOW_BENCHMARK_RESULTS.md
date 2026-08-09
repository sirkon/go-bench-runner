Create or update files in the `benchmark` package to implement an advanced table renderer supporting both Flat and Pivot layout modes based on the following requirements:

1. Unified System Header (Pre-pended to both modes):
   - Before rendering any data table, prepend a clean, compact metadata block showing environment and hardware details.
   - Extract these parameters (using Go's `runtime` package or parsing the initial Go test output stream):
     os:      <Operating System Name/Distro>
     arch:    <System Architecture>
     cpu:     <Processor Model Name / Brand String>
     package: <Package / Microarchitecture details, or fallback gracefully>
   - Leave exactly one blank line between this system block and the data table below.

2. CLI Mode Switching & Filtering Rules:
   - Parse the provided configuration filter string (e.g., "Base=BaseFilter:Group1=Group1Filter") to separate display labels from benchmark filters. "Base" is the case-sensitive Master group.
   - If NO configuration filter string is provided via CLI:
      * Default strictly to "Flat Mode".
      * Render ALL collected benchmark results.
      * Keep original benchmark names as `Result.Name`.
   - If a configuration filter string IS provided:
      * Map `Result.Name` against the parsed filters using an adaptive regex matching strategy (if a filter contains explicit `(?P<group>` and `(?P<spec>`, use it directly; otherwise compile: "^(?P<group>" + regexp.QuoteMeta(filter) + ")/(?P<spec>.+)$").
      * If a benchmark matches a filter, resolve its Group and Spec tokens.
      * For "Pivot Mode": Build the 2D grid containing ONLY the records that successfully passed the filters. Completely exclude any unmatched benchmark results.
      * For "Flat Mode" (Default when no filters exist, OR triggered as a Fallback if Pivot mode fails validation due to spec overlaps): Render ALL collected benchmark results. However, if a record passed one of the filters, format its displayed name in the table as "<group>/<spec>". If it didn't match any filter, render its original `Result.Name`.
   - Fallback Trigger: If validation fails due to duplicate spec overlaps in the same group, print the results using the filtered Flat Mode first, render a bright red alert frame using `://github.com`, and call `os.Exit(1)`.

3. Mode A: Flat Table Layout (Default / Fallback Mode)
    - Render a sequential flat list of all collected benchmark results as a structured terminal table using the `://github.com` package (or clean manual lipgloss string padding).
    - The table must strictly match this column layout topology:

      | Benchmark Name | Iters | Ns/Op | Mem Bytes/Op | Allocs/Op |
    - Format values cleanly: convert Ns/Op using `time.Duration(NsPerOp).String()`.
    - Apply a clean layout style using [lipgloss](github.com/charmbracelet/lipgloss), ensuring perfect column alignment where formatting does not break due to name lengths. Remapped names must follow the "<group>/<spec>" rule if matched.

4. Mode B: Pivot Table Layout (Matrix Mode)
    - Enforce "LEFT OUTER JOIN" against the fixed Base group schema as defined.
    - For rendering the 2D grid structure, utilize `lipgloss` to define table border styles and cell padding.
    - Compactly format matrix cells as: `C:<NsPerOp> M:<BytesPerOp> A:<AllocsPerOp>`.
    - To apply threshold performance colorizing, use lipgloss foreground color attributes (`lipgloss.NewStyle().Foreground(...)`) instead of raw escape codes:
        * Weight [1.0, 1.05]: Bright green style (matching `style.happy`).
        * Weight (1.05, 1.5]: Default style / no coloring.
        * Weight > 1.5: Bright red style (matching `style.failed`).

5. Grid Layout & Advanced Lipgloss Rendering:
    - Before rendering data, prepend the compact metadata block (os, arch, cpu, package) formatted cleanly via a lipgloss style.
    - CRITICAL LAYOUT RULE: All dynamic padding, border injections, and cell width calculations must strictly leverage `lipgloss` functions (such as `lipgloss.Width()` or style padding options). This prevents invisible ANSI escape sequences from shifting cell widths, eliminating broken text layouts in the terminal.
    - For the Overlap Validation Failure fallback: render the Flat table first, then render the error box using a dedicated lipgloss style with a bold red border (`.Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("9"))`), a customized padding, and bold text, before executing `os.Exit(1)`.

