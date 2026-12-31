package ui

import (
	"strings"
	"testing"
)

func mentionsTestItems() []MentionsItem {
	return []MentionsItem{
		{Value: "alice", Label: "Alice"},
		{Value: "alan", Label: "Alan", Disabled: true},
		{Value: "bob", Label: "Bob"},
		{Value: "charlie", Label: "Charlie", Disabled: true},
		{Value: "dave", Label: "Dave"},
	}
}

func TestMentionsFindMeasureAndResolve(t *testing.T) {
	// 单前缀: 取光标前最后一个
	if loc, p := mentionsFindMeasure("hello @al", []string{"@"}); loc != 6 || p != "@" {
		t.Fatalf("find = (%d,%q), want (6,@)", loc, p)
	}
	// 多前缀: 取 rune 位置最大的
	if loc, p := mentionsFindMeasure("x #tag @al", []string{"@", "#"}); loc != 7 || p != "@" {
		t.Fatalf("multi find = (%d,%q), want (7,@)", loc, p)
	}
	if loc, p := mentionsFindMeasure("@a #b", []string{"@", "#"}); loc != 3 || p != "#" {
		t.Fatalf("multi find = (%d,%q), want (3,#)", loc, p)
	}
	// 多字符前缀 + 中文 rune 下标
	if loc, p := mentionsFindMeasure("你好::用户", []string{"::"}); loc != 2 || p != "::" {
		t.Fatalf("unicode find = (%d,%q), want (2,::)", loc, p)
	}
	if loc, p := mentionsFindMeasure("plain text", []string{"@", "#"}); loc != -1 || p != "" {
		t.Fatalf("none find = (%d,%q), want (-1,\"\")", loc, p)
	}

	// 默认校验: 搜索词含 split(空格) 失效; split 空串恒有效
	loc, p, s, ok := mentionsResolveMeasure("@al", []string{"@"}, false, -1, "", " ", nil)
	if !ok || loc != 0 || p != "@" || s != "al" {
		t.Fatalf("resolve = (%d,%q,%q,%v), want (0,@,al,true)", loc, p, s, ok)
	}
	if _, _, _, ok := mentionsResolveMeasure("@al ice", []string{"@"}, false, -1, "", " ", nil); ok {
		t.Fatal("搜索词含空格应失效")
	}
	if _, _, s, ok := mentionsResolveMeasure("@al ice", []string{"@"}, false, -1, "", "", nil); !ok || s != "al ice" {
		t.Fatalf("split 空串应恒有效, got (%q,%v)", s, ok)
	}
	// 自定义校验: 入参是搜索词与 split; 返回 false 关闭
	var gotSearch, gotSplit string
	validate := func(search, split string) bool {
		gotSearch, gotSplit = search, split
		return strings.HasPrefix(search, "a")
	}
	if _, _, _, ok := mentionsResolveMeasure("@bo", []string{"@"}, false, -1, "", " ", validate); ok {
		t.Fatal("自定义校验返回 false 应失效")
	}
	if gotSearch != "bo" || gotSplit != " " {
		t.Fatalf("validate args = (%q,%q), want (bo, )", gotSearch, gotSplit)
	}
	if _, _, _, ok := mentionsResolveMeasure("@al", []string{"@"}, false, -1, "", " ", validate); !ok {
		t.Fatal("自定义校验返回 true 应有效")
	}

	// 邮箱场景: 已有测量中第二个 @ 属于搜索内容
	if loc, p, s, ok := mentionsResolveMeasure("@foo@", []string{"@"}, true, 0, "@", " ", nil); !ok || loc != 0 || p != "@" || s != "foo@" {
		t.Fatalf("email resolve = (%d,%q,%q,%v), want (0,@,foo@,true)", loc, p, s, ok)
	}
	// 中间有空格 → 另起测量(新 @ 为空搜索)
	if loc, _, s, ok := mentionsResolveMeasure("@foo @", []string{"@"}, true, 0, "@", " ", nil); !ok || loc != 5 || s != "" {
		t.Fatalf("space resolve = (%d,%q,%v), want (5,\"\",true)", loc, s, ok)
	}
	// 中间已含其它前缀 → 不延续旧测量
	if loc, _, s, ok := mentionsResolveMeasure("@a#b@", []string{"@", "#"}, true, 0, "@", " ", nil); !ok || loc != 4 || s != "" {
		t.Fatalf("other prefix resolve = (%d,%q,%v), want (4,\"\",true)", loc, s, ok)
	}
	// 换行后的前缀按 rune 下标
	if loc, _, s, ok := mentionsResolveMeasure("line1\n@al", []string{"@"}, false, -1, "", " ", nil); !ok || loc != 6 || s != "al" {
		t.Fatalf("multiline resolve = (%d,%q,%v), want (6,al,true)", loc, s, ok)
	}
}

