package chart

import (
	"fmt"
	"math"
)

// Interface assertions. The methods use value receivers so that both the
// value and pointer forms of the series can be placed in a Chart.Series slice.
var (
	_ Series              = (*CovarianceEllipseSeries)(nil)
	_ Series              = CovarianceEllipseSeries{}
	_ ValuesProvider      = (*CovarianceEllipseSeries)(nil)
	_ ValuesProvider      = CovarianceEllipseSeries{}
	_ RangeBoundsProvider = (*CovarianceEllipseSeries)(nil)
	_ RangeBoundsProvider = CovarianceEllipseSeries{}
)

// RangeBoundsProvider is implemented by series that contribute a data-space
// bounding box to a chart's automatic axis ranges, beyond whatever they expose
// through ValuesProvider.
//
// The returned bounds are in data coordinates and must already include
// everything the series draws. ok == false means the series contributes
// nothing to the range, and the chart falls back to scanning the series as a
// BoundedValuesProvider or ValuesProvider.
type RangeBoundsProvider interface {
	GetRangeBounds() (minX, minY, maxX, maxY float64, ok bool)
}

// CovarianceEllipseSeries draws the covariance ellipse of a two dimensional
// sample on top of a normal XY chart.
//
// The sample may be supplied in any of these equivalent forms (the first
// non-empty form wins):
//
//   - Samples or Points: explicit []CovariancePoint values;
//   - Values: explicit []Value2 (XValue, YValue) pairs;
//   - XValues and YValues: zipped pairwise (the shorter slice wins);
//   - InnerSeries: a ValuesProvider whose (x, y) pairs are the sample.
//
// Pairs with a NaN or infinite coordinate are ignored. The ellipse is drawn at
// the sample mean with semi-axes Scale * sqrt(covariance eigenvalues), using
// the unbiased (n-1) sample covariance. The major and minor axes are drawn
// through the mean, and the ellipse outline is traced as a closed polygon.
//
// Every boundary point is mapped through the same xrange/yrange data
// projection used by the axes and the other series, so the overlay remains
// correct when the x and y axes have different scales (non-square pixel
// aspect). PNG and SVG therefore draw the same geometry.
//
// Degenerate samples have defined output:
//
//   - no finite pairs: nothing is drawn and nothing is added to the range;
//   - a single finite pair: a point marker at that pair;
//   - identical or collinear pairs: a straight segment along the major axis;
//   - otherwise: a closed ellipse.
type CovarianceEllipseSeries struct {
	Name  string
	Style Style
	YAxis YAxisType

	// InnerSeries optionally provides the sample as (x, y) pairs.
	InnerSeries ValuesProvider

	// XValues and YValues optionally provide the sample as parallel slices.
	XValues []float64
	YValues []float64

	// Samples is an optional explicit sample.
	Samples []CovariancePoint
	// Points is a compatibility alias for Samples.
	Points []CovariancePoint
	// Values optionally supplies the sample as Value2 (XValue, YValue) pairs.
	Values []Value2

	// Scale is the number of standard deviations (the Mahalanobis radius) at
	// which the ellipse is drawn. Zero (or a non-finite value) uses
	// DefaultCovarianceEllipseScale. Sigma and K are accepted aliases.
	Scale float64
	// Sigma is a compatibility alias for Scale.
	Sigma float64
	// K is a compatibility alias for Scale.
	K float64

	// Segments is the number of line segments used to trace a regular ellipse.
	// Zero uses DefaultCovarianceEllipseSegments.
	Segments int

	// DrawSamples draws the input sample points as dots. The ellipse and its
	// axes are always drawn.
	DrawSamples bool

	// ContentPadding is the half width, in data units, added to a dimension of
	// the automatic range that would otherwise have zero span. Zero uses
	// DefaultCovarianceEllipseRangePadding; a negative value disables it.
	ContentPadding float64
}

// GetName returns the name of the series.
func (ces CovarianceEllipseSeries) GetName() string {
	return ces.Name
}

