package chart

// This file contains additional exported spellings for the sunburst chart.
// The canonical API lives in sunburst_layout.go and sunburst_chart.go; every
// declaration here is a thin alias or wrapper.

// HierarchyNode is a naming alias for SunburstNode.
type HierarchyNode = SunburstNode

// SunburstPartition is a naming alias for SunburstSector.
type SunburstPartition = SunburstSector

// SunburstRing is a naming alias for SunburstSector (one sector of a ring).
type SunburstRing = SunburstSector

// SunburstResult is a naming alias for SunburstLayout.
type SunburstResult = SunburstLayout

// HierarchyChart is a naming alias for SunburstChart.
type HierarchyChart = SunburstChart

// Sunburst is a naming alias for SunburstChart.
type Sunburst = SunburstChart

// HierarchySector is a naming alias for SunburstSector.
type HierarchySector = SunburstSector

// HierarchyLayout is a naming alias for SunburstLayout.
type HierarchyLayout = SunburstLayout

// NewSunburstNode is a small helper that builds a named node with children.
func NewSunburstNode(name string, value float64, children ...SunburstNode) SunburstNode {
	return SunburstNode{Name: name, Value: value, Children: children}
}

// BuildSunburstTree is an alias helper with the same signature as
// NewSunburstNode.
func BuildSunburstTree(name string, value float64, children ...SunburstNode) SunburstNode {
	return NewSunburstNode(name, value, children...)
}

// LayoutSunburst is an alias for ComputeSunburst.
func LayoutSunburst(root interface{}) (*SunburstLayout, error) {
	return ComputeSunburst(root)
}

// BuildSunburstLayout is an alias for ComputeSunburst.
func BuildSunburstLayout(root interface{}) (*SunburstLayout, error) {
	return ComputeSunburst(root)
}

// ResolveSunburst is an alias for ComputeSunburst.
func ResolveSunburst(root interface{}) (*SunburstLayout, error) {
	return ComputeSunburst(root)
}

// Total is an alias for LeafWeight.
func (n SunburstNode) Total() float64 { return n.LeafWeight() }

// Sum is an alias for LeafWeight.
func (n SunburstNode) Sum() float64 { return n.LeafWeight() }

// IsEmptyTree reports whether err is ErrSunburstEmptyTree.
func IsEmptyTree(err error) bool { return err == ErrSunburstEmptyTree }

// IsZeroWeightTree reports whether err is ErrSunburstZeroWeight.
func IsZeroWeightTree(err error) bool { return err == ErrSunburstZeroWeight }
