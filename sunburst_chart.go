package chart

import (
	"io"
	"math"

	"github.com/golang/freetype/truetype"
	"github.com/wcharczuk/go-chart/v2/drawing"
)

const (
	// DefaultSunburstMaxDepth is the default deepest ring that is drawn when
	// SunburstChart.MaxDepth is unset. Deeper nodes are still computed by
	// ComputeSunburst; the chart simply stops drawing them.
	DefaultSunburstMaxDepth = 8
	// DefaultSunburstStrokeWidth is the default stroke width used between
	// sunburst sectors.
	DefaultSunburstStrokeWidth = 1.0
)

// SunburstChart is a chart that draws a hierarchy as concentric rings of
// sectors: the root gets the innermost ring, each level outwards gets a new
// ring, and every sector spans the angular range of its descendant leaf
// weights.
//
// The same geometry is used for PNG and SVG output, so the two renderers
// produce the same hierarchy, ring boundaries and angles.
type SunburstChart struct {
	Title      string
	TitleStyle Style

	ColorPalette ColorPalette

	Width  int
	Height int
	DPI    float64

	Background Style
	Canvas     Style
	SliceStyle Style

	Font        *truetype.Font
	defaultFont *truetype.Font

	// Root is the tree to draw. It accepts the same forms as ComputeSunburst:
	// SunburstNode, *SunburstNode, []SunburstNode or []*SunburstNode.
	Root interface{}

	// MaxDepth limits how many rings are drawn. A value of zero means "use
	// DefaultSunburstMaxDepth". A negative value draws every ring.
	MaxDepth int

	// LabelStyle is inherited by every sector label.
	LabelStyle Style
	// ShowLabels controls whether labels are drawn. Labels are drawn by
	// default; set LabelStyle.Hidden to hide them.
	ShowLabels bool
	// LabelMinAngle is the minimum sector sweep, in radians, required before a
	// label is drawn. It defaults to a small positive value so tiny sectors
	// stay unlabelled.
	LabelMinAngle float64

	// RingRatio is the inner radius of the chart as a fraction of the outer
	// radius, in [0,1). It defaults to 0, which starts the root ring at the
	// center.
	RingRatio float64

	Elements []Renderable

	// computed geometry, populated by ResolveLayout.
	layout *SunburstLayout
	err    error
}

// GetDPI returns the dpi for the chart.
func (sc SunburstChart) GetDPI(defaults ...float64) float64 {
	if sc.DPI == 0 {
		if len(defaults) > 0 {
			return defaults[0]
		}
		return DefaultDPI
	}
	return sc.DPI
}

// GetFont returns the text font.
func (sc SunburstChart) GetFont() *truetype.Font {
	if sc.Font == nil {
		return sc.defaultFont
	}
	return sc.Font
}

// GetWidth returns the chart width or the default value.
func (sc SunburstChart) GetWidth() int {
	if sc.Width == 0 {
		return DefaultChartWidth
	}
	return sc.Width
}

// GetHeight returns the chart height or the default value.
func (sc SunburstChart) GetHeight() int {
	if sc.Height == 0 {
		return DefaultChartWidth
	}
	return sc.Height
}

// GetMaxDepth returns the effective maximum drawing depth.
func (sc SunburstChart) GetMaxDepth() int {
	if sc.MaxDepth < 0 {
		return -1
	}
	if sc.MaxDepth == 0 {
		return DefaultSunburstMaxDepth
	}
	return sc.MaxDepth
}

// GetLabelMinAngle returns the minimum sweep required to draw a label.
func (sc SunburstChart) GetLabelMinAngle() float64 {
	if sc.LabelMinAngle > 0 {
		return sc.LabelMinAngle
	}
	// Roughly a two degree slice; small enough to label normal sectors,
	// large enough to skip slivers.
	return DegreesToRadians(2)
}

// GetRingRatio returns the effective inner radius ratio of the chart.
func (sc SunburstChart) GetRingRatio() float64 {
	if math.IsNaN(sc.RingRatio) || math.IsInf(sc.RingRatio, 0) || sc.RingRatio <= 0 {
		return 0
	}
	if sc.RingRatio >= 1 {
		return 1
	}
	return sc.RingRatio
}