func TestMentionsFilter(t *testing.T) {
	items := mentionsTestItems()
	m := &Mentions{prefixes: []string{"@"}, split: " "}
	// 默认: 按 Value 不区分大小写包含; Label 不参与匹配; 禁用条目仍参与过滤
	if !m.matchItem(MentionsItem{Value: "alice", Label: "Alice"}, "ALI") {
		t.Fatal("默认过滤应大小写不敏感包含 Value")
	}
	if m.matchItem(MentionsItem{Value: "bob", Label: "Alice"}, "ali") {
		t.Fatal("默认过滤不应匹配 Label")
	}
	if !m.matchItem(MentionsItem{Value: "bob"}, "") {
		t.Fatal("空搜索词应匹配全部")
	}
	if !m.matchItem(MentionsItem{Value: "alan", Disabled: true}, "al") {
		t.Fatal("禁用条目仍应参与过滤(只是不可选)")
	}

	// 自定义过滤
	m.filter = func(input string, it MentionsItem) bool {
		return strings.HasPrefix(strings.ToLower(it.Label), strings.ToLower(input))
	}
	if !m.matchItem(MentionsItem{Value: "x", Label: "Alpha"}, "al") {
		t.Fatal("自定义过滤应生效")
	}
	if m.matchItem(MentionsItem{Value: "alice", Label: "Beta"}, "al") {
		t.Fatal("自定义过滤返回 false 应不匹配")
	}

	// 关闭过滤: 全部显示
	m.filterOff = true
	for _, it := range items {
		if !m.matchItem(it, "zzz") {
			t.Fatal("关闭过滤应显示全部")
		}
	}
}

func TestMentionsReplace(t *testing.T) {
	cases := []struct {
		name     string
		text     string
		caret    int
		loc      int
		prefix   string
		value    string
		split    string
		wantText string
		wantPos  int
	}{
		{"开头 @", "@al", 3, 0, "@", "alice", " ", "@alice ", 7},
		{"前面有空格", "hi @al", 6, 3, "@", "alice", " ", "hi @alice ", 10},
		{"后面有文本(去前导空格)", "hi @al there", 6, 3, "@", "alice", " ", "hi @alice there", 10},
		{"前面无空格补分隔符", "foo@al", 6, 3, "@", "alice", " ", "foo @alice ", 11},
		{"关闭分隔符", "@al", 3, 0, "@", "alice", "", "@alice", 6},
		{"光标后重复值后缀裁剪", "@alice", 3, 0, "@", "alice", " ", "@alice ", 7},
		{"光标后重复值大小写不敏感", "@aLIceX", 3, 0, "@", "alice", " ", "@alice X", 7},
		{"多行保留换行", "line1 @al\nnext", 9, 6, "@", "alice", " ", "line1 @alice \nnext", 13},
		{"中文 rune 下标", "你好@张", 4, 2, "@", "张三", " ", "你好 @张三 ", 7},
		{"多字符前缀", "x ::ab", 6, 2, "::", "abc", " ", "x ::abc ", 8},
		{"自定义分隔符", "a,@al", 5, 2, "@", "alice", ",", "a,@alice,", 9},
	}
	for _, c := range cases {
		gotText, gotPos := mentionsReplace(c.text, c.caret, c.loc, c.prefix, c.value, c.split)
		if gotText != c.wantText || gotPos != c.wantPos {
			t.Errorf("%s: replace = (%q,%d), want (%q,%d)", c.name, gotText, gotPos, c.wantText, c.wantPos)
		}
	}
}

func TestMentionsReplaceMention(t *testing.T) {
	cases := []struct {
		name     string
		text     string
		caret    int
		loc      int
		prefix   string
		value    string
		split    string
		wantText string
		wantPos  int
	}{
		// 光标移到 @ 后选新名字: 整词替换旧名字, 不残留成两个名字
		{"@ 后整词替换", "@alice ", 1, 0, "@", "bob", " ", "@bob ", 5},
		{"@ 后整词替换(后有文本)", "@alice there", 1, 0, "@", "bob", " ", "@bob there", 5},
		{"词中整词替换", "hi @alice", 5, 3, "@", "bob", " ", "hi @bob ", 8},
		{"多提及只替换当前词", "@alice @bob", 1, 0, "@", "dave", " ", "@dave @bob", 6},
		{"关闭分隔符整词替换", "@alice", 1, 0, "@", "bob", "", "@bob", 4},
		// 光标在词尾且后面是分隔符 / 空白: 仍按 rc 口径替换, 不吞后面的文本
		{"词尾替换", "@alice there", 6, 0, "@", "bob", " ", "@bob there", 5},
		{"普通输入路径", "@al", 3, 0, "@", "alice", " ", "@alice ", 7},
	}
	for _, c := range cases {
		gotText, gotPos := mentionsReplaceMention(c.text, c.caret, c.loc, c.prefix, c.value, c.split)
		if gotText != c.wantText || gotPos != c.wantPos {
			t.Errorf("%s: replaceMention = (%q,%d), want (%q,%d)", c.name, gotText, gotPos, c.wantText, c.wantPos)
		}
	}
}

