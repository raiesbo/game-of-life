const ws = new WebSocket("/ws");

const cellWidth = 25;
const startBtn = document.querySelector("#start-btn");
const resetBtn = document.querySelector("#reset-btn");
const counterNumber = document.querySelector("#counter-number");
const canvas = document.querySelector("canvas");

let isGameOn = false;

let board = [];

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

  board[j][i] = !board[j][i];

  drawBoard(board);
});

ws.addEventListener("message", (message) => {
  const { Type, Board } = JSON.parse(message.data);

  console.log({ message, data: message.data });

  if (Type === "init") {
    board = Board;

    boardHeight = board.length * cellWidth;
    boardWidth = board.at(0).length * cellWidth;

    canvas.height = boardHeight;
    canvas.width = boardWidth;

    console.log({ board, Board });
    drawBoard(Board);
  }
});

startBtn.addEventListener("click", () => {
  if (isGameOn) {
    isGameOn = false;
    startBtn.innerHTML = "Start";
  } else {
    isGameOn = true;
    startBtn.innerHTML = "Stop";
  }
});
