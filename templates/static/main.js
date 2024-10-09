document.addEventListener("DOMContentLoaded", function () {
  const gridContainer = document.querySelector(".grid-container");

  // Example multidimensional array (change this to your data)
  let booleanGrid = Array.from({ length: 20 }, () =>
    Array.from({ length: 30 }, () => Math.random() > 0.5),
  ); // 10x10 grid

  // Function to render the grid
  function renderGrid() {
    gridContainer.innerHTML = ""; // Clear previous grid
    booleanGrid.forEach((row, rowIndex) => {
      row.forEach((cell, colIndex) => {
        const gridItem = document.createElement("div");
        gridItem.classList.add("grid-item", cell ? "black" : "white");

        // Add click event listener to toggle the color
        gridItem.addEventListener("click", () => {
          booleanGrid[rowIndex][colIndex] = !booleanGrid[rowIndex][colIndex]; // Toggle the value
          gridItem.classList.toggle("black");
          gridItem.classList.toggle("white");
          console.log(`Clicked cell: Row ${rowIndex}, Column ${colIndex}`);
        });

        gridContainer.appendChild(gridItem);
      });
    });
  }

  // Set grid-template-columns based on array size
  gridContainer.style.gridTemplateColumns = `repeat(${booleanGrid[0].length}, 30px)`;

  // Initial grid rendering
  renderGrid();

  // Button Event Listeners
  document.getElementById("startBtn").addEventListener("click", () => {
    console.log("Start button clicked");
    // Add your "start" logic here
  });

  document.getElementById("stopBtn").addEventListener("click", () => {
    console.log("Stop button clicked");
    // Add your "stop" logic here
  });

  document.getElementById("nextBtn").addEventListener("click", () => {
    console.log("Next button clicked");
    // Add your "next" logic here
  });
});
