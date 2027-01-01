package ui

import (
	"strings"

	"github.com/twgh/xcgui/widget"
	"github.com/twgh/xcgui/xc"
)

// TreeSelect 的数据模型与纯树算法: 不建控件、不碰窗口句柄, 便于单测。
// 单独成文件是因为弹层行按"展开集"拍平、过滤保留祖先、复选三态聚合都是纯数据逻辑;
// registry 里 tree-select 只带本文件 + treeselect.go, 不依赖 tree.go / select.go
// (原生 Tree 是视图不是选择器, 它的项模板只在可见排版时实例化, 放不进按需显示的弹层)。

// TreeNode 树选择的数据节点(对应 antd treeData 的 {value, title, children, disabled, ...})。
// Value 在整棵树内唯一(重复时后者覆盖索引); Title 为空时回落 Value。
type TreeNode struct {
	Value           string
	Title           string
	Icon            string // 可选 16px 前置图标(icons 常量 / 24 网格 path)
	Children        []*TreeNode
	Disabled        bool // 整节点禁用: 不可选 / 不可勾, 子树不参与聚合与搜索命中
	DisableCheckbox bool // 只禁复选框(本节点不可勾, 后代仍参与聚合; 单选标题仍可选)
	Unselectable    bool // 标题不可选只能展开(对应 antd selectable: false), 复选框仍可用
	IsLeaf          bool // 动态加载下的显式叶子: 无 Children 且非 IsLeaf 的节点视为待加载
}

// TreeSelectShowStrategy 复选级联下触发区 chips 的回填策略(对应 showCheckedStrategy)。
// 只影响 chips, 不影响值: 级联模式的值始终是已选叶子集合。
type TreeSelectShowStrategy int32

const (
	TreeSelectShowParent TreeSelectShowStrategy = iota // 全选父级收敛为一个 chip(默认, 同 Cascader)
	TreeSelectShowChild                                // 只列叶子
	TreeSelectShowAll                                  // 全选父级与叶子都列出
)

// TreeSelectExpandAction 点击节点标题时的展开行为(对应 treeExpandAction)。
type TreeSelectExpandAction int32

const (
	TreeSelectExpandNone        TreeSelectExpandAction = iota // 默认: 点标题选中, 只有 chevron 展开
	TreeSelectExpandClick                                     // 有子节点的标题点击 = 展开 / 收起, 叶子才选中
	TreeSelectExpandDoubleClick                               // 单击仍选中, 双击标题展开 / 收起
)

// TreeSelect 几何(逻辑像素)。弹层行同 Select 条目(h-7 = 28), 每级缩进 16(size-4),
// chevron / 复选框 / 节点图标都是 16 的槽位, 槽间 4; chips 同 Select / Cascader。
const (
	treeSelectRowH      int32 = 28
	treeSelectIndent    int32 = 16
	treeSelectPad       int32 = 4
	treeSelectMinW      int32 = 192
	treeSelectMaxH      int32 = 320
	treeSelectEmptyH    int32 = 40
	treeSelectSlot      int32 = 16
	treeSelectGap       int32 = 4
	treeSelectRowPad    int32 = 6 // pl-1.5
	treeSelectCheckHit  int32 = 2 // 复选框 / chevron 命中区左右容差
	treeSelectChipH     int32 = 21
	treeSelectChipsPad  int32 = 4
	treeSelectChipPad   int32 = 6
	treeSelectChipGap   int32 = 4
	treeSelectChipXSz   int32 = 12
	treeSelectChipXHit  int32 = 16
	treeSelectChipTrk   int32 = 30 // 右侧箭头 / 清除钮的默认预留宽
	treeSelectSearchMin int32 = 56 // 多选搜索形态给 Edit 预留的最小输入宽
	treeSelectClearSz   int32 = 24
	treeSelectRadius    int32 = 4 // 复选框圆角
	treeSelectEllipsis        = "…"
)

const treeSelectEmptyText = "没有找到结果。"

// 复选框聚合状态(绘制与回填查表用)。
const (
	treeSelectCheckNone uint8 = iota
	treeSelectCheckChecked
	treeSelectCheckPartial
	treeSelectCheckDisabled
)