// ResolveLayout computes and caches the chart's sunburst layout.
func (sc *SunburstChart) ResolveLayout() (*SunburstLayout, error) {
	if sc.layout == nil && sc.err == nil {
		sc.layout, sc.err = ComputeSunburst(sc.Root)
	}
	return sc.layout, sc.err
}

// Layout computes the layout without mutating the chart.
func (sc SunburstChart) Layout() (*SunburstLayout, error) {
	return ComputeSunburst(sc.Root)
}

// Sectors returns the flattened, resolved sector list.
func (sc *SunburstChart) Sectors() ([]SunburstSector, error) {
	layout, err := sc.ResolveLayout()
	if err != nil {
		return nil, err
	}
	return layout.Sectors, nil
}

// Render renders the chart with the given renderer to the given io.Writer.
func (sc SunburstChart) Render(rp RendererProvider, w io.Writer) error {
	layout, err := sc.Layout()
	if err != nil {
		return err
	}

	r, err := rp(sc.GetWidth(), sc.GetHeight())
	if err != nil {
		return err
	}

	if sc.Font == nil {
		defaultFont, err := GetDefaultFont()
		if err != nil {
			return err
		}
		sc.defaultFont = defaultFont
	}
	r.SetDPI(sc.GetDPI(DefaultDPI))

	canvasBox := sc.getDefaultCanvasBox()
	canvasBox = sc.getCircleAdjustedCanvasBox(canvasBox)
	canvasBox = sc.getTitleAdjustedCanvasBox(canvasBox)

	sc.drawBackground(r)
	sc.drawCanvas(r, canvasBox)
	sc.drawSectors(r, canvasBox, layout)
	sc.drawTitle(r)
	for _, a := range sc.Elements {
		a(r, canvasBox, sc.styleDefaultsElements())
	}

	return r.Save(w)
}

func (sc SunburstChart) drawBackground(r Renderer) {
	Draw.Box(r, Box{
		Right:  sc.GetWidth(),
		Bottom: sc.GetHeight(),
	}, sc.getBackgroundStyle())
}

func (sc SunburstChart) drawCanvas(r Renderer, canvasBox Box) {
	Draw.Box(r, canvasBox, sc.getCanvasStyle())
}

func (sc SunburstChart) drawTitle(r Renderer) {
	if len(sc.Title) > 0 && !sc.TitleStyle.Hidden {
		Draw.TextWithin(r, sc.Title, sc.Box(), sc.styleDefaultsTitle())
	}
}

// drawSectors draws every ring of the hierarchy from the inside out.
func (sc SunburstChart) drawSectors(r Renderer, canvasBox Box, layout *SunburstLayout) {
	cx, cy := canvasBox.Center()
	radius := float64(MinInt(canvasBox.Width(), canvasBox.Height())) / 2.0

	maxDepth := sc.GetMaxDepth()

	// Draw ring by ring so the nearer rings paint over the seams of further
	// rings, which keeps the hierarchy crisp in both renderers.
	for depth := 0; depth <= layout.MaxDepth; depth++ {
		if maxDepth >= 0 && depth > maxDepth {
			break
		}
		for _, sector := range layout.SectorsAtDepth(depth) {
			sc.drawSector(r, cx, cy, radius, sector)
		}
	}

	if sc.showLabels() {
		for _, sector := range layout.Sectors {
			if maxDepth >= 0 && sector.Depth > maxDepth {
				continue
			}
			sc.drawSectorLabel(r, cx, cy, radius, sector)
		}
	}
}

func (sc SunburstChart) showLabels() bool {
	return sc.ShowLabels || !sc.LabelStyle.Hidden
}

