package chart

import (
	"fmt"
	"math"
)

const (
	// DefaultCovarianceEllipseScale is the default number of standard
	// deviations (the Mahalanobis radius) used when a caller does not supply a
	// scale. A value of 1.0 draws the ellipse at one standard deviation.
	DefaultCovarianceEllipseScale = 1.0
	// DefaultCovarianceEllipseSegments is the number of line segments used to
	// approximate an ellipse boundary. A fixed default keeps PNG and SVG output
	// deterministic.
	DefaultCovarianceEllipseSegments = 128
	// DefaultCovarianceEllipseRangePadding is the half width, in data units,
	// added to a dimension of the automatic axis range that would otherwise
	// have zero span (a single point, or points that share one coordinate).
	DefaultCovarianceEllipseRangePadding = 1.0
	// DefaultCovarianceEllipsePointRadius is the radius, in pixels, used to
	// draw an ellipse that has collapsed to a single point.
	DefaultCovarianceEllipsePointRadius = 3.0
)

const (
	covarianceEllipseEpsilon     = 1e-12
	covarianceEllipseMinSegments = 4
	covarianceEllipseMaxSegments = 1 << 16
)

// CovariancePoint is a single two dimensional sample. Pairs with a NaN or an
// infinite coordinate are ignored by every covariance computation in this
// package.
type CovariancePoint struct {
	X float64
	Y float64
}

// IsFinite returns true if both coordinates are finite (not NaN and not
// +/-Inf).
func (cp CovariancePoint) IsFinite() bool {
	return covarianceEllipseFinite(cp.X) && covarianceEllipseFinite(cp.Y)
}

// String returns a string representation of the point.
func (cp CovariancePoint) String() string {
	return fmt.Sprintf("CovariancePoint{%.6f,%.6f}", cp.X, cp.Y)
}

// CovarianceEllipse describes the covariance ellipse of a two dimensional
// sample in data coordinates, i.e. the same coordinate space as the x and y
// axes.
//
// The ellipse is the set of points p satisfying
//
//	(p - center)^T * inverse(covariance) * (p - center) <= scale^2
//
// so SemiMajorAxis and SemiMinorAxis are scale times the square roots of the
// covariance eigenvalues. Rotation is the angle of the major axis measured
// counter-clockwise from the +X axis, in radians in the range (-pi/2, pi/2].
//
// The zero value is an empty ellipse. Covariance uses the unbiased (n-1)
// sample estimator because that is what statistical packages such as
// numpy.cov use by default; with a single finite pair the covariance is zero.
// Points with a non-finite coordinate are ignored.
type CovarianceEllipse struct {
	// Center is the sample mean.
	Center CovariancePoint

	// SemiMajorAxis is the length of the major semi-axis, scale*sqrt(lambda1).
	SemiMajorAxis float64
	// SemiMinorAxis is the length of the minor semi-axis, scale*sqrt(lambda2).
	SemiMinorAxis float64
	// Rotation is the major axis angle in radians, in (-pi/2, pi/2].
	Rotation float64

	// Scale is the (sanitized) scale multiple that was applied.
	Scale float64
	// Count is the number of finite sample pairs that were used.
	Count int

	// CovarianceXX, CovarianceXY and CovarianceYY are the entries of the
	// (symmetric) sample covariance matrix.
	CovarianceXX float64
	CovarianceXY float64
	CovarianceYY float64
}

// NewCovarianceEllipse computes a covariance ellipse from a sample. The scale
// is optional and defaults to DefaultCovarianceEllipseScale.
func NewCovarianceEllipse(samples []CovariancePoint, scales ...float64) CovarianceEllipse {
	scale := DefaultCovarianceEllipseScale
	if len(scales) > 0 {
		scale = scales[0]
	}
	return ComputeCovarianceEllipse(samples, scale)
}