// treeSelectRow 弹层里的一行: 一个可见节点(node 为 nil = 空态行)。
type treeSelectRow struct {
	node    *TreeNode
	depth   int32
	hasKids bool
	loading bool // 待加载节点正在加载: chevron 处画旋转图标
	top     int32
	idx     int32
	ele     *widget.Element
}

// treeSelectChip 触发区里的一枚 chip 候选(未截断)。
type treeSelectChip struct {
	label string
	node  *TreeNode
}

// treeSelectChipHit 是触发区里一个 chip 的矩形与移除钮命中块(node 为 nil = 溢出 "+N" 标记)。
type treeSelectChipHit struct {
	label string
	node  *TreeNode
	rc    xc.RECT
	x     xc.RECT
}

// treeSelectLabel 节点显示文字: Title 优先, 为空回落 Value。
func treeSelectLabel(n *TreeNode) string {
	if n == nil {
		return ""
	}
	if n.Title != "" {
		return n.Title
	}
	return n.Value
}

// treeSelectTruncate 按 rune 数截断文字, 超出部分换成省略号(max <= 0 不截断)。
func treeSelectTruncate(s string, max int) string {
	if max <= 0 {
		return s
	}
	rs := []rune(s)
	if len(rs) <= max {
		return s
	}
	return string(rs[:max]) + treeSelectEllipsis
}

// ===== 索引 / 节点形态 =====

// indexNodes 重建全树索引: 值 → 节点、节点 → 父节点、节点 → 深度。重复 Value 后者覆盖。
// 动态加载写入 Children 后也要重跑一次。
func (s *TreeSelect) indexNodes() {
	s.byValue = make(map[string]*TreeNode)
	s.parentOf = make(map[*TreeNode]*TreeNode)
	s.depthOf = make(map[*TreeNode]int32)
	var walk func(list []*TreeNode, parent *TreeNode, depth int32)
	walk = func(list []*TreeNode, parent *TreeNode, depth int32) {
		for _, n := range list {
			if n == nil {
				continue
			}
			if n.Value != "" {
				s.byValue[n.Value] = n
			}
			s.parentOf[n] = parent
			s.depthOf[n] = depth
			walk(n.Children, n, depth+1)
		}
	}
	walk(s.nodes, nil, 0)
}

func (s *TreeSelect) nodeOf(v string) *TreeNode {
	if s == nil || v == "" {
		return nil
	}
	return s.byValue[v]
}

// pendingLoad 节点是否"待加载": 配了 LoadData、没有 Children、又没声明 IsLeaf。
func (s *TreeSelect) pendingLoad(n *TreeNode) bool {
	return n != nil && len(n.Children) == 0 && s.loadData != nil && !n.IsLeaf
}

// hasKids 节点是否有(或将要有)子节点: 决定画不画 chevron、能不能展开。
func (s *TreeSelect) hasKids(n *TreeNode) bool {
	return n != nil && (len(n.Children) > 0 || s.pendingLoad(n))
}

// ancestors 返回节点的祖先链(自顶向下, 不含自身)。
func (s *TreeSelect) ancestors(n *TreeNode) []*TreeNode {
	var chain []*TreeNode
	for p := s.parentOf[n]; p != nil; p = s.parentOf[p] {
		chain = append([]*TreeNode{p}, chain...)
	}
	return chain
}

// walkEnabled 前序遍历可选子树(跳过禁用节点及其整棵子树, 同 Cascader 的聚合口径)。
func (s *TreeSelect) walkEnabled(visit func(n *TreeNode)) {
	var walk func(list []*TreeNode)
	walk = func(list []*TreeNode) {
		for _, n := range list {
			if n == nil || n.Disabled {
				continue
			}
			visit(n)
			walk(n.Children)
		}
	}
	walk(s.nodes)
}

// effectivelyDisabled 节点或其任一祖先被禁用: 禁用是整棵子树的事(父级禁用后子节点
// 自己的 Disabled 标志还是 false, 只看自身会让禁用子树里的节点照常可选 / 可勾)。
func (s *TreeSelect) effectivelyDisabled(n *TreeNode) bool {
	for p := n; p != nil; p = s.parentOf[p] {
		if p.Disabled {
			return true
		}
	}
	return false
}

// selectable 节点标题能否被选中(单选 / 普通多选): 未(被)禁用、未声明 Unselectable。
func (s *TreeSelect) selectable(n *TreeNode) bool {
	return n != nil && !s.effectivelyDisabled(n) && !n.Unselectable
}

