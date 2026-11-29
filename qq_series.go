package chart

import (
	"fmt"
	"math"
	"sort"
)

// Interface Assertions.
var (
	_ Series              = (*QQSeries)(nil)
	_ ValuesProvider      = (*QQSeries)(nil)
	_ FirstValuesProvider = (*QQSeries)(nil)
	_ LastValuesProvider  = (*QQSeries)(nil)

	_ Series              = (*QQReferenceSeries)(nil)
	_ ValuesProvider      = (*QQReferenceSeries)(nil)
	_ FirstValuesProvider = (*QQReferenceSeries)(nil)
	_ LastValuesProvider  = (*QQReferenceSeries)(nil)
)

const (
	// DefaultQQDotWidth is the default radius of the points drawn by a Q-Q series.
	DefaultQQDotWidth = 3.0
	// DefaultQQReferenceLineWidth is the default stroke width of the y = x reference line.
	DefaultQQReferenceLineWidth = 1.0
	// DefaultQQXAxisName is the x-axis label used by QQChart when none is supplied.
	DefaultQQXAxisName = "X sample"
	// DefaultQQYAxisName is the y-axis label used by QQChart when none is supplied.
	DefaultQQYAxisName = "Y sample"
)

// QQPoint is one paired quantile sample in a Q-Q plot.
type QQPoint struct {
	X float64
	Y float64
}

// String returns a string representation of the point.
func (p QQPoint) String() string {
	return fmt.Sprintf("QQPoint{%.6f,%.6f}", p.X, p.Y)
}

// QQPlottingPosition returns the Hazen plotting position for an order statistic.
//
// For a sample of n sorted values, element i (zero based) is plotted at
// (i + 0.5) / n. This is the single quantile rule used by all Q-Q helpers in
// this package. Indexes outside [0, count) are clamped to that interval, and a
// non-positive count returns NaN.
func QQPlottingPosition(index, count int) float64 {
	if count <= 0 {
		return math.NaN()
	}
	if index < 0 {
		index = 0
	} else if index >= count {
		index = count - 1
	}
	return (float64(index) + 0.5) / float64(count)
}

// QQFiniteValues returns a new slice with the non-finite values (NaN and +/-Inf)
// removed. The relative order of the remaining values is preserved.
//
// This is the single rule applied to every sample accepted by the Q-Q helpers
// and series; non-finite values are ignored rather than sorted into the sample.
func QQFiniteValues(values []float64) []float64 {
	output := make([]float64, 0, len(values))
	for _, value := range values {
		if !math.IsNaN(value) && !math.IsInf(value, 0) {
			output = append(output, value)
		}
	}
	return output
}

// QQFiniteValuesSorted returns a sorted copy of the non-finite-free sample.
func QQFiniteValuesSorted(values []float64) []float64 {
	output := QQFiniteValues(values)
	sort.Float64s(output)
	return output
}

// EmpiricalQuantile returns the quantile of the sample at probability p using
// the Hazen plotting positions (i + 0.5) / n with linear interpolation between
// positions. Values outside [0, 1] are clamped to the sample extrema.
//
// Non-finite input values are ignored. An empty sample (or a NaN probability)
// returns NaN.
func EmpiricalQuantile(values []float64, p float64) float64 {
	return EmpiricalQuantileSorted(QQFiniteValuesSorted(values), p)
}

// EmpiricalQuantileSorted is EmpiricalQuantile for an already sorted,
// non-finite-free sample. It is exposed so callers that query a sample many
// times only pay the cost of filtering and sorting once.
func EmpiricalQuantileSorted(sorted []float64, p float64) float64 {
	if len(sorted) == 0 || math.IsNaN(p) {
		return math.NaN()
	}
	if p <= 0 {
		return sorted[0]
	}
	if p >= 1 {
		return sorted[len(sorted)-1]
	}
	if len(sorted) == 1 {
		return sorted[0]
	}

	// Invert the Hazen position q(i) = (i + 0.5) / n.
	position := (p * float64(len(sorted))) - 0.5
	if position <= 0 {
		return sorted[0]
	}
	last := float64(len(sorted) - 1)
	if position >= last {
		return sorted[len(sorted)-1]
	}

	lower := int(math.Floor(position))
	fraction := position - float64(lower)
	return sorted[lower] + (sorted[lower+1]-sorted[lower])*fraction
}

