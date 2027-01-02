package ui

import "testing"

func spansOf(rows []descriptionsRowSpec) [][]int {
	out := make([][]int, len(rows))
	for i, r := range rows {
		for _, p := range r.items {
			out[i] = append(out[i], p.span)
		}
	}
	return out
}

func TestDescriptionsRowsBasic(t *testing.T) {
	items := []DescriptionsItem{{Label: "a"}, {Label: "b"}, {Label: "c"}, {Label: "d"}, {Label: "e"}}
	rows := descriptionsRows(items, 3)
	got := spansOf(rows)
	// 5 项 3 列: 第 1 行 3 项, 第 2 行 2 项且末项自动补满第 3 列。
	if len(got) != 2 || len(got[0]) != 3 || len(got[1]) != 2 {
		t.Fatalf("rows = %v, want [[1 1 1] [1 2]]", got)
	}
	for _, s := range got[0] {
		if s != 1 {
			t.Fatalf("第 1 行 span = %v, want 全 1", got[0])
		}
	}
	if got[1][0] != 1 || got[1][1] != 2 {
		t.Fatalf("第 2 行 span = %v, want [1 2]", got[1])
	}
	if rows[1].items[1].startCol != 1 {
		t.Fatalf("末项起始列 = %d, want 1", rows[1].items[1].startCol)
	}
}

func TestDescriptionsRowsSpanOverflowClamp(t *testing.T) {
	items := []DescriptionsItem{
		{Label: "a", Span: 2},
		{Label: "b", Span: 2}, // 本行只剩 1 列, 夹到 1 并结束本行
		{Label: "c", Span: 5}, // 超过整行, 夹到整行
	}
	rows := descriptionsRows(items, 3)
	got := spansOf(rows)
	if len(got) != 2 || got[0][0] != 2 || got[0][1] != 1 || got[1][0] != 3 {
		t.Fatalf("rows = %v, want [[2 1] [3]]", got)
	}
	if rows[1].items[0].startCol != 0 {
		t.Fatalf("第 2 行起始列 = %d, want 0", rows[1].items[0].startCol)
	}
}

func TestDescriptionsRowsFilled(t *testing.T) {
	items := []DescriptionsItem{
		{Label: "UserName"},
		{Label: "Live", Span: DescriptionsSpanFilled},
		{Label: "Remark", Span: DescriptionsSpanFilled},
		{Label: "Address"},
	}
	rows := descriptionsRows(items, 3)
	got := spansOf(rows)
	want := [][]int{{1, 2}, {3}, {3}}
	if len(got) != len(want) {
		t.Fatalf("rows = %v, want %v", got, want)
	}
	for i := range want {
		if len(got[i]) != len(want[i]) {
			t.Fatalf("row %d = %v, want %v", i, got[i], want[i])
		}
		for j := range want[i] {
			if got[i][j] != want[i][j] {
				t.Fatalf("row %d = %v, want %v", i, got[i], want[i])
			}
		}
	}
	// filled 项起始列 = 前面已占列数, 且在该项处换行。
	if rows[0].items[1].startCol != 1 {
		t.Fatalf("filled 项起始列 = %d, want 1", rows[0].items[1].startCol)
	}
}

func TestDescriptionsRowsFilledAtRowStart(t *testing.T) {
	rows := descriptionsRows([]DescriptionsItem{
		{Label: "a", Span: DescriptionsSpanFilled},
		{Label: "b"},
	}, 3)
	got := spansOf(rows)
	if len(got) != 2 || len(got[0]) != 1 || got[0][0] != 3 || got[1][0] != 3 {
		t.Fatalf("rows = %v, want [[3] [3]]", got)
	}
}

func TestDescriptionsRowsEmptyAndColumn(t *testing.T) {
	if rows := descriptionsRows(nil, 3); len(rows) != 0 {
		t.Fatalf("空条目应有 0 行, got %d", len(rows))
	}
	// column < 1 按 1 列: 每项各占一行。
	rows := descriptionsRows([]DescriptionsItem{{Label: "a"}, {Label: "b"}}, 0)
	got := spansOf(rows)
	if len(got) != 2 || got[0][0] != 1 || got[1][0] != 1 {
		t.Fatalf("1 列 rows = %v, want [[1] [1]]", got)
	}
}

