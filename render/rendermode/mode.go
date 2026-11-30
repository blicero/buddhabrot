// /home/krylon/go/src/github.com/blicero/buddhabrot/render/rendermode/mode.go
// -*- mode: go; coding: utf-8; -*-
// Created on 28. 11. 2026 by Benjamin Walkenhorst
// (c) 2026 Benjamin Walkenhorst
// Time-stamp: <2026-11-28 20:55:31 krylon>

// Package rendermode provides symbolic constants to identify what type of
// image we want to render.
package rendermode

//go:generate stringer -type=Mode

// Mode defines what kind of image to render.
type Mode uint8

// Mandelbrot, Buddhabrot, and Nebulabrot are three ways of visualizing the
// same underlying set.
const (
	Mandelbrot Mode = iota
	Buddhabrot
	Nebulabrot
)