// ComputeQQPoints pairs two samples into Q-Q points.
//
// The pairing rule is explicit and symmetric:
//  1. non-finite values (NaN, +/-Inf) are discarded from each sample;
//  2. each remaining sample is sorted ascending, preserving duplicates;
//  3. N is the larger of the two (finite) sample sizes;
//  4. for k in [0, N) both samples are queried at the same Hazen probability
//     p = (k + 0.5) / N; each sample is interpolated over its own Hazen
//     plotting positions (i + 0.5) / m and clamped at its extrema.
//
// When the samples have the same size this reduces to pairing order statistics,
// so points are (min,min), ..., (max,max) in rank order. When sizes differ the
// larger sample contributes its order statistics exactly and the smaller is
// linearly interpolated. Point order is always ascending in p, and is stable
// across calls.
//
// If either sample is empty after filtering, the result is nil.
func ComputeQQPoints(xValues, yValues []float64) []QQPoint {
	xSorted := QQFiniteValuesSorted(xValues)
	ySorted := QQFiniteValuesSorted(yValues)
	if len(xSorted) == 0 || len(ySorted) == 0 {
		return nil
	}

	count := len(xSorted)
	if len(ySorted) > count {
		count = len(ySorted)
	}

	points := make([]QQPoint, count)
	for index := 0; index < count; index++ {
		p := QQPlottingPosition(index, count)
		points[index] = QQPoint{
			X: EmpiricalQuantileSorted(xSorted, p),
			Y: EmpiricalQuantileSorted(ySorted, p),
		}
	}
	return points
}

// QQSeries plots the quantile pairs of two samples as a scatter series on a
// standard Chart.
//
// XValues is the reference (first) sample and is plotted on the x-axis;
// YValues is the comparison (second) sample and is plotted on the y-axis. The
// samples need not have the same length. Non-finite values are ignored; see
// ComputeQQPoints for the exact pairing rule.
//
// By default only dots are drawn (no connecting stroke). Set Style.StrokeWidth
// to a positive value to also connect the points with a line.
type QQSeries struct {
	Name  string
	Style Style
	YAxis YAxisType

	// XValues is the reference sample, plotted on the x-axis.
	XValues []float64
	// YValues is the comparison sample, plotted on the y-axis.
	YValues []float64

	points         []QQPoint
	pointsComputed bool
}

// GetName returns the name of the series.
func (qs QQSeries) GetName() string {
	return qs.Name
}

// GetStyle returns the series style.
func (qs QQSeries) GetStyle() Style {
	return qs.Style
}

// GetYAxis returns which y-axis the series draws on.
func (qs QQSeries) GetYAxis() YAxisType {
	return qs.YAxis
}

// Points returns the paired quantile points, computing them on first use.
func (qs *QQSeries) Points() []QQPoint {
	qs.ensurePoints()
	return qs.points
}

func (qs *QQSeries) ensurePoints() {
	if qs.pointsComputed {
		return
	}
	qs.points = ComputeQQPoints(qs.XValues, qs.YValues)
	qs.pointsComputed = true
}

// Len returns the number of paired quantile points.
func (qs *QQSeries) Len() int {
	qs.ensurePoints()
	return len(qs.points)
}

// GetValues returns the paired quantile point at a given index.
func (qs *QQSeries) GetValues(index int) (x, y float64) {
	qs.ensurePoints()
	point := qs.points[index]
	return point.X, point.Y
}

// GetFirstValues returns the first paired quantile point.
func (qs *QQSeries) GetFirstValues() (x, y float64) {
	if qs.Len() == 0 {
		return
	}
	return qs.GetValues(0)
}

// GetLastValues returns the last paired quantile point.
func (qs *QQSeries) GetLastValues() (x, y float64) {
	length := qs.Len()
	if length == 0 {
		return
	}
	return qs.GetValues(length - 1)
}

// Render renders the Q-Q scatter.
func (qs *QQSeries) Render(r Renderer, canvasBox Box, xrange, yrange Range, defaults Style) {
	if qs.Len() == 0 {
		return
	}

	style := qs.Style.InheritFrom(defaults)
	// A Q-Q plot is a scatter by default; only connect the points when the
	// caller explicitly sets a positive stroke width.
	if qs.Style.StrokeWidth == 0 {
		style.StrokeWidth = Disabled
	}
	if qs.Style.DotWidth == 0 {
		style.DotWidth = DefaultQQDotWidth
	}
	Draw.LineSeries(r, canvasBox, xrange, yrange, style, qs)
}