// GetStyle returns the line style.
func (ces CovarianceEllipseSeries) GetStyle() Style {
	return ces.Style
}

// GetYAxis returns which YAxis the series draws on.
func (ces CovarianceEllipseSeries) GetYAxis() YAxisType {
	return ces.YAxis
}

// GetScale returns the ellipse scale, coalescing the Scale/Sigma/K aliases.
func (ces CovarianceEllipseSeries) GetScale(defaults ...float64) float64 {
	if ces.Scale > 0 {
		return ces.Scale
	}
	if ces.Sigma > 0 {
		return ces.Sigma
	}
	if ces.K > 0 {
		return ces.K
	}
	if len(defaults) > 0 {
		return defaults[0]
	}
	return DefaultCovarianceEllipseScale
}

// GetSegments returns the number of boundary segments to use.
func (ces CovarianceEllipseSeries) GetSegments() int {
	if ces.Segments > 0 {
		return ces.Segments
	}
	return DefaultCovarianceEllipseSegments
}

// SamplePoints returns the finite sample pairs used by the series.
func (ces CovarianceEllipseSeries) SamplePoints() []CovariancePoint {
	var samples []CovariancePoint
	if len(ces.Samples) > 0 {
		samples = ces.Samples
	} else if len(ces.Points) > 0 {
		samples = ces.Points
	} else if len(ces.Values) > 0 {
		samples = make([]CovariancePoint, len(ces.Values))
		for index, value := range ces.Values {
			samples[index] = CovariancePoint{X: value.XValue, Y: value.YValue}
		}
	} else if len(ces.XValues) > 0 || len(ces.YValues) > 0 {
		count := len(ces.XValues)
		if len(ces.YValues) < count {
			count = len(ces.YValues)
		}
		samples = make([]CovariancePoint, count)
		for index := 0; index < count; index++ {
			samples[index] = CovariancePoint{X: ces.XValues[index], Y: ces.YValues[index]}
		}
	} else if ces.InnerSeries != nil {
		count := ces.InnerSeries.Len()
		samples = make([]CovariancePoint, count)
		for index := 0; index < count; index++ {
			x, y := ces.InnerSeries.GetValues(index)
			samples[index] = CovariancePoint{X: x, Y: y}
		}
	}
	return FiniteCovariancePoints(samples)
}

// Ellipse returns the computed covariance ellipse.
func (ces CovarianceEllipseSeries) Ellipse() CovarianceEllipse {
	return ComputeCovarianceEllipse(ces.SamplePoints(), ces.GetScale())
}

// ellipseWithSamples returns the ellipse and the exact finite sample it was
// computed from, so a single pass over the sample serves both.
func (ces CovarianceEllipseSeries) ellipseWithSamples() (CovarianceEllipse, []CovariancePoint) {
	samples := ces.SamplePoints()
	return ComputeCovarianceEllipse(samples, ces.GetScale()), samples
}

// Len returns the number of finite sample pairs.
func (ces CovarianceEllipseSeries) Len() int {
	return len(ces.SamplePoints())
}

// GetValues returns the sample pair at a given index.
func (ces CovarianceEllipseSeries) GetValues(index int) (x, y float64) {
	point := ces.SamplePoints()[index]
	return point.X, point.Y
}

// GetRangeBounds returns the data-space bounds covering the sample and the
// whole ellipse, including padding for a dimension that would otherwise have
// zero span.
func (ces CovarianceEllipseSeries) GetRangeBounds() (minX, minY, maxX, maxY float64, ok bool) {
	ellipse, samples := ces.ellipseWithSamples()
	if ellipse.IsEmpty() {
		return
	}

	minX, minY, maxX, maxY = ellipse.Bounds()
	for _, sample := range samples {
		minX = math.Min(minX, sample.X)
		minY = math.Min(minY, sample.Y)
		maxX = math.Max(maxX, sample.X)
		maxY = math.Max(maxY, sample.Y)
	}

	padding := ces.GetContentPadding()
	if padding > 0 {
		if minX == maxX {
			minX -= padding
			maxX += padding
		}
		if minY == maxY {
			minY -= padding
			maxY += padding
		}
	}
	return minX, minY, maxX, maxY, true
}

