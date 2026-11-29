package main

//go:generate go run main.go

import (
	"os"

	chart "github.com/wcharczuk/go-chart/v2"
)

func main() {
	// Two batches of measurements. Their means are close, but the tails differ;
	// the Q-Q plot shows the upper quantiles pulling away from the y = x line.
	reference := []float64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	candidate := []float64{1.1, 1.9, 3.2, 3.8, 5.1, 5.9, 7.4, 8.1, 10.2, 12.5}

	graph := chart.QQChart{
		Title:      "Q-Q comparison",
		XAxisName:  "reference batch",
		YAxisName:  "candidate batch",
		XValues:    reference,
		YValues:    candidate,
		Width:      1024,
		Height:     400,
		PointStyle: chart.Style{DotWidth: 4},
	}

	f, _ := os.Create("output.png")
	defer f.Close()
	graph.Render(chart.PNG, f)
}
