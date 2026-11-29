package chart

import (
	"math"
)

const (
	// DefaultLineDecimationColumnWidth is the default width, in pixels, of a
	// decimation column. A width of one means one bucket per final canvas
	// column.
	DefaultLineDecimationColumnWidth = 1
	// DefaultLineDecimationThreshold is the default minimum series length for
	// decimation to engage. Zero means decimation always engages when enabled.
	DefaultLineDecimationThreshold = 0
)

// LineDecimation configures optional decimation for dense line series.
//
// Decimation groups points by their final canvas pixel column and keeps, for
// every column, the first point, the last point and the local minimum and
// maximum Y values. Long flat stretches therefore collapse to a handful of
// vertices while spikes, valleys and segment endpoints are retained at their
// exact original pixel positions.
//
// After column selection, interior points that fall exactly on the straight
// pixel-space line between their neighbors are dropped as well. That step is
// what collapses long flat runs; it never removes a local extremum or a
// segment endpoint. Set PreserveAllPoints (or NoSimplify) to keep every
// selected vertex.
//
// Missing values (NaN or positive/negative infinity) split a series into
// independent segments. Points on either side of a missing value are never
// connected, and the original index order is always preserved.
//
// The zero value is disabled, so charts that do not opt in render exactly as
// they did before.
type LineDecimation struct {
	// Enabled turns decimation on when true.
	Enabled bool

	// Decimate and Downsample are aliases for Enabled.
	Decimate   bool
	Downsample bool

	// ColumnWidth is the width in pixels of each aggregation column. Zero
	// defaults to DefaultLineDecimationColumnWidth (one canvas column).
	ColumnWidth int

	// Width, PixelWidth and BucketWidth are aliases for ColumnWidth.
	Width       int
	PixelWidth  int
	BucketWidth int

	// Threshold leaves series with at most this many points alone when it is
	// greater than zero.
	Threshold int

	// MinPoints is an alias for Threshold.
	MinPoints int

	// PreserveAllPoints disables the collinear simplification pass, keeping
	// every vertex selected per canvas column.
	PreserveAllPoints bool
	// NoSimplify is an alias for PreserveAllPoints.
	NoSimplify bool
}

// IsZero returns if the decimation options are entirely unset.
func (ld LineDecimation) IsZero() bool {
	return !ld.Enabled &&
		!ld.Decimate &&
		!ld.Downsample &&
		ld.ColumnWidth == 0 &&
		ld.Width == 0 &&
		ld.PixelWidth == 0 &&
		ld.BucketWidth == 0 &&
		ld.Threshold == 0 &&
		ld.MinPoints == 0 &&
		!ld.PreserveAllPoints &&
		!ld.NoSimplify
}

// IsEnabled returns if decimation has been turned on.
func (ld LineDecimation) IsEnabled() bool {
	return ld.Enabled || ld.Decimate || ld.Downsample
}

// GetColumnWidth returns the effective aggregation column width.
func (ld LineDecimation) GetColumnWidth(defaults ...int) int {
	width := ld.ColumnWidth
	if width == 0 {
		width = ld.Width
	}
	if width == 0 {
		width = ld.PixelWidth
	}
	if width == 0 {
		width = ld.BucketWidth
	}
	if width <= 0 {
		if len(defaults) > 0 && defaults[0] > 0 {
			return defaults[0]
		}
		return DefaultLineDecimationColumnWidth
	}
	return width
}

// GetThreshold returns the effective minimum series length for decimation.
func (ld LineDecimation) GetThreshold(defaults ...int) int {
	threshold := ld.Threshold
	if threshold == 0 {
		threshold = ld.MinPoints
	}
	if threshold <= 0 {
		if len(defaults) > 0 && defaults[0] > 0 {
			return defaults[0]
		}
		return DefaultLineDecimationThreshold
	}
	return threshold
}