// GetContentPadding returns the effective degenerate-range padding.
func (ces CovarianceEllipseSeries) GetContentPadding() float64 {
	if ces.ContentPadding < 0 {
		return 0
	}
	if ces.ContentPadding == 0 {
		return DefaultCovarianceEllipseRangePadding
	}
	return ces.ContentPadding
}

// Render renders the covariance ellipse over the chart.
func (ces CovarianceEllipseSeries) Render(r Renderer, canvasBox Box, xrange, yrange Range, defaults Style) {
	ellipse, samples := ces.ellipseWithSamples()
	if ellipse.IsEmpty() {
		return
	}

	style := ces.Style.InheritFrom(defaults)
	if style.StrokeWidth == 0 {
		// Zero means "no width inherited"; use the normal series width. An
		// explicit negative (Disabled) width is honored.
		style.StrokeWidth = DefaultSeriesLineWidth
	}
	if style.FillColor.IsZero() && ellipse.IsEllipse() {
		style.FillColor = style.GetStrokeColor().WithAlpha(32)
	}

	if ces.DrawSamples {
		ces.renderSamples(r, canvasBox, xrange, yrange, style, samples)
	}

	if ellipse.IsPoint() {
		ces.renderPoint(r, canvasBox, xrange, yrange, style, ellipse)
		return
	}

	if ellipse.IsEllipse() {
		ces.renderEllipseBoundary(r, canvasBox, xrange, yrange, style, ellipse)
	}

	ces.renderAxes(r, canvasBox, xrange, yrange, style, ellipse)
	ces.renderCenter(r, canvasBox, xrange, yrange, style, ellipse)
}

// Validate validates the series.
func (ces CovarianceEllipseSeries) Validate() error {
	if ces.InnerSeries == nil && len(ces.XValues) == 0 && len(ces.YValues) == 0 && len(ces.Samples) == 0 && len(ces.Points) == 0 && len(ces.Values) == 0 {
		return fmt.Errorf("covariance ellipse series requires InnerSeries, XValues/YValues or Samples to be set")
	}
	if len(ces.SamplePoints()) == 0 {
		return fmt.Errorf("covariance ellipse series requires at least one finite sample pair")
	}
	return nil
}

func (ces CovarianceEllipseSeries) renderSamples(r Renderer, canvasBox Box, xrange, yrange Range, style Style, samples []CovariancePoint) {
	if len(samples) == 0 {
		return
	}
	dotWidth := style.GetDotWidth(DefaultCovarianceEllipsePointRadius)
	dotColor := style.GetDotColor(style.GetStrokeColor())
	for _, sample := range samples {
		x, y := projectDataPoint(canvasBox, xrange, yrange, sample)
		r.SetFillColor(dotColor)
		r.SetStrokeColor(dotColor)
		r.Circle(dotWidth, x, y)
		r.FillStroke()
	}
}

// renderEllipseBoundary traces the boundary as a closed polygon in data space.
// Each point is projected independently so non-uniform axis scaling is
// honored, and both renderers draw identical geometry.
func (ces CovarianceEllipseSeries) renderEllipseBoundary(r Renderer, canvasBox Box, xrange, yrange Range, style Style, ellipse CovarianceEllipse) {
	boundary := ellipse.Boundary(ces.GetSegments())
	if len(boundary) < 2 {
		return
	}

	style.GetFillAndStrokeOptions().WriteToRenderer(r)
	x, y := projectDataPoint(canvasBox, xrange, yrange, boundary[0])
	r.MoveTo(x, y)
	for index := 1; index < len(boundary); index++ {
		x, y = projectDataPoint(canvasBox, xrange, yrange, boundary[index])
		r.LineTo(x, y)
	}
	r.Close()
	r.FillStroke()
}

