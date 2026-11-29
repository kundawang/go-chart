package chart

import (
	"errors"
	"fmt"
	"io"
	"math"
	"math/rand"

	"github.com/golang/freetype/truetype"
)

const (
	// DefaultNetworkGraphNodeRadius is the default radius of a graph node.
	DefaultNetworkGraphNodeRadius = 10.0
	// DefaultNetworkGraphNodeStrokeWidth is the default stroke width of a graph node.
	DefaultNetworkGraphNodeStrokeWidth = 1.0
	// DefaultNetworkGraphEdgeWidth is the default stroke width of a graph edge.
	DefaultNetworkGraphEdgeWidth = 1.0
	// DefaultNetworkGraphFontSize is the default label font size.
	DefaultNetworkGraphFontSize = 10.0
	// DefaultNetworkGraphTitleFontSize is the default title font size.
	DefaultNetworkGraphTitleFontSize = 18.0
	// DefaultNetworkGraphIterations is the default maximum number of layout iterations.
	DefaultNetworkGraphIterations = 100
	// DefaultNetworkGraphEpsilon is the default convergence threshold for the layout.
	// The layout stops once no node moves further than this distance (in normalized
	// layout coordinates) during an iteration.
	DefaultNetworkGraphEpsilon = 0.0001
)

const (
	// networkGraphLoopRadiusFactor controls how much larger a self loop is than the node it wraps.
	networkGraphLoopRadiusFactor = 1.35
	// networkGraphInitialTemperature bounds the per-iteration displacement at the start
	// of the layout. It is annealed linearly towards zero as the iteration budget is spent.
	networkGraphInitialTemperature = 0.1
	// networkGraphGravity pulls nodes towards the center of the normalized layout space.
	// It keeps multiple connected components from drifting apart indefinitely.
	networkGraphGravity = 0.05
	// networkGraphArrowLength is the length of the arrow head drawn at an edge target.
	networkGraphArrowLength = 8
	// networkGraphArrowWidth is the half-width of the arrow head, in pixels.
	networkGraphArrowWidth = 3.0
	// networkGraphLabelGap is the space between a node and its label.
	networkGraphLabelGap = 3
	// networkGraphLabelMargin is the space kept between labels and the canvas edge.
	networkGraphLabelMargin = 2
)

// NetworkGraphNode is a node in a NetworkGraph.
type NetworkGraphNode struct {
	// ID must be unique within the graph; edges reference nodes by ID.
	ID string
	// Label is the text drawn next to the node; it falls back to ID when empty.
	Label string
	// X and Y pin the node's center when Fixed is true. They are expressed in
	// normalized layout space where [0,1] spans the drawable canvas.
	Fixed bool
	X     float64
	Y     float64

	// Style overrides the node's default style when set.
	Style Style
}

// NetworkGraphEdge is a directed edge between two NetworkGraphNodes.
type NetworkGraphEdge struct {
	From string
	To   string

	// Label is an optional edge label drawn along the edge.
	Label string

	// Style overrides the edge's default style when set.
	Style Style
}

// NetworkGraphNodePosition is the resolved, canvas-space position of a node.
type NetworkGraphNodePosition struct {
	ID string
	X  int
	Y  int
}

// NetworkGraphEdgePosition is the resolved, canvas-space geometry of an edge.
type NetworkGraphEdgePosition struct {
	From string
	To   string

	// FromPoint and ToPoint are the resolved centers of the endpoint nodes.
	FromPoint Point
	ToPoint   Point

	// SelfLoop reports if the edge starts and ends at the same node.
	SelfLoop bool
}

// NetworkGraphLayout is the result of laying out a NetworkGraph.
type NetworkGraphLayout struct {
	// Box is the drawable canvas the positions were fitted into.
	Box Box
	// Nodes are ordered the same as NetworkGraph.Nodes.
	Nodes []NetworkGraphNodePosition
	// Edges are de-duplicated, ordered as supplied after duplicate removal.
	Edges []NetworkGraphEdgePosition
}

