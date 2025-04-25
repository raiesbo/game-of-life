package game

import "time"

type Game struct {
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

	if i > 0 {
		if j > 0 {
			if val := g.Board[i-1][j-1]; val {
				count++
			}
		}

		if val := g.Board[i-1][j]; val {
			count++
		}

		if j < g.numColumns-1 {
			if val := g.Board[i-1][j+1]; val {
				count++
			}
		}
	}

	if j > 0 {
		if val := g.Board[i][j-1]; val {
			count++
		}
	}

	if j < g.numColumns-1 {
		if val := g.Board[i][j+1]; val {
			count++
		}
	}

	if i > g.numRows-1 {
		if j > 0 {
			if val := g.Board[i+1][j-1]; val {
				count++
			}
		}

		if val := g.Board[i+1][j]; val {
			count++
		}

		if j < g.numColumns-1 {
			if val := g.Board[i+1][j+1]; val {
				count++
			}
		}
	}

	isCurrentAlive := g.Board[i][j]

	return !isCurrentAlive && count == 3 || isCurrentAlive && (count == 2 || count == 3)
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

func (g *Game) Start() {
	g.active = true

	// It needs to be a goroutine to make it non-blocking
	for g.active {
		g.NextGeneration()
		time.Sleep(5 * time.Second)
	}
}

func (g *Game) Stop() {
	g.active = false
}

func (g *Game) Reset() {
	board := make([][]bool, g.numRows)

	for row := range board {
		board[row] = make([]bool, g.numColumns)
	}

	g.Board = board
	g.Generations = 0
	g.Population = 0
}
