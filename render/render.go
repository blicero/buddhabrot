// /home/krylon/go/src/github.com/blicero/buddhabrot/render/render.go
// -*- mode: go; coding: utf-8; -*-
// Created on 28. 11. 2026 by Benjamin Walkenhorst
// (c) 2026 Benjamin Walkenhorst
// Time-stamp: <2026-12-14 12:44:58 krylon>

package render

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"log"
	"math/rand"
	"os"

	"github.com/blicero/buddhabrot/common"
	"github.com/blicero/buddhabrot/logdomain"
	"github.com/blicero/buddhabrot/render/rendermode"
	"github.com/blicero/krylib"
)

const (
	maxAbs  = 4.0
	maxIter = 512
)

// Spec contains the settings for rendering the Mandelbrot set.
type Spec struct {
	log        *log.Logger
	Xmin       float32
	Xmax       float32
	Ymin       float32
	Ymax       float32
	Xstep      float32
	Ystep      float32
	Resolution [2]int
	ParCnt     int
	Mode       rendermode.Mode
}

// NewSpec creates a new image specification.
func NewSpec(area [2][2]float32, res [2]int, mode rendermode.Mode) (*Spec, error) {
	var err error
	var spec = &Spec{
		Xmin:       area[0][0],
		Xmax:       area[0][1],
		Ymin:       area[1][0],
		Ymax:       area[1][1],
		Resolution: res,
		Mode:       mode,
	}

	if spec.log, err = common.GetLoggerStdout(logdomain.Render); err != nil {
		return nil, err
	}

	spec.Xstep = (spec.Xmax - spec.Xmin) / float32(spec.Resolution[0])
	spec.Ystep = (spec.Ymax - spec.Ymin) / float32(spec.Resolution[1])

	return spec, nil
} // func NewSpec(area [2][2]float32, res [2]int, mode rendermode.Mode) (*RenderSpec, error)

// RenderImage renders the image and saves it to the file at <output>.
func (rs *Spec) RenderImage(output string) error {
	var pic [][]int

	switch rs.Mode {
	case rendermode.Mandelbrot:
		if rs.ParCnt > 0 {
			pic = rs.RenderPicMandelbrotParallel()
		} else {
			pic = rs.RenderPicMandelbrot()
		}
	default:
		return krylib.ErrNotImplemented
	}

	var (
		err    error
		fh     *os.File
		rect   = image.Rect(0, 0, rs.Resolution[0], rs.Resolution[1])
		img    = image.NewRGBA(rect)
		colors = make([]color.RGBA, maxIter)
	)

	// First, we prepare the color palette.
	colors[0] = color.RGBA{0, 0, 0, 255}

	for i := 1; i < maxIter; i++ {
		var r, g, b uint8
		r = uint8(rand.Intn(256))
		g = uint8(rand.Intn(256))
		b = uint8(rand.Intn(256))
		colors[i] = color.RGBA{r, g, b, 255}
	}

	// Next, we generate the image from the raw data:
	for x := range rs.Resolution[0] {
		for y := range rs.Resolution[1] {
			if x >= len(pic[y]) {
				err = fmt.Errorf("x (%d) >= %d",
					x,
					len(pic[y]))
				rs.log.Printf("[ERROR] %s\n", err.Error())
				// return err
			} else if y >= len(pic) {
				err = fmt.Errorf("y (%d) >= %d",
					y,
					len(pic[x]))
				rs.log.Printf("[ERROR] %s\n", err.Error())
				// return err
			} else {
				img.SetRGBA(x, y, colors[pic[y][x]])
			}
		}
	}

	if fh, err = os.Create(output); err != nil {
		return err
	}

	defer fh.Close() // nolint: errcheck

	if err = png.Encode(fh, img); err != nil {
		return err
	}

	return nil
} // func (rs *RenderSpec) RenderImage(output string) error
