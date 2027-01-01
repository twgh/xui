package ui

import (
	"strings"
	"testing"
)

// treeSelectTestNodes 测试树:
//
//	zj 浙江 ─ hz 杭州 ─ xh 西湖 / yh 余杭
//	        ├ nb 宁波 ─ hs 海曙
//	        └ zs 舟山(禁用) ─ dh 定海
//	js 江苏 ─ nj 南京(标题不可选) ─ gl 鼓楼 / xw 玄武
//	        └ sz 苏州(叶子)
//	ah 安徽(叶子根节点)
//	wz 温州 ─ wc 吴兴(禁复选框)
func treeSelectTestNodes() []*TreeNode {
	return []*TreeNode{
		{Value: "zj", Title: "浙江", Children: []*TreeNode{
			{Value: "hz", Title: "杭州", Children: []*TreeNode{
				{Value: "xh", Title: "西湖"},
				{Value: "yh", Title: "余杭"},
			}},
			{Value: "nb", Title: "宁波", Children: []*TreeNode{
				{Value: "hs", Title: "海曙"},
			}},
			{Value: "zs", Title: "舟山", Disabled: true, Children: []*TreeNode{
				{Value: "dh", Title: "定海"},
			}},
		}},
		{Value: "js", Title: "江苏", Children: []*TreeNode{
			{Value: "nj", Title: "南京", Unselectable: true, Children: []*TreeNode{
				{Value: "gl", Title: "鼓楼"},
				{Value: "xw", Title: "玄武"},
			}},
			{Value: "sz", Title: "苏州"},
		}},
		{Value: "ah", Title: "安徽"},
		{Value: "wz", Title: "温州", Children: []*TreeNode{
			{Value: "wc", Title: "吴兴", DisableCheckbox: true},
		}},
	}
}

func treeSelectValuesOf(nodes []*TreeNode) string {
	parts := make([]string, 0, len(nodes))
	for _, n := range nodes {
		parts = append(parts, n.Value)
	}
	return strings.Join(parts, ",")
}

func treeSelectRowNodes(rows []*treeSelectRow) []*TreeNode {
	out := make([]*TreeNode, 0, len(rows))
	for _, r := range rows {
		out = append(out, r.node)
	}
	return out
}

func TestTreeSelectModelDefaults(t *testing.T) {
	s := treeSelectModel(WithTreeSelectNodes(treeSelectTestNodes()))
	if s.search || s.multiple || s.checkable || s.strict {
		t.Fatalf("单选默认: 不搜索不多选, got search=%v multiple=%v", s.search, s.multiple)
	}
	if s.strategy != TreeSelectShowParent || s.align != PopoverAlignStart || s.side != PopoverSideBottom {
		t.Fatalf("默认策略 / 锚定不对: strategy=%d align=%d side=%d", s.strategy, s.align, s.side)
	}
	if !s.autoClearSearch || s.expandAction != TreeSelectExpandNone {
		t.Fatalf("autoClearSearch 应默认开, expandAction 默认 None")
	}
	s = treeSelectModel(WithTreeSelectCheckable())
	if !s.multiple || !s.search {
		t.Fatalf("复选应隐含多选且默认开搜索: multiple=%v search=%v", s.multiple, s.search)
	}
	s = treeSelectModel(WithTreeSelectCheckStrictly())
	if !s.checkable || !s.multiple {
		t.Fatalf("strictly 应隐含复选与多选")
	}
	s = treeSelectModel(WithTreeSelectMultiple(), WithTreeSelectSearch(false), WithTreeSelectMaxCount(-3), WithTreeSelectMaxTagCount(-1), WithTreeSelectMaxTagTextLength(-2))
	if s.search || s.maxCount != 0 || s.maxTagCount != 0 || s.maxTagLen != 0 {
		t.Fatalf("显式关搜索 / 负数夹零失败: search=%v max=%d/%d/%d", s.search, s.maxCount, s.maxTagCount, s.maxTagLen)
	}
	// 多选给单个 value 等价于 values
	s = treeSelectModel(WithTreeSelectMultiple(), WithTreeSelectNodes(treeSelectTestNodes()), WithTreeSelectValue("xh"))
	if treeSelectValuesOf(s.SelectedNodes()) != "xh" || s.value != "" {
		t.Fatalf("多选下 value 应转成 values: %q", treeSelectValuesOf(s.SelectedNodes()))
	}
}

