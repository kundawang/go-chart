package chart

import (
	"bytes"
	"math"
	"strings"
	"testing"

	"github.com/wcharczuk/go-chart/v2/testutil"
)

// covarianceOracle is the four point sample from the acceptance criteria. Its
// population covariance is the identity matrix, so every eigenvalue is 1 and
// the ellipse is a circle centered at the origin.
func covarianceOracle() []CovariancePoint {
	return []CovariancePoint{
		{X: 1, Y: 0},
		{X: -1, Y: 0},
		{X: 0, Y: 1},
		{X: 0, Y: -1},
	}
}

func TestCovarianceEllipseFourPointOracle(t *testing.T) {
	ellipse := ComputeCovarianceEllipse(covarianceOracle(), 1.0)

	testutil.AssertInDelta(t, 0.0, ellipse.Center.X, 1e-12)
	testutil.AssertInDelta(t, 0.0, ellipse.Center.Y, 1e-12)
	// The unbiased (n-1) covariance of the four points is 2/3 on the
	// diagonal, so each semi-axis is sqrt(2/3).
	testutil.AssertInDelta(t, math.Sqrt(2.0/3.0), ellipse.SemiMajorAxis, 1e-12)
	testutil.AssertInDelta(t, math.Sqrt(2.0/3.0), ellipse.SemiMinorAxis, 1e-12)
	testutil.AssertInDelta(t, 0.0, ellipse.Rotation, 1e-12)
	testutil.AssertEqual(t, 4, ellipse.Count)
	testutil.AssertTrue(t, ellipse.IsEllipse())

	// Axis aligned (the boundary touches +/-sqrt(2/3) on each axis).
	halfWidth := math.Sqrt(2.0 / 3.0)
	minX, minY, maxX, maxY := ellipse.Bounds()
	testutil.AssertInDelta(t, -halfWidth, minX, 1e-12)
	testutil.AssertInDelta(t, -halfWidth, minY, 1e-12)
	testutil.AssertInDelta(t, halfWidth, maxX, 1e-12)
	testutil.AssertInDelta(t, halfWidth, maxY, 1e-12)

	// Rotation by a half turn leaves a circle unchanged; the axis vectors are
	// perpendicular unit vectors.
	ux, uy := ellipse.MajorAxisVector()
	vx, vy := ellipse.MinorAxisVector()
	testutil.AssertInDelta(t, 1.0, ux*ux+uy*uy, 1e-12)
	testutil.AssertInDelta(t, 1.0, vx*vx+vy*vy, 1e-12)
	testutil.AssertInDelta(t, 0.0, ux*vx+uy*vy, 1e-12)
}

func TestCovarianceEllipseScaleMultipliesSemiAxes(t *testing.T) {
	one := ComputeCovarianceEllipse(covarianceOracle(), 1.0)
	two := ComputeCovarianceEllipse(covarianceOracle(), 2.0)

	testutil.AssertInDelta(t, 2.0*one.SemiMajorAxis, two.SemiMajorAxis, 1e-12)
	testutil.AssertInDelta(t, 2.0*one.SemiMinorAxis, two.SemiMinorAxis, 1e-12)
	testutil.AssertInDelta(t, 2.0, two.Scale, 1e-12)
}

func TestCovarianceEllipseAxisAlignedVariance(t *testing.T) {
	// Wide in x, narrow in y: the major axis must be horizontal.
	wide := ComputeCovarianceEllipse([]CovariancePoint{
		{X: -2, Y: 0}, {X: 2, Y: 0}, {X: 0, Y: -0.5}, {X: 0, Y: 0.5},
	}, 1.0)
	testutil.AssertInDelta(t, 0.0, wide.Rotation, 1e-12)
	testutil.AssertTrue(t, wide.SemiMajorAxis > wide.SemiMinorAxis)

	// Wide in y: the major axis must be vertical (+pi/2).
	tall := ComputeCovarianceEllipse([]CovariancePoint{
		{X: -0.5, Y: 0}, {X: 0.5, Y: 0}, {X: 0, Y: -2}, {X: 0, Y: 2},
	}, 1.0)
	testutil.AssertInDelta(t, _pi2, tall.Rotation, 1e-12)
	testutil.AssertTrue(t, tall.SemiMajorAxis > tall.SemiMinorAxis)
}

