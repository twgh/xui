package ui

import (
	"testing"

	"github.com/twgh/xcgui/xc"
)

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

// TestTabsFitLayout 固定按内容宽排列的几何: 标签宽 = 内容宽、簇贴左、间距 24、总宽随内容收缩.
func TestTabsFitLayout(t *testing.T) {
	rects, _, has, h, total := tabsFitLayout([]int32{28, 28}, tabsFitGap, tabsPad, false)
	if has || len(rects) != 2 || h != tabsH {
		t.Fatalf("fit 布局 = len %d hasAdd %v h %d", len(rects), has, h)
	}
	// pad 3 + 28 + gap 24 + 28 + pad 3 = 86
	if total != 86 || rects[0].x != tabsPad || rects[0].w != 28 ||
		rects[1].x != tabsPad+28+tabsFitGap || rects[1].w != 28 {
		t.Fatalf("fit 布局 = total %d rects %+v", total, rects)
	}
	// + 钮跟在标签簇之后: 3 + 28 + 24 + 28 + tabsAddGap + 24 + 3
	rects2, add2, has2, _, total2 := tabsFitLayout([]int32{28, 28}, tabsFitGap, tabsPad, true)
	if !has2 || len(rects2) != 2 || add2.w != tabsAddSize || total2 != 3+28+24+28+tabsAddGap+tabsAddSize+3 {
		t.Fatalf("fit + 钮布局 = total %d add %+v", total2, add2)
	}
	if add2.x != rects2[1].x+rects2[1].w+tabsAddGap {
		t.Fatalf("+ 钮 x = %d, want %d", add2.x, rects2[1].x+rects2[1].w+tabsAddGap)
	}
	// 空列表仍保留最小宽度 = tabsH
	_, _, _, _, total3 := tabsFitLayout(nil, tabsFitGap, tabsPad, false)
	if total3 != tabsH {
		t.Fatalf("空 fit 总宽 = %d, want %d", total3, tabsH)
	}
	// 单项宽小于 1 时钳到 1, 不产生零宽按钮
	r4, _, _, _, _ := tabsFitLayout([]int32{0, -5}, tabsFitGap, tabsPad, false)
	if r4[0].w != 1 || r4[1].w != 1 {
		t.Fatalf("非法宽度未钳制: %+v", r4)
	}
}

// TestTabsLayoutAddable 固定 + 钮的几何排布: 横向贴右缘等分剩余宽 / 纵向占末行 / 换行末行有空位就放, 否则另起一行.
func TestTabsLayoutAddable(t *testing.T) {
	// 横向 240 宽, 3 标签 + 新增钮: 标签均分 206 => 68 宽, + 贴右缘 24×24 垂直居中
	rects, add, has, h := tabsLayout(240, 3, 0, false, false, true)
	if !has || h != tabsH || len(rects) != 3 {
		t.Fatalf("横向布局 = len %d hasAdd %v h %d", len(rects), has, h)
	}
	if rects[0].w != 68 || rects[1].x != 3+68 || rects[2].x != 3+2*68 {
		t.Fatalf("横向标签矩形 = %+v", rects)
	}
	if add.x != 240-tabsPad-tabsAddSize || add.y != (tabsH-tabsAddSize)/2 || add.w != tabsAddSize || add.h != tabsAddSize {
		t.Fatalf("横向 + 钮矩形 = %+v", add)
	}

	// 纵向: 2 标签 + 新增钮 => 3 行, + 在第三行左对齐
	rects2, add2, has2, h2 := tabsLayout(112, 2, 0, true, false, true)
	if !has2 || len(rects2) != 2 || h2 != 3*tabsVTabH+tabsPad*2 {
		t.Fatalf("纵向布局 = len %d hasAdd %v h %d", len(rects2), has2, h2)
	}
	if add2.x != tabsPad || add2.y != tabsPad+2*tabsVTabH || add2.w != tabsAddSize {
		t.Fatalf("纵向 + 钮矩形 = %+v", add2)
	}

	// 换行: 3 标签铺满首行(3×78) => + 另起一行, 总高 2 行
	rects3, add3, has3, h3 := tabsLayout(240, 3, 0, false, true, true)
	if !has3 || len(rects3) != 3 || h3 != 2*tabsH+tabsRowGap {
		t.Fatalf("换行满行布局 = len %d hasAdd %v h %d", len(rects3), has3, h3)
	}
	if add3.x != tabsPad || add3.y != tabsPad+(tabsH+tabsRowGap)+(tabsH-tabsAddSize)/2 {
		t.Fatalf("换行满行 + 钮矩形 = %+v", add3)
	}

	// 换行: 5 标签分 2 行(3+2), 末行有 1 格空位 => + 放末行空位, 总高不增加
	_, add4, has4, h4 := tabsLayout(240, 5, 0, false, true, true)
	if !has4 || h4 != 2*tabsH+tabsRowGap {
		t.Fatalf("换行空位布局 = hasAdd %v h %d", has4, h4)
	}
	if add4.x != 3+2*78+tabsAddGap || add4.y != tabsPad+(tabsH+tabsRowGap)+(tabsH-tabsAddSize)/2 {
		t.Fatalf("换行空位 + 钮矩形 = %+v", add4)
	}
}

