package chart

import (
	"errors"
	"math"

	"github.com/wcharczuk/go-chart/v2/drawing"
)

// Errors returned when a sunburst tree cannot be laid out. They are exported so
// callers can distinguish an empty tree from a tree that only contains zero
// weights.
var (
	// ErrSunburstEmptyTree is returned when no root node (and no forest of
	// top level nodes) is provided.
	ErrSunburstEmptyTree = errors.New("sunburst chart: tree is empty")
	// ErrSunburstZeroWeight is returned when the tree exists but every leaf
	// has a zero (or negative / non-finite) weight, so no angle can be
	// allocated.
	ErrSunburstZeroWeight = errors.New("sunburst chart: tree has no positive leaf weight")
)

// SunburstNode is a node in a hierarchy rendered by a SunburstChart.
//
// Nodes are identified by a stable Name (Label is accepted as an alias). Leaf
// weights are read from Value (Weight is accepted as an alias).
//
// Sector angles are allocated from *leaf* weights, as the sunburst name
// implies. For an internal node the explicit Value is metadata only: the node's
// angular span is always the sum of its descendant leaf weights. This makes a
// parent weight that disagrees with its children deterministic: the children
// win, because the children are what actually partition the parent's ring.
//
// Weights should be finite and non-negative. Negative, NaN and infinite values
// are treated as zero, and zero-weight leaves receive a zero-width sector.
type SunburstNode struct {
	// Name is the stable node name used for labels and lookup.
	Name string
	// Label is an alias for Name. Name takes precedence when both are set.
	Label string

	// Value is the explicit node weight. For leaves it is the sector weight;
	// for internal nodes it is informational only (see the type docs).
	Value float64
	// Weight is an alias for Value, used when Value is zero.
	Weight float64

	// Style overrides the chart's per-sector styling for this node. Only the
	// fields that are set are applied.
	Style Style
	// Color, when non-zero, overrides the palette color for this node's own
	// sector only. Descendants are styled independently; a branch's palette
	// color is shared automatically through its top level index.
	Color drawing.Color

	// Children are the child nodes. Nodes / Items / SubNodes / Values are
	// accepted aliases; the first non-empty one is used.
	Children []SunburstNode
	Nodes    []SunburstNode
	Items    []SunburstNode
	SubNodes []SunburstNode
	Values   []SunburstNode
}

// GetName returns the stable name of the node.
func (n SunburstNode) GetName() string {
	if n.Name != "" {
		return n.Name
	}
	return n.Label
}

// LabelText is an alias for GetName.
func (n SunburstNode) LabelText() string { return n.GetName() }

// GetValue returns the explicit weight of the node.
func (n SunburstNode) GetValue() float64 {
	if n.Value != 0 {
		return n.Value
	}
	return n.Weight
}

// ChildrenNodes returns the node's children, honouring the alias fields.
func (n SunburstNode) ChildrenNodes() []SunburstNode {
	if len(n.Children) > 0 {
		return n.Children
	}
	if len(n.Nodes) > 0 {
		return n.Nodes
	}
	if len(n.Items) > 0 {
		return n.Items
	}
	if len(n.SubNodes) > 0 {
		return n.SubNodes
	}
	return n.Values
}

// HasChildren reports whether the node has at least one child.
func (n SunburstNode) HasChildren() bool { return len(n.ChildrenNodes()) > 0 }

// IsLeaf reports whether the node has no children.
func (n SunburstNode) IsLeaf() bool { return !n.HasChildren() }

// LeafWeight returns the non-negative sum of all descendant leaf weights.
func (n SunburstNode) LeafWeight() float64 { return sunburstWeight(n) }

// SunburstSector is the computed geometry for one node of a sunburst tree.
//
// Angles use a compass-like convention: zero radians is straight up (12
// o'clock) and angles increase clockwise. A sector covers [StartAngle,
// EndAngle]. Radii are normalized to the chart radius: 0 is the center and 1
// is the outer edge of the chart.
//
// Several fields are aliases for the same values (Start/StartAngle, Weight/
// Value, Level/Depth, ...) so that callers can use whichever spelling reads
// best. The alias fields are always kept in sync.
type SunburstSector struct {
	// Name is the node name; Label is an alias for it.
	Name  string
	Label string

	// Depth is the ring index, with the root at zero; Level is an alias.
	Depth int
	Level int

	// Value is the sum of descendant leaf weights. Weight is an alias.
	// ExplicitValue records the node's own Value field (ignored for internal
	// node geometry).
	Value         float64
	Weight        float64
	ExplicitValue float64

	// StartAngle and EndAngle delimit the sector in radians. Start and End are
	// aliases. Angle and Sweep are the angular width (EndAngle - StartAngle).
	StartAngle float64
	EndAngle   float64
	Start      float64
	End        float64
	Angle      float64
	Sweep      float64

	// StartDegrees, EndDegrees and SweepDegrees are the same values in
	// degrees.
	StartDegrees float64
	EndDegrees   float64
	SweepDegrees float64

	// InnerRadius and OuterRadius are the normalized radial bounds of the
	// sector's ring. Inner and Outer are aliases.
	InnerRadius float64
	OuterRadius float64
	Inner       float64
	Outer       float64

	// ColorIndex is the palette index of the sector's top level branch. It is
	// used to keep the same branch visually related across depths.
	ColorIndex int

	// Style and Color are copied from the source node.
	Style Style
	Color drawing.Color

	// Children holds the computed child sectors.
	Children []SunburstSector
}

