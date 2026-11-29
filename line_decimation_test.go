package chart

import (
	"bytes"
	"image"
	"image/png"
	"math"
	"strings"
	"testing"

	"github.com/wcharczuk/go-chart/v2/drawing"
	"github.com/wcharczuk/go-chart/v2/testutil"
)

// lineDecimationFlatSpikeSeries is the fixed sample used throughout these
// tests: 100 points on a flat y=10 line with a single y=100 spike at index 50.
func lineDecimationFlatSpikeSeries() ContinuousSeries {
	xs := make([]float64, 100)
	ys := make([]float64, 100)
	for i := range xs {
		xs[i] = float64(i)
		ys[i] = 10.0
	}
	ys[50] = 100.0
	return ContinuousSeries{Name: "spike", XValues: xs, YValues: ys}
}

func lineDecimationRanges(domainWidth, domainHeight int) (*ContinuousRange, *ContinuousRange) {
	return &ContinuousRange{Min: 0, Max: 99, Domain: domainWidth},
		&ContinuousRange{Min: 0, Max: 100, Domain: domainHeight}
}

func lineDecimationCount(segments [][]LineDecimationPoint) int {
	total := 0
	for _, segment := range segments {
		total += len(segment)
	}
	return total
}

func TestLineDecimationZeroDisabled(t *testing.T) {
	var zero LineDecimation
	testutil.AssertTrue(t, zero.IsZero())
	testutil.AssertFalse(t, zero.IsEnabled())
	testutil.AssertFalse(t, zero.ShouldDecimate(100000))
}

func TestLineDecimationFlatSpikeReducesVertices(t *testing.T) {
	cs := lineDecimationFlatSpikeSeries()
	xr, yr := lineDecimationRanges(400, 400)
	segments := DecimateLineSeriesWithYRange(cs, xr, yr, NewBox(0, 0, 400, 400), LineDecimation{Enabled: true})

	testutil.AssertLen(t, segments, 1)
	kept := segments[0]
	if len(kept) >= 10 {
		t.Fatalf("expected heavy reduction, kept %d of 100 points", len(kept))
	}

	// The spike must remain, at its original index and value.
	var spike *LineDecimationPoint
	for i := range kept {
		if kept[i].Index == 50 {
			spike = &kept[i]
		}
	}
	testutil.AssertNotNil(t, spike)
	testutil.AssertEqual(t, 100.0, spike.Y)

	// The first and last points must survive.
	testutil.AssertEqual(t, 0, kept[0].Index)
	testutil.AssertEqual(t, 99, kept[len(kept)-1].Index)

	// Order must be strictly increasing in original index.
	for i := 1; i < len(kept); i++ {
		if kept[i].Index <= kept[i-1].Index {
			t.Fatalf("decimation reordered points at %d: %d then %d", i, kept[i-1].Index, kept[i].Index)
		}
	}
}

func TestLineDecimationKeepsSpikePixelPosition(t *testing.T) {
	cs := lineDecimationFlatSpikeSeries()
	chart := Chart{
		Width:  320,
		Height: 160,
		Series: []Series{cs},
	}

	full := renderChartToImage(t, chart)
	decimated := chart
	decimated.DecimateLines = true
	thin := renderChartToImage(t, decimated)

	if full.Bounds() != thin.Bounds() {
		t.Fatalf("canvas size changed: %v vs %v", full.Bounds(), thin.Bounds())
	}

	// The spike apex must land on the same pixel column in both images.
	fullX, fullY := topmostSeriesPixel(full)
	thinX, thinY := topmostSeriesPixel(thin)
	testutil.AssertEqual(t, fullX, thinX)
	testutil.AssertEqual(t, fullY, thinY)

	// And the rest of the image should be pixel-identical for this fixture.
	assertImagesEqual(t, full, thin)
}

func TestLineDecimationSVGPathShrinks(t *testing.T) {
	chart := Chart{
		Width:  320,
		Height: 160,
		Series: []Series{lineDecimationFlatSpikeSeries()},
	}
	decimated := chart
	decimated.DecimateLines = true

	fullSVG := renderChartToString(t, chart)
	thinSVG := renderChartToString(t, decimated)

	fullLines := strings.Count(fullSVG, "L ")
	thinLines := strings.Count(thinSVG, "L ")
	if thinLines >= fullLines {
		t.Fatalf("expected fewer SVG line segments, full=%d thin=%d", fullLines, thinLines)
	}
	if len(thinSVG) >= len(fullSVG) {
		t.Fatalf("expected smaller SVG output, full=%d thin=%d bytes", len(fullSVG), len(thinSVG))
	}
}