// TestTabsCloseGeometryAndOverride 固定关闭钮命中区与单项 Closable 覆盖组级开关的语义.
func TestTabsCloseGeometryAndOverride(t *testing.T) {
	rc := tabsCloseRect(xc.RECT{Left: 0, Top: 0, Right: 100, Bottom: 26})
	if rc.Left != 77 || rc.Top != 3 || rc.Right != 97 || rc.Bottom != 23 {
		t.Fatalf("tabsCloseRect = %+v", rc)
	}
	on, off := true, false
	tb := &Tabs{
		items:    []TabsItem{{Closable: &off}, {Closable: &on}, {}},
		closable: true,
	}
	if tb.itemClosable(0) || !tb.itemClosable(1) || !tb.itemClosable(2) {
		t.Fatalf("组开时覆盖 = %v/%v/%v", tb.itemClosable(0), tb.itemClosable(1), tb.itemClosable(2))
	}
	tb.closable = false
	if tb.itemClosable(0) || !tb.itemClosable(1) || tb.itemClosable(2) {
		t.Fatalf("组关时覆盖 = %v/%v/%v", tb.itemClosable(0), tb.itemClosable(1), tb.itemClosable(2))
	}
	if tb.itemClosable(-1) || tb.itemClosable(3) {
		t.Fatal("越界下标不应可关闭")
	}
}

// TestTabsDynamicItems 固定动态增删 / 替换的选中回退、值同步与通知语义(脱离真实元素的纯模型测试).
func TestTabsDynamicItems(t *testing.T) {
	tb := &Tabs{items: []TabsItem{{Text: "A"}, {Text: "B"}}, values: []string{"a", "b"}, active: 0, focus: 0}
	var changes []int32
	var values []string
	tb.OnChange(func(i int32) { changes = append(changes, i) })
	tb.OnValueChange(func(v string) { values = append(values, v) })

	// AddTab 不改变选中, values 同步追加(未传 value 补空串)
	if idx := tb.AddTab(TabsItem{Text: "C"}, "c"); idx != 2 || len(tb.items) != 3 || tb.values[2] != "c" || tb.active != 0 {
		t.Fatalf("AddTab C: idx %d items %d values %v active %d", idx, len(tb.items), tb.values, tb.active)
	}
	if idx := tb.AddTab(TabsItem{Text: "D"}); idx != 3 || tb.values[3] != "" || len(changes) != 0 {
		t.Fatalf("AddTab D: idx %d values %v changes %v", idx, tb.values, changes)
	}

	// 移除选中项之后的标签: 选中不变, 不通知
	tb.RemoveTab(2)
	if len(tb.items) != 3 || tb.items[2].Text != "D" || tb.values[2] != "" || tb.active != 0 || len(changes) != 0 {
		t.Fatalf("移除非选中项: items %+v values %v active %d changes %v", tb.items, tb.values, tb.active, changes)
	}

	// 选中 B(下标 1)后移除排在前面的 A: 仍选中 B, 下标前移为 0, 通知新下标 / 同值
	tb.active = 1
	tb.focus = 1
	changes, values = nil, nil
	tb.RemoveTab(0)
	if len(tb.items) != 2 || tb.items[0].Text != "B" || tb.ActiveValue() != "b" || tb.active != 0 {
		t.Fatalf("移除前面项: items %+v active %d value %q", tb.items, tb.active, tb.ActiveValue())
	}
	if len(changes) != 1 || changes[0] != 0 || len(values) != 1 || values[0] != "b" {
		t.Fatalf("移除前面项通知: changes %v values %v", changes, values)
	}

	// 关闭当前末尾项: 回退左侧相邻项
	tb.active = 1
	tb.focus = 1
	changes, values = nil, nil
	tb.RemoveTab(1)
	if len(tb.items) != 1 || tb.items[0].Text != "B" || tb.active != 0 || tb.ActiveValue() != "b" {
		t.Fatalf("关闭末尾当前项: items %+v active %d value %q", tb.items, tb.active, tb.ActiveValue())
	}
	if len(changes) != 1 || changes[0] != 0 || len(values) != 1 || values[0] != "b" {
		t.Fatalf("关闭末尾当前项通知: changes %v values %v", changes, values)
	}

	// 关空: active = -1, 值回调空串
	changes, values = nil, nil
	tb.RemoveTab(0)
	if len(tb.items) != 0 || len(tb.values) != 0 || tb.active != -1 || tb.focus != -1 || tb.ActiveValue() != "" {
		t.Fatalf("关空: items %v values %v active %d focus %d", tb.items, tb.values, tb.active, tb.focus)
	}
	if len(changes) != 1 || changes[0] != -1 || len(values) != 1 || values[0] != "" {
		t.Fatalf("关空通知: changes %v values %v", changes, values)
	}

	// + 钮回调触发
	called := false
	tb.OnTabAdd(func() { called = true })
	tb.fireAdd()
	if !called {
		t.Fatal("OnTabAdd 应被 fireAdd 触发")
	}

	// SetItems: 越界夹到最后一个 / 值截断与补齐 / 选中变化才通知
	tb2 := &Tabs{items: []TabsItem{{Text: "A"}, {Text: "B"}}, values: []string{"a", "b"}, active: 1, focus: 1}
	var got []int32
	tb2.OnChange(func(i int32) { got = append(got, i) })
	tb2.SetItems([]TabsItem{{Text: "X"}})
	if len(tb2.items) != 1 || tb2.active != 0 || len(tb2.values) != 1 || tb2.values[0] != "a" || len(got) != 1 || got[0] != 0 {
		t.Fatalf("SetItems 缩短: items %d active %d values %v got %v", len(tb2.items), tb2.active, tb2.values, got)
	}
	tb2.SetItems([]TabsItem{{Text: "X"}, {Text: "Y"}, {Text: "Z"}})
	if len(tb2.items) != 3 || tb2.active != 0 || len(tb2.values) != 3 || tb2.values[2] != "" || len(got) != 1 {
		t.Fatalf("SetItems 扩展: items %d active %d values %v got %v", len(tb2.items), tb2.active, tb2.values, got)
	}
}

