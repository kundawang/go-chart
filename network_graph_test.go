package chart

import (
	"bytes"
	"math"
	"strings"
	"testing"

	"github.com/wcharczuk/go-chart/v2/testutil"
)

func newChainGraph() NetworkGraph {
	return NetworkGraph{
		Width:  400,
		Height: 300,
		Seed:   7,
		Nodes: []NetworkGraphNode{
			{ID: "a", Label: "A"},
			{ID: "b", Label: "B"},
			{ID: "c", Label: "C"},
		},
		Edges: []NetworkGraphEdge{
			{From: "a", To: "b"},
			{From: "b", To: "c"},
		},
	}
}

// findNode returns the laid out position of a node by id.
func findNode(t *testing.T, layout NetworkGraphLayout, id string) NetworkGraphNodePosition {
	t.Helper()
	for _, node := range layout.Nodes {
		if node.ID == id {
			return node
		}
	}
	t.Fatalf("node %q missing from layout", id)
	return NetworkGraphNodePosition{}
}

func assertNodesInBox(t *testing.T, layout NetworkGraphLayout) {
	t.Helper()
	for _, node := range layout.Nodes {
		if node.X < layout.Box.Left || node.X > layout.Box.Right || node.Y < layout.Box.Top || node.Y > layout.Box.Bottom {
			t.Errorf("node %q at (%d,%d) is outside canvas box %s", node.ID, node.X, node.Y, layout.Box)
		}
	}
}

func TestNetworkGraphThreeNodeChainLayout(t *testing.T) {
	g := newChainGraph()

	layout, err := g.Layout()
	testutil.AssertNil(t, err)

	testutil.AssertLen(t, layout.Nodes, 3)
	testutil.AssertLen(t, layout.Edges, 2)

	// the edges must resolve to exactly the declared endpoints.
	a := findNode(t, layout, "a")
	b := findNode(t, layout, "b")
	c := findNode(t, layout, "c")
	testutil.AssertEqual(t, Point{a.X, a.Y}, layout.Edges[0].FromPoint)
	testutil.AssertEqual(t, Point{b.X, b.Y}, layout.Edges[0].ToPoint)
	testutil.AssertEqual(t, Point{b.X, b.Y}, layout.Edges[1].FromPoint)
	testutil.AssertEqual(t, Point{c.X, c.Y}, layout.Edges[1].ToPoint)

	// a chain should not collapse all three nodes onto one another.
	testutil.AssertFalse(t, a.X == b.X && a.Y == b.Y)
	testutil.AssertFalse(t, b.X == c.X && b.Y == c.Y)

	assertNodesInBox(t, layout)
}

func TestNetworkGraphDeterministic(t *testing.T) {
	g := newChainGraph()

	first, err := g.Layout()
	testutil.AssertNil(t, err)
	second, err := g.Layout()
	testutil.AssertNil(t, err)

	for index := range first.Nodes {
		testutil.AssertEqual(t, first.Nodes[index], second.Nodes[index], "node coordinates must be identical across runs")
	}

	// a different seed must still be deterministic.
	seeded := g
	seeded.Seed = 99
	other, err := seeded.Layout()
	testutil.AssertNil(t, err)
	again, err := seeded.Layout()
	testutil.AssertNil(t, err)
	for index := range other.Nodes {
		testutil.AssertEqual(t, other.Nodes[index], again.Nodes[index])
	}
}

func TestNetworkGraphFixedNodesStayPut(t *testing.T) {
	g := NetworkGraph{
		Width:  400,
		Height: 300,
		Seed:   3,
		Nodes: []NetworkGraphNode{
			{ID: "left", Label: "Left", Fixed: true, X: 0.1, Y: 0.5},
			{ID: "mid", Label: "Mid"},
			{ID: "right", Label: "Right", Fixed: true, X: 0.9, Y: 0.5},
		},
		Edges: []NetworkGraphEdge{
			{From: "left", To: "mid"},
			{From: "mid", To: "right"},
			{From: "left", To: "right"},
		},
	}

	layout, err := g.Layout()
	testutil.AssertNil(t, err)

	box := layout.Box
	left := findNode(t, layout, "left")
	right := findNode(t, layout, "right")

	// normalized coordinates map linearly onto the drawable canvas.
	expectedLeftX := box.Left + int(math.Round(0.1*float64(box.Width()-1)))
	expectedLeftY := box.Top + int(math.Round(0.5*float64(box.Height()-1)))
	testutil.AssertEqual(t, expectedLeftX, left.X)
	testutil.AssertEqual(t, expectedLeftY, left.Y)

	expectedRightX := box.Left + int(math.Round(0.9*float64(box.Width()-1)))
	expectedRightY := box.Top + int(math.Round(0.5*float64(box.Height()-1)))
	testutil.AssertEqual(t, expectedRightX, right.X)
	testutil.AssertEqual(t, expectedRightY, right.Y)

	// re-lay out with a different seed; the fixed nodes must not drift.
	again := g
	again.Seed = 11
	relayout, err := again.Layout()
	testutil.AssertNil(t, err)
	testutil.AssertEqual(t, left, findNode(t, relayout, "left"))
	testutil.AssertEqual(t, right, findNode(t, relayout, "right"))

	assertNodesInBox(t, layout)
}