func TestTreeSelectIndexAndAncestors(t *testing.T) {
	nodes := treeSelectTestNodes()
	// 重复 Value: 后者覆盖索引
	nodes = append(nodes, &TreeNode{Value: "xh", Title: "西湖(重复)"})
	s := treeSelectModel(WithTreeSelectNodes(nodes))
	if n := s.nodeOf("xh"); n == nil || n.Title != "西湖(重复)" {
		t.Fatalf("重复 Value 应取后者, got %+v", s.nodeOf("xh"))
	}
	if s.nodeOf("") != nil || s.nodeOf("nope") != nil {
		t.Fatalf("空值 / 未知值应返回 nil")
	}
	chain := s.ancestors(s.nodeOf("gl"))
	if treeSelectValuesOf(chain) != "js,nj" {
		t.Fatalf("gl 的祖先链应为 js,nj, got %s", treeSelectValuesOf(chain))
	}
	if s.depthOf[s.nodeOf("xw")] != 2 || s.depthOf[s.nodeOf("zj")] != 0 {
		t.Fatalf("深度不对: xw=%d zj=%d", s.depthOf[s.nodeOf("xw")], s.depthOf[s.nodeOf("zj")])
	}
	if s.hasKids(s.nodeOf("xh")) || !s.hasKids(s.nodeOf("sz")) == false {
		t.Fatalf("叶子不应有子节点")
	}
}

func TestTreeSelectVisibleRowsByExpanded(t *testing.T) {
	s := treeSelectModel(WithTreeSelectNodes(treeSelectTestNodes()))
	if got := treeSelectValuesOf(treeSelectRowNodes(s.visibleRows())); got != "zj,js,ah,wz" {
		t.Fatalf("默认只显示根: %s", got)
	}
	s.Expand("zj")
	rows := s.visibleRows()
	if got := treeSelectValuesOf(treeSelectRowNodes(rows)); got != "zj,hz,nb,zs,js,ah,wz" {
		t.Fatalf("展开 zj: %s", got)
	}
	if rows[1].depth != 1 || !rows[1].hasKids || rows[2].depth != 1 || rows[1].top != treeSelectRowH {
		t.Fatalf("行深度 / top 不对: %+v", rows[1])
	}
	s.Expand("hz")
	if got := treeSelectValuesOf(treeSelectRowNodes(s.visibleRows())); got != "zj,hz,xh,yh,nb,zs,js,ah,wz" {
		t.Fatalf("展开 hz: %s", got)
	}
	// 程序化 Expand 不触发 OnExpand; 未知值 / 叶子忽略
	calls := 0
	s.OnExpand(func(keys []string) { calls++ })
	s.Expand("nope").Expand("xh")
	if calls != 0 || !s.IsExpanded("hz") {
		t.Fatalf("程序化展开不应回调")
	}
	if got := strings.Join(s.ExpandedKeys(), ","); got != "zj,hz" {
		t.Fatalf("ExpandedKeys 应为树序 zj,hz: %s", got)
	}
	s.CollapseAll()
	if len(s.ExpandedKeys()) != 0 {
		t.Fatalf("CollapseAll 后应无展开项")
	}
	s.ExpandAll()
	if got := strings.Join(s.ExpandedKeys(), ","); got != "zj,hz,nb,zs,js,nj,wz" {
		t.Fatalf("ExpandAll: %s", got)
	}
	// expandTo: 展开到目标节点的全部祖先
	s.CollapseAll()
	s.expandTo(s.nodeOf("gl"))
	if got := strings.Join(s.ExpandedKeys(), ","); got != "js,nj" {
		t.Fatalf("expandTo(gl): %s", got)
	}
	// 默认展开选项: 未知值丢弃, 叶子忽略
	s = treeSelectModel(WithTreeSelectNodes(treeSelectTestNodes()), WithTreeSelectDefaultExpandedKeys("js", "sz", "nope", "nj"))
	if got := strings.Join(s.ExpandedKeys(), ","); got != "js,nj" {
		t.Fatalf("DefaultExpandedKeys: %s", got)
	}
	s = treeSelectModel(WithTreeSelectNodes(nil))
	rows = s.visibleRows()
	if len(rows) != 1 || rows[0].node != nil || treeSelectRowHeight(rows[0]) != treeSelectEmptyH {
		t.Fatalf("空树应给一行空态: %+v", rows)
	}
}

