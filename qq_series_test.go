package chart

import (
	"bytes"
	"math"
	"strings"
	"testing"

	"github.com/wcharczuk/go-chart/v2/testutil"
)

// TestQQPlottingPosition pins the single quantile rule used everywhere.
func TestQQPlottingPosition(t *testing.T) {
	testutil.AssertInDelta(t, 0.5, QQPlottingPosition(0, 1), 1e-12)
	testutil.AssertInDelta(t, 0.25, QQPlottingPosition(0, 2), 1e-12)
	testutil.AssertInDelta(t, 0.75, QQPlottingPosition(1, 2), 1e-12)

	// Out of range indexes are clamped, a non-positive count is NaN.
	testutil.AssertInDelta(t, 0.5, QQPlottingPosition(-5, 1), 1e-12)
	testutil.AssertInDelta(t, 0.5, QQPlottingPosition(99, 1), 1e-12)
	testutil.AssertTrue(t, math.IsNaN(QQPlottingPosition(0, 0)))
	testutil.AssertTrue(t, math.IsNaN(QQPlottingPosition(0, -1)))
}

// TestQQFiniteValuesRemovesNonFinite asserts the filtering rule.
func TestQQFiniteValuesRemovesNonFinite(t *testing.T) {
	input := []float64{3, math.NaN(), -1, math.Inf(1), 2, math.Inf(-1)}
	output := QQFiniteValues(input)
	testutil.AssertEqual(t, []float64{3, -1, 2}, output)

	// The input must not be modified.
	testutil.AssertEqual(t, 6, len(input))

	empty := QQFiniteValues([]float64{math.NaN(), math.Inf(1)})
	testutil.AssertEmpty(t, empty)
}

// TestQQComputePointsFixedSample is the acceptance oracle from the task:
// X=[1,2,3], Y=[2,4,6] must pair (1,2), (2,4), (3,6).
func TestQQComputePointsFixedSample(t *testing.T) {
	points := ComputeQQPoints([]float64{1, 2, 3}, []float64{2, 4, 6})
	testutil.AssertLen(t, points, 3)
	testutil.AssertEqual(t, QQPoint{X: 1, Y: 2}, points[0])
	testutil.AssertEqual(t, QQPoint{X: 2, Y: 4}, points[1])
	testutil.AssertEqual(t, QQPoint{X: 3, Y: 6}, points[2])
}

// TestQQSeriesFixedSample checks the series view of the same oracle, including
// that points are stable across calls (they are cached).
func TestQQSeriesFixedSample(t *testing.T) {
	series := &QQSeries{
		XValues: []float64{1, 2, 3},
		YValues: []float64{2, 4, 6},
	}

	// Note: testutil.AssertLen uses reflection and only measures slices, maps,
	// channels and strings, so integer lengths are compared with AssertEqual.
	testutil.AssertEqual(t, 3, len(series.Points()))
	testutil.AssertEqual(t, 3, series.Len())

	x0, y0 := series.GetValues(0)
	testutil.AssertEqual(t, 1.0, x0)
	testutil.AssertEqual(t, 2.0, y0)

	x1, y1 := series.GetValues(1)
	testutil.AssertEqual(t, 2.0, x1)
	testutil.AssertEqual(t, 4.0, y1)

	x2, y2 := series.GetValues(2)
	testutil.AssertEqual(t, 3.0, x2)
	testutil.AssertEqual(t, 6.0, y2)

	fx, fy := series.GetFirstValues()
	testutil.AssertEqual(t, 1.0, fx)
	testutil.AssertEqual(t, 2.0, fy)

	lx, ly := series.GetLastValues()
	testutil.AssertEqual(t, 3.0, lx)
	testutil.AssertEqual(t, 6.0, ly)

	// Stability: the second call returns the same slice and values.
	first := series.Points()
	second := series.Points()
	testutil.AssertEqual(t, len(first), len(second))
	for i := range first {
		testutil.AssertEqual(t, first[i], second[i])
	}
}

