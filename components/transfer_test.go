package ui

import (
	"strings"
	"testing"

	"github.com/twgh/xcgui/xc"
)

// newTransferForTest 构造不带元素句柄的 Transfer(逻辑方法都做了 Element nil 保护),
// 供纯逻辑单测直接调用.
func newTransferForTest(opts ...TransferOption) *Transfer {
	t := &Transfer{
		titles:            [2]string{"源列表", "目标列表"},
		itemUnit:          "项",
		itemsUnit:         "项",
		notFound:          "暂无数据",
		searchPlaceholder: "请输入搜索内容",
		showSelectAll:     true,
		focusSide:         TransferLeft,
	}
	t.focusIdx = [2]int{-1, -1}
	for _, o := range opts {
		o(t)
	}
	t.buildIndex()
	t.setTargetInternal(t.target)
	t.selLeft = map[string]bool{}
	t.selRight = map[string]bool{}
	t.syncSelection()
	t.markFilterDirty()
	return t
}

func transferLabels(items []TransferItem) string {
	parts := make([]string, 0, len(items))
	for _, it := range items {
		parts = append(parts, it.Key)
	}
	return strings.Join(parts, ",")
}

func TestTransferSplitAndOrder(t *testing.T) {
	items := []TransferItem{
		{Key: "a", Label: "Alpha"},
		{Key: "b", Label: "Beta"},
		{Key: "c", Label: "Gamma"},
		{Key: "d", Label: "Delta"},
	}
	// 右栏按 targetKeys 顺序(d, b), 不在 dataSource 的键忽略; 左栏按 dataSource 顺序(a, c).
	tr := newTransferForTest(
		WithTransferItems(items),
		WithTransferTargetKeys([]string{"d", "b", "missing"}),
	)
	if got := transferLabels(tr.filteredItems(TransferLeft)); got != "a,c" {
		t.Fatalf("左栏 = %s, want a,c", got)
	}
	if got := transferLabels(tr.filteredItems(TransferRight)); got != "d,b" {
		t.Fatalf("右栏 = %s, want d,b", got)
	}
	if got := strings.Join(tr.TargetKeys(), ","); got != "d,b,missing" {
		t.Fatalf("TargetKeys = %s, want d,b,missing(内部保留不存在键)", got)
	}

	// 程序化搜索只过滤可见项, 不回调 OnSearch
	searched := 0
	tr.OnSearch(func(dir TransferDirection, value string) { searched++ })
	tr.SetSearchValue(TransferLeft, "a")
	if got := transferLabels(tr.filteredItems(TransferLeft)); got != "a,c" {
		t.Fatalf("左栏搜索 a = %s, want a,c", got)
	}
	tr.SetSearchValue(TransferLeft, "gam")
	if got := transferLabels(tr.filteredItems(TransferLeft)); got != "c" {
		t.Fatalf("左栏搜索 gam = %s, want c", got)
	}
	tr.SetSearchValue(TransferRight, "bet")
	if got := transferLabels(tr.filteredItems(TransferRight)); got != "b" {
		t.Fatalf("右栏搜索 bet = %s, want b", got)
	}
	if searched != 0 {
		t.Fatalf("SetSearchValue 不应回调 OnSearch, got %d", searched)
	}
}