// ShouldSimplify returns if the collinear simplification pass should run.
func (ld LineDecimation) ShouldSimplify() bool {
	return !ld.PreserveAllPoints && !ld.NoSimplify
}

// Coalesce fills unset fields from a set of defaults. Enabled is combined with
// a logical or so a chart-wide default can be turned on without each series
// repeating it.
func (ld LineDecimation) Coalesce(defaults LineDecimation) LineDecimation {
	final := ld
	final.Enabled = ld.IsEnabled() || defaults.IsEnabled()
	final.Decimate = false
	final.Downsample = false
	if final.ColumnWidth == 0 {
		final.ColumnWidth = defaults.ColumnWidth
	}
	if final.Width == 0 {
		final.Width = defaults.Width
	}
	if final.PixelWidth == 0 {
		final.PixelWidth = defaults.PixelWidth
	}
	if final.BucketWidth == 0 {
		final.BucketWidth = defaults.BucketWidth
	}
	if final.Threshold == 0 {
		final.Threshold = defaults.Threshold
	}
	if final.MinPoints == 0 {
		final.MinPoints = defaults.MinPoints
	}
	final.PreserveAllPoints = final.PreserveAllPoints || defaults.PreserveAllPoints
	final.NoSimplify = final.NoSimplify || defaults.NoSimplify
	return final
}

// ShouldDecimate returns if a series of the given length should be decimated.
func (ld LineDecimation) ShouldDecimate(length int) bool {
	if !ld.IsEnabled() {
		return false
	}
	threshold := ld.GetThreshold()
	return threshold <= 0 || length > threshold
}

// EnableLineDecimation returns an enabled decimation configuration with
// default column width and threshold.
func EnableLineDecimation() LineDecimation {
	return LineDecimation{Enabled: true}
}

// NewLineDecimation returns an enabled decimation configuration.
func NewLineDecimation() LineDecimation {
	return EnableLineDecimation()
}

// LineDecimationPoint is a single point retained by decimation.
type LineDecimationPoint struct {
	// X and Y are the original data values, not pixel coordinates.
	X float64
	Y float64
	// Index is the point's index in the original values provider.
	Index int
	// Segment identifies the gap-separated run the point belongs to. Segment
	// numbers are assigned in original index order starting at zero.
	Segment int
}

// DecimationPoint is an alias for LineDecimationPoint.
type DecimationPoint = LineDecimationPoint

// Decimation, DecimationOptions and LineDecimationOptions are aliases for
// LineDecimation.
type Decimation = LineDecimation
type DecimationOptions = LineDecimation
type LineDecimationOptions = LineDecimation

// IsMissingValue returns if a value represents a missing sample. NaN and
// positive or negative infinity are treated as gaps.
func IsMissingValue(value float64) bool {
	return math.IsNaN(value) || math.IsInf(value, 0)
}

// IsNullValue is an alias for IsMissingValue.
func IsNullValue(value float64) bool {
	return IsMissingValue(value)
}

// IsGapValue is an alias for IsMissingValue.
func IsGapValue(value float64) bool {
	return IsMissingValue(value)
}

// DecimateLineSeries reduces a line series using xrange for both axes. For
// chart rendering prefer Draw.LineSeries or DecimateLineSeriesWithYRange,
// which know the independent X and Y ranges.
func DecimateLineSeries(vs ValuesProvider, xrange Range, canvasBox Box, options LineDecimation) [][]LineDecimationPoint {
	return DecimateLineSeriesWithYRange(vs, xrange, xrange, canvasBox, options)
}