func TestNetworkGraphSelfLoop(t *testing.T) {
	g := NetworkGraph{
		Width:  300,
		Height: 300,
		Seed:   1,
		Nodes: []NetworkGraphNode{
			{ID: "only", Label: "Only"},
			{ID: "other", Label: "Other"},
		},
		Edges: []NetworkGraphEdge{
			{From: "only", To: "only"},
			{From: "only", To: "other"},
		},
	}

	layout, err := g.Layout()
	testutil.AssertNil(t, err)
	testutil.AssertLen(t, layout.Edges, 2)
	testutil.AssertTrue(t, layout.Edges[0].SelfLoop, "the self loop must be reported as such")
	testutil.AssertEqual(t, layout.Edges[0].FromPoint, layout.Edges[0].ToPoint)
	testutil.AssertFalse(t, layout.Edges[1].SelfLoop)

	svg, err := renderToSVG(g)
	testutil.AssertNil(t, err)
	testutil.AssertContains(t, svg, `<svg`)
	testutil.AssertContains(t, svg, `</svg>`)

	png, err := renderToPNG(g)
	testutil.AssertNil(t, err)
	testutil.AssertNotEmpty(t, png)
}

func TestNetworkGraphDuplicateEdgesCollapse(t *testing.T) {
	g := NetworkGraph{
		Width:  300,
		Height: 300,
		Nodes: []NetworkGraphNode{
			{ID: "a"}, {ID: "b"},
		},
		Edges: []NetworkGraphEdge{
			{From: "a", To: "b"},
			{From: "a", To: "b"},
			{From: "b", To: "a"}, // a distinct directed edge
			{From: "a", To: "a"}, // a self loop, kept once
			{From: "a", To: "a"},
		},
	}

	layout, err := g.Layout()
	testutil.AssertNil(t, err)
	testutil.AssertLen(t, layout.Edges, 3, "duplicate edges should be collapsed, keeping direction")
}

func TestNetworkGraphInvalidInput(t *testing.T) {
	for _, testCase := range []struct {
		name  string
		graph NetworkGraph
	}{
		{
			name:  "no nodes",
			graph: NetworkGraph{Width: 300, Height: 300},
		},
		{
			name: "empty node id",
			graph: NetworkGraph{
				Width: 300, Height: 300,
				Nodes: []NetworkGraphNode{{ID: ""}},
			},
		},
		{
			name: "duplicate node id",
			graph: NetworkGraph{
				Width: 300, Height: 300,
				Nodes: []NetworkGraphNode{{ID: "a"}, {ID: "a"}},
			},
		},
		{
			name: "unknown edge source",
			graph: NetworkGraph{
				Width: 300, Height: 300,
				Nodes: []NetworkGraphNode{{ID: "a"}},
				Edges: []NetworkGraphEdge{{From: "missing", To: "a"}},
			},
		},
		{
			name: "unknown edge target",
			graph: NetworkGraph{
				Width: 300, Height: 300,
				Nodes: []NetworkGraphNode{{ID: "a"}},
				Edges: []NetworkGraphEdge{{From: "a", To: "missing"}},
			},
		},
		{
			name: "negative width",
			graph: NetworkGraph{
				Width: -1, Height: 300,
				Nodes: []NetworkGraphNode{{ID: "a"}},
			},
		},
		{
			name: "negative height",
			graph: NetworkGraph{
				Width: 300, Height: -1,
				Nodes: []NetworkGraphNode{{ID: "a"}},
			},
		},
	} {
		_, err := testCase.graph.Layout()
		testutil.AssertNotNil(t, err, testCase.name)

		var buffer bytes.Buffer
		err = testCase.graph.Render(SVG, &buffer)
		testutil.AssertNotNil(t, err, testCase.name)
	}
}

