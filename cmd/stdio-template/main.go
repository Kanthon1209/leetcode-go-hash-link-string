// 华为软件机考通常要自己处理标准输入 / 标准输出，
// 不要只写力扣那样的函数签名。
//
// 本文件是通用读写模板，不是某一题的题解。
// 练习方式：把下面「解题函数」换成当天那一题的实现，
// 按题目说明改读入格式，然后：
//
//	go run ./cmd/stdio-template
//
// 在终端粘贴输入，用 Ctrl+Z 回车（Windows）或 Ctrl+D（Linux/macOS）结束输入。
package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()

	// —— 示例：读一个整数 n，再读一行 n 个整数，输出它们的和 ——
	// 机考时请按题目输入格式改写，不要照搬这个示例。
	n, ok := readInt(in)
	if !ok {
		return
	}
	nums := readInts(in)
	if len(nums) < n {
		// 有的题目第一行是 n，第二行不足 n 个数时要按实际读到的处理或再读一行。
		// 这里仅作演示：把已读到的数求和。
	}
	if n >= 0 && len(nums) > n {
		nums = nums[:n]
	}
	fmt.Fprintln(out, sum(nums))
}

func sum(nums []int) int {
	s := 0
	for _, v := range nums {
		s += v
	}
	return s
}

func readLine(in *bufio.Reader) (string, bool) {
	line, err := in.ReadString('\n')
	if err != nil && len(line) == 0 {
		return "", false
	}
	return strings.TrimRight(line, "\r\n"), true
}

func readInt(in *bufio.Reader) (int, bool) {
	line, ok := readLine(in)
	if !ok {
		return 0, false
	}
	line = strings.TrimSpace(line)
	v, err := strconv.Atoi(line)
	if err != nil {
		// 有时第一个整数和后面的数写在同一行
		fields := strings.Fields(line)
		if len(fields) == 0 {
			return 0, false
		}
		v, err = strconv.Atoi(fields[0])
		if err != nil {
			return 0, false
		}
	}
	return v, true
}

func readInts(in *bufio.Reader) []int {
	line, ok := readLine(in)
	if !ok {
		return nil
	}
	fields := strings.Fields(line)
	out := make([]int, 0, len(fields))
	for _, f := range fields {
		v, err := strconv.Atoi(f)
		if err != nil {
			continue
		}
		out = append(out, v)
	}
	return out
}

// ReadTokens 持续读入直到 EOF，把所有空白分隔的 token 收齐。
// 适合「整份输入是一串数 / 字符串、行数不固定」的题目。
func ReadTokens(in *bufio.Reader) []string {
	var tokens []string
	for {
		line, ok := readLine(in)
		if !ok {
			break
		}
		tokens = append(tokens, strings.Fields(line)...)
	}
	return tokens
}

// BuildList 把一串整数建成单向链表，常用于机考里的链表输入。
type listNode struct {
	val  int
	next *listNode
}

func buildList(vals []int) *listNode {
	dummy := &listNode{}
	cur := dummy
	for _, v := range vals {
		cur.next = &listNode{val: v}
		cur = cur.next
	}
	return dummy.next
}

func dumpList(head *listNode) string {
	var b strings.Builder
	for i := 0; head != nil; i++ {
		if i > 0 {
			b.WriteByte(' ')
		}
		b.WriteString(strconv.Itoa(head.val))
		head = head.next
	}
	return b.String()
}

// 避免未使用告警：模板里保留链表工具供复制到正式题解。
var _ = buildList
var _ = dumpList
