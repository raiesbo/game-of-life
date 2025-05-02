package main

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
)

var (
	runnerImage *ebiten.Image
)

type Cell struct {
	X       int
	Y       int
	IsAlive bool
}

func NewCell(x, y int, isAlive bool) *Cell {
	return &Cell{
		X:       x,
		Y:       y,
		IsAlive: isAlive,
	}
}

func (c *Cell) Draw(screen *ebiten.Image) {
	var cellColor color.Color

	if c.IsAlive {
		cellColor = color.White
	} else {
		cellColor = color.Black
	}

	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(float64(c.X), float64(c.Y))

	image := ebiten.NewImage(CELL_SIDE, CELL_SIDE)
	image.Fill(cellColor)
	screen.DrawImage(image, op)
}

func (c *Cell) Update() error {

	return nil
}
