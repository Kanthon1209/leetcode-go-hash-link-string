package p0138

import "testing"

func TestCopyRandomListNil(t *testing.T) {
	t.Skip("实现 CopyRandomList 后去掉本行，再运行 go test")

	if got := CopyRandomList(nil); got != nil {
		t.Fatalf("空链表应返回 nil，得到 %#v", got)
	}
}

func TestCopyRandomListBasic(t *testing.T) {
	t.Skip("实现 CopyRandomList 后去掉本行，再运行 go test")

	n1 := &Node{Val: 1}
	n2 := &Node{Val: 2}
	n1.Next = n2
	n1.Random = n2
	n2.Random = n2

	got := CopyRandomList(n1)
	if got == nil || got == n1 {
		t.Fatalf("应返回新链表，不能是原头节点")
	}
	if got.Val != 1 || got.Next == nil || got.Next.Val != 2 {
		t.Fatalf("值序列不对: %#v", got)
	}
	if got.Next == n2 {
		t.Fatalf("拷贝节点不应与原节点是同一个")
	}
	if got.Random != got.Next || got.Next.Random != got.Next {
		t.Fatalf("random 指针未正确指向拷贝节点")
	}
}
