package main

import (
	"fmt"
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
	g.SetAlive(0, 0)
	g.SetAlive(0, 1)
	g.SetAlive(1, 0)

	fmt.Println(g)

	isPositionAliv := g.CheckIsAlive(1, 1)
	if !isPositionAliv {
		t.Fatalf("Error: cell [%v][%v] should be alive, but it is not", 1, 1)
	}

	isPositionAlive2 := g.CheckIsAlive(4, 5)
	if isPositionAlive2 {
		t.Fatalf("Error: cell [%v][%v] should be dead, but it is not", 4, 5)
	}

	g.NextGeneration()
	fmt.Println(g)
}