// ComputeCovarianceEllipse computes a covariance ellipse from a sample using
// the given scale multiple. Non-finite pairs are ignored.
//
// The result is fully deterministic for a given finite sample:
//
//   - no finite pairs: an empty ellipse (Count == 0) centered at the origin;
//   - one finite pair: a point ellipse centered on that pair;
//   - two or more identical or collinear pairs: a line ellipse (the minor
//     semi-axis is exactly zero) whose major axis follows the line;
//   - otherwise a regular ellipse. Equal eigenvalues produce equal semi-axes
//     and a rotation of exactly zero (axis aligned).
//
// The sample is treated as collinear when the minor eigenvalue is at most
// 1e-12 of the major eigenvalue; that keeps a line from rendering as an
// almost-flat ellipse whose orientation flips on round-off. If the covariance
// entries overflow float64 (values near the float64 limit), they are reported
// as zero and the ellipse degenerates to a point at the mean; the output never
// contains NaN or Inf.
func ComputeCovarianceEllipse(samples []CovariancePoint, scale float64) CovarianceEllipse {
	mean, xx, xy, yy, count := covarianceEllipseMeanAndCovariance(samples)
	ellipse := CovarianceEllipse{
		Center:       mean,
		Scale:        covarianceEllipseNormalizeScale(scale),
		Count:        count,
		CovarianceXX: xx,
		CovarianceXY: xy,
		CovarianceYY: yy,
	}
	if count == 0 {
		ellipse.Center = CovariancePoint{}
		return ellipse
	}

	half := (xx + yy) / 2.0
	delta := math.Hypot((xx-yy)/2.0, xy)
	lambdaMajor := half + delta
	lambdaMinor := half - delta

	// Round-off can make a mathematically zero eigenvalue slightly negative.
	if lambdaMinor < 0 {
		lambdaMinor = 0
	}
	if lambdaMajor < 0 {
		lambdaMajor = 0
	}
	if !covarianceEllipseFinite(lambdaMajor) || !covarianceEllipseFinite(lambdaMinor) {
		lambdaMajor, lambdaMinor = 0, 0
	}

	// Treat a relatively tiny minor eigenvalue as exactly zero so that a
	// collinear sample consistently produces a line, not an almost-flat
	// ellipse whose orientation flips on round-off.
	if lambdaMinor <= lambdaMajor*covarianceEllipseEpsilon {
		lambdaMinor = 0
	}

	ellipse.SemiMajorAxis = ellipse.Scale * math.Sqrt(lambdaMajor)
	ellipse.SemiMinorAxis = ellipse.Scale * math.Sqrt(lambdaMinor)
	ellipse.Rotation = covarianceEllipsePrincipalAngle(xx, xy, yy, lambdaMajor)
	return ellipse
}

// CovarianceEllipseForValues computes a covariance ellipse by zipping two
// value slices. The shorter slice determines the number of pairs; non-finite
// pairs are ignored. The scale is optional and defaults to
// DefaultCovarianceEllipseScale.
func CovarianceEllipseForValues(xValues, yValues []float64, scales ...float64) CovarianceEllipse {
	scale := DefaultCovarianceEllipseScale
	if len(scales) > 0 {
		scale = scales[0]
	}
	count := len(xValues)
	if len(yValues) < count {
		count = len(yValues)
	}
	samples := make([]CovariancePoint, count)
	for index := 0; index < count; index++ {
		samples[index] = CovariancePoint{X: xValues[index], Y: yValues[index]}
	}
	return ComputeCovarianceEllipse(samples, scale)
}

// FiniteCovariancePoints returns the pairs whose coordinates are both finite,
// preserving their input order.
func FiniteCovariancePoints(samples []CovariancePoint) []CovariancePoint {
	output := make([]CovariancePoint, 0, len(samples))
	for _, sample := range samples {
		if sample.IsFinite() {
			output = append(output, sample)
		}
	}
	return output
}

// CovarianceMeanAndCovariance returns the mean and the unbiased (n-1) sample
// covariance of the finite pairs in a sample. It computes the mean first and
// then accumulates squared and cross deviations from that mean, which is the
// textbook estimator and keeps symmetric samples exactly symmetric.
//
// count is the number of finite pairs that were used. When count < 2 the
// covariance entries are zero. A non-finite result (for example an overflow
// from values near the float64 maximum) is reported as zero.
func CovarianceMeanAndCovariance(samples []CovariancePoint) (mean CovariancePoint, xx, xy, yy float64, count int) {
	return covarianceEllipseMeanAndCovariance(samples)
}

// IsEmpty returns true if the ellipse had no finite sample pairs.
func (ce CovarianceEllipse) IsEmpty() bool {
	return ce.Count == 0
}

// IsPoint returns true if the ellipse collapsed to a single point.
func (ce CovarianceEllipse) IsPoint() bool {
	return ce.Count > 0 && ce.SemiMajorAxis == 0 && ce.SemiMinorAxis == 0
}

// IsLine returns true if the ellipse collapsed to a line segment (a zero
// minor semi-axis with a positive major semi-axis), for example when all
// samples are collinear.
func (ce CovarianceEllipse) IsLine() bool {
	return ce.Count > 0 && ce.SemiMajorAxis > 0 && ce.SemiMinorAxis == 0
}