// drawSector draws a single annular sector.
func (sc SunburstChart) drawSector(r Renderer, cx, cy int, radius float64, sector SunburstSector) {
	// Precedence: the node's own style fill, then the chart's SliceStyle fill,
	// then an explicit node Color, then the palette.
	style := sector.Style.InheritFrom(sc.SliceStyle.InheritFrom(sc.styleSunburstSector(sector.ColorIndex)))
	if sector.Style.FillColor.IsZero() && sc.SliceStyle.FillColor.IsZero() {
		style.FillColor = sc.sectorColor(sector)
	}
	style.WriteToRenderer(r)

	if sector.Angle <= 0 {
		return
	}

	innerRatio := sc.GetRingRatio()
	inner := radius * (innerRatio + sector.InnerRadius*(1-innerRatio))
	outer := radius * (innerRatio + sector.OuterRadius*(1-innerRatio))

	// The renderer's arc helper cannot express a complete circle (its arc
	// endpoint would equal its start), so a full circle is drawn separately.
	fullCircle := sector.Angle >= _2pi-1e-9

	if fullCircle {
		if inner <= 0 {
			sc.fillDisc(r, cx, cy, outer)
			return
		}
		sc.fillAnnulus(r, cx, cy, inner, outer)
		return
	}

	// The layout uses the compass convention (0 at 12 o'clock, clockwise);
	// the renderer's arc convention starts at 3 o'clock, so shift by -90
	// degrees.
	start := sector.StartAngle - _pi2
	delta := sector.Angle

	if inner <= 0 {
		// Innermost ring: a wedge from the center.
		r.MoveTo(cx, cy)
		r.ArcTo(cx, cy, outer, outer, start, delta)
		r.LineTo(cx, cy)
		r.Close()
		r.FillStroke()
		return
	}

	// Annular sector: start on the outer edge, sweep forward, drop to the
	// inner edge and sweep back. The path never touches the center, so it
	// cannot paint over the inner rings.
	sx := cx + int(outer*math.Cos(start))
	sy := cy + int(outer*math.Sin(start))
	r.MoveTo(sx, sy)
	r.ArcTo(cx, cy, outer, outer, start, delta)
	r.ArcTo(cx, cy, inner, inner, start+delta, -delta)
	r.Close()
	r.FillStroke()
}

// sunburstCircleSegments is the number of straight segments used to draw a
// full circle. It is high enough that the outline is visually smooth at chart
// sizes and is shared by the PNG and SVG renderers so both agree.
const sunburstCircleSegments = 720

// fillDisc fills a complete disc as an explicit polygon.
func (sc SunburstChart) fillDisc(r Renderer, cx, cy int, radius float64) {
	r.MoveTo(cx+int(radius), cy)
	for i := 1; i <= sunburstCircleSegments; i++ {
		a := _2pi * float64(i) / float64(sunburstCircleSegments)
		r.LineTo(cx+int(radius*math.Cos(a)), cy+int(radius*math.Sin(a)))
	}
	r.Close()
	r.FillStroke()
}

// fillAnnulus draws a full ring (a complete circle with a concentric hole).
//
// It is emitted as two opposite-winding closed polygons: that renders as a ring
// under both the even-odd rule used by the raster renderer and the non-zero
// rule used by SVG, so PNG and SVG agree. Painting the hole with the canvas
// color instead would erase the inner rings.
func (sc SunburstChart) fillAnnulus(r Renderer, cx, cy int, inner, outer float64) {
	// Outer boundary, clockwise in screen coordinates.
	r.MoveTo(cx+int(outer), cy)
	for i := 1; i <= sunburstCircleSegments; i++ {
		a := _2pi * float64(i) / float64(sunburstCircleSegments)
		r.LineTo(cx+int(outer*math.Cos(a)), cy+int(outer*math.Sin(a)))
	}
	r.Close()

	// Inner boundary, counter-clockwise.
	r.MoveTo(cx+int(inner), cy)
	for i := sunburstCircleSegments - 1; i >= 0; i-- {
		a := _2pi * float64(i) / float64(sunburstCircleSegments)
		r.LineTo(cx+int(inner*math.Cos(a)), cy+int(inner*math.Sin(a)))
	}
	r.Close()

	r.FillStroke()
}

