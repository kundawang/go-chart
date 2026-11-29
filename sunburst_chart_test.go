package chart

import (
	"bytes"
	"image/png"
	"math"
	"strings"
	"testing"

	"github.com/wcharczuk/go-chart/v2/drawing"
	"github.com/wcharczuk/go-chart/v2/testutil"
)

const sunburstTolerance = 1e-9

func sunburstAssertAngle(t *testing.T, expected, actual float64) {
	t.Helper()
	if math.Abs(expected-actual) > sunburstTolerance {
		t.Fatalf("expected angle %v, got %v", expected, actual)
	}
}

// sunburstOracleTree is the fixed tree from the task:
//
//	root
//	├── A (2)
//	└── B
//	    ├── B1 (1)
//	    └── B2 (1)
//
// A must span half a circle and each of B's children a quarter circle. B has no
// explicit weight; its weight is the sum of its children.
func sunburstOracleTree() SunburstNode {
	return SunburstNode{
		Name: "root",
		Children: []SunburstNode{
			{Name: "A", Value: 2},
			{Name: "B", Children: []SunburstNode{
				{Name: "B1", Value: 1},
				{Name: "B2", Value: 1},
			}},
		},
	}
}

func TestComputeSunburstOracleAngles(t *testing.T) {
	layout, err := ComputeSunburst(sunburstOracleTree())
	testutil.AssertNil(t, err)

	testutil.AssertEqual(t, 4.0, layout.TotalWeight)
	testutil.AssertEqual(t, 2, layout.MaxDepth)
	testutil.AssertEqual(t, 3, layout.Levels)

	root := layout.Root
	sunburstAssertAngle(t, 0, root.StartAngle)
	sunburstAssertAngle(t, _2pi, root.EndAngle)
	sunburstAssertAngle(t, 0.0, root.InnerRadius)
}

func TestComputeSunburstOracleChildren(t *testing.T) {
	layout, err := ComputeSunburst(sunburstOracleTree())
	testutil.AssertNil(t, err)

	a := layout.Find("A")
	testutil.AssertNotNil(t, a)
	sunburstAssertAngle(t, 0, a.StartAngle)
	sunburstAssertAngle(t, _pi, a.EndAngle)
	sunburstAssertAngle(t, _pi, a.Angle)
	testutil.AssertEqual(t, 1, a.Depth)

	b := layout.Find("B")
	testutil.AssertNotNil(t, b)
	sunburstAssertAngle(t, _pi, b.StartAngle)
	sunburstAssertAngle(t, _2pi, b.EndAngle)
	sunburstAssertAngle(t, _pi, b.Angle)

	b1 := layout.Find("B1")
	testutil.AssertNotNil(t, b1)
	sunburstAssertAngle(t, _pi, b1.StartAngle)
	sunburstAssertAngle(t, 3*_pi/2, b1.EndAngle)
	sunburstAssertAngle(t, _pi/2, b1.Angle)

	b2 := layout.Find("B2")
	testutil.AssertNotNil(t, b2)
	sunburstAssertAngle(t, 3*_pi/2, b2.StartAngle)
	sunburstAssertAngle(t, _2pi, b2.EndAngle)
	sunburstAssertAngle(t, _pi/2, b2.Angle)
}

func TestComputeSunburstOracleRingAlignment(t *testing.T) {
	layout, err := ComputeSunburst(sunburstOracleTree())
	testutil.AssertNil(t, err)

	// A child's angular span must exactly border its siblings, and the union
	// of the children must exactly cover the parent's span. This is what makes
	// the rings line up.
	for _, depth := range []int{0, 1} {
		sectors := layout.SectorsAtDepth(depth)
		for i := 1; i < len(sectors); i++ {
			sunburstAssertAngle(t, sectors[i-1].EndAngle, sectors[i].StartAngle)
		}
	}

	a := layout.Find("A")
	b := layout.Find("B")
	sunburstAssertAngle(t, layout.Root.StartAngle, a.StartAngle)
	sunburstAssertAngle(t, a.EndAngle, b.StartAngle)
	sunburstAssertAngle(t, layout.Root.EndAngle, b.EndAngle)

	// B's children exactly partition B.
	bs := layout.Find("B").Children
	testutil.AssertLen(t, bs, 2)
	sunburstAssertAngle(t, b.StartAngle, bs[0].StartAngle)
	sunburstAssertAngle(t, bs[0].EndAngle, bs[1].StartAngle)
	sunburstAssertAngle(t, b.EndAngle, bs[1].EndAngle)
}

