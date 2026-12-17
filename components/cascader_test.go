package ui

import (
	"reflect"
	"testing"

	"github.com/twgh/xui"
)

// 内嵌面板可直接当布局项使用(与触发区形态共用同一套值 / 回调 API)。
var _ xui.Item = (*CascaderPanel)(nil)

func cascaderTestNodes() []*CascaderNode {
	return []*CascaderNode{
		{Value: "zj", Text: "浙江", Children: []*CascaderNode{
			{Value: "hz", Text: "杭州", Children: []*CascaderNode{
				{Value: "xh", Text: "西湖"},
				{Value: "yh", Text: "余杭", Disabled: true},
			}},
			{Value: "nb", Text: "宁波", Children: []*CascaderNode{
				{Value: "hs", Text: "海曙"},
			}},
			{Value: "zs", Text: "舟山", Disabled: true, Children: []*CascaderNode{
				{Value: "dh", Text: "定海"},
			}},
		}},
		{Value: "js", Text: "Jiangsu", Children: []*CascaderNode{
			{Value: "nj", Text: "Nanjing", Children: []*CascaderNode{
				{Value: "gl", Text: "Gulou"},
			}},
		}},
	}
}

func TestCascaderLabel(t *testing.T) {
	if got := cascaderLabel(&CascaderNode{Value: "v"}); got != "v" {
		t.Fatalf("Text 为空时应回落 Value, got %q", got)
	}
	if got := cascaderLabel(&CascaderNode{Value: "v", Text: "文字"}); got != "文字" {
		t.Fatalf("应优先 Text, got %q", got)
	}
	if got := cascaderLabel(nil); got != "" {
		t.Fatalf("nil 应返回空, got %q", got)
	}
}

func TestCascaderResolve(t *testing.T) {
	nodes := cascaderTestNodes()
	path := cascaderResolve(nodes, []string{"zj", "hz", "xh"})
	if len(path) != 3 || path[0].Value != "zj" || path[2].Value != "xh" {
		t.Fatalf("合法路径应逐层解析, got %+v", path)
	}
	if got := cascaderResolve(nodes, []string{"zj", "hz", "nope"}); got != nil {
		t.Fatalf("任一层匹配不上应返回 nil, got %+v", got)
	}
	if got := cascaderResolve(nodes, nil); got != nil {
		t.Fatalf("空路径应返回 nil, got %+v", got)
	}
	if got := cascaderPathValues(path); len(got) != 3 || got[0] != "zj" || got[2] != "xh" {
		t.Fatalf("路径转值不对: %+v", got)
	}
}

func TestCascaderPathEnabled(t *testing.T) {
	nodes := cascaderTestNodes()
	if !cascaderPathEnabled(cascaderResolve(nodes, []string{"zj", "hz", "xh"})) {
		t.Fatal("正常路径应可选")
	}
	if cascaderPathEnabled(cascaderResolve(nodes, []string{"zj", "zs", "dh"})) {
		t.Fatal("祖先禁用时整条路径不可选")
	}
	if cascaderPathEnabled(nil) {
		t.Fatal("空路径不可选")
	}
}

