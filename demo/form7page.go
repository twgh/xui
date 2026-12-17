package main

import (
	"strings"

	"github.com/twgh/xcgui/widget"
	"github.com/twgh/xui"
	ui "github.com/twgh/xui/components"
)

// ===== 页 11: 表单7(级联选择 Cascader) =====

func buildForm7Page(body *widget.LayoutEle) {
	r := row(body.Handle, 0, gap)
	colL := xui.VStack(r.Handle, 1, gap)
	colR := xui.VStack(r.Handle, 1, gap)
	nodes := cascaderDemoNodes()

	// ---- 左列: 基本用法 ----
	_, v := autoCard(colL.Handle, 10)
	xui.ItemFill(ui.NewCardTitle(0, 0, 0, "级联选择", v.Handle))
	xui.ItemFill(ui.NewCardDescription(0, 0, 0,
		"单浮层多列: 点父项展开下一列, 叶子提交; 方向键可跨列浏览", v.Handle))

	xui.ItemFill(hint(v.Handle, "基本(点击展开; 有值时悬停触发区显示清除钮)"))
	c1 := ui.NewCascader(0, 0, 0, 0, v.Handle,
		ui.WithCascaderNodes(nodes), ui.WithCascaderPlaceholder("选择省 / 市 / 区"))
	xui.ItemFill(c1)
	c1State := ui.NewLabel(0, 0, 0, 0, "当前值: (空)", v.Handle).SetMuted()
	xui.ItemFill(c1State)
	c1.OnChange(func(path []*ui.CascaderNode, values []string) {
		c1State.SetText("当前值: " + strings.Join(values, " / ")).Redraw(false)
	})

	xui.ItemFill(hint(v.Handle, "默认值(打开时按已选路径恢复列)"))
	c2 := ui.NewCascader(0, 0, 0, 0, v.Handle,
		ui.WithCascaderNodes(nodes),
		ui.WithCascaderValue([]string{"js", "nj", "gl"}),
		ui.WithCascaderPlaceholder("选择省 / 市 / 区"))
	xui.ItemFill(c2)

	xui.ItemFill(hint(v.Handle, "自定义分隔符(默认 \" / \")"))
	c3 := ui.NewCascader(0, 0, 0, 0, v.Handle,
		ui.WithCascaderNodes(nodes),
		ui.WithCascaderValue([]string{"zj", "hz", "xh"}),
		ui.WithCascaderSeparator(" > "))
	xui.ItemFill(c3)

	// ---- 右列: 行为与状态 ----
	_, v2 := autoCard(colR.Handle, 10)
	xui.ItemFill(ui.NewCardTitle(0, 0, 0, "行为与状态", v2.Handle))
	xui.ItemFill(ui.NewCardDescription(0, 0, 0,
		"changeOnSelect / 悬停展开 / 搜索 / 尺寸与校验", v2.Handle))

	xui.ItemFill(hint(v2.Handle, "changeOnSelect(单击父级=淡色临时值, 双击/点外部确认)"))
	c4 := ui.NewCascader(0, 0, 0, 0, v2.Handle,
		ui.WithCascaderNodes(nodes),
		ui.WithCascaderChangeOnSelect(),
		ui.WithCascaderValue([]string{"zj", "hz"}),
		ui.WithCascaderPlaceholder("选择任意层级"))
	xui.ItemFill(c4)
	c4State := ui.NewLabel(0, 0, 0, 0, "当前值: zj / hz", v2.Handle).SetMuted()
	xui.ItemFill(c4State)
	c4.OnChange(func(path []*ui.CascaderNode, values []string) {
		c4State.SetText("当前值: " + strings.Join(values, " / ")).Redraw(false)
	})

	xui.ItemFill(hint(v2.Handle, "悬停展开(只预览列; 点叶子才提交)"))
	c5 := ui.NewCascader(0, 0, 0, 0, v2.Handle,
		ui.WithCascaderNodes(nodes),
		ui.WithCascaderExpandOnHover(),
		ui.WithCascaderPlaceholder("悬停省 / 市 / 区"))
	xui.ItemFill(c5)

	xui.ItemFill(hint(v2.Handle, "搜索(匹配任意一层, 结果平铺完整路径)"))
	c6 := ui.NewCascader(0, 0, 0, 0, v2.Handle,
		ui.WithCascaderNodes(nodes),
		ui.WithCascaderSearch(),
		ui.WithCascaderPlaceholder("搜索省市区"))
	xui.ItemFill(c6)
	c6State := ui.NewLabel(0, 0, 0, 0, "当前值: (空)", v2.Handle).SetMuted()
	xui.ItemFill(c6State)
	c6.OnChange(func(path []*ui.CascaderNode, values []string) {
		c6State.SetText("当前值: " + strings.Join(values, " / ")).Redraw(false)
	})

	xui.ItemFill(hint(v2.Handle, "尺寸与状态: sm / 禁用 / 校验失败 / 只读"))
	stateRow1 := xui.HStack(v2.Handle, 32, 10)
	ui.NewCascader(0, 0, 120, 0, stateRow1.Handle,
		ui.WithCascaderNodes(nodes), ui.WithCascaderSize(ui.SelectSizeSm),
		ui.WithCascaderValue([]string{"js", "sz"}), ui.WithCascaderPlaceholder("sm"))
	ui.NewCascader(0, 0, 150, 0, stateRow1.Handle,
		ui.WithCascaderNodes(nodes), ui.WithCascaderDisabled(),
		ui.WithCascaderValue([]string{"zj", "nb"}))
	stateRow2 := xui.HStack(v2.Handle, 32, 10)
	ui.NewCascader(0, 0, 120, 0, stateRow2.Handle,
		ui.WithCascaderNodes(nodes), ui.WithCascaderInvalid(),
		ui.WithCascaderPlaceholder("无效"))
	ui.NewCascader(0, 0, 150, 0, stateRow2.Handle,
		ui.WithCascaderNodes(nodes), ui.WithCascaderReadOnly(),
		ui.WithCascaderValue([]string{"ah", "hf"}))

	// ---- 第二行: 多选(复选框级联 + 搜索联动 + chips 回填策略) ----
	r2 := row(body.Handle, 0, gap)
	colL2 := xui.VStack(r2.Handle, 1, gap)
	colR2 := xui.VStack(r2.Handle, 1, gap)

	_, v3 := autoCard(colL2.Handle, 10)
	xui.ItemFill(ui.NewCardTitle(0, 0, 0, "多选(Cascader multiple)", v3.Handle))
	xui.ItemFill(ui.NewCardDescription(0, 0, 0,
		"复选框级联 / 半选态 / 值始终是叶子集合 / 搜索联动 / chips 回填", v3.Handle))

	xui.ItemFill(hint(v3.Handle, "多选 + 搜索(勾选后弹层不关; 搜索框为空时 Backspace 删末尾 chip)"))
	c7 := ui.NewCascader(0, 0, 0, 0, v3.Handle,
		ui.WithCascaderNodes(nodes),
		ui.WithCascaderMultiple(),
		ui.WithCascaderSearch(),
		ui.WithCascaderPlaceholder("多选省市区"))
	xui.ItemFill(c7)
	c7State := ui.NewLabel(0, 0, 0, 0, "当前值: (空)", v3.Handle).SetMuted()
	xui.ItemFill(c7State)
	c7.OnValuesChange(func(paths [][]*ui.CascaderNode, values [][]string) {
		items := make([]string, 0, len(values))
		for _, p := range values {
			items = append(items, strings.Join(p, "/"))
		}
		c7State.SetText("当前值: " + strings.Join(items, " ; ")).Redraw(false)
	})

	xui.ItemFill(hint(v3.Handle, "SHOW_CHILD + 最多显示 2 个 chip(其余折叠 +N, × 单个移除)"))
	c8 := ui.NewCascader(0, 0, 0, 0, v3.Handle,
		ui.WithCascaderNodes(nodes),
		ui.WithCascaderMultiple(),
		ui.WithCascaderCheckedStrategy(ui.CascaderShowChild),
		ui.WithCascaderMaxTagCount(2),
		ui.WithCascaderValues([][]string{
			{"zj", "hz", "xh"}, {"zj", "nb", "hs"}, {"js", "nj", "gl"},
		}),
		ui.WithCascaderPlaceholder("多选"))
	xui.ItemFill(c8)

	_, v4 := autoCard(colR2.Handle, 10)
	xui.ItemFill(ui.NewCardTitle(0, 0, 0, "多选行为与策略", v4.Handle))
	xui.ItemFill(ui.NewCardDescription(0, 0, 0,
		"SHOW_PARENT 收敛 / 只读 / 禁用", v4.Handle))

	xui.ItemFill(hint(v4.Handle, "SHOW_PARENT(默认): 全选父级收敛为一个 chip"))
	c9 := ui.NewCascader(0, 0, 0, 0, v4.Handle,
		ui.WithCascaderNodes(nodes),
		ui.WithCascaderMultiple(),
		ui.WithCascaderValues([][]string{{"zj", "hz", "xh"}, {"zj", "nb", "hs"}}),
		ui.WithCascaderPlaceholder("多选"))
	xui.ItemFill(c9)

	xui.ItemFill(hint(v4.Handle, "只读多选(可展开浏览, 勾选与移除 chip 不生效)"))
	c10 := ui.NewCascader(0, 0, 0, 0, v4.Handle,
		ui.WithCascaderNodes(nodes),
		ui.WithCascaderMultiple(),
		ui.WithCascaderReadOnly(),
		ui.WithCascaderValues([][]string{{"js", "sz", "gs"}}),
		ui.WithCascaderPlaceholder("只读"))
	xui.ItemFill(c10)

	xui.ItemFill(hint(v4.Handle, "禁用多选"))
	c11 := ui.NewCascader(0, 0, 0, 0, v4.Handle,
		ui.WithCascaderNodes(nodes),
		ui.WithCascaderMultiple(),
		ui.WithCascaderDisabled(),
		ui.WithCascaderValues([][]string{{"ah", "hf", "ss"}, {"ah", "wh", "jh"}}),
		ui.WithCascaderPlaceholder("禁用"))
	xui.ItemFill(c11)
}