func TestComputeSunburstOracleRings(t *testing.T) {
	layout, err := ComputeSunburst(sunburstOracleTree())
	testutil.AssertNil(t, err)

	// Every sector at a depth shares the same radial band.
	for _, sector := range layout.Sectors {
		expectedInner := float64(sector.Depth) / 3.0
		expectedOuter := float64(sector.Depth+1) / 3.0
		if math.Abs(sector.InnerRadius-expectedInner) > sunburstTolerance {
			t.Fatalf("sector %s inner radius %v, want %v", sector.Name, sector.InnerRadius, expectedInner)
		}
		if math.Abs(sector.OuterRadius-expectedOuter) > sunburstTolerance {
			t.Fatalf("sector %s outer radius %v, want %v", sector.Name, sector.OuterRadius, expectedOuter)
		}
	}

	// A and B occupy the same (second) ring.
	a := layout.Find("A")
	b := layout.Find("B")
	testutil.AssertEqual(t, a.InnerRadius, b.InnerRadius)
	testutil.AssertEqual(t, a.OuterRadius, b.OuterRadius)

	// B's children sit in the third ring, outside B.
	b1 := layout.Find("B1")
	testutil.AssertEqual(t, b.OuterRadius, b1.InnerRadius)
	if b1.OuterRadius <= b.OuterRadius {
		t.Fatalf("B1 should be outside B: %v <= %v", b1.OuterRadius, b.OuterRadius)
	}
}

func TestComputeSunburstScaledWeights(t *testing.T) {
	// Angles depend only on relative leaf weight, so doubling every leaf keeps
	// the same angles.
	tree := sunburstOracleTree()
	tree.Children[0].Value = 4
	tree.Children[1].Value = 4
	tree.Children[1].Children[0].Value = 2
	tree.Children[1].Children[1].Value = 2

	layout, err := ComputeSunburst(tree)
	testutil.AssertNil(t, err)
	testutil.AssertEqual(t, 8.0, layout.TotalWeight)

	a := layout.Find("A")
	sunburstAssertAngle(t, _pi, a.Angle)

	b1 := layout.Find("B1")
	sunburstAssertAngle(t, _pi/2, b1.Angle)
}

func TestComputeSunburstParentWeightIgnored(t *testing.T) {
	// The explicit parent weights are deliberately wrong. Leaf-derived angles
	// must win: children still partition the parent, and their own sum is the
	// parent's weight.
	tree := SunburstNode{
		Name: "root",
		Children: []SunburstNode{
			{Name: "A", Value: 100, Children: []SunburstNode{
				{Name: "A1", Value: 1},
				{Name: "A2", Value: 1},
				{Name: "A3", Value: 2},
			}},
			{Name: "B", Value: 1, Children: []SunburstNode{
				{Name: "B1", Value: 1},
				{Name: "B2", Value: 1},
			}},
		},
	}

	layout, err := ComputeSunburst(tree)
	testutil.AssertNil(t, err)
	// Leaf weights are 1+1+2+1+1 = 6; explicit weights are ignored.
	testutil.AssertEqual(t, 6.0, layout.TotalWeight)

	a := layout.Find("A")
	testutil.AssertEqual(t, 4.0, a.Value)
	testutil.AssertEqual(t, 100.0, a.ExplicitValue)
	sunburstAssertAngle(t, _2pi*4.0/6.0, a.Angle)

	b := layout.Find("B")
	sunburstAssertAngle(t, _2pi*2.0/6.0, b.Angle)

	// A's children still tile A.
	as := layout.Find("A").Children
	for i := 1; i < len(as); i++ {
		sunburstAssertAngle(t, as[i-1].EndAngle, as[i].StartAngle)
	}
	sunburstAssertAngle(t, a.StartAngle, as[0].StartAngle)
	sunburstAssertAngle(t, a.EndAngle, as[len(as)-1].EndAngle)
}

