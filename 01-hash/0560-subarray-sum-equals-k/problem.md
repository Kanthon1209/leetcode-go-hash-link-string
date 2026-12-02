# 560. 和为 K 的子数组 / Subarray Sum Equals K

- 难度：中等
- 标签：数组、哈希表、前缀和
- 相关题型（本次筛选）：哈希表
- 官方学习计划专题：子串
- 本仓库归入：`01-hash`（哈希表）
- 链接：https://leetcode.cn/problems/subarray-sum-equals-k/


## 题意（简述）

给一个整数数组和目标值 k，统计有多少个连续子数组的和恰好等于 k。数组里可能有负数和零。

> 这里只写自己的简短题意，做题时请以力扣原题为准：https://leetcode.cn/problems/subarray-sum-equals-k/

## 怎么练

1. 先自己想思路，再在 `solution.go` 里按函数签名实现。函数目前返回零值，留了 TODO。
2. 实现后，去掉 `solution_test.go` 里每条测试开头的 `t.Skip(...)`。
3. 在本仓库根目录运行：

```bash
go test ./...
```

只跑这一题：

```bash
go test ./01-hash/0560-subarray-sum-equals-k
```

4. 华为机考一般要自己处理标准输入 / 标准输出，不要只满足力扣函数签名。可参考仓库里的 `cmd/stdio-template`。

## 思路位

前缀和配合哈希表记录某个前缀和出现过多少次。

（一起做题时再把完整思路和注意点写在这里。）
