// /home/krylon/go/src/github.com/blicero/buddhabrot/render/mandelbrot.go
// -*- mode: go; coding: utf-8; -*-
// Created on 30. 11. 2026 by Benjamin Walkenhorst
// (c) 2026 Benjamin Walkenhorst
// Time-stamp: <2026-12-14 13:00:05 krylon>

package render

import (
	"math/cmplx"
	"sync"
)

func calcPtMandelbrot(pt complex64) int {
	var (
		p0 = complex128(pt)
		c  = p0
	)

	for i := range maxIter {
		c = c*c + p0
		if cmplx.Abs(c) > maxAbs {
			return i
		}
	}

	return 0
} // func calcPtMandelbrot(x, y float32) int

// CalcRowMandelbrot renders one line of the image.
func (rs *Spec) CalcRowMandelbrot(i int) []int {
	var (
		row     = make([]int, rs.Resolution[0])
		yoffset = rs.Ymin + rs.Ystep*float32(i)
		pt      = complex(rs.Xmin, yoffset)
		step    = complex(rs.Xstep, 0)
	)

	for n := 0; n < rs.Resolution[0]; n++ {
		row[n] = calcPtMandelbrot(pt)
		pt += step
	}

	return row
} // func (rs *RenderSpec) RenderRowMandelbrot(i int) []int

// RenderPicMandelbrot renders the Mandelbrot set.
func (rs *Spec) RenderPicMandelbrot() [][]int {
	var pic = make([][]int, rs.Resolution[1])

	for i := 0; i < rs.Resolution[1]; i++ {
		pic[i] = rs.CalcRowMandelbrot(i)
	}

	return pic
} // func (rs *RenderSpec) RenderPicMandelbrot() [][]int

// type picRow struct {
// 	rownum int
// 	data   []int
// }

// RenderPicMandelbrotParallel renders the Mandelbrot set using multiple
// goroutines, hence spreading the work across multiple CPUs, where available.
func (rs *Spec) RenderPicMandelbrotParallel() [][]int {
	var (
		wg  sync.WaitGroup
		pic = make([][]int, rs.Resolution[1])
	)

	for i := 0; i < rs.Resolution[1]; i++ {
		wg.Go(func() { pic[i] = rs.CalcRowMandelbrot(i) })
	}

	wg.Wait()

	return pic
	// var (
	// 	wg        sync.WaitGroup
	// 	chunkSize = rs.Resolution[1] / rs.ParCnt
	// 	pic       = make([][]int, rs.Resolution[1])
	// 	rowQ      = make(chan picRow, rs.ParCnt)
	// )

	// for i := range rs.ParCnt {
	// 	wg.Add(1)
	// 	go rs.renderPicMandelbrotParallelWorker(i, i+chunkSize, rowQ, &wg)
	// }

	// go func() {
	// 	wg.Wait()
	// 	close(rowQ)
	// }()

	// for pr := range rowQ {
	// 	pic[pr.rownum] = pr.data
	// }

	// return pic
} // func (rs *Spec) RenderPicMandelbrotParallel() [][]int

// func (rs *Spec) renderPicMandelbrotParallelWorker(i, j int, rowQ chan<- picRow, wg *sync.WaitGroup) {
// 	defer wg.Done()

// 	for r := i; r < j; r++ {
// 		var row = picRow{
// 			rownum: r,
// 			data:   rs.CalcRowMandelbrot(r),
// 		}

// 		rowQ <- row
// 	}
// } // func (rs *Spec) renderPicMandelbrotParallelWorker(i, j int, rowQ chan<- picRow)
