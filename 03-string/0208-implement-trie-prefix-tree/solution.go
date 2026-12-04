package p0208

type Node struct {
	IsEnd    bool
	Children [26]*Node
}

type Trie struct {
	Root *Node
}

func Constructor() Trie {
	return Trie{
		Root: &Node{},
	}
}

func (this *Trie) Insert(word string) {
	node := this.Root
	for idx := range word {
		i := int(word[idx] - 'a')
		if node.Children[i] == nil {
			node.Children[i] = &Node{}
			node = node.Children[i]
		} else {
			node = node.Children[i]
		}
	}
	node.IsEnd = true
}

func (this *Trie) Search(word string) bool {
	node := this.Root
	for idx := range word {
		if node.Children[word[idx]-'a'] != nil {
			node = node.Children[word[idx]-'a']
		} else {
			return false
		}
	}
	return node.IsEnd
}

func (this *Trie) StartsWith(prefix string) bool {
	node := this.Root
	for idx := range prefix {
		if node.Children[prefix[idx]-'a'] != nil {
			node = node.Children[prefix[idx]-'a']
		} else {
			return false
		}
	}
	return true
}