// drawSectorLabel draws a single label, rotating it to follow the ring where
// that keeps it readable.
func (sc SunburstChart) drawSectorLabel(r Renderer, cx, cy int, radius float64, sector SunburstSector) {
	name := sector.GetName()
	if name == "" {
		return
	}
	if sector.Angle < sc.GetLabelMinAngle() {
		return
	}

	labelStyle := sector.Style.InheritFrom(sc.styleSunburstLabel(sector.ColorIndex))
	labelStyle.WriteToRenderer(r)

	innerRatio := sc.GetRingRatio()
	inner := radius * (innerRatio + sector.InnerRadius*(1-innerRatio))
	outer := radius * (innerRatio + sector.OuterRadius*(1-innerRatio))
	midRadius := (inner + outer) / 2.0

	mid := sector.MidAngle()

	// Rotation is applied by the renderer around the text origin, so measure
	// under the same rotation the text will be drawn with.
	rotation := sc.labelRotation(mid)
	if rotation != 0 {
		r.SetTextRotation(rotation)
	}
	tb := r.MeasureText(name)

	x := cx + int(midRadius*math.Sin(mid)) - (tb.Width() >> 1)
	y := cy - int(midRadius*math.Cos(mid)) + (tb.Height() >> 1)

	r.Text(name, x, y)
	if rotation != 0 {
		r.ClearTextRotation()
	}
}

// labelRotation returns the rotation, in radians, that makes a label follow
// its ring. Labels on the right half read outwards; labels on the left half
// are flipped so they do not read upside down. A zero return means no
// rotation.
func (sc SunburstChart) labelRotation(mid float64) float64 {
	// Normalize the mid angle into [0, 2pi).
	angle := math.Mod(mid, _2pi)
	if angle < 0 {
		angle += _2pi
	}

	rotation := angle
	if angle >= _pi2 && angle <= 3*_pi2 {
		// Left half (including straight down): flip 180 degrees so the text
		// is upright.
		rotation = angle - _pi
	}
	return rotation
}

// sectorColor returns the color for a sector, using the palette unless the
// node supplied a color. Sectors in the same top level branch share a base
// color and get progressively lighter with depth.
func (sc SunburstChart) sectorColor(sector SunburstSector) drawing.Color {
	if !sector.Color.IsZero() {
		return sector.Color
	}
	base := sc.GetColorPalette().GetSeriesColor(sector.ColorIndex)
	if sector.Depth <= 1 {
		return base
	}
	return sunburstLighten(base, sector.Depth)
}

// sunburstLighten mixes a color towards white by an amount that grows with
// depth, keeping a branch visually related but distinguishable per ring.
//
// Depth 1 uses the branch's palette color unchanged. Each further ring lightens
// it, so the child of a branch is visibly a lighter shade of the same hue.
func sunburstLighten(c drawing.Color, depth int) drawing.Color {
	if depth <= 1 {
		return c
	}
	// 0.30 at depth 2, 0.42 at depth 3, 0.54 at depth 4; capped at 0.72 so
	// deep rings stay visible against a white canvas.
	amount := 0.30 + 0.12*float64(depth-2)
	if amount > 0.72 {
		amount = 0.72
	}
	return drawing.Color{
		R: uint8(float64(c.R) + (255-float64(c.R))*amount),
		G: uint8(float64(c.G) + (255-float64(c.G))*amount),
		B: uint8(float64(c.B) + (255-float64(c.B))*amount),
		A: c.A,
	}
}

func (sc SunburstChart) getDefaultCanvasBox() Box {
	return sc.Box()
}

func (sc SunburstChart) getCircleAdjustedCanvasBox(canvasBox Box) Box {
	circleDiameter := MinInt(canvasBox.Width(), canvasBox.Height())
	square := Box{
		Right:  circleDiameter,
		Bottom: circleDiameter,
	}
	return canvasBox.Fit(square)
}

// getTitleAdjustedCanvasBox shrinks the drawing box so a title does not cover
// the outermost ring. The result stays square and horizontally centered.
func (sc SunburstChart) getTitleAdjustedCanvasBox(canvasBox Box) Box {
	if len(sc.Title) == 0 || sc.TitleStyle.Hidden {
		return canvasBox
	}
	titleHeight := int(sc.getTitleFontSize()) + DefaultTitleTop*2
	side := canvasBox.Height() - titleHeight
	if titleHeight <= 0 || side <= 0 {
		return canvasBox
	}
	left := canvasBox.Left + (canvasBox.Width()-side)/2
	top := canvasBox.Top + titleHeight
	return Box{
		Top:    top,
		Left:   left,
		Right:  left + side,
		Bottom: top + side,
	}
}

