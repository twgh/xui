package ui

import "testing"

// kinds 把条目序列压成可读的类型串, 便于断言。
func pagKinds(items []pagItem) string {
	out := make([]rune, 0, len(items))
	for _, it := range items {
		switch it.kind {
		case pagPrev:
			out = append(out, 'p')
		case pagPage:
			out = append(out, 'n')
		case pagEllipsis:
			out = append(out, '.')
		case pagNext:
			out = append(out, 'q')
		}
	}
	return string(out)
}

func TestPaginationSequenceModes(t *testing.T) {
	full := &Pagination{total: 120, pageSize: 10, page: 5}
	if got, want := pagKinds(full.sequence()), "pn.nnn.nq"; got != want {
		t.Fatalf("full mode middle = %q, want %q", got, want)
	}

	// 简洁: 只有页码, 没有上一页/下一页
	simple := &Pagination{total: 120, pageSize: 10, page: 5, mode: pagModeSimple}
	if got, want := pagKinds(simple.sequence()), "n.nnn.n"; got != want {
		t.Fatalf("simple mode = %q, want %q", got, want)
	}

	// 仅导航: 只有上一页/下一页
	nav := &Pagination{total: 120, pageSize: 10, page: 5, mode: pagModeNav}
	if got, want := pagKinds(nav.sequence()), "pq"; got != want {
		t.Fatalf("nav mode = %q, want %q", got, want)
	}

	// 页数不超过折叠阈值时全是页码
	short := &Pagination{total: 30, pageSize: 10, page: 2}
	if got, want := pagKinds(short.sequence()), "pnnnq"; got != want {
		t.Fatalf("short full mode = %q, want %q", got, want)
	}
}

// 折叠的槽位数必须恒定(翻页跨段时整行宽度不变, 点击位置才稳定)。
func TestPaginationSlotCountStable(t *testing.T) {
	g := &Pagination{total: 10000, pageSize: 10}
	for page := 1; page <= g.PageCount(); page++ {
		g.page = page
		if got, want := len(g.sequence()), pagMaxLinks+2; got != want {
			t.Fatalf("page %d slots = %d, want %d", page, got, want)
		}
	}
	// 简洁形态同样恒定(只是去掉了两端导航)
	g.mode = pagModeSimple
	for page := 1; page <= g.PageCount(); page++ {
		g.page = page
		if got, want := len(g.sequence()), pagMaxLinks; got != want {
			t.Fatalf("simple page %d slots = %d, want %d", page, got, want)
		}
	}
}

// clickable 决定键盘能否停在该条目上: 省略号与到边界的导航不可点。
func TestPaginationClickable(t *testing.T) {
	g := &Pagination{total: 120, pageSize: 10, page: 1}
	g.items = g.sequence() // [p][1][2][3][4][5][.][12][q]
	if g.clickable(0) {
		t.Fatal("prev must be disabled on the first page")
	}
	if !g.clickable(len(g.items) - 1) {
		t.Fatal("next must be enabled on the first page")
	}
	for i, it := range g.items {
		if it.kind == pagEllipsis && g.clickable(i) {
			t.Fatalf("ellipsis at %d must not be clickable", i)
		}
	}

	g.page = g.PageCount()
	g.items = g.sequence()
	if g.clickable(len(g.items) - 1) {
		t.Fatal("next must be disabled on the last page")
	}
	if !g.clickable(0) {
		t.Fatal("prev must be enabled on the last page")
	}
}