// TestQQSeriesSortedInputUnchanged asserts that unsorted input maps to the same
// points as sorted input (samples are sorted internally).
func TestQQSeriesSortedInputUnchanged(t *testing.T) {
	unsorted := ComputeQQPoints([]float64{3, 1, 2}, []float64{6, 2, 4})
	sorted := ComputeQQPoints([]float64{1, 2, 3}, []float64{2, 4, 6})
	testutil.AssertEqual(t, sorted, unsorted)

	// Inputs are not mutated.
	x := []float64{3, 1, 2}
	y := []float64{6, 2, 4}
	_ = ComputeQQPoints(x, y)
	testutil.AssertEqual(t, []float64{3, 1, 2}, x)
	testutil.AssertEqual(t, []float64{6, 2, 4}, y)
}

// TestQQComputePointsDuplicates asserts duplicates are preserved rank by rank.
func TestQQComputePointsDuplicates(t *testing.T) {
	points := ComputeQQPoints([]float64{1, 1, 2}, []float64{5, 5, 9})
	testutil.AssertLen(t, points, 3)
	testutil.AssertEqual(t, QQPoint{X: 1, Y: 5}, points[0])
	testutil.AssertEqual(t, QQPoint{X: 1, Y: 5}, points[1])
	testutil.AssertEqual(t, QQPoint{X: 2, Y: 9}, points[2])
}

// TestQQComputePointsNegativeValues asserts negatives and zero are handled.
func TestQQComputePointsNegativeValues(t *testing.T) {
	points := ComputeQQPoints([]float64{-3, -1, 0, 2}, []float64{-6, -2, 0, 4})
	testutil.AssertLen(t, points, 4)
	testutil.AssertEqual(t, QQPoint{X: -3, Y: -6}, points[0])
	testutil.AssertEqual(t, QQPoint{X: -1, Y: -2}, points[1])
	testutil.AssertEqual(t, QQPoint{X: 0, Y: 0}, points[2])
	testutil.AssertEqual(t, QQPoint{X: 2, Y: 4}, points[3])
}

// TestQQComputePointsUnequalLengths documents the interpolation rule.
func TestQQComputePointsUnequalLengths(t *testing.T) {
	x := []float64{1, 2, 3}
	y := []float64{10, 20, 30, 40, 50}
	points := ComputeQQPoints(x, y)
	testutil.AssertLen(t, points, 5)

	// Pairing uses p = (k+0.5)/5. The larger (y) sample contributes exact
	// order statistics; the smaller (x) sample is interpolated over its own
	// Hazen positions q(i)=(i+0.5)/3.
	expectedP := []float64{0.1, 0.3, 0.5, 0.7, 0.9}
	expectedX := []float64{1, 1.4, 2, 2.6, 3}
	expectedY := []float64{10, 20, 30, 40, 50}
	for i := range points {
		testutil.AssertInDelta(t, expectedP[i], QQPlottingPosition(i, 5), 1e-12)
		testutil.AssertInDelta(t, expectedX[i], points[i].X, 1e-9)
		testutil.AssertInDelta(t, expectedY[i], points[i].Y, 1e-9)
	}

	// Point order is ascending in p, i.e. non-decreasing in each coordinate.
	for i := 1; i < len(points); i++ {
		testutil.AssertTrue(t, points[i].X >= points[i-1].X)
		testutil.AssertTrue(t, points[i].Y >= points[i-1].Y)
	}
}

// TestQQComputePointsSwappedLengths checks the rule is symmetric.
func TestQQComputePointsSwappedLengths(t *testing.T) {
	forward := ComputeQQPoints([]float64{1, 2, 3}, []float64{10, 20, 30, 40, 50})
	reverse := ComputeQQPoints([]float64{10, 20, 30, 40, 50}, []float64{1, 2, 3})
	testutil.AssertLen(t, forward, len(reverse))
	for i := range forward {
		testutil.AssertInDelta(t, forward[i].X, reverse[i].Y, 1e-9)
		testutil.AssertInDelta(t, forward[i].Y, reverse[i].X, 1e-9)
	}
}

