# 17. 电话号码的字母组合 / Letter Combinations of a Phone Number

- 难度：中等
- 标签：哈希表、字符串、回溯
- 相关题型（本次筛选）：哈希表、字符串
- 官方学习计划专题：回溯
- 本仓库归入：`03-string`（字符串）
- 链接：https://leetcode.cn/problems/letter-combinations-of-a-phone-number/


## 题意（简述）

手机九宫格按键中，2-9 各对应若干字母。给定一段只含 2-9 的数字串，返回所有可能的字母组合。数字串为空时返回空列表。

> 这里只写自己的简短题意，做题时请以力扣原题为准：https://leetcode.cn/problems/letter-combinations-of-a-phone-number/

## 怎么练

1. 先自己想思路，再在 `solution.go` 里按函数签名实现。函数目前返回零值，留了 TODO。
2. 实现后，去掉 `solution_test.go` 里每条测试开头的 `t.Skip(...)`。
3. 在本仓库根目录运行：

```bash
go test ./...
```

只跑这一题：

```bash
go test ./03-string/0017-letter-combinations-of-a-phone-number
```

4. 华为机考一般要自己处理标准输入 / 标准输出，不要只满足力扣函数签名。可参考仓库里的 `cmd/stdio-template`。

## 思路位

数字到字母的映射用哈希表或数组保存，再回溯拼接。

（一起做题时再把完整思路和注意点写在这里。）
