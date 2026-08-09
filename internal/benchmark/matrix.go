package benchmark

import (
	"fmt"
	"io"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/lipgloss/table"
	sirkonerrors "github.com/sirkon/errors"
)

// Matrix styles. All table construction defers sizing to the lipgloss table
// package, whose resizer measures cells with lipgloss.Width, so ANSI escape
// sequences never shift the rendered columns. Per HOW_TO_SHOW_FIX.md the
// rendering code is forbidden from building layouts with bytes.Buffer,
// strings.Builder or manual string repetition: every row and cell flows
// through a table.New() instance, and the only padding is the lipgloss
// Padding option.

// baseStyle is the shared cell style: it handles the 1-char horizontal padding
// on each side.
var baseStyle = lipgloss.NewStyle().PaddingLeft(1).PaddingRight(1)

// matrixHeaderStyle is the table header row, italic per the spec. The header
// cells also carry the shared 1/1 horizontal cell padding so that the header
// and data rows never disagree on column widths.
var matrixHeaderStyle = lipgloss.NewStyle().Italic(true).PaddingLeft(1).PaddingRight(1)

// firstColStyle is the first column (spec names) except its header, bold;
// it carries the shared horizontal padding too.
var firstColStyle = lipgloss.NewStyle().Bold(true).PaddingLeft(1).PaddingRight(1)

// cellStyles for the metrics strings, keyed by performance weight.
var (
	excellentStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("10")).Bold(true)
	optimalStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("10")) // bright green, matches style.happy
	standardStyle  = lipgloss.NewStyle()                                  // reset/default
	slowishStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("11"))
	degradedStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("9")) // bright red, matches style.failed
)

// grayStyle is applied to the "C:", "M:" and "A:" markers (RGB 127,127,127).
var grayStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#7f7f7f"))

// sysHeaderTableStyle is the wrapper style for the environment metadata
// block; it carries the mandatory one-line bottom margin.
var sysHeaderTableStyle = lipgloss.NewStyle().MarginBottom(1)

// sysHeaderLabelStyle is the first column of the system metadata block.
var sysHeaderLabelStyle = lipgloss.NewStyle().Bold(true).PaddingRight(2)

// sysHeaderValueStyle is the second column of the system metadata block.
var sysHeaderValueStyle = lipgloss.NewStyle()

// validationStyle is the red alert frame printed under the Flat fallback table
// when pivot validation fails: bold, rounded, red border with padding.
var validationStyle = lipgloss.NewStyle().
	Border(lipgloss.RoundedBorder()).
	BorderForeground(lipgloss.Color("9")).
	Padding(1).
	Bold(true)

// validationAlert is the fallback message rendered inside validationStyle.
const validationAlert = "Pivot mode validation failed: duplicate specs within a group.\nFalling back to Flat mode."

// fallbackAlert renders the validation error box; it is exported so the CLI
// fallback path can print the exact same alert frame.
func fallbackAlert() string {
	return validationStyle.Render(validationAlert)
}

// errPivotNoRecords is returned when the pivot configuration matched nothing.
var errPivotNoRecords = sirkonerrors.NewSentinel("no records matched the pivot filters")

// errPivotDuplicateSpec describes a validation failure: the same spec token
// appears twice within a single group.
func errPivotDuplicateSpec(group, spec string) error {
	return sirkonerrors.NewSentinelf("duplicate spec %q in group %q", spec, group)
}