// NetworkGraph renders a node link diagram. Node positions are computed by a
// deterministic, bounded force-directed layout that can pin a subset of nodes;
// nodes, edges and labels are drawn so that they are never clipped by the canvas.
type NetworkGraph struct {
	Title      string
	TitleStyle Style

	ColorPalette ColorPalette

	Width  int
	Height int
	DPI    float64

	Background Style
	Canvas     Style

	NodeStyle  Style
	EdgeStyle  Style
	LabelStyle Style

	// Nodes and Edges describe the graph. An empty or duplicate node ID, or an
	// edge with an unknown endpoint, is an error.
	Nodes []NetworkGraphNode
	Edges []NetworkGraphEdge

	// Iterations caps the number of layout iterations. Zero selects the default.
	Iterations int
	// Epsilon is the convergence threshold; the layout stops once no node moves
	// further than this in normalized space. Zero selects the default.
	Epsilon float64
	// Seed selects the deterministic pseudo random number generator used for the
	// initial positions. The same seed and inputs always produce the same coordinates.
	Seed int64

	// Padding is the space in pixels between the drawable canvas edge and the
	// outer extent of the graph. Zero selects a default based on node radius and
	// whether the graph contains self loops.
	Padding int

	Font        *truetype.Font
	defaultFont *truetype.Font

	Log Logger

	Elements []Renderable
}

// GetDPI returns the dpi for the chart.
func (ng NetworkGraph) GetDPI(defaults ...float64) float64 {
	if ng.DPI == 0 {
		if len(defaults) > 0 {
			return defaults[0]
		}
		return DefaultDPI
	}
	return ng.DPI
}

// GetFont returns the text font.
func (ng NetworkGraph) GetFont() *truetype.Font {
	if ng.Font == nil {
		return ng.defaultFont
	}
	return ng.Font
}

// GetWidth returns the chart width or the default value.
func (ng NetworkGraph) GetWidth() int {
	if ng.Width == 0 {
		return DefaultChartWidth
	}
	return ng.Width
}

// GetHeight returns the chart height or the default value.
func (ng NetworkGraph) GetHeight() int {
	if ng.Height == 0 {
		return DefaultChartHeight
	}
	return ng.Height
}

// GetIterations returns the layout iteration cap or the default value.
func (ng NetworkGraph) GetIterations() int {
	if ng.Iterations <= 0 {
		return DefaultNetworkGraphIterations
	}
	return ng.Iterations
}

// GetEpsilon returns the convergence threshold or the default value.
func (ng NetworkGraph) GetEpsilon() float64 {
	if ng.Epsilon <= 0 {
		return DefaultNetworkGraphEpsilon
	}
	return ng.Epsilon
}

// GetNodeRadius returns the global node radius, coalescing from NodeStyle.DotWidth.
func (ng NetworkGraph) GetNodeRadius() float64 {
	if ng.NodeStyle.DotWidth > 0 {
		return ng.NodeStyle.DotWidth
	}
	return DefaultNetworkGraphNodeRadius
}

// GetPadding returns the padding between the drawable canvas edge and the graph.
func (ng NetworkGraph) GetPadding() int {
	if ng.Padding > 0 {
		return ng.Padding
	}
	radius := ng.GetNodeRadius()
	padding := int(math.Ceil(radius))
	if ng.hasSelfLoop() {
		// a self loop is offset diagonally and extends a further loop radius
		// beyond the node; keep that reach inside the drawable canvas.
		padding = MaxInt(padding, int(math.Ceil(networkGraphSelfLoopReach(radius))))
	}
	return padding
}

// networkGraphSelfLoopReach is the maximum distance, along the diagonal, from a
// node center to the outside of the self loop drawn next to it.
func networkGraphSelfLoopReach(nodeRadius float64) float64 {
	loopRadius := nodeRadius * networkGraphLoopRadiusFactor
	return (nodeRadius+loopRadius)/math.Sqrt(2.0) + loopRadius
}

func (ng NetworkGraph) hasSelfLoop() bool {
	for _, edge := range ng.Edges {
		if edge.From == edge.To {
			return true
		}
	}
	return false
}

// Render renders the network graph with the given renderer to the given io.Writer.
func (ng NetworkGraph) Render(rp RendererProvider, w io.Writer) error {
	if len(ng.Nodes) == 0 {
		return errors.New("network graph; please provide at least one node")
	}
	if ng.Width < 0 || ng.Height < 0 {
		return fmt.Errorf("network graph; canvas dimensions must not be negative (got %dx%d)", ng.Width, ng.Height)
	}

	canvasBox, err := ng.getDefaultCanvasBox()
	if err != nil {
		return err
	}

	r, err := rp(ng.GetWidth(), ng.GetHeight())
	if err != nil {
		return err
	}

	if ng.Font == nil {
		defaultFont, err := GetDefaultFont()
		if err != nil {
			return err
		}
		ng.defaultFont = defaultFont
	}
	r.SetDPI(ng.GetDPI(DefaultDPI))

	ng.drawBackground(r)
	ng.drawCanvas(r, canvasBox)

	if err := ng.drawGraph(r, canvasBox); err != nil {
		return err
	}
	ng.drawTitle(r)

	for _, a := range ng.Elements {
		a(r, canvasBox, ng.styleDefaultsElements())
	}

	return r.Save(w)
}