// checkableNode 节点本身能否勾选: 未(被)禁用且复选框未禁。
func (s *TreeSelect) checkableNode(n *TreeNode) bool {
	return n != nil && !s.effectivelyDisabled(n) && !n.DisableCheckbox
}

// enabledLeaves 节点下全部可勾选的叶子(禁用节点的整棵子树不参与; 禁复选框的中间节点
// 只跳过它自己, 后代照常参与)。节点自身是可勾选的叶子时返回 [n]。
func (s *TreeSelect) enabledLeaves(n *TreeNode) []*TreeNode {
	if n == nil || n.Disabled {
		return nil
	}
	if !s.hasKids(n) {
		if n.DisableCheckbox {
			return nil
		}
		return []*TreeNode{n}
	}
	var out []*TreeNode
	for _, c := range n.Children {
		out = append(out, s.enabledLeaves(c)...)
	}
	return out
}

// ===== 展开集 =====

// expandTo 展开节点的全部祖先(让节点可见), 返回展开集是否有变化。
func (s *TreeSelect) expandTo(n *TreeNode) bool {
	changed := false
	for _, a := range s.ancestors(n) {
		if s.hasKids(a) && !s.expanded[a.Value] {
			s.expanded[a.Value] = true
			changed = true
		}
	}
	return changed
}

// ExpandedKeys 已展开的节点值(树序, 只含有子节点的)。
func (s *TreeSelect) ExpandedKeys() []string {
	if s == nil {
		return nil
	}
	var keys []string
	var walk func(list []*TreeNode)
	walk = func(list []*TreeNode) {
		for _, n := range list {
			if n == nil {
				continue
			}
			if s.hasKids(n) && s.expanded[n.Value] {
				keys = append(keys, n.Value)
			}
			walk(n.Children)
		}
	}
	walk(s.nodes)
	return keys
}

// IsExpanded 报告节点是否展开(待加载且已请求展开的节点也算)。
func (s *TreeSelect) IsExpanded(v string) bool { return s != nil && s.expanded[v] }

// Expand 展开节点(待加载节点触发 LoadData, 加载完成后展开; 不触发 OnExpand)。
func (s *TreeSelect) Expand(v string) *TreeSelect { return s.setExpanded(v, true, false) }

// Collapse 收起节点(不触发 OnExpand)。
func (s *TreeSelect) Collapse(v string) *TreeSelect { return s.setExpanded(v, false, false) }

// setExpanded 展开 / 收起节点; byUser 为真时触发 OnExpand(只对用户操作回调)。
func (s *TreeSelect) setExpanded(v string, on, byUser bool) *TreeSelect {
	if s == nil {
		return s
	}
	n := s.nodeOf(v)
	if n == nil || !s.hasKids(n) {
		return s
	}
	if on && s.pendingLoad(n) {
		s.requestLoad(n, true, false)
		return s
	}
	if s.expanded[v] == on {
		return s
	}
	s.expanded[v] = on
	s.notifyExpand(byUser)
	s.refreshRows()
	return s
}

// ExpandAll 展开全部有子节点的节点(待加载的节点没有子节点可展开, 不触发加载; 不触发 OnExpand)。
func (s *TreeSelect) ExpandAll() *TreeSelect { return s.setAllExpanded(true) }

// CollapseAll 收起全部节点(不触发 OnExpand)。
func (s *TreeSelect) CollapseAll() *TreeSelect { return s.setAllExpanded(false) }

func (s *TreeSelect) setAllExpanded(on bool) *TreeSelect {
	if s == nil {
		return s
	}
	var walk func(list []*TreeNode)
	walk = func(list []*TreeNode) {
		for _, n := range list {
			if n == nil {
				continue
			}
			if len(n.Children) > 0 {
				s.expanded[n.Value] = on
			}
			walk(n.Children)
		}
	}
	walk(s.nodes)
	s.notifyExpand(false)
	s.refreshRows()
	return s
}

// toggleExpand 用户点 chevron / 双击 / 键盘展开: 切换节点展开状态并回调 OnExpand。
func (s *TreeSelect) toggleExpand(n *TreeNode) {
	if s == nil || n == nil || !s.hasKids(n) {
		return
	}
	if s.filtering() {
		return // 搜索中整棵过滤树都是展开的, chevron 不响应
	}
	s.setExpanded(n.Value, !s.expanded[n.Value], true)
}

