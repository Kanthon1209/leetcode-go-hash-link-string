# 347. 前 K 个高频元素 / Top K Frequent Elements

- 难度：中等
- 标签：数组、哈希表、分治、桶排序、计数、快速选择、排序、堆（优先队列）
- 相关题型（本次筛选）：哈希表
- 官方学习计划专题：堆
- 本仓库归入：`01-hash`（哈希表）
- 链接：https://leetcode.cn/problems/top-k-frequent-elements/


## 题意（简述）

给一个整数数组，返回其中出现次数最多的 k 个元素。答案顺序没有要求。

> 这里只写自己的简短题意，做题时请以力扣原题为准：https://leetcode.cn/problems/top-k-frequent-elements/

## 怎么练

1. 先自己想思路，再在 `solution.go` 里按函数签名实现。函数目前返回零值，留了 TODO。
2. 实现后，去掉 `solution_test.go` 里每条测试开头的 `t.Skip(...)`。
3. 在本仓库根目录运行：

```bash
go test ./...
```

只跑这一题：

```bash
go test ./01-hash/0347-top-k-frequent-elements
```

4. 华为机考一般要自己处理标准输入 / 标准输出，不要只满足力扣函数签名。可参考仓库里的 `cmd/stdio-template`。

## 思路位

先用哈希表计数，再用堆、桶排序或快速选择取出前 k 个。

（一起做题时再把完整思路和注意点写在这里。）
