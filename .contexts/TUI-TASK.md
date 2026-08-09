Create a new file `tui.go` in the `benchmark` package to implement an interactive Terminal User Interface (TUI) using the `://github.com` and `://github.com` frameworks.

STRICT ARCHITECTURAL CONSTRAINT: Do not modify, inline, duplicate, or rewrite the existing table rendering, metrics formatting, cell coloring, or zero-baseline fallback/delta math inside `matrix.go` or `table.go`. The TUI component must act strictly as a pure, reactive controller wrapper that calls your pre-existing string-based render functions.

1. Model State Architecture:
    - Define a `TuiModel` struct containing exactly:
        * `results RunResult`: The complete snapshot of collected benchmark data.
        * `configStr string`: The active CLI layout mapping configuration.
        * `isPivot bool`: State flag tracking current layout mode (defaults to true / starts in Matrix mode).
        * `isRelative bool`: State flag tracking metrics mode (defaults to false / starts in Absolute mode).
        * `showSystem bool`: State flag tracking environment metadata block visibility (defaults to true).
        * `filterInput textinput.Model`: Component instance handling interactive typing.
        * `isEditing bool`: State flag tracking focus management (defaults to false).
        * `validationError string`: String container to gracefully store dynamic parsing or duplicate spec collision errors.

2. Bubble Tea Elm Lifecycle Implementation (`Update` method):
    - `Init() tea.Cmd`: Simply return `nil` since data collection is already complete.
    - `Update(msg tea.Msg) (tea.Model, tea.Cmd)`:
        * Process `tea.KeyMsg` input events depending on the current `isEditing` focus state:

        * When `isEditing` is FALSE (Standard View Mode):
            - Key `q` or `ctrl+c`: Immediately return `tea.Quit`.
            - Key `m` or `M`: Toggle the `isPivot` state (hot-swap between Matrix/Pivot and Flat layouts instantly).
            - Key `r` or `R`: Toggle the `isRelative` state (hot-swap between Relative ratios and Absolute metrics).
            - Key `s` or `S`: Toggle the `showSystem` state to reveal or hide the system environment block.
            - Key `e` or `E`: Set `isEditing = true`, clear `validationError`, and invoke `m.filterInput.Focus()`.

        * When `isEditing` is TRUE (Interactive Filter Constructor Mode):
            - Key `Esc` or `Enter`: Blur the input field (`m.filterInput.Blur()`) and set `isEditing = false`.
            - All other keystrokes must be piped directly into the input component: `m.filterInput, cmd = m.filterInput.Update(msg)`.
            - Dynamic Recalculation: On every single keystroke, capture the temporary value from `m.filterInput.Value()`. Pass it straight to the internal evaluation pipeline (`parseConfig` and duplicate spec overlap routines).
              a) If validation passes: instantly clear `validationError` and update the internal configuration layout state on the fly. The underlying grid must update reactively.
              b) If validation fails (regex error or duplicate spec detected): DO NOT call os.Exit(1). Instead, store the text error inside `validationError` to keep the UI from crashing.

3. Reactive View Composition (`View` method):
    - Dynamically build and compile the final screen string:
        * If `showSystem` is true, render the unified system metadata block followed by a newline.
        * Render the active table layout based on toggles: if `isPivot` is true, invoke your matrix renderer passing the current `isRelative` flag. If false, invoke your sequential Flat table renderer.
        * If `isEditing` is true, append the active text input row at the bottom.
        * If `validationError` is not empty, style the input line using lipgloss to indicate an invalid filter state (e.g., red tint or border) and render the specific warning error message directly underneath it.
        * Render a clean, muted footer line at the absolute bottom using lipgloss, dynamically swapping options based on mode:
            - Standard Mode:  "\n\n [m] layout | [r] relative | [s] system | [e] edit filters | [q] quit"
            - Editing Mode:   "\n\n [Enter/Esc] apply filters | typing dynamically compiles and filters the grid..."

4. Alternative Buffer Execution Hook:
    - Implement an exported function `RunTuiApp(res RunResult, initialConfig string) error` that mounts the initial model, sets up `tea.NewProgram(model, tea.WithAltScreen())`, and runs it. Cleanly return any terminal initialization or runtime framework errors.