func TestTreeSelectFilterKeepsAncestors(t *testing.T) {
	s := treeSelectModel(WithTreeSelectNodes(treeSelectTestNodes()))
	s.searchQuery = "西湖"
	rows := s.visibleRows()
	if got := treeSelectValuesOf(treeSelectRowNodes(rows)); got != "zj,hz,xh" {
		t.Fatalf("过滤应保留命中节点及祖先并全部展开: %s", got)
	}
	if rows[2].depth != 2 {
		t.Fatalf("过滤态深度应保留: %d", rows[2].depth)
	}
	if rows[1].top != treeSelectRowH || rows[2].top != treeSelectRowH*2 {
		t.Fatalf("过滤态行 top 应连续: %d / %d", rows[1].top, rows[2].top)
	}
	// 搜索中 chevron 不改变展开集
	s.toggleExpand(s.nodeOf("zj"))
	if len(s.ExpandedKeys()) != 0 {
		t.Fatalf("搜索中 toggleExpand 不应改展开集")
	}
	s.searchQuery = "杭州"
	if got := treeSelectValuesOf(treeSelectRowNodes(s.visibleRows())); got != "zj,hz" {
		t.Fatalf("子节点不命中时不出现: %s", got)
	}
	// 禁用节点及其子树不命中
	s.searchQuery = "定海"
	rows = s.visibleRows()
	if len(rows) != 1 || rows[0].node != nil {
		t.Fatalf("禁用子树不命中应显示空态: %+v", rows)
	}
	s.searchQuery = "舟山"
	if len(s.visibleRows()) != 1 || s.visibleRows()[0].node != nil {
		t.Fatalf("禁用节点自身不命中")
	}
	// 默认匹配 Title 与 Value(不区分大小写)
	s.searchQuery = "XH"
	if got := treeSelectValuesOf(treeSelectRowNodes(s.visibleRows())); got != "zj,hz,xh" {
		t.Fatalf("默认应同时匹配 Value: %s", got)
	}
	// 限定字段: 只匹配 value
	s.filterProps = []string{"value"}
	s.searchQuery = "西湖"
	if len(s.visibleRows()) != 1 || s.visibleRows()[0].node != nil {
		t.Fatalf("限定 value 后按标题搜不到")
	}
	s.searchQuery = "sz"
	if got := treeSelectValuesOf(treeSelectRowNodes(s.visibleRows())); got != "js,sz" {
		t.Fatalf("限定 value: %s", got)
	}
	// 自定义过滤
	s = treeSelectModel(WithTreeSelectNodes(treeSelectTestNodes()),
		WithTreeSelectFilter(func(input string, n *TreeNode) bool { return strings.HasSuffix(n.Value, "h") }))
	s.searchQuery = "whatever"
	if got := treeSelectValuesOf(treeSelectRowNodes(s.visibleRows())); got != "zj,hz,xh,yh,ah" {
		t.Fatalf("自定义过滤(值以 h 结尾): %s", got)
	}
	// 关闭内置过滤: 整棵树全部显示
	s = treeSelectModel(WithTreeSelectNodes(treeSelectTestNodes()), WithTreeSelectFilterOff())
	s.searchQuery = "zzz"
	if got := treeSelectValuesOf(treeSelectRowNodes(s.visibleRows())); got != "zj,hz,xh,yh,nb,hs,zs,dh,js,nj,gl,xw,sz,ah,wz,wc" {
		t.Fatalf("FilterOff 应显示整棵树: %s", got)
	}
	// 空白搜索词不算过滤态
	s.searchQuery = "   "
	if s.filtering() {
		t.Fatalf("纯空白不算过滤")
	}
}

func TestTreeSelectInitialCheckedValues(t *testing.T) {
	// 复选模式的初始值必须在构造阶段就进勾选表(触发区 chips 依赖它), 父级值展开为叶子
	s := treeSelectModel(WithTreeSelectCheckable(), WithTreeSelectNodes(treeSelectTestNodes()),
		WithTreeSelectValues("hz", "nope", "zs", "dh"))
	if got := treeSelectValuesOf(s.SelectedNodes()); got != "xh,yh" {
		t.Fatalf("初始值应展开为可选叶子并丢弃未知 / 禁用值: %s", got)
	}
	if !s.triggerHasValue() || treeSelectValuesOf(treeSelectChipNodes(s.chipEntries())) != "hz" {
		t.Fatalf("初始值应立即产生 chips(ShowParent 收敛为 hz)")
	}
	s = treeSelectModel(WithTreeSelectCheckStrictly(), WithTreeSelectNodes(treeSelectTestNodes()), WithTreeSelectValues("hz", "xh"))
	if got := treeSelectValuesOf(s.SelectedNodes()); got != "hz,xh" {
		t.Fatalf("strictly 初始值: %s", got)
	}
}