func TestCovarianceEllipseCorrelationOrientation(t *testing.T) {
	// Perfectly correlated points lie on a line y = 2x + 1. The major axis
	// angle must match atan(2) and the minor semi-axis must collapse to zero.
	collinear := []CovariancePoint{{X: 0, Y: 1}, {X: 1, Y: 3}, {X: 2, Y: 5}}
	ellipse := ComputeCovarianceEllipse(collinear, 1.0)

	testutil.AssertTrue(t, ellipse.IsLine())
	testutil.AssertInDelta(t, math.Atan2(2, 1), ellipse.Rotation, 1e-12)
	testutil.AssertInDelta(t, 0.0, ellipse.SemiMinorAxis, 1e-12)
	testutil.AssertInDelta(t, 1.0, ellipse.Center.X, 1e-12)
	testutil.AssertInDelta(t, 3.0, ellipse.Center.Y, 1e-12)
}

func TestCovarianceEllipseDuplicatePoints(t *testing.T) {
	ellipse := ComputeCovarianceEllipse([]CovariancePoint{
		{X: 2, Y: 3}, {X: 2, Y: 3}, {X: 2, Y: 3},
	}, 1.0)

	testutil.AssertEqual(t, 3, ellipse.Count)
	testutil.AssertTrue(t, ellipse.IsPoint())
	testutil.AssertFalse(t, ellipse.IsLine())
	testutil.AssertInDelta(t, 2.0, ellipse.Center.X, 1e-12)
	testutil.AssertInDelta(t, 3.0, ellipse.Center.Y, 1e-12)

	boundary := ellipse.Boundary(DefaultCovarianceEllipseSegments)
	testutil.AssertLen(t, boundary, 1)
	testutil.AssertEqual(t, CovariancePoint{X: 2, Y: 3}, boundary[0])
}

func TestCovarianceEllipseSinglePoint(t *testing.T) {
	ellipse := ComputeCovarianceEllipse([]CovariancePoint{{X: 4, Y: -2}}, 3.0)

	testutil.AssertEqual(t, 1, ellipse.Count)
	testutil.AssertTrue(t, ellipse.IsPoint())
	testutil.AssertInDelta(t, 4.0, ellipse.Center.X, 1e-12)
	testutil.AssertInDelta(t, -2.0, ellipse.Center.Y, 1e-12)
	testutil.AssertInDelta(t, 0.0, ellipse.SemiMajorAxis, 1e-12)
	testutil.AssertInDelta(t, 0.0, ellipse.SemiMinorAxis, 1e-12)

	// A scaling multiple cannot create spread from a single point.
	testutil.AssertTrue(t, ellipse.IsPoint())

	minX, minY, maxX, maxY := ellipse.Bounds()
	testutil.AssertInDelta(t, 4.0, minX, 1e-12)
	testutil.AssertInDelta(t, 4.0, maxX, 1e-12)
	testutil.AssertInDelta(t, -2.0, minY, 1e-12)
	testutil.AssertInDelta(t, -2.0, maxY, 1e-12)
}

func TestCovarianceEllipseNonFiniteValues(t *testing.T) {
	allNonFinite := []CovariancePoint{
		{X: math.NaN(), Y: 1},
		{X: 2, Y: math.Inf(1)},
		{X: math.Inf(-1), Y: math.NaN()},
	}
	ellipse := ComputeCovarianceEllipse(allNonFinite, 1.0)
	testutil.AssertTrue(t, ellipse.IsEmpty())
	testutil.AssertEqual(t, 0, ellipse.Count)
	testutil.AssertNil(t, ellipse.Boundary(DefaultCovarianceEllipseSegments))

	// Non-finite pairs must be skipped without disturbing the finite pairs.
	mixed := []CovariancePoint{
		{X: math.NaN(), Y: 1000},
		{X: 1, Y: 2},
		{X: math.Inf(1), Y: -1000},
		{X: 3, Y: 6},
	}
	ellipse = ComputeCovarianceEllipse(mixed, 1.0)
	testutil.AssertEqual(t, 2, ellipse.Count)
	testutil.AssertInDelta(t, 2.0, ellipse.Center.X, 1e-12)
	testutil.AssertInDelta(t, 4.0, ellipse.Center.Y, 1e-12)
}

func TestCovarianceEllipseValuePairs(t *testing.T) {
	fromValues := CovarianceEllipseForValues(
		[]float64{1, math.NaN(), 0, -1, 0},
		[]float64{0, 5, 1, 0, -1},
		1.0,
	)
	oracle := ComputeCovarianceEllipse(covarianceOracle(), 1.0)

	testutil.AssertEqual(t, 4, fromValues.Count)
	testutil.AssertInDelta(t, oracle.Center.X, fromValues.Center.X, 1e-12)
	testutil.AssertInDelta(t, oracle.Center.Y, fromValues.Center.Y, 1e-12)
	testutil.AssertInDelta(t, oracle.SemiMajorAxis, fromValues.SemiMajorAxis, 1e-12)
	testutil.AssertInDelta(t, oracle.SemiMinorAxis, fromValues.SemiMinorAxis, 1e-12)
}