func TestComputeSunburstZeroWeightLeaf(t *testing.T) {
	tree := SunburstNode{
		Name: "root",
		Children: []SunburstNode{
			{Name: "A", Value: 1},
			{Name: "Zero", Value: 0},
			{Name: "B", Value: 1},
		},
	}

	layout, err := ComputeSunburst(tree)
	testutil.AssertNil(t, err)
	testutil.AssertEqual(t, 2.0, layout.TotalWeight)

	// Four sectors are still reported (the zero one is not dropped from the
	// tree), but the zero leaf has no angular width.
	testutil.AssertLen(t, layout.Sectors, 4)
	zero := layout.Find("Zero")
	testutil.AssertNotNil(t, zero)
	sunburstAssertAngle(t, 0, zero.Angle)
	sunburstAssertAngle(t, _pi, zero.StartAngle)
	sunburstAssertAngle(t, _pi, zero.EndAngle)

	// The two positive sectors split the circle; the zero sector is a seam
	// between them at 12 o'clock + pi.
	a := layout.Find("A")
	b := layout.Find("B")
	sunburstAssertAngle(t, 0, a.StartAngle)
	sunburstAssertAngle(t, _pi, a.EndAngle)
	sunburstAssertAngle(t, _pi, b.StartAngle)
	sunburstAssertAngle(t, _2pi, b.EndAngle)
}

func TestComputeSunburstZeroWeightSubtree(t *testing.T) {
	tree := SunburstNode{
		Name: "root",
		Children: []SunburstNode{
			{Name: "Positive", Value: 3},
			{Name: "Empty", Children: []SunburstNode{
				{Name: "E1", Value: 0},
				{Name: "E2", Value: -5},
			}},
		},
	}

	layout, err := ComputeSunburst(tree)
	testutil.AssertNil(t, err)
	testutil.AssertEqual(t, 3.0, layout.TotalWeight)

	empty := layout.Find("Empty")
	testutil.AssertNotNil(t, empty)
	sunburstAssertAngle(t, 0, empty.Angle)
	testutil.AssertLen(t, empty.Children, 2)
	for _, child := range empty.Children {
		sunburstAssertAngle(t, 0, child.Angle)
	}
}

func TestComputeSunburstNegativeAndNonFinite(t *testing.T) {
	tree := SunburstNode{
		Name: "root",
		Children: []SunburstNode{
			{Name: "A", Value: 2},
			{Name: "Neg", Value: -10},
			{Name: "NaN", Value: math.NaN()},
			{Name: "Inf", Value: math.Inf(1)},
			{Name: "B", Value: 2},
		},
	}

	layout, err := ComputeSunburst(tree)
	testutil.AssertNil(t, err)
	testutil.AssertEqual(t, 4.0, layout.TotalWeight)

	for _, name := range []string{"Neg", "NaN", "Inf"} {
		sector := layout.Find(name)
		testutil.AssertNotNil(t, sector)
		sunburstAssertAngle(t, 0, sector.Angle)
	}

	sunburstAssertAngle(t, _pi, layout.Find("A").Angle)
	sunburstAssertAngle(t, _pi, layout.Find("B").Angle)
}

func TestComputeSunburstSingleChild(t *testing.T) {
	tree := SunburstNode{
		Name: "root",
		Children: []SunburstNode{
			{Name: "Only", Value: 7, Children: []SunburstNode{
				{Name: "OnlyChild", Value: 7},
			}},
		},
	}

	layout, err := ComputeSunburst(tree)
	testutil.AssertNil(t, err)
	testutil.AssertEqual(t, 2, layout.MaxDepth)

	only := layout.Find("Only")
	sunburstAssertAngle(t, 0, only.StartAngle)
	sunburstAssertAngle(t, _2pi, only.EndAngle)

	child := layout.Find("OnlyChild")
	sunburstAssertAngle(t, 0, child.StartAngle)
	sunburstAssertAngle(t, _2pi, child.EndAngle)
}

