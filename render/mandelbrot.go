// /home/krylon/go/src/github.com/blicero/buddhabrot/render/mandelbrot.go
// -*- mode: go; coding: utf-8; -*-
// Created on 30. 11. 2026 by Benjamin Walkenhorst
// (c) 2026 Benjamin Walkenhorst
// Time-stamp: <2026-11-30 13:46:42 krylon>

package render

import "math/cmplx"

func calcPtMandelbrot(pt complex64) int {
	var (
		p0 = complex128(pt)
		c  = p0
	)

	for i := 0; i < maxIter; i++ {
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