func TestDescriptionsResolvedColumn(t *testing.T) {
	bps := []DescriptionsBreakpoint{
		{MinWidth: 1000, Column: 4},
		{MinWidth: 0, Column: 1},
		{MinWidth: 600, Column: 2},
		{MinWidth: 500, Column: 0}, // 非法列数忽略
	}
	d := &Descriptions{column: 3, responsive: bps}
	cases := []struct {
		w    int32
		want int
	}{
		{0, 1},
		{599, 1},
		{600, 2},
		{999, 2},
		{1000, 4},
		{1600, 4},
	}
	for _, c := range cases {
		if got := d.resolvedColumn(c.w); got != c.want {
			t.Errorf("resolvedColumn(%d) = %d, want %d", c.w, got, c.want)
		}
	}
	// 无断点时回落基础列数(默认 3)。
	d2 := &Descriptions{column: 3}
	if got := d2.resolvedColumn(200); got != 3 {
		t.Fatalf("无断点 resolvedColumn = %d, want 3", got)
	}
	// 都不命中时回落基础列数。
	d3 := &Descriptions{column: 2, responsive: []DescriptionsBreakpoint{{MinWidth: 800, Column: 4}}}
	if got := d3.resolvedColumn(400); got != 2 {
		t.Fatalf("未命中回落 = %d, want 2", got)
	}
}

func TestDescriptionsOptionsAndAccessors(t *testing.T) {
	// 选项只改字段(构造窗口由 demo/视觉验收覆盖)。
	d := &Descriptions{column: 3, colon: true}
	WithDescriptionsTitle("T")(d)
	WithDescriptionsBordered()(d)
	WithDescriptionsColumn(4)(d)
	WithDescriptionsLayout(DescriptionsVertical)(d)
	WithDescriptionsSize(DescriptionsSizeSmall)(d)
	WithDescriptionsColon(false)(d)
	WithDescriptionsItems(DescriptionsItem{Label: "a", Content: "b"})(d)
	WithDescriptionsResponsive(DescriptionsBreakpoint{MinWidth: 10, Column: 2})(d)
	if d.title != "T" || !d.bordered || d.column != 4 || d.layout != DescriptionsVertical ||
		d.size != DescriptionsSizeSmall || d.colon || len(d.items) != 1 || len(d.responsive) != 1 {
		t.Fatalf("选项未按预期写入: %+v", d)
	}
	WithDescriptionsBordered(false)(d)
	if d.bordered {
		t.Fatal("WithDescriptionsBordered(false) 应关闭边框")
	}
	WithDescriptionsColumn(0)(d)
	if d.column != 1 {
		t.Fatalf("WithDescriptionsColumn(0) = %d, want 1", d.column)
	}
	var nilD *Descriptions
	if nilD.Column() != 3 || nilD.Colon() || nilD.Bordered() || nilD.Layout() != DescriptionsHorizontal ||
		nilD.Size() != DescriptionsSizeLarge || nilD.Title() != "" || nilD.Items() != nil || nilD.Responsive() != nil {
		t.Fatal("nil 接收者应返回零值/默认值")
	}
	if nilD.SetTitle("x") != nil || nilD.SetItems() != nil || nilD.Refresh() != nil {
		t.Fatal("nil 接收者的链式方法应安全返回 nil")
	}
}

func TestDescriptionsMetrics(t *testing.T) {
	large := descriptionsMetricsFor(DescriptionsSizeLarge)
	medium := descriptionsMetricsFor(DescriptionsSizeMedium)
	small := descriptionsMetricsFor(DescriptionsSizeSmall)
	if large.titleSize != 16 || large.titleH != 24 || small.titleSize != 14 || small.titleH != 20 {
		t.Fatalf("标题度量异常: large=%+v small=%+v", large, small)
	}
	if !(large.padV > medium.padV && medium.padV > small.padV) {
		t.Fatalf("单元格纵向内距应随尺寸递减: %d/%d/%d", large.padV, medium.padV, small.padV)
	}
	if !(large.itemBottom > medium.itemBottom && medium.itemBottom > small.itemBottom) {
		t.Fatalf("行距应随尺寸递减: %d/%d/%d", large.itemBottom, medium.itemBottom, small.itemBottom)
	}
	if large.padH != 16 || medium.padH != 16 || small.padH != 12 {
		t.Fatalf("单元格横向内距异常: %d/%d/%d", large.padH, medium.padH, small.padH)
	}
}