func TestTreeSelectCheckCascade(t *testing.T) {
	s := treeSelectModel(WithTreeSelectCheckable(), WithTreeSelectNodes(treeSelectTestNodes()))
	if !s.toggleCheck(s.nodeOf("hz")) {
		t.Fatalf("勾选父级应成功")
	}
	if got := treeSelectValuesOf(s.SelectedNodes()); got != "xh,yh" {
		t.Fatalf("值应为已选叶子集合(树序): %s", got)
	}
	if s.checkStateOf(s.nodeOf("hz")) != treeSelectCheckChecked || s.checkStateOf(s.nodeOf("zj")) != treeSelectCheckPartial {
		t.Fatalf("hz 应全选, zj 应半选: %d / %d", s.checkStateOf(s.nodeOf("hz")), s.checkStateOf(s.nodeOf("zj")))
	}
	if !s.isSelected(s.nodeOf("hz")) || s.isSelected(s.nodeOf("nb")) {
		t.Fatalf("全选父节点应算选中")
	}
	// 取消一片叶子: 父级转半选
	s.toggleCheck(s.nodeOf("xh"))
	if got := treeSelectValuesOf(s.SelectedNodes()); got != "yh" {
		t.Fatalf("取消 xh 后: %s", got)
	}
	if s.checkStateOf(s.nodeOf("hz")) != treeSelectCheckPartial {
		t.Fatalf("hz 应半选")
	}
	// 半选父节点点一下落到全选, 再点取消整棵
	s.toggleCheck(s.nodeOf("hz"))
	if got := treeSelectValuesOf(s.SelectedNodes()); got != "xh,yh" {
		t.Fatalf("半选父级点一下应全选: %s", got)
	}
	s.toggleCheck(s.nodeOf("hz"))
	if len(s.SelectedNodes()) != 0 {
		t.Fatalf("全选父级再点应整棵取消")
	}
	// SetValues 传父级 = 勾选其全部可选叶子; 禁用子树不参与
	s.SetValues("zj", "gl")
	if got := treeSelectValuesOf(s.SelectedNodes()); got != "xh,yh,hs,gl" {
		t.Fatalf("SetValues(父级): %s", got)
	}
	if s.checkStateOf(s.nodeOf("zj")) != treeSelectCheckChecked {
		t.Fatalf("zj 全部可选叶子勾选后应全选(禁用子树不计)")
	}
	if s.checkStateOf(s.nodeOf("zs")) != treeSelectCheckDisabled || s.checkStateOf(s.nodeOf("wz")) != treeSelectCheckDisabled {
		t.Fatalf("禁用节点 / 没有可选叶子的父级应置灰")
	}
	if s.checkStateOf(s.nodeOf("wc")) != treeSelectCheckDisabled {
		t.Fatalf("禁复选框叶子应置灰")
	}
	// 禁用 / 禁复选框节点不能勾
	if s.toggleCheck(s.nodeOf("zs")) || s.toggleCheck(s.nodeOf("dh")) || s.toggleCheck(s.nodeOf("wc")) || s.toggleCheck(s.nodeOf("wz")) {
		t.Fatalf("禁用节点不可勾")
	}
	// chips 回填策略
	s.strategy = TreeSelectShowParent
	// ShowParent: 全选的 zj 收敛为一个 chip; 半选的 nj 不收敛, 逐到已选叶子 gl
	if chips := s.chipEntries(); len(chips) != 2 || chips[0].node.Value != "zj" || chips[1].node.Value != "gl" {
		t.Fatalf("ShowParent 应收敛为 zj + gl: %s", treeSelectValuesOf(treeSelectChipNodes(chips)))
	}
	s.strategy = TreeSelectShowChild
	if chips := s.chipEntries(); treeSelectValuesOf(treeSelectChipNodes(chips)) != "xh,yh,hs,gl" {
		t.Fatalf("ShowChild: %s", treeSelectValuesOf(treeSelectChipNodes(chips)))
	}
	s.strategy = TreeSelectShowAll
	// ShowAll: 全选的父级与已选叶子都列, 半选的 nj 不列
	if chips := s.chipEntries(); treeSelectValuesOf(treeSelectChipNodes(chips)) != "zj,hz,xh,yh,nb,hs,gl" {
		t.Fatalf("ShowAll: %s", treeSelectValuesOf(treeSelectChipNodes(chips)))
	}
	// uncheck(chip ×): 取消父级下全部叶子
	s.uncheck(s.nodeOf("zj"), false)
	if got := treeSelectValuesOf(s.SelectedNodes()); got != "gl" {
		t.Fatalf("uncheck(zj): %s", got)
	}
	// 清空
	s.clearValues(false)
	if len(s.SelectedNodes()) != 0 || s.triggerHasValue() {
		t.Fatalf("clearValues 应清空")
	}
	// SetNodes 丢弃数据里不存在的值
	s.SetValues("xh", "sz")
	s.SetNodes([]*TreeNode{{Value: "xh", Title: "西湖"}})
	if got := treeSelectValuesOf(s.SelectedNodes()); got != "xh" {
		t.Fatalf("SetNodes 后应保留仍存在的值: %s", got)
	}
}

