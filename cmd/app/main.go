package main

import (
	"log"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/raiesbo/game-of-life/internal/game"
)

const (
	CELL_SIDE = 20
	SCREEN_W  = 640
	SCREEN_H  = 480
)

type Application struct {
	game  *game.Game
	cells []*Cell
}

func (app *Application) Update() error {
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		x, y := ebiten.CursorPosition()
		i := int(math.Ceil(float64(y / CELL_SIDE)))
		j := int(math.Ceil(float64(x / CELL_SIDE)))
		app.game.Board[i][j] = !app.game.Board[i][j]
	}

	return nil
}

func (app *Application) Draw(screen *ebiten.Image) {
	for i, row := range app.game.Board {
		for j, isAlive := range row {
			cell := NewCell(j*CELL_SIDE, i*CELL_SIDE, isAlive)
			cell.Draw(screen)
			app.cells = append(app.cells, cell)
		}
	}
}

func (app *Application) Layout(outsideWidth, outsideHeight int) (screenWidth, screenHeight int) {
	return outsideWidth, outsideHeight
}

func main() {
	ebiten.SetWindowSize(SCREEN_W, SCREEN_H)
	ebiten.SetWindowTitle("Game of Life")

	app := &Application{
		cells: []*Cell{},
		game:  game.NewGame(SCREEN_H/CELL_SIDE, SCREEN_W/CELL_SIDE),
	}

	if err := ebiten.RunGame(app); err != nil {
		log.Fatal(err)
	}
}
