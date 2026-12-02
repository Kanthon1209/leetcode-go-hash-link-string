package p0208

import "testing"

func TestTrie(t *testing.T) {
	t.Skip("实现 Trie 后去掉本行，再运行 go test")

	trie := Constructor()
	trie.Insert("apple")
	if !trie.Search("apple") {
		t.Fatalf("Search(apple) 应为 true")
	}
	if trie.Search("app") {
		t.Fatalf("Search(app) 应为 false")
	}
	if !trie.StartsWith("app") {
		t.Fatalf("StartsWith(app) 应为 true")
	}
	trie.Insert("app")
	if !trie.Search("app") {
		t.Fatalf("插入后 Search(app) 应为 true")
	}
}