func TestCascaderSearch(t *testing.T) {
	nodes := cascaderTestNodes()

	got := cascaderSearch(nodes, "杭州", 50, false)
	if len(got) != 1 || got[0][len(got[0])-1].Value != "xh" {
		t.Fatalf("匹配父级应返回可选的叶子(跳过禁用项), got %+v", got)
	}

	got = cascaderSearch(nodes, "浙江", 50, false)
	if len(got) != 2 {
		t.Fatalf("匹配顶层应返回全部可选叶子, got %d", len(got))
	}

	// 禁用节点的整棵子树不可选: 既搜不到自己, 也搜不到它的子级。
	if got := cascaderSearch(nodes, "舟山", 50, true); len(got) != 0 {
		t.Fatalf("禁用节点不应出现在搜索结果, got %+v", got)
	}
	if got := cascaderSearch(nodes, "定海", 50, false); len(got) != 0 {
		t.Fatalf("禁用节点的子级不应出现在搜索结果, got %+v", got)
	}

	got = cascaderSearch(nodes, "jiangsu", 50, false)
	if len(got) != 1 || got[0][2].Value != "gl" {
		t.Fatalf("应不区分大小写匹配完整路径, got %+v", got)
	}

	got = cascaderSearch(nodes, "浙江", 2, false)
	if len(got) != 2 {
		t.Fatalf("limit 应生效, got %d", len(got))
	}

	got = cascaderSearch(nodes, "杭州", 50, true)
	if len(got) != 2 || got[0][len(got[0])-1].Value != "hz" {
		t.Fatalf("changeOnSelect 时应额外包含自身匹配的父项, got %+v", got)
	}

	if got := cascaderSearch(nodes, "  ", 50, false); got != nil {
		t.Fatalf("空搜索词应返回 nil, got %+v", got)
	}
	if got := cascaderSearch(nodes, "不存在", 50, false); len(got) != 0 {
		t.Fatalf("无匹配应返回空, got %+v", got)
	}
}

func cascaderMultiTest(t *testing.T, strategy CascaderCheckedStrategy, paths [][]string) *Cascader {
	t.Helper()
	c := &Cascader{
		nodes:           cascaderTestNodes(),
		multiple:        true,
		checkedStrategy: strategy,
		separator:       cascaderDefaultSeparator,
		multiValues:     paths,
		hoverChip:       -1,
	}
	c.syncMulti()
	return c
}

func TestCascaderEnabledLeaves(t *testing.T) {
	nodes := cascaderTestNodes()
	// 浙江下可选叶子: 西湖 / 海曙 (余杭与整棵舟山禁用)
	leaves := cascaderEnabledLeaves(nodes[0])
	var vals []string
	for _, l := range leaves {
		vals = append(vals, l.Value)
	}
	if !reflect.DeepEqual(vals, []string{"xh", "hs"}) {
		t.Fatalf("应跳过禁用叶子与禁用子树, got %v", vals)
	}
	if got := cascaderEnabledLeaves(nodes[0].Children[2]); len(got) != 0 {
		t.Fatalf("禁用父项不应有可选叶子, got %v", got)
	}
	if got := cascaderEnabledLeaves(nil); len(got) != 0 {
		t.Fatalf("nil 节点应返回空, got %v", got)
	}
}

func TestCascaderMultiSync(t *testing.T) {
	// 父级路径展开成其下全部可选叶子, 禁用子树内的路径被丢弃。
	c := cascaderMultiTest(t, CascaderShowParent, [][]string{
		{"zj", "hz"},
		{"zj", "zs", "dh"},
	})
	want := [][]string{{"zj", "hz", "xh"}}
	if got := c.Values(); !reflect.DeepEqual(got, want) {
		t.Fatalf("值应是规范化后的叶子路径, got %v", got)
	}
	if c.checkState[c.nodes[0].Children[1]] != cascaderCheckUnchecked {
		t.Fatal("未选中的叶子应为未选态")
	}
	if c.checkState[c.nodes[0].Children[2]] != cascaderCheckDisabled {
		t.Fatal("禁用节点应为禁用态")
	}
	// 杭州全选 → 杭州 checked, 浙江 partial, 浙江不收敛(还有宁波未选)。
	zj := c.nodes[0]
	hz := zj.Children[0]
	if c.checkState[hz] != cascaderCheckChecked {
		t.Fatal("杭州下可选叶子全选应为全选态")
	}
	if c.checkState[zj] != cascaderCheckPartial {
		t.Fatal("浙江部分选中应为半选态")
	}
	if got := c.Values()[0]; !reflect.DeepEqual(got, []string{"zj", "hz", "xh"}) {
		t.Fatalf("Value 应回落到首条叶子路径, got %v", got)
	}
	if c.FieldValue() != "zj/hz/xh" {
		t.Fatalf("FieldValue 多选应以 / 连接路径, got %q", c.FieldValue())
	}
}

