package solver

import (
	"sudoku-solver/internal/possibilities"
	"sudoku-solver/internal/shared"
)

func Solve(Board *shared.Board, config SolverConfig) *[]*(shared.Board) {
	missingCell := getMissingCell(Board, &shared.Point{
		X: 0,
		Y: 0,
	})

	if missingCell == nil {
		return &[]*shared.Board{Board}
	}

	solution := solveCell(Board, missingCell, config.SingleSolution)

	return solution
}

func iterateNext(Board *shared.Board, lastCell *shared.Point, isSingleSolution bool) *[]*shared.Board {
	missingCell := getMissingCell(Board, lastCell)

	if missingCell == nil {
		return &[]*shared.Board{Board}
	}

	solution := solveCell(Board, missingCell, isSingleSolution)

	if solution != nil {
		return solution
	}

	return &[]*shared.Board{}
}

func solveCell(Board *shared.Board, cellLocation *shared.Point, isSingleSolution bool) *[]*shared.Board {
	possibleValues := getPossibleValues(Board, cellLocation)

	if len(possibleValues) == 0 {
		return &[]*shared.Board{}
	}

	var results []*shared.Board

	for _, value := range possibleValues {
		newBoard := *Board
		newBoard[cellLocation.Y][cellLocation.X] = value

		valueResults := iterateNext(&newBoard, &shared.Point{
			X: cellLocation.X + 1,
			Y: cellLocation.Y,
		}, isSingleSolution)

		if isSingleSolution && len(*valueResults) > 0 {
			return valueResults
		}

		results = append(results, *valueResults...)
	}

	return &results
}

func getMissingCell(Board *shared.Board, startPoint *shared.Point) *shared.Point {
	for x := startPoint.X; x < 9; x++ {
		if Board[startPoint.Y][x] == 0 {
			return &shared.Point{
				X: x,
				Y: startPoint.Y,
			}
		}
	}

	for y := startPoint.Y + 1; y < 9; y++ {
		for x := range 9 {
			if Board[y][x] == 0 {
				return &shared.Point{
					X: x,
					Y: y,
				}
			}
		}
	}

	return nil
}

func getPossibleValues(Board *shared.Board, location *shared.Point) []int {
	return possibilities.GetPossibleValues(Board, location)
}
