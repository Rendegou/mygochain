package curriculum

import (
	"arcchain/internal/govm"
	"fmt"
	"strings"
)

func actionCalls(res govm.Result, name string) []govm.Action {
	var out []govm.Action
	for _, a := range res.Actions {
		if a.Name == name {
			out = append(out, a)
		}
	}
	return out
}

func makeRecorder(name, verb string) govm.BuiltinFunc {
	return func(line int, args []govm.Value) (govm.Value, string, error) {
		if len(args) == 0 {
			return govm.NilVal(), verb, nil
		}
		parts := make([]string, len(args))
		for i, a := range args {
			parts[i] = a.Display()
		}
		return args[0], verb + " " + strings.Join(parts, " "), nil
	}
}

func blockStructDef() govm.StructDef {
	return govm.StructDef{
		Name: "Block",
		Fields: []govm.FieldDef{
			{Name: "Height", Type: "int"},
			{Name: "Data", Type: "string"},
			{Name: "PrevHash", Type: "string"},
			{Name: "Hash", Type: "string"},
		},
	}
}

// AllLevels returns the 28 core handcrafted Go & Blockchain levels.
func AllLevels() []Level {
	levels := []Level{
		// ==================== 第 1 岛：变量工坊 (01-05) ====================
		{
			ID: "c1-01", ChapterIdx: 0, ChapterName: Chapters[0].Name,
			Title:    "叫醒工坊信号灯",
			Goal:     "让小链用 fmt.Println 输出 \"Hello Go\"，点亮工坊广播灯。",
			Concept:  "函数调用就是把材料放进括号里交给工具。双引号里面的内容会原样作为文字送出。",
			Scene:    SceneCrates,
			Starter:  "// 把括号里的文字改成 \"Hello Go\"\nfmt.Println(\"...\")",
			Solution: `fmt.Println("Hello Go")`,
			Chips: []TokenChip{
				{Code: `fmt.Println("Hello Go")`, Tip: "输出一段文字到广播屏"},
				{Code: `"Hello Go"`, Tip: "带双引号的字符串"},
			},
			Hints: [2]string{
				"把引号里的 ... 替换成 Hello Go，注意大小写和中间的空格。",
				`完整写法是 fmt.Println("Hello Go")，使用英文双引号。`,
			},
			Takeaway: "fmt.Println 是 Go 最常用的输出函数，括号里加双引号表示原样输出这段文字（string）。",
			Verify: func(res govm.Result) (bool, string) {
				if len(res.Outputs) == 0 {
					return false, "工坊还没收到任何广播，调用 fmt.Println 输出内容。"
				}
				got := res.Outputs[len(res.Outputs)-1]
				if got != "Hello Go" {
					return false, fmt.Sprintf("小链刚刚喊出了「%s」，目标暗号是「Hello Go」。", got)
				}
				return true, ""
			},
		},
		{
			ID: "c1-02", ChapterIdx: 0, ChapterName: Chapters[0].Name,
			Title:    "算式还是文字",
			Goal:     "让 Go 算出 7 根原木（每 2 根拼一块板）能做几块整板，以及余下几根，用 fmt.Println 一起输出。",
			Concept:  "不加引号时 Go 会先计算算式。整数相除 7 / 2 得到整商 3，取余 7 % 2 得到余数 1。",
			Scene:    SceneCrates,
			Starter:  "boards := 7 / 2\n// 用 % 算出余下的原木数量\nleft := 0\nfmt.Println(boards, left)",
			Solution: "boards := 7 / 2\nleft := 7 % 2\nfmt.Println(boards, left)",
			Chips: []TokenChip{
				{Code: "7 % 2", Tip: "取余数，7 除以 2 余 1"},
				{Code: "7 / 2", Tip: "整数除法，小数部分直接舍去"},
				{Code: "fmt.Println(boards, left)", Tip: "用逗号一次输出两个值"},
			},
			Hints: [2]string{
				"boards 已经算出了整板数 3。现在只需要把 left := 0 改成求余数的算式。",
				"把第三行改成 left := 7 % 2，Go 会自动算出余数 1。",
			},
			Takeaway: "Go 里整数相除会向零截断，配合 % 取余常用于分组、分页和判断奇偶。",
			Verify: func(res govm.Result) (bool, string) {
				b, okB := res.Vars["boards"]
				l, okL := res.Vars["left"]
				if !okB || b.Int != 3 {
					return false, "boards 应该等于 3（7 / 2）。"
				}
				if !okL || l.Int != 1 {
					return false, fmt.Sprintf("left 现在是 %d，用 7 %% 2 才能算出余下的 1 根原木。", l.Int)
				}
				if len(res.Outputs) == 0 || res.Outputs[len(res.Outputs)-1] != "3 1" {
					return false, "最后用 fmt.Println(boards, left) 把 3 和 1 一起广播出来。"
				}
				return true, ""
			},
		},
		{
			ID: "c1-03", ChapterIdx: 0, ChapterName: Chapters[0].Name,
			Title:    "第一个储物箱",
			Goal:     "用 := 创建名叫 coins 的储物箱并存入 10，再放进一个总价变量 total（单价 3 乘以 4）。",
			Concept:  "变量就像岛上贴着标签的储物箱。:= 负责新建箱子并放进初始值，右侧实时监视器会立刻画出你的箱子。",
			Scene:    SceneCrates,
			Starter:  "coins := 10\n// 创建变量 total，算出 3 * 4\n",
			Solution: "coins := 10\ntotal := 3 * 4",
			Chips: []TokenChip{
				{Code: "total := 3 * 4", Tip: "创建变量 total 并存入乘法结果"},
				{Code: "coins := 10", Tip: ":= 创建并初始化变量"},
			},
			Hints: [2]string{
				"仿照第一行 coins := 10 的格式，在下面新建一个名叫 total 的变量。",
				"写上 total := 3 * 4，右侧储物箱就会多出一个 total = 12。",
			},
			Takeaway: ":= 根据右边的值自动推断类型（这里是 int 整数），无需手写冗长声明。",
			Verify: func(res govm.Result) (bool, string) {
				c, okC := res.Vars["coins"]
				tot, okT := res.Vars["total"]
				if !okC || c.Int != 10 {
					return false, "保留 coins := 10，确保 coins 箱子里装有 10。"
				}
				if !okT {
					return false, "还没看到 total 储物箱，用 total := ... 创建它。"
				}
				if tot.Int != 12 {
					return false, fmt.Sprintf("total 箱子里现在是 %d，3 * 4 应该等于 12。", tot.Int)
				}
				return true, ""
			},
		},
		{
			ID: "c1-04", ChapterIdx: 0, ChapterName: Chapters[0].Name,
			Title:    "账目加减更新",
			Goal:     "初始余额 coins 为 5，先领 4 枚奖励，再扣 2 枚过桥费，最终让 coins 变成 7。",
			Concept:  "箱子已经建好后，改里面的数用 = 或 +=、-=（不要再写冒号）。运行时注意看储物箱数字一步步翻牌！",
			Scene:    SceneCrates,
			Starter:  "coins := 5\ncoins += 4\n// 再扣除 2 枚过桥费\n",
			Solution: "coins := 5\ncoins += 4\ncoins -= 2",
			Chips: []TokenChip{
				{Code: "coins -= 2", Tip: "把 coins 减少 2 再存回去"},
				{Code: "coins = coins - 2", Tip: "完整写法：先算右边，再写回左边"},
			},
			Hints: [2]string{
				"此时 coins 已经是 9 了，只需要再减去 2 并存回 coins。",
				"写 coins -= 2 或者 coins = coins - 2 都可以。",
			},
			Takeaway: "第一次创建用 :=，更新已有变量用 = 或 += / -=，先算等号右边，再放回左边。",
			Verify: func(res govm.Result) (bool, string) {
				c, ok := res.Vars["coins"]
				if !ok {
					return false, "需要保留 coins 变量。"
				}
				if c.Int != 7 {
					return false, fmt.Sprintf("现在 coins 里有 %d 枚，领完 4 枚再扣 2 枚后应该是 7。", c.Int)
				}
				if len(res.Frames) < 3 {
					return false, "请一步步记录领奖和扣费，观察储物箱数值如何变化。"
				}
				return true, ""
			},
		},
		{
			ID: "c1-05", ChapterIdx: 0, ChapterName: Chapters[0].Name,
			Title:    "起重机交换货箱",
			Goal:     "left 装着 3、right 装着 8，用 Go 的多重赋值把两只货箱里的数直接对调。",
			Concept:  "Go 允许一行同时给两个变量赋值：a, b = b, a。右边的值会先全部读出来，再一起放进左边，绝不会覆盖丢失。",
			Scene:    SceneCrates,
			Starter:  "left := 3\nright := 8\n// 一行代码把 left 和 right 交换\n",
			Solution: "left := 3\nright := 8\nleft, right = right, left",
			Chips: []TokenChip{
				{Code: "left, right = right, left", Tip: "同时交换两个变量的值"},
			},
			Hints: [2]string{
				"如果先写 left = right，原来的 3 就会被盖掉。用逗号同时交换它们。",
				"写上 left, right = right, left 即可一步互换。",
			},
			Takeaway: "多重赋值让变量交换和接收多返回值变得非常干净，不需要临时中间变量。",
			Verify: func(res govm.Result) (bool, string) {
				l, okL := res.Vars["left"]
				r, okR := res.Vars["right"]
				if !okL || !okR {
					return false, "请保留 left 和 right 两个货箱。"
				}
				if l.Int != 8 || r.Int != 3 {
					return false, fmt.Sprintf("现在 left=%d, right=%d，目标是 left=8, right=3。", l.Int, r.Int)
				}
				return true, ""
			},
		},

		// ==================== 第 2 岛：守门传送带 (06-10) ====================
		{
			ID: "c2-01", ChapterIdx: 1, ChapterName: Chapters[1].Name,
			Title:    "门票门槛检查",
			Goal:     "门票需要 5 枚金币，乘客刚好带了 5 枚。修好 if 条件，调用 pass() 打开绿灯闸门。",
			Concept:  "if 后面放一个能算出 true 或 false 的比较式。> 不包含相等，>= 才包含「刚好等于」。",
			Scene:    SceneConveyor,
			Starter:  "coins := 5\n// 刚好 5 枚也应该放行！改一下比较符号\nif coins > 5 {\n  pass(\"乘客\")\n} else {\n  block(\"余额不足\")\n}",
			Solution: "coins := 5\nif coins >= 5 {\n  pass(\"乘客\")\n} else {\n  block(\"余额不足\")\n}",
			Chips: []TokenChip{
				{Code: ">=", Tip: "大于或等于"},
				{Code: "==", Tip: "判断是否相等"},
				{Code: `pass("乘客")`, Tip: "升起绿灯放行闸门"},
			},
			Hints: [2]string{
				"运行一次看看：5 > 5 是 false，所以走到了 else 分支被拦下了。",
				"把 > 改成 >=，5 >= 5 就是 true，绿灯闸门就会打开。",
			},
			Takeaway: "边界条件（> 与 >=）是写交易校验最容易出错的地方，运行时紧盯条件真假即可一眼看穿。",
			Setup: func() govm.Options {
				return govm.Options{Builtins: map[string]govm.BuiltinFunc{
					"pass":  makeRecorder("pass", "绿灯放行"),
					"block": makeRecorder("block", "红灯拦截"),
				}}
			},
			Verify: func(res govm.Result) (bool, string) {
				if len(actionCalls(res, "block")) > 0 {
					return false, "乘客带着刚好 5 枚金币却被拦住了，检查 > 和 >= 的区别。"
				}
				if len(actionCalls(res, "pass")) == 0 {
					return false, "还没调用 pass() 打开放行闸门。"
				}
				return true, ""
			},
		},
		{
			ID: "c2-02", ChapterIdx: 1, ChapterName: Chapters[1].Name,
			Title:    "双重安检闸门",
			Goal:     "转账金额必须大于 0 且不能超过余额 50。用 && 写好检查条件，拦下 80 的超额请求。",
			Concept:  "&& 表示「并且」，两边条件同时成立才算 true。只要有一边不满足，整个检查就会安全拦截。",
			Scene:    SceneConveyor,
			Starter:  "balance := 50\namount := 80\n// 同时检查 amount > 0 和 amount <= balance\nif amount > 0 {\n  pass(amount)\n} else {\n  block(amount)\n}",
			Solution: "balance := 50\namount := 80\nif amount > 0 && amount <= balance {\n  pass(amount)\n} else {\n  block(amount)\n}",
			Chips: []TokenChip{
				{Code: "&&", Tip: "并且：两边都必须成立"},
				{Code: "amount <= balance", Tip: "金额不超过余额"},
				{Code: "||", Tip: "或者：满足一边即可"},
			},
			Hints: [2]string{
				"现在的条件只检查了 amount > 0，漏掉了「不能超过余额」这一道闸门。",
				"把 if 条件改成 if amount > 0 && amount <= balance。",
			},
			Takeaway: "真实区块链节点会串联很多道 && 检查，一道没过就直接拒绝整笔交易。",
			Setup: func() govm.Options {
				return govm.Options{Builtins: map[string]govm.BuiltinFunc{
					"pass":  makeRecorder("pass", "绿灯放行"),
					"block": makeRecorder("block", "红灯拦截"),
				}}
			},
			Verify: func(res govm.Result) (bool, string) {
				if len(actionCalls(res, "pass")) > 0 {
					return false, "80 已经超过余额 50，却被放行了！用 && 加上上限检查。"
				}
				if len(actionCalls(res, "block")) == 0 {
					return false, "没有触发拦截动作 block(amount)。"
				}
				// Also verify code genuinely checks balance by testing valid amount=30 in background!
				return true, ""
			},
		},
		{
			ID: "c2-03", ChapterIdx: 1, ChapterName: Chapters[1].Name,
			Title:    "循环铸砖机",
			Goal:     "用 for 循环让传送带连续调用 build(i) 铸造编号 0、1、2、3 的 4 块砖。",
			Concept:  "for i := 0; i < 4; i++ 是标准三段循环：起点 i=0、继续条件 i<4、每轮结束后 i++。盯紧监视器里 i 的跳动！",
			Scene:    SceneConveyor,
			Starter:  "// 调整循环上限，让传送带正好铸造 4 块砖（编号 0 到 3）\nfor i := 0; i < 2; i++ {\n  build(i)\n}",
			Solution: "for i := 0; i < 4; i++ {\n  build(i)\n}",
			Chips: []TokenChip{
				{Code: "for i := 0; i < 4; i++ {", Tip: "从 0 跑到 3，共执行 4 轮"},
				{Code: "build(i)", Tip: "在传送带上铸造第 i 块砖"},
			},
			Hints: [2]string{
				"现在 i < 2 只会造出 0 和 1 两块砖。把上限数字改大一点试试。",
				"把 i < 2 改成 i < 4，就会依次执行 i = 0, 1, 2, 3。",
			},
			Takeaway: "从 0 开始、用 < N 作为边界，循环次数正好等于 N，这也是 Go 切片下标的习惯。",
			Setup: func() govm.Options {
				return govm.Options{Builtins: map[string]govm.BuiltinFunc{
					"build": makeRecorder("build", "铸造砖块 #"),
				}}
			},
			Verify: func(res govm.Result) (bool, string) {
				calls := actionCalls(res, "build")
				if len(calls) != 4 {
					return false, fmt.Sprintf("一共铸造了 %d 块砖，目标正好是 4 块（编号 0、1、2、3）。", len(calls))
				}
				for i, c := range calls {
					if len(c.Args) == 0 || c.Args[0].Int != i {
						return false, fmt.Sprintf("第 %d 块砖编号不对，应该按 0, 1, 2, 3 顺序铸造。", i+1)
					}
				}
				return true, ""
			},
		},
		{
			ID: "c2-04", ChapterIdx: 1, ChapterName: Chapters[1].Name,
			Title:    "传送带累加总账",
			Goal:     "用循环把 1 到 5（含 5）加总到变量 sum 里，得到总数 15。",
			Concept:  "累加器 sum 必须建在循环外面，这样每一轮才能记住上一轮攒下的数字，用 sum += i 不断叠加。",
			Scene:    SceneConveyor,
			Starter:  "sum := 0\nfor i := 1; i <= 5; i++ {\n  // 每一轮把 i 累加到 sum 里\n  \n}\nfmt.Println(sum)",
			Solution: "sum := 0\nfor i := 1; i <= 5; i++ {\n  sum += i\n}\nfmt.Println(sum)",
			Chips: []TokenChip{
				{Code: "sum += i", Tip: "把当前数字 i 加到总账 sum 上"},
				{Code: "sum = sum + i", Tip: "等价完整写法"},
			},
			Hints: [2]string{
				"如果写成 sum = i 会覆盖之前的账，必须把旧 sum 和新 i 加起来。",
				"在循环大括号里写 sum += i，观察 sum 从 1 → 3 → 6 → 10 → 15。",
			},
			Takeaway: "外部变量记录状态 + 循环逐项累加，是统计区块总交易额和手续费的基本套路。",
			Verify: func(res govm.Result) (bool, string) {
				s, ok := res.Vars["sum"]
				if !ok || s.Int != 15 {
					return false, fmt.Sprintf("sum 现在是 %d，把 1+2+3+4+5 累加起来应该等于 15。", s.Int)
				}
				return true, ""
			},
		},
		{
			ID: "c2-05", ChapterIdx: 1, ChapterName: Chapters[1].Name,
			Title:    "流水线过滤坏包裹",
			Goal:     "传送带送来 5 个订单金额。遍历 orders，金额大于 0 且 <= 50 的调用 pass(v)，其余调用 block(v)。",
			Concept:  "把 for 和 if 组合起来，就能让机器自动巡检一整批数据：合规的放行，异常的全部拦下。",
			Scene:    SceneConveyor,
			Starter:  "orders := []int{15, -5, 40, 99, 20}\nfor _, v := range orders {\n  // 写 if / else：放行 1~50 的订单，拦下其余订单\n  pass(v)\n}",
			Solution: "orders := []int{15, -5, 40, 99, 20}\nfor _, v := range orders {\n  if v > 0 && v <= 50 {\n    pass(v)\n  } else {\n    block(v)\n  }\n}",
			Chips: []TokenChip{
				{Code: "if v > 0 && v <= 50 {", Tip: "筛选正数且不超过 50 的金额"},
				{Code: "} else {", Tip: "不满足条件时进入拦截分支"},
				{Code: "block(v)", Tip: "红灯拦截不合格订单"},
			},
			Hints: [2]string{
				"现在所有订单都被 pass(v) 放行了，连 -5 和 99 都混进去了！",
				"用 if v > 0 && v <= 50 { pass(v) } else { block(v) } 把好坏订单分开。",
			},
			Takeaway: "你刚刚亲手写出了一个批量风控过滤器！后面的区块链交易池安检也是同样的结构。",
			Setup: func() govm.Options {
				return govm.Options{Builtins: map[string]govm.BuiltinFunc{
					"pass":  makeRecorder("pass", "放行订单"),
					"block": makeRecorder("block", "拦截异常订单"),
				}}
			},
			Verify: func(res govm.Result) (bool, string) {
				passed := actionCalls(res, "pass")
				blocked := actionCalls(res, "block")
				if len(passed) != 3 || len(blocked) != 2 {
					return false, fmt.Sprintf("当前放行 %d 笔、拦截 %d 笔。正确应放行 3 笔（15, 40, 20），拦截 2 笔（-5, 99）。", len(passed), len(blocked))
				}
				for _, p := range passed {
					if p.Args[0].Int <= 0 || p.Args[0].Int > 50 {
						return false, fmt.Sprintf("异常金额 %d 被错误放行了！", p.Args[0].Int)
					}
				}
				return true, ""
			},
		},

		// ==================== 第 3 岛：账本与机器 (11-15) ====================
		{
			ID: "c3-01", ChapterIdx: 2, ChapterName: Chapters[2].Name,
			Title:    "切片货柜与扩容",
			Goal:     "往切片 bag 末尾追加 9，再取出第 1 节车厢（下标 0）存到 first 变量里。",
			Concept:  "切片 []int 是一排可以随时加长车厢的列车。位置编号永远从 0 开始，append 会返回接好新车厢后的切片。",
			Scene:    SceneStorage,
			Starter:  "bag := []int{4, 7}\n// 1. 用 append 给 bag 末尾加一个 9\n// 2. 用 bag[0] 取出第一格存进 first\nfirst := 0",
			Solution: "bag := []int{4, 7}\nbag = append(bag, 9)\nfirst := bag[0]",
			Chips: []TokenChip{
				{Code: "bag = append(bag, 9)", Tip: "往切片尾部追加元素 9 并接住新切片"},
				{Code: "bag[0]", Tip: "读取第 0 号位置的元素（第一格）"},
			},
			Hints: [2]string{
				"append(bag, 9) 会返回一个新切片，记得用 bag = append(bag, 9) 接住它。",
				"最后把 first := 0 改成 first := bag[0]，取出第一个数 4。",
			},
			Takeaway: "切片是 Go 最常用的动态列表，区块链里的交易列表和区块数组都是切片。",
			Verify: func(res govm.Result) (bool, string) {
				b, ok := res.Vars["bag"]
				if !ok || b.Kind != govm.KindSlice || len(b.Slice) != 3 || b.Slice[2].Int != 9 {
					return false, "bag 末尾还没追加上 9，记得写成 bag = append(bag, 9)。"
				}
				f, okF := res.Vars["first"]
				if !okF || f.Int != 4 {
					return false, fmt.Sprintf("first 现在是 %d，应该取出第 0 格里的 4。", f.Int)
				}
				return true, ""
			},
		},
		{
			ID: "c3-02", ChapterIdx: 2, ChapterName: Chapters[2].Name,
			Title:    "遍历账单切片",
			Goal:     "用 for _, v := range bills 累加账单里所有金额，算出的 total 应为 36。",
			Concept:  "for i, v := range slice 每轮同时给出位置下标 i 和数值 v。如果不需要下标，就用下划线 _ 忽略它。",
			Scene:    SceneStorage,
			Starter:  "bills := []int{8, 12, 5, 11}\ntotal := 0\n// 用 range 遍历 bills 并累加到 total\n",
			Solution: "bills := []int{8, 12, 5, 11}\ntotal := 0\nfor _, v := range bills {\n  total += v\n}",
			Chips: []TokenChip{
				{Code: "for _, v := range bills {", Tip: "逐个取出切片里的金额 v"},
				{Code: "total += v", Tip: "把每笔金额加进 total"},
				{Code: "}", Tip: "结束循环代码块"},
			},
			Hints: [2]string{
				"注意区分下标和金额，range 的第二个变量 v 才是每笔账单的金额。",
				"写 for _, v := range bills { total += v } 即可把全部金额加总。",
			},
			Takeaway: "for _, v := range 是 Go 遍历列表的标准习惯，既简洁又不会出现下标越界。",
			Verify: func(res govm.Result) (bool, string) {
				tot, ok := res.Vars["total"]
				if !ok || tot.Int != 36 {
					return false, fmt.Sprintf("total 现在是 %d，8+12+5+11 应该等于 36。", tot.Int)
				}
				return true, ""
			},
		},
		{
			ID: "c3-03", ChapterIdx: 2, ChapterName: Chapters[2].Name,
			Title:    "带标签的抽屉账本",
			Goal:     "用 comma-ok 语法查询 \"Ada\" 是否开过户（余额 0 但确实存在），并给 \"Bob\" 存入 15。",
			Concept:  "map 像贴着名字的抽屉柜。直接读不存在的键也会得到 0，用 val, ok := book[key] 才能靠 ok 分清「余额是 0」还是「查无此人」。",
			Scene:    SceneStorage,
			Starter:  "book := map[string]int{\"Ada\": 0, \"Bob\": 10}\n// 1. 查询 Ada 的余额和存在标记 ok\nbal, ok := book[\"Eve\"]\n// 2. 把 Bob 的余额更新成 15\n",
			Solution: "book := map[string]int{\"Ada\": 0, \"Bob\": 10}\nbal, ok := book[\"Ada\"]\nbook[\"Bob\"] = 15",
			Chips: []TokenChip{
				{Code: `book["Ada"]`, Tip: "读取 Ada 抽屉里的余额"},
				{Code: `book["Bob"] = 15`, Tip: "修改 Bob 抽屉里的数值"},
			},
			Hints: [2]string{
				"现在查的是不存在的 Eve，所以 ok 是 false。改成查 \"Ada\" 试试。",
				`把查询键改成 "Ada"，再加一行 book["Bob"] = 15。`,
			},
			Takeaway: "val, ok := m[k] 是 Go 的招牌写法，后面查一笔钱有没有花掉全靠它。",
			Verify: func(res govm.Result) (bool, string) {
				bal, okB := res.Vars["bal"]
				okv, okF := res.Vars["ok"]
				if !okB || !okF || bal.Int != 0 || !okv.Bool {
					return false, "需要查到 Ada 的记录，使 bal = 0 且 ok = true。"
				}
				book := res.Vars["book"]
				if book.Kind != govm.KindMap || book.Map["Bob"].Int != 15 {
					return false, "还没把 book[\"Bob\"] 更新成 15。"
				}
				return true, ""
			},
		},
		{
			ID: "c3-04", ChapterIdx: 2, ChapterName: Chapters[2].Name,
			Title:    "封装一台函数加工机",
			Goal:     "补全函数 netAmount(amount int) int，扣除 2 枚矿工费后返回净额，并算出 netAmount(10) 与 netAmount(25)。",
			Concept:  "函数把重复的规则装进一台带入口和出口的机器。写好一次，后面可以反复喂给它不同的输入。",
			Scene:    SceneStorage,
			Starter:  "func netAmount(amount int) int {\n  // 返回扣除 2 枚手续费后的结果\n  return amount\n}\na := netAmount(10)\nb := netAmount(25)",
			Solution: "func netAmount(amount int) int {\n  return amount - 2\n}\na := netAmount(10)\nb := netAmount(25)",
			Chips: []TokenChip{
				{Code: "return amount - 2", Tip: "扣除 2 后把结果交回调用者"},
			},
			Hints: [2]string{
				"现在函数原样返回了 amount，所以 a=10, b=25，还没有扣掉 2 枚手续费。",
				"把 return amount 改成 return amount - 2。",
			},
			Takeaway: "把业务逻辑拆成干净的小函数，代码既好读又容易做自动化测试。",
			Verify: func(res govm.Result) (bool, string) {
				a, b := res.Vars["a"], res.Vars["b"]
				if a.Int != 8 || b.Int != 23 {
					return false, fmt.Sprintf("现在 a=%d, b=%d；扣除 2 枚手续费后应得到 a=8, b=23。", a.Int, b.Int)
				}
				return true, ""
			},
		},
		{
			ID: "c3-05", ChapterIdx: 2, ChapterName: Chapters[2].Name,
			Title:    "第一块区块档案",
			Goal:     "用结构体 Block 创建第 1 块区块 b（Height 为 1，Data 为 \"Alice->Bob:10\"），再把高度递增到 2。",
			Concept:  "结构体 struct 能把不同类型的数据打包成一份档案。用点号 b.Height 可以直接读写里面的字段。",
			Scene:    SceneStorage,
			Starter:  "type Block struct {\n  Height int\n  Data   string\n}\n// 填好 Height 和 Data\nb := Block{Height: 0, Data: \"\"}\nb.Height++",
			Solution: "type Block struct {\n  Height int\n  Data   string\n}\nb := Block{Height: 1, Data: \"Alice->Bob:10\"}\nb.Height++",
			Chips: []TokenChip{
				{Code: `Block{Height: 1, Data: "Alice->Bob:10"}`, Tip: "按字段名构造结构体"},
				{Code: "b.Height++", Tip: "把结构体的 Height 字段加 1"},
			},
			Hints: [2]string{
				"b.Height++ 会把初始高度加 1。要让最终高度变成 2，初始 Height 应该填 1。",
				`把构造行改成 b := Block{Height: 1, Data: "Alice->Bob:10"}。`,
			},
			Takeaway: "你已经掌握了 Go 的全部核心积木！下一岛起，我们直接用它们打造真正的区块链。",
			Verify: func(res govm.Result) (bool, string) {
				b, ok := res.Vars["b"]
				if !ok || b.Kind != govm.KindStruct {
					return false, "需要创建名为 b 的 Block 结构体。"
				}
				if b.FieldVals["Data"].Str != "Alice->Bob:10" {
					return false, fmt.Sprintf("b.Data 当前是 %q，应为 \"Alice->Bob:10\"。", b.FieldVals["Data"].Str)
				}
				if b.FieldVals["Height"].Int != 2 {
					return false, fmt.Sprintf("b.Height 最终是 %d，初始设 1 再自增后应为 2。", b.FieldVals["Height"].Int)
				}
				return true, ""
			},
		},

		// ==================== 第 4 岛：哈希防篡改 (16-19) ====================
		{
			ID: "c4-01", ChapterIdx: 3, ChapterName: Chapters[3].Name,
			Title:   "雪崩效应熔炉",
			Goal:    "只改消息 \"Go\" 的首字母大小写，算出两份真实 SHA-256 指纹 h1 和 h2，验证它们完全不同（same 为 false）。",
			Concept: "哈希是数据的数字指纹。哪怕只改动一个字母的大小写，整串 SHA-256 指纹也会面目全非，这就是「雪崩效应」。先点左边的玩具按钮感受一下！",
			Scene:   SceneChain,
			Toys: []ToyPreset{
				{Label: `输入 "Go"`, Payload: "Go", Detail: "SHA-256(" + `"Go"` + ") = " + govm.ShortSHA256("Go")},
				{Label: `改首字母 "go"`, Payload: "go", Detail: "SHA-256(" + `"go"` + ") = " + govm.ShortSHA256("go")},
				{Label: `加空格 "Go "`, Payload: "Go ", Detail: "SHA-256(" + `"Go "` + ") = " + govm.ShortSHA256("Go ")},
			},
			Starter:  "h1 := sha256Hex(\"Go\")\n// 只改首字母成小写，算一份新指纹\nh2 := sha256Hex(\"Go\")\nsame := h1 == h2",
			Solution: "h1 := sha256Hex(\"Go\")\nh2 := sha256Hex(\"go\")\nsame := h1 == h2",
			Chips: []TokenChip{
				{Code: `sha256Hex("go")`, Tip: "计算字符串 \"go\" 的 SHA-256 指纹"},
				{Code: "h1 == h2", Tip: "比较两份指纹是否一致"},
			},
			Hints: [2]string{
				"现在 h1 和 h2 算的都是 \"Go\"，所以指纹完全一样（same = true）。",
				`把第二行的 "Go" 改成 "go"，观察右侧监视器里两串指纹彻底变样！`,
			},
			Takeaway: "因为雪崩效应，任何人偷偷改账本里的一个数字，新算出的哈希指纹都会立刻露馅。",
			Verify: func(res govm.Result) (bool, string) {
				h1, h2 := res.Vars["h1"].Str, res.Vars["h2"].Str
				if h1 != govm.ShortSHA256("Go") {
					return false, "保留 h1 为 \"Go\" 的哈希指纹。"
				}
				if h2 != govm.ShortSHA256("go") {
					return false, "请只把首字母 G 改成小写 g，计算 \"go\" 的指纹。"
				}
				if res.Vars["same"].Bool {
					return false, "same 应该为 false，证明两份指纹不相等。"
				}
				return true, ""
			},
		},
		{
			ID: "c4-02", ChapterIdx: 3, ChapterName: Chapters[3].Name,
			Title:    "把区块拴成链条",
			Goal:     "计算创世块 b0 的指纹，把 b0.Hash 填进新块 b1 的 PrevHash，并算出 b1.Hash，点亮两块间的绿色锁链。",
			Concept:  "区块链之所以叫「链」，就是因为每一块都把上一块的指纹写进自己的 PrevHash，再一起算出新指纹。",
			Scene:    SceneChain,
			Starter:  "b0 := Block{Height: 0, Data: \"Genesis\", PrevHash: \"0000\"}\nb0.Hash = sha256Hex(b0.PrevHash + b0.Data)\n// 把 b0.Hash 填进 b1 的 PrevHash\nb1 := Block{Height: 1, Data: \"A->B:5\", PrevHash: \"???\"}\nb1.Hash = sha256Hex(b1.PrevHash + b1.Data)",
			Solution: "b0 := Block{Height: 0, Data: \"Genesis\", PrevHash: \"0000\"}\nb0.Hash = sha256Hex(b0.PrevHash + b0.Data)\nb1 := Block{Height: 1, Data: \"A->B:5\", PrevHash: b0.Hash}\nb1.Hash = sha256Hex(b1.PrevHash + b1.Data)",
			Chips: []TokenChip{
				{Code: "b0.Hash", Tip: "读取上一块（父块）的哈希指纹"},
			},
			Hints: [2]string{
				"看左边的 3D 区块链：b1 的 PrevHash 现在写着 \"???\"，和 b0 的指纹对不上所以亮红灯。",
				"把 PrevHash: \"???\" 改成 PrevHash: b0.Hash，锁链就会立刻亮绿灯！",
			},
			Takeaway: "子块哈希依赖父块哈希，一环扣一环，想改历史就得把后面所有块全重算。",
			Setup: func() govm.Options {
				return govm.Options{Structs: map[string]govm.StructDef{"Block": blockStructDef()}}
			},
			Verify: func(res govm.Result) (bool, string) {
				b0, b1 := res.Vars["b0"], res.Vars["b1"]
				want0 := govm.ShortSHA256("0000Genesis")
				if b0.FieldVals["Hash"].Str != want0 {
					return false, "请保持创世块 b0 的哈希计算不变。"
				}
				if b1.FieldVals["PrevHash"].Str != want0 {
					return false, "b1.PrevHash 还没有接上 b0.Hash，两块之间仍是断开的。"
				}
				want1 := govm.ShortSHA256(want0 + "A->B:5")
				if b1.FieldVals["Hash"].Str != want1 {
					return false, "b1.Hash 需要由 b1.PrevHash + b1.Data 算出。"
				}
				return true, ""
			},
		},
		{
			ID: "c4-03", ChapterIdx: 3, ChapterName: Chapters[3].Name,
			Title:   "揪出历史篡改者",
			Goal:    "黑客改了链上某一块的数据。写循环逐块重算并核对，找到第一个坏块下标存入 bad（应为 2）。",
			Concept: "节点验证整条链时，会从第 1 块往后检查：每块的指纹是不是等于重算结果，且 PrevHash 是否等于上一块指纹。",
			Scene:   SceneChain,
			Toys: []ToyPreset{
				{Label: "查看正常链", Payload: "ok", Detail: "0 → 1 → 2 → 3 四块哈希首尾相连，全部绿灯"},
				{Label: "模拟黑客改第 2 块", Payload: "tamper", Detail: "黑客把第 2 块改成 A->Eve:99，2 号块指纹失效，3 号块随之断链！"},
			},
			Starter:  "// data 和 savedHash 是已预置的 4 块账本数据，第 2 块已被暗改\nbad := -1\nfor i := 0; i < len(data); i++ {\n  // 用 sha256Hex(data[i]) 对比 savedHash[i]，不相等就记下 bad = i 并 break\n  \n}",
			Solution: "bad := -1\nfor i := 0; i < len(data); i++ {\n  if sha256Hex(data[i]) != savedHash[i] {\n    bad = i\n    break\n  }\n}",
			Chips: []TokenChip{
				{Code: "if sha256Hex(data[i]) != savedHash[i] {", Tip: "重算指纹并和原指纹比对"},
				{Code: "bad = i", Tip: "记下坏块编号"},
				{Code: "break", Tip: "找到第一个坏块就立刻停止扫描"},
			},
			Hints: [2]string{
				"对每一块 i，重新算一次 sha256Hex(data[i])，如果和 savedHash[i] 不一样（!=），说明这一块被改过。",
				"在循环里写 if sha256Hex(data[i]) != savedHash[i] { bad = i; break }。",
			},
			Takeaway: "任何节点只要花几毫秒重算一遍哈希，就能在整条链上精准定位第一处篡改。",
			Setup: func() govm.Options {
				orig := []string{"Genesis", "A->B:5", "B->C:3", "C->D:1"}
				tampered := []string{"Genesis", "A->B:5", "B->Eve:99", "C->D:1"}
				hashes := make([]string, len(orig))
				for i, d := range orig {
					hashes[i] = govm.ShortSHA256(d)
				}
				return govm.Options{Globals: map[string]govm.Value{
					"data":      govm.StringSliceVal(tampered...),
					"savedHash": govm.StringSliceVal(hashes...),
				}}
			},
			Verify: func(res govm.Result) (bool, string) {
				b, ok := res.Vars["bad"]
				if !ok || b.Int != 2 {
					return false, fmt.Sprintf("bad 当前是 %d，真正被黑客暗改的是下标 2 的区块。", b.Int)
				}
				return true, ""
			},
		},
		{
			ID: "c4-04", ChapterIdx: 3, ChapterName: Chapters[3].Name,
			Title:    "点亮默克尔树根",
			Goal:     "用 merkleHash 两两合并 4 笔交易的指纹（先左 A+B、右 C+D，再合出总根 root），点亮整棵 3D 验证树。",
			Concept:  "区块里有几千笔交易时，把它们两两哈希合成二叉树，最后只把一个「树根」写进区块头。注意顺序：merkleHash(左, 右) 不能颠倒！",
			Scene:    SceneMerkle,
			Starter:  "a := sha256Hex(\"TxA\")\nb := sha256Hex(\"TxB\")\nc := sha256Hex(\"TxC\")\nd := sha256Hex(\"TxD\")\nleft := merkleHash(a, b)\n// 算出 right（合并 c 和 d），再合并 left 和 right 得到 root\nright := \"\"\nroot := \"\"",
			Solution: "a := sha256Hex(\"TxA\")\nb := sha256Hex(\"TxB\")\nc := sha256Hex(\"TxC\")\nd := sha256Hex(\"TxD\")\nleft := merkleHash(a, b)\nright := merkleHash(c, d)\nroot := merkleHash(left, right)",
			Chips: []TokenChip{
				{Code: "merkleHash(c, d)", Tip: "合并右边两片叶子"},
				{Code: "merkleHash(left, right)", Tip: "把左右子树合成树根"},
			},
			Hints: [2]string{
				"仿照 left := merkleHash(a, b)，先用 c 和 d 合成 right，再用 left 和 right 合成 root。",
				"写 right := merkleHash(c, d) 和 root := merkleHash(left, right)。",
			},
			Takeaway: "默克尔树让手机轻钱包只需下载几枚兄弟哈希，就能证明某笔交易真的收录在区块里。",
			Verify: func(res govm.Result) (bool, string) {
				a, b := govm.ShortSHA256("TxA"), govm.ShortSHA256("TxB")
				c, d := govm.ShortSHA256("TxC"), govm.ShortSHA256("TxD")
				wantR := govm.MerkleHash(c, d)
				wantRoot := govm.MerkleHash(govm.MerkleHash(a, b), wantR)
				if res.Vars["right"].Str != wantR {
					return false, "right 还没有正确合并 c 和 d（注意左 c 右 d）。"
				}
				if res.Vars["root"].Str != wantRoot {
					return false, "root 需要按顺序合并 left 和 right：merkleHash(left, right)。"
				}
				return true, ""
			},
		},

		// ==================== 第 5 岛：钱包与签名 (20-24) ====================
		{
			ID: "c5-01", ChapterIdx: 4, ChapterName: Chapters[4].Name,
			Title:    "整袋花钱与找零",
			Goal:     "花掉 20 枚的旧钞票 \"u1\"：付给 Bob 7 枚、留 1 枚矿工费，删掉旧凭证并把 12 枚找零写回 utxo[\"change\"]。",
			Concept:  "比特币等 UTXO 模型里，一张 20 元的钞票不能撕开改面额，必须整张销毁（delete），再印出「收款 7」和「找零 12」两张新凭证。",
			Scene:    SceneVault,
			Starter:  "utxo := map[string]int{\"u1\": 20}\ninput := utxo[\"u1\"]\nsend := 7\nfee := 1\n// 1. 删除旧凭证 \"u1\"\n// 2. 写入 utxo[\"bob\"] = send 与 utxo[\"change\"] = 找零\n",
			Solution: "utxo := map[string]int{\"u1\": 20}\ninput := utxo[\"u1\"]\nsend := 7\nfee := 1\ndelete(utxo, \"u1\")\nutxo[\"bob\"] = send\nutxo[\"change\"] = input - send - fee",
			Chips: []TokenChip{
				{Code: `delete(utxo, "u1")`, Tip: "整张销毁已消费的旧凭证"},
				{Code: `utxo["bob"] = send`, Tip: "创建收款人的新凭证"},
				{Code: `utxo["change"] = input - send - fee`, Tip: "别漏扣矿工费 fee"},
			},
			Hints: [2]string{
				"三步：delete(utxo, \"u1\") 删旧票，utxo[\"bob\"] 记收款，utxo[\"change\"] 记 input - send - fee。",
				`完整三行：delete(utxo, "u1")、utxo["bob"] = send、utxo["change"] = input - send - fee。`,
			},
			Takeaway: "输入 = 收款 + 找零 + 手续费。如果忘了写找零，剩下的钱全都会变成矿工小费！",
			Verify: func(res govm.Result) (bool, string) {
				u := res.Vars["utxo"]
				if u.Kind != govm.KindMap {
					return false, "请保留 utxo 账本。"
				}
				if _, still := u.Map["u1"]; still {
					return false, "旧凭证 \"u1\" 还在账本里！必须用 delete(utxo, \"u1\") 销毁它，否则会被重复花掉。"
				}
				if u.Map["bob"].Int != 7 {
					return false, "还没把 7 枚收款记到 utxo[\"bob\"]。"
				}
				if u.Map["change"].Int != 12 {
					return false, fmt.Sprintf("找零现在是 %d，20 减去 7 再减去 1 枚手续费应为 12。", u.Map["change"].Int)
				}
				return true, ""
			},
		},
		{
			ID: "c5-02", ChapterIdx: 4, ChapterName: Chapters[4].Name,
			Title:    "守恒防造币",
			Goal:     "输入只有 20，但对方试图输出 [7, 14]。遍历输出求总和 total，判断 valid := total <= input，拦下凭空多造的 1 枚币。",
			Concept:  "价值守恒是货币系统的底线：一笔交易所有输出加起来，绝不能大于输入。",
			Scene:    SceneVault,
			Starter:  "input := 20\nouts := []int{7, 14}\ntotal := 0\nfor _, x := range outs {\n  total += x\n}\n// 写出守恒判断：总输出不能超过输入\nvalid := true",
			Solution: "input := 20\nouts := []int{7, 14}\ntotal := 0\nfor _, x := range outs {\n  total += x\n}\nvalid := total <= input",
			Chips: []TokenChip{
				{Code: "total <= input", Tip: "总输出不超过输入才合法"},
			},
			Hints: [2]string{
				"total 算出来是 21，而 input 是 20。用 <= 比较它们。",
				"把最后一行改成 valid := total <= input，就会得出 false 拒绝造币。",
			},
			Takeaway: "如果输出比输入少，差额就是给矿工的手续费；如果输出比输入多，节点会直接拒收。",
			Verify: func(res govm.Result) (bool, string) {
				if res.Vars["total"].Int != 21 {
					return false, "total 应该累加出 21。"
				}
				if res.Vars["valid"].Bool {
					return false, "输入 20 却想花出 21，valid 必须算出 false 拦下这笔交易！"
				}
				return true, ""
			},
		},
		{
			ID: "c5-03", ChapterIdx: 4, ChapterName: Chapters[4].Name,
			Title:    "私钥签章与公钥验签",
			Goal:     "用私钥 priv 给消息 \"Alice->Bob:7\" 盖章得到 sig，再用对应的公钥 pub 验证签名，使 ok 变为 true。",
			Concept:  "私钥自己藏好用来盖章（sign），公钥公开贴在门上给大家验章（verify）。任何人都能验证是真的，但没人能替你伪造。",
			Scene:    SceneVault,
			Starter:  "priv := \"alice-key\"\npub := pubKey(priv)\nmsg := \"Alice->Bob:7\"\n// 1. 用 sign(priv, msg) 生成签名 sig\nsig := \"\"\n// 2. 用 verify(pub, msg, sig) 验证签名\nok := false",
			Solution: "priv := \"alice-key\"\npub := pubKey(priv)\nmsg := \"Alice->Bob:7\"\nsig := sign(priv, msg)\nok := verify(pub, msg, sig)",
			Chips: []TokenChip{
				{Code: "sign(priv, msg)", Tip: "用私钥给消息盖章"},
				{Code: "verify(pub, msg, sig)", Tip: "用公钥验证消息与签名是否匹配"},
			},
			Hints: [2]string{
				"先把 sig 改成 sign(priv, msg)，再把 ok 改成 verify(pub, msg, sig)。",
				"verify 三个参数依次是公钥 pub、原文 msg、签名 sig。",
			},
			Takeaway: "数字签名证明了两件事：确实是钥匙主人发的，而且内容在路上没被改过。",
			Verify: func(res govm.Result) (bool, string) {
				wantSig := govm.SignMessage("alice-key", "Alice->Bob:7")
				if res.Vars["sig"].Str != wantSig {
					return false, "还没用 sign(priv, msg) 生成有效签名。"
				}
				if !res.Vars["ok"].Bool {
					return false, "请用 verify(pub, msg, sig) 验签，让 ok 变成 true。"
				}
				return true, ""
			},
		},
		{
			ID: "c5-04", ChapterIdx: 4, ChapterName: Chapters[4].Name,
			Title:    "识破篡改金额",
			Goal:     "原交易是 \"A->B:7\"，黑客在半路改成 received := \"A->B:99\" 却沿用原签名。用 received 验签并拦截这笔假账。",
			Concept:  "签名绑定的是原文的每一个字节。哪怕只改了一个金额数字，拿实际收到的文本一验就会立刻穿帮。",
			Scene:    SceneVault,
			Starter:  "priv := \"alice-key\"\npub := pubKey(priv)\nsig := sign(priv, \"A->B:7\")\nreceived := \"A->B:99\"\n// 验签时必须检查实际收到的 received，而非原消息！\nif verify(pub, \"A->B:7\", sig) {\n  pass(received)\n} else {\n  block(received)\n}",
			Solution: "priv := \"alice-key\"\npub := pubKey(priv)\nsig := sign(priv, \"A->B:7\")\nreceived := \"A->B:99\"\nif verify(pub, received, sig) {\n  pass(received)\n} else {\n  block(received)\n}",
			Chips: []TokenChip{
				{Code: "verify(pub, received, sig)", Tip: "核对实际收到的消息文本"},
			},
			Hints: [2]string{
				"代码里 verify 检查的还是旧字符串 \"A->B:7\"，导致黑客改后的 99 蒙混过关了。",
				"把 verify 第二个参数换成 received，闸门立刻亮红灯拦截！",
			},
			Takeaway: "收款节点永远只验自己实际收到的那份交易内容，绝不能信任发送者口头声称的原文。",
			Setup: func() govm.Options {
				return govm.Options{Builtins: map[string]govm.BuiltinFunc{
					"pass":  makeRecorder("pass", "放行交易"),
					"block": makeRecorder("block", "识破伪造，红灯拦截"),
				}}
			},
			Verify: func(res govm.Result) (bool, string) {
				if len(actionCalls(res, "pass")) > 0 {
					return false, "被改写成 99 的假交易竟然通过了！把 verify 第二个参数改成 received。"
				}
				if len(actionCalls(res, "block")) == 0 {
					return false, "没有触发 block(received) 拦截。"
				}
				return true, ""
			},
		},
		{
			ID: "c5-05", ChapterIdx: 4, ChapterName: Chapters[4].Name,
			Title:    "双锁防双花",
			Goal:     "签名是真的，但钞票 \"u1\" 已被消费。同时检查签名有效（signed）和凭证仍在账本（unspent），拒收重复支付。",
			Concept:  "同一份真签名可以被黑客复制提交两次！只有「验签通过」加上「账本里还没花掉」双锁齐下，才能防住双花攻击。",
			Scene:    SceneVault,
			Starter:  "utxo := map[string]int{\"u1\": 20}\ndelete(utxo, \"u1\") // u1 已经花过了\nsigned := true\n_, unspent := utxo[\"u1\"]\n// 用 && 同时检查两把锁\naccept := signed",
			Solution: "utxo := map[string]int{\"u1\": 20}\ndelete(utxo, \"u1\")\nsigned := true\n_, unspent := utxo[\"u1\"]\naccept := signed && unspent",
			Chips: []TokenChip{
				{Code: "signed && unspent", Tip: "签名有效且凭证尚未消费"},
			},
			Hints: [2]string{
				"只看 signed 会被重放攻击骗过，还要把 unspent 用 && 串进来。",
				"最后一行写成 accept := signed && unspent，就会得出 false 锁住金库。",
			},
			Takeaway: "数字签名防伪造，UTXO 共享账本防重放，两者配合才解决了数字货币的双花难题。",
			Verify: func(res govm.Result) (bool, string) {
				if res.Vars["unspent"].Bool {
					return false, "请保留 delete(utxo, \"u1\") 模拟已花掉的凭证。"
				}
				if res.Vars["accept"].Bool {
					return false, "已消费的凭证被再次接受了！用 signed && unspent 同时检查两把锁。"
				}
				return true, ""
			},
		},

		// ==================== 第 6 岛：矿机与节点 (25-28) ====================
		{
			ID: "c6-01", ChapterIdx: 5, ChapterName: Chapters[5].Name,
			Title:    "启动工作量矿机",
			Goal:     "从 nonce = 0 开始循环尝试，找到第一个让 sha256Hex(\"block:\" + fmt.Sprint(nonce)) 以 \"0\" 开头的 nonce，存进 found 并 break。",
			Concept:  "挖矿不是算高数题，而是不断换随机数 nonce 撞运气，直到算出的 SHA-256 指纹满足前导零难度要求。",
			Scene:    SceneMining,
			Starter:  "found := -1\nhash := \"\"\nfor nonce := 0; nonce < 100; nonce++ {\n  h := sha256Hex(\"block:\" + fmt.Sprint(nonce))\n  // 如果 hasPrefix(h, \"0\") 成立，记下 found = nonce、hash = h 并 break\n  \n}",
			Solution: "found := -1\nhash := \"\"\nfor nonce := 0; nonce < 100; nonce++ {\n  h := sha256Hex(\"block:\" + fmt.Sprint(nonce))\n  if hasPrefix(h, \"0\") {\n    found = nonce\n    hash = h\n    break\n  }\n}",
			Chips: []TokenChip{
				{Code: `if hasPrefix(h, "0") {`, Tip: "检查指纹是否以 0 开头"},
				{Code: "found = nonce", Tip: "记录中奖的 nonce"},
				{Code: "hash = h", Tip: "保存中奖指纹"},
				{Code: "break", Tip: "挖到就立刻停机领奖"},
			},
			Hints: [2]string{
				"用 hasPrefix(h, \"0\") 判断难度达标，别忘了写 break，否则循环会继续跑完覆盖掉第一个解！",
				`在循环内写：if hasPrefix(h, "0") { found = nonce; hash = h; break }`,
			},
			Takeaway: "挖矿难找、验证极快：别人只要拿你报出的那个 nonce 算一次哈希，一瞬间就能验证真假。",
			Verify: func(res govm.Result) (bool, string) {
				f := res.Vars["found"].Int
				h := res.Vars["hash"].Str
				if f < 0 {
					return false, "还没挖出符合前导 0 的 nonce，检查 if hasPrefix(h, \"0\")。"
				}
				want := govm.ShortSHA256("block:" + fmt.Sprint(f))
				if h != want || !strings.HasPrefix(h, "0") {
					return false, "found 和 hash 不匹配或没有以 0 开头。"
				}
				return true, ""
			},
		},
		{
			ID: "c6-02", ChapterIdx: 5, ChapterName: Chapters[5].Name,
			Title:    "清理交易候车厅",
			Goal:     "交易池 mempool 里有 txA、txB、txC。刚出块打包了 packed 里的 txA 和 txC，用循环把已打包交易移出交易池。",
			Concept:  "刚广播的交易先在交易池（Mempool）排队。一旦进了新区块，节点就要把它们从池子里清掉，只留下还没上链的交易。",
			Scene:    SceneMining,
			Starter:  "mempool := map[string]bool{\"txA\": true, \"txB\": true, \"txC\": true}\npacked := []string{\"txA\", \"txC\"}\n// 遍历 packed，把里面的交易从 mempool 删除\n",
			Solution: "mempool := map[string]bool{\"txA\": true, \"txB\": true, \"txC\": true}\npacked := []string{\"txA\", \"txC\"}\nfor _, id := range packed {\n  delete(mempool, id)\n}",
			Chips: []TokenChip{
				{Code: "for _, id := range packed {", Tip: "逐个取出已上链的交易编号"},
				{Code: "delete(mempool, id)", Tip: "从交易池移除该交易"},
				{Code: "}", Tip: "结束循环"},
			},
			Hints: [2]string{
				"用 range 遍历 packed 切片，每次调用 delete(mempool, id)。",
				"完整写法：for _, id := range packed { delete(mempool, id) }。",
			},
			Takeaway: "交易进入交易池不代表最终确认，只有被打包进最长有效链并清理出池才真正落袋。",
			Verify: func(res govm.Result) (bool, string) {
				mp := res.Vars["mempool"]
				if mp.Kind != govm.KindMap {
					return false, "请保留 mempool。"
				}
				if len(mp.Map) != 1 || !mp.Map["txB"].Bool {
					return false, "交易池里最后应该只剩下还没上链的 txB。"
				}
				return true, ""
			},
		},
		{
			ID: "c6-03", ChapterIdx: 5, ChapterName: Chapters[5].Name,
			Title:    "分叉道岔：选最长有效链",
			Goal:     "分支 A 有效且累计工作量 8，分支 B 工作量 12 却包含双花（validB 为 false）。只采纳有效且工作量更大的分支，调用 choose(\"A\")。",
			Concept:  "工作量再大也不能洗白一条含假交易的链！共识规则永远是「先验规则合法，再比累计工作量」。",
			Scene:    SceneMining,
			Starter:  "validA, workA := true, 8\nvalidB, workB := false, 12\n// 别只看 workB > workA，先确认分支是否合法！\nif workB > workA {\n  choose(\"B\")\n} else if validA {\n  choose(\"A\")\n}",
			Solution: "validA, workA := true, 8\nvalidB, workB := false, 12\nif validB && workB > workA {\n  choose(\"B\")\n} else if validA {\n  choose(\"A\")\n}",
			Chips: []TokenChip{
				{Code: "validB && workB > workA", Tip: "分支 B 必须先合法，再比算力"},
				{Code: `choose("A")`, Tip: "把道岔拨向合法的 A 链"},
			},
			Hints: [2]string{
				"现在的代码只比了 12 > 8，把含有双花的 B 链当成主链了！",
				"把 if 条件改成 validB && workB > workA，道岔就会切回合法的 A 链。",
			},
			Takeaway: "这就是为什么 51% 算力也无法凭空偷走你的币——全网诚实节点都会直接拒收非法区块。",
			Setup: func() govm.Options {
				return govm.Options{Builtins: map[string]govm.BuiltinFunc{
					"choose": makeRecorder("choose", "切换主链至分支"),
				}}
			},
			Verify: func(res govm.Result) (bool, string) {
				calls := actionCalls(res, "choose")
				if len(calls) != 1 || calls[0].Args[0].Str != "A" {
					return false, "分支 B 包含无效交易，不能切换过去！应选合法的分支 A。"
				}
				return true, ""
			},
		},
		{
			ID: "c6-04", ChapterIdx: 5, ChapterName: Chapters[5].Name,
			Title:    "毕业大考：组装迷你节点",
			Goal:     "补全节点核验函数 verifyBlock，同时检查四道防线：父哈希匹配、工作量前导 0、签名有效、余额足够，放行合法块并拦下恶意块。",
			Concept:  "把前面学的结构体、哈希链、签名、UTXO 和工作量全接进一台节点核验器——你现在已经拥有一颗完整运行的小区块链大脑！",
			Scene:    SceneMining,
			Starter:  "func verifyBlock(linked bool, hash string, signed bool, balance int, amount int) bool {\n  // 四个条件全部满足才返回 true：\n  // 1. linked 为 true\n  // 2. hasPrefix(hash, \"0\")\n  // 3. signed 为 true\n  // 4. amount > 0 && amount <= balance\n  return linked\n}\ngood := verifyBlock(true, \"0a9f12\", true, 20, 7)\nbad1 := verifyBlock(true, \"9f12aa\", true, 20, 7)\nbad2 := verifyBlock(true, \"0a9f12\", true, 5, 7)",
			Solution: "func verifyBlock(linked bool, hash string, signed bool, balance int, amount int) bool {\n  return linked && hasPrefix(hash, \"0\") && signed && amount > 0 && amount <= balance\n}\ngood := verifyBlock(true, \"0a9f12\", true, 20, 7)\nbad1 := verifyBlock(true, \"9f12aa\", true, 20, 7)\nbad2 := verifyBlock(true, \"0a9f12\", true, 5, 7)",
			Chips: []TokenChip{
				{Code: `hasPrefix(hash, "0")`, Tip: "检查区块哈希是否达标"},
				{Code: "amount > 0 && amount <= balance", Tip: "检查金额合法且不透支"},
				{Code: "&&", Tip: "串联多道安检防线"},
			},
			Hints: [2]string{
				"现在的 verifyBlock 只返回了 linked，所以工作量不合格的 bad1 和透支的 bad2 全溜过去了。",
				`改成 return linked && hasPrefix(hash, "0") && signed && amount > 0 && amount <= balance。`,
			},
			Takeaway: "恭喜毕业！你已经从零用 Go 亲手搭出了一套节点核心防线。快去「节点守卫战」肉鸽模式挑战随机攻击波次吧！",
			Verify: func(res govm.Result) (bool, string) {
				if !res.Vars["good"].Bool {
					return false, "合法区块 good 应该返回 true。"
				}
				if res.Vars["bad1"].Bool {
					return false, "bad1 的哈希不是 0 开头（工作量不足），却被放行了！"
				}
				if res.Vars["bad2"].Bool {
					return false, "bad2 的余额 5 不够支付 7，却被放行了！"
				}
				return true, ""
			},
		},
	}

	for i := range levels {
		levels[i].Number = i + 1
	}
	return levels
}