func TestComputeSunburstDeepSmallSectors(t *testing.T) {
	// A deep, lopsided tree: one heavy branch and many tiny ones. Small
	// sectors must remain finite, non-negative and ordered, and the heavy
	// branch must dominate.
	deep := SunburstNode{Name: "leaf0", Value: 1}
	for i := 1; i < 60; i++ {
		deep = SunburstNode{
			Name: "node" + strings.Repeat("x", i%3),
			Children: []SunburstNode{
				{Name: "tiny", Value: 0.0001},
				deep,
			},
		}
	}
	tree := SunburstNode{
		Name: "root",
		Children: []SunburstNode{
			{Name: "heavy", Value: 1000},
			deep,
		},
	}

	layout, err := ComputeSunburst(tree)
	testutil.AssertNil(t, err)
	if layout.MaxDepth < 10 {
		t.Fatalf("expected a deep tree, got max depth %d", layout.MaxDepth)
	}

	previousEnd := 0.0
	for _, sector := range layout.Sectors {
		if math.IsNaN(sector.StartAngle) || math.IsInf(sector.StartAngle, 0) {
			t.Fatalf("non-finite start angle for %s", sector.Name)
		}
		if math.IsNaN(sector.Angle) || math.IsInf(sector.Angle, 0) {
			t.Fatalf("non-finite sweep for %s", sector.Name)
		}
		if sector.Angle < 0 {
			t.Fatalf("negative sweep for %s: %v", sector.Name, sector.Angle)
		}
		if sector.Depth == 1 {
			if sector.StartAngle < previousEnd-sunburstTolerance {
				t.Fatalf("sector %s starts before previous ends", sector.Name)
			}
			previousEnd = sector.EndAngle
		}
	}

	heavy := layout.Find("heavy")
	testutil.AssertNotNil(t, heavy)
	if heavy.Angle <= _pi {
		t.Fatalf("heavy branch should dominate, got sweep %v", heavy.Angle)
	}
}

func TestComputeSunburstEmptyTree(t *testing.T) {
	_, err := ComputeSunburst(nil)
	testutil.AssertNotNil(t, err)
	testutil.AssertTrue(t, err == ErrSunburstEmptyTree)

	_, err = ComputeSunburst(SunburstNode{})
	testutil.AssertNotNil(t, err)
	testutil.AssertTrue(t, err == ErrSunburstEmptyTree)

	_, err = ComputeSunburst([]SunburstNode{})
	testutil.AssertNotNil(t, err)
	testutil.AssertTrue(t, err == ErrSunburstEmptyTree)

	var nilRoot *SunburstNode
	_, err = ComputeSunburst(nilRoot)
	testutil.AssertNotNil(t, err)
	testutil.AssertTrue(t, err == ErrSunburstEmptyTree)
}

func TestComputeSunburstAllZeroTree(t *testing.T) {
	tree := SunburstNode{
		Name: "root",
		Children: []SunburstNode{
			{Name: "A", Value: 0},
			{Name: "B", Value: 0},
		},
	}

	_, err := ComputeSunburst(tree)
	testutil.AssertNotNil(t, err)
	testutil.AssertTrue(t, err == ErrSunburstZeroWeight)
}

func TestComputeSunburstRootLeaf(t *testing.T) {
	layout, err := ComputeSunburst(SunburstNode{Name: "solo", Value: 1})
	testutil.AssertNil(t, err)
	testutil.AssertEqual(t, 1, layout.Levels)
	sunburstAssertAngle(t, _2pi, layout.Root.Angle)
}

