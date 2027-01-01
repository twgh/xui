package ui

import (
	"strings"
	"testing"
)

func typeaheadRows(items ...SelectItem) []*selectRow {
	rows := make([]*selectRow, 0, len(items))
	for _, it := range items {
		rows = append(rows, &selectRow{kind: selectRowItem, item: it, seq: -1})
	}
	return rows
}

func TestSelectPrefixMatch(t *testing.T) {
	rows := typeaheadRows(
		SelectItem{Value: "apple", Text: "Apple"},
		SelectItem{Value: "apricot", Text: "Apricot"},
		SelectItem{Value: "banana", Text: "Banana", Disabled: true},
		SelectItem{Value: "blueberry", Text: "Blueberry"},
	)
	cases := []struct {
		name   string
		prefix string
		start  int32
		want   int32
	}{
		{"first match", "app", 0, 0},
		{"case insensitive", "AP", 0, 0},
		{"from active+1", "ap", 1, 1},
		{"wraps around", "bl", 2, 3},
		{"skips disabled", "ba", 0, -1},
		{"no match", "zz", 0, -1},
		{"empty prefix", "", 0, -1},
		{"negative start", "ban", -2, -1},
	}
	for _, c := range cases {
		if got := selectPrefixMatch(rows, c.prefix, c.start); got != c.want {
			t.Errorf("%s: got %d, want %d", c.name, got, c.want)
		}
	}
}

func TestSelectAllowRapidCycle(t *testing.T) {
	if !selectAllowRapidCycle(typeaheadRows(
		SelectItem{Text: "Apple"}, SelectItem{Text: "Banana"})) {
		t.Fatal("前两个字母都不同的列表应允许同字符连按循环")
	}
	if selectAllowRapidCycle(typeaheadRows(
		SelectItem{Text: "Apple"}, SelectItem{Text: "Llama"})) {
		t.Fatal("存在 llama 这类同首双字母条目时不能把连按当循环")
	}
	if !selectAllowRapidCycle(typeaheadRows(
		SelectItem{Text: "Llama", Disabled: true}, SelectItem{Text: "Apple"})) {
		t.Fatal("禁用条目不应阻止循环")
	}
}

func TestSelectTypeaheadChar(t *testing.T) {
	cases := []struct {
		vk   uintptr
		want byte
		ok   bool
	}{
		{'A', 'A', true},
		{'7', '7', true},
		{0x63, '3', true}, // VK_NUMPAD3
		{0x20, ' ', true},
		{0x28, 0, false}, // VK_DOWN
		{0x0D, 0, false}, // VK_RETURN
	}
	for _, c := range cases {
		got, ok := selectTypeaheadChar(c.vk)
		if got != c.want || ok != c.ok {
			t.Errorf("vk=%#x: got (%q,%v), want (%q,%v)", c.vk, got, ok, c.want, c.ok)
		}
	}
}

func visibleItems(rows []*selectRow) []string {
	var out []string
	for _, r := range rows {
		if r.kind == selectRowItem {
			out = append(out, r.item.Value)
		}
	}
	return out
}

func TestSelectModelDefaults(t *testing.T) {
	s := selectModel()
	if s.multiple || s.tags || s.search || !s.alignItem || s.align != PopoverAlignCenter {
		t.Fatalf("单选默认: %+v", s)
	}
	if s.clearOn || s.loading || s.maxCount != 0 || s.maxTagCount != 0 || s.emptyText != selectEmptyText || !s.defaultActiveFirst {
		t.Fatalf("默认开关不对: %+v", s)
	}
	s = selectModel(WithSelectMultiple())
	if !s.multiple || !s.search || s.alignItem || s.align != PopoverAlignStart || s.side != PopoverSideBottom {
		t.Fatalf("多选默认: multiple=%v search=%v alignItem=%v align=%v", s.multiple, s.search, s.alignItem, s.align)
	}
	s = selectModel(WithSelectMultiple(), WithSelectSearch(false))
	if s.search {
		t.Fatal("显式关闭搜索应生效")
	}
	s = selectModel(WithSelectTags())
	if !s.multiple || !s.tags || !s.search {
		t.Fatalf("标签隐含多选且默认搜索: %+v", s)
	}
	s = selectModel(WithSelectSearch())
	if !s.search || s.alignItem || s.align != PopoverAlignStart {
		t.Fatal("单选开启搜索默认改为下方起始对齐(触发区可见)")
	}
	s = selectModel(WithSelectSearch(), WithSelectAlignItem(true))
	if !s.alignItem {
		t.Fatal("显式设置 AlignItem(true) 应生效")
	}
	s = selectModel(WithSelectClear())
	if !s.clearOn {
		t.Fatal("WithSelectClear() 应开启清除")
	}
	s = selectModel(WithSelectClear(false))
	if s.clearOn {
		t.Fatal("WithSelectClear(false) 应关闭清除")
	}
	s = selectModel(WithSelectLoading())
	if !s.loading {
		t.Fatal("WithSelectLoading() 应开启加载")
	}
	s = selectModel(WithSelectMaxCount(-3), WithSelectMaxTagCount(-1))
	if s.maxCount != 0 || s.maxTagCount != 0 {
		t.Fatal("负值应归一为 0")
	}
}