// 键盘左右移动必须跳过省略号与到边界的导航项(用纯函数 pagSeek 验证)。
func TestPaginationFocusSeek(t *testing.T) {
	g := &Pagination{total: 120, pageSize: 10, page: 5}
	g.items = g.sequence() // [p][1][.][4][5][6][.][12][q]
	ok := func(i int) bool { return g.clickable(i) }

	var visits []int
	for i := 1; i < len(g.items); {
		visits = append(visits, i)
		next := pagSeek(len(g.items), i+1, 1, ok)
		if next < 0 {
			break
		}
		i = next
	}
	want := []int{1, 3, 4, 5, 7, 8}
	if len(visits) != len(want) {
		t.Fatalf("right visits = %v, want %v", visits, want)
	}
	for i := range want {
		if visits[i] != want[i] {
			t.Fatalf("right visits = %v, want %v", visits, want)
		}
	}

	// 反向从最后一个可点项开始, 一路减到第一个页码(跳过省略号)。
	if got := pagSeek(len(g.items), 8, -1, ok); got != 8 {
		t.Fatalf("seek from last = %d, want 8", got)
	}
	if got := pagSeek(len(g.items), 6, -1, ok); got != 5 {
		t.Fatalf("seek left from ellipsis = %d, want 5", got)
	}

	// 第一页时"上一页"不可点: 从 0 起反向找不到任何可点条目。
	g.page = 1
	g.items = g.sequence()
	ok = func(i int) bool { return g.clickable(i) }
	if got := pagSeek(len(g.items), 0, -1, ok); got != -1 {
		t.Fatalf("seek left on first page = %d, want -1", got)
	}
	if got := pagSeek(len(g.items), 9, 1, ok); got != -1 {
		t.Fatalf("seek past end = %d, want -1", got)
	}
}

// 页码变化后焦点下标要是不可点(省略号/越界), normalizeFocus 会把它收敛掉。
func TestPaginationFocusReset(t *testing.T) {
	g := &Pagination{total: 120, pageSize: 10, page: 1}
	g.items = g.sequence()
	g.focus = 0 // 第一页时"上一页"不可点
	g.normalizeFocus()
	if g.focus != -1 {
		t.Fatalf("focus on disabled item = %d, want -1", g.focus)
	}

	// 可点条目与越界下标的行为
	g.focus = 1 // 页码 1, 可点
	g.normalizeFocus()
	if g.focus != 1 {
		t.Fatalf("focus on page item = %d, want 1", g.focus)
	}
	g.focus = 99
	g.normalizeFocus()
	if g.focus != -1 {
		t.Fatalf("focus out of range = %d, want -1", g.focus)
	}
}

// PAG8 / PAG9: 整体禁用与单页隐藏时条目全部不可点、键盘寻址无结果。
func TestPaginationDisabledAndHidden(t *testing.T) {
	g := &Pagination{total: 120, pageSize: 10, page: 2}
	g.items = g.sequence()
	if !g.clickable(1) {
		t.Fatal("page item must be clickable when enabled")
	}

	g.disabled = true
	for i := range g.items {
		if g.clickable(i) {
			t.Fatalf("disabled item %d must not be clickable", i)
		}
	}
	if got := pagSeek(len(g.items), 0, 1, g.clickable); got != -1 {
		t.Fatalf("disabled seek = %d, want -1", got)
	}

	g.disabled = false
	if !g.clickable(1) {
		t.Fatal("page item must be clickable after re-enable")
	}

	g.hidden = true
	for i := range g.items {
		if g.clickable(i) {
			t.Fatalf("hidden item %d must not be clickable", i)
		}
	}
}

// PAG9: 只有一页(含 0 条)且开启 hideOnSinglePage 才折叠; 多页不折叠。
func TestPaginationShouldHide(t *testing.T) {
	cases := []struct {
		hide  bool
		pages int
		want  bool
	}{
		{true, 0, true},
		{true, 1, true},
		{true, 2, false},
		{false, 1, false},
		{false, 3, false},
	}
	for _, c := range cases {
		if got := pagShouldHide(c.hide, c.pages); got != c.want {
			t.Errorf("pagShouldHide(%v, %d) = %v, want %v", c.hide, c.pages, got, c.want)
		}
	}
}

