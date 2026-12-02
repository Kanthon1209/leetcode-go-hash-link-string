# 763. 划分字母区间 / Partition Labels

- 难度：中等
- 标签：贪心、哈希表、双指针、字符串
- 相关题型（本次筛选）：哈希表、字符串
- 官方学习计划专题：贪心算法
- 本仓库归入：`03-string`（字符串）
- 链接：https://leetcode.cn/problems/partition-labels/


## 题意（简述）

把字符串分成尽量多的片段，使得同一个字母最多只出现在其中一个片段里。返回每个片段的长度。

> 这里只写自己的简短题意，做题时请以力扣原题为准：https://leetcode.cn/problems/partition-labels/

## 怎么练

1. 先自己想思路，再在 `solution.go` 里按函数签名实现。函数目前返回零值，留了 TODO。
2. 实现后，去掉 `solution_test.go` 里每条测试开头的 `t.Skip(...)`。
3. 在本仓库根目录运行：

```bash
go test ./...
```

只跑这一题：

```bash
go test ./03-string/0763-partition-labels
```

4. 华为机考一般要自己处理标准输入 / 标准输出，不要只满足力扣函数签名。可参考仓库里的 `cmd/stdio-template`。

## 思路位

先用哈希表记下每个字母最后出现的位置，再贪心扩展当前片段的右边界。

（一起做题时再把完整思路和注意点写在这里。）