func TestTransferMoveAndCallbacks(t *testing.T) {
	items := []TransferItem{
		{Key: "a", Label: "Alpha"},
		{Key: "b", Label: "Beta", Disabled: true},
		{Key: "c", Label: "Gamma"},
	}
	tr := newTransferForTest(
		WithTransferItems(items),
		WithTransferTargetKeys([]string{"c"}),
	)
	var order []string
	var lastTargets []string
	var lastDir TransferDirection
	var lastMove []string
	var lastSrc, lastTgt []string
	tr.OnChange(func(targetKeys []string, dir TransferDirection, moveKeys []string) {
		order = append(order, "change")
		lastTargets = targetKeys
		lastDir = dir
		lastMove = moveKeys
	})
	tr.OnSelectChange(func(sourceSelected, targetSelected []string) {
		order = append(order, "select")
		lastSrc = sourceSelected
		lastTgt = targetSelected
	})

	// 禁用项不可选: SetSelectedKeys 忽略 b
	tr.SetSelectedKeys([]string{"a", "b"}, nil)
	if got := strings.Join(tr.SourceSelectedKeys(), ","); got != "a" {
		t.Fatalf("源栏选中 = %q, want a(禁用 b 被忽略)", got)
	}
	if len(order) != 0 {
		t.Fatalf("SetSelectedKeys 不应回调, got %v", order)
	}

	// 右移: 新移入键前置 + 清空源栏选中; 回调顺序 select → change
	if !tr.moveTo(TransferRight) {
		t.Fatal("右移应成功")
	}
	if got := strings.Join(tr.TargetKeys(), ","); got != "a,c" {
		t.Fatalf("右移后 TargetKeys = %s, want a,c(前置)", got)
	}
	if len(tr.SourceSelectedKeys()) != 0 {
		t.Fatalf("右移后源栏选中应清空, got %v", tr.SourceSelectedKeys())
	}
	if len(order) != 2 || order[0] != "select" || order[1] != "change" {
		t.Fatalf("回调顺序 = %v, want [select change]", order)
	}
	if len(lastSrc) != 0 || len(lastTgt) != 0 {
		t.Fatalf("清空后 OnSelectChange = (%v,%v), want empty", lastSrc, lastTgt)
	}
	if lastDir != TransferRight || strings.Join(lastMove, ",") != "a" || strings.Join(lastTargets, ",") != "a,c" {
		t.Fatalf("OnChange = (%v,%v,%v), want (a,c right a)", lastTargets, lastDir, lastMove)
	}

	// 无可移动项: 返回 false 不回调
	order = order[:0]
	if tr.moveTo(TransferRight) {
		t.Fatal("无选中时右移应失败")
	}
	if len(order) != 0 {
		t.Fatalf("无选中移动不应回调, got %v", order)
	}

	// 左移: 剔除选中键, 清空右栏选中
	tr.SetSelectedKeys(nil, []string{"a"})
	order = order[:0]
	if !tr.moveTo(TransferLeft) {
		t.Fatal("左移应成功")
	}
	if got := strings.Join(tr.TargetKeys(), ","); got != "c" {
		t.Fatalf("左移后 TargetKeys = %s, want c", got)
	}
	if lastDir != TransferLeft || strings.Join(lastMove, ",") != "a" {
		t.Fatalf("左移 OnChange = (%v,%v), want (left a)", lastDir, lastMove)
	}
	if len(tr.TargetSelectedKeys()) != 0 {
		t.Fatalf("左移后右栏选中应清空, got %v", tr.TargetSelectedKeys())
	}

	// 回调参数是副本: 修改不影响内部
	tr.SetSelectedKeys([]string{"a"}, nil)
	tr.OnChange(func(targetKeys []string, dir TransferDirection, moveKeys []string) {
		targetKeys[0] = "HACK"
		moveKeys[0] = "HACK"
	})
	tr.moveTo(TransferRight)
	if got := strings.Join(tr.TargetKeys(), ","); strings.Contains(got, "HACK") {
		t.Fatalf("回调修改副本污染了内部 TargetKeys: %s", got)
	}
}

