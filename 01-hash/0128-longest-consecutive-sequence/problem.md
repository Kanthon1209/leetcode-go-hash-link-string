# 128. 最长连续序列 / Longest Consecutive Sequence

- 难度：中等
- 标签：并查集、数组、哈希表
- 相关题型（本次筛选）：哈希表
- 官方学习计划专题：哈希
- 本仓库归入：`01-hash`（哈希表）
- 链接：https://leetcode.cn/problems/longest-consecutive-sequence/


## 题意（简述）

给一个未排序的整数数组，求其中最长连续数字序列的长度。例如出现了 1、2、3、4，长度就是 4。要求尽量接近线性时间完成。

> 这里只写自己的简短题意，做题时请以力扣原题为准：https://leetcode.cn/problems/longest-consecutive-sequence/

## 怎么练

1. 先自己想思路，再在 `solution.go` 里按函数签名实现。函数目前返回零值，留了 TODO。
2. 实现后，去掉 `solution_test.go` 里每条测试开头的 `t.Skip(...)`。
3. 在本仓库根目录运行：

```bash
go test ./...
```

只跑这一题：

```bash
go test ./01-hash/0128-longest-consecutive-sequence
```

4. 华为机考一般要自己处理标准输入 / 标准输出，不要只满足力扣函数签名。可参考仓库里的 `cmd/stdio-template`。

## 思路位

把数字放进哈希集合后，只从一段连续区间的起点开始向后数。

（一起做题时再把完整思路和注意点写在这里。）
