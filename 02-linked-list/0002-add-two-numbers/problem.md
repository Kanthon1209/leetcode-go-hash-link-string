# 2. 两数相加 / Add Two Numbers

- 难度：中等
- 标签：递归、链表、数学
- 相关题型（本次筛选）：链表
- 官方学习计划专题：链表
- 本仓库归入：`02-linked-list`（链表）
- 链接：https://leetcode.cn/problems/add-two-numbers/


## 题意（简述）

两条链表分别表示两个非负整数，个位在链表头部。把这两个数相加，结果也用同样的链表形式返回。每位是一个数字，可能产生进位。

> 这里只写自己的简短题意，做题时请以力扣原题为准：https://leetcode.cn/problems/add-two-numbers/

## 怎么练

1. 先自己想思路，再在 `solution.go` 里按函数签名实现。函数目前返回零值，留了 TODO。
2. 实现后，去掉 `solution_test.go` 里每条测试开头的 `t.Skip(...)`。
3. 在本仓库根目录运行：

```bash
go test ./...
```

只跑这一题：

```bash
go test ./02-linked-list/0002-add-two-numbers
```

4. 华为机考一般要自己处理标准输入 / 标准输出，不要只满足力扣函数签名。可参考仓库里的 `cmd/stdio-template`。

## 思路位

同时遍历两条链表并维护进位，注意最后可能多出一个进位节点。

（一起做题时再把完整思路和注意点写在这里。）
