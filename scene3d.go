package main

import (
	"arcchain/internal/curriculum"
	"arcchain/internal/govm"
	"fmt"
	"math"
	"sort"

	"github.com/egoist/mygo/ui"
)

// SceneState feeds the 3D voxel renderer with live execution frame data (independent of UI mode).
type SceneState struct {
	Kind      curriculum.SceneKind
	Frame     *govm.Frame
	Actions   []govm.Action
	Vars      map[string]govm.Value
	Outputs   []string
	Passed    bool
	Failed    bool
	Playing   bool
	Progress  float32 // 0..1 animation progress within current step
	ToyActive string  // selected pre-coding interactive toy payload
	Speech    string  // speech bubble text for voxel Gopher
	Unlocked  int     // how many chapters cleared (0..6) for persistent island upgrades
}

func (s SceneState) varMap() map[string]govm.Value {
	out := map[string]govm.Value{}
	for k, v := range s.Vars {
		out[k] = v
	}
	if s.Frame != nil {
		for _, vs := range s.Frame.Vars {
			out[vs.Name] = vs.Raw
		}
	}
	return out
}

func (s SceneState) varChanged(name string) bool {
	if s.Frame == nil {
		return false
	}
	for _, vs := range s.Frame.Vars {
		if vs.Name == name {
			return vs.Changed
		}
	}
	return false
}

