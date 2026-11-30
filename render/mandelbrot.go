// /home/krylon/go/src/github.com/blicero/buddhabrot/render/mandelbrot.go
// -*- mode: go; coding: utf-8; -*-
// Created on 30. 11. 2026 by Benjamin Walkenhorst
// (c) 2026 Benjamin Walkenhorst
// Time-stamp: <2026-11-30 08:13:32 krylon>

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

func (rs *RenderSpec) renderRow(i int) []int {
	var (
		row     = make([]int, rs.Resolution[0])
		xoffset = rs.Xmin + rs.Xstep*float32(i)
	)
} // func (rs *RenderSpec) renderRow(i int) []int
