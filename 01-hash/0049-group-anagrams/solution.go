package p0049

// GroupAnagrams 把互为字母异位词的字符串分到同一组。
// 每一组内部顺序、组与组的顺序都没有硬性要求。
func GroupAnagrams(strs []string) [][]string {
	//
	groups := make(map[[26]int][]string)
	for _, str := range strs {
		sig := [26]int{}
		for _, c := range str {
			// range str 拿到的是 rune ?
			sig[c-'a'] += 1
		}
		groups[sig] = append(groups[sig], str)
	}
	ans := [][]string{}
	for _, v := range groups {
		ans = append(ans, v)
	}
	return ans
}
