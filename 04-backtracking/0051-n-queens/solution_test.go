package p0051

import (
	"reflect"
	"testing"
)

func TestSolveNQueens(t *testing.T) {
	tests := []struct {
		n    int
		want [][]string
	}{
		{n: 1, want: [][]string{{"Q"}}},
		{
			n: 4,
			want: [][]string{
				{".Q..", "...Q", "Q...", "..Q."},
				{"..Q.", "Q...", "...Q", ".Q.."},
			},
		},
		{n: 0, want: nil},
	}

	for _, tt := range tests {
		if got := SolveNQueens(tt.n); !reflect.DeepEqual(got, tt.want) {
			t.Errorf("SolveNQueens(%d) = %v, want %v", tt.n, got, tt.want)
		}
	}
}
