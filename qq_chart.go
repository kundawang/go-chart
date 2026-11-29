package chart

import (
	"fmt"
	"io"
	"math"

	"github.com/golang/freetype/truetype"
)

// QQChart is a convenience chart that renders a quantile-quantile (Q-Q)
// comparison of two samples.
//
// XValues is the reference sample and YValues is the comparison sample. Both
// are reduced to their finite values and paired using the single quantile rule
// documented on ComputeQQPoints. The chart draws the paired quantiles as a
// scatter, plus the equality y = x reference line, with labeled axes.
//
// QQChart builds a standard Chart internally, so PNG and SVG output share the
// same axes, ranges and rendering behavior as every other chart.
type QQChart struct {
	Title      string
	TitleStyle Style

	ColorPalette ColorPalette

	Width  int
	Height int
	DPI    float64

	Background Style
	Canvas     Style

	// XAxis and YAxis are the first and second sample axes. Their Name fields
	// supply the axis labels; XAxisName/YAxisName act as fallbacks.
	XAxis XAxis
	YAxis YAxis

	Font        *truetype.Font
	defaultFont *truetype.Font

	// XValues is the reference sample, plotted on the x-axis.
	XValues []float64
	// YValues is the comparison sample, plotted on the y-axis.
	YValues []float64

	// XAxisName and YAxisName label the two sample axes. They are used only
	// when the corresponding axis Name is empty.
	XAxisName string
	YAxisName string

	// PointStyle styles the Q-Q scatter. The zero value draws dots with the
	// theme series color.
	PointStyle Style
	// ReferenceStyle styles the y = x reference line. The zero value draws a
	// dashed line in the theme series color.
	ReferenceStyle Style
	// HideReferenceLine suppresses the y = x reference line.
	HideReferenceLine bool

	Elements []Renderable
}

// GetDPI returns the dpi for the chart.
func (c QQChart) GetDPI(defaults ...float64) float64 {
	if c.DPI == 0 {
		if len(defaults) > 0 {
			return defaults[0]
		}
		return DefaultDPI
	}
	return c.DPI
}

// GetFont returns the text font.
func (c QQChart) GetFont() *truetype.Font {
	if c.Font == nil {
		return c.defaultFont
	}
	return c.Font
}

// GetWidth returns the chart width or the default value.
func (c QQChart) GetWidth() int {
	if c.Width == 0 {
		return DefaultChartWidth
	}
	return c.Width
}

// GetHeight returns the chart height or the default value.
func (c QQChart) GetHeight() int {
	if c.Height == 0 {
		return DefaultChartHeight
	}
	return c.Height
}

// QuantileSeries returns the Q-Q scatter series for the chart's two samples.
func (c QQChart) QuantileSeries() *QQSeries {
	return &QQSeries{
		Name:    "Q-Q",
		Style:   c.PointStyle,
		XValues: c.XValues,
		YValues: c.YValues,
	}
}

// ReferenceSeries returns the y = x reference line series for the chart's two
// samples, or nil when HideReferenceLine is set.
func (c QQChart) ReferenceSeries() *QQReferenceSeries {
	if c.HideReferenceLine {
		return nil
	}
	return &QQReferenceSeries{
		Name:        "y = x",
		Style:       c.referenceStyle(),
		InnerSeries: c.QuantileSeries(),
	}
}

func (c QQChart) referenceStyle() Style {
	style := c.ReferenceStyle
	if style.StrokeWidth == 0 {
		style.StrokeWidth = DefaultQQReferenceLineWidth
	}
	if len(style.StrokeDashArray) == 0 {
		style.StrokeDashArray = []float64{5.0, 5.0}
	}
	if style.StrokeColor.IsZero() {
		style.StrokeColor = ColorAlternateGray
	}
	return style
}

// Validate reports whether both samples contain at least one finite value.
func (c QQChart) Validate() error {
	if len(QQFiniteValues(c.XValues)) == 0 {
		return fmt.Errorf("qq chart; x sample requires at least one finite value")
	}
	if len(QQFiniteValues(c.YValues)) == 0 {
		return fmt.Errorf("qq chart; y sample requires at least one finite value")
	}
	return nil
}

// AsChart converts the configuration into a standard Chart.
func (c QQChart) AsChart() (*Chart, error) {
	if err := c.Validate(); err != nil {
		return nil, err
	}

	quantiles := c.QuantileSeries()
	series := []Series{quantiles}
	if reference := c.ReferenceSeries(); reference != nil {
		series = append(series, reference)
	}

	xAxis := c.XAxis
	yAxis := c.YAxis
	if xAxis.Name == "" {
		xAxis.Name = c.XAxisName
	}
	if xAxis.Name == "" {
		xAxis.Name = DefaultQQXAxisName
	}
	if yAxis.Name == "" {
		yAxis.Name = c.YAxisName
	}
	if yAxis.Name == "" {
		yAxis.Name = DefaultQQYAxisName
	}

	// Q-Q plots are read most easily when both axes cover the same joint
	// extent; only override ranges the caller left unset.
	if xAxis.Range == nil || xAxis.Range.IsZero() {
		minValue, maxValue := qqChartExtent(quantiles)
		xAxis.Range = &ContinuousRange{Min: minValue, Max: maxValue}
	}
	if yAxis.Range == nil || yAxis.Range.IsZero() {
		minValue, maxValue := qqChartExtent(quantiles)
		yAxis.Range = &ContinuousRange{Min: minValue, Max: maxValue}
	}

	ch := &Chart{
		Title:        c.Title,
		TitleStyle:   c.TitleStyle,
		ColorPalette: c.ColorPalette,
		Width:        c.GetWidth(),
		Height:       c.GetHeight(),
		DPI:          c.DPI,
		Background:   c.Background,
		Canvas:       c.Canvas,
		XAxis:        xAxis,
		YAxis:        yAxis,
		Font:         c.Font,
		Series:       series,
		Elements:     c.Elements,
	}
	return ch, nil
}

// Render renders the chart with the given renderer provider to the writer.
func (c QQChart) Render(rp RendererProvider, w io.Writer) error {
	ch, err := c.AsChart()
	if err != nil {
		return err
	}
	if ch.Font == nil {
		if f, fontErr := GetDefaultFont(); fontErr == nil {
			ch.Font = f
		}
	}
	return ch.Render(rp, w)
}

// qqChartExtent returns the joint minimum and maximum of a Q-Q series, padded
// with a documented margin so that single-valued or constant samples still
// produce a non-zero, renderable range.
func qqChartExtent(series *QQSeries) (minValue, maxValue float64) {
	minValue, maxValue, ok := qqExtent(series)
	if !ok {
		return 0, 1
	}
	if minValue == maxValue {
		// A constant sample cannot form a range on its own. Pad by half of the
		// value's magnitude (or one unit at the origin) on each side.
		padding := math.Abs(minValue) / 2
		if padding == 0 {
			padding = 1
		}
		return minValue - padding, maxValue + padding
	}
	return minValue, maxValue
}
