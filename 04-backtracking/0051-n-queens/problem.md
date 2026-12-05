# 51. N 皇后 / N-Queens

- 难度：困难
- 标签：数组、回溯
- 官方学习计划专题：回溯
- 本仓库归入：`04-backtracking`（回溯）
- 链接：https://leetcode.cn/problems/n-queens/

## 题意（简述）

在 n×n 棋盘上放置 n 个皇后，使任意两个皇后都不在同一行、同一列或同一条对角线上。返回所有不同的棋盘布局。

> 这里只写自己的简短题意，做题时请以力扣原题为准：https://leetcode.cn/problems/n-queens/

## 怎么练

从第一行开始逐行放置皇后。用列标记和两条对角线标记跳过冲突位置；递归处理下一行后撤销标记，继续尝试其他位置。

在本仓库根目录运行：

```bash
go test ./04-backtracking/0051-n-queens
```
