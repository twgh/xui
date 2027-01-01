package main

import (
	"strings"
	"time"

	"github.com/twgh/xcgui/widget"
	"github.com/twgh/xui"
	ui "github.com/twgh/xui/components"
	"github.com/twgh/xui/icons"
)

// ===== 页 12: 表单8(树选择 TreeSelect) =====

func buildForm8Page(body *widget.LayoutEle) {
	r := row(body.Handle, 0, gap)
	colL := xui.VStack(r.Handle, 1, gap)
	colR := xui.VStack(r.Handle, 1, gap)
	nodes := treeSelectDemoNodes()

	// ---- 左列: 单选 ----
	_, v := autoCard(colL.Handle, 10)
	xui.ItemFill(ui.NewCardTitle(0, 0, 0, "树选择", v.Handle))
	xui.ItemFill(ui.NewCardDescription(0, 0, 0,
		"弹层是一棵可展开 / 收起的树: 点标题选中并关闭, 点 chevron 展开; 父节点也能选", v.Handle))

	xui.ItemFill(hint(v.Handle, "基本(打开时自动展开已选节点的祖先; 有值时悬停触发区显示清除钮)"))
	t1 := ui.NewTreeSelect(0, 0, 0, 0, v.Handle,
		ui.WithTreeSelectNodes(nodes), ui.WithTreeSelectClear(),
		ui.WithTreeSelectPlaceholder("选择文件 / 目录"))
	xui.ItemFill(t1)
	t1State := ui.NewLabel(0, 0, 0, 0, "当前值: (空)", v.Handle).SetMuted()
	xui.ItemFill(t1State)
	t1.OnChange(func(ns []*ui.TreeNode, values []string) {
		t1State.SetText("当前值: " + strings.Join(values, ", ")).Redraw(false)
	})

	xui.ItemFill(hint(v.Handle, "默认展开指定节点 / 自定义显示文字(触发区带图标)"))
	t2 := ui.NewTreeSelect(0, 0, 0, 0, v.Handle,
		ui.WithTreeSelectNodes(nodes),
		ui.WithTreeSelectDefaultExpandedKeys("src", "src/components"),
		ui.WithTreeSelectValue("select.tsx"),
		ui.WithTreeSelectDisplayText(func(n *ui.TreeNode) string { return "文件 · " + n.Title }))
	xui.ItemFill(t2)

	xui.ItemFill(hint(v.Handle, "ExpandActionClick: 有子节点的标题点击 = 展开 / 收起, 只有叶子能选"))
	t3 := ui.NewTreeSelect(0, 0, 0, 0, v.Handle,
		ui.WithTreeSelectNodes(nodes),
		ui.WithTreeSelectExpandAction(ui.TreeSelectExpandClick),
		ui.WithTreeSelectPlaceholder("只有叶子能选"))
	xui.ItemFill(t3)

	// ---- 右列: 多选与复选 ----
	_, v2 := autoCard(colR.Handle, 10)
	xui.ItemFill(ui.NewCardTitle(0, 0, 0, "多选与复选", v2.Handle))
	xui.ItemFill(ui.NewCardDescription(0, 0, 0,
		"普通多选节点互不关联; 复选模式父子级联、值 = 已选叶子集合", v2.Handle))

	xui.ItemFill(hint(v2.Handle, "普通多选(默认开搜索; 搜索词为空时 Backspace 删末尾 chip)"))
	t4 := ui.NewTreeSelect(0, 0, 0, 0, v2.Handle,
		ui.WithTreeSelectNodes(nodes),
		ui.WithTreeSelectMultiple(),
		ui.WithTreeSelectValues("select.tsx", "README.md"),
		ui.WithTreeSelectClear(),
		ui.WithTreeSelectPlaceholder("多选"))
	xui.ItemFill(t4)
	t4State := ui.NewLabel(0, 0, 0, 0, "当前值: select.tsx, README.md", v2.Handle).SetMuted()
	xui.ItemFill(t4State)
	t4.OnChange(func(ns []*ui.TreeNode, values []string) {
		t4State.SetText("当前值: " + strings.Join(values, ", ")).Redraw(false)
	})

	xui.ItemFill(hint(v2.Handle, "复选级联 + 三态(ShowParent 默认: 全选父级收敛为一个 chip; 搜索联动勾选)"))
	t5 := ui.NewTreeSelect(0, 0, 0, 0, v2.Handle,
		ui.WithTreeSelectNodes(nodes),
		ui.WithTreeSelectCheckable(),
		ui.WithTreeSelectValues("src/components", "intro.md"),
		ui.WithTreeSelectClear(),
		ui.WithTreeSelectPlaceholder("复选"))
	xui.ItemFill(t5)
	t5State := ui.NewLabel(0, 0, 0, 0, "当前值: button.tsx, select.tsx, intro.md", v2.Handle).SetMuted()
	xui.ItemFill(t5State)
	t5.OnChange(func(ns []*ui.TreeNode, values []string) {
		t5State.SetText("当前值: " + strings.Join(values, ", ")).Redraw(false)
	})

	xui.ItemFill(hint(v2.Handle, "chips 回填策略: ShowChild(只列叶子) / ShowAll(父子都列)"))
	strategyRow := xui.HStack(v2.Handle, 32, 10)
	ui.NewTreeSelect(0, 0, 230, 0, strategyRow.Handle,
		ui.WithTreeSelectNodes(nodes), ui.WithTreeSelectCheckable(),
		ui.WithTreeSelectShowChild(), ui.WithTreeSelectValues("docs"),
		ui.WithTreeSelectPlaceholder("ShowChild"))
	ui.NewTreeSelect(0, 0, 230, 0, strategyRow.Handle,
		ui.WithTreeSelectNodes(nodes), ui.WithTreeSelectCheckable(),
		ui.WithTreeSelectShowAll(), ui.WithTreeSelectValues("docs/guide"),
		ui.WithTreeSelectPlaceholder("ShowAll"))

	xui.ItemFill(hint(v2.Handle, "strictly(父子不关联) / maxCount 3 + maxTagCount 1(超限置灰, 其余折叠 +N)"))
	strictRow := xui.HStack(v2.Handle, 32, 10)
	ui.NewTreeSelect(0, 0, 230, 0, strictRow.Handle,
		ui.WithTreeSelectNodes(nodes), ui.WithTreeSelectCheckStrictly(),
		ui.WithTreeSelectValues("docs", "intro.md"),
		ui.WithTreeSelectPlaceholder("strictly"))
	ui.NewTreeSelect(0, 0, 230, 0, strictRow.Handle,
		ui.WithTreeSelectNodes(nodes), ui.WithTreeSelectCheckable(),
		ui.WithTreeSelectMaxCount(3), ui.WithTreeSelectMaxTagCount(1),
		ui.WithTreeSelectValues("button.tsx", "select.tsx"),
		ui.WithTreeSelectPlaceholder("maxCount"))

	// ---- 第二行: 搜索 / 动态加载 / 状态 ----
	r2 := row(body.Handle, 0, gap)
	colL2 := xui.VStack(r2.Handle, 1, gap)
	colR2 := xui.VStack(r2.Handle, 1, gap)

	_, v3 := autoCard(colL2.Handle, 10)
	xui.ItemFill(ui.NewCardTitle(0, 0, 0, "搜索与动态加载", v3.Handle))
	xui.ItemFill(ui.NewCardDescription(0, 0, 0,
		"搜索保留命中节点及其祖先并全部展开; 动态加载按节点异步展开", v3.Handle))

	xui.ItemFill(hint(v3.Handle, "单选 + 搜索(默认同时匹配标题与值; 清词后恢复搜索前的展开集)"))
	t8 := ui.NewTreeSelect(0, 0, 0, 0, v3.Handle,
		ui.WithTreeSelectNodes(nodes), ui.WithTreeSelectSearch(),
		ui.WithTreeSelectPrefixIcon(icons.IconSearch),
		ui.WithTreeSelectPlaceholder("搜索文件"))
	xui.ItemFill(t8)
	t8State := ui.NewLabel(0, 0, 0, 0, "搜索词: (空)", v3.Handle).SetMuted()
	xui.ItemFill(t8State)
	t8.OnSearch(func(q string) {
		t8State.SetText("搜索词: " + q).Redraw(false)
	})

	xui.ItemFill(hint(v3.Handle, "只匹配 Value + 无结果空态(试试 nope)"))
	t9 := ui.NewTreeSelect(0, 0, 0, 0, v3.Handle,
		ui.WithTreeSelectNodes(nodes), ui.WithTreeSelectSearch(),
		ui.WithTreeSelectFilterProp("value"),
		ui.WithTreeSelectNotFound("没有匹配的值"))
	xui.ItemFill(t9)

	xui.ItemFill(hint(v3.Handle, "动态加载: 展开未加载节点约 700ms 后返回子级(模块 C 无下级 → 转叶子)"))
	tDyn := ui.NewTreeSelect(0, 0, 0, 0, v3.Handle,
		ui.WithTreeSelectNodes([]*ui.TreeNode{
			{Value: "mod-a", Title: "模块 A", Icon: icons.IconFolder},
			{Value: "mod-b", Title: "模块 B", Icon: icons.IconFolder},
			{Value: "mod-c", Title: "模块 C", Icon: icons.IconFolder},
		}),
		ui.WithTreeSelectLoadData(treeSelectDemoLoadData),
		ui.WithTreeSelectPlaceholder("展开模块"))
	xui.ItemFill(tDyn)
	tDynState := ui.NewLabel(0, 0, 0, 0, "当前值: (空) / 展开: (无)", v3.Handle).SetMuted()
	xui.ItemFill(tDynState)
	tDyn.OnChange(func(ns []*ui.TreeNode, values []string) {
		tDynState.SetText("当前值: " + strings.Join(values, ", ") + " / 展开: " + strings.Join(tDyn.ExpandedKeys(), ",")).Redraw(false)
	})
	tDyn.OnExpand(func(keys []string) {
		tDynState.SetText("当前值: " + strings.Join(tDyn.Values(), ", ") + " / 展开: " + strings.Join(keys, ",")).Redraw(false)
	})

	_, v4 := autoCard(colR2.Handle, 10)
	xui.ItemFill(ui.NewCardTitle(0, 0, 0, "状态与其它", v4.Handle))
	xui.ItemFill(ui.NewCardDescription(0, 0, 0,
		"尺寸 / 禁用 / 校验失败 / 只读 / 清除与前后缀 / Field 必填", v4.Handle))

	xui.ItemFill(hint(v4.Handle, "尺寸与状态: sm / 禁用 / 校验失败 / 只读"))
	stateRow1 := xui.HStack(v4.Handle, 32, 10)
	ui.NewTreeSelect(0, 0, 200, 0, stateRow1.Handle,
		ui.WithTreeSelectNodes(nodes), ui.WithTreeSelectSize(ui.SelectSizeSm),
		ui.WithTreeSelectValue("README.md"), ui.WithTreeSelectPlaceholder("sm"))
	ui.NewTreeSelect(0, 0, 200, 0, stateRow1.Handle,
		ui.WithTreeSelectNodes(nodes), ui.WithTreeSelectDisabled(),
		ui.WithTreeSelectValue("select.tsx"))
	stateRow2 := xui.HStack(v4.Handle, 32, 10)
	ui.NewTreeSelect(0, 0, 200, 0, stateRow2.Handle,
		ui.WithTreeSelectNodes(nodes), ui.WithTreeSelectInvalid(),
		ui.WithTreeSelectPlaceholder("无效"))
	ui.NewTreeSelect(0, 0, 200, 0, stateRow2.Handle,
		ui.WithTreeSelectNodes(nodes), ui.WithTreeSelectReadOnly(),
		ui.WithTreeSelectValue("docs"), ui.WithTreeSelectPlaceholder("只读"))

	xui.ItemFill(hint(v4.Handle, "前后缀 + 自定义后缀图标 / 弹层固定 360 宽并向上翻出"))
	t10 := ui.NewTreeSelect(0, 0, 0, 0, v4.Handle,
		ui.WithTreeSelectNodes(nodes),
		ui.WithTreeSelectPrefixText("路径:"),
		ui.WithTreeSelectSuffixIcon(icons.IconFolderTree),
		ui.WithTreeSelectPopupWidth(360),
		ui.WithTreeSelectPlaceholder("前后缀"))
	xui.ItemFill(t10)

	xui.ItemFill(hint(v4.Handle, "Field 必填: 复选级联空值校验失败, 勾选后通过"))
	field := ui.NewField(0, 0, 0, 0, v4.Handle,
		ui.WithFieldRequired(), ui.WithFieldRequiredMessage("请至少选择一个文件"))
	xui.ItemFill(field)
	field.Label("交付文件")
	fieldTs := ui.NewTreeSelect(0, 0, 0, 0, field.Handle,
		ui.WithTreeSelectNodes(nodes), ui.WithTreeSelectCheckable(),
		ui.WithTreeSelectPlaceholder("选择交付文件"))
	xui.ItemFill(fieldTs)
	field.Attach(fieldTs)
	fieldErr := ui.NewFieldError(0, 0, 0, 0, field.Handle)
	xui.ItemFill(fieldErr)
	field.AttachError(fieldErr)
	fieldState := ui.NewLabel(0, 0, 0, 0, "校验: (尚未校验)", v4.Handle).SetMuted()
	xui.ItemFill(fieldState)
	fieldBtnRow := xui.HStack(v4.Handle, ui.ButtonSizeSm.Height()+1, 8)
	fieldBtn := ui.NewButton(0, 0, 0, 0, "校验必填", fieldBtnRow.Handle,
		ui.WithVariant(ui.ButtonOutline), ui.WithSize(ui.ButtonSizeSm))
	fieldBtn.AddEvent_BnClick(func(hEle int, pbHandled *bool) int {
		if field.Validate() {
			fieldState.SetText("校验: 通过(" + fieldTs.FieldValue() + ")")
		} else {
			fieldState.SetText("校验: 未通过(空值)")
		}
		fieldState.Redraw()
		return 0
	})
}

