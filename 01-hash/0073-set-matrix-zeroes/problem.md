# 73. 矩阵置零 / Set Matrix Zeroes

- 难度：中等
- 标签：数组、哈希表、矩阵
- 相关题型（本次筛选）：哈希表
- 官方学习计划专题：矩阵
- 本仓库归入：`01-hash`（哈希表）
- 链接：https://leetcode.cn/problems/set-matrix-zeroes/


## 题意（简述）

给定一个矩阵，如果某个位置的值是 0，就把该元素所在的整行和整列都改成 0。需要原地修改。

> 这里只写自己的简短题意，做题时请以力扣原题为准：https://leetcode.cn/problems/set-matrix-zeroes/

## 怎么练

1. 先自己想思路，再在 `solution.go` 里按函数签名实现。函数目前返回零值，留了 TODO。
2. 实现后，去掉 `solution_test.go` 里每条测试开头的 `t.Skip(...)`。
3. 在本仓库根目录运行：

```bash
go test ./...
```

只跑这一题：

```bash
go test ./01-hash/0073-set-matrix-zeroes
```

4. 华为机考一般要自己处理标准输入 / 标准输出，不要只满足力扣函数签名。可参考仓库里的 `cmd/stdio-template`。

## 思路位

可以先用哈希表记下要清零的行和列；进阶是用第一行、第一列做标记以节省空间。

（一起做题时再把完整思路和注意点写在这里。）