func TestMentionsRowCol(t *testing.T) {
	text := "abc\ndef\n中文"
	cases := []struct {
		pos int
		row int32
		col int32
	}{
		{0, 0, 0}, {3, 0, 3}, {4, 1, 0}, {7, 1, 3}, {8, 2, 0}, {10, 2, 2},
		{-1, 0, 0}, {99, 2, 2},
	}
	for _, c := range cases {
		r, col := mentionsRowCol(text, c.pos)
		if r != c.row || col != c.col {
			t.Errorf("rowcol(%d) = (%d,%d), want (%d,%d)", c.pos, r, col, c.row, c.col)
		}
	}
}

func TestMentionsMoveActive(t *testing.T) {
	m := &Mentions{
		rows: []*mentionsRow{
			{item: MentionsItem{Value: "a"}, shown: true},
			{item: MentionsItem{Value: "b", Disabled: true}, shown: true},
			{item: MentionsItem{Value: "c"}, shown: true},
			{item: MentionsItem{Value: "d"}, shown: false},
			{item: MentionsItem{Value: "e", Disabled: true}, shown: true},
			{item: MentionsItem{Value: "f"}, shown: true},
		},
		active: -1,
	}
	if got := m.initialActive(); got != 0 {
		t.Fatalf("initialActive = %d, want 0", got)
	}
	// 从无高亮向下落到首项, 再跳过禁用与隐藏, 循环回到首项
	if !m.moveActive(1) || m.active != 0 {
		t.Fatalf("move +1 from -1 = %d, want 0", m.active)
	}
	if !m.moveActive(1) || m.active != 2 {
		t.Fatalf("move +1 = %d, want 2", m.active)
	}
	if !m.moveActive(1) || m.active != 5 {
		t.Fatalf("move +1 = %d, want 5", m.active)
	}
	if !m.moveActive(1) || m.active != 0 {
		t.Fatalf("move wrap = %d, want 0", m.active)
	}
	if !m.moveActive(-1) || m.active != 5 {
		t.Fatalf("move -1 wrap = %d, want 5", m.active)
	}
	if !m.moveActive(-1) || m.active != 2 {
		t.Fatalf("move -1 = %d, want 2", m.active)
	}

	// 全禁用 / 空列表
	m2 := &Mentions{rows: []*mentionsRow{
		{item: MentionsItem{Value: "x", Disabled: true}, shown: true},
	}, active: -1}
	if got := m2.initialActive(); got != -1 {
		t.Fatalf("all disabled initialActive = %d, want -1", got)
	}
	if m2.moveActive(1) {
		t.Fatal("全禁用不应移动高亮")
	}
	empty := &Mentions{active: -1}
	if empty.initialActive() != -1 || empty.moveActive(1) {
		t.Fatal("空列表不应有高亮")
	}
}

func TestMentionsParse(t *testing.T) {
	eq := func(t *testing.T, got, want []MentionsEntity) {
		t.Helper()
		if len(got) != len(want) {
			t.Fatalf("ParseMentions = %v, want %v", got, want)
		}
		for i := range want {
			if got[i] != want[i] {
				t.Fatalf("ParseMentions[%d] = %v, want %v", i, got[i], want[i])
			}
		}
	}
	eq(t, ParseMentions("hello @alice and @bob", nil, ""), []MentionsEntity{
		{Prefix: "@", Value: "alice"}, {Prefix: "@", Value: "bob"},
	})
	eq(t, ParseMentions("@a\n@b\t@c", []string{"@"}, " "), []MentionsEntity{
		{Prefix: "@", Value: "a"}, {Prefix: "@", Value: "b"}, {Prefix: "@", Value: "c"},
	})
	eq(t, ParseMentions("@alice #tag", []string{"@", "#"}, " "), []MentionsEntity{
		{Prefix: "@", Value: "alice"}, {Prefix: "#", Value: "tag"},
	})
	eq(t, ParseMentions("hi,@a,#b,plain", []string{"@", "#"}, ","), []MentionsEntity{
		{Prefix: "@", Value: "a"}, {Prefix: "#", Value: "b"},
	})
	eq(t, ParseMentions("@ @a", []string{"@"}, " "), []MentionsEntity{{Prefix: "@", Value: "a"}})
	// 多个前缀按给定顺序首个命中
	eq(t, ParseMentions("@abc", []string{"@", "@a"}, " "), []MentionsEntity{{Prefix: "@", Value: "abc"}})
	eq(t, ParseMentions("@abc", []string{"@a", "@"}, " "), []MentionsEntity{{Prefix: "@a", Value: "bc"}})
	eq(t, ParseMentions("plain text", []string{"@"}, " "), nil)
}