// Layout resolves node and edge positions without rendering. A zero Width or
// Height selects the default chart dimensions; a negative dimension, or a
// canvas too small to fit the padding, is an error.
func (ng NetworkGraph) Layout() (NetworkGraphLayout, error) {
	if len(ng.Nodes) == 0 {
		return NetworkGraphLayout{}, errors.New("network graph; please provide at least one node")
	}
	if ng.Width < 0 || ng.Height < 0 {
		return NetworkGraphLayout{}, fmt.Errorf("network graph; canvas dimensions must not be negative (got %dx%d)", ng.Width, ng.Height)
	}

	canvasBox, err := ng.getDefaultCanvasBox()
	if err != nil {
		return NetworkGraphLayout{}, err
	}

	nodes, edges, err := ng.layout(canvasBox)
	if err != nil {
		return NetworkGraphLayout{}, err
	}

	layout := NetworkGraphLayout{
		Box:   canvasBox,
		Nodes: make([]NetworkGraphNodePosition, len(nodes)),
		Edges: make([]NetworkGraphEdgePosition, len(edges)),
	}
	for index := range nodes {
		layout.Nodes[index] = NetworkGraphNodePosition{ID: nodes[index].ID, X: nodes[index].PX, Y: nodes[index].PY}
	}
	for index := range edges {
		layout.Edges[index] = NetworkGraphEdgePosition{
			From:      edges[index].From,
			To:        edges[index].To,
			FromPoint: Point{edges[index].Source.PX, edges[index].Source.PY},
			ToPoint:   Point{edges[index].Target.PX, edges[index].Target.PY},
			SelfLoop:  edges[index].Source == edges[index].Target,
		}
	}
	return layout, nil
}

func (ng NetworkGraph) drawGraph(r Renderer, canvasBox Box) error {
	nodes, edges, err := ng.layout(canvasBox)
	if err != nil {
		return err
	}

	nodeStyle := ng.NodeStyle.InheritFrom(ng.styleDefaultsNode())
	nodeStyle.Hidden = ng.NodeStyle.Hidden
	nodeStyle.DotWidth = ng.GetNodeRadius()

	edgeStyle := ng.EdgeStyle.InheritFrom(ng.styleDefaultsEdge())
	edgeStyle.Hidden = ng.EdgeStyle.Hidden

	if !edgeStyle.Hidden {
		drawEdges(r, canvasBox, edges, ng.GetNodeRadius(), edgeStyle, ng.LabelStyle, ng.GetFont())
	}

	if !nodeStyle.Hidden {
		for index := range nodes {
			drawNode(r, canvasBox, nodes[index], nodeStyle, ng.LabelStyle, ng.GetFont())
		}
	} else if !ng.LabelStyle.Hidden {
		for index := range nodes {
			drawNodeLabel(r, canvasBox, nodes[index], ng.GetNodeRadius(), ng.LabelStyle, ng.GetFont())
		}
	}

	return nil
}

func (ng NetworkGraph) drawBackground(r Renderer) {
	Draw.Box(r, Box{
		Right:  ng.GetWidth(),
		Bottom: ng.GetHeight(),
	}, ng.getBackgroundStyle())
}

func (ng NetworkGraph) drawCanvas(r Renderer, canvasBox Box) {
	Draw.Box(r, canvasBox, ng.getCanvasStyle())
}

func (ng NetworkGraph) drawTitle(r Renderer) {
	if len(ng.Title) > 0 && !ng.TitleStyle.Hidden {
		Draw.TextWithin(r, ng.Title, ng.Box(), ng.styleDefaultsTitle())
	}
}