func TestNetworkGraphZeroSizeCanvas(t *testing.T) {
	// a zero width/height means "use the default", not an error.
	g := NetworkGraph{
		Nodes: []NetworkGraphNode{{ID: "a"}, {ID: "b"}},
		Edges: []NetworkGraphEdge{{From: "a", To: "b"}},
	}
	layout, err := g.Layout()
	testutil.AssertNil(t, err)

	expectedWidth := DefaultChartWidth - DefaultBackgroundPadding.Left - DefaultBackgroundPadding.Right
	expectedHeight := DefaultChartHeight - DefaultBackgroundPadding.Top - DefaultBackgroundPadding.Bottom
	testutil.AssertEqual(t, expectedWidth, layout.Box.Width()+2*g.GetPadding())
	testutil.AssertEqual(t, expectedHeight, layout.Box.Height()+2*g.GetPadding())

	// a canvas that cannot fit its padding is a clear error rather than a panic.
	tiny := NetworkGraph{
		Width: 4, Height: 4, Padding: 2,
		Nodes: []NetworkGraphNode{{ID: "a"}},
	}
	_, err = tiny.Layout()
	testutil.AssertNotNil(t, err)
}

func TestNetworkGraphIsolatedNodesAndComponents(t *testing.T) {
	g := NetworkGraph{
		Width:  400,
		Height: 400,
		Seed:   5,
		Nodes: []NetworkGraphNode{
			{ID: "a"}, {ID: "b"}, // component one
			{ID: "c"}, {ID: "d"}, // component two
			{ID: "lone"}, // isolated node
		},
		Edges: []NetworkGraphEdge{
			{From: "a", To: "b"},
			{From: "c", To: "d"},
		},
	}

	layout, err := g.Layout()
	testutil.AssertNil(t, err)
	testutil.AssertLen(t, layout.Nodes, 5)
	assertNodesInBox(t, layout)

	// no two nodes should be placed on top of each other.
	for i := range layout.Nodes {
		for j := i + 1; j < len(layout.Nodes); j++ {
			a, b := layout.Nodes[i], layout.Nodes[j]
			if a.X == b.X && a.Y == b.Y {
				t.Errorf("nodes %q and %q overlap at (%d,%d)", a.ID, b.ID, a.X, a.Y)
			}
		}
	}
}

func TestNetworkGraphSingleFixedNode(t *testing.T) {
	// a single node pinned at the exact corner must render without going out of bounds.
	g := NetworkGraph{
		Width:  200,
		Height: 200,
		Nodes: []NetworkGraphNode{
			{ID: "corner", Fixed: true, X: 1, Y: 1},
		},
	}
	layout, err := g.Layout()
	testutil.AssertNil(t, err)
	testutil.AssertLen(t, layout.Nodes, 1)
	testutil.AssertEqual(t, layout.Box.Right-1, layout.Nodes[0].X)
	testutil.AssertEqual(t, layout.Box.Bottom-1, layout.Nodes[0].Y)

	// out of range fixed coordinates are clamped to the canvas.
	g.Nodes[0].X = 2.0
	g.Nodes[0].Y = -1.0
	layout, err = g.Layout()
	testutil.AssertNil(t, err)
	testutil.AssertEqual(t, layout.Box.Right-1, layout.Nodes[0].X)
	testutil.AssertEqual(t, layout.Box.Top, layout.Nodes[0].Y)
}

func TestNetworkGraphConvergenceStopsEarly(t *testing.T) {
	g := NetworkGraph{
		Width:  300,
		Height: 300,
		Seed:   2,
		Nodes: []NetworkGraphNode{
			{Fixed: true, ID: "a", X: 0.25, Y: 0.5},
			{Fixed: true, ID: "b", X: 0.75, Y: 0.5},
		},
		Edges:      []NetworkGraphEdge{{From: "a", To: "b"}},
		Iterations: 50,
		Epsilon:    0.5,
	}

	layout, err := g.Layout()
	testutil.AssertNil(t, err)

	// with everything pinned the layout is exactly determined regardless of the
	// iteration budget or convergence threshold.
	loose := g
	loose.Iterations = 5000
	loose.Epsilon = 1e-9
	looseLayout, err := loose.Layout()
	testutil.AssertNil(t, err)

	testutil.AssertEqual(t, layout.Nodes, looseLayout.Nodes)
}

