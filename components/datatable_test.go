package ui

import (
	"reflect"
	"testing"
)

func TestDataTableViewFilter(t *testing.T) {
	rows := [][]string{
		{"张三", "已支付", "¥1,250.00"},
		{"李四", "待支付", "¥300.00"},
		{"Alice", "已退款", "¥99.00"},
	}
	cases := []struct {
		name   string
		filter string
		cols   []int
		want   []int
	}{
		{"空筛选保留全部", "", nil, []int{0, 1, 2}},
		{"中文子串", "张", nil, []int{0}},
		{"金额子串", "300", nil, []int{1}},
		{"大小写不敏感", "alice", nil, []int{2}},
		{"空白只 trim", "  ", nil, []int{0, 1, 2}},
		{"限定列", "支付", []int{1}, []int{0, 1}},
		{"限定列后不命中其它列", "张三", []int{1}, []int{}},
		{"无匹配", "zzz", nil, []int{}},
	}
	for _, c := range cases {
		got := dataTableView(rows, c.filter, c.cols, nil, -1, DataSortNone, nil)
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}

func TestDataTableViewSort(t *testing.T) {
	rows := [][]string{
		{"张三", "¥1,250.00", "2026-10-03"},
		{"李四", "¥300.00", "2026-10-01"},
		{"王五", "¥99.00", "2026-10-02"},
	}
	asc := dataTableView(rows, "", nil, nil, 1, DataSortAsc, nil)
	if want := []int{2, 1, 0}; !reflect.DeepEqual(asc, want) {
		t.Fatalf("金额升序: got %v, want %v", asc, want)
	}
	desc := dataTableView(rows, "", nil, nil, 1, DataSortDesc, nil)
	if want := []int{0, 1, 2}; !reflect.DeepEqual(desc, want) {
		t.Fatalf("金额降序: got %v, want %v", desc, want)
	}
	dateAsc := dataTableView(rows, "", nil, nil, 2, DataSortAsc, nil)
	if want := []int{1, 2, 0}; !reflect.DeepEqual(dateAsc, want) {
		t.Fatalf("日期升序: got %v, want %v", dateAsc, want)
	}
	none := dataTableView(rows, "", nil, nil, -1, DataSortNone, nil)
	if want := []int{0, 1, 2}; !reflect.DeepEqual(none, want) {
		t.Fatalf("不排序保持原始顺序: got %v, want %v", none, want)
	}
}

func TestDataTableViewSortStableAndCustom(t *testing.T) {
	rows := [][]string{
		{"b", "2"},
		{"a", "2"},
		{"c", "1"},
	}
	got := dataTableView(rows, "", nil, nil, 1, DataSortAsc, nil)
	if want := []int{2, 0, 1}; !reflect.DeepEqual(got, want) {
		t.Fatalf("同值保持原始顺序(稳定排序): got %v, want %v", got, want)
	}
	// 自定义比较: 按首字母倒序
	cmp := func(a, b string) int {
		switch {
		case a > b:
			return -1
		case a < b:
			return 1
		}
		return 0
	}
	got = dataTableView(rows, "", nil, nil, 0, DataSortAsc, cmp)
	if want := []int{2, 0, 1}; !reflect.DeepEqual(got, want) {
		t.Fatalf("自定义比较: got %v, want %v", got, want)
	}
}

func TestDataTableViewMultiSort(t *testing.T) {
	rows := [][]string{
		{"b", "2"},
		{"a", "2"},
		{"a", "1"},
		{"b", "1"},
	}
	keys := []DataSortKey{
		{Col: 0, Dir: DataSortAsc},
		{Col: 1, Dir: DataSortDesc},
	}
	got := dataTableViewKeys(rows, "", nil, nil, keys, nil)
	if want := []int{1, 2, 0, 3}; !reflect.DeepEqual(got, want) {
		t.Fatalf("主键升序 + 次键降序: got %v, want %v", got, want)
	}
	// 次键相同时保持原始顺序
	rows2 := [][]string{{"x", "1"}, {"x", "1"}, {"a", "9"}}
	got = dataTableViewKeys(rows2, "", nil, nil, keys, nil)
	if want := []int{2, 0, 1}; !reflect.DeepEqual(got, want) {
		t.Fatalf("全键相等保持稳定: got %v, want %v", got, want)
	}
	// 逐列的自定义比较函数: 第二列按字符串倒序(数字比较会给 9 > 1, 这里反过来)
	cmp := func(col int, a, b string) int {
		if col != 1 {
			return dataCompare(a, b)
		}
		switch {
		case a > b:
			return -1
		case a < b:
			return 1
		}
		return 0
	}
	rows3 := [][]string{{"a", "1"}, {"a", "9"}, {"a", "5"}}
	got = dataTableViewKeys(rows3, "", nil, nil, []DataSortKey{{Col: 1, Dir: DataSortAsc}}, cmp)
	if want := []int{1, 2, 0}; !reflect.DeepEqual(got, want) {
		t.Fatalf("逐列自定义比较: got %v, want %v", got, want)
	}
}

func TestDataCompareNumericAndNatural(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{
		{"¥1,250.00", "¥300.00", 1},
		{"99", "1250", -1},
		{"12%", "9%", 1},
		{"item2", "item10", -1},
		{"item10", "item2", 1},
		{"apple", "Banana", -1},
		{"", "a", 1}, // 空值沉底(升序)
		{"a", "", -1},
		{"2026-10-01", "2026-10-02", -1},
	}
	for _, c := range cases {
		if got := dataCompare(c.a, c.b); got != c.want {
			t.Errorf("dataCompare(%q, %q) = %d, want %d", c.a, c.b, got, c.want)
		}
	}
}

func TestDataTableViewFacets(t *testing.T) {
	rows := [][]string{
		{"A", "进行中", "高"},
		{"B", "待办", "低"},
		{"C", "进行中", "低"},
		{"D", "已完成", ""},
	}
	// 列内多选是 OR: 进行中 或 待办
	got := dataTableView(rows, "", nil, map[int]map[string]bool{1: {"进行中": true, "待办": true}},
		-1, DataSortNone, nil)
	if want := []int{0, 1, 2}; !reflect.DeepEqual(got, want) {
		t.Fatalf("列内 OR: got %v, want %v", got, want)
	}
	// 列间是 AND: 状态 ∈ {进行中} 且 优先级 ∈ {低}
	got = dataTableView(rows, "", nil,
		map[int]map[string]bool{1: {"进行中": true}, 2: {"低": true}}, -1, DataSortNone, nil)
	if want := []int{2}; !reflect.DeepEqual(got, want) {
		t.Fatalf("列间 AND: got %v, want %v", got, want)
	}
	// 空串可以作为值(筛"这一列没填"的行)
	got = dataTableView(rows, "", nil, map[int]map[string]bool{2: {"": true}}, -1, DataSortNone, nil)
	if want := []int{3}; !reflect.DeepEqual(got, want) {
		t.Fatalf("空值筛选: got %v, want %v", got, want)
	}
	// 分面 + 关键字叠加
	got = dataTableView(rows, "c", nil, map[int]map[string]bool{1: {"进行中": true}}, -1, DataSortNone, nil)
	if want := []int{2}; !reflect.DeepEqual(got, want) {
		t.Fatalf("分面 ∩ 关键字: got %v, want %v", got, want)
	}
}

func TestDataPageCount(t *testing.T) {
	cases := []struct {
		n, size, want int
	}{
		{0, 10, 1},
		{10, 10, 1},
		{11, 10, 2},
		{12, 5, 3},
		{5, 0, 5},
	}
	for _, c := range cases {
		if got := dataPageCount(c.n, c.size); got != c.want {
			t.Errorf("dataPageCount(%d, %d) = %d, want %d", c.n, c.size, got, c.want)
		}
	}
}

// TestDataTableEmptyTextOption DT2: 空态文案可由选项覆盖, 未设置时保持内置文案。
func TestDataTableEmptyTextOption(t *testing.T) {
	d := &DataTable{}
	if d.emptyText != "" {
		t.Fatalf("默认 emptyText = %q, want 空串(用内置文案)", d.emptyText)
	}
	WithDataTableEmptyText("No results.")(d)
	if d.emptyText != "No results." {
		t.Fatalf("WithDataTableEmptyText 得到 %q", d.emptyText)
	}
}

// PAG5: 快速跳转输入解析与夹取。
func TestDataQuickJumpPage(t *testing.T) {
	cases := []struct {
		text  string
		pages int
		want  int
		ok    bool
	}{
		{"3", 12, 3, true},
		{" 12 ", 12, 12, true},
		{"0", 12, 1, true},
		{"-5", 12, 1, true},
		{"999", 12, 12, true},
		{"", 12, 0, false},
		{"   ", 12, 0, false},
		{"abc", 12, 0, false},
		{"3.5", 12, 0, false},
	}
	for _, c := range cases {
		got, ok := dataQuickJumpPage(c.text, c.pages)
		if ok != c.ok || (ok && got != c.want) {
			t.Errorf("dataQuickJumpPage(%q, %d) = (%d, %v), want (%d, %v)",
				c.text, c.pages, got, ok, c.want, c.ok)
		}
	}
}

// PAG6: 当前页起止序号(本地分页 / 末页不满 / 空数据 / 虚拟滚动单页)。
func TestDataTablePageRange(t *testing.T) {
	d := &DataTable{page: 2, pageSize: 10}
	if from, to := d.pageRange(35); from != 21 || to != 30 {
		t.Fatalf("middle page range = %d-%d, want 21-30", from, to)
	}
	d.page = 3
	if from, to := d.pageRange(35); from != 31 || to != 35 {
		t.Fatalf("last page range = %d-%d, want 31-35", from, to)
	}
	if from, to := d.pageRange(0); from != 0 || to != 0 {
		t.Fatalf("empty range = %d-%d, want 0-0", from, to)
	}
	d = &DataTable{page: 0, pageSize: 10, remote: true}
	if from, to := d.pageRange(8); from != 1 || to != 8 {
		t.Fatalf("short range = %d-%d, want 1-8", from, to)
	}
	d = &DataTable{page: 1, pageSize: 25, remote: true}
	if from, to := d.pageRange(60); from != 26 || to != 50 {
		t.Fatalf("remote range = %d-%d, want 26-50", from, to)
	}
	d = &DataTable{page: 0, pageSize: 10, virtual: true}
	if from, to := d.pageRange(42); from != 1 || to != 42 {
		t.Fatalf("virtual range = %d-%d, want 1-42", from, to)
	}
}

// PAG5 / PAG6: 两个新增选项的默认值与开关。
func TestDataTableQuickJumpAndFormatterOptions(t *testing.T) {
	d := &DataTable{}
	if d.quickJump {
		t.Fatal("quickJump must be off by default")
	}
	WithDataTableQuickJumper()(d)
	if !d.quickJump {
		t.Fatal("WithDataTableQuickJumper() must enable")
	}
	WithDataTableQuickJumper(false)(d)
	if d.quickJump {
		t.Fatal("WithDataTableQuickJumper(false) must disable")
	}
	if d.totalFormatter != nil {
		t.Fatal("totalFormatter must be nil by default")
	}
	fn := func(total, from, to int) string { return "x" }
	WithDataTableTotalFormatter(fn)(d)
	if d.totalFormatter == nil {
		t.Fatal("WithDataTableTotalFormatter must set the formatter")
	}
}

// PAG4: 改每页行数保留位置: 旧页首行在新页大小下的落点(0 起); 首页 / 非法值返回 0。
func TestDataKeepPage(t *testing.T) {
	cases := []struct{ page, oldSize, newSize, want int }{
		{0, 10, 20, 0},
		{2, 10, 20, 1}, // 第 3 页首行 20 → 每页 20 行的页 1
		{1, 20, 10, 2}, // 第 2 页首行 20 → 每页 10 行的页 2
		{1, 10, 30, 0}, // 首行 10 落在 0..29 → 页 0
		{3, 10, 15, 2}, // 首行 30 → 30/15 = 2
		{-1, 10, 20, 0},
		{2, 0, 20, 0},
		{2, 10, 0, 0},
	}
	for _, c := range cases {
		if got := dataKeepPage(c.page, c.oldSize, c.newSize); got != c.want {
			t.Errorf("dataKeepPage(%d,%d,%d) = %d, want %d", c.page, c.oldSize, c.newSize, got, c.want)
		}
	}
}

// PAG4: 选项默认关, 不传参开启, 传 false 关闭。
func TestDataTableKeepPageOption(t *testing.T) {
	d := &DataTable{}
	if d.keepPageOnResize {
		t.Fatal("keepPageOnResize must be off by default")
	}
	WithDataTableKeepPageOnResize()(d)
	if !d.keepPageOnResize {
		t.Fatal("WithDataTableKeepPageOnResize() must enable")
	}
	WithDataTableKeepPageOnResize(false)(d)
	if d.keepPageOnResize {
		t.Fatal("WithDataTableKeepPageOnResize(false) must disable")
	}
}

func TestDataTableViewRowsAndDoubleClick(t *testing.T) {
	d := &DataTable{view: []int{3, 1, 2}}
	got := d.ViewRows()
	if len(got) != 3 || got[0] != 3 || got[1] != 1 || got[2] != 2 {
		t.Fatalf("ViewRows() = %v, want [3 1 2]", got)
	}
	got[0] = 99 // 返回副本, 改它不能改到 d.view
	if d.view[0] != 3 {
		t.Fatal("ViewRows should return a copy")
	}
	var nilD *DataTable
	if nilD.ViewRows() != nil {
		t.Fatal("nil DataTable ViewRows() should be nil")
	}
	called := -1
	if ret := d.OnRowDoubleClick(func(row int) { called = row }); ret != d {
		t.Fatal("OnRowDoubleClick should return the DataTable")
	}
	if d.onRowDbl == nil {
		t.Fatal("OnRowDoubleClick should set onRowDbl")
	}
	d.onRowDbl(2)
	if called != 2 {
		t.Fatalf("onRowDbl called with %d, want 2", called)
	}
}