// notifyExpand 广播展开集(树序)。
func (s *TreeSelect) notifyExpand(byUser bool) {
	if s == nil || !byUser || len(s.expands) == 0 {
		return
	}
	keys := s.ExpandedKeys()
	for _, fn := range s.expands {
		fn(keys)
	}
}

// ===== 过滤 =====

// filtering 当前是否处于过滤态(搜索词去空白后非空)。
func (s *TreeSelect) filtering() bool {
	return s != nil && strings.TrimSpace(s.searchQuery) != ""
}

// filteredNodes 过滤后要显示的节点集合: 命中节点 + 其全部祖先(禁用节点及其子树不命中,
// 与 Cascader 搜索口径一致)。关闭内置过滤时整棵树都在集合里。
func (s *TreeSelect) filteredNodes() map[*TreeNode]bool {
	qRaw := s.searchQuery
	q := strings.ToLower(strings.TrimSpace(qRaw))
	kept := make(map[*TreeNode]bool)
	var walk func(list []*TreeNode) bool
	walk = func(list []*TreeNode) bool {
		any := false
		for _, n := range list {
			if n == nil {
				continue
			}
			if s.filterOff {
				kept[n] = true
				walk(n.Children)
				any = true
				continue
			}
			if n.Disabled {
				continue
			}
			hit := s.matchNode(n, qRaw, q)
			if walk(n.Children) {
				hit = true
			}
			if hit {
				kept[n] = true
				any = true
			}
		}
		return any
	}
	walk(s.nodes)
	return kept
}

// matchNode 单个节点是否匹配搜索词(自定义过滤 / 限定字段, 默认 Title 与 Value 都不区分大小写包含)。
func (s *TreeSelect) matchNode(n *TreeNode, raw, q string) bool {
	if s.filterFn != nil {
		return s.filterFn(raw, n)
	}
	fields := s.filterProps
	if len(fields) == 0 {
		fields = []string{"title", "value"}
	}
	for _, f := range fields {
		var v string
		switch strings.ToLower(strings.TrimSpace(f)) {
		case "value":
			v = n.Value
		default:
			v = treeSelectLabel(n)
		}
		if strings.Contains(strings.ToLower(v), q) {
			return true
		}
	}
	return false
}

// ===== 可见行 =====

// newRow 造一个节点的行(loading 是造行时的快照, 之后由 setRowLoading 维护)。
func (s *TreeSelect) newRow(n *TreeNode, depth int32) *treeSelectRow {
	return &treeSelectRow{node: n, depth: depth, hasKids: s.hasKids(n), loading: s.loading[n]}
}

// visibleRows 按当前展开集(过滤态按过滤集, 全部展开)拍平可见节点; 没有可见节点时给一行空态。
func (s *TreeSelect) visibleRows() []*treeSelectRow {
	var rows []*treeSelectRow
	if s.filtering() {
		kept := s.filteredNodes()
		var walk func(list []*TreeNode, depth int32)
		walk = func(list []*TreeNode, depth int32) {
			for _, n := range list {
				if n == nil || !kept[n] {
					continue
				}
				rows = append(rows, s.newRow(n, depth))
				walk(n.Children, depth+1)
			}
		}
		walk(s.nodes, 0)
	} else {
		var walk func(list []*TreeNode, depth int32)
		walk = func(list []*TreeNode, depth int32) {
			for _, n := range list {
				if n == nil {
					continue
				}
				rows = append(rows, s.newRow(n, depth))
				if s.hasKids(n) && s.expanded[n.Value] {
					walk(n.Children, depth+1)
				}
			}
		}
		walk(s.nodes, 0)
	}
	if len(rows) == 0 {
		rows = append(rows, &treeSelectRow{})
	}
	y := int32(0)
	for i, r := range rows {
		r.idx = int32(i)
		r.top = y
		y += treeSelectRowHeight(r)
	}
	return rows
}

// rowHeight 行占位高。
func treeSelectRowHeight(r *treeSelectRow) int32 {
	if r.node == nil {
		return treeSelectEmptyH
	}
	return treeSelectRowH
}

// layoutRows 计算各行 top(滚动内容坐标系)。
func (s *TreeSelect) layoutRows() {
	y := int32(0)
	for _, r := range s.flat {
		r.top = y
		y += treeSelectRowHeight(r)
	}
}

