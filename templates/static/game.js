let ws = new WebSocket("/ws");

const startBtn = document.querySelector("#start-btn");
const genNumber = document.querySelector("#gen-number");
const popNumber = document.querySelector("#pop-number");
const canvasContainer = document.querySelector("#canvas-container");
const canvas = document.querySelector("canvas");

let isGameOn = false;
let board = [];
let population = 0;
let generation = 0;

let boardHeight = 0;
let boardWidth = 0;

const { width, height } = canvasContainer.getBoundingClientRect();

let numColumns = Math.floor(width / 20);
const cellWidth = width / numColumns;
const numRows = Math.floor(height / cellWidth);

ws.onopen = () => {
  // Send the initial values to created the board when opening the connection.
  ws.send(JSON.stringify({ type: "init", numColumns, numRows }));
};

onresize = () => {
  // Update canvas when resizing the viewport.
  const { width, height } = canvasContainer.getBoundingClientRect();
  let numColumns = Math.floor(width / 20);
  const cellWidth = width / numColumns;
  const numRows = Math.floor(height / cellWidth);

  ws.send(JSON.stringify({ type: "init", numColumns, numRows }));
};

const drawBoard = (board) => {
  const c = canvas.getContext("2d");
  c.clearRect(0, 0, canvas.width, canvas.height);

  for (let i = 0; i < board.length; i++) {
    for (let j = 0; j < board[i].length; j++) {
      const x = j * cellWidth + 0.5;
      const y = i * cellWidth + 0.5;
      const w = cellWidth - 1;
      const h = cellWidth - 1;

      if (board[i][j]) {
        c.fillRect(j * cellWidth, i * cellWidth, cellWidth, cellWidth);
      } else {
        c.lineWidth = 0.2;
        c.strokeStyle = "#AAA";
        c.strokeRect(x, y, w, h);
      }
    }
  }
};

canvas.addEventListener("click", (e) => {
  if (isGameOn) return;

  const rect = canvas.getBoundingClientRect();
  const x = e.clientX - rect.left;
  const y = e.clientY - rect.top;

  const i = Math.ceil(x / cellWidth) - 1;
  const j = Math.ceil(y / cellWidth) - 1;

  ws.send(JSON.stringify({ type: "update", x: j, y: i }));
});

ws.addEventListener("message", (message) => {
  const {
    type,
    board: newBoard,
    population: newPop,
    generation: newGen,
  } = JSON.parse(message.data);

  population = newPop;
  generation = newGen;
  board = newBoard;

  if (type === "init") {
    boardHeight = board.length * cellWidth;
    boardWidth = board.at(0).length * cellWidth;

    canvas.height = boardHeight;
    canvas.width = boardWidth;
  } else if (type === "stop" || type === "reset") {
    isGameOn = false;
    startBtn.innerHTML = "Start";
  }

  drawBoard(board);
  popNumber.innerHTML = population;
  genNumber.innerHTML = generation;
});

startBtn.addEventListener("click", () => {
  if (isGameOn) {
    ws.send(JSON.stringify({ type: "stop" }));
    isGameOn = false;
    startBtn.innerHTML = "Start";
  } else {
    ws.send(JSON.stringify({ type: "start" }));
    isGameOn = true;
    startBtn.innerHTML = "Stop";
  }
});

document
  .querySelector("#reset-btn")
  .addEventListener("click", () => ws.send(JSON.stringify({ type: "reset" })));

document
  .querySelector("#next-btn")
  .addEventListener("click", () => ws.send(JSON.stringify({ type: "next" })));