// treeSelectDemoLoadData 模拟动态加载: 约 700ms 后返回下一级节点。
// 模块 A 的子级里还有一个未声明 IsLeaf 的 a-sub, 展开它再加载一层; 模块 C 返回空 = 没有下级。
func treeSelectDemoLoadData(node *ui.TreeNode, done func([]*ui.TreeNode)) {
	time.AfterFunc(700*time.Millisecond, func() {
		switch node.Value {
		case "mod-a":
			done([]*ui.TreeNode{
				{Value: "a1", Title: "a1.ts", Icon: icons.IconFileCode, IsLeaf: true},
				{Value: "a2", Title: "a2.ts", Icon: icons.IconFileCode, IsLeaf: true},
				{Value: "a-sub", Title: "a-sub", Icon: icons.IconFolder},
			})
		case "a-sub":
			done([]*ui.TreeNode{
				{Value: "a-sub-1", Title: "a-sub-1.ts", Icon: icons.IconFileCode, IsLeaf: true},
			})
		case "mod-b":
			done([]*ui.TreeNode{
				{Value: "b1", Title: "b1.ts", Icon: icons.IconFileCode, IsLeaf: true},
				{Value: "b2", Title: "b2.ts", Icon: icons.IconFileCode, IsLeaf: true},
			})
		default:
			done(nil)
		}
	})
}

