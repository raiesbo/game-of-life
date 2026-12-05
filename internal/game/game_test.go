package game

import (
	"testing"
)

func Test_Game(t *testing.T) {
	g := NewGame(5, 10)

	if len(g.Board) != 5 {
		t.Fatalf("Error: the heigh of the board should have been %v and got %v", 5, len(g.Board))
	}

	if len(g.Board[0]) != 10 {
		t.Fatalf("Error: the width of the board should have been %v, but got %v", 10, len(g.Board[0]))
	}

	// Start with the game
	g.ToggleCell(0, 0)
	g.ToggleCell(0, 1)
	g.ToggleCell(1, 0)

	isPositionAliv := g.checkIsAlive(1, 1)
	if !isPositionAliv {
		t.Fatalf("Error: cell [%v][%v] should be alive, but it is not", 1, 1)
	}

	isPositionAlive2 := g.checkIsAlive(4, 5)
	if isPositionAlive2 {
		t.Fatalf("Error: cell [%v][%v] should be dead, but it is not", 4, 5)
	}

	g.NextGeneration()
}

func Test_SetCell(t *testing.T) {
	g := NewGame(3, 3)

	g.SetCell(1, 1, true)
	g.SetCell(1, 1, true) // setting the same state twice must not double count
	if g.Population != 1 {
		t.Fatalf("expected population 1, got %v", g.Population)
	}

	g.SetCell(-1, 0, true)
	g.SetCell(3, 3, true)
	g.ToggleCell(5, 5)
	if g.Population != 1 {
		t.Fatalf("out of bounds cells should be ignored, got population %v", g.Population)
	}

	g.SetCell(1, 1, false)
	if g.Population != 0 || g.Board[1][1] {
		t.Fatalf("expected cell to be dead and population 0, got %v", g.Population)
	}
}

func Test_Reset(t *testing.T) {
	g := NewGame(5, 5)
	// Blinker
	g.SetCell(2, 1, true)
	g.SetCell(2, 2, true)
	g.SetCell(2, 3, true)

	g.NextGeneration()
	if g.Board[2][1] || !g.Board[1][2] {
		t.Fatalf("blinker should have rotated")
	}

	g.Reset()
	if g.Generations != 0 || g.Population != 3 || !g.Board[2][1] {
		t.Fatalf("reset should restore the original board, got generation %v population %v", g.Generations, g.Population)
	}
}

func Test_Resize(t *testing.T) {
	g := NewGame(4, 4)
	g.SetCell(0, 0, true)
	g.SetCell(3, 3, true)

	g.Resize(2, 6)
	if len(g.Board) != 2 || len(g.Board[0]) != 6 {
		t.Fatalf("unexpected board size %vx%v", len(g.Board), len(g.Board[0]))
	}
	if !g.Board[0][0] || g.Population != 1 {
		t.Fatalf("expected the fitting cell to be kept, got population %v", g.Population)
	}

	// Cells drawn after resizing must survive a reset.
	g.SetCell(1, 5, true)
	g.NextGeneration()
	g.Reset()
	if !g.Board[1][5] || g.Population != 2 {
		t.Fatalf("expected reset to restore cells drawn after resize, got population %v", g.Population)
	}
}

func Test_Randomize(t *testing.T) {
	g := NewGame(20, 20)
	g.Randomize(1)
	if g.Population != 400 {
		t.Fatalf("density 1 should fill the board, got population %v", g.Population)
	}
	g.Randomize(0)
	if g.Population != 0 {
		t.Fatalf("density 0 should empty the board, got population %v", g.Population)
	}
}