// PAG12: 紧凑形态折叠成恒定 5 槽(靠前 / 靠后带相邻页, 中段只留首末与当前页)。
func TestPaginationCompactLinks(t *testing.T) {
	g := &Pagination{total: 200, pageSize: 10, compact: true} // 20 页
	for page := 1; page <= g.PageCount(); page++ {
		g.page = page
		if got, want := len(g.sequence()), pagCompactMaxLinks+2; got != want {
			t.Fatalf("compact page %d slots = %d, want %d", page, got, want)
		}
	}
	cases := []struct {
		page int
		want string
	}{
		{1, "pnnn.nq"}, // [1][2][3][…][20]
		{3, "pnnn.nq"},
		{4, "pn.n.nq"}, // [1][…][4][…][20]
		{10, "pn.n.nq"},
		{17, "pn.n.nq"},
		{18, "pn.nnnq"}, // [1][…][18][19][20]
		{20, "pn.nnnq"},
	}
	for _, c := range cases {
		g.page = c.page
		if got := pagKinds(g.sequence()); got != c.want {
			t.Errorf("compact page %d = %q, want %q", c.page, got, c.want)
		}
	}
	// 页数不超过 5 时全部列出(不折叠)
	short := &Pagination{total: 50, pageSize: 10, compact: true}
	if got, want := pagKinds(short.sequence()), "pnnnnnq"; got != want {
		t.Fatalf("compact short = %q, want %q", got, want)
	}
	// 非紧凑形态不受影响: 仍是 7 槽
	full := &Pagination{total: 200, pageSize: 10, page: 10}
	if got, want := pagKinds(full.sequence()), "pn.nnn.nq"; got != want {
		t.Fatalf("non-compact = %q, want %q", got, want)
	}
}

// PAG10 / PAG11: 尺寸档规格与对齐起点(窄容器夹到左缘)。
func TestPaginationSizeAndAlign(t *testing.T) {
	def := pagSpecOf(SelectSizeDefault)
	sm := pagSpecOf(SelectSizeSm)
	if def.linkH != 32 || sm.linkH != 28 {
		t.Fatalf("link height default=%d sm=%d, want 32/28", def.linkH, sm.linkH)
	}
	if sm.fontPx != 13 || sm.radiusCap != 12 {
		t.Fatalf("sm spec = %+v, want fontPx 13 / radiusCap 12", sm)
	}
	if sm.padOuter >= def.padOuter || sm.padInner >= def.padInner || sm.iconGap >= def.iconGap {
		t.Fatalf("sm paddings must shrink: def=%+v sm=%+v", def, sm)
	}
	if got := pagSpecOf(SelectSize(99)); got.linkH != 32 {
		t.Fatalf("unknown size link height = %d, want default 32", got.linkH)
	}

	cases := []struct {
		left, width, content int32
		align                PaginationAlign
		want                 int32
	}{
		{0, 200, 100, PaginationAlignCenter, 50},
		{0, 200, 100, PaginationAlignStart, 0},
		{0, 200, 100, PaginationAlignEnd, 100},
		{10, 200, 100, PaginationAlignCenter, 60},
		{0, 80, 100, PaginationAlignCenter, 0}, // 窄容器: 居中负值夹到左缘
		{0, 80, 100, PaginationAlignEnd, 0},    // 窄容器: 靠右也夹到左缘
	}
	for _, c := range cases {
		if got := pagContentX(c.left, c.width, c.content, c.align); got != c.want {
			t.Errorf("pagContentX(%d,%d,%d,%d) = %d, want %d", c.left, c.width, c.content, c.align, got, c.want)
		}
	}

	g := &Pagination{}
	WithPaginationSize(SelectSizeSm)(g)
	WithPaginationAlign(PaginationAlignEnd)(g)
	WithPaginationCompact()(g)
	if g.size != SelectSizeSm || g.align != PaginationAlignEnd || !g.compact {
		t.Fatalf("options not applied: size=%v align=%v compact=%v", g.size, g.align, g.compact)
	}
}