// GetName returns the sector name.
func (s SunburstSector) GetName() string {
	if s.Name != "" {
		return s.Name
	}
	return s.Label
}

// GetValue returns the sector weight.
func (s SunburstSector) GetValue() float64 { return s.Value }

// GetStartAngle returns the start angle in radians.
func (s SunburstSector) GetStartAngle() float64 { return s.StartAngle }

// GetEndAngle returns the end angle in radians.
func (s SunburstSector) GetEndAngle() float64 { return s.EndAngle }

// IsLeaf reports whether the sector has no children.
func (s SunburstSector) IsLeaf() bool { return len(s.Children) == 0 }

// HasChildren reports whether the sector has children.
func (s SunburstSector) HasChildren() bool { return len(s.Children) > 0 }

// MidAngle returns the angle at the center of the sector in radians.
func (s SunburstSector) MidAngle() float64 { return s.StartAngle + s.Angle/2.0 }

// MidRadius returns the normalized radius at the center of the sector's ring.
func (s SunburstSector) MidRadius() float64 { return (s.InnerRadius + s.OuterRadius) / 2.0 }

// SunburstLayout is the fully computed geometry of a sunburst tree.
type SunburstLayout struct {
	// Root is the root sector (the tree is also available nested through
	// SunburstSector.Children).
	Root *SunburstSector
	// Sectors is the flattened, depth-first (pre-order) list of every sector,
	// starting with the root. It is stable for a given input tree.
	Sectors []SunburstSector

	// TotalWeight is the sum of all leaf weights. Total is an alias.
	TotalWeight float64
	Total       float64

	// MaxDepth is the greatest depth in the tree. Depth is an alias.
	MaxDepth int
	Depth    int

	// Levels (alias Rings) is the number of concentric rings, i.e. MaxDepth+1.
	Levels int
	Rings  int
}

// Len returns the number of flattened sectors.
func (l *SunburstLayout) Len() int {
	if l == nil {
		return 0
	}
	return len(l.Sectors)
}

// Flatten returns the flattened sector list.
func (l *SunburstLayout) Flatten() []SunburstSector {
	if l == nil {
		return nil
	}
	return l.Sectors
}

// All is an alias for Flatten.
func (l *SunburstLayout) All() []SunburstSector { return l.Flatten() }

// SectorsAtDepth returns every sector on a given ring, in draw order.
func (l *SunburstLayout) SectorsAtDepth(depth int) []SunburstSector {
	var out []SunburstSector
	if l == nil {
		return out
	}
	for _, s := range l.Sectors {
		if s.Depth == depth {
			out = append(out, s)
		}
	}
	return out
}

// Find returns the first sector with the given name, or nil.
func (l *SunburstLayout) Find(name string) *SunburstSector {
	if l == nil {
		return nil
	}
	for i := range l.Sectors {
		if l.Sectors[i].GetName() == name {
			return &l.Sectors[i]
		}
	}
	return nil
}

// sunburstFiniteWeight clamps a raw weight to a finite non-negative value.
func sunburstFiniteWeight(v float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) || v < 0 {
		return 0
	}
	return v
}

// sunburstWeight returns the total of the node's descendant leaf weights. For
// an internal node the explicit weight is deliberately ignored.
func sunburstWeight(n SunburstNode) float64 {
	children := n.ChildrenNodes()
	if len(children) == 0 {
		return sunburstFiniteWeight(n.GetValue())
	}
	var total float64
	for _, child := range children {
		total += sunburstWeight(child)
	}
	return total
}

// sunburstMaxDepth returns the greatest depth below the given node (root 0).
func sunburstMaxDepth(n SunburstNode) int {
	children := n.ChildrenNodes()
	if len(children) == 0 {
		return 0
	}
	max := 0
	for _, child := range children {
		if d := sunburstMaxDepth(child) + 1; d > max {
			max = d
		}
	}
	return max
}

// sunburstNormalizeRoot accepts the flexible root spellings used by the public
// entry points and returns a concrete node.
func sunburstNormalizeRoot(root interface{}) (*SunburstNode, error) {
	switch typed := root.(type) {
	case nil:
		return nil, ErrSunburstEmptyTree
	case *SunburstNode:
		if typed == nil {
			return nil, ErrSunburstEmptyTree
		}
		return typed, nil
	case SunburstNode:
		return &typed, nil
	case []SunburstNode:
		if len(typed) == 0 {
			return nil, ErrSunburstEmptyTree
		}
		return &SunburstNode{Children: typed}, nil
	case []*SunburstNode:
		children := make([]SunburstNode, 0, len(typed))
		for _, node := range typed {
			if node != nil {
				children = append(children, *node)
			}
		}
		if len(children) == 0 {
			return nil, ErrSunburstEmptyTree
		}
		return &SunburstNode{Children: children}, nil
	default:
		return nil, ErrSunburstEmptyTree
	}
}

