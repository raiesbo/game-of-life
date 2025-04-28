# Conway's Game of Life

This is my personal implementation of the famous [Game of Life](https://en.wikipedia.org/wiki/Conway%27s_Game_of_Life),
created by [John Horton Conway](https://en.wikipedia.org/wiki/John_Horton_Conway),
developed in Go.

The game is a zero-player simulation consisting of a grid of cells of any size. Based on a simple set of rules
described below and an initial state, the grid evolves autonomously, simulating a life system.

## Game Rules:

- Any live cell with fewer than 2 neighboring live cells dies due to underpopulation.
- Any live cell with 2 or 3 neighboring live cells survives to the next generation.
- Any live cell with more than 3 neighboring live cells dies due to overpopulation.
- Any dead cell with exactly 3 neighboring live cells becomes alive by reproduction.

## Quick Start:

Follow these steps to run the project on your computer:

1. Ensure you have [Go](https://go.dev/) installed locally.
2. Run `go install` to set up the project.
3. Start the game:
  - Web version: `go run cmd/web/*go` and visit `http://localhost:4040/`.
  - More to come...