func (ng NetworkGraph) getDefaultCanvasBox() (Box, error) {
	b := ng.Box()

	padding := ng.GetPadding()
	if b.Right <= b.Left || b.Bottom <= b.Top {
		return Box{}, fmt.Errorf("network graph; canvas of %dx%d has no drawable area", ng.GetWidth(), ng.GetHeight())
	}
	width, height := b.Right-b.Left, b.Bottom-b.Top
	if width <= 2*padding || height <= 2*padding {
		return Box{}, fmt.Errorf("network graph; canvas of %dx%d is too small for %dpx padding", width, height, padding)
	}

	return Box{
		IsSet:  true,
		Top:    b.Top + padding,
		Left:   b.Left + padding,
		Right:  b.Right - padding,
		Bottom: b.Bottom - padding,
	}, nil
}

func (ng NetworkGraph) getBackgroundStyle() Style {
	return ng.Background.InheritFrom(ng.styleDefaultsBackground())
}

func (ng NetworkGraph) getCanvasStyle() Style {
	return ng.Canvas.InheritFrom(ng.styleDefaultsCanvas())
}

func (ng NetworkGraph) styleDefaultsCanvas() Style {
	return Style{
		FillColor:   ng.GetColorPalette().CanvasColor(),
		StrokeColor: ng.GetColorPalette().CanvasStrokeColor(),
		StrokeWidth: DefaultCanvasStrokeWidth,
	}
}

func (ng NetworkGraph) styleDefaultsBackground() Style {
	return Style{
		FillColor:   ng.GetColorPalette().BackgroundColor(),
		StrokeColor: ng.GetColorPalette().BackgroundStrokeColor(),
		StrokeWidth: DefaultBackgroundStrokeWidth,
	}
}

func (ng NetworkGraph) styleDefaultsNode() Style {
	return Style{
		StrokeColor: ng.GetColorPalette().GetSeriesColor(0),
		StrokeWidth: DefaultNetworkGraphNodeStrokeWidth,
		FillColor:   ng.GetColorPalette().GetSeriesColor(0),
	}
}

func (ng NetworkGraph) styleDefaultsEdge() Style {
	return Style{
		StrokeColor: ng.GetColorPalette().AxisStrokeColor(),
		StrokeWidth: DefaultNetworkGraphEdgeWidth,
	}
}

func (ng NetworkGraph) styleDefaultsTitle() Style {
	return ng.TitleStyle.InheritFrom(Style{
		FontColor:           ng.GetColorPalette().TextColor(),
		Font:                ng.GetFont(),
		FontSize:            DefaultNetworkGraphTitleFontSize,
		TextHorizontalAlign: TextHorizontalAlignCenter,
		TextVerticalAlign:   TextVerticalAlignTop,
		TextWrap:            TextWrapWord,
	})
}

func (ng NetworkGraph) styleDefaultsElements() Style {
	return Style{
		Font: ng.GetFont(),
	}
}

// GetColorPalette returns the color palette for the chart.
func (ng NetworkGraph) GetColorPalette() ColorPalette {
	if ng.ColorPalette != nil {
		return ng.ColorPalette
	}
	return DefaultColorPalette
}

// Box returns the chart bounds as a box.
func (ng NetworkGraph) Box() Box {
	dpr := ng.Background.Padding.GetRight(DefaultBackgroundPadding.Right)
	dpb := ng.Background.Padding.GetBottom(DefaultBackgroundPadding.Bottom)

	return Box{
		IsSet:  true,
		Top:    ng.Background.Padding.GetTop(DefaultBackgroundPadding.Top),
		Left:   ng.Background.Padding.GetLeft(DefaultBackgroundPadding.Left),
		Right:  ng.GetWidth() - dpr,
		Bottom: ng.GetHeight() - dpb,
	}
}

// layoutNode is a node paired with its resolved position in pixels.
type layoutNode struct {
	NetworkGraphNode

	// Index is the position of the node in the caller supplied slice.
	Index int
	// PX, PY are the resolved node center coordinates in pixels after layout.
	PX, PY int
}

// layoutEdge is an edge paired with references to its resolved endpoint nodes.
type layoutEdge struct {
	NetworkGraphEdge

	Source, Target *layoutNode
}

// networkGraphPoint is a normalized coordinate pair used during layout.
type networkGraphPoint struct {
	X, Y float64
}

