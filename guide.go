package main

import (
	"fmt"
	"github.com/egoist/mygo/ui"
)

// Each worked example uses different values from the graded question.
type frame struct{ code, value, why string }

var guides = [][3]frame{
	{
		{"fmt.Println(\"星星\")", "星星", "只看括号。双引号把文字包起来，Println 负责读出来。fmt 是我们借用的工具包。"},
		{"fmt.Println(\"3 + 2\")", "3 + 2", "带引号的内容像一张照片，里面的加号不会动。先猜下一步拿掉引号会怎样。"},
		{"fmt.Println(3 + 2)", "5", "拿掉引号后，Go 先算再说。按「上一步」来回看，只有两个引号发生了变化。"},
	}, {
		{"gems := 4", "gems   →   4", "把变量画成小抽屉。:= 表示第一次贴上标签，并放入右侧的值。"},
		{"gems = gems + 3", "4 + 3   →   7", "从右往左读，先看旧抽屉里的数，算出 7，再把旧值换掉。"},
		{"fmt.Println(gems)", "7", "读变量时不用引号。若写成 \"gems\"，屏幕只会显示这四个字母。"},
	}, {
		{"n := 1", "n   →   1", "目标是加到 3 为止。循环像门卫，每次都要先看一次条件。"},
		{"for n < 3 { n++ }", "1 < 3  ✓     2 < 3  ✓", "第一次放行，n 从 1 变成 2。第二次又放行，n 从 2 变成 3。"},
		{"fmt.Println(n)", "3 < 3  ✕     输出 3", "第三次检查不通过，走到循环下面。条件如果写 <=，就会再多走一次。"},
	}, {
		{"bag := []int{6, 9}", "位置 0 → 6      位置 1 → 9", "切片像一排带编号的格子，编号从零开始。先指一指第二格。"},
		{"bag = append(bag, 2)", "[6  9  2]", "append 把 2 接到末尾，接住返回值后，bag 才知道自己变长了。"},
		{"fmt.Println(bag[1], len(bag))", "9   3", "下标 1 指第二格，而 len 计算格子总数。两者很容易混淆。"},
	}, {
		{"type Box struct{ N int }", "Box 里有一个整数格 N", "定义结构，就像画出一个表格模板。现在还没往里面填数。"},
		{"b := Box{N: 2}", "b.N   →   2", "按模板创建实例。点号可以指向这份实例里的某一栏。"},
		{"p := &b; p.N++", "b.N   →   3", "把位置而非副本交给 p。通过这个位置修改，原件的值也就跟着改了。"},
	}, {
		{"data := []byte(\"A\")", "[65]", "A 按 UTF-8 编码只占一个字节。哈希工具接收的是这样一串字节。"},
		{"h := sha256.Sum256(data)", "55 9a ea d0 …", "对 A 计算 SHA-256。这里用十六进制展示前四个字节。去实验室输入 A 就能核对。"},
		{"fmt.Println(len(h))", "32", "不论原文一个字还是一整页，指纹都是 32 字节。原文无法直接从指纹还原。"},
	}, {
		{"a := sha256.Sum256([]byte(\"A\"))", "A   →   55 9a …", "A 是父块。先给它拍一张短短的「指纹照」。"},
		{"prev := a", "后继块记住 55 9a …", "后继保存这张照片。以后要拿它和实际的父块比对。"},
		{"b := sha256.Sum256([]byte(\"B\"))", "prev == b   →   false", "把父块改成 B，指纹就换了，后继手上的旧照片没有变。两者对不上。"},
	}, {
		{"A   B   C   D", "四笔交易各有自己的指纹", "下面用 H 表示拼接再哈希。要证明 B 在树中，不需要把整棵树都带走。"},
		{"AB = H(A, B)", "拿到左边的 A，算出 AB", "B 在右边，所以 A 必须放前面。第一份证明就是 A 的指纹。"},
		{"root = H(AB, CD)", "再要一份 CD 的指纹", "把计算结果和可信根核对。这里只有两步，既不需要知道 C，也不需要知道 D 的原文。"},
	}, {
		{"u := map[string]int{\"x\": 9}", "x   →   9", "把 9 看成一张完整的票。x 是唯一编号，付款要把这张票全部交回。"},
		{"delete(u, \"x\")", "旧票 x 已移除", "这一笔要付 5，另有 1 手续费。新票能找回多少？"},
		{"u[\"y\"] = 5; u[\"z\"] = 3", "5 + 3 + 1 = 9", "收款人和付款人各拿到一张新票。再用旧编号 x 付款，账本就找不到了。"},
	}, {
		{"msg := []byte(\"给小链 2\")", "消息已经确定", "签名要绑定实际发送的字节。金额改成 3 就成了另一份消息。"},
		{"sig := ed25519.Sign(sk, msg)", "私钥 sk 留在发送者手里", "把签名和消息一起寄出，私钥不用也不该寄出去。"},
		{"ed25519.Verify(pk, msg, sig)", "原文 true    ·    偷改后 false", "pk 是与私钥配对的公钥。你可以在钱包实验里先打开篡改开关，再付款。"},
	}, {
		{"target := 10", "目标是比 10 小", "用手算的小数字代替复杂摘要。每一张候选票都会先算出一个数。"},
		{"h := 17", "17 < 10   →   false", "第一张没有命中。换一个 nonce，再计算一份新的哈希。"},
		{"h = 4", "4 < 10   →   true", "找到就停。验证者拿到 nonce 后只要重算一次。去实验室把目标降到 1 再试。"},
	}, {
		{"A:  0 — 1 — 2", "旧链累计工作 2", "这里每个新块都计一分。网络分开时，双方不一定看到相同的新块。"},
		{"B:  0 — 1 — 8 — 9", "新分支累计工作 3", "先确认所有块都有效。找到共同点 1，撤销旧块 2 的账本变化。"},
		{"0 — 1 — 8 — 9", "按顺序应用 8 和 9", "网络恢复后，旧分支被替换。原来只在块 2 中的交易可能需要重新排队。"},
	}, {
		{"msg → hash → root", "核对交易内容", "假设你是接收节点。先从实际交易重建根，核对是否和区块头里的值相同。"},
		{"prev → header → nonce", "核对父块和工作量", "确认能接到指定父块，把 nonce 放回头部，重新计算指纹并与目标比较。"},
		{"授权 → 未消费 → 守恒", "全部通过才更新账本", "这三步是简化模型。思考一下，若有人只重算哈希却伪造了签名，会在哪一步被拦住？"},
	},
}

