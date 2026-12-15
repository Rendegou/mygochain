# ArcChain Studio

Windows x64 原生学习客户端。双击 ArcChain.exe，先点第一关的「本章示范」，再自己试。看不懂可以点提示，答错了可以随时换一块重跑。每过一章，去拼装工坊从空白拼出一段完整代码。随机远征会从学过的内容里挑最多五关，优先复习错题。

## 学习路线

- 01–03 学习输出、表达式、变量、条件和循环。
- 04–05 用切片、映射、函数、结构和指针处理小账本。
- 06–08 从字节到 SHA-256、父哈希和默克尔证明。
- 09–10 消费未花输出、找零和签名验证。仅使用公开练习密钥。
- 11–12 学习工作量、通道、取消、锁和分叉重组。
- 13 逐步组装简化节点的关键检查。这是教学模型，不具备真实网络或资金处理能力。

主线使用随程序编译的 Go 片段，自己填按本关写法检查。自由写可编辑完整程序，要求本机 PATH 中有 Go。点击本机运行后会以当前用户权限编译运行，请勿执行不信任的代码。自由写不自动判分，离开前点保存草稿。进度、错题与草稿保存在 %APPDATA%\ArcChain\progress.json。

## 扩展拼装课程

在 EXE 同级的 packs 目录放置 UTF-8 JSON 文件并重启，题目会追加到工坊。每个文件最多 1 MiB、1 至 200 题，每题 2 至 24 块，总计最多 1000 字节。pieces 按正确顺序写，空格和换行会原样拼接。工坊只展示参考结果，扩展文件不会作为程序执行。

```json
[{"title":"查出全部名字","task":"按 SQL 书写顺序从 pets 表选择 name 列。","pieces":["SELECT ","name ","FROM ","pets",";"],"output":"SELECT name FROM pets;","why":"先指定想看的列，再交代数据来自哪张表。"}]
```

## 源码维护

- courses/go.arc 存主线，每章六题。# 加两位编号、空格和章名。每行字段依次为标题、委托、含 @ 的 Go 主函数体、正确片段、两个错误片段、提示、复盘，使用竖线分隔。每种组合均须可编译，最后使用一次 fmt.Println 输出。标题是存档键，保持唯一稳定。只编译审查过的代码。
- internal/lesson 解析和格式化，cmd/bake 生成 variants_gen.go。修改主线后运行 go generate . 。新增章同步补 guide.go 和 courses/workshop.json。
- main.go 管状态和存档，view.go、studio.go、island.go、lab.go、workshop.go 分别负责主界面、编辑器、体素绘制、实验与拼装。
- PowerShell 7 下使用 Go 1.27.3 和锁定的 MyGo v0.9.0。运行 go test ./... 和 go vet ./...，再运行 go build -trimpath -ldflags="-s -w -H=windowsgui" -o dist\ArcChain.exe . 生成单文件客户端。

