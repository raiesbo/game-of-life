# Conway's Game of Life

Personal implementation of the famous game in Go.

## Game Rules:

- Any alive cell with fewer than 2 neighboring live cells dies due to underpopulation.
- Any alive cell with 2 or 3 neighboring live cells survives to the next generation.
- Any alive cell with more than 3 neighboring live cells dies due to overpopulation.
- Any dead cell with exactly 3 neighboring live cells becomes alive by reproduction.

## Quick Start:
Follow these steps to get the project running on your computer:

1. Ensure you have Golang installed locally.
2. Run `go install` to set up the project.
3. Start the game with `go run .`.