func TestTransferSelectAllTriState(t *testing.T) {
	items := []TransferItem{
		{Key: "a", Label: "Alpha"},
		{Key: "b", Label: "Beta"},
		{Key: "c", Label: "Gamma", Disabled: true},
		{Key: "d", Label: "Delta"},
	}
	tr := newTransferForTest(WithTransferItems(items))
	if st, en := tr.checkState(TransferLeft); st != transferCheckNone || en != 3 {
		t.Fatalf("初始三态 = (%d,%d), want (none,3)", st, en)
	}
	tr.toggleSelectAll(TransferLeft)
	if got := strings.Join(tr.SourceSelectedKeys(), ","); got != "a,b,d" {
		t.Fatalf("全选后选中 = %s, want a,b,d(跳过禁用 c)", got)
	}
	if st, _ := tr.checkState(TransferLeft); st != transferCheckChecked {
		t.Fatalf("全选后三态 = %d, want checked", st)
	}

	// 过滤到只剩 a: 全选态点击取消可见的 a, 隐藏的 b/d 选中保留
	tr.SetSearchValue(TransferLeft, "alpha")
	if st, en := tr.checkState(TransferLeft); st != transferCheckChecked || en != 1 {
		t.Fatalf("过滤后三态 = (%d,%d), want (checked,1)", st, en)
	}
	tr.toggleSelectAll(TransferLeft)
	if got := strings.Join(tr.SourceSelectedKeys(), ","); got != "b,d" {
		t.Fatalf("过滤下取消全选后选中 = %s, want b,d(隐藏项保留)", got)
	}
	tr.SetSearchValue(TransferLeft, "")
	if st, _ := tr.checkState(TransferLeft); st != transferCheckPartial {
		t.Fatalf("恢复后三态 = %d, want partial", st)
	}
	tr.toggleSelectAll(TransferLeft)
	if got := strings.Join(tr.SourceSelectedKeys(), ","); got != "a,b,d" {
		t.Fatalf("半选点击全选后选中 = %s, want a,b,d", got)
	}

	// 没有可用项(全部禁用/空)时全选无效
	tr2 := newTransferForTest(WithTransferItems([]TransferItem{{Key: "x", Disabled: true}}))
	tr2.toggleSelectAll(TransferLeft)
	if len(tr2.SourceSelectedKeys()) != 0 {
		t.Fatalf("无可用项时全选不应选中, got %v", tr2.SourceSelectedKeys())
	}
}

func TestTransferShiftRangeSelection(t *testing.T) {
	items := []TransferItem{
		{Key: "a", Label: "A"},
		{Key: "b", Label: "B"},
		{Key: "c", Label: "C", Disabled: true},
		{Key: "d", Label: "D"},
	}
	tr := newTransferForTest(WithTransferItems(items))
	tr.toggleRow(TransferLeft, 0, false)
	if got := strings.Join(tr.SourceSelectedKeys(), ","); got != "a" {
		t.Fatalf("单击选中 = %s, want a", got)
	}
	// Shift 点 d: 以 d 的新勾选态(选中)勾选 a..d 间全部可用项(跳过禁用 c)
	tr.toggleRow(TransferLeft, 3, true)
	if got := strings.Join(tr.SourceSelectedKeys(), ","); got != "a,b,d" {
		t.Fatalf("Shift 区间选中 = %s, want a,b,d", got)
	}
	// 再 Shift 点 d: 锚点仍是 a, 以 d 的新勾选态(取消)取消 a..d 间全部可用项
	tr.toggleRow(TransferLeft, 3, true)
	if got := strings.Join(tr.SourceSelectedKeys(), ","); got != "" {
		t.Fatalf("Shift 区间取消 = %q, want empty", got)
	}
	// 普通点击重置锚点; 搜索也会重置锚点
	tr.toggleRow(TransferLeft, 1, false) // 选中 b, 锚点 b
	tr.SetSearchValue(TransferLeft, "a")
	tr.SetSearchValue(TransferLeft, "")
	tr.toggleRow(TransferLeft, 3, true) // 锚点已失效, 只切 d
	if got := strings.Join(tr.SourceSelectedKeys(), ","); got != "b,d" {
		t.Fatalf("锚点重置后 Shift 点击 = %s, want b,d", got)
	}
}

