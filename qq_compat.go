package chart

// This file contains additional exported spellings for the quantile-quantile
// feature. The canonical API lives in qq_series.go and qq_chart.go; every
// declaration here is a thin alias or wrapper over that implementation.

// QuantileQuantileSeries is a naming alias for QQSeries.
type QuantileQuantileSeries = QQSeries

// QuantileSeries is a naming alias for QQSeries.
type QuantileSeries = QQSeries

// QQPlotSeries is a naming alias for QQSeries.
type QQPlotSeries = QQSeries

// QQReferenceLineSeries is a naming alias for QQReferenceSeries.
type QQReferenceLineSeries = QQReferenceSeries

// QQIdentitySeries is a naming alias for QQReferenceSeries.
type QQIdentitySeries = QQReferenceSeries

// IdentityLineSeries is a naming alias for QQReferenceSeries.
type IdentityLineSeries = QQReferenceSeries

// EqualityLineSeries is a naming alias for QQReferenceSeries.
type EqualityLineSeries = QQReferenceSeries

// QuantileQuantileChart is a naming alias for QQChart.
type QuantileQuantileChart = QQChart

// QuantileChart is a naming alias for QQChart.
type QuantileChart = QQChart

// QQPlot is a naming alias for QQChart.
type QQPlot = QQChart

// QuantilePairs is an alias for ComputeQQPoints.
func QuantilePairs(xValues, yValues []float64) []QQPoint {
	return ComputeQQPoints(xValues, yValues)
}

// ComputeQuantilePairs is an alias for ComputeQQPoints.
func ComputeQuantilePairs(xValues, yValues []float64) []QQPoint {
	return ComputeQQPoints(xValues, yValues)
}

// ComputeQQPairs is an alias for ComputeQQPoints.
func ComputeQQPairs(xValues, yValues []float64) []QQPoint {
	return ComputeQQPoints(xValues, yValues)
}

// PairQuantiles is an alias for ComputeQQPoints.
func PairQuantiles(xValues, yValues []float64) []QQPoint {
	return ComputeQQPoints(xValues, yValues)
}

// HazenPlottingPosition is an alias for QQPlottingPosition.
func HazenPlottingPosition(index, count int) float64 {
	return QQPlottingPosition(index, count)
}

// PlottingPosition is an alias for QQPlottingPosition.
func PlottingPosition(index, count int) float64 {
	return QQPlottingPosition(index, count)
}

// SampleQuantile is an alias for EmpiricalQuantile.
func SampleQuantile(values []float64, p float64) float64 {
	return EmpiricalQuantile(values, p)
}

// FiniteValues returns the finite subset of a sample, preserving order.
func FiniteValues(values []float64) []float64 {
	return QQFiniteValues(values)
}

// QuantilePoints returns the paired points, computing them on first use.
func (qs *QQSeries) QuantilePoints() []QQPoint {
	return qs.Points()
}

// LinePoints returns the two reference line endpoints, computing them on first
// use.
func (rs *QQReferenceSeries) LinePoints() []QQPoint {
	return rs.Points()
}

// QQReferenceLine returns the two endpoints of the equality reference line for
// a given joint extent. The optional padding extends both endpoints
// symmetrically.
func QQReferenceLine(minValue, maxValue float64, padding ...float64) []QQPoint {
	if len(padding) > 0 {
		minValue -= padding[0]
		maxValue += padding[0]
	}
	return []QQPoint{
		{X: minValue, Y: minValue},
		{X: maxValue, Y: maxValue},
	}
}

// ComputeQQReferenceLine returns the equality reference line spanning the joint
// extent of the given points. The optional padding extends both endpoints
// symmetrically. An empty point set returns nil.
func ComputeQQReferenceLine(points []QQPoint, padding ...float64) []QQPoint {
	minValue, maxValue, ok := qqPointExtent(points)
	if !ok {
		return nil
	}
	return QQReferenceLine(minValue, maxValue, padding...)
}

func qqPointExtent(points []QQPoint) (minValue, maxValue float64, ok bool) {
	for _, point := range points {
		for _, value := range []float64{point.X, point.Y} {
			if !ok {
				minValue, maxValue, ok = value, value, true
				continue
			}
			if value < minValue {
				minValue = value
			}
			if value > maxValue {
				maxValue = value
			}
		}
	}
	return
}