func treeSelectChipNodes(chips []treeSelectChip) []*TreeNode {
	out := make([]*TreeNode, 0, len(chips))
	for _, c := range chips {
		out = append(out, c.node)
	}
	return out
}

func TestTreeSelectCheckStrict(t *testing.T) {
	s := treeSelectModel(WithTreeSelectCheckStrictly(), WithTreeSelectNodes(treeSelectTestNodes()))
	s.toggleCheck(s.nodeOf("hz"))
	if got := treeSelectValuesOf(s.SelectedNodes()); got != "hz" {
		t.Fatalf("strictly 下只勾自己: %s", got)
	}
	if s.checkStateOf(s.nodeOf("xh")) != treeSelectCheckNone || s.checkStateOf(s.nodeOf("zj")) != treeSelectCheckNone {
		t.Fatalf("strictly 不聚合")
	}
	s.toggleCheck(s.nodeOf("xh"))
	if got := treeSelectValuesOf(s.SelectedNodes()); got != "hz,xh" {
		t.Fatalf("strictly 值含父节点(树序): %s", got)
	}
	chips := s.chipEntries()
	if treeSelectValuesOf(treeSelectChipNodes(chips)) != "hz,xh" {
		t.Fatalf("strictly chips 逐个列出: %s", treeSelectValuesOf(treeSelectChipNodes(chips)))
	}
	s.uncheck(s.nodeOf("hz"), false)
	if got := treeSelectValuesOf(s.SelectedNodes()); got != "xh" {
		t.Fatalf("strictly uncheck 只取消自己: %s", got)
	}
	if s.toggleCheck(s.nodeOf("zs")) {
		t.Fatalf("禁用节点不可勾")
	}
}