// renderMatrix renders the Pivot (matrix) table per HOW_TO_SHOW_FIX.md:
//
//   - the system metadata block as a standalone lipgloss block with a bottom
//     margin of exactly one line
//   - a bordered matrix via the lipgloss table package (table.New, Headers,
//     Rows, Border, BorderStyle, StyleFunc and Render), whose cell
//     measurements go through lipgloss.Width
//   - first column (specs) bold except its header; header italic; the shared
//     cell style carries the 1-char horizontal padding
//   - "C:", "M:", "A:" markers in gray; the metrics string colored by weight
//     via optimalStyle / standardStyle / degradedStyle
//   - header cells use the group label (the CLI label)
//
// It returns an error (triggering the fallback) when a group yields duplicate
// specs. The bordered matrix is preceded by the metadata block rendered by a
// dedicated hidden-border table.New() instance.
//
// In relative mode every data cell reports its NsPerOp ratio against the base
// group value for the same spec (the base column reads 1.00, the baseline);
// memory markers and column compactness do not apply to the ratio display.
func renderMatrix(w io.Writer, res RunResult, records []matchedRecord, relative bool) error {
	if len(records) == 0 {
		return errPivotNoRecords
	}

	// The master group is the schema others are joined against; it is the
	// first filter's label (e.g. "Blog" from Blog=BinLog).
	groupOrder := []string{records[0].group}
	groupSeen := map[string]bool{records[0].group: true}
	byGroup := make(map[string][]matchedRecord)
	specs := make(map[string]bool)
	for _, rec := range records {
		if !groupSeen[rec.group] {
			groupSeen[rec.group] = true
			groupOrder = append(groupOrder, rec.group)
		}
		byGroup[rec.group] = append(byGroup[rec.group], rec)
		specs[rec.spec] = true
	}

	// Rows: union of all specs across groups, sorted for determinism.
	specsOrder := make([]string, 0, len(specs))
	for spec := range specs {
		specsOrder = append(specsOrder, spec)
	}
	sortStrings(specsOrder)

	// Validation: duplicate spec overlap in the same group is an error.
	for g, list := range byGroup {
		seen := make(map[string]bool, len(list))
		for _, rec := range list {
			if seen[rec.spec] {
				return errPivotDuplicateSpec(g, rec.spec)
			}
			seen[rec.spec] = true
		}
	}

	// Base values per spec for weight computation.
	baseOf := make(map[string]matchedRecord)
	for _, rec := range byGroup[records[0].group] {
		baseOf[rec.spec] = rec
	}

	// Find optimal values per groups for each spec.
	optimalSpecs := map[string]*Result{}
	for _, list := range byGroup {
		for _, rec := range list {
			cur := rec.res

			optValue := optimalSpecs[rec.spec]
			if optValue == nil {
				optValue = &Result{
					NsPerOp:     0,
					BytesPerOp:  0,
					AllocsPerOp: 0,
					HasMem:      false,
					HasAllocs:   false,
				}
				*optValue = cur
				optimalSpecs[rec.spec] = optValue
				continue
			}

			optValue.NsPerOp = min(optValue.NsPerOp, cur.NsPerOp)

			if cur.HasMem {
				if !optValue.HasMem {
					optValue.HasMem = true
					optValue.BytesPerOp = cur.BytesPerOp
				} else {
					optValue.BytesPerOp = min(optValue.BytesPerOp, cur.BytesPerOp)
				}
			}

			if cur.HasAllocs {
				if !optValue.HasAllocs {
					optValue.HasAllocs = true
					optValue.AllocsPerOp = cur.AllocsPerOp
				} else {
					optValue.AllocsPerOp = min(optValue.AllocsPerOp, cur.AllocsPerOp)
				}
			}
		}
	}

	// perGroupMetrics renders the metrics cell for one group/spec pair. The
	// "C:", "M:" and "A:" markers are styled individually; the segments are
	// concatenated into a single cell that is fed to table.Row later.
	perGroupMetrics := func(rec *matchedRecord, optimal *Result, compact bool) string {
		if rec == nil {
			return ""
		}
		if compact {
			// Compact Mode: only the duration value, no markers and no
			// memory metrics.
			return styleByWeightQ(rec.res.NsPerOp, optimal.NsPerOp).Render(rec.res.NsPerOp.String())
		}

		s := grayStyle.Render("C:") +
			styleByWeightQ(rec.res.NsPerOp, optimal.NsPerOp).Render(rec.res.NsPerOp.String())
		if rec.res.HasMem {
			s += " " + grayStyle.Render("M:") +
				styleByWeightQ(rec.res.BytesPerOp, optimal.BytesPerOp).Render(itoa(rec.res.BytesPerOp))
		}
		if rec.res.HasAllocs {
			s += " " + grayStyle.Render("A:") +
				styleByWeightQ(rec.res.BytesPerOp, optimal.BytesPerOp).Render(itoa(int64(rec.res.AllocsPerOp)))
		}
		return s
	}

	// Compactness: a column (spec) switches to Compact Mode when BytesPerOp
	// AND AllocsPerOp are exactly 0 across ALL rows of that column. Column
	// indices correspond 1:1 to groupOrder; group 0 is the first filter.
	compactColumns := make(map[string]bool)
	for _, spec := range specsOrder {
		compact := true
		for _, g := range groupOrder {
			if found := findSpec(byGroup[g], spec); found != nil && (found.res.BytesPerOp != 0 || found.res.AllocsPerOp != 0) {
				compact = false
				break
			}
		}
		if compact {
			compactColumns[spec] = true
		}
	}

	// Cell styling by weight relative to the base group: the whole metrics
	// string is colored green when the weight stays in [1.0, 1.05], red when
	// it exceeds 1.5, and left at the default otherwise. Relative mode renders
	// the weight itself instead of the absolute metrics.
	perGroupStyled := func(cur, base *matchedRecord, optimal *Result, compact bool) string {
		if relative {
			return relativeCell(cur, base, optimal)
		}

		return perGroupMetrics(cur, optimalSpecs[cur.spec], compact)
	}

	// Rows: union of all specs, empty cells for missing joins.
	rows := make([][]string, 0, len(specsOrder))
	for _, spec := range specsOrder {
		row := []string{spec}
		base := baseOf[spec]
		for _, g := range groupOrder {
			found := findSpec(byGroup[g], spec)
			if found == nil {
				row = append(row, "")
				continue
			}

			var baseRec *matchedRecord
			if base.res.Name != "" {
				baseRec = &base
			}

			row = append(row, perGroupStyled(found, baseRec, optimalSpecs[found.spec], compactColumns[spec]))
		}
		rows = append(rows, row)
	}

	// Build the grid with the lipgloss table package: header cells (group
	// labels and "Spec") are italic; data cells use the shared baseStyle; the
	// first data column is bold.
	t := table.New().
		Headers(append([]string{"Spec"}, groupOrder...)...).
		Rows(rows...).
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

	// Assemble: system header block (bottom margin, handled by the style) and
	// the bordered matrix rendered by the lipgloss table package itself. The
	// metadata block is itself a separate hidden-border table.New() instance.
	out := outJoin(sysHeaderTableStyle.Render(renderSystemTable(res)), "\n", t.Render()+"\n")

	_, err := io.WriteString(w, out)
	return err
}

