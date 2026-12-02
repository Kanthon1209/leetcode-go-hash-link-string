# 华为软件机考 · Hot 100 针对性练习（Go）

对准 **2026 年 12 月 4 日（周五）上午 9:00** 的华为软件机考，从力扣官方学习计划「LeetCode 热题 100」里，筛出标签含 **哈希表 / 链表 / 字符串**、难度为 **中等** 的题目，用 Go 一题题练习。

今天是 **2026 年 11 月 30 日（周一）**，距考试大约 3 个完整练习日加今晚。

## 机考背景

来自华为 HR 的说明：

- 时间：2026-12-04 周五早上 9:00（另有 12.9、12.18、12.23、12.30 场次，已约尽量早的 12.4）
- 形式：3 道编程题
- 分数：满分 600，**200 分通过**
- 建议：把字符串、链表、哈希这几类数据结构的**中等题**刷熟练

### 务必注意：stdin / stdout

华为机考通常要**自己处理标准输入、标准输出**，不要只写力扣那种函数签名。本仓库每题仍按力扣签名留了 `solution.go`，方便对照题解和写单测；但你每做完一题，最好再用 `cmd/stdio-template` 练一遍「从 stdin 读、往 stdout 写」。

另外请在考试前确认机考支持的语言。若当天不能选 Go，这里练的是思路和数据结构，考前把读写模板改成你实际用的语言即可。

## 挑题说明