func TestTreeSelectCallbacksAndMultipleOrder(t *testing.T) {
	// 单选: OnSelect → OnChange; 程序化 SetValue 不回调
	s := treeSelectModel(WithTreeSelectNodes(treeSelectTestNodes()))
	var log []string
	s.OnSelect(func(n *TreeNode, sel bool) { log = append(log, "select:"+n.Value) })
	s.OnChange(func(nodes []*TreeNode, values []string) { log = append(log, "change:"+strings.Join(values, "+")) })
	s.SetValue("xh")
	if len(log) != 0 || s.Value() != "xh" {
		t.Fatalf("SetValue 不回调: %v", log)
	}
	s.selectNode(s.nodeOf("nb"))
	if strings.Join(log, ",") != "select:nb,change:nb" {
		t.Fatalf("回调顺序: %v", log)
	}
	if !s.IsExpanded("zj") {
		t.Fatalf("选中后祖先应自动展开")
	}
	if s.SelectedValueForTest() != "nb" {
		t.Fatalf("值应为 nb")
	}
	// 清除: OnChange(空) → OnClear
	log = nil
	s.OnClear(func() { log = append(log, "clear") })
	s.clearValues(true)
	if strings.Join(log, ",") != "change:,clear" || s.Value() != "" {
		t.Fatalf("清除回调: %v value=%q", log, s.Value())
	}
	// 未知值 / 不可选节点
	s.selectNode(s.nodeOf("nj")) // Unselectable
	if s.Value() != "" {
		t.Fatalf("Unselectable 标题不可选")
	}
	s.selectNode(s.nodeOf("dh")) // 禁用子树
	if s.Value() != "" {
		t.Fatalf("禁用节点不可选")
	}
	// 普通多选: 按选择顺序, 取消后移出
	s = treeSelectModel(WithTreeSelectMultiple(), WithTreeSelectNodes(treeSelectTestNodes()))
	log = nil
	s.OnSelect(func(n *TreeNode, sel bool) {
		log = append(log, "select:"+n.Value+"="+map[bool]string{true: "1", false: "0"}[sel])
	})
	s.OnChange(func(nodes []*TreeNode, values []string) { log = append(log, "change:"+strings.Join(values, "+")) })
	s.selectNode(s.nodeOf("xh"))
	s.selectNode(s.nodeOf("sz"))
	s.selectNode(s.nodeOf("ah"))
	if got := treeSelectValuesOf(s.SelectedNodes()); got != "xh,sz,ah" {
		t.Fatalf("多选顺序: %s", got)
	}
	s.selectNode(s.nodeOf("sz"))
	if got := treeSelectValuesOf(s.SelectedNodes()); got != "xh,ah" {
		t.Fatalf("取消后: %s", got)
	}
	if strings.Join(log, ",") != "select:xh=1,change:xh,select:sz=1,change:xh+sz,select:ah=1,change:xh+sz+ah,select:sz=0,change:xh+ah" {
		t.Fatalf("多选回调序列: %s", strings.Join(log, ","))
	}
	// SetValues 去重、丢弃未知 / 不可选
	s.SetValues("ah", "nope", "ah", "nj", "dh")
	if got := treeSelectValuesOf(s.SelectedNodes()); got != "ah" {
		t.Fatalf("SetValues: %s", got)
	}
	// removeLast = 末尾 chip
	s.removeLast()
	if len(s.SelectedNodes()) != 0 {
		t.Fatalf("removeLast 应清空")
	}
	// FieldValue = 逗号连接
	s.SetValues("xh", "sz")
	if s.FieldValue() != "xh,sz" {
		t.Fatalf("FieldValue: %q", s.FieldValue())
	}
	// 只读: 单选点选不落值
	s = treeSelectModel(WithTreeSelectReadOnly(), WithTreeSelectNodes(treeSelectTestNodes()))
	s.selectNode(s.nodeOf("xh"))
	if s.Value() != "" {
		t.Fatalf("只读不落值")
	}
}

// SelectedValueForTest 供单测读取单选值(值字段)。
func (s *TreeSelect) SelectedValueForTest() string { return s.value }

func TestTreeSelectMaxCount(t *testing.T) {
	// 级联按叶子计数
	s := treeSelectModel(WithTreeSelectCheckable(), WithTreeSelectMaxCount(2), WithTreeSelectNodes(treeSelectTestNodes()))
	s.toggleCheck(s.nodeOf("xh"))
	s.toggleCheck(s.nodeOf("yh"))
	if got := treeSelectValuesOf(s.SelectedNodes()); got != "xh,yh" {
		t.Fatalf("两个叶子: %s", got)
	}
	if s.checkAllowed(s.nodeOf("hs")) || !s.rowBlocked(s.nodeOf("hs")) {
		t.Fatalf("达到上限后未选叶子不可再勾且按禁用态渲染")
	}
	if s.toggleCheck(s.nodeOf("hs")) || s.toggleCheck(s.nodeOf("nb")) || s.toggleCheck(s.nodeOf("zj")) {
		t.Fatalf("超限的勾选应整次不生效")
	}
	if !s.checkAllowed(s.nodeOf("xh")) || s.rowBlocked(s.nodeOf("xh")) {
		t.Fatalf("已选项仍可取消")
	}
	s.toggleCheck(s.nodeOf("xh"))
	if got := treeSelectValuesOf(s.SelectedNodes()); got != "yh" {
		t.Fatalf("取消后: %s", got)
	}
	if !s.checkAllowed(s.nodeOf("hs")) {
		t.Fatalf("腾出名额后恢复可勾")
	}
	// 普通多选按节点计数
	s = treeSelectModel(WithTreeSelectMultiple(), WithTreeSelectMaxCount(1), WithTreeSelectNodes(treeSelectTestNodes()))
	s.selectNode(s.nodeOf("xh"))
	s.selectNode(s.nodeOf("sz"))
	if got := treeSelectValuesOf(s.SelectedNodes()); got != "xh" {
		t.Fatalf("多选 maxCount=1: %s", got)
	}
	if !s.rowBlocked(s.nodeOf("sz")) || s.rowBlocked(s.nodeOf("xh")) {
		t.Fatalf("超限行应按禁用态渲染, 已选行不")
	}
	if s.canAct(s.nodeOf("nj")) || s.canAct(s.nodeOf("sz")) || !s.canAct(s.nodeOf("xh")) {
		t.Fatalf("canAct 判定不对")
	}
	// Unselectable 节点有子节点时键盘仍可到达(用 → / Enter 展开), 禁用节点不可达
	if !s.rowNavigable(s.nodeOf("nj")) || s.rowNavigable(s.nodeOf("zs")) || s.rowNavigable(s.nodeOf("dh")) {
		t.Fatalf("rowNavigable 判定不对")
	}
	// SetMaxCount 运行时放开
	s.SetMaxCount(0)
	if !s.canAct(s.nodeOf("sz")) {
		t.Fatalf("放开上限后应可选")
	}
}