// layout validates the graph input, computes a deterministic layout and maps
// normalized positions onto the canvas box.
func (ng NetworkGraph) layout(canvasBox Box) ([]layoutNode, []layoutEdge, error) {
	nodes, edges, err := ng.validate()
	if err != nil {
		return nil, nil, err
	}

	coordinates := ng.resolvePositions(nodes, edges)

	for index := range nodes {
		x := canvasBox.Left + int(math.Round(coordinates[index].X*float64(canvasBox.Width()-1)))
		y := canvasBox.Top + int(math.Round(coordinates[index].Y*float64(canvasBox.Height()-1)))
		nodes[index].PX = MaxInt(canvasBox.Left, MinInt(canvasBox.Right, x))
		nodes[index].PY = MaxInt(canvasBox.Top, MinInt(canvasBox.Bottom, y))
	}

	nodeIndex := make(map[string]*layoutNode, len(nodes))
	for index := range nodes {
		nodeIndex[nodes[index].ID] = &nodes[index]
	}

	edgeLayout := make([]layoutEdge, len(edges))
	for index := range edges {
		edgeLayout[index] = layoutEdge{
			NetworkGraphEdge: edges[index],
			Source:           nodeIndex[edges[index].From],
			Target:           nodeIndex[edges[index].To],
		}
	}

	return nodes, edgeLayout, nil
}

// validate checks for duplicate or empty node IDs, unknown endpoints and zero
// length edges; duplicates are collapsed to their first occurrence.
func (ng NetworkGraph) validate() ([]layoutNode, []NetworkGraphEdge, error) {
	ids := make(map[string]struct{}, len(ng.Nodes))
	nodes := make([]layoutNode, len(ng.Nodes))
	for index, node := range ng.Nodes {
		if node.ID == "" {
			return nil, nil, fmt.Errorf("network graph; node at index %d has an empty id", index)
		}
		if _, exists := ids[node.ID]; exists {
			return nil, nil, fmt.Errorf("network graph; duplicate node id %q", node.ID)
		}
		ids[node.ID] = struct{}{}
		nodes[index] = layoutNode{NetworkGraphNode: node, Index: index}
	}

	seen := make(map[[2]string]struct{}, len(ng.Edges))
	edges := make([]NetworkGraphEdge, 0, len(ng.Edges))
	for _, edge := range ng.Edges {
		if _, ok := ids[edge.From]; !ok {
			return nil, nil, fmt.Errorf("network graph; edge from %q references an unknown node", edge.From)
		}
		if _, ok := ids[edge.To]; !ok {
			return nil, nil, fmt.Errorf("network graph; edge to %q references an unknown node", edge.To)
		}
		// exact duplicate edges (including duplicate self loops) are drawn once.
		key := [2]string{edge.From, edge.To}
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		edges = append(edges, edge)
	}

	return nodes, edges, nil
}

