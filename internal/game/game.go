package game

import (
	"math/rand/v2"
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

// newBoard allocates an empty board with the given dimensions.
func newBoard(numRows, numColumns int) [][]bool {
	board := make([][]bool, numRows)
	for row := range board {
		board[row] = make([]bool, numColumns)
	}
	return board
}

// inBounds reports whether the given position exists on the board.
func (g *Game) inBounds(i, j int) bool {
	return i >= 0 && i < len(g.Board) && j >= 0 && j < len(g.Board[i])
}

// ToggleCell switches the state of a cell. Out of bounds positions are ignored.
func (g *Game) ToggleCell(i, j int) {
	if !g.inBounds(i, j) {
		return
	}
	g.SetCell(i, j, !g.Board[i][j])
}

// SetCell sets the state of a cell. Out of bounds positions are ignored.
func (g *Game) SetCell(i, j int, alive bool) {
	if !g.inBounds(i, j) || g.Board[i][j] == alive {
		return
	}
	g.Board[i][j] = alive
	if alive {
		g.Population++
	} else {
		g.Population--
	}
}

// Randomize fills a fresh board where each cell is alive with the given probability.
func (g *Game) Randomize(density float64) {
	board := newBoard(g.numRows, g.numColumns)
	population := 0
	for row := range board {
		for column := range board[row] {
			if rand.Float64() < density {
				board[row][column] = true
				population++
			}
		}
	}

	g.Board = board
	g.OgBoard = board
	g.Generations = 0
	g.Population = population
}

// Resize changes the board dimensions, keeping the cells that still fit.
func (g *Game) Resize(numRows, numColumns int) {
	resize := func(src [][]bool) [][]bool {
		dst := newBoard(numRows, numColumns)
		for row := range min(numRows, len(src)) {
			copy(dst[row], src[row])
		}
		return dst
	}

	g.Board = resize(g.Board)
	if g.Generations == 0 {
		// At generation 0 the original board is the current board.
		g.OgBoard = g.Board
	} else {
		g.OgBoard = resize(g.OgBoard)
	}
	g.numRows = numRows
	g.numColumns = numColumns
	g.Population = countPopulation(g.Board)
}

// countPopulation returns the number of alive cells on a board.
func countPopulation(board [][]bool) int {
	population := 0
	for _, row := range board {
		for _, alive := range row {
			if alive {
				population++
			}
		}
	}
	return population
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
	g.Population = countPopulation(g.Board)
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