func TestLineDecimationPreservesMonotonicTimeOrder(t *testing.T) {
	xs := make([]float64, 50)
	ys := make([]float64, 50)
	for i := range xs {
		xs[i] = float64(i * 3)
		ys[i] = math.Sin(float64(i))
	}
	vs := ContinuousSeries{XValues: xs, YValues: ys}
	segments := DecimateLineSeriesWithYRange(vs,
		&ContinuousRange{Min: 0, Max: 147, Domain: 80},
		&ContinuousRange{Min: -1, Max: 1, Domain: 80},
		NewBox(0, 0, 80, 80), LineDecimation{Enabled: true})

	for _, segment := range segments {
		for i := 1; i < len(segment); i++ {
			if segment[i].X <= segment[i-1].X {
				t.Fatalf("non-increasing x after decimation: %v then %v", segment[i-1].X, segment[i].X)
			}
			if segment[i].Index <= segment[i-1].Index {
				t.Fatalf("non-increasing index after decimation: %d then %d", segment[i-1].Index, segment[i].Index)
			}
		}
	}
}

func TestLineDecimationGapsSplitSegments(t *testing.T) {
	vs := ContinuousSeries{
		XValues: []float64{0, 1, 2, math.NaN(), 4, 5, 6, 7},
		YValues: []float64{1, 2, 3, 4, math.NaN(), 6, 7, 8},
	}
	segments := DecimateLineSeriesWithYRange(vs,
		&ContinuousRange{Min: 0, Max: 7, Domain: 70},
		&ContinuousRange{Min: 0, Max: 8, Domain: 80},
		NewBox(0, 0, 70, 80), LineDecimation{Enabled: true})

	testutil.AssertLen(t, segments, 2)
	for index, segment := range segments {
		for _, point := range segment {
			if IsMissingValue(point.X) || IsMissingValue(point.Y) {
				t.Fatalf("segment %d retained a missing value: %+v", index, point)
			}
			if point.Segment != index {
				t.Fatalf("segment number mismatch: point %+v in segment %d", point, index)
			}
		}
	}

	// No retained point may cross a gap; indices are contiguous within each segment.
	for index, segment := range segments {
		for i := 1; i < len(segment); i++ {
			if segment[i].Index <= segment[i-1].Index {
				t.Fatalf("segment %d is out of order", index)
			}
		}
	}
}

func TestLineDecimationNonUniformXAndDuplicates(t *testing.T) {
	// Non-uniform spacing plus a duplicated X value. The duplicate must not be
	// dropped when it is the local extremum, and the original order is kept.
	vs := ContinuousSeries{
		XValues: []float64{0, 1, 1, 5, 5, 5, 40, 41},
		YValues: []float64{1, 1, 9, 9, 2, 2, 2, 3},
	}
	segments := DecimateLineSeriesWithYRange(vs,
		&ContinuousRange{Min: 0, Max: 41, Domain: 50},
		&ContinuousRange{Min: 0, Max: 9, Domain: 90},
		NewBox(0, 0, 50, 90), LineDecimation{Enabled: true})
	testutil.AssertLen(t, segments, 1)

	var sawDuplicateExtremum bool
	for _, point := range segments[0] {
		if point.Index == 2 && point.Y == 9 {
			sawDuplicateExtremum = true
		}
	}
	testutil.AssertTrue(t, sawDuplicateExtremum, "the extremum sharing a duplicate X must be retained")
}

func TestLineDecimationSecondaryAxis(t *testing.T) {
	primary := lineDecimationFlatSpikeSeries()
	secondary := lineDecimationFlatSpikeSeries()
	secondary.Name = "secondary"
	secondary.YAxis = YAxisSecondary
	for i := range secondary.YValues {
		secondary.YValues[i] *= 1000
	}

	chart := Chart{
		Width:  320,
		Height: 160,
		Series: []Series{primary, secondary},
	}
	decimated := chart
	decimated.DecimateLines = true

	full := renderChartToImage(t, chart)
	thin := renderChartToImage(t, decimated)
	assertImagesEqual(t, full, thin)
}

func TestLineDecimationDoesNotChangeRanges(t *testing.T) {
	chart := Chart{
		Series: []Series{lineDecimationFlatSpikeSeries()},
	}
	decimated := chart
	decimated.DecimateLines = true

	xr, yr, _ := chart.getRanges()
	dxr, dyr, _ := decimated.getRanges()
	testutil.AssertEqual(t, xr.GetMin(), dxr.GetMin())
	testutil.AssertEqual(t, xr.GetMax(), dxr.GetMax())
	testutil.AssertEqual(t, yr.GetMin(), dyr.GetMin())
	testutil.AssertEqual(t, yr.GetMax(), dyr.GetMax())
}

