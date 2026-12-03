package p0017

import (
	"reflect"
	"sort"
	"testing"
)

func TestLetterCombinations(t *testing.T) {

	got := LetterCombinations("23")
	sort.Strings(got)
	want := []string{"ad", "ae", "af", "bd", "be", "bf", "cd", "ce", "cf"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}
