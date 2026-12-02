# 131. 分割回文串 / Palindrome Partitioning

- 难度：中等
- 标签：字符串、动态规划、回溯
- 相关题型（本次筛选）：字符串
- 官方学习计划专题：回溯
- 本仓库归入：`03-string`（字符串）
- 链接：https://leetcode.cn/problems/palindrome-partitioning/


## 题意（简述）

把字符串分割成若干段，使得每一段都是回文，返回所有合法的分割方案。

> 这里只写自己的简短题意，做题时请以力扣原题为准：https://leetcode.cn/problems/palindrome-partitioning/

## 怎么练

1. 先自己想思路，再在 `solution.go` 里按函数签名实现。函数目前返回零值，留了 TODO。
2. 实现后，去掉 `solution_test.go` 里每条测试开头的 `t.Skip(...)`。
3. 在本仓库根目录运行：

```bash
go test ./...
```

只跑这一题：

```bash
go test ./03-string/0131-palindrome-partitioning
```

4. 华为机考一般要自己处理标准输入 / 标准输出，不要只满足力扣函数签名。可参考仓库里的 `cmd/stdio-template`。

## 思路位

回溯枚举切分位置；判断回文可以预处理，也可以当场检查。

（一起做题时再把完整思路和注意点写在这里。）
