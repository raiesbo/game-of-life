package game

import (
	"time"
)

type Game struct {
	OgBoard     [][]bool
	Board       [][]bool
	Generations int
	Population  int
	numRows     int
	numColumns  int
	active      bool
}

func NewGame(numRows int, numColumns int) *Game {
	board := make([][]bool, numRows)

	for row := range board {
		board[row] = make([]bool, numColumns)
	}

	return &Game{
		OgBoard:     board,
		Board:       board,
		Generations: 0,
		Population:  0,
		numRows:     numRows,
		numColumns:  numColumns,
	}
}

func (g *Game) SetAlive(i int, j int) {
	g.Board[i][j] = true
	g.Population++
}

func (g *Game) SetNotAlive(i int, j int) {
	g.Board[i][j] = false
	g.Population--
}

func (g *Game) ToggleCell(i int, j int) {
	if g.Board[i][j] {
		g.Board[i][j] = false
		g.Population--
	} else {
		g.Board[i][j] = true
		g.Population++
	}
}

func (g *Game) checkIsAlive(i int, j int) bool {
	count := 0

	// Row above.
	if i > 0 {
		if j > 0 {
			// Top left corner.
			if alive := g.Board[i-1][j-1]; alive {
				count++
			}
		}

		// Top cell.
		if alive := g.Board[i-1][j]; alive {
			count++
		}

		// Top right cell.
		if j < g.numColumns-1 {
			if alive := g.Board[i-1][j+1]; alive {
				count++
			}
		}
	}

	if j > 0 {
		// Left cell.
		if alive := g.Board[i][j-1]; alive {
			count++
		}
	}

	if j < g.numColumns-1 {
		// Right cell.
		if alive := g.Board[i][j+1]; alive {
			count++
		}
	}

	if i < g.numRows-1 {
		if j > 0 {
			// Bottom left corner cell.
			if alive := g.Board[i+1][j-1]; alive {
				count++
			}
		}

		// Bottom cell.
		if alive := g.Board[i+1][j]; alive {
			count++
		}

		if j < g.numColumns-1 {
			// Bottom right corner cell.
			if alive := g.Board[i+1][j+1]; alive {
				count++
			}
		}
	}

	isCurrentAlive := g.Board[i][j]

	return count == 3 || isCurrentAlive && count == 2
}

func (g *Game) NextGeneration() {
	newPopulation := 0
	newGen := make([][]bool, g.numRows)

	for row := range newGen {
		newGen[row] = make([]bool, g.numColumns)
	}

	for row := range g.Board {
		for column := range g.Board[row] {
			if isAlive := g.checkIsAlive(row, column); isAlive {
				newGen[row][column] = true
				newPopulation++
			}
		}
	}

	g.Board = newGen
	g.Population = newPopulation
	g.Generations++
}

func (g *Game) Start(callback func()) {
	g.active = true
	g.OgBoard = g.Board

	for g.active && g.Population > 0 {
		g.NextGeneration()
		callback()
		time.Sleep(500 * time.Millisecond)
	}
}

func (g *Game) Stop() {
	g.active = false
}

func (g *Game) Reset() {
	g.Board = g.OgBoard
	g.Generations = 0
	g.Population = 0
}

func (g *Game) Clear() {
	board := make([][]bool, g.numRows)

	for row := range board {
		board[row] = make([]bool, g.numColumns)
	}

	g.Board = board
	g.OgBoard = board
	g.Generations = 0
	g.Population = 0
}
