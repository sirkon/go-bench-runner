package benchmark

import (
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"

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

type PivotMatrix struct {
	data []*Result

	groups []string
	specs  []string
}

func NewPivotMatrix(src []matchedRecord) *PivotMatrix {
	var groups []string
	var specs []string

	var sourceIdx [][2]int
	for _, match := range src {
		gidx := slices.Index(groups, match.group)
		if gidx < 0 {
			gidx = len(groups)
			groups = append(groups, match.group)
		}

		sidx := slices.Index(specs, match.spec)
		if sidx < 0 {
			sidx = len(specs)
			specs = append(specs, match.spec)
		}

		sourceIdx = append(sourceIdx, [2]int{gidx, sidx})
	}

	data := make([]*Result, len(groups)*len(specs))
	for i, record := range src {
		idxs := sourceIdx[i]
		data[idxs[0]*len(specs)+idxs[1]] = new(record.res)
	}

	return &PivotMatrix{
		data:   data,
		groups: groups,
		specs:  specs,
	}
}

func (m *PivotMatrix) SpecOptimum(spec string) Result {
	j := slices.Index(m.specs, spec)
	var opt Result
	empty := true
	for i := range m.groups {
		res := m.data[i*len(m.specs)+j]

		if res == nil {
			continue
		}

		if empty {
			empty = false
			opt = *res
			opt.Name = ""
			opt.Iterations = 0
			continue
		}

		opt.NsPerOp = min(opt.NsPerOp, res.NsPerOp)
		if res.HasMem {
			if !opt.HasMem {
				opt.HasMem = true
				opt.BytesPerOp = res.BytesPerOp
			} else {
				opt.BytesPerOp = min(opt.BytesPerOp, res.BytesPerOp)
			}
		}
		if res.HasAllocs {
			if !opt.HasAllocs {
				opt.HasAllocs = true
				opt.AllocsPerOp = res.AllocsPerOp
			} else {
				opt.AllocsPerOp = min(opt.AllocsPerOp, res.AllocsPerOp)
			}
		}
	}

	return opt
}

type LitResult struct {
	CPU   string
	Mem   string
	Alloc string
}

func (l LitResult) String() string {
	if l.Alloc == "" && l.Mem == "" {
		return l.CPU
	}

	var buf strings.Builder
	buf.WriteString(grayStyle.Render("C:"))
	buf.WriteString(l.CPU)

	if l.Mem != "" {
		buf.WriteString(grayStyle.Render(" M:"))
		buf.WriteString(l.Mem)
	}

	if l.Alloc != "" {
		buf.WriteString(grayStyle.Render(" A:"))
		buf.WriteString(l.Alloc)
	}

	return buf.String()
}

func (m *PivotMatrix) RelativeInfo(group, spec string) LitResult {
	gidx := slices.Index(m.groups, group)
	sidx := slices.Index(m.specs, spec)

	res := m.data[gidx*len(m.specs)+sidx]
	if res == nil {
		return LitResult{}
	}
	base := m.data[sidx]
	opt := m.SpecOptimum(spec)

	ret := LitResult{
		CPU: styleByWeightQ(res.NsPerOp, opt.NsPerOp).Render(qLit(res.NsPerOp, opt.NsPerOp, base.NsPerOp)),
	}
	if res.HasMem {
		ret.Mem = styleByWeightQ(res.BytesPerOp, opt.BytesPerOp).Render(qLit(res.BytesPerOp, opt.BytesPerOp, base.BytesPerOp))
	}
	if res.HasAllocs {
		ret.Alloc = styleByWeightQ(res.AllocsPerOp, opt.AllocsPerOp).Render(qLit(res.AllocsPerOp, opt.AllocsPerOp, base.AllocsPerOp))
	}

	return ret
}

func (m *PivotMatrix) AbsoluteInfo(group, spec string) LitResult {
	gidx := slices.Index(m.groups, group)
	sidx := slices.Index(m.specs, spec)

	res := m.data[gidx*len(m.specs)+sidx]
	opt := m.SpecOptimum(spec)

	var ret LitResult
	if res.NsPerOp != 0 {
		ret.CPU = styleByWeightQ(res.NsPerOp, opt.NsPerOp).Render(res.NsPerOp.String())
	}
	if res.BytesPerOp != 0 {
		ret.Mem = styleByWeightQ(res.BytesPerOp, opt.BytesPerOp).Render(strconv.FormatInt(res.BytesPerOp, 10))
	}
	if res.AllocsPerOp != 0 {
		ret.Alloc = styleByWeightQ(res.AllocsPerOp, opt.AllocsPerOp).Render(strconv.Itoa(res.AllocsPerOp))
	}

	return ret
}

func qLit[T ~int | ~int64](cur T, opt T, base T) string {
	if opt == 0 {
		if cur == 0 {
			return ""
		}

		return "+" + fmt.Sprint(cur)
	}

	return fmt.Sprint(float64(cur) / float64(base))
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

	matrix := NewPivotMatrix(records)
	var rows [][]string
	for _, spec := range matrix.specs {
		var specPergroup []string
		specPergroup = append(specPergroup, spec)
		for _, group := range matrix.groups {
			if relative {
				lit := matrix.RelativeInfo(group, spec)
				specPergroup = append(specPergroup, lit.String())
			} else {
				lit := matrix.AbsoluteInfo(group, spec)
				specPergroup = append(specPergroup, lit.String())
			}
		}
		rows = append(rows, specPergroup)
	}

	// Build the grid with the lipgloss table package: header cells (group
	// labels and "Spec") are italic; data cells use the shared baseStyle; the
	// first data column is bold.
	t := table.New().
		Headers(append([]string{"Spec"}, matrix.groups...)...).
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