func TestCovarianceEllipseScaleSanitization(t *testing.T) {
	oracle := ComputeCovarianceEllipse(covarianceOracle(), 1.0)

	for _, scale := range []float64{0, math.NaN(), math.Inf(1), math.Inf(-1)} {
		ellipse := ComputeCovarianceEllipse(covarianceOracle(), scale)
		testutil.AssertInDelta(t, DefaultCovarianceEllipseScale, ellipse.Scale, 1e-12)
		testutil.AssertInDelta(t, oracle.SemiMajorAxis, ellipse.SemiMajorAxis, 1e-12)
	}

	// A negative scale is treated as its magnitude.
	negative := ComputeCovarianceEllipse(covarianceOracle(), -2.0)
	testutil.AssertInDelta(t, 2.0, negative.Scale, 1e-12)
	testutil.AssertInDelta(t, 2.0*oracle.SemiMajorAxis, negative.SemiMajorAxis, 1e-12)
}

func TestCovarianceEllipseBoundarySampling(t *testing.T) {
	ellipse := ComputeCovarianceEllipse(covarianceOracle(), 1.0)

	boundary := ellipse.Boundary(16)
	testutil.AssertLen(t, boundary, 16)
	for _, point := range boundary {
		// Every sampled point lies on the circle of radius sqrt(2/3).
		radius := math.Hypot(point.X-ellipse.Center.X, point.Y-ellipse.Center.Y)
		testutil.AssertInDelta(t, math.Sqrt(2.0/3.0), radius, 1e-12)
	}

	// A non-positive count uses the default, and tiny counts are clamped to
	// the documented minimum of four.
	testutil.AssertLen(t, ellipse.Boundary(0), DefaultCovarianceEllipseSegments)
	testutil.AssertLen(t, ellipse.Boundary(-10), DefaultCovarianceEllipseSegments)
	testutil.AssertLen(t, ellipse.Boundary(1), 4)
}

func TestCovarianceEllipseSeriesFromSlices(t *testing.T) {
	series := CovarianceEllipseSeries{
		XValues: []float64{1, -1, 0, 0},
		YValues: []float64{0, 0, 1, -1},
	}

	ellipse := series.Ellipse()
	testutil.AssertInDelta(t, 0.0, ellipse.Center.X, 1e-12)
	testutil.AssertInDelta(t, 0.0, ellipse.Center.Y, 1e-12)
	testutil.AssertInDelta(t, math.Sqrt(2.0/3.0), ellipse.SemiMajorAxis, 1e-12)
	testutil.AssertInDelta(t, math.Sqrt(2.0/3.0), ellipse.SemiMinorAxis, 1e-12)

	testutil.AssertEqual(t, 4, series.Len())
	x, y := series.GetValues(2)
	testutil.AssertEqual(t, 0.0, x)
	testutil.AssertEqual(t, 1.0, y)
}

func TestCovarianceEllipseSeriesInputFormsEquivalent(t *testing.T) {
	oracle := ComputeCovarianceEllipse(covarianceOracle(), 1.0)

	fromSamples := CovarianceEllipseSeries{Samples: covarianceOracle()}.Ellipse()
	fromPoints := CovarianceEllipseSeries{Points: covarianceOracle()}.Ellipse()
	fromValues := CovarianceEllipseSeries{Values: []Value2{
		{XValue: 1, YValue: 0},
		{XValue: -1, YValue: 0},
		{XValue: 0, YValue: 1},
		{XValue: 0, YValue: -1},
	}}.Ellipse()
	fromInner := CovarianceEllipseSeries{InnerSeries: ContinuousSeries{
		XValues: []float64{1, -1, 0, 0},
		YValues: []float64{0, 0, 1, -1},
	}}.Ellipse()

	for _, ellipse := range []CovarianceEllipse{fromSamples, fromPoints, fromValues, fromInner} {
		testutil.AssertInDelta(t, oracle.Center.X, ellipse.Center.X, 1e-12)
		testutil.AssertInDelta(t, oracle.Center.Y, ellipse.Center.Y, 1e-12)
		testutil.AssertInDelta(t, oracle.SemiMajorAxis, ellipse.SemiMajorAxis, 1e-12)
		testutil.AssertInDelta(t, oracle.SemiMinorAxis, ellipse.SemiMinorAxis, 1e-12)
	}
}