func TestLineDecimationThreshold(t *testing.T) {
	cs := lineDecimationFlatSpikeSeries()

	// A threshold above the series length leaves it untouched.
	options := LineDecimation{Enabled: true, Threshold: 1000}
	testutil.AssertFalse(t, options.ShouldDecimate(cs.Len()))

	options = LineDecimation{Enabled: true, Threshold: 10}
	testutil.AssertTrue(t, options.ShouldDecimate(cs.Len()))
}

func TestLineDecimationPreservesColumnEnvelope(t *testing.T) {
	// Dense, noisy data: for every canvas column the retained vertices must
	// still touch both the true minimum and the true maximum of that column.
	const n = 2000
	xs := make([]float64, n)
	ys := make([]float64, n)
	for i := range xs {
		xs[i] = float64(i)
		ys[i] = math.Sin(float64(i)/50)*10 + math.Mod(float64(i*37), 7)
	}
	vs := ContinuousSeries{XValues: xs, YValues: ys}
	xr := &ContinuousRange{Min: 0, Max: float64(n - 1), Domain: 399}
	yr := &ContinuousRange{Min: -20, Max: 20, Domain: 100}
	canvas := NewBox(0, 0, 400, 100)

	type extent struct {
		lo, hi int
		set    bool
	}
	expected := make([]extent, 400)
	add := func(columns []extent, x, y float64) {
		column := xr.Translate(x)
		if column < 0 || column >= len(columns) {
			return
		}
		pixelY := canvas.Bottom - yr.Translate(y)
		if !columns[column].set {
			columns[column] = extent{pixelY, pixelY, true}
			return
		}
		if pixelY < columns[column].lo {
			columns[column].lo = pixelY
		}
		if pixelY > columns[column].hi {
			columns[column].hi = pixelY
		}
	}
	for i := 0; i < n; i++ {
		add(expected, xs[i], ys[i])
	}

	actual := make([]extent, 400)
	for _, segment := range DecimateLineSeriesWithYRange(vs, xr, yr, canvas, LineDecimation{Enabled: true}) {
		for _, point := range segment {
			add(actual, point.X, point.Y)
		}
	}

	for column := range expected {
		if expected[column].set && expected[column] != actual[column] {
			t.Fatalf("column %d envelope changed: expected %+v got %+v", column, expected[column], actual[column])
		}
	}
}

func TestLineDecimationPointsFlattensInOrder(t *testing.T) {
	cs := lineDecimationFlatSpikeSeries()
	xr, yr := lineDecimationRanges(400, 400)
	points := DecimateLinePointsWithYRange(cs, xr, yr, NewBox(0, 0, 400, 400), LineDecimation{Enabled: true})
	if len(points) == 0 {
		t.Fatal("expected retained points")
	}
	for i := 1; i < len(points); i++ {
		if points[i].Index <= points[i-1].Index {
			t.Fatalf("flattened points out of order at %d", i)
		}
	}
}

func TestLineDecimationColumnWidthReducesFurther(t *testing.T) {
	cs := lineDecimationFlatSpikeSeries()
	xr, yr := lineDecimationRanges(400, 400)
	box := NewBox(0, 0, 400, 400)

	narrow := lineDecimationCount(DecimateLineSeriesWithYRange(cs, xr, yr, box, LineDecimation{Enabled: true}))
	wide := lineDecimationCount(DecimateLineSeriesWithYRange(cs, xr, yr, box, LineDecimation{Enabled: true, ColumnWidth: 40}))
	if wide > narrow {
		t.Fatalf("wider columns should not increase vertices: wide=%d narrow=%d", wide, narrow)
	}
}

func TestLineDecimationPreserveAllPoints(t *testing.T) {
	cs := lineDecimationFlatSpikeSeries()
	xr, yr := lineDecimationRanges(400, 400)
	box := NewBox(0, 0, 400, 400)

	simplified := lineDecimationCount(DecimateLineSeriesWithYRange(cs, xr, yr, box, LineDecimation{Enabled: true}))
	preserved := lineDecimationCount(DecimateLineSeriesWithYRange(cs, xr, yr, box, LineDecimation{Enabled: true, PreserveAllPoints: true}))
	if preserved < simplified {
		t.Fatalf("preserve-all should keep at least as many points: preserved=%d simplified=%d", preserved, simplified)
	}
}

