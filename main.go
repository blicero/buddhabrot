// /home/krylon/go/src/github.com/blicero/buddhabrot/main.go
// -*- mode: go; coding: utf-8; -*-
// Created on 24. 11. 2026 by Benjamin Walkenhorst
// (c) 2026 Benjamin Walkenhorst
// Time-stamp: <2026-12-14 12:06:02 krylon>

package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/blicero/buddhabrot/common"
	"github.com/blicero/buddhabrot/render"
	"github.com/blicero/buddhabrot/render/rendermode"
)

const (
	defaultResX = 3500
	defaultResY = 3000
	defaultXMin = -2.5
	defaultXMax = 1.0
	defaultYMin = -1.25
	defaultYMax = 1.75
	defaultPath = "mandelbrot.png"
	defaultMode = rendermode.Mandelbrot
)

func main() {
	fmt.Printf("%s %s\n",
		common.AppName,
		common.Version)

	var (
		x0, x1, y0, y1 float64
		resX, resY     int
		path, mode     string
		workerCnt      int
	)

	flag.IntVar(&resX, "resx", defaultResX, "X resolution of the image")
	flag.IntVar(&resY, "resy", defaultResY, "Y resolution of the image")
	flag.IntVar(&workerCnt, "workers", 0, "Number of workers for parallel rendering")
	flag.Float64Var(&x0, "xmin", defaultXMin, "Left margin")
	flag.Float64Var(&x1, "xmax", defaultXMax, "Right margin")
	flag.Float64Var(&y0, "ymin", defaultYMin, "Lower margin")
	flag.Float64Var(&y1, "ymax", defaultYMax, "Upper margin")
	flag.StringVar(&path, "path", defaultPath, "Path to save the image")
	flag.StringVar(&mode, "mode", defaultMode.String(), "render mode")
	flag.Parse()

	var (
		area = [2][2]float32{
			{float32(x0), float32(x1)},
			{float32(y0), float32(y1)},
		}
		res   = [2]int{resX, resY}
		rmode rendermode.Mode
	)

	switch strings.ToLower(mode) {
	case "mandelbrot":
		rmode = rendermode.Mandelbrot
	case "buddhabrot":
		rmode = rendermode.Buddhabrot
	case "nebulabrot", "nebula":
		rmode = rendermode.Nebulabrot
	default:
		fmt.Fprintf(
			os.Stderr,
			"Unknown rendermode %q\n",
			mode)
		os.Exit(1)
	}

	var (
		err  error
		spec *render.Spec
	)

	if spec, err = render.NewSpec(area, res, rmode); err != nil {
		fmt.Fprintf(
			os.Stderr,
			"Failed to create Spec: %s\n",
			err.Error())
		os.Exit(1)
	}

	spec.ParCnt = workerCnt

	if err = spec.RenderImage(path); err != nil {
		fmt.Fprintf(
			os.Stderr,
			"Failed to render %s to %s: %s\n",
			rmode,
			path,
			err.Error())
		os.Exit(1)
	}
} // func main()
