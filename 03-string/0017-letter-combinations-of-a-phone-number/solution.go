package p0017

// LetterCombinations 返回数字串对应的所有字母组合。
func LetterCombinations(digits string) []string {
	mp := map[int][]byte{
		2: {'a', 'b', 'c'},
		3: {'d', 'e', 'f'},
		4: {'g', 'h', 'i'},
		5: {'j', 'k', 'l'},
		6: {'m', 'n', 'o'},
		7: {'p', 'q', 'r', 's'},
		8: {'t', 'u', 'v'},
		9: {'w', 'x', 'y', 'z'},
	}
	nums := []int{}
	for _, c := range digits {
		nums = append(nums, int(c-'0'))
	}
	ans := []string{}
	var build func(builder []byte, idx int)
	build = func(builder []byte, idx int) {
		if len(builder) == len(digits) {
			ans = append(ans, string(builder))
		} else {
			for _, c := range mp[nums[idx]] {
				builder = append(builder, c)
				build(builder, idx+1)
				builder = builder[:len(builder)-1] // 去除掉最后一个元素
			}
		}
	}
	build([]byte{}, 0)
	return ans
}