func drawVoxelScene(p *ui.Painter, r ui.Rect, s SceneState) {
	// Sky gradient tailored per chapter world, harmonized with warm Tone paper aesthetic.
	skyTop, skyBot := hue("#cfeaf6"), hue("#f4f6ea")
	grass, pine := hue("#9fd695"), hue("#469f7d")
	switch s.Kind {
	case curriculum.SceneConveyor:
		skyTop, skyBot = hue("#d3eaf7"), hue("#f5f3e6")
		grass, pine = hue("#c6d887"), hue("#6f9960")
	case curriculum.SceneStorage:
		skyTop, skyBot = hue("#d6e6f5"), hue("#f4f1e8")
		grass, pine = hue("#b0d7a8"), hue("#4c8d88")
	case curriculum.SceneChain:
		skyTop, skyBot = hue("#d8e4f4"), hue("#f2efe6")
		grass, pine = hue("#a4cfbc"), hue("#3b7e8c")
	case curriculum.SceneMerkle:
		skyTop, skyBot = hue("#d2ebec"), hue("#f5f4e8")
		grass, pine = hue("#9ad4ab"), hue("#2e856e")
	case curriculum.SceneVault:
		skyTop, skyBot = hue("#e4e6f5"), hue("#f7f2e7")
		grass, pine = hue("#d6cf8d"), hue("#8d7952")
	case curriculum.SceneMining:
		skyTop, skyBot = hue("#d4e1f0"), hue("#f0eee7")
		grass, pine = hue("#99b9c2"), hue("#486f85")
	}
	p.FillGradient(r, ui.LinearGradient{From: skyTop, To: skyBot, Angle: 162}, 0)

	// Floating clouds
	white := hue("#fffcf5")
	for j, pos := range [][3]float32{{.13, .16, .58}, {.86, .19, .78}, {.54, .09, .34}} {
		cl := voxel{p, r.X + r.W*pos[0], r.Y + r.H*pos[1], min(r.W, r.H) * .12 * pos[2]}
		cl.center(0, 0, 0, 1.64, .55, .25, white)
		cl.center(-.22, .04, .24, .57, .46, .32, white)
		if j != 2 {
			cl.center(.27, .02, .23, .43, .42, .15, white)
		}
	}

	// Base 6x3 floating voxel island platform
	cols := 6
	v := ground(r, cols)
	v.p = p
	earth := hue("#a97e5c")
	deck := hue("#efe4c4")
	deckTop := hue("#f8efd6")

	for j := -1; j <= 1; j++ {
		for i := 0; i < cols; i++ {
			x, y := float32(i), float32(j)
			depth := .58 + .10*float32((i*5+j+3)%3)
			d := float32(1)
			if j == 1 {
				y = .76
				d = .52
			}
			v.center(x, y, -depth, .998, d, depth-.15, earth)
			col := grass.Mix(white, .05*float32((i+2+j)%3))
			v.center(x, y, -.155, 1, d, .155, col)
			if j == 0 {
				v.center(x, 0, 0, .93, .93, .035, deck)
				v.center(x, 0, .035, .90, .90, .022, deckTop)
			} else if j < 0 && (i == 0 || i == cols-1) {
				v.tree(x-.08, -1.05, .82+float32(i%2)*.18, pine)
			} else if j > 0 && i%2 == 0 {
				v.blossom(x+.2, .78, .72, white)
			}
		}
	}

	// Persistent growth mini-towers in the background representing cleared chapters!
	for u := 0; u < min(s.Unlocked, 4); u++ {
		bx := float32(1 + u)
		beaconCol := []ui.Color{hue("#48a784"), hue("#e8916a"), hue("#5798b8"), hue("#d9a13b")}[u%4]
		v.center(bx, -1.05, 0, .34, .34, .32+float32(u)*.08, hue("#5c748a"))
		v.center(bx, -1.05, .32+float32(u)*.08, .42, .42, .12, beaconCol)
	}

	// Render the specialized 3D data visualization for each SceneKind!
	switch s.Kind {
	case curriculum.SceneCrates:
		drawCratesScene(v, s)
	case curriculum.SceneConveyor:
		drawConveyorScene(v, s)
	case curriculum.SceneStorage:
		drawStorageScene(v, s)
	case curriculum.SceneChain:
		drawChainScene(v, s)
	case curriculum.SceneMerkle:
		drawMerkleScene(v, s)
	case curriculum.SceneVault:
		drawVaultScene(v, s)
	case curriculum.SceneMining:
		drawMiningScene(v, s)
	default:
		drawCratesScene(v, s)
	}

	// Cute Voxel Gopher companion on tile 0!
	bob := float32(0)
	if s.Playing {
		bob = float32(math.Sin(math.Pi*float64(s.Progress))) * .18
	} else if s.Passed {
		bob = .12
	}
	gopherX := float32(0.05)
	gopherY := float32(0.05)
	if s.Kind == curriculum.SceneMerkle {
		gopherX = -0.05
	}
	shadowD := .30 - .08*bob
	world{p: p}.poly(hue("#5e442c").Alpha(.18),
		v.at(gopherX-shadowD, gopherY-shadowD, .06),
		v.at(gopherX+shadowD, gopherY-shadowD, .06),
		v.at(gopherX+shadowD, gopherY+shadowD, .06),
		v.at(gopherX-shadowD, gopherY+shadowD, .06),
	)
	size := min(float32(1.18), max(float32(.96), 118/v.s))
	avatar := v.local(gopherX, gopherY, .07+bob, size)
	avatar.buddy(s.Passed, false, s.Failed, bob*3)

	// Celebration confetti on pass
	if s.Passed {
		for i := 0; i < 10; i++ {
			u := float64(i) * 2.1
			v.center(gopherX+float32(math.Cos(u))*.75, 0, .75+float32(math.Sin(u))*.52, .055, .055, .065,
				[]ui.Color{white, hue("#ffbe3c"), hue("#74e3ab")}[i%3])
		}
	}

	// Speech bubble
	speech := s.Speech
	if speech == "" {
		if s.Passed {
			speech = "逻辑全对！搞定啦！"
		} else if s.Failed {
			speech = "哪里不对，看看提示！"
		} else if s.Frame != nil && s.Frame.Narration != "" {
			speech = s.Frame.Narration
		} else if len(s.Outputs) > 0 {
			speech = "输出: " + s.Outputs[len(s.Outputs)-1]
		} else {
			speech = "写好代码点运行，看这里变化！"
		}
	}
	bubble(p, r, avatar.x, avatar.y-avatar.s*1.18-42, speech)
}