// treeSelectDemoNodes 文件树的演示数据(含一个禁用叶子; 文件夹带图标)。
func treeSelectDemoNodes() []*ui.TreeNode {
	folder := func(v string, children []*ui.TreeNode) *ui.TreeNode {
		return &ui.TreeNode{Value: v, Title: v, Icon: icons.IconFolder, Children: children}
	}
	file := func(v, title, icon string) *ui.TreeNode {
		return &ui.TreeNode{Value: v, Title: title, Icon: icon}
	}
	return []*ui.TreeNode{
		folder("src", []*ui.TreeNode{
			folder("src/components", []*ui.TreeNode{
				file("button.tsx", "button.tsx", icons.IconFileCode),
				file("select.tsx", "select.tsx", icons.IconFileCode),
				{Value: "tree.tsx", Title: "tree.tsx (禁用)", Icon: icons.IconFileCode, Disabled: true},
			}),
			folder("src/hooks", []*ui.TreeNode{
				file("use-theme.ts", "use-theme.ts", icons.IconFileCode),
			}),
		}),
		folder("docs", []*ui.TreeNode{
			folder("docs/guide", []*ui.TreeNode{
				file("intro.md", "intro.md", icons.IconFileText),
				file("install.md", "install.md", icons.IconFileText),
			}),
			folder("docs/api", []*ui.TreeNode{
				file("components.md", "components.md", icons.IconFileText),
				file("theming.md", "theming.md", icons.IconFileText),
			}),
		}),
		file("README.md", "README.md", icons.IconFileText),
	}
}
