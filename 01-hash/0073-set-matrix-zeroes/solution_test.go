package p0073

import (
	"reflect"
	"testing"
)

func TestSetZeroes(t *testing.T) {
	m := [][]int{
		{1, 1, 1},
		{1, 0, 1},
		{1, 1, 1},
	}
	SetZeroes(m)
	want := [][]int{
		{1, 0, 1},
		{0, 0, 0},
		{1, 0, 1},
	}
	if !reflect.DeepEqual(m, want) {
		t.Errorf("got %v, want %v", m, want)
	}
}
