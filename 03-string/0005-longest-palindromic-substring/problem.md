# 5. 最长回文子串 / Longest Palindromic Substring

- 难度：中等
- 标签：双指针、字符串、动态规划、Manacher 算法
- 相关题型（本次筛选）：字符串
- 官方学习计划专题：多维动态规划
- 本仓库归入：`03-string`（字符串）
- 链接：https://leetcode.cn/problems/longest-palindromic-substring/


## 题意（简述）

找出字符串中最长的回文子串。如果存在多个长度相同的，返回其中任意一个即可。

> 这里只写自己的简短题意，做题时请以力扣原题为准：https://leetcode.cn/problems/longest-palindromic-substring/

## 怎么练

1. 先自己想思路，再在 `solution.go` 里按函数签名实现。函数目前返回零值，留了 TODO。
2. 实现后，去掉 `solution_test.go` 里每条测试开头的 `t.Skip(...)`。
3. 在本仓库根目录运行：

```bash
go test ./...
```

只跑这一题：

```bash
go test ./03-string/0005-longest-palindromic-substring
```

4. 华为机考一般要自己处理标准输入 / 标准输出，不要只满足力扣函数签名。可参考仓库里的 `cmd/stdio-template`。

## 思路位

中心扩展（注意奇偶两种中心）最常用；也可以用动态规划或 Manacher。

（一起做题时再把完整思路和注意点写在这里。）
