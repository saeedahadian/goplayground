package main

func main() {
	
}

func isToeplitz(matrix [][]int) bool {
	rows := len(matrix)

	if rows == 0 {
		return false
	}

	if rows < 2 {
		return true
	}

	firstRowDiag := matrix[0][0]
	for row, vec := range matrix[1:] {
		if diag := vec[row+1]; firstRowDiag != diag {
			return false
		}
	}

	return true
}