// resolvePositions runs the deterministic force directed layout and returns the
// final normalized coordinates of each node.
func (ng NetworkGraph) resolvePositions(nodes []layoutNode, edges []NetworkGraphEdge) []networkGraphPoint {
	count := len(nodes)
	positions := ng.initialPositions(nodes, count)

	allFixed := true
	for index := range nodes {
		if !nodes[index].Fixed {
			allFixed = false
			break
		}
	}
	if count == 1 || allFixed {
		return positions
	}

	nodeIndex := make(map[string]int, count)
	for index := range nodes {
		nodeIndex[nodes[index].ID] = index
	}

	type indexEdge struct{ from, to int }
	indexed := make([]indexEdge, 0, len(edges))
	for _, edge := range edges {
		indexed = append(indexed, indexEdge{from: nodeIndex[edge.From], to: nodeIndex[edge.To]})
	}

	degrees := make([]int, count)
	for _, edge := range indexed {
		degrees[edge.from]++
		if edge.to != edge.from {
			degrees[edge.to]++
		}
	}

	iterations := ng.GetIterations()
	epsilon := ng.GetEpsilon()
	ideal := ng.idealEdgeLength(count)
	// the temperature at which the step size is fully applied; steps larger than
	// this are clipped. It anneals to zero as the iteration budget is spent.
	temperature := networkGraphInitialTemperature
	completedIterations := 0

	displacements := make([]networkGraphPoint, count)

	for iteration := 0; iteration < iterations; iteration++ {
		completedIterations++
		for i := 0; i < count; i++ {
			displacements[i] = networkGraphPoint{}
		}

		// repulsion between all pairs; O(n^2) is fine for hand authored diagram sizes.
		for i := 0; i < count; i++ {
			for j := i + 1; j < count; j++ {
				dx := positions[i].X - positions[j].X
				dy := positions[i].Y - positions[j].Y
				distance := math.Hypot(dx, dy)
				if distance < 1e-9 {
					// deterministic jitter so coincident nodes always separate.
					dx, dy = 1e-3, 1e-3
					distance = math.Hypot(dx, dy)
				}
				force := (ideal * ideal) / distance
				ux, uy := dx/distance, dy/distance
				displacements[i].X += ux * force
				displacements[i].Y += uy * force
				displacements[j].X -= ux * force
				displacements[j].Y -= uy * force
			}
		}

		// attraction along edges.
		for _, edge := range indexed {
			if edge.from == edge.to {
				continue // self loops do not contribute to layout forces.
			}
			dx := positions[edge.from].X - positions[edge.to].X
			dy := positions[edge.from].Y - positions[edge.to].Y
			distance := math.Hypot(dx, dy)
			if distance < 1e-9 {
				continue
			}
			force := (distance * distance) / ideal
			ux, uy := dx/distance, dy/distance
			displacements[edge.from].X -= ux * force
			displacements[edge.from].Y -= uy * force
			displacements[edge.to].X += ux * force
			displacements[edge.to].Y += uy * force
		}

		// gravity towards the center keeps disconnected components together.
		for i := 0; i < count; i++ {
			if nodes[i].Fixed {
				continue
			}
			weight := networkGraphGravity
			if degrees[i] == 0 {
				weight = networkGraphGravity * 2
			}
			displacements[i].X += (0.5 - positions[i].X) * weight
			displacements[i].Y += (0.5 - positions[i].Y) * weight
		}

		// cool the maximum step size over the iteration budget.
		temperature = networkGraphInitialTemperature * (1.0 - float64(iteration)/float64(iterations))
		if temperature < 0 {
			temperature = 0
		}

		maxMovement := 0.0
		for i := 0; i < count; i++ {
			if nodes[i].Fixed {
				continue
			}
			d := math.Hypot(displacements[i].X, displacements[i].Y)
			if d < 1e-12 {
				continue
			}
			step := math.Min(d, temperature)
			nextX := clampUnit(positions[i].X + (displacements[i].X/d)*step)
			nextY := clampUnit(positions[i].Y + (displacements[i].Y/d)*step)
			movement := math.Hypot(nextX-positions[i].X, nextY-positions[i].Y)
			if movement > maxMovement {
				maxMovement = movement
			}
			positions[i].X = nextX
			positions[i].Y = nextY
		}

		if maxMovement <= epsilon {
			break
		}
	}

	Debugf(ng.Log, "network graph; layout completed in %d iteration(s) with epsilon %g", completedIterations, epsilon)
	return positions
}

// idealEdgeLength returns the desired edge length in normalized layout space.
func (ng NetworkGraph) idealEdgeLength(count int) float64 {
	if count <= 1 {
		return 0.5
	}
	return math.Min(0.5, 1.4/math.Sqrt(float64(count)))
}

// initialPositions spaces nodes on a deterministic golden-angle spiral, seeded
// by the configured seed, then overlays fixed positions.
func (ng NetworkGraph) initialPositions(nodes []layoutNode, count int) []networkGraphPoint {
	rng := rand.New(rand.NewSource(ng.Seed))

	positions := make([]networkGraphPoint, count)
	golden := math.Pi * (3.0 - math.Sqrt(5.0))

	// free nodes are placed along the spiral; fixed nodes do not consume a slot.
	freeCount := 0
	for index := 0; index < count; index++ {
		if nodes[index].Fixed {
			continue
		}
		freeCount++
	}

	spiralIndex := 0
	for index := 0; index < count; index++ {
		if nodes[index].Fixed {
			positions[index] = networkGraphPoint{
				X: clampUnit(nodes[index].X),
				Y: clampUnit(nodes[index].Y),
			}
			continue
		}
		// A seeded jitter breaks the symmetry that would otherwise trap three or
		// more nodes in a collinear configuration.
		radius := 0.1
		if freeCount > 1 {
			radius = math.Sqrt((float64(spiralIndex)+0.5)/float64(freeCount)) * 0.45
		}
		theta := float64(spiralIndex) * golden
		positions[index] = networkGraphPoint{
			X: clampUnit(0.5 + radius*math.Cos(theta) + (rng.Float64()-0.5)*0.02),
			Y: clampUnit(0.5 + radius*math.Sin(theta) + (rng.Float64()-0.5)*0.02),
		}
		spiralIndex++
	}

	return positions
}