func drawBadge(v voxel, x, y, z float32, text string, bg, fg ui.Color) {
	rs := []rune(text)
	if len(rs) > 16 {
		text = string(rs[:14]) + "…"
	}
	pt := v.at(x, y, z)
	w, h := v.p.MeasureText(600, ui.Span{Text: text, Size: 12})
	v.p.Fill(ui.Rect{X: pt.x - w/2 - 7, Y: pt.y - h/2 - 3, W: w + 14, H: h + 6}, hue("#1c1b1a").Alpha(.14), 7)
	v.p.Fill(ui.Rect{X: pt.x - w/2 - 7, Y: pt.y - h/2 - 4, W: w + 14, H: h + 6}, bg, 7)
	v.p.Text(pt.x-w/2, pt.y-h/2-1, text, 12, fg)
}

func drawCratesScene(v voxel, s SceneState) {
	// Render live variables as physical 3D wooden/teal crates on tiles 1..4
	var list []govm.VarSnapshot
	if s.Frame != nil {
		list = s.Frame.Vars
	}
	if len(list) == 0 && len(s.Vars) > 0 {
		keys := make([]string, 0, len(s.Vars))
		for k := range s.Vars {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			if s.Vars[k].Kind != govm.KindFunc {
				list = append(list, govm.VarSnapshot{Name: k, Value: s.Vars[k].Inspect(), Raw: s.Vars[k]})
			}
		}
	}
	for idx := 0; idx < min(4, len(list)); idx++ {
		vs := list[idx]
		tx := float32(1 + idx)
		lift := float32(.06)
		crateCol := hue("#dfaa62")
		badgeBg, badgeFg := hue("#24495e"), hue("#fffcf0")
		if vs.Changed {
			lift = .18
			crateCol = hue("#50b89c")
			badgeBg = hue("#155952")
		}
		v.center(tx, 0, lift, .68, .62, .56, crateCol)
		v.center(tx, 0, lift+.02, .12, .64, .52, hue("#fff6dc"))
		v.center(tx, 0, lift+.34, .70, .64, .09, hue("#8c623d"))
		drawBadge(v, tx, 0, lift+.86, fmt.Sprintf("%s = %s", vs.Name, vs.Value), badgeBg, badgeFg)
	}
	// Signal beacon tower on tile 5
	lamp := hue("#d6b56d")
	if s.Passed {
		lamp = hue("#6be0a3")
	} else if s.Failed {
		lamp = hue("#f0706c")
	}
	v.center(5, 0, .06, .58, .54, .22, hue("#577289"))
	v.center(5, 0, .28, .22, .22, .85, hue("#6f8da3"))
	v.center(5, 0, 1.13, .44, .44, .32, lamp)
	if len(s.Outputs) > 0 {
		drawBadge(v, 5, 0, 1.72, s.Outputs[len(s.Outputs)-1], hue("#1c1b1a"), hue("#fffcf0"))
	} else {
		drawBadge(v, 5, 0, 1.72, "广播灯", hue("#5c5a54"), hue("#fffcf0"))
	}
}

