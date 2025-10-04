package main

import (
	"fmt"
	"time"

	"sudoku-solver/data"
	"sudoku-solver/internal/printer"
	"sudoku-solver/internal/shared"
	"sudoku-solver/internal/solver"
)

func main() {
	var board *shared.Board = (*shared.Board)(&data.SUDOKU_EXAMPLE_MULTIPLE_RESULTS)
	var config solver.SolverConfig = solver.SolverConfig{
		SingleSolution: false,
	}

	start := time.Now()

	results := solver.Solve(board, config)

	elapsed := time.Since(start)

	fmt.Println("Finished in ", elapsed.Seconds(), " seconds, got ", len(*results), " results:")

	for _, result := range *results {
		printer.PrintBoard(result)
	}
}
