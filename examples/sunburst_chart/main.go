package main

//go:generate go run main.go

import (
	"os"

	"github.com/wcharczuk/go-chart/v2"
)

func main() {
	// A resource bundle hierarchy: the root's ring is the whole bundle, each
	// branch is a top level directory, and each branch's children are the
	// files in that directory. Sector angles come from leaf sizes.
	root := chart.SunburstNode{
		Name: "resources",
		Children: []chart.SunburstNode{
			{Name: "images", Children: []chart.SunburstNode{
				{Name: "png", Value: 40},
				{Name: "jpg", Value: 25},
				{Name: "svg", Value: 10},
			}},
			{Name: "audio", Children: []chart.SunburstNode{
				{Name: "sfx", Value: 15},
				{Name: "music", Value: 20},
			}},
			{Name: "fonts", Children: []chart.SunburstNode{
				{Name: "ttf", Value: 8},
				{Name: "otf", Value: 4},
			}},
		},
	}

	sunburst := chart.SunburstChart{
		Title:  "Resource bundle by directory",
		Width:  640,
		Height: 640,
		Root:   root,
		LabelStyle: chart.Style{
			FontSize: 12,
		},
	}

	f, _ := os.Create("output.png")
	defer f.Close()
	sunburst.Render(chart.PNG, f)

	// The SVG output uses the same layout, so the hierarchy matches the PNG.
	g, _ := os.Create("reg.svg")
	defer g.Close()
	sunburst.Render(chart.SVG, g)
}
