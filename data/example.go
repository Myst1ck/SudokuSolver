package data

import "sudoku-solver/internal/shared"

var SUDOKU_EXAMPLE shared.Board = shared.Board{
	[9]int{3, 0, 0, 0, 7, 9, 6, 0, 1},
	[9]int{0, 5, 0, 0, 0, 0, 0, 7, 4},
	[9]int{1, 0, 8, 3, 0, 6, 9, 0, 0},
	[9]int{0, 0, 0, 0, 8, 2, 7, 0, 0},
	[9]int{0, 3, 2, 9, 0, 0, 0, 1, 0},
	[9]int{0, 8, 0, 1, 0, 0, 4, 5, 0},
	[9]int{2, 4, 0, 0, 9, 5, 0, 0, 0},
	[9]int{0, 0, 0, 8, 0, 0, 2, 4, 0},
	[9]int{0, 1, 3, 0, 0, 0, 0, 0, 0},
}

var SUDOKU_EXAMPLE_MULTIPLE_RESULTS shared.Board = shared.Board{
	[9]int{3, 0, 0, 0, 7, 0, 6, 0, 1},
	[9]int{0, 5, 0, 0, 0, 0, 0, 0, 4},
	[9]int{1, 0, 8, 3, 0, 6, 9, 0, 0},
	[9]int{0, 0, 0, 0, 8, 2, 7, 0, 0},
	[9]int{0, 3, 2, 9, 0, 0, 0, 1, 0},
	[9]int{0, 8, 0, 1, 0, 0, 4, 5, 0},
	[9]int{2, 4, 0, 0, 0, 0, 0, 0, 0},
	[9]int{0, 0, 0, 8, 0, 0, 2, 4, 0},
	[9]int{0, 1, 3, 0, 0, 0, 0, 0, 0},
}