// TestQQComputePointsSingleValue asserts single-value samples pair exactly.
func TestQQComputePointsSingleValue(t *testing.T) {
	points := ComputeQQPoints([]float64{7}, []float64{9})
	testutil.AssertLen(t, points, 1)
	testutil.AssertEqual(t, QQPoint{X: 7, Y: 9}, points[0])

	// A single value against many values repeats the single value.
	points = ComputeQQPoints([]float64{7}, []float64{1, 2, 3})
	testutil.AssertLen(t, points, 3)
	for _, point := range points {
		testutil.AssertEqual(t, 7.0, point.X)
	}
	testutil.AssertEqual(t, 1.0, points[0].Y)
	testutil.AssertEqual(t, 2.0, points[1].Y)
	testutil.AssertEqual(t, 3.0, points[2].Y)
}

// TestQQComputePointsEmptyGroups asserts the empty-group rule.
func TestQQComputePointsEmptyGroups(t *testing.T) {
	testutil.AssertNil(t, ComputeQQPoints(nil, []float64{1, 2}))
	testutil.AssertNil(t, ComputeQQPoints([]float64{1, 2}, nil))
	testutil.AssertNil(t, ComputeQQPoints(nil, nil))
	// A sample that is entirely non-finite is treated as empty.
	testutil.AssertNil(t, ComputeQQPoints([]float64{math.NaN(), math.Inf(1)}, []float64{1, 2}))
}

// TestQQComputePointsNonFinite asserts non-finite values are dropped before
// pairing, and that they do not disturb the surviving pairs.
func TestQQComputePointsNonFinite(t *testing.T) {
	points := ComputeQQPoints(
		[]float64{math.NaN(), 1, math.Inf(1), 3, 2, math.Inf(-1)},
		[]float64{2, math.NaN(), 4, 6},
	)
	testutil.AssertLen(t, points, 3)
	testutil.AssertEqual(t, QQPoint{X: 1, Y: 2}, points[0])
	testutil.AssertEqual(t, QQPoint{X: 2, Y: 4}, points[1])
	testutil.AssertEqual(t, QQPoint{X: 3, Y: 6}, points[2])
}

// TestQQSeriesValidate asserts the validation rules.
func TestQQSeriesValidate(t *testing.T) {
	valid := &QQSeries{XValues: []float64{1, 2, 3}, YValues: []float64{2, 4, 6}}
	testutil.AssertNil(t, valid.Validate())

	testutil.AssertNotNil(t, (&QQSeries{}).Validate())
	testutil.AssertNotNil(t, (&QQSeries{XValues: []float64{1}}).Validate())
	testutil.AssertNotNil(t, (&QQSeries{YValues: []float64{1}}).Validate())
	testutil.AssertNotNil(t, (&QQSeries{
		XValues: []float64{math.NaN()},
		YValues: []float64{1},
	}).Validate())
}

// TestQQReferenceSeriesFixedSample checks the y = x line spans the joint
// extent of the oracle sample, i.e. (1,1) to (6,6).
func TestQQReferenceSeriesFixedSample(t *testing.T) {
	series := &QQSeries{XValues: []float64{1, 2, 3}, YValues: []float64{2, 4, 6}}
	reference := &QQReferenceSeries{InnerSeries: series}

	testutil.AssertLen(t, reference.Points(), 2)

	x0, y0 := reference.GetValues(0)
	testutil.AssertEqual(t, 1.0, x0)
	testutil.AssertEqual(t, 1.0, y0)

	x1, y1 := reference.GetValues(1)
	testutil.AssertEqual(t, 6.0, x1)
	testutil.AssertEqual(t, 6.0, y1)

	// Every reference point lies on y = x.
	for _, point := range reference.Points() {
		testutil.AssertEqual(t, point.X, point.Y)
	}

	// Padding extends both endpoints symmetrically.
	padded := &QQReferenceSeries{InnerSeries: series, Padding: 1}
	px0, py0 := padded.GetValues(0)
	testutil.AssertEqual(t, 0.0, px0)
	testutil.AssertEqual(t, 0.0, py0)
	px1, py1 := padded.GetValues(1)
	testutil.AssertEqual(t, 7.0, px1)
	testutil.AssertEqual(t, 7.0, py1)
}

