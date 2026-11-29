package main

//go:generate go run main.go

import (
	"math"
	"os"

	"github.com/wcharczuk/go-chart/v2"
)

// main renders a dense, 100k-sample sine wave. Decimation keeps the drawing
// and SVG path small while preserving the narrow spike at x=50,000.
func main() {
	const samples = 100000

	xs := make([]float64, samples)
	ys := make([]float64, samples)
	for i := 0; i < samples; i++ {
		xs[i] = float64(i)
		ys[i] = math.Sin(float64(i) / 500.0)
	}
	ys[50000] = 5.0 // a single-sample spike that must survive decimation

	graph := chart.Chart{
		Width:  800,
		Height: 300,
		Title:  "Dense line, decimated",
		Series: []chart.Series{
			chart.ContinuousSeries{
				Name:    "signal",
				XValues: xs,
				YValues: ys,
			},
		},
		DecimateLines: true,
	}

	f, _ := os.Create("output.png")
	defer f.Close()
	graph.Render(chart.PNG, f)
}