// ComputeSunburst lays out a hierarchy as a sunburst.
//
// The root may be passed as SunburstNode, *SunburstNode, []SunburstNode or
// []*SunburstNode; a slice is treated as a forest under an implicit root.
//
// Sector angles are allocated by leaf weight. The root always spans a full
// circle. A child's span is its descendant leaf weight divided by the parent's
// descendant leaf weight, so children exactly partition their parent and
// adjacent rings line up. The last positive child is snapped to the parent's
// end angle to avoid floating point gaps.
//
// An empty tree returns ErrSunburstEmptyTree. A tree with no positive leaf
// weight returns ErrSunburstZeroWeight.
func ComputeSunburst(root interface{}) (*SunburstLayout, error) {
	node, err := sunburstNormalizeRoot(root)
	if err != nil {
		return nil, err
	}

	total := sunburstWeight(*node)
	if total <= 0 {
		// A root with no name, no children and no weight is just an empty
		// placeholder; anything else is a real tree whose leaves are all zero.
		if node.GetName() == "" && !node.HasChildren() {
			return nil, ErrSunburstEmptyTree
		}
		return nil, ErrSunburstZeroWeight
	}

	maxDepth := sunburstMaxDepth(*node)
	levels := maxDepth + 1

	rootSector := sunburstBuildSector(*node, 0, _2pi, 0, levels, 0)

	layout := &SunburstLayout{
		Root:        &rootSector,
		TotalWeight: total,
		Total:       total,
		MaxDepth:    maxDepth,
		Depth:       maxDepth,
		Levels:      levels,
		Rings:       levels,
	}
	sunburstFlatten(&rootSector, &layout.Sectors)
	return layout, nil
}

// sunburstBuildSector constructs the sector tree for one node.
func sunburstBuildSector(n SunburstNode, start, span float64, depth, levels, colorIndex int) SunburstSector {
	weight := sunburstWeight(n)
	if weight <= 0 {
		// Zero weight nodes collapse to a zero-width sector at the current
		// cursor, which keeps the tree deterministic without consuming angle.
		span = 0
	}

	end := start + span
	inner := float64(depth) / float64(levels)
	outer := float64(depth+1) / float64(levels)
	name := n.GetName()

	sector := SunburstSector{
		Name:          name,
		Label:         name,
		Depth:         depth,
		Level:         depth,
		Value:         weight,
		Weight:        weight,
		ExplicitValue: n.GetValue(),
		StartAngle:    start,
		EndAngle:      end,
		Start:         start,
		End:           end,
		Angle:         end - start,
		Sweep:         end - start,
		StartDegrees:  start * _r2d,
		EndDegrees:    end * _r2d,
		SweepDegrees:  (end - start) * _r2d,
		InnerRadius:   inner,
		OuterRadius:   outer,
		Inner:         inner,
		Outer:         outer,
		ColorIndex:    colorIndex,
		Style:         n.Style,
		Color:         n.Color,
	}

	children := n.ChildrenNodes()
	if len(children) == 0 {
		return sector
	}

	// A zero-weight internal node is kept in the layout (with zero-width
	// descendants) so the result is a complete, deterministic mirror of the
	// input tree; it simply consumes no angle.
	childTotal := weight
	cursor := start
	for index, child := range children {
		childWeight := sunburstWeight(child)
		childSpan := 0.0
		if childTotal > 0 {
			childSpan = span * (childWeight / childTotal)
		}

		// Snap the last positive child to the parent's end angle so that
		// floating point error can never leave a sliver between rings.
		if childWeight > 0 && sunburstIsLastPositiveChild(children, index) {
			childSpan = (start + span) - cursor
		}
		if childSpan < 0 {
			childSpan = 0
		}

		childColorIndex := colorIndex
		if depth == 0 {
			childColorIndex = index
		}

		sector.Children = append(sector.Children, sunburstBuildSector(child, cursor, childSpan, depth+1, levels, childColorIndex))
		cursor += childSpan
	}
	return sector
}

// sunburstIsLastPositiveChild reports whether index is the last child with a
// positive weight, ignoring trailing zero-weight siblings.
func sunburstIsLastPositiveChild(children []SunburstNode, index int) bool {
	for i := index + 1; i < len(children); i++ {
		if sunburstWeight(children[i]) > 0 {
			return false
		}
	}
	return true
}

// sunburstFlatten appends the sector tree to out in pre-order.
func sunburstFlatten(sector *SunburstSector, out *[]SunburstSector) {
	*out = append(*out, *sector)
	for i := range sector.Children {
		sunburstFlatten(&sector.Children[i], out)
	}
}

// SunburstSectors computes a layout and returns only its flattened sectors.
func SunburstSectors(root interface{}) ([]SunburstSector, error) {
	layout, err := ComputeSunburst(root)
	if err != nil {
		return nil, err
	}
	return layout.Sectors, nil
}

// ComputeSunburstSectors is an alias for SunburstSectors.
func ComputeSunburstSectors(root interface{}) ([]SunburstSector, error) {
	return SunburstSectors(root)
}