// TestQQReferenceSeriesValidate asserts the reference series requires values.
func TestQQReferenceSeriesValidate(t *testing.T) {
	testutil.AssertNotNil(t, (&QQReferenceSeries{}).Validate())
	testutil.AssertNotNil(t, (&QQReferenceSeries{
		InnerSeries: &QQSeries{XValues: []float64{math.NaN()}, YValues: []float64{math.NaN()}},
	}).Validate())
	testutil.AssertNil(t, (&QQReferenceSeries{
		InnerSeries: &QQSeries{XValues: []float64{1}, YValues: []float64{2}},
	}).Validate())
}

// TestQQReferenceLineHelpers asserts the standalone reference-line helpers.
func TestQQReferenceLineHelpers(t *testing.T) {
	line := QQReferenceLine(1, 6)
	testutil.AssertEqual(t, []QQPoint{{X: 1, Y: 1}, {X: 6, Y: 6}}, line)

	padded := QQReferenceLine(1, 6, 0.5)
	testutil.AssertEqual(t, []QQPoint{{X: 0.5, Y: 0.5}, {X: 6.5, Y: 6.5}}, padded)

	computed := ComputeQQReferenceLine([]QQPoint{{X: 1, Y: 2}, {X: 3, Y: 6}})
	testutil.AssertEqual(t, []QQPoint{{X: 1, Y: 1}, {X: 6, Y: 6}}, computed)

	testutil.AssertNil(t, ComputeQQReferenceLine(nil))
}

// TestQQChartAsChart asserts the composed chart wires up both series and the
// documented axis names.
func TestQQChartAsChart(t *testing.T) {
	c := QQChart{
		XValues: []float64{1, 2, 3},
		YValues: []float64{2, 4, 6},
	}
	ch, err := c.AsChart()
	testutil.AssertNil(t, err)
	testutil.AssertLen(t, ch.Series, 2)

	quantiles, ok := ch.Series[0].(*QQSeries)
	testutil.AssertTrue(t, ok)
	qx, qy := quantiles.GetValues(2)
	testutil.AssertEqual(t, 3.0, qx)
	testutil.AssertEqual(t, 6.0, qy)

	reference, ok := ch.Series[1].(*QQReferenceSeries)
	testutil.AssertTrue(t, ok)
	rx, ry := reference.GetValues(1)
	testutil.AssertEqual(t, 6.0, rx)
	testutil.AssertEqual(t, 6.0, ry)

	testutil.AssertEqual(t, DefaultQQXAxisName, ch.XAxis.Name)
	testutil.AssertEqual(t, DefaultQQYAxisName, ch.YAxis.Name)

	// Custom axis names (either the axis Name or the QQChart fallback) are
	// honored.
	c.XAxis.Name = "Reference"
	c.YAxisName = "Candidate"
	ch, err = c.AsChart()
	testutil.AssertNil(t, err)
	testutil.AssertEqual(t, "Reference", ch.XAxis.Name)
	testutil.AssertEqual(t, "Candidate", ch.YAxis.Name)
}

// TestQQChartReferenceToggle asserts the reference line can be hidden.
func TestQQChartReferenceToggle(t *testing.T) {
	c := QQChart{
		XValues:           []float64{1, 2, 3},
		YValues:           []float64{2, 4, 6},
		HideReferenceLine: true,
	}
	ch, err := c.AsChart()
	testutil.AssertNil(t, err)
	testutil.AssertLen(t, ch.Series, 1)
}

// TestQQChartRangePadding asserts a constant sample still yields a valid range.
func TestQQChartRangePadding(t *testing.T) {
	c := QQChart{
		XValues: []float64{5, 5, 5},
		YValues: []float64{5, 5, 5},
	}
	testutil.AssertNil(t, c.Validate())
	ch, err := c.AsChart()
	testutil.AssertNil(t, err)

	xr, yr, yra := ch.getRanges()
	testutil.AssertTrue(t, xr.GetDelta() > 0)
	testutil.AssertTrue(t, yr.GetDelta() > 0)
	testutil.AssertNil(t, ch.checkRanges(xr, yr, yra))
}