func TestTransferOneWay(t *testing.T) {
	items := []TransferItem{
		{Key: "a", Label: "A"},
		{Key: "b", Label: "B"},
		{Key: "c", Label: "C"},
	}
	tr := newTransferForTest(
		WithTransferItems(items),
		WithTransferTargetKeys([]string{"b"}),
		WithTransferOneWay(),
	)
	// 单向: 右栏不可选, SetSelectedKeys 忽略 target
	tr.SetSelectedKeys(nil, []string{"b"})
	if len(tr.TargetSelectedKeys()) != 0 {
		t.Fatalf("单向模式右栏选中应恒空, got %v", tr.TargetSelectedKeys())
	}
	tr.toggleRow(TransferRight, 0, false)
	if len(tr.TargetSelectedKeys()) != 0 {
		t.Fatalf("单向模式右栏行点击不应选中, got %v", tr.TargetSelectedKeys())
	}
	if tr.actionEnabled(TransferLeft) {
		t.Fatal("单向模式左移按钮应恒禁用")
	}
	if tr.moveTo(TransferLeft) {
		t.Fatal("单向模式 moveTo(left) 应失败")
	}

	var dir TransferDirection
	var move []string
	tr.OnChange(func(targetKeys []string, d TransferDirection, moveKeys []string) {
		dir, move = d, moveKeys
	})
	if !tr.removeTargetKey("b") {
		t.Fatal("移除目标栏条目应成功")
	}
	if len(tr.TargetKeys()) != 0 {
		t.Fatalf("移除后 TargetKeys 应空, got %v", tr.TargetKeys())
	}
	if dir != TransferLeft || len(move) != 1 || move[0] != "b" {
		t.Fatalf("移除回调 = (%v,%v), want (left [b])", dir, move)
	}
	if tr.removeTargetKey("b") {
		t.Fatal("已移除的键再次移除应失败")
	}

	// 单向仍可右移
	tr.SetSelectedKeys([]string{"a"}, nil)
	if !tr.moveTo(TransferRight) {
		t.Fatal("单向模式仍可右移")
	}
	if got := strings.Join(tr.TargetKeys(), ","); got != "a" {
		t.Fatalf("右移后 TargetKeys = %s, want a", got)
	}
}

func TestTransferSearchFilterAndCallbacks(t *testing.T) {
	items := []TransferItem{
		{Key: "a", Label: "Apple"},
		{Key: "b", Label: "Banana"},
		{Key: "c", Label: "apricot"},
	}
	var searches []string
	tr := newTransferForTest(
		WithTransferItems(items),
		WithTransferSearch(),
	)
	tr.OnSearch(func(dir TransferDirection, value string) {
		searches = append(searches, dir.String()+":"+value)
	})

	// 选中 Apple 后搜索不丢选中
	tr.toggleRow(TransferLeft, 0, false)
	tr.onEditChanged(TransferLeft, "AP")
	if got := transferLabels(tr.filteredItems(TransferLeft)); got != "a,c" {
		t.Fatalf("默认不区分大小写包含 = %s, want a,c", got)
	}
	if len(searches) != 1 || searches[0] != "left:AP" {
		t.Fatalf("OnSearch = %v, want [left:AP]", searches)
	}
	if got := strings.Join(tr.SourceSelectedKeys(), ","); got != "a" {
		t.Fatalf("搜索不应丢选中, got %s", got)
	}

	// Esc 清空: 回调 OnSearch(dir, "")
	tr.clearSearchByUser(TransferLeft)
	if len(searches) != 2 || searches[1] != "left:" {
		t.Fatalf("Esc 清空回调 = %v, want 追加 left:", searches)
	}
	if got := transferLabels(tr.filteredItems(TransferLeft)); got != "a,b,c" {
		t.Fatalf("清空后左栏 = %s, want a,b,c", got)
	}

	// 自定义 filter: 非空输入才调用, 能拿到方向
	calls := 0
	var gotDir TransferDirection
	var gotInput string
	tr2 := newTransferForTest(
		WithTransferItems(items),
		WithTransferSearch(),
		WithTransferFilter(func(input string, item TransferItem, dir TransferDirection) bool {
			calls++
			gotDir, gotInput = dir, input
			return strings.HasSuffix(item.Label, "a")
		}),
	)
	tr2.SetSearchValue(TransferLeft, "   ")
	tr2.filteredItems(TransferLeft)
	if calls != 0 {
		t.Fatalf("空白搜索词不应调用自定义 filter, got %d", calls)
	}
	tr2.SetSearchValue(TransferLeft, "x")
	if got := transferLabels(tr2.filteredItems(TransferLeft)); got != "b" {
		t.Fatalf("自定义 filter 结果 = %s, want b(Banana 以 a 结尾)", got)
	}
	if calls != 3 {
		t.Fatalf("自定义 filter 调用次数 = %d, want 3", calls)
	}
	if gotDir != TransferLeft || gotInput != "x" {
		t.Fatalf("filter 参数 = (%v,%q), want (left,x)", gotDir, gotInput)
	}
}

