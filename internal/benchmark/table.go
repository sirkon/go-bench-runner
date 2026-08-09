package benchmark

import (
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/lipgloss/table"
)

// filterEntry is a parsed "Label=Filter" pair from the configuration string.
type filterEntry struct {
	label  string
	filter *regexp.Regexp
	raw    string // the raw filter text, used for suffix-tolerant matching
}

// matchedRecord couples a collected result with the group/spec tokens it was
// matched against (if any).
type matchedRecord struct {
	res   Result
	group string
	spec  string
}

// configMode is the layout mode derived from the CLI filter string.
type configMode int

const (
	flatMode configMode = iota
	pivotMode
)

var (
	headerStyle = lipgloss.NewStyle().Bold(true)
	cellStyle   = lipgloss.NewStyle()
	warnStyle   = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("9")).
			Padding(1, 2).
			Bold(true)
	headerLabelStyle = lipgloss.NewStyle().Bold(true).PaddingRight(2)
	happyCellStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("10")) // bright green, matches style.happy
	failedCellStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("9"))  // bright red, matches style.failed
)

// ErrPivotFallback is returned by RenderTable when Pivot mode validation
// failed (duplicate spec overlap in a group) and the output already contains
// the filtered Flat rendering plus the red alert frame. Callers may inspect it
// to decide whether to terminate.
var ErrPivotFallback = fmt.Errorf("pivot mode validation failed: duplicate specs within a group")

// RenderTable renders the collected benchmark results in either Flat or Pivot
// layout mode depending on the provided configuration filter string. With no
// config, defaults to Flat mode and renders every collected result under its
// original name.
func RenderTable(res RunResult, cfg string) error {
	return renderTableTo(os.Stdout, res, cfg, false)
}

// RenderTableRelative renders the Pivot matrix in relative mode: every cell
// reports its NsPerOp ratio against the base group value for the same spec,
// so the base column reads 1.00. Relative mode is a Pivot-mode variant; when
// the configuration resolves to Flat mode it renders like RenderTable.
func RenderTableRelative(res RunResult, cfg string) error {
	return renderTableTo(os.Stdout, res, cfg, true)
}

// renderTableTo renders the results to the given writer; RenderTable (and
// RenderTableRelative) use os.Stdout. relative switches the Pivot matrix to
// ratio-based cells; Flat mode ignores it.
func renderTableTo(w io.Writer, res RunResult, cfg string, relative bool) error {
	ccfg, err := parseConfig(cfg)
	if err != nil {
		return err
	}

	// Match results against the filters.
	records := make([]matchedRecord, 0, len(res.Results))
	for _, r := range res.Results {
		group, spec, ok := matchFilter(r.Name, ccfg.filters)
		if ok {
			records = append(records, matchedRecord{res: r, group: group, spec: spec})
		}
	}

	if ccfg.mode == flatMode {
		return renderFlat(w, res, records)
	}

	// Pivot mode: LEFT OUTER JOIN against the fixed Base group schema.
	// Validation failure (duplicate spec overlap in a group) falls back to
	// the filtered Flat rendering plus a red alert frame.
	if err := renderMatrix(w, res, records, relative); err != nil {
		renderFlat(w, res, records)
		fmt.Fprintln(w)
		fmt.Fprintln(w, fallbackAlert())
		return ErrPivotFallback
	}

	return nil
}

// parseConfig parses the "Label=Filter:Label=Filter" configuration string.
// With an empty config it defaults to Flat mode. Otherwise the first entry
// "Base" is the master group and Pivot mode is requested.
func parseConfig(cfg string) (renderConfig, error) {
	rc := renderConfig{mode: flatMode}
	if strings.TrimSpace(cfg) == "" {
		return rc, nil
	}

	for _, pair := range strings.Split(cfg, ":") {
		if strings.TrimSpace(pair) == "" {
			continue
		}
		label, filter, ok := strings.Cut(pair, "=")
		if !ok || strings.TrimSpace(label) == "" || strings.TrimSpace(filter) == "" {
			continue
		}
		filterText := strings.TrimSpace(filter)
		re, err := compileFilter(filterText)
		if err != nil {
			return renderConfig{}, fmt.Errorf("invalid filter %q: %w", filter, err)
		}
		rc.filters = append(rc.filters, filterEntry{label: strings.TrimSpace(label), filter: re, raw: filterText})
	}

	// The first filter is the master group. When the configuration carries
	// more than one group (or an explicit "Base="), pivot mode is engaged and
	// the first group is the master schema to join others against.
	if len(rc.filters) > 0 && (len(rc.filters) > 1 || rc.filters[0].label == "Base") {
		rc.mode = pivotMode
	}

	return rc, nil
}

// renderConfig is the parsed configuration used to render the results.
type renderConfig struct {
	filters []filterEntry
	mode    configMode
}

// compileFilter builds the adaptive regexp for a filter. If the filter already
// carries explicit (?P<group> and (?P<spec> named groups it is used directly;
// otherwise it is wrapped so the filter text becomes the group and everything
// after the first "/" becomes the spec.
func compileFilter(filter string) (*regexp.Regexp, error) {
	if strings.Contains(filter, "(?P<group>") && strings.Contains(filter, "(?P<spec>") {
		return regexp.Compile(filter)
	}
	return regexp.Compile("^(?P<group>" + regexp.QuoteMeta(filter) + ")/(?P<spec>.+)$")
}