func TestComputeSunburstAliases(t *testing.T) {
	// Label/Weight and the alternative child fields are honoured.
	tree := SunburstNode{
		Label:  "root",
		Weight: 4,
		Nodes: []SunburstNode{
			{Label: "A", Weight: 2},
			{Label: "B", Weight: 2},
		},
	}
	layout, err := ComputeSunburst(tree)
	testutil.AssertNil(t, err)
	testutil.AssertEqual(t, "root", layout.Root.Name)
	sunburstAssertAngle(t, _pi, layout.Find("A").Angle)
}

func TestComputeSunburstForest(t *testing.T) {
	layout, err := ComputeSunburst([]SunburstNode{
		{Name: "A", Value: 1},
		{Name: "B", Value: 1},
	})
	testutil.AssertNil(t, err)
	testutil.AssertEqual(t, 2, layout.Levels)
	sunburstAssertAngle(t, _pi, layout.Find("A").Angle)
	sunburstAssertAngle(t, _pi, layout.Find("B").Angle)
}

func TestComputeSunburstPointerRoot(t *testing.T) {
	tree := sunburstOracleTree()
	layout, err := ComputeSunburst(&tree)
	testutil.AssertNil(t, err)
	sunburstAssertAngle(t, _pi, layout.Find("A").Angle)
}

func TestSunburstChartLayout(t *testing.T) {
	sc := SunburstChart{Root: sunburstOracleTree()}
	layout, err := sc.Layout()
	testutil.AssertNil(t, err)
	testutil.AssertEqual(t, 5, layout.Len())

	// The chart's cached layout must agree with a fresh computation.
	cached, err := sc.ResolveLayout()
	testutil.AssertNil(t, err)
	testutil.AssertEqual(t, layout.TotalWeight, cached.TotalWeight)
}

func TestSunburstChartRenderPNG(t *testing.T) {
	sc := SunburstChart{
		Width:  256,
		Height: 256,
		Canvas: Style{FillColor: ColorLightGray},
		Root:   sunburstOracleTree(),
	}

	var buffer bytes.Buffer
	err := sc.Render(PNG, &buffer)
	testutil.AssertNil(t, err)
	testutil.AssertNotZero(t, buffer.Len())

	// The output must be a valid PNG of the requested size.
	img, err := png.Decode(&buffer)
	testutil.AssertNil(t, err)
	testutil.AssertEqual(t, 256, img.Bounds().Dx())
	testutil.AssertEqual(t, 256, img.Bounds().Dy())
}

func TestSunburstChartRenderSVG(t *testing.T) {
	sc := SunburstChart{
		Width:  256,
		Height: 256,
		Root:   sunburstOracleTree(),
	}

	var buffer bytes.Buffer
	err := sc.Render(SVG, &buffer)
	testutil.AssertNil(t, err)
	svg := buffer.String()
	testutil.AssertContains(t, svg, "<svg")
	testutil.AssertContains(t, svg, "</svg>")
	// One path per positive sector plus the inner root disc: root, A, B, B1,
	// B2. The root is a full circle drawn as a disc.
	if !strings.Contains(svg, "<path") {
		t.Fatalf("expected path elements in svg")
	}
}

func TestSunburstChartRenderSVGHasLabels(t *testing.T) {
	sc := SunburstChart{
		Width:  512,
		Height: 512,
		Root:   sunburstOracleTree(),
	}

	var buffer bytes.Buffer
	err := sc.Render(SVG, &buffer)
	testutil.AssertNil(t, err)
	svg := buffer.String()
	for _, name := range []string{"A", "B", "B1", "B2"} {
		testutil.AssertContains(t, svg, ">"+name+"<")
	}
}

func TestSunburstChartRenderEmptyErrors(t *testing.T) {
	sc := SunburstChart{}
	var buffer bytes.Buffer
	err := sc.Render(PNG, &buffer)
	testutil.AssertNotNil(t, err)
	testutil.AssertTrue(t, err == ErrSunburstEmptyTree)
	testutil.AssertZero(t, buffer.Len())
}