func TestTransferPagination(t *testing.T) {
	items := make([]TransferItem, 12)
	for i := range items {
		items[i] = TransferItem{Key: string(rune('a' + i)), Label: "item" + string(rune('a'+i))}
	}
	tr := newTransferForTest(WithTransferItems(items), WithTransferPagination(5))
	if got := tr.pageCount(TransferLeft); got != 3 {
		t.Fatalf("12 条每页 5 = %d 页, want 3", got)
	}
	if got := len(tr.pageItems(TransferLeft)); got != 5 {
		t.Fatalf("第 1 页 = %d 条, want 5", got)
	}
	tr.activate(transferHit{kind: transferHitPagerNext, side: TransferLeft}, false)
	if tr.pageOf(TransferLeft) != 2 || len(tr.pageItems(TransferLeft)) != 5 {
		t.Fatalf("翻到第 2 页失败: page=%d n=%d", tr.pageOf(TransferLeft), len(tr.pageItems(TransferLeft)))
	}
	tr.activate(transferHit{kind: transferHitPagerNext, side: TransferLeft}, false)
	if tr.pageOf(TransferLeft) != 3 || len(tr.pageItems(TransferLeft)) != 2 {
		t.Fatalf("翻到第 3 页失败: page=%d n=%d", tr.pageOf(TransferLeft), len(tr.pageItems(TransferLeft)))
	}
	// 末页再点下一页不越界
	tr.activate(transferHit{kind: transferHitPagerNext, side: TransferLeft}, false)
	if tr.pageOf(TransferLeft) != 3 {
		t.Fatalf("末页下一页不应越界, page=%d", tr.pageOf(TransferLeft))
	}
	// 搜索缩小结果: 页码夹回有效范围并归第 1 页
	tr.SetSearchValue(TransferLeft, "itema")
	if tr.pageOf(TransferLeft) != 1 || tr.pageCount(TransferLeft) != 1 {
		t.Fatalf("搜索后分页 = page %d / pages %d, want 1/1", tr.pageOf(TransferLeft), tr.pageCount(TransferLeft))
	}
	// 每页 0 关闭分页; 不传默认 10
	off := newTransferForTest(WithTransferItems(items), WithTransferPagination(0))
	if off.pageSize != 0 || off.pageCount(TransferLeft) != 1 {
		t.Fatalf("WithTransferPagination(0) 应关闭分页, pageSize=%d", off.pageSize)
	}
	def := newTransferForTest(WithTransferItems(items), WithTransferPagination())
	if def.pageSize != 10 || def.pageCount(TransferLeft) != 2 {
		t.Fatalf("默认分页 pageSize=%d pages=%d, want 10/2", def.pageSize, def.pageCount(TransferLeft))
	}
}