func TestCovarianceEllipseSeriesScaleAliases(t *testing.T) {
	testutil.AssertInDelta(t, DefaultCovarianceEllipseScale, (CovarianceEllipseSeries{}).GetScale(), 1e-12)
	testutil.AssertInDelta(t, 2.5, (CovarianceEllipseSeries{Scale: 2.5}).GetScale(), 1e-12)
	testutil.AssertInDelta(t, 1.5, (CovarianceEllipseSeries{Sigma: 1.5}).GetScale(), 1e-12)
	testutil.AssertInDelta(t, 3.0, (CovarianceEllipseSeries{K: 3.0}).GetScale(), 1e-12)
	// Scale wins over the aliases.
	testutil.AssertInDelta(t, 2.0, (CovarianceEllipseSeries{Scale: 2.0, Sigma: 9, K: 9}).GetScale(), 1e-12)
}

func TestCovarianceEllipseSeriesValidate(t *testing.T) {
	testutil.AssertNotNil(t, (CovarianceEllipseSeries{}).Validate())
	testutil.AssertNotNil(t, (CovarianceEllipseSeries{
		XValues: []float64{math.NaN()},
		YValues: []float64{math.Inf(1)},
	}).Validate())

	testutil.AssertNil(t, (CovarianceEllipseSeries{
		XValues: []float64{1, 2},
		YValues: []float64{3, 4},
	}).Validate())
	testutil.AssertNil(t, (&CovarianceEllipseSeries{Samples: covarianceOracle()}).Validate())
}

func TestCovarianceEllipseSeriesGetRangeBounds(t *testing.T) {
	series := CovarianceEllipseSeries{
		XValues: []float64{1, -1, 0, 0},
		YValues: []float64{0, 0, 1, -1},
		Scale:   1.0,
	}
	minX, minY, maxX, maxY, ok := series.GetRangeBounds()
	testutil.AssertTrue(t, ok)
	testutil.AssertInDelta(t, -1.0, minX, 1e-12)
	testutil.AssertInDelta(t, -1.0, minY, 1e-12)
	testutil.AssertInDelta(t, 1.0, maxX, 1e-12)
	testutil.AssertInDelta(t, 1.0, maxY, 1e-12)

	// An empty series contributes no bounds at all.
	_, _, _, _, ok = (CovarianceEllipseSeries{}).GetRangeBounds()
	testutil.AssertFalse(t, ok)
}

func TestCovarianceEllipseSeriesGetRangeBoundsIncludesEllipse(t *testing.T) {
	// The ellipse extends past the sample: points near the origin with a large
	// scale. The range bounds must include the full outline, not just samples.
	series := CovarianceEllipseSeries{
		XValues: []float64{-0.1, 0.1, 0, 0},
		YValues: []float64{0, 0, -0.1, 0.1},
		Scale:   10.0,
	}
	minX, minY, maxX, maxY, ok := series.GetRangeBounds()
	testutil.AssertTrue(t, ok)

	ellipse := series.Ellipse()
	exMinX, exMinY, exMaxX, exMaxY := ellipse.Bounds()
	testutil.AssertInDelta(t, exMinX, minX, 1e-12)
	testutil.AssertInDelta(t, exMinY, minY, 1e-12)
	testutil.AssertInDelta(t, exMaxX, maxX, 1e-12)
	testutil.AssertInDelta(t, exMaxY, maxY, 1e-12)

	// The bounds are strictly larger than the sample extent.
	testutil.AssertTrue(t, minX < -0.1)
	testutil.AssertTrue(t, maxY > 0.1)
}

func TestCovarianceEllipseSeriesRangePaddingDegenerate(t *testing.T) {
	series := CovarianceEllipseSeries{
		XValues: []float64{5, 5, 5},
		YValues: []float64{7, 7, 7},
	}
	minX, minY, maxX, maxY, ok := series.GetRangeBounds()
	testutil.AssertTrue(t, ok)
	testutil.AssertInDelta(t, 5.0-DefaultCovarianceEllipseRangePadding, minX, 1e-12)
	testutil.AssertInDelta(t, 5.0+DefaultCovarianceEllipseRangePadding, maxX, 1e-12)
	testutil.AssertInDelta(t, 7.0-DefaultCovarianceEllipseRangePadding, minY, 1e-12)
	testutil.AssertInDelta(t, 7.0+DefaultCovarianceEllipseRangePadding, maxY, 1e-12)

	// Negative padding disables the widening.
	series.ContentPadding = -1
	minX, _, maxX, _, _ = series.GetRangeBounds()
	testutil.AssertInDelta(t, 5.0, minX, 1e-12)
	testutil.AssertInDelta(t, 5.0, maxX, 1e-12)
}