func clampUnit(value float64) float64 {
	if value < 0 {
		return 0
	}
	if value > 1 {
		return 1
	}
	return value
}

// drawNode draws the node circle and then its label.
func drawNode(r Renderer, canvasBox Box, node layoutNode, nodeStyle, labelStyle Style, font *truetype.Font) {
	radius := networkGraphNodeRadius(node, nodeStyle.GetDotWidth(DefaultNetworkGraphNodeRadius))

	style := node.Style.InheritFrom(nodeStyle)
	style.Hidden = node.Style.Hidden || nodeStyle.Hidden
	style.DotWidth = radius
	if style.Hidden {
		return
	}

	style.GetFillAndStrokeOptions().WriteToRenderer(r)
	r.Circle(radius, node.PX, node.PY)
	r.FillStroke()

	if !labelStyle.Hidden {
		drawNodeLabel(r, canvasBox, node, radius, labelStyle, font)
	}
}

// networkGraphNodeRadius resolves the effective radius of a node, preferring a
// per-node style override and falling back to the graph default.
func networkGraphNodeRadius(node layoutNode, defaultRadius float64) float64 {
	if node.Style.DotWidth > 0 {
		return node.Style.DotWidth
	}
	return defaultRadius
}

// drawNodeLabel draws a node label beside the node, flipping and clamping it so
// that it never leaves the canvas.
func drawNodeLabel(r Renderer, canvasBox Box, node layoutNode, nodeRadius float64, labelStyle Style, font *truetype.Font) {
	label := node.Label
	if label == "" {
		label = node.ID
	}
	if label == "" {
		return
	}

	style := labelStyle.InheritFrom(Style{
		Font:      font,
		FontColor: DefaultTextColor,
		FontSize:  DefaultNetworkGraphFontSize,
	})
	style.Hidden = labelStyle.Hidden
	style.GetTextOptions().WriteToRenderer(r)
	defer r.ResetStyle()

	textBox := r.MeasureText(label)
	textWidth, textHeight := textBox.Width(), textBox.Height()

	radius := int(math.Ceil(nodeRadius))
	x := node.PX + radius + networkGraphLabelGap
	if x+textWidth > canvasBox.Right-networkGraphLabelMargin {
		// flip to the left of the node when the label would overflow.
		x = node.PX - radius - networkGraphLabelGap - textWidth
	}
	x = MaxInt(canvasBox.Left+networkGraphLabelMargin, MinInt(canvasBox.Right-networkGraphLabelMargin-textWidth, x))
	y := node.PY + (textHeight >> 1)

	r.Text(label, x, y)
}

// drawEdges draws every edge, its arrow head and its optional label.
func drawEdges(r Renderer, canvasBox Box, edges []layoutEdge, defaultRadius float64, edgeStyle, labelStyle Style, font *truetype.Font) {
	for _, edge := range edges {
		style := edge.Style.InheritFrom(edgeStyle)
		style.Hidden = edge.Style.Hidden || edgeStyle.Hidden
		drawEdge(r, edge, defaultRadius, style)

		if !labelStyle.Hidden && edge.Label != "" {
			drawEdgeLabel(r, canvasBox, edge, labelStyle, font)
		}
	}
}

// drawEdge draws a single edge; self loops are drawn as a loop beside the node.
func drawEdge(r Renderer, edge layoutEdge, defaultRadius float64, style Style) {
	if edge.Source == nil || edge.Target == nil || style.Hidden {
		return
	}

	style.GetFillAndStrokeOptions().WriteToRenderer(r)

	if edge.Source == edge.Target {
		drawSelfLoop(r, edge.Source, networkGraphNodeRadius(*edge.Source, defaultRadius), style)
		return
	}

	sourceRadius := networkGraphNodeRadius(*edge.Source, defaultRadius)
	targetRadius := networkGraphNodeRadius(*edge.Target, defaultRadius)

	sx, sy := edge.Source.PX, edge.Source.PY
	tx, ty := edge.Target.PX, edge.Target.PY

	dx := float64(tx - sx)
	dy := float64(ty - sy)
	distance := math.Hypot(dx, dy)
	if distance < 1e-9 {
		return
	}
	ux, uy := dx/distance, dy/distance

	// trim the line back to the circumference of each node.
	startX := sx + int(math.Round(ux*sourceRadius))
	startY := sy + int(math.Round(uy*sourceRadius))
	arrowTipX := tx - int(math.Round(ux*targetRadius))
	arrowTipY := ty - int(math.Round(uy*targetRadius))

	r.MoveTo(startX, startY)
	r.LineTo(arrowTipX, arrowTipY)
	r.Stroke()

	drawArrowHead(r, arrowTipX, arrowTipY, ux, uy, style)
}