func (ces CovarianceEllipseSeries) renderPoint(r Renderer, canvasBox Box, xrange, yrange Range, style Style, ellipse CovarianceEllipse) {
	x, y := projectDataPoint(canvasBox, xrange, yrange, ellipse.Center)
	radius := style.GetDotWidth(DefaultCovarianceEllipsePointRadius)
	if radius <= 0 {
		radius = DefaultCovarianceEllipsePointRadius
	}
	color := style.GetStrokeColor()
	r.SetFillColor(color)
	r.SetStrokeColor(color)
	r.Circle(radius, x, y)
	r.FillStroke()
}

func (ces CovarianceEllipseSeries) renderAxes(r Renderer, canvasBox Box, xrange, yrange Range, style Style, ellipse CovarianceEllipse) {
	ux, uy := ellipse.MajorAxisVector()
	vx, vy := ellipse.MinorAxisVector()
	center := ellipse.Center

	style.GetStrokeOptions().WriteToRenderer(r)
	drawProjectedSegment(r, canvasBox, xrange, yrange,
		CovariancePoint{X: center.X - ellipse.SemiMajorAxis*ux, Y: center.Y - ellipse.SemiMajorAxis*uy},
		CovariancePoint{X: center.X + ellipse.SemiMajorAxis*ux, Y: center.Y + ellipse.SemiMajorAxis*uy})
	if ellipse.SemiMinorAxis > 0 {
		drawProjectedSegment(r, canvasBox, xrange, yrange,
			CovariancePoint{X: center.X - ellipse.SemiMinorAxis*vx, Y: center.Y - ellipse.SemiMinorAxis*vy},
			CovariancePoint{X: center.X + ellipse.SemiMinorAxis*vx, Y: center.Y + ellipse.SemiMinorAxis*vy})
	}
}

func (ces CovarianceEllipseSeries) renderCenter(r Renderer, canvasBox Box, xrange, yrange Range, style Style, ellipse CovarianceEllipse) {
	x, y := projectDataPoint(canvasBox, xrange, yrange, ellipse.Center)
	radius := 2.5
	if ces.Style.DotWidth > 0 {
		radius = ces.Style.DotWidth
	}
	color := style.GetStrokeColor()
	r.SetFillColor(color)
	r.SetStrokeColor(color)
	r.Circle(radius, x, y)
	r.FillStroke()
}

func drawProjectedSegment(r Renderer, canvasBox Box, xrange, yrange Range, from, to CovariancePoint) {
	x0, y0 := projectDataPoint(canvasBox, xrange, yrange, from)
	x1, y1 := projectDataPoint(canvasBox, xrange, yrange, to)
	r.MoveTo(x0, y0)
	r.LineTo(x1, y1)
	r.Stroke()
}

// projectDataPoint maps a data-space point to pixels using exactly the same
// transform the axes and the other series use.
func projectDataPoint(canvasBox Box, xrange, yrange Range, point CovariancePoint) (x, y int) {
	x = canvasBox.Left + xrange.Translate(point.X)
	y = canvasBox.Bottom - yrange.Translate(point.Y)
	return
}

// NewCovarianceEllipseSeries builds a series from explicit points and an
// optional scale.
func NewCovarianceEllipseSeries(samples []CovariancePoint, scales ...float64) *CovarianceEllipseSeries {
	series := &CovarianceEllipseSeries{Samples: samples}
	if len(scales) > 0 {
		series.Scale = scales[0]
	}
	return series
}

// CovarianceEllipseOverlay builds a covariance ellipse series intended to be
// appended to an existing chart's series.
//
// The returned series is unstyled: it inherits the chart's series stroke color
// (the same color the next ordinary series would use) and trails its style
// untouched, including any fill, so callers can set exactly the Style they
// want. The ellipse math and range contribution behave identically to the
// series type itself.
func CovarianceEllipseOverlay(xValues, yValues []float64, scales ...float64) *CovarianceEllipseSeries {
	series := &CovarianceEllipseSeries{
		XValues: xValues,
		YValues: yValues,
	}
	if len(scales) > 0 {
		series.Scale = scales[0]
	}
	return series
}