// DecimateLineSeriesWithYRange reduces a line series to the points that are
// visually relevant at the final canvas size.
//
// The returned slice contains one entry per gap-separated segment. Every
// segment keeps its first and last point and, for each canvas column, the
// local minimum and maximum Y values. Interior points that lie exactly on the
// pixel-space line between their neighbors are then dropped unless simplified
// is disabled. Points are returned in their original index order; decimation
// never sorts or otherwise reorders a series.
func DecimateLineSeriesWithYRange(vs ValuesProvider, xrange, yrange Range, canvasBox Box, options LineDecimation) [][]LineDecimationPoint {
	if vs == nil || vs.Len() == 0 {
		return nil
	}

	columnWidth := options.GetColumnWidth()
	simplify := options.ShouldSimplify()
	segments := make([][]LineDecimationPoint, 0, 1)
	current := make([]LineDecimationPoint, 0, vs.Len())
	segment := 0

	var bucket lineDecimationBucket
	hasBucket := false

	flushBucket := func() {
		if !hasBucket {
			return
		}
		for _, index := range bucket.selectedIndices() {
			x, y := vs.GetValues(index)
			current = append(current, LineDecimationPoint{
				X:       x,
				Y:       y,
				Index:   index,
				Segment: segment,
			})
		}
		hasBucket = false
	}

	flushSegment := func() {
		flushBucket()
		if len(current) == 0 {
			return
		}
		if simplify {
			current = simplifyLineDecimationPoints(current, xrange, yrange, canvasBox)
		}
		if len(current) == 0 {
			return
		}
		segments = append(segments, current)
		current = make([]LineDecimationPoint, 0, vs.Len())
		segment++
	}

	for index := 0; index < vs.Len(); index++ {
		x, y := vs.GetValues(index)
		if IsMissingValue(x) || IsMissingValue(y) {
			flushSegment()
			continue
		}

		column := lineDecimationColumn(x, xrange, canvasBox, columnWidth)
		if !hasBucket || column != bucket.column {
			flushBucket()
			bucket = lineDecimationBucket{column: column}
			hasBucket = true
		}
		bucket.add(index, y)
	}

	flushSegment()
	return segments
}

// DecimateLineValues is an alias for DecimateLineSeries.
func DecimateLineValues(vs ValuesProvider, xrange Range, canvasBox Box, options LineDecimation) [][]LineDecimationPoint {
	return DecimateLineSeries(vs, xrange, canvasBox, options)
}

// ComputeLineDecimation is an alias for DecimateLineSeries.
func ComputeLineDecimation(vs ValuesProvider, xrange Range, canvasBox Box, options LineDecimation) [][]LineDecimationPoint {
	return DecimateLineSeries(vs, xrange, canvasBox, options)
}

// DownsampleLineSeries is an alias for DecimateLineSeries.
func DownsampleLineSeries(vs ValuesProvider, xrange Range, canvasBox Box, options LineDecimation) [][]LineDecimationPoint {
	return DecimateLineSeries(vs, xrange, canvasBox, options)
}

// DecimateSeries is an alias for DecimateLineSeries.
func DecimateSeries(vs ValuesProvider, xrange Range, canvasBox Box, options LineDecimation) [][]LineDecimationPoint {
	return DecimateLineSeries(vs, xrange, canvasBox, options)
}

// DecimateLinePoints returns the retained points of all segments flattened in
// original index order.
func DecimateLinePoints(vs ValuesProvider, xrange Range, canvasBox Box, options LineDecimation) []LineDecimationPoint {
	return DecimateLinePointsWithYRange(vs, xrange, xrange, canvasBox, options)
}

// DecimateLinePointsWithYRange flattens the retained points using independent
// X and Y ranges.
func DecimateLinePointsWithYRange(vs ValuesProvider, xrange, yrange Range, canvasBox Box, options LineDecimation) []LineDecimationPoint {
	segments := DecimateLineSeriesWithYRange(vs, xrange, yrange, canvasBox, options)
	var points []LineDecimationPoint
	for _, segment := range segments {
		points = append(points, segment...)
	}
	return points
}

// DecimatedPoints is an alias for DecimateLinePoints.
func DecimatedPoints(vs ValuesProvider, xrange Range, canvasBox Box, options LineDecimation) []LineDecimationPoint {
	return DecimateLinePoints(vs, xrange, canvasBox, options)
}