// matchFilter matches a benchmark name against the parsed filters. It returns
// the group and spec tokens when the name matched one of the filters.
func matchFilter(name string, filters []filterEntry) (group, spec string, ok bool) {
	// Split the benchmark name into its group (the part before the first "/")
	// and its spec. The group is expected to look like "Benchmark<something>".
	groupPart, specPart, has := strings.Cut(name, "/")
	_ = has

	for _, f := range filters {
		// Preferred: use the filter's own regular expression verbatim (the
		// spec's adaptive regex "^(?P<group><filter>)/(?P<spec>.+)$" and any
		// explicit (?P<group>/…(?P<spec>…)).
		if m := f.filter.FindStringSubmatch(name); m != nil {
			gi := f.filter.SubexpIndex("group")
			si := f.filter.SubexpIndex("spec")
			if gi >= 0 && si >= 0 {
				// The matched group is the actual benchmark group; the CLI
				// label is used for display. Both are returned so the caller
				// can pick: the label for the column, the matched group for
				// join semantics.
				return f.label, m[si], true
			}
		}

		// Fallback: suffix-tolerant match. The filter (e.g. "BinLog") is
		// expected to be a suffix of the benchmark group ("BenchmarkBinLog").
		// The group token reported is the CLI label.
		if f.raw != "" && strings.HasSuffix(groupPart, f.raw) && specPart != "" {
			return f.label, specPart, true
		}
	}
	return "", "", false
}

// renderFlat renders the Flat table: a sequential list of every collected
// result. Names that matched a filter are displayed as "<group>/<spec>".
func renderFlat(w io.Writer, res RunResult, records []matchedRecord) error {
	groupOf := make(map[string]string)
	specOf := make(map[string]string)
	for _, rec := range records {
		groupOf[rec.res.Name] = rec.group
		specOf[rec.res.Name] = rec.spec
	}

	headers := []string{"Benchmark Name", "Iters", "Time/Op", "Mem Bytes/Op", "Allocs/Op"}
	rows := make([][]string, 0, len(res.Results))
	for _, r := range res.Results {
		name := r.Name
		if g, ok := groupOf[r.Name]; ok && specOf[r.Name] != "" {
			name = g + "/" + specOf[r.Name]
		}
		rows = append(rows, []string{
			name,
			fmt.Sprintf("%d", r.Iterations),
			time.Duration(r.NsPerOp).String(),
			fmt.Sprintf("%d", r.BytesPerOp),
			fmt.Sprintf("%d", r.AllocsPerOp),
		})
	}

	t := table.New().
		Rows(rows...).
		Headers(headers...).
		Border(lipgloss.NormalBorder()).
		BorderStyle(lipgloss.NewStyle().Foreground(lipgloss.Color("#7F7F7F"))).
		StyleFunc(func(row, col int) lipgloss.Style {
			if row == table.HeaderRow {
				return matrixHeaderStyle
			}
			if col == 0 {
				return firstColStyle
			}
			return baseStyle
		})

	fmt.Println(t.Render())

	return nil
}

// renderFlatTable renders a column-aligned table with lipgloss padding, using
// lipgloss.Width so ANSI sequences never shift the alignment.
func renderFlatTable(headers []string, rows [][]string) string {
	widths := make([]int, len(headers))
	for i, h := range headers {
		widths[i] = lipgloss.Width(h)
	}
	for _, row := range rows {
		for i, cell := range row {
			if w := lipgloss.Width(cell); w > widths[i] {
				widths[i] = w
			}
		}
	}

	var lines []string
	lines = append(lines, joinRow(headers, widths, headerStyle))
	for _, row := range rows {
		lines = append(lines, joinRow(row, widths, cellStyle))
	}
	return strings.Join(lines, "\n") + "\n"
}

// joinRow pads each cell to the column width and joins them with two spaces.
func joinRow(cells []string, widths []int, st lipgloss.Style) string {
	padded := make([]string, 0, len(cells))
	for i, c := range cells {
		w := widths[i]
		if pad := w - lipgloss.Width(c); pad > 0 {
			c = st.Render(c + strings.Repeat(" ", pad))
		} else {
			c = st.Render(c)
		}
		padded = append(padded, c)
	}
	return strings.Join(padded, "  ")
}

// renderSystemHeader renders the compact metadata block (os, arch, cpu,
// package) with a bold label column.
func renderSystemHeader(res RunResult) string {
	rows := [][2]string{
		{"os", res.OS},
		{"arch", res.Arch},
		{"cpu", res.CPU},
		{"package", res.Package},
	}

	var sb strings.Builder
	for _, r := range rows {
		sb.WriteString(headerLabelStyle.Render(r[0]))
		sb.WriteString(r[1])
		sb.WriteString("\n")
	}
	return strings.TrimSuffix(sb.String(), "\n")
}

// findSpec returns the record of the given spec inside a group, or nil.
func findSpec(group []matchedRecord, spec string) *matchedRecord {
	for i := range group {
		if group[i].spec == spec {
			return &group[i]
		}
	}
	return nil
}