// cascaderDemoNodes 省市区的演示数据(含一个禁用父项 / 禁用叶子)。
func cascaderDemoNodes() []*ui.CascaderNode {
	return []*ui.CascaderNode{
		{Value: "zj", Text: "浙江", Children: []*ui.CascaderNode{
			{Value: "hz", Text: "杭州", Children: []*ui.CascaderNode{
				{Value: "xh", Text: "西湖"},
				{Value: "yh", Text: "余杭"},
				{Value: "sc", Text: "上城"},
			}},
			{Value: "nb", Text: "宁波", Children: []*ui.CascaderNode{
				{Value: "hs", Text: "海曙"},
				{Value: "yz", Text: "鄞州"},
			}},
			{Value: "zs", Text: "舟山(禁用)", Disabled: true, Children: []*ui.CascaderNode{
				{Value: "dh", Text: "定海"},
			}},
		}},
		{Value: "js", Text: "江苏", Children: []*ui.CascaderNode{
			{Value: "nj", Text: "南京", Children: []*ui.CascaderNode{
				{Value: "gl", Text: "鼓楼"},
				{Value: "xw", Text: "玄武"},
			}},
			{Value: "sz", Text: "苏州", Children: []*ui.CascaderNode{
				{Value: "gs", Text: "姑苏"},
				{Value: "gy", Text: "工业园区"},
			}},
		}},
		{Value: "ah", Text: "安徽", Children: []*ui.CascaderNode{
			{Value: "hf", Text: "合肥", Children: []*ui.CascaderNode{
				{Value: "ss", Text: "蜀山"},
				{Value: "bh", Text: "包河"},
			}},
			{Value: "wh", Text: "芜湖", Children: []*ui.CascaderNode{
				{Value: "jh", Text: "镜湖"},
			}},
		}},
		// 广东条目较多, 用于展示长列的列内滚动。
		{Value: "gd", Text: "广东", Children: []*ui.CascaderNode{
			{Value: "gz", Text: "广州"},
			{Value: "sz", Text: "深圳"},
			{Value: "zh", Text: "珠海"},
			{Value: "fs", Text: "佛山"},
			{Value: "hz2", Text: "惠州"},
			{Value: "dg", Text: "东莞"},
			{Value: "zs2", Text: "中山"},
			{Value: "jm", Text: "江门"},
			{Value: "zj2", Text: "湛江"},
			{Value: "mm", Text: "茂名"},
			{Value: "zq", Text: "肇庆"},
			{Value: "st", Text: "汕头"},
			{Value: "cz", Text: "潮州"},
			{Value: "jy", Text: "揭阳"},
			{Value: "qy", Text: "清远"},
			{Value: "sg", Text: "韶关"},
			{Value: "yj", Text: "阳江"},
			{Value: "mz", Text: "梅州"},
		}},
	}
}