func TestMentionsOptionsAndNilSafety(t *testing.T) {
	// 选项写字段 / 默认值
	m := &Mentions{prefixes: []string{"@"}, split: " "}
	WithMentionsPrefix("", "#")(m)
	if len(m.prefixes) != 1 || m.prefixes[0] != "#" {
		t.Fatalf("prefixes = %v, want [#]", m.prefixes)
	}
	WithMentionsPrefix()(m)
	if len(m.prefixes) != 1 || m.prefixes[0] != "@" {
		t.Fatalf("空前缀应回退 @, got %v", m.prefixes)
	}
	WithMentionsSplit("")(m)
	if m.split != "" {
		t.Fatal("split 空串应保留")
	}
	WithMentionsAutoSize()(m)
	if !m.autoSize {
		t.Fatal("WithMentionsAutoSize() 默认开启")
	}
	WithMentionsAutoSize(false)(m)
	if m.autoSize {
		t.Fatal("WithMentionsAutoSize(false) 应关闭")
	}
	WithMentionsClear()(m)
	if !m.clear {
		t.Fatal("WithMentionsClear() 默认开启")
	}
	WithMentionsLoading()(m)
	if !m.loading {
		t.Fatal("WithMentionsLoading() 默认开启")
	}
	WithMentionsRows(3)(m)
	WithMentionsMaxRows(5)(m)
	if m.minRows != 3 || m.maxRows != 5 {
		t.Fatalf("rows = (%d,%d), want (3,5)", m.minRows, m.maxRows)
	}
	items := mentionsTestItems()
	WithMentionsItems(items)(m)
	items[0].Value = "changed"
	if m.items[0].Value != "alice" {
		t.Fatal("WithMentionsItems 应拷贝切片")
	}
	WithMentionsFilterOff()(m)
	if !m.filterOff || m.filter != nil {
		t.Fatal("WithMentionsFilterOff 应清掉自定义过滤")
	}
	WithMentionsFilter(func(string, MentionsItem) bool { return true })(m)
	if m.filter == nil || m.filterOff {
		t.Fatal("WithMentionsFilter 应打开自定义过滤并关闭 filterOff")
	}
	WithMentionsOnChange(func(string) {})(m)
	WithMentionsOnSearch(func(string, string) {})(m)
	WithMentionsOnSelect(func(MentionsItem, string) {})(m)
	WithMentionsOnClear(func() {})(m)
	WithMentionsOnFocus(func() {})(m)
	WithMentionsOnBlur(func() {})(m)
	WithMentionsOnOpenChange(func(bool) {})(m)
	WithMentionsOnPressEnter(func() {})(m)
	if len(m.changes) != 1 || len(m.searches) != 1 || len(m.selects) != 1 || len(m.clears) != 1 ||
		len(m.focuses) != 1 || len(m.blurs) != 1 || len(m.opens) != 1 || len(m.enters) != 1 {
		t.Fatal("回调注册数量不符")
	}

	// nil 接收者全部安全
	var nilM *Mentions
	if nilM.Value() != "" || nilM.Items() != nil || nilM.IsOpen() || nilM.Invalid() || nilM.ReadOnly() || nilM.FieldValue() != "" {
		t.Fatal("nil 接收者读取返回值不符")
	}
	if !nilM.Disabled() || !nilM.FieldDisabled() {
		t.Fatal("nil 接收者应视为禁用")
	}
	nilM.SetValue("x")
	nilM.SetItems(nil)
	nilM.SetLoading(true)
	nilM.Open()
	nilM.Close()
	nilM.SetPlaceholder("p")
	nilM.SetInvalid(true)
	nilM.SetDisabled(true)
	nilM.SetReadOnly(true)
	nilM.Focus()
	nilM.Blur()
	nilM.SetFieldState(true, true)
	if nilM.OnChange(nil) != nil || nilM.OnSearch(nil) != nil || nilM.OnSelect(nil) != nil ||
		nilM.OnClear(nil) != nil || nilM.OnFocus(nil) != nil || nilM.OnBlur(nil) != nil ||
		nilM.OnOpenChange(nil) != nil || nilM.OnPressEnter(nil) != nil {
		t.Fatal("nil 接收者注册回调应返回 nil")
	}
}
