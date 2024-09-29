# Conway's Game of Life

Personal implementation of the famous game in Go.

### Game rules:

- Any live cell in contact with fewer than 2 alive cells dies by underpopulation.
- Any live cell in contact by two or three alive cells lives on to the next generation.
- Any live cell in contact with more than 3 alive cells dies by overpopulation.
- Any dead cell surrounded by exactly 3 alive cells lives by reproduction.

### Quick start:

Quick give to start the project and enjoy the game in your own computer:
1. Have golang installed locally
2. Run `go install`
3. Start `go run .`