func TestSunburstChartRenderAllZeroErrors(t *testing.T) {
	sc := SunburstChart{
		Root: SunburstNode{Name: "root", Children: []SunburstNode{{Name: "A"}, {Name: "B"}}},
	}
	var buffer bytes.Buffer
	err := sc.Render(SVG, &buffer)
	testutil.AssertNotNil(t, err)
	testutil.AssertTrue(t, err == ErrSunburstZeroWeight)
}

func TestSunburstChartSingleNode(t *testing.T) {
	// A single root with no children is a filled inner disc, no error.
	sc := SunburstChart{
		Width:  128,
		Height: 128,
		Root:   SunburstNode{Name: "only", Value: 1},
	}
	var buffer bytes.Buffer
	err := sc.Render(PNG, &buffer)
	testutil.AssertNil(t, err)
	testutil.AssertNotZero(t, buffer.Len())
}

func TestSunburstChartMaxDepth(t *testing.T) {
	sc := SunburstChart{
		Root:     sunburstOracleTree(),
		MaxDepth: 1,
	}
	testutil.AssertEqual(t, 1, sc.GetMaxDepth())

	// MaxDepth only affects drawing, not the computed layout.
	layout, err := sc.Layout()
	testutil.AssertNil(t, err)
	testutil.AssertEqual(t, 2, layout.MaxDepth)

	var buffer bytes.Buffer
	err = sc.Render(SVG, &buffer)
	testutil.AssertNil(t, err)
	svg := buffer.String()
	for _, name := range []string{"A", "B"} {
		testutil.AssertContains(t, svg, ">"+name+"<")
	}
	// B1/B2 live at depth 2 and must not be drawn.
	testutil.AssertNotContains(t, svg, ">B1<")
	testutil.AssertNotContains(t, svg, ">B2<")
}

func TestSunburstChartMaxDepthNegativeDrawsAll(t *testing.T) {
	sc := SunburstChart{
		Root:     sunburstOracleTree(),
		MaxDepth: -1,
	}
	testutil.AssertEqual(t, -1, sc.GetMaxDepth())

	var buffer bytes.Buffer
	err := sc.Render(SVG, &buffer)
	testutil.AssertNil(t, err)
	testutil.AssertContains(t, buffer.String(), ">B1<")
}

func TestSunburstChartStyleOverrides(t *testing.T) {
	custom := drawing.Color{R: 10, G: 20, B: 30, A: 255}
	tree := SunburstNode{
		Name: "root",
		Children: []SunburstNode{
			{Name: "A", Value: 1, Color: custom},
			{Name: "B", Value: 1},
		},
	}
	sc := SunburstChart{
		Width:  128,
		Height: 128,
		Root:   tree,
	}
	var buffer bytes.Buffer
	err := sc.Render(SVG, &buffer)
	testutil.AssertNil(t, err)
	testutil.AssertContains(t, buffer.String(), custom.String())
}

func TestSunburstChartLabelSuppression(t *testing.T) {
	sc := SunburstChart{
		Width:  128,
		Height: 128,
		Root:   sunburstOracleTree(),
		LabelStyle: Style{
			Hidden: true,
		},
	}
	var buffer bytes.Buffer
	err := sc.Render(SVG, &buffer)
	testutil.AssertNil(t, err)
	svg := buffer.String()
	testutil.AssertNotContains(t, svg, ">B1<")
}

func TestSunburstChartRingRatio(t *testing.T) {
	sc := SunburstChart{
		Root:      sunburstOracleTree(),
		RingRatio: 0.25,
	}
	testutil.AssertEqual(t, 0.25, sc.GetRingRatio())

	sc.RingRatio = -1
	testutil.AssertEqual(t, 0.0, sc.GetRingRatio())
	sc.RingRatio = 2
	testutil.AssertEqual(t, 1.0, sc.GetRingRatio())
}