func TestSelectVisibleRowsFilter(t *testing.T) {
	groups := []SelectGroup{
		{Label: "Fruits", Items: []SelectItem{
			{Value: "apple", Text: "Apple"},
			{Value: "apricot", Text: "Apricot", Disabled: true},
			{Value: "banana", Text: "Banana"},
		}},
		{Label: "Veg", Items: []SelectItem{
			{Value: "carrot", Text: "Carrot"},
		}},
	}
	s := selectModel(WithSelectGroups(groups))
	rows := s.visibleRows()
	if got := visibleItems(rows); len(got) != 4 || got[0] != "apple" || got[3] != "carrot" {
		t.Fatalf("未过滤条目: %v", got)
	}
	hasSep := false
	for _, r := range rows {
		if r.kind == selectRowSep {
			hasSep = true
		}
	}
	if !hasSep {
		t.Fatal("多组之间应有分隔线")
	}

	s.searchQuery = "AP"
	rows = s.visibleRows()
	if got := visibleItems(rows); len(got) != 2 || got[0] != "apple" || got[1] != "apricot" {
		t.Fatalf("大小写不敏感过滤: %v", got)
	}
	for _, r := range rows {
		if r.kind == selectRowLabel && r.item.Text != "Fruits" {
			t.Fatalf("只应保留命中组标签, 得到 %q", r.item.Text)
		}
		if r.kind == selectRowSep {
			t.Fatal("只剩一组时不应有分隔线")
		}
	}

	s.searchQuery = "car"
	rows = s.visibleRows()
	if got := visibleItems(rows); len(got) != 1 || got[0] != "carrot" {
		t.Fatalf("单组过滤: %v", got)
	}

	s.searchQuery = "zzz"
	rows = s.visibleRows()
	if len(rows) != 1 || rows[0].kind != selectRowEmpty || rows[0].item.Text != selectEmptyText {
		t.Fatalf("无匹配应显示空态行: %+v", rows)
	}

	// optionFilterProp 只按 value
	s2 := selectModel(WithSelectItems([]SelectItem{{Value: "x1", Text: "Apple"}}), WithSelectOptionFilterProp("value"))
	s2.searchQuery = "app"
	if rows := s2.visibleRows(); len(rows) != 1 || rows[0].kind != selectRowEmpty {
		t.Fatalf("按 value 过滤不应命中 label: %+v", visibleItems(rows))
	}
	s3 := selectModel(WithSelectItems([]SelectItem{{Value: "x1", Text: "Apple"}}))
	s3.searchQuery = "app"
	if got := visibleItems(s3.visibleRows()); len(got) != 1 || got[0] != "x1" {
		t.Fatalf("默认应同时匹配 label: %v", got)
	}

	// 自定义 filter
	s4 := selectModel(WithSelectItems([]SelectItem{
		{Value: "1", Text: "One"}, {Value: "2", Text: "Two"},
	}), WithSelectFilter(func(input string, it SelectItem) bool {
		return it.Value == "2"
	}))
	s4.searchQuery = "o"
	if got := visibleItems(s4.visibleRows()); len(got) != 1 || got[0] != "2" {
		t.Fatalf("自定义过滤: %v", got)
	}

	// 关闭内置过滤
	s5 := selectModel(WithSelectItems([]SelectItem{{Value: "a", Text: "A"}, {Value: "b", Text: "B"}}), WithSelectFilterOff())
	s5.searchQuery = "zzz"
	if got := visibleItems(s5.visibleRows()); len(got) != 2 {
		t.Fatalf("filterOff 应保留全部条目: %v", got)
	}

	// filterSort 降序
	s6 := selectModel(WithSelectItems([]SelectItem{
		{Value: "a", Text: "Alpha"}, {Value: "b", Text: "Beta"}, {Value: "c", Text: "Gamma"},
	}), WithSelectFilterSort(func(a, b SelectItem, search string) int {
		return int(b.Value[0]) - int(a.Value[0])
	}))
	s6.searchQuery = "a"
	if got := visibleItems(s6.visibleRows()); len(got) != 3 || got[0] != "c" || got[1] != "b" || got[2] != "a" {
		t.Fatalf("过滤排序: %v", got)
	}
}

