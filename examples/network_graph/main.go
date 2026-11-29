package main

//go:generate go run main.go

import (
	"os"

	"github.com/wcharczuk/go-chart/v2"
)

func main() {
	graph := chart.NetworkGraph{
		Title:  "Task Dependencies",
		Width:  800,
		Height: 500,
		Seed:   42,

		Background: chart.Style{
			Padding: chart.Box{
				Top:    40,
				Left:   20,
				Right:  20,
				Bottom: 20,
			},
		},
		Nodes: []chart.NetworkGraphNode{
			{ID: "compile", Label: "compile"},
			{ID: "lint", Label: "lint"},
			{ID: "test", Label: "test"},
			{ID: "package", Label: "package"},
			{ID: "docs", Label: "docs"},
			{ID: "deploy", Label: "deploy", Fixed: true, X: 0.92, Y: 0.88},
		},
		Edges: []chart.NetworkGraphEdge{
			{From: "compile", To: "lint"},
			{From: "compile", To: "test"},
			{From: "lint", To: "package"},
			{From: "test", To: "package"},
			{From: "package", To: "docs"},
			{From: "package", To: "deploy"},
			{From: "test", To: "test", Label: "retry"},
			{From: "deploy", To: "compile", Label: "rollback"},
		},
	}

	f, err := os.Create("output.png")
	if err != nil {
		panic(err)
	}
	defer f.Close()

	if err := graph.Render(chart.PNG, f); err != nil {
		panic(err)
	}
}