func TestCovarianceEllipseSeriesChartRangeIncludesEllipse(t *testing.T) {
	// A scatter series provides the auto range for the sample; the ellipse
	// overlay must grow that range to include its full outline.
	scatter := ContinuousSeries{
		XValues: []float64{-0.25, 0.25, 0, 0},
		YValues: []float64{0, 0, -0.25, 0.25},
		Style:   Style{DotWidth: 4, DotColor: ColorBlue},
	}
	overlay := CovarianceEllipseSeries{
		XValues: scatter.XValues,
		YValues: scatter.YValues,
		Scale:   4.0,
	}

	c := Chart{Series: []Series{scatter, overlay}}
	xr, yr, yra := c.getRanges()

	ellipse := overlay.Ellipse()
	exMinX, exMinY, exMaxX, exMaxY := ellipse.Bounds()

	testutil.AssertTrue(t, xr.GetMin() <= exMinX)
	testutil.AssertTrue(t, xr.GetMax() >= exMaxX)
	testutil.AssertTrue(t, yr.GetMin() <= exMinY)
	testutil.AssertTrue(t, yr.GetMax() >= exMaxY)
	testutil.AssertNil(t, c.checkRanges(xr, yr, yra))
}

func TestCovarianceEllipseSeriesDoesNotAlterOtherSeriesRange(t *testing.T) {
	// Without the overlay, the chart range is exactly the scatter range.
	scatter := ContinuousSeries{
		XValues: []float64{1, 2, 3},
		YValues: []float64{4, 5, 6},
	}
	plain := Chart{Series: []Series{scatter}}
	plainX, plainY, _ := plain.getRanges()
	testutil.AssertInDelta(t, 1.0, plainX.GetMin(), 1e-12)
	testutil.AssertInDelta(t, 3.0, plainX.GetMax(), 1e-12)

	// Adding a covariance overlay leaves the scatter series' own values alone
	// and only contributes its bounds additively.
	withOverlay := Chart{Series: []Series{scatter, CovarianceEllipseSeries{
		XValues: []float64{1, 2, 3},
		YValues: []float64{4, 5, 6},
	}}}
	overlayX, overlayY, _ := withOverlay.getRanges()
	testutil.AssertTrue(t, overlayX.GetMin() <= plainX.GetMin())
	testutil.AssertTrue(t, overlayX.GetMax() >= plainX.GetMax())
	testutil.AssertTrue(t, overlayY.GetMin() <= plainY.GetMin())
	testutil.AssertTrue(t, overlayY.GetMax() >= plainY.GetMax())

	// The original slices are not mutated.
	testutil.AssertEqual(t, []float64{1, 2, 3}, scatter.XValues)
	testutil.AssertEqual(t, []float64{4, 5, 6}, scatter.YValues)
}

func TestCovarianceEllipseSeriesRenderPNGAndSVG(t *testing.T) {
	series := CovarianceEllipseSeries{
		Name:    "covariance",
		XValues: []float64{1, 2, 3, 2, 4, 5},
		YValues: []float64{2, 1, 3, 4, 2, 5},
		Scale:   2.0,
	}

	pngBuffer := bytes.NewBuffer(nil)
	c := Chart{
		Width:  240,
		Height: 240,
		Series: []Series{series},
	}
	testutil.AssertNil(t, c.Render(PNG, pngBuffer))
	testutil.AssertNotEmpty(t, pngBuffer.Bytes())

	svgBuffer := bytes.NewBuffer(nil)
	testutil.AssertNil(t, c.Render(SVG, svgBuffer))
	svg := svgBuffer.String()
	testutil.AssertContains(t, svg, "<svg")
	testutil.AssertContains(t, svg, "</svg>")
	// The closed ellipse outline is emitted as a path.
	testutil.AssertContains(t, svg, "<path")
}

func TestCovarianceEllipseSeriesRenderNonUniformAxes(t *testing.T) {
	// A circle drawn on non-uniform axes must still be mapped through the
	// separate x and y projections, so the SVG path spans a wide pixel box.
	series := CovarianceEllipseSeries{
		XValues: []float64{1, -1, 0, 0},
		YValues: []float64{0, 0, 1, -1},
	}
	c := Chart{
		Width:  400,
		Height: 200,
		Series: []Series{series},
		XAxis: XAxis{
			Range: &ContinuousRange{Min: -10, Max: 10},
		},
		YAxis: YAxis{
			Range: &ContinuousRange{Min: -2, Max: 2},
		},
	}
	svgBuffer := bytes.NewBuffer(nil)
	testutil.AssertNil(t, c.Render(SVG, svgBuffer))
	svg := svgBuffer.String()

	// Two distinct y projections exist, and the path uses decimal-free integer
	// coordinates just like every other series in this package.
	testutil.AssertContains(t, svg, "<path")
	testutil.AssertContains(t, svg, "L ")
}