// contentHeight 全部可见行的内容总高(不含 p-1)。
func (s *TreeSelect) contentHeight() int32 {
	h := int32(0)
	for _, r := range s.flat {
		h += treeSelectRowHeight(r)
	}
	return h
}

// rowOf 按节点找可见行(不可见返回 nil)。
func (s *TreeSelect) rowOf(n *TreeNode) *treeSelectRow {
	if s == nil || n == nil {
		return nil
	}
	for _, r := range s.flat {
		if r.node == n {
			return r
		}
	}
	return nil
}

// rowVisible 节点当前是否在可见行里。
func (s *TreeSelect) rowVisible(n *TreeNode) bool { return s.rowOf(n) != nil }

// ===== 勾选聚合 =====

// rebuildCheckStates 按勾选表算每个节点的复选框状态(全选 / 半选 / 未选 / 禁用)供绘制与回填查表。
// 级联模式: 父节点 = 全部可选叶子都勾上 → 全选(并把父节点记进勾选表), 部分 → 半选,
// 没有 → 未选; 没有可选叶子的父节点置灰; 待加载分支保持未选且让祖先不能算全选(同 Cascader)。
// strictly: 每个节点只看自己, 不聚合。
func (s *TreeSelect) rebuildCheckStates() {
	s.checkState = make(map[*TreeNode]uint8)
	if !s.checkable {
		return
	}
	if s.strict {
		var walk func(list []*TreeNode)
		walk = func(list []*TreeNode) {
			for _, n := range list {
				if n == nil {
					continue
				}
				switch {
				case n.Disabled || n.DisableCheckbox:
					s.checkState[n] = treeSelectCheckDisabled
				case s.checked[n]:
					s.checkState[n] = treeSelectCheckChecked
				default:
					s.checkState[n] = treeSelectCheckNone
				}
				walk(n.Children)
			}
		}
		walk(s.nodes)
		return
	}
	var walk func(n *TreeNode) (total, hit int, unknown bool)
	walk = func(n *TreeNode) (int, int, bool) {
		if n == nil {
			return 0, 0, false
		}
		if n.Disabled {
			s.checkState[n] = treeSelectCheckDisabled
			return 0, 0, false
		}
		if n.DisableCheckbox && !s.hasKids(n) {
			s.checkState[n] = treeSelectCheckDisabled
			return 0, 0, false
		}
		if s.pendingLoad(n) {
			// 还不知道有没有可选后代: 复选框保持未选、不禁用, 祖先因此不能算全选
			s.checkState[n] = treeSelectCheckNone
			return 0, 0, true
		}
		if !s.hasKids(n) {
			if s.checked[n] {
				s.checkState[n] = treeSelectCheckChecked
				return 1, 1, false
			}
			s.checkState[n] = treeSelectCheckNone
			return 1, 0, false
		}
		total, hit, unknown := 0, 0, false
		for _, c := range n.Children {
			t, h, u := walk(c)
			total += t
			hit += h
			unknown = unknown || u
		}
		delete(s.checked, n)
		switch {
		case total == 0 && !unknown:
			s.checkState[n] = treeSelectCheckDisabled
		case unknown:
			if hit == 0 {
				s.checkState[n] = treeSelectCheckNone
			} else {
				s.checkState[n] = treeSelectCheckPartial
			}
		case hit == 0:
			s.checkState[n] = treeSelectCheckNone
		case hit == total:
			s.checkState[n] = treeSelectCheckChecked
			if !n.DisableCheckbox {
				s.checked[n] = true
			}
		default:
			s.checkState[n] = treeSelectCheckPartial
		}
		if n.DisableCheckbox {
			s.checkState[n] = treeSelectCheckDisabled
		}
		return total, hit, unknown
	}
	for _, n := range s.nodes {
		walk(n)
	}
}

// checkStateOf 复选框状态(非复选模式恒为未选)。
func (s *TreeSelect) checkStateOf(n *TreeNode) uint8 {
	if s == nil || n == nil || !s.checkable {
		return treeSelectCheckNone
	}
	return s.checkState[n]
}

// checkedLeaves 级联模式的值 = 已勾选叶子(树序, 跳过禁用子树)。
func (s *TreeSelect) checkedLeaves() []*TreeNode {
	var out []*TreeNode
	s.walkEnabled(func(n *TreeNode) {
		if !s.hasKids(n) && s.checked[n] {
			out = append(out, n)
		}
	})
	return out
}