func TestCascaderMultiCheckedStrategy(t *testing.T) {
	// 选满浙江下全部可选叶子: SHOW_PARENT 收敛成一个 "浙江" chip。
	paths := [][]string{{"zj", "hz", "xh"}, {"zj", "nb", "hs"}}
	c := cascaderMultiTest(t, CascaderShowParent, paths)
	chips := c.chipEntries()
	var labels []string
	for _, ch := range chips {
		labels = append(labels, ch.label)
	}
	if !reflect.DeepEqual(labels, []string{"浙江"}) {
		t.Fatalf("浙江全选应整体收敛为一个 chip, got %v", labels)
	}

	c2 := cascaderMultiTest(t, CascaderShowChild, paths)
	chips = c2.chipEntries()
	labels = labels[:0]
	for _, ch := range chips {
		labels = append(labels, ch.label)
	}
	if !reflect.DeepEqual(labels, []string{"浙江 / 杭州 / 西湖", "浙江 / 宁波 / 海曙"}) {
		t.Fatalf("SHOW_CHILD 应逐个叶子列出, got %v", labels)
	}
}

func TestCascaderMultiPartialAndCustomLabel(t *testing.T) {
	// A 下有两个可选叶子 B / C: 只选 B 时 A 半选, SHOW_PARENT 不收敛, 显示叶子路径。
	nodes := []*CascaderNode{{Value: "a", Text: "A", Children: []*CascaderNode{
		{Value: "b", Text: "B"},
		{Value: "c", Text: "C"},
	}}}
	c := &Cascader{
		nodes: nodes, multiple: true, checkedStrategy: CascaderShowParent,
		separator: cascaderDefaultSeparator, multiValues: [][]string{{"a", "b"}}, hoverChip: -1,
	}
	c.syncMulti()
	chips := c.chipEntries()
	if len(chips) != 1 || chips[0].label != "A / B" {
		t.Fatalf("部分选中不应收敛父级, got %+v", chips)
	}
	c.displayText = func(path []*CascaderNode) string {
		return cascaderLabel(path[len(path)-1])
	}
	if got := c.chipEntries()[0].label; got != "B" {
		t.Fatalf("chip 文字应走 displayText, got %q", got)
	}
	// 只选浙江 / 杭州 / 西湖: 杭州下只剩这个可选叶子(余杭禁用), 杭州收敛但浙江仍是半选。
	c2 := cascaderMultiTest(t, CascaderShowParent, [][]string{{"zj", "hz", "xh"}})
	chips = c2.chipEntries()
	if len(chips) != 1 || chips[0].label != "浙江 / 杭州" {
		t.Fatalf("全选的子父级应收敛, 上层半选不收敛, got %+v", chips)
	}
}

func TestCascaderMultiClearAndEmptyField(t *testing.T) {
	c := cascaderMultiTest(t, CascaderShowParent, nil)
	if len(c.Values()) != 0 || len(c.chipEntries()) != 0 || c.triggerHasValue() {
		t.Fatalf("空值不应有 chip: %v", c.Values())
	}
	if c.FieldValue() != "" {
		t.Fatalf("空值 FieldValue 应为空, got %q", c.FieldValue())
	}
}

func TestCascaderSyncActiveToPath(t *testing.T) {
	nodes := cascaderTestNodes()
	c := &Cascader{nodes: nodes}
	path := cascaderResolve(nodes, []string{"js", "nj", "gl"})
	c.syncActiveToPath(path)
	if !reflect.DeepEqual(c.active, []int32{1, 0, 0}) {
		t.Fatalf("active 应指向已选路径各层下标, got %v", c.active)
	}
	if len(c.chain) != 2 || c.chain[0] != nodes[1] || c.chain[1] != nodes[1].Children[0] {
		t.Fatalf("chain 应为已选路径的祖先链, got %+v", c.chain)
	}
	if c.curDepth != 2 {
		t.Fatalf("curDepth 应落在末节点, got %d", c.curDepth)
	}
}