func TestSunburstChartPNGAndSVGAgreeOnAngles(t *testing.T) {
	// Both renderers consume the same layout; this confirms they see the same
	// geometry, and both succeed for the fixed tree.
	tree := sunburstOracleTree()
	pngChart := SunburstChart{Width: 400, Height: 400, Root: tree}
	svgChart := SunburstChart{Width: 400, Height: 400, Root: tree}

	pngLayout, err := pngChart.Layout()
	testutil.AssertNil(t, err)
	svgLayout, err := svgChart.Layout()
	testutil.AssertNil(t, err)

	testutil.AssertEqual(t, pngLayout.Len(), svgLayout.Len())
	for i := 0; i < pngLayout.Len(); i++ {
		testutil.AssertEqual(t, pngLayout.Sectors[i].StartAngle, svgLayout.Sectors[i].StartAngle)
		testutil.AssertEqual(t, pngLayout.Sectors[i].EndAngle, svgLayout.Sectors[i].EndAngle)
		testutil.AssertEqual(t, pngLayout.Sectors[i].InnerRadius, svgLayout.Sectors[i].InnerRadius)
		testutil.AssertEqual(t, pngLayout.Sectors[i].OuterRadius, svgLayout.Sectors[i].OuterRadius)
	}

	var pngBuffer, svgBuffer bytes.Buffer
	testutil.AssertNil(t, pngChart.Render(PNG, &pngBuffer))
	testutil.AssertNil(t, svgChart.Render(SVG, &svgBuffer))
	testutil.AssertNotZero(t, pngBuffer.Len())
	testutil.AssertNotZero(t, svgBuffer.Len())
}

func TestSunburstChartElements(t *testing.T) {
	called := false
	sc := SunburstChart{
		Width:  128,
		Height: 128,
		Root:   sunburstOracleTree(),
		Elements: []Renderable{
			func(r Renderer, canvasBox Box, defaults Style) { called = true },
		},
	}
	var buffer bytes.Buffer
	testutil.AssertNil(t, sc.Render(PNG, &buffer))
	testutil.AssertTrue(t, called)
}

func TestSunburstLayoutAccessors(t *testing.T) {
	layout, err := ComputeSunburst(sunburstOracleTree())
	testutil.AssertNil(t, err)

	testutil.AssertEqual(t, layout.Sectors, layout.Flatten())
	testutil.AssertEqual(t, layout.Sectors, layout.All())
	testutil.AssertEqual(t, 1, len(layout.SectorsAtDepth(0)))
	testutil.AssertEqual(t, 2, len(layout.SectorsAtDepth(1)))
	testutil.AssertEqual(t, 2, len(layout.SectorsAtDepth(2)))
	testutil.AssertEqual(t, 0, len(layout.SectorsAtDepth(9)))

	testutil.AssertNil(t, layout.Find("missing"))
}

func TestSunburstSectorsHelper(t *testing.T) {
	sectors, err := SunburstSectors(sunburstOracleTree())
	testutil.AssertNil(t, err)
	testutil.AssertLen(t, sectors, 5)

	again, err := ComputeSunburstSectors(sunburstOracleTree())
	testutil.AssertNil(t, err)
	testutil.AssertEqual(t, len(sectors), len(again))
}

func TestSunburstSectorAccessors(t *testing.T) {
	layout, err := ComputeSunburst(sunburstOracleTree())
	testutil.AssertNil(t, err)
	b1 := layout.Find("B1")
	testutil.AssertNotNil(t, b1)

	testutil.AssertEqual(t, "B1", b1.GetName())
	testutil.AssertEqual(t, "B1", b1.Label)
	testutil.AssertTrue(t, b1.GetStartAngle() == b1.StartAngle)
	testutil.AssertTrue(t, b1.GetEndAngle() == b1.EndAngle)
	testutil.AssertTrue(t, b1.IsLeaf())
	testutil.AssertFalse(t, b1.HasChildren())
	sunburstAssertAngle(t, 5*_pi/4, b1.MidAngle())

	b := layout.Find("B")
	testutil.AssertFalse(t, b.IsLeaf())
	testutil.AssertTrue(t, b.HasChildren())
}

