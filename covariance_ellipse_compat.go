package chart

// This file contains additional exported spellings and forgiving builders for
// the covariance ellipse feature. The canonical API lives in
// covariance_ellipse.go and covariance_ellipse_series.go; every declaration
// here is a thin alias or wrapper over that implementation, kept so callers
// can use the naming convention they are used to.

// Ellipse is an alias for CovarianceEllipse.
type Ellipse = CovarianceEllipse

// CovarianceEllipse2D is a naming alias for CovarianceEllipse.
type CovarianceEllipse2D = CovarianceEllipse

// ConfidenceEllipse is a naming alias for CovarianceEllipse.
type ConfidenceEllipse = CovarianceEllipse

// ErrorEllipse is a naming alias for CovarianceEllipse.
type ErrorEllipse = CovarianceEllipse

// CovarianceEllipseOverlaySeries is a naming alias for CovarianceEllipseSeries.
type CovarianceEllipseOverlaySeries = CovarianceEllipseSeries

// EllipseSeries is a naming alias for CovarianceEllipseSeries.
type EllipseSeries = CovarianceEllipseSeries

// CovarianceSeries is a naming alias for CovarianceEllipseSeries.
type CovarianceSeries = CovarianceEllipseSeries

// SamplePoint is a naming alias for CovariancePoint.
type SamplePoint = CovariancePoint

// Point2D is a naming alias for CovariancePoint.
type Point2D = CovariancePoint

// XYPoint is a naming alias for CovariancePoint.
type XYPoint = CovariancePoint

// EllipseFromValues is an alias for CovarianceEllipseForValues.
func EllipseFromValues(xValues, yValues []float64, scales ...float64) CovarianceEllipse {
	return CovarianceEllipseForValues(xValues, yValues, scales...)
}

// ComputeCovarianceEllipseFromValues is an alias for
// CovarianceEllipseForValues.
func ComputeCovarianceEllipseFromValues(xValues, yValues []float64, scales ...float64) CovarianceEllipse {
	return CovarianceEllipseForValues(xValues, yValues, scales...)
}

// ComputeEllipse is an alias for ComputeCovarianceEllipse.
func ComputeEllipse(samples []CovariancePoint, scale float64) CovarianceEllipse {
	return ComputeCovarianceEllipse(samples, scale)
}

// NewEllipse is an alias for NewCovarianceEllipse.
func NewEllipse(samples []CovariancePoint, scales ...float64) CovarianceEllipse {
	return NewCovarianceEllipse(samples, scales...)
}

// FinitePoints returns the finite subset of a sample, preserving order.
func FinitePoints(samples []CovariancePoint) []CovariancePoint {
	return FiniteCovariancePoints(samples)
}

// CovariancePointsFromValues zips two slices into a covariance sample using
// the same "shorter slice wins" rule as CovarianceEllipseForValues.
func CovariancePointsFromValues(xValues, yValues []float64) []CovariancePoint {
	count := len(xValues)
	if len(yValues) < count {
		count = len(yValues)
	}
	samples := make([]CovariancePoint, count)
	for index := 0; index < count; index++ {
		samples[index] = CovariancePoint{X: xValues[index], Y: yValues[index]}
	}
	return samples
}

// EllipseSamples returns the finite sample pairs used by the series.
func (ces *CovarianceEllipseSeries) EllipseSamples() []CovariancePoint {
	return ces.SamplePoints()
}

// EllipseRange returns the data-space bounds of the series' ellipse, or
// ok == false when the series has no finite sample.
func (ces *CovarianceEllipseSeries) EllipseRange() (minX, minY, maxX, maxY float64, ok bool) {
	return ces.GetRangeBounds()
}