func TestCascaderDynamicLoadLeaf(t *testing.T) {
	c := &Cascader{loadData: func([]*CascaderNode, func([]*CascaderNode)) {}}
	root := &CascaderNode{Value: "a"}
	if c.nodeIsLeaf(root) {
		t.Fatal("LoadData 下未加载且未标 IsLeaf 的节点应视为非叶子")
	}
	if !c.nodeIsLeaf(&CascaderNode{Value: "b", IsLeaf: true}) {
		t.Fatal("IsLeaf=true 应为叶子")
	}
	parent := &CascaderNode{Value: "p", Children: []*CascaderNode{{Value: "c", IsLeaf: true}}}
	if c.nodeIsLeaf(parent) {
		t.Fatal("有 Children 应为非叶子")
	}
	c.loaded = map[*cascaderNode]bool{root: true}
	if !c.nodeIsLeaf(root) {
		t.Fatal("已回调 done 且仍无 Children 的节点应按叶子处理")
	}
	// 未配置 LoadData 时无 Children 即叶子(原静态树行为)。
	static := &Cascader{}
	if !static.nodeIsLeaf(root) {
		t.Fatal("静态树无 Children 应为叶子")
	}

	// enabledLeaves 跳过未加载的动态子树, 只收已知的叶子与已加载的叶子。
	c = &Cascader{loadData: func([]*CascaderNode, func([]*CascaderNode)) {}}
	n := &CascaderNode{Value: "p", Children: []*CascaderNode{
		{Value: "x", IsLeaf: true},
		{Value: "y"},
	}}
	got := c.enabledLeaves(n)
	if len(got) != 1 || got[0].Value != "x" {
		t.Fatalf("可选叶子应跳过未加载节点, got %+v", got)
	}
	c.loaded = map[*cascaderNode]bool{n.Children[1]: true}
	got = c.enabledLeaves(n)
	if len(got) != 2 {
		t.Fatalf("已加载且无下级的节点应算可选叶子, got %d", len(got))
	}
}

func TestCascaderLoadDataDisablesSearch(t *testing.T) {
	c := newCascaderBase(
		WithCascaderNodes(cascaderTestNodes()),
		WithCascaderSearch(),
		WithCascaderLoadData(func([]*CascaderNode, func([]*CascaderNode)) {}),
	)
	if c.search {
		t.Fatal("同时配置 LoadData 与 Search 时搜索应关闭")
	}
	c2 := newCascaderBase(WithCascaderNodes(cascaderTestNodes()), WithCascaderSearch())
	if !c2.search {
		t.Fatal("未配置 LoadData 时搜索应保留")
	}
}

func TestCascaderDynamicMultiUnloadedUnchecked(t *testing.T) {
	// 多选 + 动态加载: 未加载节点不算可选叶子, 复选框保持未选而不是禁用。
	nodes := []*CascaderNode{{Value: "zj", Text: "浙江"}}
	c := &Cascader{
		nodes:     nodes,
		multiple:  true,
		loadData:  func([]*CascaderNode, func([]*CascaderNode)) {},
		separator: cascaderDefaultSeparator,
		hoverChip: -1,
	}
	c.syncMulti()
	if c.checkState[nodes[0]] != cascaderCheckUnchecked {
		t.Fatalf("未加载节点复选框应为未选态, got %d", c.checkState[nodes[0]])
	}
	if leaves := c.enabledLeaves(nodes[0]); len(leaves) != 0 {
		t.Fatalf("未加载节点不应贡献可选叶子, got %+v", leaves)
	}
}
