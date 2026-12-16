#01 初遇小链
叫醒小链|让小链说出「你好」。双引号里的文字就是它会说的话。|fmt.Println(@)|"你好"|"晚安"|"出发"|把括号当作话筒。双引号里的字会原样读出来，引号本身不会出现。|fmt 是工具包，点号选出里面的 Println。它把内容写到屏幕，然后换行。你刚刚调用了一个函数。
两块晶石|小链捡了两颗，又捡了一颗。让 Go 算出总数 3。|fmt.Println(@)|2 + 1|"2 + 1"|2 - 1|加号要放在引号外。引号里的算式只是一行字。|Go 会先算括号里的表达式，再交给 Println。2 + 1 得到数字 3，"2 + 1" 得到一段文字。
拼上名字|门牌分成了两截。把它拼成 Gopher。|fmt.Println("Go" + @)|"pher"|" pher"|"lang"|加号两边都是文字时，会把它们接起来。留心空格。|文字在 Go 里叫字符串，类型名是 string。加号对数字做加法，对字符串做拼接，两边类型要匹配。
分发口粮|7 颗果子平分给 2 人，每人先拿几个完整的？|fmt.Println(7 @ 2)|/|%|*|符号 / 是除，% 是取余，* 是乘。|两个整数相除，商的小数部分向零截去。7 / 2 得到 3，剩下的那颗还在篮子里。
最后一颗|分完后把篮子里剩下的数量报给小链。|fmt.Println(@)|7 % 2|7 / 2|7 * 2|先拿走 2 组 3 颗，找出表示余数的符号。|7 = 3 × 2 + 1。以后用编号 % 2 就能判断奇偶，余数为 0 表示偶数。
灯塔试炼|修好灯塔播报。屏幕应显示「Stock 8」，库存由 2 箱各 4 颗算出。|fmt.Println("Stock", @)|2 * 4|"2 * 4"|2 + 4|逗号将两个输入分开，后一个要交给 Go 计算。|Println 会在相邻输入之间补空格。试着念出这行的执行顺序，先算乘法，再把标签和数量一起显示。
#02 口袋与变量
贴上标签|把 5 颗晶石装进名叫 coins 的口袋，再读出口袋里的数量。|coins := 5; _=coins; fmt.Println(@)|coins|"coins"|coins + 1|:= 创建一个名字并放入初值。读它时直接写名字。|coins 是变量，值可以变。Go 根据右边的 5 推断它是整数 int。加上引号就只会读出标签本身。
收下奖励|小链有 5 颗，任务奖励 2 颗。更新口袋，读出 7。|coins := 5; coins = @; fmt.Println(coins)|coins + 2|2|coins - 2|先读右边的旧值，再把结果放回左边。|第一次用 :=，已有变量改用 =。这里的等号表示赋值，所以 coins = coins + 2 完全合理。
过桥费|收取 3 颗过桥费，让余额从 9 降到 6。|coins := 9; coins @ 3; fmt.Println(coins)|-=|+=|*=|把 coins = coins - 3 缩短。|-= 先减再存回原变量。+= 同理。把数字画成一排，划去三颗就能核对余额。
空口袋|声明一个能装整数的口袋，让它从默认值 0 开始。|var bag @; fmt.Println(bag)|int|bool|string|var 名字 类型。int 装整数，bool 装真假，string 装文字。|未显式赋值时 Go 会给零值。整数是 0，布尔值是 false，字符串是空串。空输出也可能是合法结果。
锁定票价|票价 price 固定为 2，买 3 张票要付多少？用票价名字写出总价。|const price = 2; fmt.Println(@)|price * 3|price + 3|price / 3|const 定义不可重新赋值的常量。|把票价写在一个地方，下次涨价只改这一行。和变量不同，常量在编译时就要能确定。
渡口试炼|两位旅客交换口袋。让输出变成 8 3，别丢掉原来的值。|a, b := 3, 8; a, b = @; fmt.Println(a,b)|b, a|a + 1, b - 1|b, a + 1|右侧的两个值会先全部读完，再一起写回。|多重赋值可以安全交换两个变量。如果拆成 a = b 再 b = a，就会得到两个 8。
#03 守门人与循环
验票|门票 5 颗，正好带了 5 颗也应放行。让结果为 true。|coins := 5; _=coins; fmt.Println(coins @ 5)|>=|>|!=|>= 包含相等，> 不包含。!= 表示不同。|比较会产生布尔值 true 或 false。以后每笔交易都需要一道或多道这样的检查。
暗号门|只有暗号完全相同才开门。小链说了 go，请检查是否相等。|word := "go"; fmt.Println(word @ "go")|==|!=|<|一个等号是存入，两个等号才是比较。|字符串比较区分大小写。把左边改成 Go 就不相等了。< 比的是顺序，在暗号门用不上。
双重检查|金额要大于 0 并且不超过余额 5。拒绝这笔 8 颗的请求。|n := 8; fmt.Println(@)|n > 0 && n <= 5|n > 0|n != 0|&& 像串联两道闸，两个检查都通过才行。|左边通过，右边失败，整体为 false。&& 左边已经失败时不会再算右边。
岔路口|体力为零时留在营地，其他时候出发。让小链这次休息。|hp := 0; route := "出发"; if @ { route = "留营" }; fmt.Println(route)|hp == 0|hp > 0|hp != 0|if 后的条件为真，才执行花括号内的动作。|先设置默认路线，再按条件改道。也能写成 if 条件 { 动作 } else { 另一动作 }。
绕岛三圈|从 i = 0 开始，每圈加一。只跑编号 0、1、2 三圈。|laps := 0; for i := 0; @; i++ { laps++ }; fmt.Println(laps)|i < 3|i <= 3|i < 2|for 的中间是每轮开始前的检查。i++ 表示加 1。|依次检查 0、1、2、3。到 3 时检查失败，所以身体只执行三次。这叫循环边界。
补给试炼|三站奖励依次是 1、2、3。逐站累加，最后得到 6。|sum := 0; for i := 1; i <= 3; i++ { @ }; fmt.Println(sum)|sum += i|sum = i|sum++|写出每站后的 sum。应该依次为 1、3、6。|sum 在循环外创建，所以能记住上一轮。每轮覆盖只剩最后的 3，每轮加一只数了站点。
#04 背包与账本
第一格|背包依次放了 4、7、9。取出第一格的 4。|bag := []int{4,7,9}; fmt.Println(bag[@])|0|1|2|[]int 是一串整数，方括号里填位置编号，从 0 开始。|这串可变长数据叫切片。长度为 3，最后下标是 2。访问下标 3 会在运行时出错。
塞进背包|把新捡到的 9 放在末尾，得到 [4 7 9]。|bag := []int{4,7}; bag = append(bag,@); fmt.Println(bag)|9|0|7|append 接受原切片和新元素，交回扩充后的切片。|记得接住返回值。底层空间不够时，Go 可能搬到更大的数组里。len(bag) 现在是 3。
取走前两格|只取 4 和 7。冒号右边写第一个不取的位置。|bag := []int{4,7,9}; fmt.Println(bag[:@])|2|1|3|从 0 开始，到 2 之前停下。|bag[:2] 等价于 bag[0:2]。这通常和原切片共用底层数组，改元素会互相影响。
沿途收集|range 每次给出位置 i 和物品值 v。只累加物品，得到 20。|sum := 0; for i,v := range []int{4,7,9} { _ = i; _ = v; sum += @ }; fmt.Println(sum)|v|i|i + v|位置之和是 0 + 1 + 2，物品之和是 4 + 7 + 9。|_ 是丢弃值的占位符。实际只用物品时写 for _, v := range bag 就好。
按名字取款|账本用名字找余额。读出 Bob 的 3 颗。|book := map[string]int{"Ada":8,"Bob":3}; fmt.Println(book[@])|"Bob"|"Ada"|"bob"|map[钥匙类型]值类型。名字要一字不差。|map 像带标签的抽屉。不存在的键读到零值，光看到 0 还分不清空账户和不存在的账户。
查账试炼|Ada 的余额是 0。证明这个账户确实存在，输出 0 true。|book := map[string]int{"Ada":0,"Bob":3}; n,ok := book[@]; fmt.Println(n,ok)|"Ada"|"Bob"|"Eve"|同时接两个返回值，第二个表示找没找到。|这是 Go 的 comma ok 写法。查不到是 0 false。验证一笔钱是否还可以花时，这个区别很重要。
#05 函数与区块
收费小机器|把收费规则装进函数。输入 9，扣掉 2，返回 7。|pay := func(n int) int { return @ }; fmt.Println(pay(9))|n - 2|n + 2|n|func 后括号里写输入名和类型，后面的 int 是输出类型。|pay(9) 把 9 交给 n，return 把结果送回调用处。换成 pay(6)，结果就会变成 4。
退款信号|扣款函数已经算好余额。只有付得起才告诉调用者成功。|pay := func(a,b int)(int,bool){ return a-b,@ }; left,ok := pay(4,6); fmt.Println(left,ok)|a >= b|a < b|a != b|4 不够付 6。让第二个返回值是 false。|第一个值是试算的 -2。看到 false 就不能把试算结果写回账户。Go 常用多个返回值带回状态。
区块档案|把高度和消息装进同一个 Block。读出这块的高度 3。|type Block struct { Height int; Note string }; b := Block{3,"启航"}; fmt.Println(@)|b.Height|b.Note|b|struct 把不同种类的信息分栏保存。点号选一栏。|type 给结构起名。这里用顺序填字段，也可以写 Block{Height:3, Note:"启航"}，更容易读。
副本陷阱|把档案复制给学徒，他改了副本。查看原件，确认高度仍为 3。|type Block struct{ H int }; b := Block{3}; copyB := b; copyB.H++; fmt.Println(@)|b.H|copyB.H|copyB.H + 1|结构体赋值会复制字段。找出原件的名字。|两个 H 都是独立整数。若字段里有切片，复制的是切片描述，底层数据仍可能共享。
共用一份|拿到原件地址 p 后，通过它把高度从 3 改成 4。|type Block struct{ H int }; b := Block{3}; p := &b; @; fmt.Println(b.H)|p.H++|p.H--|p.H += 2|&b 给出 b 的地址，p 指向的就是 b。|指针记录位置。Go 允许把 (*p).H 简写成 p.H。函数参数传指针时也能改到调用者的原件。
盖章试炼|给一叠区块追加新块。新高度比最后一块多 1，输出 3。|type Block struct{ H int }; chain := []Block{{1},{2}}; last := chain[len(chain)-1]; _=last; b := Block{@}; chain = append(chain,b); fmt.Println(chain[2].H)|last.H + 1|last.H|len(chain)-1|len 给出数量，最后一项下标要减一。|高度描述区块所在位置，但不能证明它接对了父块。下一站要给每个区块做一枚内容指纹。