func drawConveyorScene(v voxel, s SceneState) {
	// Metallic conveyor belt across tiles 1..5
	for i := 1; i <= 5; i++ {
		x := float32(i)
		v.center(x, 0, .06, .98, .76, .10, hue("#52687a"))
		v.center(x, 0, .16, .88, .62, .04, hue("#3b4d5c"))
		v.center(x-.25, 0, .20, .08, .60, .02, hue("#7f97aa"))
		v.center(x+.25, 0, .20, .08, .60, .02, hue("#7f97aa"))
	}
	// Inspect actions: build / pass / block
	var built, passed, blocked []string
	for _, a := range s.Actions {
		val := ""
		if len(a.Args) > 0 {
			val = a.Args[0].Display()
		}
		switch a.Name {
		case "build":
			built = append(built, val)
		case "pass":
			passed = append(passed, val)
		case "block":
			blocked = append(blocked, val)
		}
	}
	// If build bricks exist, draw brick row along the belt!
	if len(built) > 0 {
		for idx := 0; idx < min(5, len(built)); idx++ {
			tx := float32(1 + idx)
			v.center(tx, 0, .22, .62, .52, .38, hue("#e08b55"))
			v.center(tx, 0, .60, .54, .44, .08, hue("#f5b982"))
			drawBadge(v, tx, 0, .95, "#"+built[idx], hue("#155952"), hue("#fffcf0"))
		}
		return
	}
	// Draw Security Scanner Gate on tile 3
	gateCol := hue("#ffc553")
	if len(passed) > 0 && len(blocked) == 0 || s.Passed {
		gateCol = hue("#6be0a3")
	} else if len(blocked) > 0 {
		gateCol = hue("#f0706c")
	}
	for _, y := range []float32{-.36, .36} {
		v.center(3, y, .06, .16, .16, .95, hue("#4f677a"))
		v.center(3, y, 1.01, .20, .20, .14, gateCol)
	}
	v.center(3, 0, .95, .14, .88, .12, hue("#4f677a"))
	if len(blocked) > 0 && len(passed) == 0 {
		v.center(3, 0, .52, .08, .66, .12, hue("#f0706c"))
	}
	drawBadge(v, 3, 0, 1.42, "安检闸门", hue("#24495e"), hue("#fffcf0"))

	// Blocked parcels stacked on tiles 1-2
	for idx := 0; idx < min(2, len(blocked)); idx++ {
		tx := float32(2 - idx)
		v.center(tx, 0, .22, .52, .48, .42, hue("#eb7872"))
		drawBadge(v, tx, 0, .86, "拦 "+blocked[idx], hue("#9c2d25"), hue("#fffcf0"))
	}
	// Passed parcels on tiles 4-5
	for idx := 0; idx < min(2, len(passed)); idx++ {
		tx := float32(4 + idx)
		v.center(tx, 0, .22, .52, .48, .42, hue("#69d19c"))
		drawBadge(v, tx, 0, .86, "过 "+passed[idx], hue("#155952"), hue("#fffcf0"))
	}
	// If accumulator `sum` exists with no pass/block, show accumulating coin stack on tile 5
	vars := s.varMap()
	if sumV, ok := vars["sum"]; ok && len(passed) == 0 && len(blocked) == 0 {
		layers := max(1, min(6, sumV.Int/3+1))
		for h := 0; h < layers; h++ {
			v.center(5, 0, .22+float32(h)*.15, .58, .50, .13, hue("#f5c156"))
		}
		drawBadge(v, 5, 0, .35+float32(layers)*.15+.3, fmt.Sprintf("sum = %d", sumV.Int), hue("#155952"), hue("#fffcf0"))
	}
}