// TestTabsCloseCallback 固定关闭回调可否决 / 程序化 RemoveTab 不经过回调.
func TestTabsCloseCallback(t *testing.T) {
	tb := &Tabs{items: []TabsItem{{Text: "A"}, {Text: "B"}, {Text: "C"}}, values: []string{"a", "b", "c"}, active: 1, focus: 1}
	var changes []int32
	var values []string
	tb.OnChange(func(i int32) { changes = append(changes, i) })
	tb.OnValueChange(func(v string) { values = append(values, v) })

	// 否决不关
	tb.OnTabClose(func(i int32) bool { return i != 1 })
	tb.requestClose(1)
	if len(tb.items) != 3 || tb.active != 1 || len(changes) != 0 {
		t.Fatalf("否决后状态: items %d active %d changes %v", len(tb.items), tb.active, changes)
	}

	// 允许关闭当前项: 右邻顶到下标 1 并被选中
	tb.OnTabClose(func(int32) bool { return true })
	tb.requestClose(1)
	if len(tb.items) != 2 || tb.items[1].Text != "C" || tb.active != 1 || tb.ActiveValue() != "c" {
		t.Fatalf("关闭当前项: items %+v active %d value %q", tb.items, tb.active, tb.ActiveValue())
	}
	if len(changes) != 1 || changes[0] != 1 || len(values) != 1 || values[0] != "c" {
		t.Fatalf("关闭当前项通知: changes %v values %v", changes, values)
	}

	// 程序化 RemoveTab 不走 OnTabClose
	vetoed := false
	tb.OnTabClose(func(int32) bool { vetoed = true; return false })
	tb.RemoveTab(0)
	if len(tb.items) != 1 || vetoed || tb.active != 0 || tb.ActiveValue() != "c" {
		t.Fatalf("程序化移除: items %d vetoed %v active %d value %q", len(tb.items), vetoed, tb.active, tb.ActiveValue())
	}
}

// TestTabsPanelShift 固定移除标签后面板绑定的前移与移除项返回.
func TestTabsPanelShift(t *testing.T) {
	panels := map[int32]int{0: 10, 1: 11, 2: 12}
	out, removed := tabsRemovePanel(panels, 1)
	if removed != 11 {
		t.Fatalf("removed = %d, want 11", removed)
	}
	if len(out) != 2 || out[0] != 10 || out[1] != 12 {
		t.Fatalf("shifted = %v, want map[0:10 1:12]", out)
	}
	if _, ok := out[2]; ok {
		t.Fatal("下标 2 不应残留")
	}
	if out2, r2 := tabsRemovePanel(nil, 0); len(out2) != 0 || r2 != 0 {
		t.Fatalf("空映射 = %v/%d", out2, r2)
	}
}