// IsEllipse returns true if the ellipse has two positive semi-axes.
func (ce CovarianceEllipse) IsEllipse() bool {
	return ce.Count > 0 && ce.SemiMajorAxis > 0 && ce.SemiMinorAxis > 0
}

// SemiMajor returns the major semi-axis length.
func (ce CovarianceEllipse) SemiMajor() float64 {
	return ce.SemiMajorAxis
}

// SemiMinor returns the minor semi-axis length.
func (ce CovarianceEllipse) SemiMinor() float64 {
	return ce.SemiMinorAxis
}

// MajorAxis returns the major semi-axis length.
func (ce CovarianceEllipse) MajorAxis() float64 {
	return ce.SemiMajorAxis
}

// MinorAxis returns the minor semi-axis length.
func (ce CovarianceEllipse) MinorAxis() float64 {
	return ce.SemiMinorAxis
}

// Length returns the major axis length (twice the major semi-axis).
func (ce CovarianceEllipse) Length() float64 {
	return 2.0 * ce.SemiMajorAxis
}

// Width returns the minor axis length (twice the minor semi-axis).
func (ce CovarianceEllipse) Width() float64 {
	return 2.0 * ce.SemiMinorAxis
}

// CenterPoint returns the ellipse center.
func (ce CovarianceEllipse) CenterPoint() CovariancePoint {
	return ce.Center
}

// Angle returns the major axis angle in radians in (-pi/2, pi/2].
func (ce CovarianceEllipse) Angle() float64 {
	return ce.Rotation
}

// RotationDegrees returns the major axis angle in degrees.
func (ce CovarianceEllipse) RotationDegrees() float64 {
	return RadiansToDegrees(ce.Rotation)
}

// MajorAxisVector returns the unit vector along the major axis.
func (ce CovarianceEllipse) MajorAxisVector() (x, y float64) {
	return math.Cos(ce.Rotation), math.Sin(ce.Rotation)
}

// MinorAxisVector returns the unit vector along the minor axis. It is
// perpendicular to the major axis (rotated counter-clockwise).
func (ce CovarianceEllipse) MinorAxisVector() (x, y float64) {
	return -math.Sin(ce.Rotation), math.Cos(ce.Rotation)
}

// PointAt returns the data-space boundary point at parameter t (radians).
// t == 0 is the positive major-axis endpoint.
func (ce CovarianceEllipse) PointAt(t float64) CovariancePoint {
	cosT, sinT := math.Cos(t), math.Sin(t)
	ux, uy := ce.MajorAxisVector()
	vx, vy := ce.MinorAxisVector()
	return CovariancePoint{
		X: ce.Center.X + (ce.SemiMajorAxis*cosT*ux + ce.SemiMinorAxis*sinT*vx),
		Y: ce.Center.Y + (ce.SemiMajorAxis*cosT*uy + ce.SemiMinorAxis*sinT*vy),
	}
}

// Bounds returns the exact axis-aligned bounding box of the ellipse in data
// coordinates.
func (ce CovarianceEllipse) Bounds() (minX, minY, maxX, maxY float64) {
	if ce.IsEmpty() {
		return
	}
	cosT, sinT := math.Cos(ce.Rotation), math.Sin(ce.Rotation)
	a2, b2 := ce.SemiMajorAxis*ce.SemiMajorAxis, ce.SemiMinorAxis*ce.SemiMinorAxis

	halfWidth := math.Sqrt((a2 * cosT * cosT) + (b2 * sinT * sinT))
	halfHeight := math.Sqrt((a2 * sinT * sinT) + (b2 * cosT * cosT))
	if !covarianceEllipseFinite(halfWidth) {
		halfWidth = 0
	}
	if !covarianceEllipseFinite(halfHeight) {
		halfHeight = 0
	}
	return ce.Center.X - halfWidth,
		ce.Center.Y - halfHeight,
		ce.Center.X + halfWidth,
		ce.Center.Y + halfHeight
}

