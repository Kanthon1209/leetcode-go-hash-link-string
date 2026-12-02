package p0049

import (
	"testing"
)

func TestGroupAnagrams(t *testing.T) {
	got := GroupAnagrams([]string{"eat", "tea", "tan", "ate", "nat", "bat"})
	if len(got) != 3 {
		t.Fatalf("期望 3 组，得到 %d 组: %#v", len(got), got)
	}
}

func TestGroupAnagramsEmpty(t *testing.T) {
	got := GroupAnagrams([]string{""})
	if len(got) != 1 {
		t.Fatalf("期望 1 组，得到 %d 组: %#v", len(got), got)
	}
}
