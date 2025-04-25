const ws = new WebSocket("/ws");

const startBtn = document.querySelector("#start-btn");
const resetBtn = document.querySelector("#reset-btn");
const genNumber = document.querySelector("#gen-number");
const popNumber = document.querySelector("#pop-number");
const canvas = document.querySelector("canvas");

const cellWidth = 25;

let isGameOn = false;
let board = [];
let population = 0;
let generation = 0;

let boardHeight = 0;
let boardWidth = 0;

const c = canvas.getContext("2d");

const drawBoard = (board) => {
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
        c.lineWidth = 0.3;
        c.strokeStyle = "#999999";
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

    drawBoard(board);
  } else if (type === "next" || type === "update") {
    drawBoard(board);
  }

  popNumber.innerHTML = population;
  genNumber.innerHTML = generation;
});

const start = async () => {
  while (isGameOn && population) {
    ws.send(JSON.stringify({ type: "next" }));
    await new Promise((r) => setTimeout(r, 300));
  }

  isGameOn = false;
  startBtn.innerHTML = "Start";
};

startBtn.addEventListener("click", () => {
  if (isGameOn) {
    isGameOn = false;
    startBtn.innerHTML = "Start";
  } else {
    isGameOn = true;
    startBtn.innerHTML = "Stop";
    start();
  }
});

resetBtn.addEventListener("click", () => {
  isGameOn = false;
  startBtn.innerHTML = "Start";
  ws.send(JSON.stringify({ type: "reset" }));
});