func TestLineDecimationAliases(t *testing.T) {
	options := DecimationOptions{Decimate: true}
	testutil.AssertTrue(t, options.IsEnabled())

	style := Style{Downsample: true}
	testutil.AssertTrue(t, style.ShouldDecimateLines())

	chart := Chart{Decimate: true}
	testutil.AssertTrue(t, chart.GetLineDecimation().IsEnabled())

	testutil.AssertTrue(t, IsGapValue(math.NaN()))
	testutil.AssertTrue(t, IsGapValue(math.Inf(1)))
	testutil.AssertFalse(t, IsGapValue(1.5))
}

func TestLineDecimationFillPreservesPixels(t *testing.T) {
	cs := lineDecimationFlatSpikeSeries()
	cs.Style = Style{StrokeColor: drawing.ColorBlue, FillColor: drawing.ColorRed}
	chart := Chart{Width: 320, Height: 160, Series: []Series{cs}}
	decimated := chart
	decimated.DecimateLines = true

	assertImagesEqual(t, renderChartToImage(t, chart), renderChartToImage(t, decimated))
}

func TestLineDecimationDotsReduce(t *testing.T) {
	cs := lineDecimationFlatSpikeSeries()
	cs.Style = Style{DotColor: drawing.ColorBlue, DotWidth: 2}
	chart := Chart{Width: 320, Height: 160, Series: []Series{cs}}
	decimated := chart
	decimated.DecimateLines = true

	full := renderChartToString(t, chart)
	thin := renderChartToString(t, decimated)
	fullDots := strings.Count(full, "<circle")
	thinDots := strings.Count(thin, "<circle")
	if thinDots >= fullDots {
		t.Fatalf("expected fewer dots, full=%d thin=%d", fullDots, thinDots)
	}
}

func TestLineDecimationGapDoesNotConnectInSVG(t *testing.T) {
	vs := ContinuousSeries{
		XValues: []float64{0, 1, 2, math.NaN(), 4, 5, 6},
		YValues: []float64{1, 2, 3, math.NaN(), 5, 6, 7},
	}
	chart := Chart{
		Width:          200,
		Height:         100,
		DecimateLines:  true,
		XAxis:          HideXAxis(),
		YAxis:          HideYAxis(),
		YAxisSecondary: HideYAxis(),
		TitleStyle:     Hidden(),
		Series:         []Series{vs},
	}

	svg := renderChartToString(t, chart)
	// The series stroke path must contain two subpaths (two MoveTo commands)
	// for the two gap-separated runs.
	seriesPath := lineDecimationSeriesPath(svg)
	if strings.Count(seriesPath, "M ") != 2 {
		t.Fatalf("expected exactly two subpaths for a single gap, path=%q", seriesPath)
	}
}

// lineDecimationSeriesPath returns the `d` attribute of the first path in the
// SVG that draws the series line. Series paths are emitted after the canvas
// and background, and use the series stroke color, so the largest "M ... L"
// path is the series.
func lineDecimationSeriesPath(svg string) string {
	var best string
	for _, piece := range strings.Split(svg, "<path") {
		start := strings.Index(piece, `d="`)
		if start < 0 {
			continue
		}
		start += len(`d="`)
		end := strings.Index(piece[start:], `"`)
		if end < 0 {
			continue
		}
		d := piece[start : start+end]
		if strings.Contains(d, "M ") && strings.Contains(d, "L ") && len(d) > len(best) {
			best = d
		}
	}
	return best
}

func assertImagesEqual(t *testing.T, expected, actual image.Image) {
	t.Helper()
	if expected.Bounds() != actual.Bounds() {
		t.Fatalf("bounds differ: %v vs %v", expected.Bounds(), actual.Bounds())
	}
	bounds := expected.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			if at(expected, x, y) != at(actual, x, y) {
				t.Fatalf("pixel (%d,%d) differs: %v vs %v", x, y, at(expected, x, y), at(actual, x, y))
			}
		}
	}
}

func renderChartToImage(t *testing.T, c Chart) image.Image {
	t.Helper()
	buffer := bytes.NewBuffer(nil)
	testutil.AssertNil(t, c.Render(PNG, buffer))
	img, err := png.Decode(buffer)
	testutil.AssertNil(t, err)
	return img
}

func renderChartToString(t *testing.T, c Chart) string {
	t.Helper()
	buffer := bytes.NewBuffer(nil)
	testutil.AssertNil(t, c.Render(SVG, buffer))
	return buffer.String()
}

// topmostSeriesPixel returns the coordinates of the highest (smallest y)
// pixel that is not white, i.e. the top of the tallest spike.
func topmostSeriesPixel(img image.Image) (int, int) {
	bounds := img.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			if at(img, x, y) != drawing.ColorWhite {
				return x, y
			}
		}
	}
	return -1, -1
}