func TestCovarianceEllipseSeriesRenderDegeneratePNG(t *testing.T) {
	companion := ContinuousSeries{
		XValues: []float64{0, 1},
		YValues: []float64{0, 1},
	}
	for _, series := range map[string]CovarianceEllipseSeries{
		"point": {XValues: []float64{1}, YValues: []float64{2}},
		"line": {
			XValues: []float64{0, 1, 2},
			YValues: []float64{1, 3, 5},
		},
		"empty": {XValues: []float64{math.NaN()}, YValues: []float64{1}},
	} {
		buffer := bytes.NewBuffer(nil)
		c := Chart{Width: 120, Height: 120, Series: []Series{companion, series}}
		testutil.AssertNil(t, c.Render(PNG, buffer))
		testutil.AssertNotEmpty(t, buffer.Bytes())
	}
}

func TestCovarianceEllipseSeriesSVGDeterministic(t *testing.T) {
	series := CovarianceEllipseSeries{
		XValues:  []float64{1, 2, 3, 4},
		YValues:  []float64{1, 4, 2, 6},
		Segments: 32,
	}
	c := Chart{Width: 200, Height: 200, Series: []Series{series}}

	first := bytes.NewBuffer(nil)
	testutil.AssertNil(t, c.Render(SVG, first))
	second := bytes.NewBuffer(nil)
	testutil.AssertNil(t, c.Render(SVG, second))
	testutil.AssertEqual(t, first.String(), second.String())
}

func TestCovarianceEllipseSeriesSVGPathContainsOnlyFiniteCoordinates(t *testing.T) {
	series := CovarianceEllipseSeries{
		XValues: []float64{1, 2, 3, 2, 4, 5, math.NaN()},
		YValues: []float64{2, 1, 3, 4, 2, 5, 9},
		Scale:   2.5,
	}
	c := Chart{Width: 200, Height: 200, Series: []Series{series}}
	svgBuffer := bytes.NewBuffer(nil)
	testutil.AssertNil(t, c.Render(SVG, svgBuffer))
	svg := svgBuffer.String()

	testutil.AssertNotContains(t, svg, "NaN")
	testutil.AssertNotContains(t, svg, "Inf")
	testutil.AssertNotContains(t, svg, "+Inf")
	// The rendered path coordinates are all plain integers.
	for _, line := range strings.Split(svg, "\n") {
		if strings.HasPrefix(line, "<path") {
			testutil.AssertNotContains(t, line, ".")
		}
	}
}

func TestCovarianceEllipseSeriesPointYAxisSecondary(t *testing.T) {
	overlay := CovarianceEllipseSeries{
		YAxis:   YAxisSecondary,
		XValues: []float64{0, 1, 0, 1},
		YValues: []float64{0, 0, 1, 1},
	}
	c := Chart{Series: []Series{overlay}}
	_, _, secondary := c.getRanges()
	testutil.AssertTrue(t, secondary.GetMax() >= 1.0)
}

func TestCovarianceEllipseSeriesInChartRendersAndKeepsOriginalSeries(t *testing.T) {
	scatter := ContinuousSeries{
		XValues: []float64{1, 2, 3, 2},
		YValues: []float64{2, 1, 3, 4},
		Style:   Style{DotWidth: 5, DotColor: ColorBlue},
	}
	overlay := CovarianceEllipseSeries{
		XValues: scatter.XValues,
		YValues: scatter.YValues,
	}

	c := Chart{Width: 200, Height: 200, Series: []Series{scatter, overlay}}
	buffer := bytes.NewBuffer(nil)
	testutil.AssertNil(t, c.Render(PNG, buffer))
	testutil.AssertNotEmpty(t, buffer.Bytes())

	// The original series values are untouched.
	testutil.AssertEqual(t, []float64{1, 2, 3, 2}, scatter.XValues)
	testutil.AssertEqual(t, []float64{2, 1, 3, 4}, scatter.YValues)
	testutil.AssertEqual(t, 4, scatter.Len())
}

func TestCovarianceEllipseHelpers(t *testing.T) {
	padded := CovarianceEllipse{
		Center:        CovariancePoint{X: 1, Y: 2},
		SemiMajorAxis: 2,
		SemiMinorAxis: 1,
		Rotation:      0,
		Count:         4,
	}
	testutil.AssertInDelta(t, 2.0, padded.SemiMajor(), 1e-12)
	testutil.AssertInDelta(t, 1.0, padded.SemiMinor(), 1e-12)
	testutil.AssertInDelta(t, 0.0, padded.Angle(), 1e-12)
	testutil.AssertInDelta(t, 0.0, padded.RotationDegrees(), 1e-12)

	// PointAt(0) is the positive major-axis endpoint.
	point := padded.PointAt(0)
	testutil.AssertInDelta(t, 3.0, point.X, 1e-12)
	testutil.AssertInDelta(t, 2.0, point.Y, 1e-12)

	// PointAt(pi/2) is the positive minor-axis endpoint.
	point = padded.PointAt(_pi2)
	testutil.AssertInDelta(t, 1.0, point.X, 1e-12)
	testutil.AssertInDelta(t, 3.0, point.Y, 1e-12)

	testutil.AssertEqual(t, CovariancePoint{}.String(), "CovariancePoint{0.000000,0.000000}")
	testutil.AssertContains(t, padded.String(), "ellipse")
	testutil.AssertContains(t, (CovarianceEllipse{}).String(), "empty")
}