// Validate validates the series.
func (qs *QQSeries) Validate() error {
	if len(QQFiniteValues(qs.XValues)) == 0 {
		return fmt.Errorf("qq series; requires at least one finite x value")
	}
	if len(QQFiniteValues(qs.YValues)) == 0 {
		return fmt.Errorf("qq series; requires at least one finite y value")
	}
	return nil
}

// QQReferenceSeries draws the equality (y = x) reference line for a Q-Q plot.
//
// The line spans the joint extent of all finite x and y values returned by
// InnerSeries, plus an optional symmetric Padding. It is normally paired with a
// *QQSeries as the InnerSeries.
type QQReferenceSeries struct {
	Name  string
	Style Style
	YAxis YAxisType

	// InnerSeries supplies the values whose joint extent the reference line spans.
	InnerSeries ValuesProvider
	// Padding extends the line symmetrically past the joint extent.
	Padding float64

	points         []QQPoint
	pointsComputed bool
}

// GetName returns the name of the series.
func (rs QQReferenceSeries) GetName() string {
	return rs.Name
}

// GetStyle returns the series style.
func (rs QQReferenceSeries) GetStyle() Style {
	return rs.Style
}

// GetYAxis returns which y-axis the series draws on.
func (rs QQReferenceSeries) GetYAxis() YAxisType {
	return rs.YAxis
}

// Points returns the two endpoints of the reference line, computing them on
// first use. The endpoints are (min, min) and (max, max) where min and max are
// the joint extent of the inner values (after Padding is applied).
func (rs *QQReferenceSeries) Points() []QQPoint {
	rs.ensurePoints()
	return rs.points
}

func (rs *QQReferenceSeries) ensurePoints() {
	if rs.pointsComputed {
		return
	}
	rs.pointsComputed = true
	if rs.InnerSeries == nil {
		return
	}

	minValue, maxValue, ok := qqExtent(rs.InnerSeries)
	if !ok {
		return
	}

	minValue -= rs.Padding
	maxValue += rs.Padding
	rs.points = []QQPoint{
		{X: minValue, Y: minValue},
		{X: maxValue, Y: maxValue},
	}
}

// Len returns the number of reference line endpoints (zero or two).
func (rs *QQReferenceSeries) Len() int {
	rs.ensurePoints()
	return len(rs.points)
}

// GetValues returns a reference line endpoint at a given index.
func (rs *QQReferenceSeries) GetValues(index int) (x, y float64) {
	rs.ensurePoints()
	point := rs.points[index]
	return point.X, point.Y
}

// GetFirstValues returns the lower endpoint of the reference line.
func (rs *QQReferenceSeries) GetFirstValues() (x, y float64) {
	if rs.Len() == 0 {
		return
	}
	return rs.GetValues(0)
}

// GetLastValues returns the upper endpoint of the reference line.
func (rs *QQReferenceSeries) GetLastValues() (x, y float64) {
	length := rs.Len()
	if length == 0 {
		return
	}
	return rs.GetValues(length - 1)
}

// Render renders the reference line.
func (rs *QQReferenceSeries) Render(r Renderer, canvasBox Box, xrange, yrange Range, defaults Style) {
	if rs.Len() == 0 {
		return
	}

	style := rs.Style.InheritFrom(defaults)
	Draw.LineSeries(r, canvasBox, xrange, yrange, style, rs)
}

// Validate validates the series.
func (rs *QQReferenceSeries) Validate() error {
	if rs.InnerSeries == nil {
		return fmt.Errorf("qq reference series; requires InnerSeries to be set")
	}
	if _, _, ok := qqExtent(rs.InnerSeries); !ok {
		return fmt.Errorf("qq reference series; requires at least one finite inner value")
	}
	return nil
}

// qqExtent returns the joint minimum and maximum over the x and y values of a
// provider, ignoring non-finite values.
func qqExtent(valuesProvider ValuesProvider) (minValue, maxValue float64, ok bool) {
	if valuesProvider == nil {
		return
	}
	for index := 0; index < valuesProvider.Len(); index++ {
		x, y := valuesProvider.GetValues(index)
		for _, value := range []float64{x, y} {
			if math.IsNaN(value) || math.IsInf(value, 0) {
				continue
			}
			if !ok {
				minValue, maxValue, ok = value, value, true
				continue
			}
			if value < minValue {
				minValue = value
			}
			if value > maxValue {
				maxValue = value
			}
		}
	}
	return
}