#06 字节与指纹
拆开信封|把文字 Go 变成字节序列，看到 [71 111]。|s := "Go"; fmt.Println(@)|[]byte(s)|s|len(s)|byte 是 0 到 255 的整数，[]byte(s) 取出字符串的原始字节。|G 和 o 各占一个字节。哈希函数只收字节，文字、数字和区块都要先约定如何写成字节。
汉字有多长|「链」在 UTF-8 中占 3 个字节。让程序按字节计数。|s := "链"; fmt.Println(@)|len(s)|len([]rune(s))|s|len 直接作用于字符串数的是字节。rune 表示 Unicode 码点。|同一个字，这里有 1 个码点和 3 个字节。不同节点必须用同样的字节编码才能算出相同指纹。
第一次哈希|把 Go 交给 SHA-256，数一数结果有多少字节。|data := []byte("Go"); h := sha256.Sum256(data); _=h; fmt.Println(@)|len(h)|len(data)|len(h) * 8|Sum256 返回 [32]byte，方括号里的数字固定了长度。|32 字节乘 8 就是 256 位。输入再长也只输出 32 字节。哈希能帮忙核对内容，不能替代加密。
一字之差|原始信封写着 Go。只改首字母的大小写，再检查指纹相同吗？|a := sha256.Sum256([]byte("Go")); b := sha256.Sum256([]byte(@)); fmt.Println(a == b)|"go"|"Go"|"GO"|保留末尾的小写 o。只改大写 G。|两处不同的改动都可能输出 false。实验要求只动一个因素。固定数组可直接比较，切片不能这样比较彼此。
写下高度|高度 258 = 1 × 256 + 2。按大端顺序写入两字节，读出 [1 2]。|var buf [2]byte; binary.@.PutUint16(buf[:],258); fmt.Println(buf)|BigEndian|LittleEndian|NativeEndian|大端把高位 1 放前面。buf[:] 让写入函数拿到数组的切片。|小端写成 [2 1]。网络协议必须明确顺序，依赖本机顺序会让不同机器对同一高度算出不同指纹。
封印试炼|把 32 字节的指纹显示成十六进制字符串，数出 64 个字符。|h := sha256.Sum256([]byte("Go")); s := hex.EncodeToString(h[:]); _=s; fmt.Println(@)|len(s)|len(h)|len(h) * 8|每个字节需要两个十六进制字符。例如 255 写成 ff。|原始 32 字节、十六进制 64 字符和 256 位都能描述同一枚指纹。哈希计算时别把展示文本当成原始字节。
#07 链接与防篡改
创世坐标|第一块没有父块。按本岛约定，用全零指纹起步，检查第一个字节为 0。|var zero [32]byte; fmt.Println(@)|zero[0]|len(zero)|zero|数组里的每个 byte 都有默认值。|创世块是共同约定的起点。这里用全零表示没有父块，真实网络还要约定创世块的具体内容。
拴住父块|新块要记住上一块 A 的哈希。选一份字节作为输入，让核对通过。|parent := sha256.Sum256([]byte("A")); prev := sha256.Sum256([]byte(@)); fmt.Println(parent == prev)|"A"|"B"|"a"|prev 是 previous 的缩写，保存父块指纹。|下一块承诺了上一块的内容。只记高度不够，同一高度可能有两个不同的候选块。
装配区块头|父哈希 32 字节，消息 hi 有 2 字节。把消息展开追加，得到 34 字节。|var prev [32]byte; data := []byte("hi"); _=data; header := append(prev[:],@); fmt.Println(len(header))|data...|data[0]|prev[:]...|... 将切片中的元素逐个交给 append。|这里父指纹宽度固定，后面全是消息。若有两个可变长字段，应加长度或使用无歧义的编码。
一处旧账|旧块 A 被改成 X，后继仍存旧指纹。用新内容重算，让检查失败。|saved := sha256.Sum256([]byte("A")); now := []byte("X"); _=now; check := @; fmt.Println(saved == check)|sha256.Sum256(now)|saved|sha256.Sum256([]byte("A"))|从 now 重新计算，别用保存的答案自证。|校验发现断链。但若有人把后面每一块也重算，单靠哈希链无法阻止他，需要可信锚点或共识规则。
巡链起点|数组中每个数代表各块高度。逐对检查相邻高度，从哪一格开始才会检查两条边？|h := []int{0,1,2}; checks := 0; for i := @; i < len(h); i++ { if h[i] == h[i-1]+1 { checks++ } }; fmt.Println(checks)|1|2|3|当前下标 i 要有前一项 i-1。第 0 格没有前一项。|三块有两条连接。真实校验除了高度，还要重算父哈希、检查工作量并验证交易。
断链试炼|三个块的编号是 4、7、9。最后一块错误地引用 8。找出第一个坏下标 2。|ids := []int{4,7,9}; prev := []int{0,4,8}; bad := -1; for i:=1;i<len(ids);i++ { if @ { bad=i; break } }; fmt.Println(bad)|prev[i] != ids[i-1]|prev[i] == ids[i-1]|prev[i] != ids[i]|把当前块的引用和前一块的编号比。break 会立刻离开循环。|第一对 4 等于 4，第二对 8 不等于 7。这道题用短编号方便手算，真正的链接使用完整哈希。
#08 默克尔树林
种下叶子|每笔交易先做一次哈希。为交易 A 生成叶子，确保它与预期指纹相同。|tx := []byte("A"); leaf := @; fmt.Println(leaf == sha256.Sum256(tx))|sha256.Sum256(tx)|sha256.Sum256(nil)|sha256.Sum256([]byte("B"))|nil 在这里表示空字节切片。选装着交易的那一份。|叶子是树的底层。把交易压成等长指纹后，可以两两合并，最后只留下一个根。
拼合左右|左右指纹各 32 字节。前半放左，后半放右，让右边的标记 9 在位置 32。|var pair [64]byte; var right [32]byte; right[0]=9; copy(pair[@:],right[:]); fmt.Println(pair[32])|32|0|33|copy(目标, 来源) 从目标开头依次写入。|位置 0 到 31 留给左边。位置 32 到 63 刚好放下右边。copy 最多复制两边较短的长度。
顺序有意义|用 A、B 代替两个短指纹。生成左 A 右 B 的父节点。|join := func(l,r string)[32]byte{return sha256.Sum256([]byte(l+r))}; fmt.Println(@ == join("A","B"))|join("A","B")|join("B","A")|join("A","A")|方向是证明的一部分。左边在前。|交换顺序一般会改变根。这里省略了真实指纹的长度，实验台会实际拼接两个 32 字节哈希。
落单叶子|按本岛的奇数规则，把 [A B C] 补成 [A B C C]。|xs := []string{"A","B","C"}; xs = append(xs,@); fmt.Println(xs)|xs[len(xs)-1]|xs[0]|xs[1]|取最后一项时别忘了下标从 0 开始。|重复最后一个叶子是一种约定，其他树可能采用不同规则。计算和验证必须一致。
轻装上路|8 片叶子每层减半。验证一片需要几枚兄弟指纹？每上升一层加 1。|steps := 0; for n:=8; n>1; @ { steps++ }; fmt.Println(steps)|n /= 2|n--|n /= 4|画出 8 → 4 → 2 → 1。数箭头。|只需 3 枚兄弟指纹和各自方向。叶子数翻倍只多走一层，这就是对数级增长。
验根试炼|手里是 B，左兄弟 A，上层右兄弟 CD。按方向还原 ABCD。|join := func(a,b string)string{return "("+a+b+")"}; branch := join("A","B"); other := join("C","D"); _=other; fmt.Println(@)|join(branch,other)|join(other,branch)|join(branch,branch)|用括号展示树形，目标是 ((AB)(CD))。|真正的每次 join 都做哈希。与可信区块头里的根相同，可以证明收录，不能单独证明交易有效或不会被重组。
#09 钱包与找零
最小单位|本岛 1 枚币等于 100 个小单位。把 2 枚零 5 小单位写成整数 205。|var coins uint64 = 2; fmt.Println(@)|coins * 100 + 5|coins + 5|coins * 105|先统一单位再相加。uint64 表示非负的 64 位整数。|整数避免十进制小数带来的舍入误差，但仍要防止越界。链上金额一般按协议指定的最小单位记录。
零钱袋|每张未花凭证有一个编号。查询凭证 a 是否还在，读出 20 true。|u := map[string]int{"a":20,"b":7}; n,ok := u[@]; fmt.Println(n,ok)|"a"|"b"|"c"|把凭证编号当作 map 的键。|UTXO 是尚未花掉的交易输出。这里简写为 a，实际常用交易 ID 加输出下标定位。
整袋消费|花掉 a，保留 b。检查 a 已不在且还剩 1 张。|u := map[string]int{"a":20,"b":7}; delete(u,@); _,ok := u["a"]; fmt.Println(ok,len(u))|"a"|"b"|"x"|delete 接收一个 map 和要移除的键。|旧输出要整张消耗。你不能把 20 的原凭证改写成 12，而要创建新的找零输出。
别漏手续费|消耗 20，给朋友 7，矿工费 1。找零应为 12。|input,send,fee := 20,7,1; _=fee; fmt.Println(@)|input - send - fee|input - send|input + send - fee|输入 = 收款 + 找零 + 手续费。|真实代码要在相减前检查金额，特别是无符号整数，余额不足时直接相减会绕回一个很大的数。
重复付款|同一张 a 已经花过。再次查询时，只在凭证存在的情况下接受。|u := map[string]int{"a":20}; delete(u,"a"); _,ok := u["a"]; _=ok; accept := @; fmt.Println(accept)|ok|!ok|len(u)==0|! 表示取反。看清楚变量问的是能否接受。|节点要按顺序更新可花集合，同一笔交易内也要排除重复输入。签名正确仍可能是重复消费。
守恒试炼|输入 20，输出 7 和 14。拒绝凭空多出的 1 个单位。|in := 20; _=in; outs := []int{7,14}; total:=0; for _,x := range outs { total += x }; fmt.Println(@)|total <= in|total >= in|total > 0|先加总再比较。输出比输入少的部分可作费用。|这只是守恒检查的一部分。还要检查每项范围、求和溢出、所有权、重复输入以及特殊发行规则。
#10 签名邮局
两把钥匙|签名由私钥完成，验证交给公钥。选择可以贴在公告栏的名字。|pub,priv := "公钥","私钥"; _ = priv; _ = pub; fmt.Println(@)|pub|priv|pub + priv|能让任何人检查，但不能让别人替你签。|签名用于验证消息和密钥的关系，消息本身仍可读。本章用 Go 标准库的 Ed25519 演示，和 ECDSA 是不同算法。
固定练习种子|只在练习里用 32 字节全零种子创建密钥。找出私钥的字节数 64。|seed := make([]byte,32); sk := ed25519.NewKeyFromSeed(seed); _=sk; fmt.Println(@)|len(sk)|len(seed)|len(sk) + len(seed)|make([]byte,32) 创建 32 个零。sk 是生成的私钥。|示范种子完全公开，绝不能存放资产。Go 的 Ed25519 私钥表示包含种子和公钥。真实密钥应来自安全随机源。
盖下印章|给消息 pay 签名，查看签名字节数 64。|sk := ed25519.NewKeyFromSeed(make([]byte,32)); msg:=[]byte("pay"); sig:=ed25519.Sign(sk,msg); _=sig; fmt.Println(@)|len(sig)|len(msg)|len(sig)+len(msg)|Sign(私钥, 消息) 返回签名字节。|签名绑定的是具体字节。转账时应把收款人、金额等必要字段一起编码签署，否则未覆盖的字段可能被替换。
拆信验证|拿公钥和原文验签。让结果为 true。|sk := ed25519.NewKeyFromSeed(make([]byte,32)); pk := sk.Public().(ed25519.PublicKey); m:=[]byte("7"); sig:=ed25519.Sign(sk,m); fmt.Println(ed25519.Verify(pk,@,sig))|m|[]byte("8")|nil|Verify 依次需要公钥、消息、签名。m 是原文。|Public 返回通用接口，后面的类型断言取出具体公钥。实际处理外部数据还要检查类型和长度。
偷换金额|给 7 签过名后，有人改成 8。保留原签名，检查新消息是否通过。|sk:=ed25519.NewKeyFromSeed(make([]byte,32)); pk:=sk.Public().(ed25519.PublicKey); old:=[]byte("7"); sig:=ed25519.Sign(sk,old); changed:=[]byte("8"); _=changed; fmt.Println(ed25519.Verify(pk,@,sig))|changed|old|[]byte("7")|站在收信人的位置，检查实际收到的 changed。|同一把公钥和同一份签名，改一个字符就会验证失败。验签成功也需要确认公钥是这张凭证授权的那一把。
双锁试炼|签名是真的，凭证却已被花掉。让这笔交易停下来。|signed,unspent := true,false; _=signed; _=unspent; fmt.Println(@)|signed && unspent|signed|!unspent|一把锁证明授权，一把锁检查钱还在不在。|同一份签名可以被重复展示。防双花需要共享账本状态和一致的交易顺序，单独验签不够。
#11 工作量矿洞
试一个数|nonce 像密码锁上可反复调整的数字。让它从 0 试到 1。|nonce := 0; @; fmt.Println(nonce)|nonce++|nonce += 2|nonce--|每次只前进一步。|改变 nonce 会改变区块头字节，进而改变哈希。无法从上一次结果直接推断下一次会不会成功。
越小越难|本岛规定哈希值必须严格小于目标。哈希为 12，目标也为 12，应拒绝。|hash,target := 12,12; fmt.Println(hash @ target)|<|<=|==|相等不算小于。|目标越小，可接受的结果越少。这里只用小整数演示，具体网络可能采用小于等于，例如比特币。
看第一字节|练习只看第一个字节。取出哈希的首字节与阈值比较，显示这个字节本身。|h := sha256.Sum256([]byte("rock")); fmt.Println(@)|h[0]|h[1]|len(h)|字节编号从 0 开始。|首字节小于 16 时，最高四位全是 0。假定哈希均匀，平均约 16 次尝试才命中一次，不保证第 16 次成功。
找到就停|候选数值是 30、8、3。找到第一个小于 10 的值 8 就离开循环。|win:=0; for _,h:=range []int{30,8,3} { if h<10 { win=h; @ } }; fmt.Println(win)|break|continue|win++|continue 只跳过本轮，break 会离开循环。|如果继续搜索，后面的 3 会覆盖第一次命中。真正挖矿还要把对应 nonce 交给别人复查。
传递消息|创建能暂存一个整数的通道。把找到的 nonce 8 送进去，再取出来。|ch := make(chan int,1); ch <- 8; fmt.Println(@)|<-ch|len(ch)|cap(ch)|箭头指向通道是发送，写在通道左边就是接收。|chan 可以在不同任务之间传值。这里用容量为 1 的缓冲区，所以先发送再接收也能完成。
矿工试炼|用 go 启动一名矿工。等待它报告编号 7，再交出结果。|ch := make(chan int,1); go func(){ ch <- 7 }(); n := <-ch; _=n; fmt.Println(@)|n|n + 1|cap(ch)|go 让函数并发执行。接收会等消息到来。|并发不保证谁先跑。多个矿工抢先报告时，其他工人要能停止。下一章给他们装上退出信号。
#12 分叉与共识
收工信号|主管调用 cancel。查看 ctx.Err() 是否已有错误，让结果为 true。|ctx,cancel := context.WithCancel(context.Background()); cancel(); fmt.Println(@)|ctx.Err() != nil|ctx.Err() == nil|ctx == nil|nil 表示这里没有错误。取消后 Err 会返回取消原因。|取消是通知，任务仍要主动查看 ctx.Done() 或 Err() 并返回。长循环要定期检查，避免矿工白跑。
共享记事本|两名矿工共用计数器。锁住后给计数加一，确保这次结果为 1。|var mu sync.Mutex; n:=0; mu.Lock(); @; mu.Unlock(); fmt.Println(n)|n++|n--|n += 2|Lock 和 Unlock 之间是受保护的区域。|本例只演示锁的位置。真实并发里所有访问者都要遵守同一把锁，也可以让一个任务独占状态并用通道通信。
交易候车厅|交易池已有 A、B。A 刚进了区块，把它移出，确认 B 仍在。|pool:=map[string]bool{"A":true,"B":true}; delete(pool,@); fmt.Println(pool["A"],pool["B"])|"A"|"B"|"C"|交易池装的是本节点还在等打包的交易。|不同节点可能收到不同的交易。广播表示传播，进入池不代表已经确认。
两条岔路|分区后两个分支都有效。A 有三块各 2 分，B 有两块各 4 分。判断 B 的累计工作是否更大。|a,b := 3*2,2*4; _=a; _=b; fmt.Println(@)|b > a|2 > 3|b == a|比总分 8 和 6，别只数块数。|工作量链通常比较有效分支的累计工作。这里用给定分数代表工作，不代表每个节点实际尝试次数。
回到路口|旧链是 [0 1 2 3]，共同祖先是 1。保留到它为止，接上 8、9、10。|old:=[]int{0,1,2,3}; next:=append(old[:@],8,9,10); fmt.Println(next)|2|1|3|右边界不包含在切片中。要留两个元素。|链重组还需回滚旧分支的交易影响，再按顺序应用新分支。掉出的交易只有仍有效才有机会重回交易池。
守岛试炼|候选链工作更多，但里面有双花。把有效性检查放在比较工作之前，保住旧链。|valid := false; work,best := 15,10; _=work; _=best; _=valid; adopt:=@; fmt.Println(adopt)|valid && work > best|work > best|!valid|先检查规则，再比较谁的工作更多。|你现在可以解释为什么工作量不能把无效交易变成有效交易。接下来把字节、链、钱包、挖矿和校验接成一台小节点。
#13 毕业小节点
打包消息|节点收到一笔 7 单位的付款。用十进制写出 A>B:7，别把数量当字符编号。|n:=7; msg:=fmt.Sprintf(@,n); fmt.Println(msg)|"A>B:%d"|"B>A:%d"|"A>B:%02d"|Sprintf 把格式化结果作为字符串送回来，%d 写十进制整数。|地址和格式在练习中固定。真实节点需要明确字段边界、版本、签名覆盖范围。下一关要对这串字节做哈希。
记下收据|为消息生成指纹，确认用同样的编码可以复现。|msg:="A>B:7"; receipt:=sha256.Sum256([]byte(msg)); fmt.Println(receipt == sha256.Sum256([]byte(@)))|msg|"A>B:07"|"B>A:7"|即使金额相同，多一个前导零也改变字节。|这里仅有一笔交易，约定单叶树的根就是叶子。下一步把根和父指纹一起封进区块头。
拼装新块|父指纹、交易根、1 字节 nonce 依次放入区块头，长度应为 65。|var prev [32]byte; root:=sha256.Sum256([]byte("A>B:7")); header:=append(prev[:],root[:]...); header=append(header,@); fmt.Println(len(header))|byte(0)|root[:]...|prev[:2]...|32 + 32 之后，只需追加一个起始字节。|这里的 nonce 只有 256 种可能。找不到解时需要扩大搜索空间。本关的简化区块头没有时间戳和难度字段。
真正开采|在最后一个字节依次试 0 到 255。找到首字节小于 16 的解，输出它的 nonce。|buf:=make([]byte,65); root:=sha256.Sum256([]byte("A>B:7")); copy(buf[32:],root[:]); win:=-1; for i:=0;i<256;i++ { buf[64]=byte(i); h:=sha256.Sum256(buf); _=h; if @ { win=i; break } }; fmt.Println(win)|h[0] < 16|h[0] < 0|i == 0|h[0] 是摘要第一字节。别拿尝试编号和目标比。|这是一次真实 SHA-256 搜索。初值 -1 表示没找到。别人只需要用你报出的那个编号重算一次。
复核与入账|本次凭证 20，支付 7，手续费 1。只有余额足够才删掉旧凭证，并记入两个新输出。|u:=map[string]int{"a":20}; n,ok:=u["a"]; if ok && n>=8 { delete(u,"a"); u["b"]=7; u["change"]=@ }; fmt.Println(u["a"],u["b"],u["change"])|n - 8|n - 7|n|目标是 0 7 12。删除键后 n 里仍保存着刚才读出的 20。|先做完整验证，再整体更新。真实节点还需保证中途失败不会只改一半。现在试试把重复付款挡在门外。
最后一道门|新块链接正确、工作达标，但又花了一次旧凭证 a。亲自写出三重检查，拒绝它。|u:=map[string]int{"b":7,"change":12}; _,ok:=u["a"]; linked,mined:=true,true; _=ok; _=linked; _=mined; accept:=@; fmt.Println(accept)|linked && mined && ok|linked && mined|!ok|每个条件都要为真。检查变量 ok 的来源。|毕业挑战：在手写模式从空白写出小账本，加入两笔付款，拒绝第二笔重复消费。再去实验台改动一笔交易，解释为什么旧根失效。