func drawStorageScene(v voxel, s SceneState) {
	vars := s.varMap()
	// Check for Struct (Block)
	for name, val := range vars {
		if val.Kind == govm.KindStruct {
			v.center(3, 0, .06, 1.25, .92, .85, hue("#489fb5"))
			v.center(3, 0, .91, 1.32, .98, .12, hue("#74e3ab"))
			hVal := val.FieldVals["Height"].Display()
			dVal := val.FieldVals["Data"].Display()
			drawBadge(v, 3, 0, 1.38, fmt.Sprintf("%s #%s · %s", name, hVal, dVal), hue("#155952"), hue("#fffcf0"))
			return
		}
	}
	// Check for Map (labeled drawers)
	for _, val := range vars {
		if val.Kind == govm.KindMap {
			keys := make([]string, 0, len(val.Map))
			for k := range val.Map {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			for idx := 0; idx < min(4, len(keys)); idx++ {
				k := keys[idx]
				tx := float32(1.5 + float32(idx)*1.1)
				v.center(tx, 0, .06, .76, .66, .62, hue("#c28955"))
				v.center(tx, .34, .34, .22, .05, .08, hue("#ffd269"))
				drawBadge(v, tx, 0, .96, fmt.Sprintf("%s: %s", k, val.Map[k].Display()), hue("#24495e"), hue("#fffcf0"))
			}
			return
		}
	}
	// Check for Slice (indexed cargo cars)
	for _, val := range vars {
		if val.Kind == govm.KindSlice {
			for idx := 0; idx < min(5, len(val.Slice)); idx++ {
				tx := float32(1 + idx)
				v.center(tx, 0, .06, .76, .60, .10, hue("#577289"))
				v.center(tx, 0, .16, .64, .52, .48, hue("#59a9c2"))
				if idx > 0 {
					v.center(tx-.5, 0, .14, .32, .12, .08, hue("#3b4d5c"))
				}
				drawBadge(v, tx, 0, .92, fmt.Sprintf("[%d] %s", idx, val.Slice[idx].Display()), hue("#155952"), hue("#fffcf0"))
			}
			return
		}
	}
	// Default: Function processing machine (Input -> Gear Box -> Outputs)
	v.center(3, 0, .06, 1.15, .86, .82, hue("#527996"))
	v.center(3, 0, .88, .82, .62, .22, hue("#ffc553"))
	drawBadge(v, 3, 0, 1.42, "func 加工机", hue("#24495e"), hue("#fffcf0"))
	drawCratesScene(v, s)
}

func drawChainScene(v voxel, s SceneState) {
	vars := s.varMap()
	// Mode A: Toy or Hash Avalanche comparison (h1 vs h2)
	if _, hasH1 := vars["h1"]; hasH1 || s.ToyActive == "Go" || s.ToyActive == "go" || s.ToyActive == "Go " {
		h1 := vars["h1"].Str
		h2 := vars["h2"].Str
		if h1 == "" {
			h1 = govm.ShortSHA256("Go")
		}
		if s.ToyActive != "" && h2 == "" {
			h2 = govm.ShortSHA256(s.ToyActive)
		}
		v.center(2, 0, .06, .88, .74, .78, hue("#489fb5"))
		drawBadge(v, 2, 0, 1.15, "H1 "+shortStr(h1, 8), hue("#24495e"), hue("#fffcf0"))
		c2 := hue("#e08b55")
		if h2 != "" && h2 != h1 {
			c2 = hue("#50b89c")
		}
		v.center(4.5, 0, .06, .88, .74, .78, c2)
		lbl2 := "H2 待计算"
		if h2 != "" {
			lbl2 = "H2 " + shortStr(h2, 8)
		}
		drawBadge(v, 4.5, 0, 1.15, lbl2, hue("#155952"), hue("#fffcf0"))
		return
	}

	// Mode B: Two linked Block structs (b0 -> b1)
	if b0, ok0 := vars["b0"]; ok0 && b0.Kind == govm.KindStruct {
		b1 := vars["b1"]
		linked := b0.FieldVals["Hash"].Str != "" && b0.FieldVals["Hash"].Str == b1.FieldVals["PrevHash"].Str
		v.center(1.8, 0, .06, .92, .76, .74, hue("#50b89c"))
		drawBadge(v, 1.8, 0, 1.10, "#0 "+shortStr(b0.FieldVals["Hash"].Str, 6), hue("#155952"), hue("#fffcf0"))
		linkCol := hue("#eb6f6a")
		if linked {
			linkCol = hue("#6be0a3")
		}
		v.center(3.0, 0, .38, 1.35, .14, .14, linkCol)
		b1Col := hue("#eb6f6a")
		if linked {
			b1Col = hue("#50b89c")
		}
		v.center(4.3, 0, .06, .92, .76, .74, b1Col)
		lbl := "断链!"
		if linked {
			lbl = "#1 已链接 ✓"
		}
		drawBadge(v, 4.3, 0, 1.10, lbl, hue("#24495e"), hue("#fffcf0"))
		return
	}

	// Mode C: 4-Block chain tamper detection
	dataSlice := vars["data"]
	savedSlice := vars["savedHash"]
	if savedSlice.Kind != govm.KindSlice {
		savedSlice = vars["saved"]
	}
	count := 4
	if dataSlice.Kind == govm.KindSlice && len(dataSlice.Slice) > 0 {
		count = min(4, len(dataSlice.Slice))
	}
	broken := false
	for i := 0; i < count; i++ {
		tx := float32(1.4 + float32(i)*1.18)
		tampered := s.ToyActive == "tamper" && i == 2
		if dataSlice.Kind == govm.KindSlice && savedSlice.Kind == govm.KindSlice && i < len(savedSlice.Slice) {
			if govm.ShortSHA256(dataSlice.Slice[i].Str) != savedSlice.Slice[i].Str {
				tampered = true
			}
		}
		if tampered {
			broken = true
		}
		col := hue("#50b89c")
		tag := fmt.Sprintf("#%d 正常", i)
		bg := hue("#155952")
		if broken {
			col = hue("#eb6f6a")
			bg = hue("#9c2d25")
			if tampered {
				tag = fmt.Sprintf("#%d 被篡改!", i)
			} else {
				tag = fmt.Sprintf("#%d 断链", i)
			}
		}
		if i > 0 {
			lCol := hue("#6be0a3")
			if broken {
				lCol = hue("#eb6f6a")
			}
			v.center(tx-.59, 0, .34, .46, .12, .12, lCol)
		}
		v.center(tx, 0, .06, .74, .66, .64, col)
		drawBadge(v, tx, 0, .98, tag, bg, hue("#fffcf0"))
	}
}

func drawMerkleScene(v voxel, s SceneState) {
	vars := s.varMap()
	hasLeft := vars["left"].Str != ""
	hasRight := vars["right"].Str != ""
	hasRoot := vars["root"].Str != ""

	// 4 leaf nodes along bottom row
	leaves := []string{"TxA", "TxB", "TxC", "TxD"}
	xs := []float32{1.2, 2.3, 3.6, 4.7}
	for i, x := range xs {
		v.center(x, 0, .06, .62, .56, .38, hue("#489fb5"))
		drawBadge(v, x, 0, .62, leaves[i], hue("#24495e"), hue("#fffcf0"))
	}
	// 2 branch nodes + connecting pillars
	lCol, rCol := hue("#9aa8b3"), hue("#9aa8b3")
	if hasLeft {
		lCol = hue("#50b89c")
	}
	if hasRight {
		rCol = hue("#50b89c")
	}
	v.center(1.75, 0, .42, 1.15, .10, .10, lCol)
	v.center(1.75, 0, .52, .14, .14, .30, lCol)
	v.center(1.75, 0, .82, .68, .56, .38, lCol)
	drawBadge(v, 1.75, 0, 1.38, "Left AB", hue("#155952"), hue("#fffcf0"))

	v.center(4.15, 0, .42, 1.15, .10, .10, rCol)
	v.center(4.15, 0, .52, .14, .14, .30, rCol)
	v.center(4.15, 0, .82, .68, .56, .38, rCol)
	drawBadge(v, 4.15, 0, 1.38, "Right CD", hue("#155952"), hue("#fffcf0"))

	// Root node on top + connecting beam
	rootCol := hue("#c9c2b2")
	rootLbl := "Root 待合并"
	if hasRoot {
		rootCol = hue("#f5be41")
		rootLbl = "Root " + shortStr(vars["root"].Str, 6)
	}
	v.center(2.95, 0, 1.18, 2.40, .10, .10, rootCol)
	v.center(2.95, 0, 1.28, .16, .16, .28, rootCol)
	v.center(2.95, 0, 1.56, .84, .64, .44, rootCol)
	drawBadge(v, 2.95, 0, 2.22, rootLbl, hue("#84540c"), hue("#fffcf0"))
}

func drawVaultScene(v voxel, s SceneState) {
	vars := s.varMap()
	// Draw UTXO treasure chests if `utxo` map exists
	if u, ok := vars["utxo"]; ok && u.Kind == govm.KindMap {
		keys := make([]string, 0, len(u.Map))
		for k := range u.Map {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for idx := 0; idx < min(3, len(keys)); idx++ {
			k := keys[idx]
			tx := float32(1.4 + float32(idx)*1.25)
			v.center(tx, 0, .06, .76, .58, .44, hue("#ad6b43"))
			v.center(tx, 0, .34, .80, .62, .10, hue("#f5c156"))
			v.center(tx, 0, .50, .52, .42, .16, hue("#ffd76e"))
			drawBadge(v, tx, 0, .96, fmt.Sprintf("%s: %s币", k, u.Map[k].Display()), hue("#84540c"), hue("#fffcf0"))
		}
		if len(keys) == 0 {
			drawBadge(v, 2.4, 0, .72, "旧凭证已全部销毁", hue("#5c5a54"), hue("#fffcf0"))
		}
	}
	// Vault Lock / Signature Pillar on tile 5
	lockCol := hue("#ffc553")
	lockText := "金库安检"
	if s.Passed {
		lockCol = hue("#6be0a3")
		lockText = "验证通过 ✓"
	} else if s.Failed {
		lockCol = hue("#eb6f6a")
		lockText = "安全警报!"
	} else if okV, has := vars["ok"]; has {
		if okV.Bool {
			lockCol = hue("#6be0a3")
			lockText = "签名有效 ✓"
		} else {
			lockCol = hue("#eb6f6a")
			lockText = "签名无效 ✗"
		}
	}
	v.center(5, 0, .06, .72, .64, .95, hue("#4f677a"))
	v.center(5, 0, 1.01, .56, .50, .36, lockCol)
	drawBadge(v, 5, 0, 1.65, lockText, hue("#24495e"), hue("#fffcf0"))
}

func drawMiningScene(v voxel, s SceneState) {
	vars := s.varMap()
	// Mode A: Fork Switch Track (validA / validB)
	if _, hasFork := vars["validA"]; hasFork {
		wA := max(1, min(5, vars["workA"].Int/3+1))
		wB := max(1, min(5, vars["workB"].Int/3+1))
		colA := hue("#50b89c")
		if !vars["validA"].Bool {
			colA = hue("#eb6f6a")
		}
		colB := hue("#50b89c")
		if !vars["validB"].Bool {
			colB = hue("#eb6f6a")
		}
		for i := 0; i < wA; i++ {
			v.center(1.6+float32(i)*.82, -.55, .06, .66, .50, .44, colA)
		}
		drawBadge(v, 2.6, -.55, .86, fmt.Sprintf("分支A 算力%d", vars["workA"].Int), hue("#155952"), hue("#fffcf0"))
		for i := 0; i < wB; i++ {
			v.center(1.6+float32(i)*.82, .52, .06, .66, .50, .44, colB)
		}
		drawBadge(v, 2.6, .52, .86, fmt.Sprintf("分支B 算力%d", vars["workB"].Int), hue("#9c2d25"), hue("#fffcf0"))
		return
	}

	// Mode B: Mining Rig Tower
	v.center(2.8, 0, .06, 1.25, .92, .32, hue("#4a6073"))
	v.center(2.8, 0, .38, .92, .74, 1.05, hue("#3b5163"))
	coreCol := hue("#ffc553")
	lbl := "矿机待命"
	if f, ok := vars["found"]; ok && f.Int >= 0 {
		coreCol = hue("#6be0a3")
		lbl = fmt.Sprintf("出块! nonce=%d", f.Int)
	} else if n, ok := vars["nonce"]; ok {
		lbl = fmt.Sprintf("算力搜索 #%d", n.Int)
	} else if s.Passed {
		coreCol = hue("#6be0a3")
		lbl = "节点运行正常 ✓"
	}
	for k := 0; k < 4; k++ {
		v.center(2.8, .38, .48+float32(k)*.22, .62, .06, .12, coreCol)
	}
	v.center(2.8, 0, 1.43, .76, .62, .22, coreCol)
	drawBadge(v, 2.8, 0, 1.98, lbl, hue("#155952"), hue("#fffcf0"))

	// Newly mined golden block on tile 5
	if s.Passed {
		v.center(5, 0, .06, .78, .68, .68, hue("#f5be41"))
		drawBadge(v, 5, 0, 1.05, "新区块 ✓", hue("#84540c"), hue("#fffcf0"))
	}
}

func shortStr(s string, n int) string {
	rs := []rune(s)
	if len(rs) <= n {
		return s
	}
	return string(rs[:n]) + "…"
}