// Boundary returns data-space points that trace the ellipse:
//
//   - empty ellipse: nil;
//   - point ellipse: the single center point;
//   - line ellipse: the two major-axis endpoints;
//   - regular ellipse: segments points sampled counter-clockwise from the
//     positive major-axis endpoint.
//
// A non-positive segment count uses DefaultCovarianceEllipseSegments, and
// regular ellipses always use at least four segments.
func (ce CovarianceEllipse) Boundary(segments int) []CovariancePoint {
	if ce.IsEmpty() {
		return nil
	}
	if ce.IsPoint() {
		return []CovariancePoint{ce.Center}
	}

	ux, uy := ce.MajorAxisVector()
	if ce.IsLine() {
		return []CovariancePoint{
			{X: ce.Center.X - ce.SemiMajorAxis*ux, Y: ce.Center.Y - ce.SemiMajorAxis*uy},
			{X: ce.Center.X + ce.SemiMajorAxis*ux, Y: ce.Center.Y + ce.SemiMajorAxis*uy},
		}
	}

	if segments <= 0 {
		segments = DefaultCovarianceEllipseSegments
	}
	if segments < covarianceEllipseMinSegments {
		segments = covarianceEllipseMinSegments
	}
	if segments > covarianceEllipseMaxSegments {
		segments = covarianceEllipseMaxSegments
	}

	output := make([]CovariancePoint, segments)
	for index := 0; index < segments; index++ {
		theta := _2pi * float64(index) / float64(segments)
		output[index] = ce.PointAt(theta)
	}
	return output
}

// String returns a string representation of the ellipse.
func (ce CovarianceEllipse) String() string {
	if ce.IsEmpty() {
		return "CovarianceEllipse[empty]"
	}
	kind := "ellipse"
	if ce.IsPoint() {
		kind = "point"
	} else if ce.IsLine() {
		kind = "line"
	}
	return fmt.Sprintf("CovarianceEllipse[%s center=(%.4f,%.4f) semi=(%.4f,%.4f) rotation=%.4f scale=%.4f n=%d]",
		kind, ce.Center.X, ce.Center.Y, ce.SemiMajorAxis, ce.SemiMinorAxis, ce.Rotation, ce.Scale, ce.Count)
}

func covarianceEllipseMeanAndCovariance(samples []CovariancePoint) (mean CovariancePoint, xx, xy, yy float64, count int) {
	finite := make([]CovariancePoint, 0, len(samples))
	var sumX, sumY float64
	for _, sample := range samples {
		if !sample.IsFinite() {
			continue
		}
		finite = append(finite, sample)
		sumX += sample.X
		sumY += sample.Y
	}

	count = len(finite)
	if count == 0 {
		return
	}

	mean.X = sumX / float64(count)
	mean.Y = sumY / float64(count)
	if !covarianceEllipseFinite(mean.X) || !covarianceEllipseFinite(mean.Y) {
		return CovariancePoint{}, 0, 0, 0, count
	}

	if count < 2 {
		return
	}

	// Two-pass deviations from the mean: the standard textbook estimator, and
	// the form that keeps symmetric samples exactly symmetric.
	var m2x, m2y, covariance float64
	for _, sample := range finite {
		dx := sample.X - mean.X
		dy := sample.Y - mean.Y
		m2x += dx * dx
		m2y += dy * dy
		covariance += dx * dy
	}

	denominator := float64(count - 1)
	xx = m2x / denominator
	xy = covariance / denominator
	yy = m2y / denominator
	if !covarianceEllipseFinite(xx) {
		xx = 0
	}
	if !covarianceEllipseFinite(xy) {
		xy = 0
	}
	if !covarianceEllipseFinite(yy) {
		yy = 0
	}
	return
}

func covarianceEllipseFinite(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}

func covarianceEllipseNormalizeScale(scale float64) float64 {
	if !covarianceEllipseFinite(scale) || scale == 0 {
		return DefaultCovarianceEllipseScale
	}
	return math.Abs(scale)
}

// covarianceEllipsePrincipalAngle returns the angle of the major eigenvector
// normalized to (-pi/2, pi/2].
func covarianceEllipsePrincipalAngle(xx, xy, yy, lambdaMajor float64) float64 {
	if lambdaMajor == 0 {
		return 0
	}

	if xy == 0 {
		// Axis aligned. For exactly equal eigenvalues this deliberately picks
		// the +X axis so equal semi-axes are reported as axis aligned.
		if xx >= yy {
			return 0
		}
		return _pi2
	}

	// An eigenvector for lambdaMajor is (xy, lambdaMajor-xx); the alternative
	// (lambdaMajor-yy, xy) is numerically equivalent but use it if the first
	// degenerates.
	vx, vy := xy, lambdaMajor-xx
	if vx == 0 && vy == 0 {
		vx, vy = lambdaMajor-yy, xy
	}
	if vx == 0 && vy == 0 {
		return 0
	}

	angle := math.Atan2(vy, vx)
	// An axis is defined modulo pi; fold into (-pi/2, pi/2].
	for angle > _pi2 {
		angle -= math.Pi
	}
	for angle <= -_pi2 {
		angle += math.Pi
	}
	return angle
}