// drawArrowHead draws a filled triangle ending at (x,y) pointing along (ux,uy).
func drawArrowHead(r Renderer, x, y int, ux, uy float64, style Style) {
	// a filled arrow head needs a fill color; use the stroke color unless the
	// caller supplied a dedicated edge fill.
	fill := style.GetFillColor(style.GetStrokeColor())
	arrowStyle := Style{
		ClassName:   style.ClassName,
		FillColor:   fill,
		StrokeColor: fill,
		StrokeWidth: style.GetStrokeWidth(),
	}
	arrowStyle.GetFillAndStrokeOptions().WriteToRenderer(r)

	px, py := -uy, ux
	baseX := float64(x) - ux*networkGraphArrowLength
	baseY := float64(y) - uy*networkGraphArrowLength

	leftX := int(math.Round(baseX + px*networkGraphArrowWidth))
	leftY := int(math.Round(baseY + py*networkGraphArrowWidth))
	rightX := int(math.Round(baseX - px*networkGraphArrowWidth))
	rightY := int(math.Round(baseY - py*networkGraphArrowWidth))

	r.MoveTo(leftX, leftY)
	r.LineTo(x, y)
	r.LineTo(rightX, rightY)
	r.Close()
	r.Fill()
}

// drawSelfLoop draws a loop adjacent to a node as a sampled polygon so that the
// geometry is byte-for-byte identical in the SVG and raster renderers.
func drawSelfLoop(r Renderer, node *layoutNode, nodeRadius float64, style Style) {
	loopRadius := nodeRadius * networkGraphLoopRadiusFactor
	offset := (nodeRadius + loopRadius) / math.Sqrt(2.0)

	cx := float64(node.PX) + offset
	cy := float64(node.PY) - offset

	const segments = 24
	for index := 0; index <= segments; index++ {
		angle := _2pi * float64(index) / float64(segments)
		px := cx + loopRadius*math.Cos(angle)
		py := cy + loopRadius*math.Sin(angle)
		if index == 0 {
			r.MoveTo(int(math.Round(px)), int(math.Round(py)))
		} else {
			r.LineTo(int(math.Round(px)), int(math.Round(py)))
		}
	}
	r.Stroke()
}

// drawEdgeLabel draws an edge label at the edge midpoint, clamped to the canvas.
func drawEdgeLabel(r Renderer, canvasBox Box, edge layoutEdge, labelStyle Style, font *truetype.Font) {
	style := labelStyle.InheritFrom(Style{
		Font:      font,
		FontColor: DefaultTextColor,
		FontSize:  DefaultNetworkGraphFontSize,
	})
	style.Hidden = labelStyle.Hidden
	style.GetTextOptions().WriteToRenderer(r)
	defer r.ResetStyle()

	textBox := r.MeasureText(edge.Label)
	textWidth, textHeight := textBox.Width(), textBox.Height()

	midX, midY := edgeMidpoint(edge)
	x := MaxInt(canvasBox.Left+networkGraphLabelMargin, MinInt(canvasBox.Right-networkGraphLabelMargin-textWidth, midX-(textWidth>>1)))
	y := MaxInt(canvasBox.Top+networkGraphLabelMargin+textHeight, MinInt(canvasBox.Bottom-networkGraphLabelMargin, midY+(textHeight>>1)))

	r.Text(edge.Label, x, y)
}

// edgeMidpoint returns the pixel anchor for an edge label.
func edgeMidpoint(edge layoutEdge) (x, y int) {
	if edge.Source == nil || edge.Target == nil {
		return
	}
	if edge.Source == edge.Target {
		loopRadius := DefaultNetworkGraphNodeRadius * networkGraphLoopRadiusFactor
		offset := (DefaultNetworkGraphNodeRadius + loopRadius) / math.Sqrt(2.0)
		// anchor above the loop itself so the label does not sit on the arc.
		return edge.Source.PX + int(math.Round(offset)), edge.Source.PY - int(math.Round(offset+loopRadius))
	}
	return (edge.Source.PX + edge.Target.PX) >> 1, (edge.Source.PY + edge.Target.PY) >> 1
}
