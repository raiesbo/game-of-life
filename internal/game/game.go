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

// NewGame returns a branch new game instances with a fresh board.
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

// ToggleCell switches the state of a cell.
func (g *Game) ToggleCell(i, j int) {
	g.Board[i][j] = !g.Board[i][j]
	if g.Board[i][j] {
		g.Population++
	} else {
		g.Population--
	}
}

// checkIsAlive counts the number of alive neighbours and checks whether the selected cell should be alive, or not.
func (g *Game) checkIsAlive(i, j int) bool {
	count := 0

	neighbours := [][]int{
		{-1, -1}, {-1, 0}, {-1, 1},
		{0, -1}, {0, 1},
		{1, -1}, {1, 0}, {1, 1},
	}

	for _, n := range neighbours {
		nRow := i + n[0]
		nCol := j + n[1]

		if nRow >= 0 &&
			nRow < len(g.Board) &&
			nCol >= 0 &&
			nCol < len(g.Board[nRow]) &&
			g.Board[nRow][nCol] {
			count++
		}
	}

	isCellAlive := g.Board[i][j]
	return count == 3 || count == 2 && isCellAlive
}

// NextGeneration calculates the next generations state of all the cells and updates the board.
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

// Start starts the game automatically updating the Board every half a second.
func (g *Game) Start(callback func()) {
	g.active = true
	g.OgBoard = g.Board

	for g.active && g.Population > 0 {
		g.NextGeneration()
		callback()
		time.Sleep(500 * time.Millisecond)
	}
}

// Stop pauses the game automatic update.
func (g *Game) Stop() {
	g.active = false
}

// Reset updates the board to the original state before starting it.
func (g *Game) Reset() {
	g.Board = g.OgBoard
	g.Generations = 0
	g.Population = 0
}

// Clear removes all the data and regenerates the board.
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
