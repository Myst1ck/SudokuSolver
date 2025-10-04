package printer

import (
	"fmt"
	"sudoku-solver/internal/shared"
)

func PrintBoard(Board *shared.Board) {
	fmt.Println("------------------------------------")

	for _, line := range Board {
		fmt.Println(line)
	}

	fmt.Println("------------------------------------")
}