func TestTreeSelectNavigation(t *testing.T) {
	s := treeSelectModel(WithTreeSelectNodes(treeSelectTestNodes()), WithTreeSelectDefaultExpandAll())
	// 全展开: 可导航行 = 全部非禁用节点(含 Unselectable 的 nj)
	s.flat = s.visibleRows()
	first := s.firstNavigable(0, 1)
	if first == nil || first.Value != "zj" {
		t.Fatalf("首个可导航行应为 zj: %v", first)
	}
	// 移动跳过禁用子树(zs/dh)
	s.setActive(s.nodeOf("hs"), false)
	if n := s.moveActive(1); n == nil || n.Value != "js" {
		t.Fatalf("↓ 应跳过禁用的 zs/dh 到 js: %v", n)
	}
	s.setActive(s.nodeOf("js"), false)
	if n := s.moveActive(-1); n == nil || n.Value != "hs" {
		t.Fatalf("↑ 应回 hs: %v", n)
	}
	// 到边界保持不动
	s.setActive(s.nodeOf("wc"), false)
	if n := s.moveActive(1); n != s.nodeOf("wc") {
		t.Fatalf("末行 ↓ 应保持: %v", n)
	}
	// 初始高亮: 已选优先
	s.SetValue("xw")
	if n := s.initialActive(); n == nil || n.Value != "xw" {
		t.Fatalf("初始高亮应为已选节点: %v", n)
	}
	// 行集变化后高亮不可见 → 落到首个可导航行
	s.setActive(s.nodeOf("xw"), false)
	s.CollapseAll()
	s.flat = s.visibleRows() // 未建弹层时 refreshRows 只标脏, 这里手动按新展开集拍平
	s.reconcileActive()
	if s.active == nil || s.active.Value != "zj" {
		t.Fatalf("reconcileActive: %v", s.active)
	}
	// 没有可导航行时为 nil
	s.SetNodes([]*TreeNode{{Value: "a", Disabled: true, Children: []*TreeNode{{Value: "b"}}}})
	s.flat = s.visibleRows()
	s.reconcileActive()
	if s.active != nil {
		t.Fatalf("全禁用时应无高亮")
	}
}

func TestTreeSelectTruncate(t *testing.T) {
	if treeSelectTruncate("abc", 0) != "abc" || treeSelectTruncate("abc", 5) != "abc" {
		t.Fatalf("不超长不截断")
	}
	if got := treeSelectTruncate("abcdef", 3); got != "abc…" {
		t.Fatalf("截断: %q", got)
	}
	if got := treeSelectTruncate("西湖区余杭塘", 2); got != "西湖…" {
		t.Fatalf("按 rune 截断: %q", got)
	}
	s := treeSelectModel(WithTreeSelectMultiple(), WithTreeSelectNodes(treeSelectTestNodes()),
		WithTreeSelectMaxTagTextLength(2), WithTreeSelectValues("xh", "sz"))
	chips := s.chipEntries()
	if len(chips) != 2 || chips[0].label != "西湖" || chips[1].label != "苏州" {
		t.Fatalf("chip 文案: %+v", chips)
	}
	s = treeSelectModel(WithTreeSelectMultiple(), WithTreeSelectDisplayText(func(n *TreeNode) string { return "《" + n.Title + "》" }),
		WithTreeSelectNodes(treeSelectTestNodes()), WithTreeSelectMaxTagTextLength(3), WithTreeSelectValues("xh"))
	if chips := s.chipEntries(); len(chips) != 1 || chips[0].label != "《西湖…" {
		t.Fatalf("格式化 + 截断: %+v", chips)
	}
	if treeSelectLabel(&TreeNode{}) != "" || treeSelectLabel(&TreeNode{Value: "v"}) != "v" || treeSelectLabel(nil) != "" {
		t.Fatalf("label 回落")
	}
}

