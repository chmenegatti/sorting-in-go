package main

import (
	"gonum.org/v1/plot"
	"gonum.org/v1/plot/plotter"
	"gonum.org/v1/plot/plotutil"
	"gonum.org/v1/plot/vg"
)

func main() {
	// Dados extraídos do benchmark
	algorithms := []string{"GoSort", "QuickSort", "HeapSort", "RadixSort", "MergeSort", "SelectionSort", "BubbleSort"}
	sizes := []float64{1000, 10000, 100000}

	timeData := map[string][]float64{
		"GoSort":        {38803, 480191, 5550075},
		"QuickSort":     {44488, 536138, 5885818},
		"HeapSort":      {62285, 781395, 10374566},
		"RadixSort":     {23944, 300829, 4351613},
		"MergeSort":     {83554, 1004449, 14090905},
		"SelectionSort": {361685, 28804583, 2829535450},
		"BubbleSort":    {563375, 59831045, 11798598946},
	}

	p := plot.New()
	p.Title.Text = "Benchmark de Algoritmos de Ordenação (ns/op)"
	p.X.Label.Text = "Tamanho do array"
	p.Y.Label.Text = "Tempo (ns/op)"
	p.Y.Scale = plot.LogScale{}
	p.Y.Tick.Marker = plot.LogTicks{}

	for i, alg := range algorithms {
		pts := make(plotter.XYs, len(sizes))
		for j, size := range sizes {
			pts[j].X = size
			pts[j].Y = timeData[alg][j]
		}
		line, err := plotter.NewLine(pts)
		if err != nil {
			panic(err)
		}
		line.Color = plotutil.Color(i)
		p.Add(line)
		p.Legend.Add(alg, line)
	}

	p.Add(plotter.NewGrid())
	if err := p.Save(8*vg.Inch, 6*vg.Inch, "benchmark_sorting.png"); err != nil {
		panic(err)
	}
}