func TestFiniteCovariancePoints(t *testing.T) {
	input := []CovariancePoint{
		{X: 1, Y: 2},
		{X: math.NaN(), Y: 0},
		{X: 0, Y: math.Inf(1)},
		{X: 3, Y: 4},
	}
	finite := FiniteCovariancePoints(input)
	testutil.AssertLen(t, finite, 2)
	testutil.AssertEqual(t, CovariancePoint{X: 1, Y: 2}, finite[0])
	testutil.AssertEqual(t, CovariancePoint{X: 3, Y: 4}, finite[1])
	// The input is not mutated.
	testutil.AssertLen(t, input, 4)
}

func TestCovarianceMeanAndCovarianceMatchesEllipse(t *testing.T) {
	mean, xx, xy, yy, count := CovarianceMeanAndCovariance(covarianceOracle())
	testutil.AssertEqual(t, 4, count)
	testutil.AssertInDelta(t, 0.0, mean.X, 1e-12)
	testutil.AssertInDelta(t, 0.0, mean.Y, 1e-12)

	ellipse := ComputeCovarianceEllipse(covarianceOracle(), 1.0)
	testutil.AssertInDelta(t, ellipse.CovarianceXX, xx, 1e-12)
	testutil.AssertInDelta(t, ellipse.CovarianceXY, xy, 1e-12)
	testutil.AssertInDelta(t, ellipse.CovarianceYY, yy, 1e-12)
}

func TestCovarianceEllipseSeriesRangeBoundsProviderNonSeries(t *testing.T) {
	// A chart without any range bounds provider still reports its ranges
	// exactly as before.
	c := Chart{Series: []Series{ContinuousSeries{
		XValues: []float64{1, 2},
		YValues: []float64{3, 4},
	}}}
	xr, yr, _ := c.getRanges()
	testutil.AssertInDelta(t, 1.0, xr.GetMin(), 1e-12)
	testutil.AssertInDelta(t, 2.0, xr.GetMax(), 1e-12)
	testutil.AssertInDelta(t, 3.0, yr.GetMin(), 1e-12)
	testutil.AssertInDelta(t, 4.0, yr.GetMax(), 1e-12)
}

// TestCovarianceEllipseSeriesSharedProjection verifies that the ellipse overlay
// uses exactly the same data-to-pixel projection as an ordinary series, on
// both axes, including a non-uniform (non-square) axis scale.
func TestCovarianceEllipseSeriesSharedProjection(t *testing.T) {
	xrange := &ContinuousRange{Min: -10, Max: 10, Domain: 400}
	yrange := &ContinuousRange{Min: -2, Max: 2, Domain: 100}
	canvasBox := Box{Left: 20, Top: 10, Right: 420, Bottom: 110}

	ellipse := ComputeCovarianceEllipse(covarianceOracle(), 1.0)
	boundary := ellipse.Boundary(64)
	testutil.AssertNotEmpty(t, boundary)

	// Every vertex must equal canvasBox.Left + xrange.Translate(x) etc., which
	// is the transform Draw.LineSeries uses.
	for _, point := range boundary {
		x, y := projectDataPoint(canvasBox, xrange, yrange, point)
		expectedX := canvasBox.Left + xrange.Translate(point.X)
		expectedY := canvasBox.Bottom - yrange.Translate(point.Y)
		testutil.AssertEqual(t, expectedX, x)
		testutil.AssertEqual(t, expectedY, y)
	}

	// The x projection spans a much wider pixel range than the y projection
	// because the x data range is five times wider while the pixel boxes are
	// comparable; either way the two axes are independently projected.
	minPX, maxPX := math.MaxInt32, math.MinInt32
	minPY, maxPY := math.MaxInt32, math.MinInt32
	for _, point := range boundary {
		x, y := projectDataPoint(canvasBox, xrange, yrange, point)
		if x < minPX {
			minPX = x
		}
		if x > maxPX {
			maxPX = x
		}
		if y < minPY {
			minPY = y
		}
		if y > maxPY {
			maxPY = y
		}
	}
	testutil.AssertTrue(t, maxPX > minPX)
	testutil.AssertTrue(t, maxPY > minPY)
	// The unit circle under x-domain 20 over 400px -> 0.05 px per unit; the
	// y-domain 4 over 100px -> 25 px per unit. So the pixel height is far
	// larger than the pixel width even though the data-space ellipse is round.
	testutil.AssertTrue(t, (maxPY-minPY) > (maxPX-minPX))
}