func TestSelectTagsCreateRow(t *testing.T) {
	s := selectModel(WithSelectTags(), WithSelectItems([]SelectItem{
		{Value: "apple", Text: "Apple"}, {Value: "banana", Text: "Banana"},
	}))
	s.searchQuery = "grape"
	rows := s.visibleRows()
	last := rows[len(rows)-1]
	if last.kind != selectRowItem || !last.create || last.item.Value != "grape" || last.item.Text != "grape" {
		t.Fatalf("未匹配文本应追加新建行: %+v", last)
	}
	s.searchQuery = "APPLE"
	rows = s.visibleRows()
	for _, r := range rows {
		if r.create {
			t.Fatalf("已有同值(忽略大小写)不应新建: %+v", r)
		}
	}
	s.searchQuery = "app"
	rows = s.visibleRows()
	foundCreate := false
	for _, r := range rows {
		if r.create && r.item.Value == "app" {
			foundCreate = true
		}
	}
	if !foundCreate {
		t.Fatal("部分匹配但无完全同值时应保留新建行")
	}
	s.searchQuery = ""
	for _, r := range s.visibleRows() {
		if r.create {
			t.Fatal("空搜索词不应有新建行")
		}
	}
}

func TestSelectValuesAndTags(t *testing.T) {
	items := []SelectItem{
		{Value: "a", Text: "Alpha"},
		{Value: "b", Text: "Beta"},
		{Value: "c", Text: "Gamma"},
	}
	s := selectModel(WithSelectMultiple(), WithSelectItems(items), WithSelectValues("b", "a", "b", "zz", ""))
	if got := s.Values(); len(got) != 2 || got[0] != "b" || got[1] != "a" {
		t.Fatalf("多选值应去重且丢弃未知(保留顺序): %v", got)
	}
	if s.Value() != "b" {
		t.Fatalf("多选 Value 应返回首个: %q", s.Value())
	}
	if s.FieldValue() != "b,a" {
		t.Fatalf("FieldValue: %q", s.FieldValue())
	}
	if its := s.SelectedItems(); len(its) != 2 || its[0].Text != "Beta" || its[1].Text != "Alpha" {
		t.Fatalf("SelectedItems 应按选择顺序: %+v", its)
	}
	if it, ok := s.Selected(); !ok || it.Value != "b" {
		t.Fatalf("Selected 多选返回首个: %+v %v", it, ok)
	}
	s.SetValue("c")
	if got := s.Values(); len(got) != 1 || got[0] != "c" {
		t.Fatalf("多选 SetValue 等价单选一个: %v", got)
	}
	s.SetValues("a", "b")
	if got := s.Values(); len(got) != 2 || got[0] != "a" || got[1] != "b" {
		t.Fatalf("SetValues: %v", got)
	}

	// 标签模式: 未知值保留为自定义标签
	ts := selectModel(WithSelectTags(), WithSelectItems(items), WithSelectValues("a", "new", "a"))
	if got := ts.Values(); len(got) != 2 || got[0] != "a" || got[1] != "new" {
		t.Fatalf("标签值: %v", got)
	}
	if it, ok := ts.itemByValue("new"); !ok || it.Text != "new" {
		t.Fatalf("未知值应成为自定义标签: %+v %v", it, ok)
	}
	ts.SetValues("x", "y")
	if got := ts.Values(); len(got) != 2 || got[0] != "x" || got[1] != "y" {
		t.Fatalf("SetValues 标签自定义: %v", got)
	}
	ts.SetGroups([]SelectGroup{{Items: items}})
	if len(ts.customs) != 0 {
		t.Fatalf("SetGroups 应清空自定义标签: %+v", ts.customs)
	}
	if got := ts.Values(); len(got) != 0 {
		t.Fatalf("SetGroups 后不存在的值应被丢弃: %v", got)
	}

	// 单选兼容
	ss := selectModel(WithSelectItems(items), WithSelectValue("b"))
	if ss.Value() != "b" {
		t.Fatalf("单选初始值: %q", ss.Value())
	}
	ss.SetValues("c", "a")
	if ss.Value() != "c" {
		t.Fatalf("单选 SetValues 取首个: %q", ss.Value())
	}
	ss.SetValue("zzz")
	if ss.Value() != "" {
		t.Fatalf("单选未知值应清空: %q", ss.Value())
	}
}