// lineDecimationBucket accumulates the visually relevant indices for one
// canvas column.
type lineDecimationBucket struct {
	column int
	count  int

	first int
	last  int

	minIndex int
	maxIndex int
	minY     float64
	maxY     float64
}

func (b *lineDecimationBucket) add(index int, y float64) {
	b.count++
	if b.count == 1 {
		b.first = index
		b.last = index
		b.minIndex = index
		b.maxIndex = index
		b.minY = y
		b.maxY = y
		return
	}

	b.last = index
	if y < b.minY {
		b.minY = y
		b.minIndex = index
	}
	if y > b.maxY {
		b.maxY = y
		b.maxIndex = index
	}
}

// selectedIndices returns the first, last, min and max indices for the bucket
// in ascending original index order.
func (b *lineDecimationBucket) selectedIndices() []int {
	if b.count == 0 {
		return nil
	}
	if b.count == 1 {
		return []int{b.first}
	}

	indices := []int{b.first, b.last, b.minIndex, b.maxIndex}
	// Insertion sort of at most four values; keeps the code allocation-light.
	for i := 1; i < len(indices); i++ {
		for j := i; j > 0 && indices[j] < indices[j-1]; j-- {
			indices[j], indices[j-1] = indices[j-1], indices[j]
		}
	}
	deduped := indices[:1]
	for _, index := range indices[1:] {
		if index != deduped[len(deduped)-1] {
			deduped = append(deduped, index)
		}
	}
	return deduped
}

// simplifyLineDecimationPoints drops interior points that lie exactly on the
// straight pixel-space line between their neighbors. The first and last point
// of a segment are always kept.
func simplifyLineDecimationPoints(points []LineDecimationPoint, xrange, yrange Range, canvasBox Box) []LineDecimationPoint {
	if len(points) < 3 {
		return points
	}

	px := make([]int, len(points))
	py := make([]int, len(points))
	for i, point := range points {
		px[i] = canvasBox.Left + xrange.Translate(point.X)
		py[i] = canvasBox.Bottom - yrange.Translate(point.Y)
	}

	kept := make([]int, 0, len(points))
	for i := range points {
		kept = append(kept, i)
		for len(kept) >= 3 {
			a, b, c := kept[len(kept)-3], kept[len(kept)-2], kept[len(kept)-1]
			if !pointsAreCollinear(px[a], py[a], px[b], py[b], px[c], py[c]) {
				break
			}
			kept = append(kept[:len(kept)-2], kept[len(kept)-1])
		}
	}

	output := make([]LineDecimationPoint, len(kept))
	for i, index := range kept {
		output[i] = points[index]
	}
	return output
}

// pointsAreCollinear returns if point b lies on the straight segment a-c in
// pixel space. Integer arithmetic keeps the test exact.
func pointsAreCollinear(ax, ay, bx, by, cx, cy int) bool {
	cross := int64(bx-ax)*int64(cy-ay) - int64(by-ay)*int64(cx-ax)
	if cross != 0 {
		return false
	}
	// b must lie between a and c, not merely on the same infinite line.
	if bx < MinInt(ax, cx) || bx > MaxInt(ax, cx) {
		return false
	}
	if by < MinInt(ay, cy) || by > MaxInt(ay, cy) {
		return false
	}
	return true
}

// lineDecimationColumn maps a value to the canvas pixel column that contains
// it. Canvas columns are measured from the left edge of the final canvas box.
func lineDecimationColumn(x float64, xrange Range, canvasBox Box, columnWidth int) int {
	pixelX := canvasBox.Left + xrange.Translate(x)
	return lineDecimationFloorDiv(pixelX, columnWidth)
}

func lineDecimationFloorDiv(value, divisor int) int {
	if divisor <= 1 {
		return value
	}
	quotient := value / divisor
	if value < 0 && value%divisor != 0 {
		quotient--
	}
	return quotient
}