func TestTreeSelectPendingLoad(t *testing.T) {
	// 没配 LoadData: 无 Children 即叶子
	s := treeSelectModel(WithTreeSelectNodes([]*TreeNode{{Value: "a"}}))
	if s.pendingLoad(s.nodeOf("a")) || s.hasKids(s.nodeOf("a")) {
		t.Fatalf("无 LoadData 时无子节点即叶子")
	}
	// 配了 LoadData: 无 Children 且非 IsLeaf = 待加载(有 chevron); IsLeaf 显式叶子
	s = treeSelectModel(WithTreeSelectLoadData(func(n *TreeNode, done func([]*TreeNode)) { done(nil) }),
		WithTreeSelectNodes([]*TreeNode{{Value: "a"}, {Value: "b", IsLeaf: true}, {Value: "c", Children: []*TreeNode{{Value: "d"}}}}))
	if !s.pendingLoad(s.nodeOf("a")) || !s.hasKids(s.nodeOf("a")) {
		t.Fatalf("a 应为待加载")
	}
	if s.pendingLoad(s.nodeOf("b")) || s.hasKids(s.nodeOf("b")) {
		t.Fatalf("b 应为叶子")
	}
	if s.pendingLoad(s.nodeOf("c")) || !s.hasKids(s.nodeOf("c")) {
		t.Fatalf("c 有子节点")
	}
	// 配了 LoadData 时, 没声明 IsLeaf 的无子节点一律按待加载处理(由调用方声明叶子)
	if !s.pendingLoad(s.nodeOf("d")) || !s.hasKids(s.nodeOf("d")) {
		t.Fatalf("d 未声明 IsLeaf 应为待加载")
	}
	// 待加载节点在复选级联下保持未选且让祖先不能算全选
	s = treeSelectModel(WithTreeSelectCheckable(), WithTreeSelectMaxCount(0),
		WithTreeSelectLoadData(func(n *TreeNode, done func([]*TreeNode)) {}),
		WithTreeSelectNodes([]*TreeNode{{Value: "p", Children: []*TreeNode{{Value: "l", IsLeaf: true}, {Value: "pending"}}}}))
	s.toggleCheck(s.nodeOf("l"))
	if s.checkStateOf(s.nodeOf("pending")) != treeSelectCheckNone {
		t.Fatalf("待加载节点复选框应为未选(未知)而非置灰: %d", s.checkStateOf(s.nodeOf("pending")))
	}
	if s.checkStateOf(s.nodeOf("p")) != treeSelectCheckPartial {
		t.Fatalf("已知叶子全选但有未加载分支时父级应半选: %d", s.checkStateOf(s.nodeOf("p")))
	}
	if s.toggleCheck(s.nodeOf("pending")) {
		t.Fatalf("勾选待加载节点应先加载(同步回调里不发完成事件给未泵的 UI), 不直接改状态")
	}
	if len(s.SelectedNodes()) != 1 || !s.loading[s.nodeOf("pending")] {
		t.Fatalf("应处于加载中, 勾选不变")
	}
	// 空回调转叶子
	s.finishLoad(s.nodeOf("pending"), nil)
	if !s.nodeOf("pending").IsLeaf || s.pendingLoad(s.nodeOf("pending")) || s.loading[s.nodeOf("pending")] {
		t.Fatalf("空回调应转叶子并结束加载")
	}
	if got := treeSelectValuesOf(s.SelectedNodes()); got != "l,pending" {
		t.Fatalf("加载完成后应按意图完成勾选: %s", got)
	}
	if s.checkStateOf(s.nodeOf("p")) != treeSelectCheckChecked {
		t.Fatalf("两叶子都勾选后父级应全选: %d", s.checkStateOf(s.nodeOf("p")))
	}
	// 展开待加载节点: 加载完成后带子节点展开
	s2 := treeSelectModel(WithTreeSelectLoadData(func(n *TreeNode, done func([]*TreeNode)) {}),
		WithTreeSelectNodes([]*TreeNode{{Value: "a"}}))
	s2.Expand("a")
	if !s2.loading[s2.nodeOf("a")] {
		t.Fatalf("展开待加载节点应触发加载")
	}
	s2.finishLoad(s2.nodeOf("a"), []*TreeNode{{Value: "a1"}})
	if !s2.IsExpanded("a") || s2.nodeOf("a1") == nil {
		t.Fatalf("加载完成后应展开并索引子节点")
	}
	if got := treeSelectValuesOf(treeSelectRowNodes(s2.visibleRows())); got != "a,a1" {
		t.Fatalf("可见行: %s", got)
	}
}