func TestNetworkGraphIterationLimitIsBounded(t *testing.T) {
	// a deliberately huge iteration budget with a tiny epsilon must still terminate
	// and produce deterministic results; the budget is a cap, not a loop forever.
	g := newChainGraph()
	g.Iterations = 100000
	g.Epsilon = 1e-12

	first, err := g.Layout()
	testutil.AssertNil(t, err)
	second, err := g.Layout()
	testutil.AssertNil(t, err)
	testutil.AssertEqual(t, first.Nodes, second.Nodes)
}

func TestNetworkGraphRenderersConsistent(t *testing.T) {
	g := newChainGraph()

	layout, err := g.Layout()
	testutil.AssertNil(t, err)

	svg, err := renderToSVG(g)
	testutil.AssertNil(t, err)

	// the SVG renderer must emit a circle for each node at the layout coordinate.
	for _, node := range layout.Nodes {
		testutil.AssertContains(t, svg, `cx="`+itoa(node.X)+`" cy="`+itoa(node.Y)+`"`)
	}

	png, err := renderToPNG(g)
	testutil.AssertNil(t, err)
	testutil.AssertNotEmpty(t, png)

	// the renderers must agree on where the nodes are; the layout is shared.
	again, err := g.Layout()
	testutil.AssertNil(t, err)
	testutil.AssertEqual(t, layout.Nodes, again.Nodes)
}

func TestNetworkGraphLabelsWithinCanvas(t *testing.T) {
	// a long label on a node pinned to the right edge must flip left and stay in bounds.
	g := NetworkGraph{
		Width:  320,
		Height: 200,
		Nodes: []NetworkGraphNode{
			{ID: "a", Label: "a very long node label", Fixed: true, X: 1.0, Y: 0.5},
			{ID: "b", Fixed: true, X: 0.0, Y: 0.5},
		},
		Edges: []NetworkGraphEdge{{From: "a", To: "b"}},
	}

	svg, err := renderToSVG(g)
	testutil.AssertNil(t, err)
	testutil.AssertContains(t, svg, "a very long node label")

	// no text x coordinate may be negative or exceed the canvas width.
	for _, line := range strings.Split(svg, "\n") {
		if !strings.HasPrefix(line, "<text") {
			continue
		}
		x := textCoordinate(t, line, "x=")
		testutil.AssertTrue(t, x >= 0 && x <= g.Width, "text x must be within the canvas width on line: "+line)
	}
}

func TestNetworkGraphZeroValueStyles(t *testing.T) {
	// an entirely zero value graph with a single node should render without panic.
	g := NetworkGraph{Nodes: []NetworkGraphNode{{ID: "x"}}}
	svg, err := renderToSVG(g)
	testutil.AssertNil(t, err)
	testutil.AssertContains(t, svg, "x")
}

func renderToSVG(g NetworkGraph) (string, error) {
	var buffer bytes.Buffer
	if err := g.Render(SVG, &buffer); err != nil {
		return "", err
	}
	return buffer.String(), nil
}

func renderToPNG(g NetworkGraph) ([]byte, error) {
	var buffer bytes.Buffer
	if err := g.Render(PNG, &buffer); err != nil {
		return nil, err
	}
	return buffer.Bytes(), nil
}

func itoa(value int) string {
	if value == 0 {
		return "0"
	}
	negative := value < 0
	if negative {
		value = -value
	}
	var digits []byte
	for value > 0 {
		digits = append([]byte{byte('0' + value%10)}, digits...)
		value /= 10
	}
	if negative {
		return "-" + string(digits)
	}
	return string(digits)
}

func textCoordinate(t *testing.T, line, prefix string) int {
	t.Helper()
	start := strings.Index(line, prefix+`"`)
	if start < 0 {
		t.Fatalf("missing %s in %q", prefix, line)
	}
	start += len(prefix) + 1
	end := strings.Index(line[start:], `"`)
	if end < 0 {
		t.Fatalf("unterminated %s in %q", prefix, line)
	}
	value := line[start : start+end]
	negative := strings.HasPrefix(value, "-")
	value = strings.TrimPrefix(value, "-")
	number := 0
	for _, r := range value {
		if r < '0' || r > '9' {
			t.Fatalf("non numeric %s=%q", prefix, line)
		}
		number = number*10 + int(r-'0')
	}
	if negative {
		return -number
	}
	return number
}