func TestTransferOptionsAndField(t *testing.T) {
	items := []TransferItem{
		{Key: "a", Label: "Alpha"},
		{Key: "b", Label: "Beta"},
	}
	tr := newTransferForTest(
		WithTransferItems(items),
		WithTransferTargetKeys([]string{"b"}),
		WithTransferTitles("来源", "已选"),
		WithTransferItemUnit("条", "条"),
		WithTransferNotFound("空"),
		WithTransferSearchPlaceholder("搜索..."),
		WithTransferShowSelectAll(false),
	)
	if tr.titles[0] != "来源" || tr.titles[1] != "已选" {
		t.Fatalf("titles = %v", tr.titles)
	}
	if tr.notFound != "空" || tr.searchPlaceholder != "搜索..." {
		t.Fatalf("文案选项未生效: %q / %q", tr.notFound, tr.searchPlaceholder)
	}
	if tr.showSelectAll {
		t.Fatal("WithTransferShowSelectAll(false) 应关闭全选")
	}
	// 计数: 左栏 1 条(单数 itemUnit) / 右栏 1 条; 选中后 "1/1 条"
	if got := tr.countText(TransferLeft); got != "1 条" {
		t.Fatalf("左栏计数 = %q, want 1 条", got)
	}
	tr.toggleSelectAll(TransferLeft)
	if got := tr.countText(TransferLeft); got != "1/1 条" {
		t.Fatalf("选中后计数 = %q, want 1/1 条", got)
	}
	// Field 集成
	if got := tr.FieldValue(); got != "b" {
		t.Fatalf("FieldValue = %q, want b", got)
	}
	tr.SetFieldState(true, true)
	if !tr.Invalid() || !tr.Disabled() || !tr.FieldDisabled() {
		t.Fatalf("SetFieldState(true,true) 未级联: invalid=%v disabled=%v", tr.Invalid(), tr.Disabled())
	}
	tr.SetFieldState(false, false)
	if tr.Invalid() || tr.Disabled() || tr.FieldDisabled() {
		t.Fatalf("SetFieldState(false,false) 未恢复: invalid=%v disabled=%v", tr.Invalid(), tr.Disabled())
	}
	// 程序化 SetTargetKeys 不回调, 去重保序
	fired := 0
	tr.OnChange(func([]string, TransferDirection, []string) { fired++ })
	tr.SetTargetKeys([]string{"a", "a", "b"})
	if got := strings.Join(tr.TargetKeys(), ","); got != "a,b" {
		t.Fatalf("SetTargetKeys 去重保序 = %s, want a,b", got)
	}
	if fired != 0 {
		t.Fatalf("SetTargetKeys 不应回调, got %d", fired)
	}
	if got := tr.FieldValue(); got != "a,b" {
		t.Fatalf("FieldValue 连接 = %q, want a,b", got)
	}
	// nil 接收者安全
	var nilT *Transfer
	if !nilT.Disabled() || nilT.FieldValue() != "" || nilT.Items() != nil || nilT.TargetKeys() != nil {
		t.Fatal("nil 接收者应安全返回零值")
	}
	nilT.SetDisabled(true)
	nilT.SetInvalid(true)
	nilT.SetItems(nil)
	nilT.SetTargetKeys(nil)
	nilT.SetSelectedKeys(nil, nil)
	nilT.SetSearchValue(TransferLeft, "x")
	nilT.OnChange(nil)
	nilT.OnSelectChange(nil)
	nilT.OnSearch(nil)
}