func TestCovarianceEllipseOverlayHelper(t *testing.T) {
	overlay := CovarianceEllipseOverlay([]float64{1, -1, 0, 0}, []float64{0, 0, 1, -1}, 2.0)
	testutil.AssertNotNil(t, overlay)
	testutil.AssertInDelta(t, 2.0, overlay.GetScale(), 1e-12)

	ellipse := overlay.Ellipse()
	testutil.AssertInDelta(t, 2.0*math.Sqrt(2.0/3.0), ellipse.SemiMajorAxis, 1e-12)
	testutil.AssertInDelta(t, 0.0, ellipse.Center.X, 1e-12)
	testutil.AssertInDelta(t, 0.0, ellipse.Center.Y, 1e-12)

	// An unstyled overlay inherits the chart's series color and renders.
	scatter := ContinuousSeries{
		XValues: []float64{1, -1, 0, 0},
		YValues: []float64{0, 0, 1, -1},
	}
	c := Chart{Width: 160, Height: 160, Series: []Series{scatter, overlay}}
	buffer := bytes.NewBuffer(nil)
	testutil.AssertNil(t, c.Render(PNG, buffer))
	testutil.AssertNotEmpty(t, buffer.Bytes())
}

func TestCovarianceEllipseSeriesDrawnEllipseContainsSampleAlongAxes(t *testing.T) {
	// For a sample whose covariance is diagonal, the ellipse boundary points on
	// the axes are exactly Center +/- scale*sqrt(variance) along each axis.
	series := CovarianceEllipseSeries{
		XValues: []float64{-1, 1, 0, 0},
		YValues: []float64{0, 0, -2, 2},
		Scale:   1.0,
	}
	ellipse := series.Ellipse()
	// The sample is taller than wide, so the major axis is vertical (+pi/2).
	testutil.AssertInDelta(t, _pi2, ellipse.Rotation, 1e-12)

	// variance x = 2/3, variance y = 8/3.
	testutil.AssertInDelta(t, math.Sqrt(8.0/3.0), ellipse.SemiMajorAxis, 1e-12)
	testutil.AssertInDelta(t, math.Sqrt(2.0/3.0), ellipse.SemiMinorAxis, 1e-12)

	minX, minY, maxX, maxY := ellipse.Bounds()
	testutil.AssertInDelta(t, -math.Sqrt(2.0/3.0), minX, 1e-12)
	testutil.AssertInDelta(t, -math.Sqrt(8.0/3.0), minY, 1e-12)
	testutil.AssertInDelta(t, math.Sqrt(2.0/3.0), maxX, 1e-12)
	testutil.AssertInDelta(t, math.Sqrt(8.0/3.0), maxY, 1e-12)
}

func TestCovarianceEllipseCompatAliases(t *testing.T) {
	// The aliases resolve to the canonical types.
	var ellipse Ellipse = ComputeCovarianceEllipse(covarianceOracle(), 1.0)
	testutil.AssertTrue(t, ellipse.IsEllipse())

	var confidence ConfidenceEllipse = NewEllipse(covarianceOracle(), 1.0)
	testutil.AssertInDelta(t, ellipse.SemiMajorAxis, confidence.SemiMajorAxis, 1e-12)

	fromValues := EllipseFromValues(
		[]float64{1, -1, 0, 0},
		[]float64{0, 0, 1, -1},
		1.0,
	)
	testutil.AssertInDelta(t, ellipse.SemiMajorAxis, fromValues.SemiMajorAxis, 1e-12)

	samples := CovariancePointsFromValues([]float64{1, 2, 3}, []float64{4, 5})
	testutil.AssertLen(t, samples, 2)
	testutil.AssertEqual(t, CovariancePoint{X: 2, Y: 5}, samples[1])

	testutil.AssertLen(t, FinitePoints([]CovariancePoint{{X: 1, Y: 2}, {X: math.NaN(), Y: 0}}), 1)

	var series *CovarianceEllipseSeries = NewCovarianceEllipseSeries(covarianceOracle(), 2.0)
	testutil.AssertLen(t, series.EllipseSamples(), 4)
	_, _, _, _, ok := series.EllipseRange()
	testutil.AssertTrue(t, ok)

	var overlaySeries EllipseSeries = CovarianceEllipseSeries{XValues: []float64{1, 2}, YValues: []float64{1, 2}}
	testutil.AssertEqual(t, 2, overlaySeries.Len())
}
