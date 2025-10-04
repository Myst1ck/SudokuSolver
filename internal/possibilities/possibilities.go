package possibilities

import "sudoku-solver/internal/shared"

func GetPossibleValues(Board *shared.Board, point *shared.Point) []int {
	possibleValues := make(map[int]bool)

	for i := 1; i <= 9; i++ {
		possibleValues[i] = true
	}

	// Check row
	for i := range 9 {
		if Board[point.Y][i] != 0 {
			possibleValues[Board[point.Y][i]] = false
		}
	}

	// Check column
	for i := range 9 {
		if Board[i][point.X] != 0 {
			possibleValues[Board[i][point.X]] = false
		}
	}

	// Check 3x3 box
	for i := range 3 {
		for j := range 3 {
			if Board[point.Y/3*3+i][point.X/3*3+j] != 0 {
				possibleValues[Board[point.Y/3*3+i][point.X/3*3+j]] = false
			}
		}
	}

	// Get possible values
	possibleValuesList := make([]int, 0)
	for i := 1; i <= 9; i++ {
		if possibleValues[i] {
			possibleValuesList = append(possibleValuesList, i)
		}
	}

	return possibleValuesList
}