func TestTransferLayoutAndHit(t *testing.T) {
	items := []TransferItem{
		{Key: "a", Label: "Alpha"},
		{Key: "b", Label: "Beta"},
	}
	tr := newTransferForTest(
		WithTransferItems(items),
		WithTransferSearch(),
	)
	rc := xc.RECT{Left: 0, Top: 0, Right: 400, Bottom: 320}
	lc := tr.computeLayout(rc)
	// 400 宽: 两栏各 (400-24-32)/2 = 172, 操作列 184..216, 右栏 228..400
	if lc.pane[TransferLeft].Right != 172 || lc.actRight.Left != 184 || lc.actRight.Right != 216 || lc.pane[TransferRight].Left != 228 {
		t.Fatalf("横向布局不对: left=%+v act=%+v right=%+v", lc.pane[TransferLeft], lc.actRight, lc.pane[TransferRight])
	}
	// 操作按钮垂直居中: 总高 72, y = (320-72)/2 = 124
	if lc.actRight.Top != 124 || lc.actRight.Bottom != 156 || lc.actLeft.Top != 164 || lc.actLeft.Bottom != 196 {
		t.Fatalf("操作钮纵向布局不对: right=%+v left=%+v", lc.actRight, lc.actLeft)
	}
	// 搜索框在标题下方, Edit 在搜索框内, 列表在搜索框下方
	if lc.searchBox[0].Top <= lc.header[0].Bottom || lc.edit[0].Left <= lc.searchBox[0].Left || lc.edit[0].Right > lc.searchBox[0].Right {
		t.Fatalf("搜索框 / Edit 布局不对: sb=%+v edit=%+v", lc.searchBox[0], lc.edit[0])
	}
	// 搜索框在复选框左缘基础上向外扩 2px
	if lc.searchBox[0].Left != lc.checkBox[0].Left-transferSearchOutset {
		t.Fatalf("搜索框左缘 = %d, 应在复选框左缘 %d 外侧 %dpx", lc.searchBox[0].Left, lc.checkBox[0].Left, transferSearchOutset)
	}
	if lc.list[0].Top <= lc.searchBox[0].Bottom {
		t.Fatalf("列表应在搜索框下方: list=%+v sb=%+v", lc.list[0], lc.searchBox[0])
	}

	// 命中: 行(第一行中心) / 操作钮 / 搜索框
	rowY := lc.list[0].Top + transferRowH/2
	if h := tr.hitAtLayout(lc, lc.list[0].Left+50, rowY); h.kind != transferHitRow || h.side != TransferLeft || h.index != 0 || h.key != "a" {
		t.Fatalf("行命中 = %+v, want row left 0 a", h)
	}
	if h := tr.hitAtLayout(lc, lc.list[0].Left+50, lc.list[0].Top+transferRowH+transferRowH/2); h.kind != transferHitRow || h.index != 1 {
		t.Fatalf("第二行命中 = %+v, want row index 1", h)
	}
	if h := tr.hitAtLayout(lc, (lc.actRight.Left+lc.actRight.Right)/2, (lc.actRight.Top+lc.actRight.Bottom)/2); h.kind != transferHitNone {
		t.Fatalf("无选中时操作钮不应命中, got %+v", h)
	}
	tr.SetSelectedKeys([]string{"a"}, nil)
	if h := tr.hitAtLayout(lc, (lc.actRight.Left+lc.actRight.Right)/2, (lc.actRight.Top+lc.actRight.Bottom)/2); h.kind != transferHitAction || h.side != TransferRight {
		t.Fatalf("右移钮命中 = %+v, want action right", h)
	}
	if h := tr.hitAtLayout(lc, lc.searchBox[0].Left+4, (lc.searchBox[0].Top+lc.searchBox[0].Bottom)/2); h.kind != transferHitSearch || h.side != TransferLeft {
		t.Fatalf("搜索框命中 = %+v, want search left", h)
	}

	// 分页: 每页 1 条时左栏 2 页, 下一页钮可命中; 列表底边在页脚上方
	pag := newTransferForTest(
		WithTransferItems(items),
		WithTransferPagination(1),
	)
	plc := pag.computeLayout(rc)
	if plc.list[0].Bottom > plc.footer[0].Top {
		t.Fatalf("列表应止于页脚上方: list=%+v footer=%+v", plc.list[0], plc.footer[0])
	}
	if h := pag.hitAtLayout(plc, (plc.pagerNext[0].Left+plc.pagerNext[0].Right)/2, (plc.pagerNext[0].Top+plc.pagerNext[0].Bottom)/2); h.kind != transferHitPagerNext || h.side != TransferLeft {
		t.Fatalf("下一页钮命中 = %+v, want pager next left", h)
	}
	// 第 1 页的上一页钮禁用, 不命中
	if h := pag.hitAtLayout(plc, (plc.pagerPrev[0].Left+plc.pagerPrev[0].Right)/2, (plc.pagerPrev[0].Top+plc.pagerPrev[0].Bottom)/2); h.kind != transferHitNone {
		t.Fatalf("首页上一页钮不应命中, got %+v", h)
	}

	// 单向: 只留右移钮(垂直居中), 右栏行尾移除钮可命中
	one := newTransferForTest(
		WithTransferItems(items),
		WithTransferTargetKeys([]string{"b"}),
		WithTransferOneWay(),
	)
	olc := one.computeLayout(rc)
	if olc.actLeft.Right != olc.actLeft.Left || olc.actRight.Top != (320-transferActionSize)/2 {
		t.Fatalf("单向操作钮布局不对: right=%+v left=%+v", olc.actRight, olc.actLeft)
	}
	// 右栏行首没有复选框: 点行中间不命中(行点击不选中), 点行尾移除钮命中 remove
	ry := olc.list[1].Top + transferRowH/2
	if h := one.hitAtLayout(olc, olc.list[1].Left+60, ry); h.kind != transferHitNone {
		t.Fatalf("单向右栏行点击不应命中, got %+v", h)
	}
	rmX := olc.list[1].Right - transferRowPad - transferRemoveSize/2
	if h := one.hitAtLayout(olc, rmX, ry); h.kind != transferHitRemove || h.key != "b" {
		t.Fatalf("单向移除钮命中 = %+v, want remove b", h)
	}
}

