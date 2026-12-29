package ui

import "testing"

func TestTabsWrapGrid(t *testing.T) {
	cases := []struct {
		name               string
		inner, n, gap      int32
		rows, perRow, tabW int32
	}{
		{"13 tabs at 882 (min window)", 882, 13, 0, 2, 7, 126},
		{"13 tabs at 1122 (default window)", 1122, 13, 0, 1, 13, 86},
		{"7 tabs fit one row", 882, 7, 0, 1, 7, 126},
		{"exactly 3 x min width", 216, 3, 0, 1, 3, 72},
		{"narrower than one min tab", 100, 13, 0, 13, 1, 100},
		{"empty", 0, 13, 0, 0, 0, 0},
		{"no labels", 882, 0, 0, 0, 0, 0},
		// line 变体 gap-1: 每行标签之间留 4, 等分宽度要扣掉
		{"gap 4, 7 tabs one row", 882, 7, 4, 1, 7, 122},
	}
	for _, c := range cases {
		rows, perRow, tabW := tabsWrapGrid(c.inner, c.n, c.gap)
		if rows != c.rows || perRow != c.perRow || tabW != c.tabW {
			t.Errorf("%s: got rows=%d perRow=%d tabW=%d, want %d/%d/%d",
				c.name, rows, perRow, tabW, c.rows, c.perRow, c.tabW)
		}
	}
}

// TestTabsSeek 固定键盘导航的两条语义: 跳过禁用标签、到端点不循环。
func TestTabsSeek(t *testing.T) {
	// 3 号禁用: 0 1 2 [3] 4
	enabled := func(i int32) bool { return i != 3 }

	cases := []struct {
		name string
		from int32
		step int32
		want int32
	}{
		{"right skips disabled", 3, 1, 4},
		{"left skips disabled", 3, -1, 2},
		{"right at end stays (no loop)", 5, 1, -1},
		{"left at start stays (no loop)", -1, -1, -1},
		{"home from middle", 0, 1, 0},
		{"end from middle", 4, -1, 4},
	}
	for _, c := range cases {
		if got := tabsSeek(5, c.from, c.step, enabled); got != c.want {
			t.Errorf("%s: got %d, want %d", c.name, got, c.want)
		}
	}
	if got := tabsSeek(0, 0, 1, enabled); got != -1 {
		t.Errorf("empty: got %d, want -1", got)
	}
	if got := tabsSeek(5, 0, 0, enabled); got != -1 {
		t.Errorf("zero step: got %d, want -1", got)
	}
}

// TestTabsVetoAndNoSelection 固定 TB1 / TB2 的语义: 否决不落地、-1 = 无选中。
func TestTabsVetoAndNoSelection(t *testing.T) {
	tb := &Tabs{items: []TabsItem{{}, {}}, values: []string{"a", "b"}}
	if !tb.allowChange(1) {
		t.Fatal("没有 OnValueChangeVeto 时一律放行")
	}
	tb.OnValueChangeVeto(func(v string) bool { return v == "a" })
	if !tb.allowChange(0) {
		t.Fatal("a 应放行")
	}
	if tb.allowChange(1) {
		t.Fatal("b 应被否决")
	}

	WithTabsActive(-1)(tb)
	if tb.active != -1 {
		t.Fatalf("WithTabsActive(-1) 得到 %d, want -1", tb.active)
	}
	if got := tb.ActiveValue(); got != "" {
		t.Fatalf("无选中时 ActiveValue = %q, want 空串", got)
	}
}

// TestTabsOnTabClick 固定点击回调语义: 每次点击可用标签都回调(含重复点当前项),
// 禁用 / 越界不回调, nil 安全.
func TestTabsOnTabClick(t *testing.T) {
	tb := &Tabs{items: []TabsItem{{}, {Disabled: true}, {}}, active: 0}
	var got []int32
	if tb.OnTabClick(func(i int32) { got = append(got, i) }) != tb {
		t.Fatal("OnTabClick 应返回自身")
	}
	// 当前项(0)连续点两次 + 另一项(2)都回调: 不因"选中值没变"而早退
	for _, idx := range []int32{0, 0, 2} {
		if !tb.handleTabClick(idx) {
			t.Fatalf("可用标签 %d 应允许点击", idx)
		}
	}
	if len(got) != 3 || got[0] != 0 || got[1] != 0 || got[2] != 2 {
		t.Fatalf("OnTabClick 回调序列 = %v, want [0 0 2]", got)
	}
	if tb.handleTabClick(1) {
		t.Fatal("禁用标签不应允许点击")
	}
	if tb.handleTabClick(-1) || tb.handleTabClick(3) {
		t.Fatal("越界下标不应允许点击")
	}
	if len(got) != 3 {
		t.Fatalf("禁用 / 越界不应回调, got %v", got)
	}
	tb.OnTabClick(nil)
	if !tb.handleTabClick(0) {
		t.Fatal("清空回调后点击仍可用")
	}
	var nilTabs *Tabs
	if nilTabs.OnTabClick(func(int32) {}) != nil || nilTabs.handleTabClick(0) {
		t.Fatal("nil Tabs 应安全")
	}
}