- 目标来源原先写的是 <https://leetcode.cn/studyplan/leetcode-hot-100/>，该地址现在已失效（页面显示「未找到学习计划」）。
- **实际核对来源**：官方学习计划 [LeetCode 热题 100](https://leetcode.cn/studyplan/top-100-liked/)（slug：`top-100-liked`）。
- 题目列表、难度、标签均于 **2026-11-30** 通过力扣 GraphQL 接口 `studyPlanV2Detail(planSlug: "top-100-liked")` 现场拉取，不以记忆编题。原始元数据见 `sources/hot100-top-100-liked-2026-11-30.json`（只有题号、标题、难度、标签，没有原题题面）。
- 当时该计划共 100 题、17 个专题，难度分布：简单 20、中等 68、困难 12。
- **主练习集（27 道）**：官方标签含 `哈希表 hash-table`、`链表 linked-list` 或 `字符串 string`，且难度为中等。一题只放一次，在目录和题单里标出全部相关标签。
- 交叉题按「更主要的题型 / 官方专题」归入一个子目录，并在下表注明。
- 同类简单题放在文末「补充复习」；困难题放在「选做」。主清单只含中等题。
- `solution.go` 目前只有函数签名和 TODO，**没有写完整题解**，方便一题题一起做。

## 目录怎么用

```text
G:\huawei-leetcode
├── README.md
├── go.mod                          # module huawei-leetcode
├── cmd/stdio-template/main.go      # 机考 stdin/stdout 通用模板
├── pkg/listnode/                   # 本地调试用的链表工具（题目包内仍各自定义 ListNode）
├── pkg/treenode/
├── sources/                        # 本次核对用的官方题单元数据
├── 01-hash/                        # 主归类：哈希表（6 题）
├── 02-linked-list/                 # 主归类：链表（8 题）
└── 03-string/                      # 主归类：字符串（13 题）
```

每题一个子目录，里面是：

- `problem.md`：链接、标签、自己写的简短题意（不是力扣原题照抄）
- `solution.go`：函数签名 + TODO
- `solution_test.go`：几条基本测例，默认 `t.Skip`，避免未实现时测试失败

在仓库根目录打开终端：

```bash
cd G:\huawei-leetcode
go test ./...
```

实现某一题后，去掉该题 `solution_test.go` 里每条测试开头的：

```go
t.Skip("实现 xxx 后去掉本行，再运行 go test")
```

然后只跑这一题：

```bash
go test ./01-hash/0049-group-anagrams
```

练习标准输入输出：

```bash
go run ./cmd/stdio-template
```

## 主练习集：中等题（27 道）

链接一律指向 leetcode.cn。

### 01-hash 哈希表（6 题）

| 题号 | 题目 | 相关标签 | 官方专题 | 链接 |
| --- | --- | --- | --- | --- |
| 49 | 字母异位词分组 / Group Anagrams | 哈希表、字符串 | 哈希 | https://leetcode.cn/problems/group-anagrams/ |
| 128 | 最长连续序列 / Longest Consecutive Sequence | 哈希表 | 哈希 | https://leetcode.cn/problems/longest-consecutive-sequence/ |
| 560 | 和为 K 的子数组 / Subarray Sum Equals K | 哈希表 | 子串 | https://leetcode.cn/problems/subarray-sum-equals-k/ |
| 73 | 矩阵置零 / Set Matrix Zeroes | 哈希表 | 矩阵 | https://leetcode.cn/problems/set-matrix-zeroes/ |
| 347 | 前 K 个高频元素 / Top K Frequent Elements | 哈希表 | 堆 | https://leetcode.cn/problems/top-k-frequent-elements/ |
| 105 | 从前序与中序遍历序列构造二叉树 / Construct Binary Tree from Preorder and Inorder Traversal | 哈希表 | 二叉树 | https://leetcode.cn/problems/construct-binary-tree-from-preorder-and-inorder-traversal/ |

105 官方在「二叉树」专题，因标签含哈希表收入主清单；时间紧可后置。哈希表主要用于加速中序下标查找。

### 02-linked-list 链表（8 题）

| 题号 | 题目 | 相关标签 | 官方专题 | 链接 |
| --- | --- | --- | --- | --- |
| 142 | 环形链表 II / Linked List Cycle II | 哈希表、链表 | 链表 | https://leetcode.cn/problems/linked-list-cycle-ii/ |
| 2 | 两数相加 / Add Two Numbers | 链表 | 链表 | https://leetcode.cn/problems/add-two-numbers/ |
| 19 | 删除链表的倒数第 N 个结点 / Remove Nth Node From End of List | 链表 | 链表 | https://leetcode.cn/problems/remove-nth-node-from-end-of-list/ |
| 24 | 两两交换链表中的节点 / Swap Nodes in Pairs | 链表 | 链表 | https://leetcode.cn/problems/swap-nodes-in-pairs/ |
| 138 | 随机链表的复制 / Copy List with Random Pointer | 哈希表、链表 | 链表 | https://leetcode.cn/problems/copy-list-with-random-pointer/ |
| 148 | 排序链表 / Sort List | 链表 | 链表 | https://leetcode.cn/problems/sort-list/ |
| 146 | LRU 缓存 / LRU Cache | 哈希表、链表 | 链表 | https://leetcode.cn/problems/lru-cache/ |
| 114 | 二叉树展开为链表 / Flatten Binary Tree to Linked List | 链表 | 二叉树 | https://leetcode.cn/problems/flatten-binary-tree-to-linked-list/ |

114 官方在「二叉树」专题，因标签含链表收入主清单；时间紧可后置。142、138、146 同时带哈希表标签，做的时候两种思路都可以练。

### 03-string 字符串（13 题）

| 题号 | 题目 | 相关标签 | 官方专题 | 链接 |
| --- | --- | --- | --- | --- |
| 3 | 无重复字符的最长子串 / Longest Substring Without Repeating Characters | 哈希表、字符串 | 滑动窗口 | https://leetcode.cn/problems/longest-substring-without-repeating-characters/ |
| 438 | 找到字符串中所有字母异位词 / Find All Anagrams in a String | 哈希表、字符串 | 滑动窗口 | https://leetcode.cn/problems/find-all-anagrams-in-a-string/ |
| 208 | 实现 Trie (前缀树) / Implement Trie (Prefix Tree) | 哈希表、字符串 | 图论 | https://leetcode.cn/problems/implement-trie-prefix-tree/ |
| 17 | 电话号码的字母组合 / Letter Combinations of a Phone Number | 哈希表、字符串 | 回溯 | https://leetcode.cn/problems/letter-combinations-of-a-phone-number/ |
| 22 | 括号生成 / Generate Parentheses | 字符串 | 回溯 | https://leetcode.cn/problems/generate-parentheses/ |
| 79 | 单词搜索 / Word Search | 字符串 | 回溯 | https://leetcode.cn/problems/word-search/ |
| 131 | 分割回文串 / Palindrome Partitioning | 字符串 | 回溯 | https://leetcode.cn/problems/palindrome-partitioning/ |
| 394 | 字符串解码 / Decode String | 字符串 | 栈 | https://leetcode.cn/problems/decode-string/ |
| 763 | 划分字母区间 / Partition Labels | 哈希表、字符串 | 贪心算法 | https://leetcode.cn/problems/partition-labels/ |
| 139 | 单词拆分 / Word Break | 哈希表、字符串 | 动态规划 | https://leetcode.cn/problems/word-break/ |
| 5 | 最长回文子串 / Longest Palindromic Substring | 字符串 | 多维动态规划 | https://leetcode.cn/problems/longest-palindromic-substring/ |
| 1143 | 最长公共子序列 / Longest Common Subsequence | 字符串 | 多维动态规划 | https://leetcode.cn/problems/longest-common-subsequence/ |
| 72 | 编辑距离 / Edit Distance | 字符串 | 多维动态规划 | https://leetcode.cn/problems/edit-distance/ |

3、438、17、208、763、139 同时带哈希表标签，归入字符串是因为题面和练手更偏字符串 / 滑窗 / 前缀树。

## 建议安排（11.30 今晚 → 12.4 考前）

四天要刷完 27 道中等偏满，建议抓「必刷」，其余有余力再做。

**必刷（更贴近机考常见写法，约 18 题）**

- 哈希：49、128、560、3、438
- 链表：2、19、24、142、138、148、146
- 字符串：394、5、17、22、763、139

**有余力**：73、347、208、79、131、72、1143

**时间不够可后置**（更偏二叉树）：105、114

### 11 月 30 日周一晚（今天）

1. 读完本说明，在本目录运行 `go test ./...`，确认 Go 环境可用（未实现的题会显示 skip，这是正常的）。
2. 先在力扣上快速过一遍补充清单里的简单题，尤其是：1 两数之和、206 反转链表、21 合并两个有序链表、141 环形链表、20 有效的括号。这些是后面中等题的底座。
3. **主清单第一题做 49. 字母异位词分组**（官方哈希专题的第一道中等题，同时练哈希和字符串）。
4. 打开 `cmd/stdio-template`，看一眼机考读写方式。

### 12 月 1 日周二：哈希与滑动窗口

- 128 最长连续序列、560 和为 K 的子数组、3 无重复字符的最长子串、438 找到字符串中所有字母异位词
- 若顺利，接着 347、763、73
- 晚上任选 1 道，按机考方式改成 stdin/stdout 再写一遍

### 12 月 2 日周三：链表

- 如前一晚没做，先补 160 相交链表、234 回文链表
- 必刷：2、19、24、142，然后 138、148、146
- 146 LRU 和 138 随机链表复制会更花时间，建议留出完整一块时间，不要挤在很晚

### 12 月 3 日周四：字符串与回看

- 必刷：394、17、22、5、139
- 有余力：131、79、208、72
- 下午或晚上回头看不会的题，计时做 2～3 道，并专门练读入输出
- 不要再开新的困难题

### 12 月 4 日周五早上 9:00 机考

- 不再刷新题；只看自己的笔记和易错点（越界、空链表、进位、窗口收缩、哈希计数漏更新）
- 提前想清楚：第一行读什么、多组输入有没有、链表在机考里通常怎么给出

## 补充复习：同类简单题（8 道，建议很快过一遍）

这些不在主清单里，但做中等题之前很有用。

| 题号 | 题目 | 难度 | 相关标签 | 官方专题 | 链接 |
| --- | --- | --- | --- | --- | --- |
| 1 | 两数之和 / Two Sum | 简单 | 哈希表 | 哈希 | https://leetcode.cn/problems/two-sum/ |
| 160 | 相交链表 / Intersection of Two Linked Lists | 简单 | 哈希表、链表 | 链表 | https://leetcode.cn/problems/intersection-of-two-linked-lists/ |
| 206 | 反转链表 / Reverse Linked List | 简单 | 链表 | 链表 | https://leetcode.cn/problems/reverse-linked-list/ |
| 234 | 回文链表 / Palindrome Linked List | 简单 | 链表 | 链表 | https://leetcode.cn/problems/palindrome-linked-list/ |
| 141 | 环形链表 / Linked List Cycle | 简单 | 哈希表、链表 | 链表 | https://leetcode.cn/problems/linked-list-cycle/ |
| 21 | 合并两个有序链表 / Merge Two Sorted Lists | 简单 | 链表 | 链表 | https://leetcode.cn/problems/merge-two-sorted-lists/ |
| 20 | 有效的括号 / Valid Parentheses | 简单 | 字符串 | 栈 | https://leetcode.cn/problems/valid-parentheses/ |
| 169 | 多数元素 / Majority Element | 简单 | 哈希表 | 技巧 | https://leetcode.cn/problems/majority-element/ |

## 选做：同类困难题（5 道，考前不必强求）

| 题号 | 题目 | 难度 | 相关标签 | 官方专题 | 链接 |
| --- | --- | --- | --- | --- | --- |
| 76 | 最小覆盖子串 / Minimum Window Substring | 困难 | 哈希表、字符串 | 子串 | https://leetcode.cn/problems/minimum-window-substring/ |
| 41 | 缺失的第一个正数 / First Missing Positive | 困难 | 哈希表 | 普通数组 | https://leetcode.cn/problems/first-missing-positive/ |
| 25 | K 个一组翻转链表 / Reverse Nodes in k-Group | 困难 | 链表 | 链表 | https://leetcode.cn/problems/reverse-nodes-in-k-group/ |
| 23 | 合并 K 个升序链表 / Merge k Sorted Lists | 困难 | 链表 | 链表 | https://leetcode.cn/problems/merge-k-sorted-lists/ |
| 32 | 最长有效括号 / Longest Valid Parentheses | 困难 | 字符串 | 动态规划 | https://leetcode.cn/problems/longest-valid-parentheses/ |

时间只够看一眼的话，优先 25（在 24 的基础上加分组）和 76（在 3、438 的滑窗基础上加深）。

## 来源

- 官方学习计划页：https://leetcode.cn/studyplan/top-100-liked/
- 已失效的旧地址（本次核对确认 404 / 未找到学习计划）：https://leetcode.cn/studyplan/leetcode-hot-100/
- 接口：`POST https://leetcode.cn/graphql/`，查询 `studyPlanV2Detail(planSlug: "top-100-liked")`
- 拉取时间：2026-11-30（Asia/Shanghai）
