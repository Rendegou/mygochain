package main

import (
	"crypto/ed25519"
	"crypto/sha256"
	"fmt"
	"github.com/egoist/mygo/ui"
	"math/bits"
)

type hash = [32]byte

func digestOf(s string) hash { return sha256.Sum256([]byte(s)) }
func pair(l, r hash) hash {
	var buf [64]byte
	copy(buf[:32], l[:])
	copy(buf[32:], r[:])
	return sha256.Sum256(buf[:])
}
func root(xs [4]hash) hash { return pair(pair(xs[0], xs[1]), pair(xs[2], xs[3])) }
func proof(xs [4]hash, i int, leaf hash) hash {
	sibling := xs[i^1]
	branch := pair(leaf, sibling)
	if i%2 == 1 {
		branch = pair(sibling, leaf)
	}
	if i < 2 {
		return pair(branch, pair(xs[2], xs[3]))
	}
	return pair(pair(xs[0], xs[1]), branch)
}

type Lab struct {
	tab, leaf, amount, nonce, target, workA, workB int
	text, base, msg                                string
	fake, spent, found, fork                       bool
}

func (l *Lab) reset() {
	*l = Lab{tab: l.tab, text: "Go", base: "Go", amount: 7, target: 16, workA: 2, workB: 2}
}
func (l *Lab) transfer() {
	if l.spent {
		l.msg = "拒绝重复消费。凭证 A 已从可花集合移除。"
		return
	}
	sk := ed25519.NewKeyFromSeed(make([]byte, 32))
	bytes := []byte(fmt.Sprintf("A>Bob:%d", l.amount))
	sig := ed25519.Sign(sk, bytes)
	if l.fake {
		bytes = append(bytes, '0')
	}
	if !ed25519.Verify(sk.Public().(ed25519.PublicKey), bytes, sig) {
		l.msg = "验签失败。签名后改过金额，原凭证仍在。"
		return
	}
	if l.amount < 1 || l.amount > 19 {
		l.msg = "金额要给手续费留出 1 枚。"
		return
	}
	l.spent = true
	l.msg = fmt.Sprintf("A 已消耗。新凭证 B 为 %d，找零为 %d，费用为 1。", l.amount, 19-l.amount)
}
func (l *Lab) mine(n int) {
	for range n {
		if l.found {
			return
		}
		l.nonce++
		h := digestOf(fmt.Sprintf("Go:%d", l.nonce))
		l.found = int(h[0]) < l.target
	}
}
func (g *Game) laboratory(c *ui.Context, t palette) {
	l := &g.lab
	action := func(s string, f func()) {
		if button(c, s, s, t.soft, t.accent, 38).Clicked() {
			f()
			c.Invalidate()
		}
	}
	ui.Scroll(c).Fill().Padding(24).Gap(18).Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
			label(c, "体素实验室", 23, t.ink).Bold()
			space(c)
			action("重置实验", l.reset)
			action("返回课堂", func() { g.page = 0 })
		})
		ui.Row(c).Gap(7).FillWidth().Wrap().Children(func() {
			for i, name := range []string{"01  哈希雪崩", "02  默克尔证明", "03  钱包签名", "04  寻找 nonce", "05  分叉重组"} {
				bg, fg := t.paper, t.sub
				if l.tab == i {
					bg, fg = t.accent, t.paper
				}
				if button(c, name, name, bg, fg, 38).Clicked() {
					l.tab = i
					l.reset()
					c.Invalidate()
				}
			}
		})
		ui.Box(c).Height(226).FillWidth().Draw(func(p *ui.Painter, r ui.Rect) {
			w := world{p, r.X + r.W/2, r.Y + r.H*.68, 32}
			block := func(x, y float32, col ui.Color) { w.cube(x-.48, y-.48, 0, .96, .96, .95, col) }
			if l.tab == 0 {
				a, b := digestOf(l.base), digestOf(l.text)
				for i := 0; i < 256; i++ {
					col := t.line
					if (a[i/8]^b[i/8])&(1<<(i%8)) != 0 {
						col = t.accent
					}
					p.Fill(ui.Rect{X: w.x - 272 + float32(i%32)*17, Y: r.Y + 26 + float32(i/32)*21, W: 14, H: 17}, col, 3)
				}
			} else if l.tab == 1 {
				for i := 0; i < 4; i++ {
					x := float32(i)*2 - 3
					col := t.stone
					if i == l.leaf {
						col = t.accent
						if l.fake {
							col = ui.Hex("#eb8956")
						}
					}
					block(x, -x, col)
				}
				w.y -= 56
				block(-1.8, 1.8, t.grass)
				block(1.8, -1.8, t.grass)
				w.y -= 58
				block(0, 0, t.tree)
			} else if l.tab == 2 {
				for i := 0; i < 20; i++ {
					x := float32(i%10) - 4.5
					col := t.grass
					if l.spent {
						if i < l.amount {
							col = t.accent
						} else if i == 19 {
							col = t.stone
						}
					}
					block(x+float32(i/10), -x+float32(i/10), col)
				}
			} else if l.tab == 3 {
				for i := 0; i < 9; i++ {
					x := float32(i) - 4
					col := t.stone
					if l.nonce-8+i > 0 {
						col = t.accent
					}
					if i == 8 && l.found {
						col = t.grass
					}
					block(x, -x, col)
				}
			} else {
				for i := 0; i < min(9, l.workA); i++ {
					x := float32(i) - 4
					block(x, -x, t.accent)
				}
				w.y += 53
				for i := 0; i < min(9, l.workB); i++ {
					x := float32(i) - 4
					block(x, -x, t.grass)
				}
			}
		})
		ui.Column(c).FillWidth().Background(t.paper).Radius(14).Padding(20).Gap(14).Children(func() {
			report := func(s string) { label(c, s, 15, t.ink).FillWidth().LineHeight(1.55) }
			row := func(f func()) { ui.Row(c).Gap(9).FillWidth().Wrap().AlignItems(ui.Center).Children(f) }
			switch l.tab {
			case 0:
				note(c, "把 Go 改成 go。每个小格代表一位，蓝色表示与基准不同。", t.sub)
				row(func() {
					ui.TextInput(c.Key("hash"), &l.text).Width(250)
					action("设为基准", func() { l.base = l.text })
					action("切换首字母", func() {
						if l.text == "Go" {
							l.text = "go"
						} else {
							l.text = "Go"
						}
					})
				})
				a, b := digestOf(l.base), digestOf(l.text)
				n := 0
				for i := range a {
					n += bits.OnesCount8(a[i] ^ b[i])
				}
				report(fmt.Sprintf("翻转 %d / 256 位    ·    %.1f%%", n, float64(n)*100/256))
				label(c, fmt.Sprintf("基准   %x\n现在   %x", a, b), 13, t.accent).Font("Consolas").FillWidth()
			case 1:
				note(c, "选一笔交易，再改动它。只用两份兄弟哈希，沿原路径重新计算根。", t.sub)
				row(func() {
					for i := 0; i < 4; i++ {
						action(fmt.Sprintf("交易 %c", 'A'+i), func() { l.leaf = i; l.fake = false })
					}
					action("篡改 / 恢复", func() { l.fake = !l.fake })
				})
				xs := [4]hash{digestOf("A"), digestOf("B"), digestOf("C"), digestOf("D")}
				leaf := xs[l.leaf]
				if l.fake {
					leaf = digestOf("X")
				}
				actual, want := proof(xs, l.leaf, leaf), root(xs)
				report(fmt.Sprintf("交易 %c    ·    邻居 %c    ·    可信根 %.6x    ·    重算 %.6x    ·    匹配 %t", 'A'+l.leaf, 'A'+(l.leaf^1), want, actual, actual == want))
			case 2:
				note(c, "手上有一张 20 枚的凭证。先试试签名后偷改金额，再正常支付，最后重复花一次。", t.sub)
				row(func() {
					action("− 1", func() {
						if !l.spent {
							l.amount = max(1, l.amount-1)
						}
					})
					label(c, fmt.Sprintf("给 Bob  %d", l.amount), 16, t.ink)
					action("+ 1", func() {
						if !l.spent {
							l.amount = min(20, l.amount+1)
						}
					})
					action("篡改开关", func() { l.fake = !l.fake })
					action("签名并付款", l.transfer)
				})
				report(fmt.Sprintf("篡改金额 %t   ·   已消费 %t     %s", l.fake, l.spent, l.msg))
			case 3:
				note(c, "给 Go: 后面的数字加一，计算 SHA-256。首字节小于目标就停。试着调低目标，看同一批候选要多找多久。", t.sub)
				row(func() {
					action("试 1 次", func() { l.mine(1) })
					action("最多试 500 次", func() { l.mine(500) })
					action("目标 16 / 1", func() { l.target = 17 - l.target; l.nonce = 0; l.found = false })
				})
				report(fmt.Sprintf("目标 < %d    ·    尝试 %d 次    ·    已命中 %t", l.target, l.nonce, l.found))
				if l.nonce > 0 {
					h := digestOf(fmt.Sprintf("Go:%d", l.nonce))
					report(fmt.Sprintf("nonce = %d    首字节 = %d    哈希前缀 %x", l.nonce, h[0], h[:6]))
				}
			case 4:
				note(c, "两节点从相同进度出发。断开网络，让绿色节点多挖两块，再恢复网络。这里每块记一分工作。", t.sub)
				row(func() {
					action("断开网络", func() { l.fork = true; l.msg = "网络已分区" })
					for i := 0; i < 2; i++ {
						action([]string{"蓝队出块", "绿队出块"}[i], func() {
							if !l.fork {
								l.workA++
								l.workB++
							} else if i == 0 {
								l.workA++
							} else {
								l.workB++
							}
						})
					}
					action("恢复并同步", func() {
						if l.fork && l.workA == l.workB {
							l.msg = "同分，等待下一块打破平局。"
							return
						}
						l.msg = fmt.Sprintf("落后节点切换分支，工作差 %d。", max(l.workA, l.workB)-min(l.workA, l.workB))
						l.workA = max(l.workA, l.workB)
						l.workB = l.workA
						l.fork = false
					})
				})
				report(fmt.Sprintf("累计工作   蓝 %d    绿 %d    ·    仅显示最近 9 块    %s", l.workA, l.workB, l.msg))
			}
		})
	})
}
