(() => {
  "use strict";

  const $ = (selector) => document.querySelector(selector);

  const els = {
    container: $("#canvas-container"),
    canvas: $("#board"),
    spark: $("#sparkline"),
    gen: $("#gen-number"),
    pop: $("#pop-number"),
    start: $("#start-btn"),
    startLabel: $("#start-btn .start-label"),
    next: $("#next-btn"),
    reset: $("#reset-btn"),
    clear: $("#clear-btn"),
    random: $("#random-btn"),
    speed: $("#speed"),
    speedValue: $("#speed-value"),
    patterns: $("#patterns"),
    emptyHint: $("#empty-hint"),
    patternHint: $("#pattern-hint"),
    patternHintName: $("#pattern-hint-name"),
    status: $("#conn-status"),
    statusLabel: $("#conn-status .status-label"),
    theme: $("#theme-btn"),
    toast: $("#toast"),
  };

  const ctx = els.canvas.getContext("2d");
  const sparkCtx = els.spark.getContext("2d");

  // ---------- Patterns ----------
  const PATTERN_DEFS = [
    { name: "Glider", rows: [".O.", "..O", "OOO"] },
    { name: "Spaceship", rows: [".O..O", "O....", "O...O", "OOOO."] },
    { name: "R-pentomino", rows: [".OO", "OO.", ".O."] },
    { name: "Acorn", rows: [".O.....", "...O...", "OO..OOO"] },
    { name: "Diehard", rows: ["......O.", "OO......", ".O...OOO"] },
    {
      name: "Pulsar",
      rows: [
        "..OOO...OOO..",
        ".............",
        "O....O.O....O",
        "O....O.O....O",
        "O....O.O....O",
        "..OOO...OOO..",
        ".............",
        "..OOO...OOO..",
        "O....O.O....O",
        "O....O.O....O",
        "O....O.O....O",
        ".............",
        "..OOO...OOO..",
      ],
    },
    {
      name: "Glider gun",
      rows: [
        "........................O",
        "......................O.O",
        "............OO......OO............OO",
        "...........O...O....OO............OO",
        "OO........O.....O...OO",
        "OO........O...O.OO....O.O",
        "..........O.....O.......O",
        "...........O...O",
        "............OO",
      ],
    },
    { name: "Pentadecathlon", rows: ["..O....O..", "OO.OOOO.OO", "..O....O.."] },
  ];

  const PATTERNS = PATTERN_DEFS.map(({ name, rows }) => {
    const cells = [];
    rows.forEach((line, r) =>
      [...line].forEach((ch, c) => ch === "O" && cells.push([r, c])),
    );
    return {
      name,
      cells,
      height: rows.length,
      width: Math.max(...rows.map((line) => line.length)),
    };
  });

  // ---------- State ----------
  const state = {
    board: [],
    rows: 0,
    cols: 0,
    population: 0,
    generation: 0,
    running: false,
    connected: false,
    history: [],
    hover: null,
    paint: null,
    pattern: null,
  };

  let cell = cellSize();
  let colors = readColors();

  function cellSize() {
    return window.innerWidth < 640 ? 12 : 16;
  }

  function readColors() {
    const css = getComputedStyle(document.documentElement);
    const v = (name) => css.getPropertyValue(name).trim();
    return {
      board: v("--board-bg"),
      grid: v("--board-grid"),
      cell: v("--cell"),
      ghost: v("--cell-ghost"),
      hover: v("--cell-hover"),
      accent: v("--accent"),
      accentSoft: v("--accent-soft"),
    };
  }

  function gridSize() {
    cell = cellSize();
    const { width, height } = els.container.getBoundingClientRect();
    return {
      numColumns: Math.max(1, Math.floor((width - 2) / cell)),
      numRows: Math.max(1, Math.floor((height - 2) / cell)),
    };
  }

  // ---------- Networking ----------
  let ws;
  let retries = 0;

  function send(message) {
    if (ws && ws.readyState === WebSocket.OPEN) ws.send(JSON.stringify(message));
  }

  function aliveCells() {
    const cells = [];
    state.board.forEach((row, r) =>
      row.forEach((alive, c) => alive && cells.push([r, c])),
    );
    return cells;
  }

  function connect() {
    setStatus("connecting");
    const protocol = location.protocol === "https:" ? "wss" : "ws";
    ws = new WebSocket(`${protocol}://${location.host}/ws`);

    ws.addEventListener("open", () => {
      retries = 0;
      state.connected = true;
      setStatus("online");
      // Restore whatever was on screen if this is a reconnection.
      const restore = aliveCells();
      send({ type: "init", ...gridSize() });
      send({ type: "speed", interval: speedInterval() });
      if (restore.length) send({ type: "set", cells: restore, alive: true });
    });

    ws.addEventListener("message", (event) => onMessage(JSON.parse(event.data)));

    ws.addEventListener("close", () => {
      state.connected = false;
      state.running = false;
      setStatus("offline");
      updateUI();
      const delay = Math.min(10000, 500 * 2 ** retries++);
      setTimeout(connect, delay);
    });
  }

  function setStatus(status) {
    els.status.dataset.state = status;
    els.statusLabel.textContent = {
      connecting: "Connecting…",
      online: "Connected",
      offline: "Offline — retrying",
    }[status];
    els.status.title = els.statusLabel.textContent;
  }

  function onMessage(msg) {
    const rows = msg.board.length;
    const cols = rows ? msg.board[0].length : 0;
    const resized = rows !== state.rows || cols !== state.cols;
    const wasRunning = state.running;

    state.board = msg.board;
    state.rows = rows;
    state.cols = cols;
    state.population = msg.population;
    state.generation = msg.generation;
    state.running = msg.running;

    if (msg.generation === 0) {
      state.history = [msg.population];
    } else if (msg.type === "next") {
      state.history.push(msg.population);
      if (state.history.length > 200) state.history.shift();
    }

    if (wasRunning && !msg.running && msg.population === 0) {
      toast(`Life went extinct after ${msg.generation} generations`);
    }

    if (resized) sizeCanvas();
    updateUI();
    requestDraw();
  }

  // ---------- Rendering ----------
  function sizeCanvas() {
    const dpr = window.devicePixelRatio || 1;
    const width = state.cols * cell;
    const height = state.rows * cell;
    els.canvas.style.width = `${width}px`;
    els.canvas.style.height = `${height}px`;
    els.canvas.width = Math.round(width * dpr);
    els.canvas.height = Math.round(height * dpr);
    ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
  }

  let drawPending = false;
  function requestDraw() {
    if (drawPending) return;
    drawPending = true;
    requestAnimationFrame(() => {
      drawPending = false;
      draw();
    });
  }

  function cellPath(r, c) {
    const x = c * cell + 2;
    const y = r * cell + 2;
    const size = cell - 3;
    if (ctx.roundRect) ctx.roundRect(x, y, size, size, Math.min(3, cell / 5));
    else ctx.rect(x, y, size, size);
  }

  function draw() {
    const width = state.cols * cell;
    const height = state.rows * cell;

    ctx.fillStyle = colors.board;
    ctx.fillRect(0, 0, width, height);

    // Grid
    ctx.beginPath();
    for (let c = 0; c <= state.cols; c++) {
      ctx.moveTo(c * cell + 0.5, 0);
      ctx.lineTo(c * cell + 0.5, height);
    }
    for (let r = 0; r <= state.rows; r++) {
      ctx.moveTo(0, r * cell + 0.5);
      ctx.lineTo(width, r * cell + 0.5);
    }
    ctx.strokeStyle = colors.grid;
    ctx.lineWidth = 1;
    ctx.stroke();

    // Hover
    const { hover, pattern } = state;
    if (hover && !pattern) {
      ctx.fillStyle = colors.hover;
      ctx.fillRect(hover.c * cell + 1, hover.r * cell + 1, cell - 1, cell - 1);
    }

    // Live cells
    ctx.beginPath();
    for (let r = 0; r < state.rows; r++) {
      const row = state.board[r];
      for (let c = 0; c < state.cols; c++) if (row[c]) cellPath(r, c);
    }
    ctx.fillStyle = colors.cell;
    ctx.fill();

    // Pattern preview
    if (hover && pattern) {
      ctx.beginPath();
      for (const [r, c] of patternCells(pattern, hover)) cellPath(r, c);
      ctx.fillStyle = colors.ghost;
      ctx.fill();
    }
  }

  function drawSparkline() {
    const dpr = window.devicePixelRatio || 1;
    const { width, height } = els.spark.getBoundingClientRect();
    if (!width) return;
    if (els.spark.width !== Math.round(width * dpr)) {
      els.spark.width = Math.round(width * dpr);
      els.spark.height = Math.round(height * dpr);
    }
    sparkCtx.setTransform(dpr, 0, 0, dpr, 0, 0);
    sparkCtx.clearRect(0, 0, width, height);

    const data = state.history;
    if (data.length < 2) return;

    const max = Math.max(...data, 1);
    const step = width / (data.length - 1);
    const y = (value) => height - 2 - (value / max) * (height - 4);

    sparkCtx.beginPath();
    data.forEach((value, i) =>
      i ? sparkCtx.lineTo(i * step, y(value)) : sparkCtx.moveTo(0, y(value)),
    );
    sparkCtx.strokeStyle = colors.accent;
    sparkCtx.lineWidth = 1.5;
    sparkCtx.lineJoin = "round";
    sparkCtx.stroke();

    sparkCtx.lineTo(width, height);
    sparkCtx.lineTo(0, height);
    sparkCtx.fillStyle = colors.accentSoft;
    sparkCtx.fill();
  }

  function updateUI() {
    const { connected, running, population, generation } = state;

    els.gen.textContent = generation.toLocaleString();
    els.pop.textContent = population.toLocaleString();

    els.start.classList.toggle("is-running", running);
    els.startLabel.textContent = running ? "Pause" : "Play";
    els.start.disabled = !connected || (!running && population === 0);
    els.next.disabled = !connected || population === 0;
    els.reset.disabled = !connected || generation === 0;
    els.clear.disabled = !connected || (population === 0 && generation === 0);
    els.random.disabled = !connected;

    els.emptyHint.classList.toggle(
      "is-hidden",
      !connected || population > 0 || generation > 0 || state.pattern !== null,
    );

    drawSparkline();
  }

  // ---------- Drawing on the board ----------
  function cellAt(event) {
    const rect = els.canvas.getBoundingClientRect();
    const c = Math.floor((event.clientX - rect.left) / cell);
    const r = Math.floor((event.clientY - rect.top) / cell);
    if (r < 0 || c < 0 || r >= state.rows || c >= state.cols) return null;
    return { r, c };
  }

  // Cells between two points, so fast drags don't leave gaps.
  function line(from, to) {
    const cells = [];
    let { r, c } = from;
    const dr = Math.abs(to.r - r);
    const dc = Math.abs(to.c - c);
    const sr = r < to.r ? 1 : -1;
    const sc = c < to.c ? 1 : -1;
    let err = dc - dr;
    for (;;) {
      cells.push({ r, c });
      if (r === to.r && c === to.c) return cells;
      const e2 = 2 * err;
      if (e2 > -dr) {
        err -= dr;
        c += sc;
      }
      if (e2 < dc) {
        err += dc;
        r += sr;
      }
    }
  }

  function paintCells(cells, alive) {
    const changed = [];
    for (const { r, c } of cells) {
      if (state.board[r]?.[c] === undefined || state.board[r][c] === alive) continue;
      state.board[r][c] = alive;
      state.population += alive ? 1 : -1;
      changed.push([r, c]);
    }
    if (!changed.length) return;
    send({ type: "set", cells: changed, alive });
    updateUI();
    requestDraw();
  }

  function patternCells(pattern, at) {
    const r0 = at.r - Math.floor(pattern.height / 2);
    const c0 = at.c - Math.floor(pattern.width / 2);
    return pattern.cells
      .map(([r, c]) => [r0 + r, c0 + c])
      .filter(([r, c]) => r >= 0 && c >= 0 && r < state.rows && c < state.cols);
  }

  els.canvas.addEventListener("pointerdown", (event) => {
    if (event.button !== 0 || !state.connected) return;
    const at = cellAt(event);
    if (!at) return;

    if (state.pattern) {
      const cells = patternCells(state.pattern, at).map(([r, c]) => ({ r, c }));
      paintCells(cells, true);
      if (!event.shiftKey) selectPattern(null);
      return;
    }

    els.canvas.setPointerCapture(event.pointerId);
    state.paint = { alive: !state.board[at.r][at.c], last: at };
    paintCells([at], state.paint.alive);
  });

  els.canvas.addEventListener("pointermove", (event) => {
    const at = cellAt(event);
    const moved = at?.r !== state.hover?.r || at?.c !== state.hover?.c;
    if (event.pointerType === "mouse" || state.pattern) state.hover = at;

    if (state.paint && at) {
      const { last } = state.paint;
      if (at.r !== last.r || at.c !== last.c) {
        paintCells(line(last, at), state.paint.alive);
        state.paint.last = at;
      }
    }
    if (moved) requestDraw();
  });

  const endPaint = () => (state.paint = null);
  els.canvas.addEventListener("pointerup", endPaint);
  els.canvas.addEventListener("pointercancel", endPaint);
  els.canvas.addEventListener("pointerleave", () => {
    state.hover = null;
    requestDraw();
  });

  // ---------- Patterns UI ----------
  function patternThumbnail(pattern) {
    const ns = "http://www.w3.org/2000/svg";
    const svg = document.createElementNS(ns, "svg");
    const side = Math.max(pattern.width, pattern.height);
    svg.setAttribute("viewBox", `0 0 ${side} ${side}`);
    svg.setAttribute("aria-hidden", "true");
    const dx = (side - pattern.width) / 2;
    const dy = (side - pattern.height) / 2;
    for (const [r, c] of pattern.cells) {
      const rect = document.createElementNS(ns, "rect");
      rect.setAttribute("x", c + dx + 0.08);
      rect.setAttribute("y", r + dy + 0.08);
      rect.setAttribute("width", 0.84);
      rect.setAttribute("height", 0.84);
      rect.setAttribute("rx", 0.15);
      svg.appendChild(rect);
    }
    return svg;
  }

  const patternButtons = PATTERNS.map((pattern) => {
    const button = document.createElement("button");
    button.type = "button";
    button.className = "pattern-btn";
    button.setAttribute("aria-pressed", "false");
    button.title = `Place a ${pattern.name} (shift-click to place several)`;
    button.append(patternThumbnail(pattern), pattern.name);
    button.addEventListener("click", () =>
      selectPattern(state.pattern === pattern ? null : pattern),
    );
    els.patterns.appendChild(button);
    return button;
  });

  function selectPattern(pattern) {
    state.pattern = pattern;
    patternButtons.forEach((button, i) =>
      button.setAttribute("aria-pressed", String(PATTERNS[i] === pattern)),
    );
    els.patternHint.hidden = !pattern;
    if (pattern) els.patternHintName.textContent = pattern.name;
    els.canvas.style.cursor = pattern ? "copy" : "crosshair";
    updateUI();
    requestDraw();
  }

  // ---------- Controls ----------
  function toggleRunning() {
    if (els.start.disabled) return;
    send({ type: state.running ? "stop" : "start" });
  }

  const command = (type, extra) => () => {
    if (state.connected) send({ type, ...extra });
  };
  const step = command("next");
  const reset = command("reset");
  const clear = command("clear");
  const randomize = command("random", { density: 0.25 });

  els.start.addEventListener("click", toggleRunning);
  els.next.addEventListener("click", step);
  els.reset.addEventListener("click", reset);
  els.clear.addEventListener("click", clear);
  els.random.addEventListener("click", randomize);

  // Speed, in generations per second.
  const speedInterval = () => Math.round(1000 / Number(els.speed.value));

  function renderSpeed() {
    const { value, min, max } = els.speed;
    els.speedValue.textContent = `${value} gen/s`;
    els.speed.style.setProperty("--fill", `${((value - min) / (max - min)) * 100}%`);
  }

  function onSpeedChange() {
    renderSpeed();
    send({ type: "speed", interval: speedInterval() });
    try {
      localStorage.setItem("gol-speed", els.speed.value);
    } catch {}
  }

  try {
    const saved = localStorage.getItem("gol-speed");
    if (saved) els.speed.value = saved;
  } catch {}
  renderSpeed();
  els.speed.addEventListener("input", onSpeedChange);

  function nudgeSpeed(delta) {
    els.speed.value = Number(els.speed.value) + delta;
    onSpeedChange();
  }

  document.addEventListener("keydown", (event) => {
    if (event.metaKey || event.ctrlKey || event.altKey) return;
    const target = event.target;
    if (target.matches("input, textarea, select")) return;
    // Let Space and Enter activate focused buttons natively.
    if ((event.key === " " || event.key === "Enter") && target.closest("button, a, summary")) return;

    const actions = {
      " ": toggleRunning,
      n: step,
      ArrowRight: step,
      r: reset,
      c: clear,
      g: randomize,
      "+": () => nudgeSpeed(1),
      "=": () => nudgeSpeed(1),
      "-": () => nudgeSpeed(-1),
      Escape: () => selectPattern(null),
    };
    const action = actions[event.key.length === 1 ? event.key.toLowerCase() : event.key];
    if (!action) return;
    event.preventDefault();
    action();
  });

  // ---------- Theme ----------
  const darkQuery = window.matchMedia("(prefers-color-scheme: dark)");

  function applyColors() {
    colors = readColors();
    updateUI();
    requestDraw();
  }

  els.theme.addEventListener("click", () => {
    const current =
      document.documentElement.dataset.theme || (darkQuery.matches ? "dark" : "light");
    const next = current === "dark" ? "light" : "dark";
    document.documentElement.dataset.theme = next;
    try {
      localStorage.setItem("gol-theme", next);
    } catch {}
    applyColors();
  });
  darkQuery.addEventListener("change", applyColors);

  // ---------- Toast ----------
  let toastTimer;
  function toast(text) {
    els.toast.textContent = text;
    els.toast.hidden = false;
    clearTimeout(toastTimer);
    toastTimer = setTimeout(() => (els.toast.hidden = true), 3000);
  }

  // ---------- Resizing ----------
  let resizeTimer;
  new ResizeObserver(() => {
    clearTimeout(resizeTimer);
    resizeTimer = setTimeout(() => {
      if (!state.connected) return;
      const size = gridSize();
      if (size.numRows === state.rows && size.numColumns === state.cols) {
        sizeCanvas();
        requestDraw();
        return;
      }
      send({ type: "resize", ...size });
    }, 150);
  }).observe(els.container);

  updateUI();
  connect();
})();