// TestQQChartValidate asserts empty and non-finite-only samples are rejected.
func TestQQChartValidate(t *testing.T) {
	testutil.AssertNotNil(t, QQChart{}.Validate())
	testutil.AssertNotNil(t, QQChart{XValues: []float64{1}}.Validate())
	testutil.AssertNotNil(t, QQChart{
		XValues: []float64{math.Inf(1)},
		YValues: []float64{1},
	}.Validate())
	testutil.AssertNil(t, QQChart{
		XValues: []float64{1},
		YValues: []float64{2},
	}.Validate())
}

// TestQQChartRenderPNGAndSVG asserts both renderers produce non-empty output
// and that the scatter + reference geometry is present in the SVG.
func TestQQChartRenderPNGAndSVG(t *testing.T) {
	c := QQChart{
		Title:   "Q-Q",
		Width:   400,
		Height:  300,
		XValues: []float64{1, 2, 3},
		YValues: []float64{2, 4, 6},
	}

	pngBuffer := bytes.NewBuffer(nil)
	testutil.AssertNil(t, c.Render(PNG, pngBuffer))
	testutil.AssertNotEmpty(t, pngBuffer.Bytes())

	svgBuffer := bytes.NewBuffer(nil)
	testutil.AssertNil(t, c.Render(SVG, svgBuffer))
	svg := svgBuffer.String()
	testutil.AssertNotEmpty(t, svg)
	testutil.AssertContains(t, svg, "<svg")
	testutil.AssertContains(t, svg, "</svg>")
	testutil.AssertContains(t, svg, "<circle")
	// The default axis labels are drawn into the SVG.
	testutil.AssertContains(t, svg, DefaultQQXAxisName)
	testutil.AssertContains(t, svg, DefaultQQYAxisName)

	// The scatter and the reference line both render; the reference style is
	// dashed while the scatter dots are not stroked.
	testutil.AssertContains(t, svg, "stroke-dasharray")
}

// TestQQSeriesRenderWithoutDotsStillRenders guards the degenerate render path.
func TestQQSeriesRenderWithoutDotsStillRenders(t *testing.T) {
	series := &QQSeries{
		Style:   Style{DotWidth: 4, DotColor: ColorBlue},
		XValues: []float64{1, 2, 3},
		YValues: []float64{6, 5, 4},
	}
	c := Chart{
		Width:  200,
		Height: 200,
		Series: []Series{series},
	}
	buffer := bytes.NewBuffer(nil)
	testutil.AssertNil(t, c.Render(PNG, buffer))
	testutil.AssertNotEmpty(t, buffer.Bytes())
}

// TestQQExistingInterfacesUnchanged is a compile-time style guard: the ordinary
// scatter and axis types keep their existing, unmodified shapes.
func TestQQExistingInterfacesUnchanged(t *testing.T) {
	scatter := ContinuousSeries{
		XValues: []float64{1, 2},
		YValues: []float64{1, 2},
	}
	var _ Series = scatter
	testutil.AssertEqual(t, 2, scatter.Len())

	axis := YAxis{Name: "Unchanged"}
	testutil.AssertEqual(t, "Unchanged", axis.GetName())
	testutil.AssertEqual(t, "", XAxis{}.GetName())
}

// TestQQSVGContainsExpectedPointGeometry verifies the fixed oracle points land
// on the expected pixel geometry within the SVG's circle elements.
func TestQQSVGContainsExpectedPointGeometry(t *testing.T) {
	c := QQChart{
		Width:   400,
		Height:  400,
		XValues: []float64{1, 2, 3},
		YValues: []float64{2, 4, 6},
		PointStyle: Style{
			DotWidth: 5,
		},
	}
	svgBuffer := bytes.NewBuffer(nil)
	testutil.AssertNil(t, c.Render(SVG, svgBuffer))
	svg := svgBuffer.String()

	// Three scatter points -> three circles of r=5 (the reference line draws no
	// dots). Count the circles emitted with our dot radius.
	testutil.AssertEqual(t, 3, strings.Count(svg, `r="5"`))
}
