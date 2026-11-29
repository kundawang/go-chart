package main

//go:generate go run main.go

import (
	"log"
	"os"

	"github.com/wcharczuk/go-chart/v2"
	"github.com/wcharczuk/go-chart/v2/drawing"
)

// A deterministic two dimensional sample. The points have similar centers but
// strongly correlated x/y error, so the covariance ellipse is visibly tilted
// and stretched along the correlation direction.
var (
	sampleX = []float64{-2.1, -1.4, -0.8, -0.3, 0.1, 0.4, 0.9, 1.5, 2.0, 2.4}
	sampleY = []float64{-2.4, -1.1, -1.6, 0.2, -0.4, 0.9, 0.5, 1.8, 1.2, 2.6}
)

func main() {
	scatter := chart.ContinuousSeries{
		Name: "samples",
		Style: chart.Style{
			StrokeWidth: chart.Disabled,
			DotColor:    chart.ColorBlue,
			DotWidth:    4,
		},
		XValues: sampleX,
		YValues: sampleY,
	}

	// The covariance ellipse is overlaid on the same data axes as the scatter.
	// Scale=2 draws the two standard deviation ellipse (about 86% of a normal
	// sample). The auto range grows to contain the whole ellipse.
	ellipse := chart.CovarianceEllipseSeries{
		Name: "covariance (2 sigma)",
		Style: chart.Style{
			StrokeColor: chart.ColorRed,
			StrokeWidth: 1.5,
			FillColor:   chart.ColorRed.WithAlpha(28),
		},
		XValues:     sampleX,
		YValues:     sampleY,
		Scale:       2.0,
		DrawSamples: true,
	}

	graph := chart.Chart{
		Title:  "Covariance ellipse",
		Width:  1024,
		Height: 512,
		Background: chart.Style{
			Padding: chart.Box{Top: 10, Left: 10, Right: 10, Bottom: 10},
		},
		Series: []chart.Series{
			scatter,
			ellipse,
		},
	}

	f, err := os.Create("output.png")
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()

	// A transparent background keeps the ellipse readable if the PNG is placed
	// on a dark surface.
	graph.Background.FillColor = drawing.ColorWhite
	if err := graph.Render(chart.PNG, f); err != nil {
		log.Fatal(err)
	}
}