func TestSelectSplitTokensAndTokenize(t *testing.T) {
	toks := selectSplitTokens(" 露西 , 杰克 ;;  tom ", []string{",", ";"})
	if len(toks) != 3 || toks[0] != "露西" || toks[1] != "杰克" || toks[2] != "tom" {
		t.Fatalf("分词结果: %v", toks)
	}
	items := []SelectItem{{Value: "alice", Text: "Alice"}}
	s := selectModel(WithSelectTags(), WithSelectItems(items), WithSelectTokenSeparators(","))
	var sel []string
	var changes int
	s.OnSelect(func(it SelectItem) { sel = append(sel, it.Value) })
	s.OnChangeItems(func(items []SelectItem) { changes++ })
	if !s.maybeTokenize("bob, alice, bob") {
		t.Fatal("含分隔符应触发分词")
	}
	if got := s.Values(); len(got) != 2 || got[0] != "bob" || got[1] != "alice" {
		t.Fatalf("分词选中: %v", got)
	}
	if len(sel) != 2 || sel[0] != "bob" || sel[1] != "alice" || changes != 1 {
		t.Fatalf("分词回调: sel=%v changes=%d", sel, changes)
	}
	if s.maybeTokenize("没有分隔符") {
		t.Fatal("没有分隔符不应分词")
	}
	// 自定义 tokenizer
	s2 := selectModel(WithSelectTags(), WithSelectItems(items), WithSelectTokenize(func(input string) []string {
		return strings.Split(input, "|")
	}))
	if !s2.maybeTokenize("x|y") {
		t.Fatal("自定义分词应触发")
	}
	if got := s2.Values(); len(got) != 2 || got[0] != "x" || got[1] != "y" {
		t.Fatalf("自定义分词: %v", got)
	}
	if s2.maybeTokenize("plain") {
		t.Fatal("自定义分词未拆开时应按普通搜索处理")
	}
	// 多选(非标签)未知词不创建
	s3 := selectModel(WithSelectMultiple(), WithSelectItems(items), WithSelectTokenSeparators(","), WithSelectValues("alice"))
	if !s3.maybeTokenize("alice,zed") {
		t.Fatal("多选分词应触发")
	}
	if got := s3.Values(); len(got) != 1 || got[0] != "alice" {
		t.Fatalf("多选未知 token 不创建且已选 token 不重复: %v", got)
	}
}

func TestSelectBuiltQueryAndCustomRows(t *testing.T) {
	s := selectModel(WithSelectTags(),
		WithSelectItems([]SelectItem{{Value: "vue", Text: "Vue"}, {Value: "react", Text: "React"}}),
		WithSelectValues("dsa"))
	s.prepareRows()
	if s.builtQuery != "" {
		t.Fatalf("builtQuery 应记录当前查询: %q", s.builtQuery)
	}
	if got := visibleItems(s.flat); len(got) != 3 || got[0] != "vue" || got[1] != "react" || got[2] != "dsa" {
		t.Fatalf("自定义标签应进入可见行: %v", got)
	}
	s.searchQuery = "dsa"
	s.prepareRows()
	if s.builtQuery != "dsa" {
		t.Fatalf("builtQuery 查询更新: %q", s.builtQuery)
	}
	if got := visibleItems(s.flat); len(got) != 1 || got[0] != "dsa" {
		t.Fatalf("查询过滤应只剩自定义标签: %v", got)
	}
	s.searchQuery = ""
	s.prepareRows()
	if len(s.flat) != 4 || s.flat[2].kind != selectRowSep {
		t.Fatalf("清空查询应恢复全量行(含分隔线): %+v", s.flat)
	}
}