func (sc SunburstChart) getBackgroundStyle() Style {
	return sc.Background.InheritFrom(sc.styleDefaultsBackground())
}

func (sc SunburstChart) getCanvasStyle() Style {
	return sc.Canvas.InheritFrom(sc.styleDefaultsCanvas())
}

func (sc SunburstChart) styleDefaultsCanvas() Style {
	return Style{
		FillColor:   sc.GetColorPalette().CanvasColor(),
		StrokeColor: sc.GetColorPalette().CanvasStrokeColor(),
		StrokeWidth: DefaultStrokeWidth,
	}
}

func (sc SunburstChart) styleSunburstSector(index int) Style {
	return sc.SliceStyle.InheritFrom(Style{
		StrokeColor: ColorWhite,
		StrokeWidth: DefaultSunburstStrokeWidth,
		FillColor:   sc.GetColorPalette().GetSeriesColor(index),
	})
}

func (sc SunburstChart) styleSunburstLabel(index int) Style {
	return sc.LabelStyle.InheritFrom(sc.styleDefaultsLabel())
}

func (sc SunburstChart) styleDefaultsLabel() Style {
	return Style{
		FontColor: sc.GetColorPalette().TextColor(),
		FontSize:  sc.getScaledFontSize(),
		Font:      sc.GetFont(),
	}
}

func (sc SunburstChart) styleDefaultsBackground() Style {
	return Style{
		FillColor:   sc.GetColorPalette().BackgroundColor(),
		StrokeColor: sc.GetColorPalette().BackgroundStrokeColor(),
		StrokeWidth: DefaultStrokeWidth,
	}
}

func (sc SunburstChart) styleDefaultsElements() Style {
	return Style{
		Font: sc.GetFont(),
	}
}

func (sc SunburstChart) styleDefaultsTitle() Style {
	return sc.TitleStyle.InheritFrom(Style{
		FontColor:           sc.GetColorPalette().TextColor(),
		Font:                sc.GetFont(),
		FontSize:            sc.getTitleFontSize(),
		TextHorizontalAlign: TextHorizontalAlignCenter,
		TextVerticalAlign:   TextVerticalAlignTop,
		TextWrap:            TextWrapWord,
	})
}

func (sc SunburstChart) getScaledFontSize() float64 {
	effectiveDimension := MinInt(sc.GetWidth(), sc.GetHeight())
	if effectiveDimension >= 2048 {
		return 24.0
	} else if effectiveDimension >= 1024 {
		return 16.0
	} else if effectiveDimension > 512 {
		return 12.0
	} else if effectiveDimension > 256 {
		return 10.0
	}
	return 8.0
}

func (sc SunburstChart) getTitleFontSize() float64 {
	effectiveDimension := MinInt(sc.GetWidth(), sc.GetHeight())
	if effectiveDimension >= 2048 {
		return 48
	} else if effectiveDimension >= 1024 {
		return 24
	} else if effectiveDimension >= 512 {
		return 18
	} else if effectiveDimension >= 256 {
		return 12
	}
	return 10
}

// GetColorPalette returns the color palette for the chart.
func (sc SunburstChart) GetColorPalette() ColorPalette {
	if sc.ColorPalette != nil {
		return sc.ColorPalette
	}
	return AlternateColorPalette
}

// Box returns the chart bounds as a box.
func (sc SunburstChart) Box() Box {
	dpr := sc.Background.Padding.GetRight(DefaultBackgroundPadding.Right)
	dpb := sc.Background.Padding.GetBottom(DefaultBackgroundPadding.Bottom)

	return Box{
		Top:    sc.Background.Padding.GetTop(DefaultBackgroundPadding.Top),
		Left:   sc.Background.Padding.GetLeft(DefaultBackgroundPadding.Left),
		Right:  sc.GetWidth() - dpr,
		Bottom: sc.GetHeight() - dpb,
	}
}