func TestSunburstNodeAccessors(t *testing.T) {
	node := SunburstNode{Name: "n", Value: 3}
	testutil.AssertEqual(t, "n", node.GetName())
	testutil.AssertEqual(t, 3.0, node.GetValue())
	testutil.AssertTrue(t, node.IsLeaf())

	alias := SunburstNode{Label: "l", Weight: 2}
	testutil.AssertEqual(t, "l", alias.GetName())
	testutil.AssertEqual(t, 2.0, alias.GetValue())
}

func TestSunburstChartSliceStyleFillApplies(t *testing.T) {
	fill := drawing.Color{R: 1, G: 2, B: 3, A: 255}
	sc := SunburstChart{
		Width:      128,
		Height:     128,
		Root:       sunburstOracleTree(),
		SliceStyle: Style{FillColor: fill},
	}
	var buffer bytes.Buffer
	err := sc.Render(SVG, &buffer)
	testutil.AssertNil(t, err)
	testutil.AssertContains(t, buffer.String(), fill.String())
}

func TestSunburstLabelRotationUsesCompassAngles(t *testing.T) {
	sc := SunburstChart{}
	// Straight up: no rotation.
	testutil.AssertEqual(t, 0.0, sc.labelRotation(0))
	// Straight right: flipped a quarter turn so the text stays upright.
	testutil.AssertEqual(t, -_pi2, sc.labelRotation(_pi2))
	// Straight down: a half turn cancels out, leaving upright text.
	testutil.AssertEqual(t, 0.0, sc.labelRotation(_pi))
	// Straight left: flipped back a quarter turn.
	testutil.AssertEqual(t, _pi2, sc.labelRotation(3*_pi2))
}

func TestSunburstExplicitColorDoesNotForceDescendants(t *testing.T) {
	// A color on an internal node styles that node only; descendants fall back
	// to the palette instead of inheriting the branch color.
	custom := drawing.Color{R: 10, G: 20, B: 30, A: 255}
	tree := SunburstNode{
		Name: "root",
		Children: []SunburstNode{
			{Name: "A", Value: 1, Color: custom, Children: []SunburstNode{
				{Name: "A1", Value: 1},
			}},
			{Name: "B", Value: 1},
		},
	}
	layout, err := ComputeSunburst(tree)
	testutil.AssertNil(t, err)

	a := layout.Find("A")
	testutil.AssertEqual(t, custom, a.Color)
	a1 := layout.Find("A1")
	testutil.AssertTrue(t, a1.Color.IsZero())
}

func TestSunburstTitleReservesHeadroom(t *testing.T) {
	base := SunburstChart{Width: 400, Height: 400, Root: sunburstOracleTree()}
	titled := SunburstChart{Width: 400, Height: 400, Root: sunburstOracleTree(), Title: "Hi"}

	baseBox := base.getTitleAdjustedCanvasBox(base.getCircleAdjustedCanvasBox(base.getDefaultCanvasBox()))
	titledBox := titled.getTitleAdjustedCanvasBox(titled.getCircleAdjustedCanvasBox(titled.getDefaultCanvasBox()))

	if titledBox.Height() >= baseBox.Height() {
		t.Fatalf("title should shrink the drawing box: %d >= %d", titledBox.Height(), baseBox.Height())
	}
	if titledBox.Width() != titledBox.Height() {
		t.Fatalf("drawing box must stay square, got %dx%d", titledBox.Width(), titledBox.Height())
	}
	// Still horizontally centered.
	if (titledBox.Left+titledBox.Right)/2 != (baseBox.Left+baseBox.Right)/2 {
		t.Fatalf("drawing box should stay centered horizontally")
	}

	// A hidden title must not reserve space.
	hidden := titled
	hidden.TitleStyle = Style{Hidden: true}
	hiddenBox := hidden.getTitleAdjustedCanvasBox(hidden.getCircleAdjustedCanvasBox(hidden.getDefaultCanvasBox()))
	testutil.AssertEqual(t, baseBox, hiddenBox)
}
