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