// checkedNodesStrict strictly 模式的值 = 已勾选节点(树序, 跳过禁用子树)。
func (s *TreeSelect) checkedNodesStrict() []*TreeNode {
	var out []*TreeNode
	s.walkEnabled(func(n *TreeNode) {
		if s.checked[n] {
			out = append(out, n)
		}
	})
	return out
}

// withinMax 再增加 add 个值是否仍在 maxCount 内(<= 0 不限)。
func (s *TreeSelect) withinMax(add int) bool {
	if s.maxCount <= 0 {
		return true
	}
	return len(s.SelectedNodes())+add <= s.maxCount
}

// checkAllowed 节点当前能否切换勾选: 本身可勾, 且(已有勾选内容可取消, 或新增值不超 maxCount)。
func (s *TreeSelect) checkAllowed(n *TreeNode) bool {
	if s == nil || !s.checkableNode(n) {
		return false
	}
	if s.maxCount <= 0 || s.pendingLoad(n) {
		return true
	}
	if s.strict {
		return s.checked[n] || s.withinMax(1)
	}
	switch s.checkState[n] {
	case treeSelectCheckChecked, treeSelectCheckPartial:
		return true
	}
	add := 0
	for _, l := range s.enabledLeaves(n) {
		if !s.checked[l] {
			add++
		}
	}
	return add == 0 || s.withinMax(add)
}

// toggleCheck 切换节点勾选(复选模式)。级联下父节点作用于全部可选叶子(已全选则全取消,
// 否则全勾选; 会超过 maxCount 时整次不生效); 待加载节点先加载, 回来后再按结果勾选。
// 返回状态是否变化(变化时已发 OnSelect / OnChange)。
func (s *TreeSelect) toggleCheck(n *TreeNode) bool {
	if s == nil || !s.checkable || n == nil || !s.checkableNode(n) || !s.checkAllowed(n) {
		return false
	}
	if s.pendingLoad(n) {
		s.requestLoad(n, false, true)
		return false
	}
	if s.strict {
		wasChecked := s.checked[n]
		if wasChecked {
			delete(s.checked, n)
		} else {
			s.checked[n] = true
		}
		s.afterCheckChange(n)
		s.emitSelect(n, !wasChecked)
		s.emitChange()
		return true
	}
	leaves := s.enabledLeaves(n)
	if len(leaves) == 0 {
		return false
	}
	all := true
	add := 0
	for _, l := range leaves {
		if s.checked[l] {
			continue
		}
		all = false
		add++
	}
	if !all && !s.withinMax(add) {
		return false // 半选 / 未选父级补齐会超过 maxCount: 整次不生效(取消总是允许)
	}
	for _, l := range leaves {
		if all {
			delete(s.checked, l)
		} else {
			s.checked[l] = true
		}
	}
	s.afterCheckChange(n)
	s.emitSelect(n, !all)
	s.emitChange()
	return true
}

// uncheck 取消节点下的全部勾选(chip × / Backspace); 返回是否有变化。
func (s *TreeSelect) uncheck(n *TreeNode, notify bool) bool {
	if s == nil || !s.checkable || n == nil {
		return false
	}
	changed := false
	if s.strict {
		changed = s.checked[n]
		delete(s.checked, n)
	} else {
		for _, l := range s.enabledLeaves(n) {
			if s.checked[l] {
				changed = true
			}
			delete(s.checked, l)
		}
	}
	if !changed {
		return false
	}
	s.afterCheckChange(n)
	if notify {
		s.emitSelect(n, false)
		s.emitChange()
	}
	return true
}

// afterCheckChange 勾选变化后的统一收尾: 重建状态表、过滤态按 autoClearSearch 清词回到完整树
// (展开集带上本次节点, 让它在清词后仍可见)、刷新弹层与触发区。
func (s *TreeSelect) afterCheckChange(n *TreeNode) {
	if s == nil {
		return
	}
	s.rebuildCheckStates()
	if s.filtering() && s.autoClearSearch {
		s.expandTo(n)
		s.clearSearchText()
	}
	s.afterModelChange()
}

// chipLabel chip 文字: 触发区格式化 + MaxTagTextLength 截断。
func (s *TreeSelect) chipLabel(n *TreeNode) string {
	return treeSelectTruncate(s.displayText(n), s.maxTagLen)
}

