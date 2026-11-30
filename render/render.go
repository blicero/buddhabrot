// /home/krylon/go/src/github.com/blicero/buddhabrot/render/render.go
// -*- mode: go; coding: utf-8; -*-
// Created on 28. 11. 2026 by Benjamin Walkenhorst
// (c) 2026 Benjamin Walkenhorst
// Time-stamp: <2026-11-30 08:12:15 krylon>

package render

import "github.com/blicero/buddhabrot/render/rendermode"

const (
	maxAbs  = 4.0
	maxIter = 512
)

// RenderSpec contains the settings for rendering the Mandelbrot set.
type RenderSpec struct {
	Xmin       float32
	Xmax       float32
	Ymin       float32
	Ymax       float32
	Xstep      float32
	Ystep      float32
	Resolution [2]int
	Mode       rendermode.Mode
}

func NewSpec(area [2][2]float32, res [2]int, mode rendermode.Mode) *RenderSpec {
	var spec = &RenderSpec{
		Xmin:       area[0][0],
		Xmax:       area[0][1],
		Ymin:       area[1][0],
		Ymax:       area[1][1],
		Resolution: res,
		Mode:       mode,
	}

	spec.Xstep = (spec.Xmax - spec.Xmin) / float32(spec.Resolution[0])
	spec.Ystep = (spec.Ymax - spec.Ymin) / float32(spec.Resolution[1])

	return spec
} // func NewSpec(area [2][2]float32, res [2]int, mode rendermode.Mode) *RenderSpec
