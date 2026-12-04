package p0394

import "strings"

// DecodeString 解码 k[encoded] 形式的字符串。
func DecodeString(s string) string {
	type frame struct {
		k         int
		preString string
	}
	stack := []*frame{}
	// 没有遇到数字的时候, 将 preString 构建好
	// 遇到 数字计算完整数量是多少
	// 遇到 [ 将
	curString := ""
	k := 0
	for i := range s {
		c := s[i]
		switch {
		case '0' <= c && c <= '9':
			k = k*10 + int(c-'0')
		case c == '[':
			// 压栈
			stack = append(stack, &frame{k, curString})
			curString = "" // 将 curString 置为 ""
			k = 0
		case c == ']':
			// 弹栈
			lastFrame := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			curString = lastFrame.preString + strings.Repeat(curString, lastFrame.k)
		default:
			curString += string(c)
		}
	}
	return curString
}