func TestTransferScrollbarMetricsAndHit(t *testing.T) {
	items := make([]TransferItem, 20)
	for i := range items {
		items[i] = TransferItem{Key: string(rune('a' + i)), Label: "item"}
	}
	tr := newTransferForTest(WithTransferItems(items))
	rc := xc.RECT{Left: 0, Top: 0, Right: 400, Bottom: 320}
	lc := tr.computeLayout(rc)
	listRc := lc.list[TransferLeft]
	contentH, viewH, max, thumbH, thumbTop, ok := tr.scrollbarMetricsIn(listRc, TransferLeft)
	if !ok || contentH != 20*transferRowH || viewH <= 0 || max != contentH-viewH {
		t.Fatalf("滚动条度量不对: ok=%v content=%d view=%d max=%d", ok, contentH, viewH, max)
	}
	if thumbH < transferScrollMinH || thumbH > viewH || thumbTop != listRc.Top {
		t.Fatalf("初始滑块不对: thumbH=%d thumbTop=%d view=%d", thumbH, thumbTop, viewH)
	}
	// 命中: 贴列表右缘 10px 内命中滚动条, 左侧仍命中行
	sx := listRc.Right - transferScrollHitW/2
	sy := listRc.Top + 20
	if h := tr.hitAtLayout(lc, sx, sy); h.kind != transferHitScrollbar || h.side != TransferLeft {
		t.Fatalf("滚动条命中 = %+v, want scrollbar left", h)
	}
	if h := tr.hitAtLayout(lc, listRc.Right-transferScrollHitW-2, sy); h.kind != transferHitRow {
		t.Fatalf("滚动条命中区左侧应为行命中, got %+v", h)
	}
	// 滚到底: 滑块贴底
	tr.scroll[TransferLeft] = max
	_, _, _, thumbH2, thumbTop2, _ := tr.scrollbarMetricsIn(listRc, TransferLeft)
	if thumbTop2 != listRc.Bottom-thumbH2 {
		t.Fatalf("滚到底滑块应贴底: top=%d bottom=%d thumbH=%d", thumbTop2, listRc.Bottom, thumbH2)
	}
	// 内容不足: 不显示滚动条, 也不命中
	short := newTransferForTest(WithTransferItems(items[:2]))
	lc2 := short.computeLayout(rc)
	if _, _, _, _, _, ok := short.scrollbarMetricsIn(lc2.list[TransferLeft], TransferLeft); ok {
		t.Fatal("内容不足时不应有滚动条")
	}
	if h := short.hitAtLayout(lc2, lc2.list[TransferLeft].Right-2, lc2.list[TransferLeft].Top+10); h.kind == transferHitScrollbar {
		t.Fatalf("内容不足时右缘不应命中滚动条, got %+v", h)
	}
}
