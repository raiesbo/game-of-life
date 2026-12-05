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

## Quick Start

Follow these steps to run the project on your computer:

1. Ensure you have [Go](https://go.dev/) installed locally.
2. Run `go install` to set up the project.
3. Start the game:
    - **Web app**: Run `go run cmd/web/*.go` and visit [http://localhost:4040/](http://localhost:4040/).
    - **Desktop app**: Run `go run cmd/app/*.go`.

## Details

The project is divided into two separate applications: a web application and a desktop application. Both share the same core game logic.

![Architecture](./resources/app-architecture.png)

### Web Version

The web application is a web page that runs the fundamental JavaScript code required to interact with the Go web server. When the client connects, the connection is upgraded to a WebSocket. From that point on, all interactions between the user and the game logic on the server happen through message exchanges.

![Gameplay Demo](./resources/web-gameplay.gif)

### Desktop Version

TBD

## Technologies Used

- **Go**
  - Core game package
  - [Ebitengine](https://ebitengine.org/) game engine
  - HTTP server with WebSocket support
- **HTML**
- **CSS**
- **JavaScript**
  - WebSocket-based HTTP client
  - Event listeners for user interaction