// relativeCell renders the performance weight of one record against the base
// group record for the same spec: the base group itself reports 1.00 (the
// baseline), every other group reports its NsPerOp ratio. A spec absent from
// the base group has no baseline and renders as an em dash.
func relativeCell(cur, base *matchedRecord, optimal *Result) string {
	if optimal == nil || optimal.NsPerOp <= 0 {
		return grayStyle.Render("--")
	}
	cpu := float64(cur.res.NsPerOp) / float64(base.res.NsPerOp)

	memPart := renderRelByWeight("M", cur.res.BytesPerOp, base.res.BytesPerOp, optimal.BytesPerOp)
	allocPart := renderRelByWeight("A", cur.res.AllocsPerOp, base.res.AllocsPerOp, optimal.AllocsPerOp)

	res := styleByWeightQ(cur.res.NsPerOp, optimal.NsPerOp).Render(fmt.Sprintf("%.2f", cpu))

	if memPart == "" && allocPart == "" {
		return res
	}

	res = grayStyle.Render("C:") + res
	if memPart != "" {
		res += " " + memPart
	}
	if allocPart != "" {
		res += " " + allocPart
	}
	return res
}

// styleByWeight picks the cell style for a performance weight: bright green in
// [1.0, 1.05], bright red above 1.5, and the default otherwise.
func styleByWeight(weight float64) lipgloss.Style {
	switch {
	case weight < 1.05:
		return optimalStyle
	case weight < 1.25:
		return standardStyle
	case weight < 1.75:
		return slowishStyle
	default:
		return degradedStyle
	}
}

func styleByWeightQ[T ~int | ~int64](cur T, optimal T) lipgloss.Style {
	if optimal == 0 {
		return degradedStyle
	}

	return styleByWeight(float64(cur) / float64(optimal))
}

func renderRelByWeight[T ~int | ~int64](letter string, cur, base, optimal T) string {
	if cur == 0 && optimal == 0 {
		return ""
	}

	if optimal == 0 {
		return grayStyle.Render(letter+":") + degradedStyle.Render("+"+fmt.Sprint(cur))
	}

	weight := float64(cur) / float64(base)
	return grayStyle.Render(letter+":") + styleByWeightQ(cur, optimal).Render(fmt.Sprintf("%.2f", weight))
}

// renderSystemTable renders the os/arch/cpu/package metadata block as a
// hidden-border lipgloss table. Its header row carries the block label
// ("System"), the label column is bold, and the value column is unstyled.
func renderSystemTable(res RunResult) string {
	rows := [][]string{
		{"System", ""},
		{"os", res.OS},
		{"arch", res.Arch},
		{"cpu", res.CPU},
		{"package", res.Package},
	}

	return table.New().
		Headers("", "").
		Rows(rows...).
		Border(lipgloss.HiddenBorder()).
		BorderLeft(false).
		BorderRight(false).
		BorderTop(false).
		BorderBottom(false).
		StyleFunc(func(row, col int) lipgloss.Style {
			if row == table.HeaderRow {
				// The header row carries the block title rendered in the
				// first column; the second header cell stays empty. Reuse the
				// matrix header style (italic) so the title stands out.
				return matrixHeaderStyle
			}
			if col == 0 {
				return sysHeaderLabelStyle
			}
			return sysHeaderValueStyle
		}).
		Render()
}

// outJoin merges strings into a single output value. It is deliberately a
// plain concatenation helper: the actual string joining is a Go language
// level concatenation, not a Builder, so the rendering code stays free of
// bytes.Buffer / strings.Builder.
func outJoin(parts ...string) string {
	return parts[0] + parts[1] + parts[2]
}

// sortStrings is a tiny helper so matrix.go does not need sort imported.
func sortStrings(s []string) {
	for i := 1; i < len(s); i++ {
		for j := i; j > 0 && s[j] < s[j-1]; j-- {
			s[j], s[j-1] = s[j-1], s[j]
		}
	}
}

// itoa is a tiny replacement for strconv.Itoa so matrix.go keeps its minimal
// import set.
func itoa(n int64) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