// chipEntries 触发区全部 chip(未截断)。级联模式按回填策略: ShowParent 下全选父级收敛为
// 一个 chip, ShowChild 只列叶子, ShowAll 父子都列, 均树序; strictly / 普通多选按值的顺序逐个。
func (s *TreeSelect) chipEntries() []treeSelectChip {
	if s == nil || !s.multiple {
		return nil
	}
	var out []treeSelectChip
	if s.checkable && !s.strict && s.strategy != TreeSelectShowChild {
		var walk func(list []*TreeNode)
		walk = func(list []*TreeNode) {
			for _, c := range list {
				if c == nil || c.Disabled {
					continue
				}
				if s.checkState[c] == treeSelectCheckChecked && !c.DisableCheckbox {
					out = append(out, treeSelectChip{label: s.chipLabel(c), node: c})
					if s.strategy == TreeSelectShowParent {
						continue // 后代必然全选, 不再逐个列出
					}
				}
				walk(c.Children)
			}
		}
		walk(s.nodes)
		return out
	}
	for _, n := range s.SelectedNodes() {
		out = append(out, treeSelectChip{label: s.chipLabel(n), node: n})
	}
	return out
}

// ===== 可见行上的导航判定 =====

// canAct 在节点上按 Enter / Space 能否改变值(单选 / 普通多选 = 可选且不超 maxCount; 复选 = 可勾)。
func (s *TreeSelect) canAct(n *TreeNode) bool {
	if s == nil || n == nil || s.readOnly {
		return false
	}
	if s.checkable {
		return s.checkAllowed(n)
	}
	if !s.selectable(n) {
		return false
	}
	if s.multiple && !s.isSelected(n) && !s.withinMax(1) {
		return false
	}
	return true
}

// rowBlocked 行是否按禁用态渲染(节点(被)禁用, 或达到 maxCount 后不可再选 / 勾)。
func (s *TreeSelect) rowBlocked(n *TreeNode) bool {
	if n == nil || s.effectivelyDisabled(n) {
		return true
	}
	if !s.multiple || s.maxCount <= 0 {
		return false
	}
	if s.checkable {
		return !s.checkAllowed(n)
	}
	return !s.selectable(n) || (!s.isSelected(n) && !s.withinMax(1))
}

// rowNavigable 键盘高亮能否落在行上: 跳过禁用 / 超限; 不可选但有子节点的节点仍可达(用 → / Enter 展开)。
func (s *TreeSelect) rowNavigable(n *TreeNode) bool {
	if n == nil || s.effectivelyDisabled(n) {
		return false
	}
	if s.canAct(n) {
		return true
	}
	if s.readOnly {
		return true // 只读: 全树可浏览
	}
	return !s.selectable(n) && s.hasKids(n)
}

// firstNavigable 从下标 from 起按 dir(+1/-1)找第一个可导航的行。
func (s *TreeSelect) firstNavigable(from int32, dir int32) *TreeNode {
	for i := from; i >= 0 && i < int32(len(s.flat)); i += dir {
		if s.rowNavigable(s.flat[i].node) {
			return s.flat[i].node
		}
	}
	return nil
}

// initialActive 打开时的初始高亮: 已选节点优先(单选 / 首个可见已选), 否则首个可导航行。
func (s *TreeSelect) initialActive() *TreeNode {
	for _, n := range s.SelectedNodes() {
		if s.rowNavigable(n) {
			return n
		}
	}
	return s.firstNavigable(0, 1)
}

// reconcileActive 行集变化后校正高亮: 当前高亮不可见时落到首个可导航行。
func (s *TreeSelect) reconcileActive() {
	if s.active != nil && s.rowVisible(s.active) {
		return
	}
	s.active = s.firstNavigable(0, 1)
}

// moveActive 按上下顺序移动高亮(跳过不可导航的行); 到边界时保持当前高亮不动。
func (s *TreeSelect) moveActive(dir int32) *TreeNode {
	cur := s.rowOf(s.active)
	start := int32(-1)
	if dir < 0 {
		start = int32(len(s.flat))
	}
	if cur != nil {
		start = cur.idx
	}
	if n := s.firstNavigable(start+dir, dir); n != nil {
		return n
	}
	return s.active
}