func (g *Game) guideView(c *ui.Context, t palette) {
	i := g.guide - 1
	f := guides[g.chapter()][i]
	ui.Scroll(c).Grow(1).FillWidth().Gap(18).Padding(22).Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
			label(c, fmt.Sprintf("本章示范     %d / 3", i+1), 16, t.accent).Bold()
			space(c)
			if button(c, "closeGuide", "回到任务", t.paper, t.ink, 32).Clicked() {
				g.guide = 0
				c.Invalidate()
			}
		})
		ui.Box(c).Height(165).FillWidth().Draw(func(p *ui.Painter, r ui.Rect) { g.scene(p, r, t) })
		ui.Column(c).FillWidth().Gap(16).Padding(20).Background(t.paper).Radius(14).Children(func() {
			label(c, f.code, 17, t.ink).Font("Consolas").FillWidth().Bold()
			label(c, f.value, 16, t.accent).FillWidth().Bold()
			note(c, f.why, t.sub)
		})
		ui.Row(c).FillWidth().Children(func() {
			if button(c, "guideBack", "上一步", t.paper, t.ink, 38).Disabled(i == 0).Clicked() && i > 0 {
				g.guide--
				c.Invalidate()
			}
			space(c)
			s := "下一步   →"
			if i == 2 {
				s = "我来试试"
			}
			if button(c, "guideNext", s, t.accent, t.paper, 38).Clicked() {
				g.guide = (g.guide + 1) % 4
				c.Invalidate()
			}
		})
	})
}
