package main

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/twgh/xcgui/widget"
	"github.com/twgh/xui"
	ui "github.com/twgh/xui/components"
	"github.com/twgh/xui/icons"
)

// ===== 页 5: 表单1(文本输入 / 验证码 / 滑动条) =====
//
// 骨架是"一行两列、每列把卡片竖着排", 不是"两行各两列":
// 行高只有 Weight(按剩余空间等分)可用, 卡片比行高时下一行就会压到上一行的卡片上
// (实测: 输入框卡 430 高, 行只分到 363, 第二行的卡片上沿 379 直接盖住它 —— 用户报的
// "下方两个卡片盖住上方卡片")。竖排在同一列里则天然按内容顺序往下走, 不重叠。
func buildForm1Page(body *widget.LayoutEle) {
	r := row(body.Handle, 0, gap)
	colL := xui.VStack(r.Handle, 1, gap)
	colR := xui.VStack(r.Handle, 1, gap)

	// ---- 左列 1: 输入框 ----
	_, v := autoCard(colL.Handle, 10)
	xui.ItemFill(ui.NewCardTitle(0, 0, 0, "输入框", v.Handle))
	xui.ItemFill(ui.NewCardDescription(0, 0, 0, "原生 Edit 载体: 只画边框与焦点环, 光标/输入法/选区都是原生的", v.Handle))

	xui.ItemFill(hint(v.Handle, "邮箱地址"))
	xui.ItemFill(ui.NewInput(0, 0, 0, 0, v.Handle, ui.WithPlaceholder("m@example.com")))
	xui.ItemFill(hint(v.Handle, "带初始值"))
	filled := ui.NewInput(0, 0, 0, 0, v.Handle)
	xui.ItemFill(filled)
	filled.SetValue("twgh")
	xui.ItemFill(hint(v.Handle, "文本域(随内容长高, 最少 4 行; 要固定高度/滚动条用 Input + WithMultiline)"))
	ta := ui.NewTextarea(0, 0, 0, 0, v.Handle, ui.WithPlaceholder("介绍一下自己…"))
	xui.ItemFill(ta)
	ta.SetValue("测试文本域:\n输入内容后高度自动增长。")
	xui.ItemFill(hint(v.Handle, "文本域行数(WithTextareaRows(3) = 最小 3 行, 仍随内容长高)"))
	xui.ItemFill(ui.NewTextarea(0, 0, 0, 0, v.Handle, ui.WithTextareaRows(3), ui.WithPlaceholder("固定三行起")))
	xui.ItemFill(hint(v.Handle, "可拖拽文本域(右下角抓手拖改最小高度)"))
	xui.ItemFill(ui.NewTextarea(0, 0, 0, 0, v.Handle, ui.WithTextareaRows(2), ui.WithTextareaResize()))
	xui.ItemFill(hint(v.Handle, "文件输入(对应 <input type=\"file\">): 右侧「选择文件」调系统对话框"))
	fileIn := ui.NewInput(0, 0, 0, 0, v.Handle,
		ui.WithFileInput(ui.WithFileDialogFilters(
			ui.FileFilter{Name: "图片", Patterns: "*.png;*.jpg;*.jpeg"},
			ui.FileFilter{Name: "所有文件", Patterns: "*.*"},
		)))
	xui.ItemFill(fileIn)
	fileIn.OnFilesChange(func(paths []string) {
		if len(paths) > 0 {
			println("选中文件:", paths[0])
		}
	})
	xui.ItemFill(hint(v.Handle, "多选文件(显示「首个文件名 +N」, 完整路径走 Files())"))
	multiIn := ui.NewInput(0, 0, 0, 0, v.Handle, ui.WithFileInputMulti())
	xui.ItemFill(multiIn)
	xui.ItemFill(hint(v.Handle, "禁用 / 只读(只读可聚焦、可选中复制, 但打不进字)"))
	ro := ui.NewInput(0, 0, 0, 0, v.Handle, ui.WithInputReadOnly())
	xui.ItemFill(ro)
	ro.SetValue("只读内容: twgh@example.com")
	dis := ui.NewInput(0, 0, 0, 0, v.Handle)
	xui.ItemFill(dis)
	dis.SetValue("不可编辑")
	dis.SetDisabled(true)
	xui.ItemFill(hint(v.Handle, "校验失败(aria-invalid)"))
	inv := ui.NewInput(0, 0, 0, 0, v.Handle, ui.WithInputInvalid())
	xui.ItemFill(inv)
	inv.SetValue("not-an-email")
	xui.ItemFill(hint(v.Handle, "步进器(−/+ 或 ↑↓ 调整, 失焦自动夹取/吸附; 步长可配 1 / 10 / 0.1)"))
	step := ui.NewInput(0, 0, 0, 0, v.Handle, ui.WithStepper(0, 100, 1))
	xui.ItemFill(step)
	step.SetNumber(42)
	xui.ItemFill(hint(v.Handle, "上下三角步进器(悬停/聚焦才出现, 步长 10)"))
	arrows := ui.NewInput(0, 0, 0, 0, v.Handle,
		ui.WithStepper(0, 1000, 10), ui.WithStepperArrows(), ui.WithStepperAutoHide())
	xui.ItemFill(arrows)
	arrows.SetNumber(320)
	xui.ItemFill(hint(v.Handle, "前置图标 + 前后缀(input-group)"))
	url := ui.NewInput(0, 0, 0, 0, v.Handle,
		ui.WithLeadingIcon(icons.IconAtSign), ui.WithPrefixText("https://"), ui.WithSuffixText(".com"))
	xui.ItemFill(url)
	url.SetValue("twgh")
	xui.ItemFill(hint(v.Handle, "清除按钮 / 密码显隐 / 字符计数"))
	search := ui.NewInput(0, 0, 0, 0, v.Handle, ui.WithLeadingIcon(icons.IconSearch), ui.WithClearButton())
	xui.ItemFill(search)
	search.SetValue("shadcn")
	pwd := ui.NewInput(0, 0, 0, 0, v.Handle, ui.WithPasswordToggle())
	xui.ItemFill(pwd)
	pwd.SetValue("secret-123")
	counter := ui.NewInput(0, 0, 0, 0, v.Handle, ui.WithCounter(120))
	xui.ItemFill(counter)
	counter.SetValue("这是一段用于演示字数统计的文本")
	xui.ItemFill(hint(v.Handle, "上限硬限制(WithMaxLength(12)): 超出部分再也打不进去"))
	limited := ui.NewInput(0, 0, 0, 0, v.Handle, ui.WithCounter(12), ui.WithMaxLength(12))
	xui.ItemFill(limited)
	limited.SetValue("最多十二个字符")

	// ---- 左列 2: 输入组(Input Group) ----
	_, vg := autoCard(colL.Handle, 10)
	xui.ItemFill(ui.NewCardTitle(0, 0, 0, "输入组", vg.Handle))
	xui.ItemFill(ui.NewCardDescription(0, 0, 0,
		"InputGroup: 输入框与附加件共用一层边框与焦点环; addon 四向, 可放图标/文字/按钮/Kbd/下拉菜单", vg.Handle))

	xui.ItemFill(hint(vg.Handle, "前置图标 / 后置按钮"))
	g1 := ui.NewInputGroup(0, 0, 0, 0, vg.Handle)
	g1.Input(ui.WithPlaceholder("搜索组件…"))
	g1.Addon(ui.InputGroupInlineStart).Icon(icons.IconSearch)
	xui.ItemFill(g1)

	g2 := ui.NewInputGroup(0, 0, 0, 0, vg.Handle)
	g2.Input(ui.WithPlaceholder("输入 GitHub 用户名"))
	g2.Addon(ui.InputGroupInlineEnd).Button("查询")
	xui.ItemFill(g2)

	xui.ItemFill(hint(vg.Handle, "前后缀文字 + Kbd"))
	g3 := ui.NewInputGroup(0, 0, 0, 0, vg.Handle)
	g3.Addon(ui.InputGroupInlineStart).Text("https://")
	g3.Input(ui.WithPlaceholder("example.com"))
	g3.Addon(ui.InputGroupInlineEnd).Kbd("⌘K")
	xui.ItemFill(g3)

	xui.ItemFill(hint(vg.Handle, "block-start 标题 + block-end 说明/按钮"))
	g4 := ui.NewInputGroup(0, 0, 0, 0, vg.Handle)
	g4.Addon(ui.InputGroupBlockStart).Text("邮箱地址")
	g4.Input(ui.WithPlaceholder("m@example.com"))
	g4.Addon(ui.InputGroupBlockEnd).Text("我们会发送验证码").Button("发送")
	xui.ItemFill(g4)

	xui.ItemFill(hint(vg.Handle, "文本域 + 字符计数"))
	g5 := ui.NewInputGroup(0, 0, 0, 0, vg.Handle)
	g5.Textarea(80, ui.WithPlaceholder("输入留言…"))
	g5.Addon(ui.InputGroupBlockEnd).Text("0/280").Button("发送")
	xui.ItemFill(g5)

	xui.ItemFill(hint(vg.Handle, "复合 addon: 下拉菜单 / 多控件 + 尺寸档"))
	g8 := ui.NewInputGroup(0, 0, 0, 0, vg.Handle)
	g8.Input(ui.WithPlaceholder("Search In..."))
	g8.Addon(ui.InputGroupInlineEnd).MenuButton("", icons.IconChevronDown, func(m *ui.Menu) {
		m.Item("All")
		m.Item("Files")
		m.Item("Code")
		m.Item("Web")
	})
	xui.ItemFill(g8)

	g9 := ui.NewInputGroup(0, 0, 0, 0, vg.Handle)
	g9.Input(ui.WithPlaceholder("一个 addon 里放两个按钮(sm / icon-sm)"))
	end9 := g9.Addon(ui.InputGroupInlineEnd)
	end9.Button("发送", ui.WithSize(ui.ButtonSizeSm))
	end9.IconButton(icons.IconEllipsis, ui.WithSize(ui.ButtonSizeIconSm))
	xui.ItemFill(g9)

	xui.ItemFill(hint(vg.Handle, "校验失败 / 禁用"))
	g6 := ui.NewInputGroup(0, 0, 0, 0, vg.Handle, ui.WithInputGroupInvalid())
	g6.Input(ui.WithPlaceholder("必填项"))
	xui.ItemFill(g6)
	g7 := ui.NewInputGroup(0, 0, 0, 0, vg.Handle, ui.WithInputGroupDisabled())
	g7.Input(ui.WithPlaceholder("不可编辑"))
	g7.Addon(ui.InputGroupInlineEnd).IconButton(icons.IconCopy)
	xui.ItemFill(g7)

	// ---- 右列 1: 验证码输入 ----
	_, v6 := autoCard(colR.Handle, 10)
	xui.ItemFill(ui.NewCardTitle(0, 0, 0, "验证码输入", v6.Handle))
	xui.ItemFill(ui.NewCardDescription(0, 0, 0,
		"InputOTP: 逐格输入(打进已填格 = 替换), ←→/Home/End 移动, Backspace 空格退格, Ctrl+V 分发粘贴; 全满触发 OnComplete", v6.Handle))

	otpVal := ui.NewLabel(0, 0, 0, 0, "值:", v6.Handle).SetMuted()
	xui.ItemFill(otpVal)
	otp := ui.NewInputOTP(0, 0, 0, 0, v6.Handle,
		ui.WithInputOTPLength(6), ui.WithInputOTPPattern(ui.InputOTPPatternDigit),
		ui.WithInputOTPSeparatorAfter(3))
	xui.ItemFill(otp)
	otp.OnChange(func(v string) { otpVal.SetText("值: " + v).Redraw() })
	otp.OnComplete(func(v string) { otpVal.SetText("已完成: " + v).Redraw() })

	xui.ItemFill(hint(v6.Handle, "禁用 / 校验失败(aria-invalid) / 只读(可聚焦、可复制, 不可改写)"))
	xui.ItemFill(ui.NewInputOTP(0, 0, 0, 0, v6.Handle,
		ui.WithInputOTPLength(4), ui.WithInputOTPDisabled()))
	xui.ItemFill(ui.NewInputOTP(0, 0, 0, 0, v6.Handle,
		ui.WithInputOTPLength(4), ui.WithInputOTPInvalid()))
	xui.ItemFill(ui.NewInputOTP(0, 0, 0, 0, v6.Handle,
		ui.WithInputOTPLength(6), ui.WithInputOTPSeparatorAfter(3),
		ui.WithInputOTPValue("240815"), ui.WithInputOTPReadOnly()))

	// ---- 右列 2: 滑动条 ----
	_, v3 := autoCard(colR.Handle, 10)
	xui.ItemFill(ui.NewCardTitle(0, 0, 0, "滑动条", v3.Handle))
	xui.ItemFill(ui.NewCardDescription(0, 0, 0,
		"纯自绘: 点击跳转 / 拖拽 / 方向键(Shift 大步进, PageUp·Down 同), 两端滑块边缘贴轨道(edge); 单值 / 范围 / 多滑块 / 垂直 / 禁用", v3.Handle))

	xui.ItemFill(hint(v3.Handle, "连续(0~100)"))
	rowS := xui.HStack(v3.Handle, 24, 8)
	sl := ui.NewSlider(0, 0, 200, 0, rowS.Handle)
	xui.ItemWidth(sl, 218) // 220 = 可见轨道 200 + 两端各 9(滑块 ring 的绘制余量)
	slVal := ui.NewLabel(0, 0, 40, 0, "40", rowS.Handle).SetMuted()
	xui.ItemWidth(slVal, 40)
	sl.SetValue(40)
	sl.OnValuesChange(func(vals []float64) { slVal.SetText(strconv.Itoa(int(vals[0] + 0.5))).Redraw() })

	xui.ItemFill(hint(v3.Handle, "范围双滑块(20~80, step 1, 最小间距 5 步)"))
	rowR := xui.HStack(v3.Handle, 24, 8)
	rng := ui.NewSlider(0, 0, 200, 0, rowR.Handle,
		ui.WithSliderValues(20, 80), ui.WithSliderStep(1), ui.WithSliderMinStepsBetweenThumbs(5))
	xui.ItemWidth(rng, 218)
	rngVal := ui.NewLabel(0, 0, 80, 0, "20 - 80", rowR.Handle).SetMuted()
	xui.ItemWidth(rngVal, 80)
	rng.OnValuesChange(func(vals []float64) {
		rngVal.SetText(fmt.Sprintf("%.0f - %.0f", vals[0], vals[1])).Redraw()
	})

	xui.ItemFill(hint(v3.Handle, "三个滑块(10 / 40 / 70, step 10)"))
	rowM := xui.HStack(v3.Handle, 24, 8)
	multi := ui.NewSlider(0, 0, 200, 0, rowM.Handle,
		ui.WithSliderValues(10, 40, 70), ui.WithSliderStep(10))
	xui.ItemWidth(multi, 218)
	multiVal := ui.NewLabel(0, 0, 96, 0, "10/40/70", rowM.Handle).SetMuted()
	xui.ItemWidth(multiVal, 96)
	multi.OnValuesChange(func(vals []float64) {
		multiVal.SetText(fmt.Sprintf("%.0f/%.0f/%.0f", vals[0], vals[1], vals[2])).Redraw()
	})

	xui.ItemFill(hint(v3.Handle, "垂直(轨道 120) + 提交回调 / 禁用"))
	rowV := xui.HStack(v3.Handle, 138, 16)
	vs := ui.NewSlider(0, 0, 0, 120, rowV.Handle, ui.WithSliderVertical(), ui.WithSliderValues(40))
	vsVal := ui.NewLabel(0, 0, 48, 0, "40", rowV.Handle).SetMuted()
	xui.ItemWidth(vsVal, 48)
	vs.OnValuesChange(func(vals []float64) { vsVal.SetText(strconv.Itoa(int(vals[0] + 0.5))).Redraw() })
	commitVal := ui.NewLabel(0, 0, 140, 0, "commit: -", rowV.Handle).SetMuted()
	xui.ItemWidth(commitVal, 140)
	vs.OnValuesCommit(func(vals []float64) {
		commitVal.SetText(fmt.Sprintf("commit: %.0f", vals[0])).Redraw()
	})
	sDis := ui.NewSlider(0, 0, 200, 0, rowV.Handle,
		ui.WithSliderDisabled(), ui.WithSliderValues(30))
	xui.ItemWidth(sDis, 218)

	xui.ItemFill(hint(v3.Handle, "值域 0~10, step 1"))
	rowS2 := xui.HStack(v3.Handle, 24, 8)
	st := ui.NewSlider(0, 0, 200, 0, rowS2.Handle,
		ui.WithSliderRange(0, 10), ui.WithSliderStep(1))
	xui.ItemWidth(st, 218)
	stVal := ui.NewLabel(0, 0, 40, 0, "3", rowS2.Handle).SetMuted()
	xui.ItemWidth(stVal, 40)
	st.SetValue(3)
	st.OnValuesChange(func(vals []float64) { stVal.SetText(strconv.Itoa(int(vals[0] + 0.5))).Redraw() })

	xui.ItemFill(hint(v3.Handle, "刻度 marks + 步进点 dots(点标签跳值; 悬停 / 拖动显示数值气泡, 自定义格式)"))
	rowMk := xui.HStack(v3.Handle, 40, 8)
	mk := ui.NewSlider(0, 0, 200, 0, rowMk.Handle,
		ui.WithSliderStep(20),
		ui.WithSliderMarks(
			ui.SliderMark{Value: 0, Label: "0°C"},
			ui.SliderMark{Value: 25, Label: "25°C"},
			ui.SliderMark{Value: 50, Label: "50°C"},
			ui.SliderMark{Value: 75, Label: "75°C"},
			ui.SliderMark{Value: 100, Label: "100°C"},
		),
		ui.WithSliderDots(),
		ui.WithSliderTooltipFormatter(func(v float64) string { return fmt.Sprintf("%.0f°C", v) }),
	)
	xui.ItemWidth(mk, 218)
	mkVal := ui.NewLabel(0, 0, 40, 0, "30", rowMk.Handle).SetMuted()
	xui.ItemWidth(mkVal, 40)
	mk.SetValue(30)
	mk.OnValuesChange(func(vals []float64) { mkVal.SetText(fmt.Sprintf("%.0f", vals[0])).Redraw() })

	xui.ItemFill(hint(v3.Handle, "仅刻度吸附(step=null): 只能落在 marks / min / max, 方向键按刻度跳"))
	rowSnap := xui.HStack(v3.Handle, 40, 8)
	snap := ui.NewSlider(0, 0, 200, 0, rowSnap.Handle,
		ui.WithSliderMarks(
			ui.SliderMark{Value: 0, Label: "极慢"},
			ui.SliderMark{Value: 25, Label: "慢"},
			ui.SliderMark{Value: 50, Label: "中"},
			ui.SliderMark{Value: 75, Label: "快"},
			ui.SliderMark{Value: 100, Label: "极快"},
		),
		ui.WithSliderSnapMarks(),
		ui.WithSliderValues(50),
	)
	xui.ItemWidth(snap, 218)
	snapVal := ui.NewLabel(0, 0, 40, 0, "中", rowSnap.Handle).SetMuted()
	xui.ItemWidth(snapVal, 40)
	snap.OnValuesChange(func(vals []float64) {
		names := map[float64]string{0: "极慢", 25: "慢", 50: "中", 75: "快", 100: "极快"}
		snapVal.SetText(names[vals[0]]).Redraw()
	})

	xui.ItemFill(hint(v3.Handle, "单值起点 50(startPoint) / included=false(并列, 不填充轨道)"))
	rowSp := xui.HStack(v3.Handle, 24, 8)
	spFrom := ui.NewSlider(0, 0, 100, 0, rowSp.Handle, ui.WithSliderStartPoint(50), ui.WithSliderValues(80))
	xui.ItemWidth(spFrom, 118)
	spNoFill := ui.NewSlider(0, 0, 100, 0, rowSp.Handle, ui.WithSliderIncluded(false), ui.WithSliderValues(60))
	xui.ItemWidth(spNoFill, 118)

	xui.ItemFill(hint(v3.Handle, "逐滑块禁用(中间滑块锁定, 其余滑块不能越过它)"))
	rowDis := xui.HStack(v3.Handle, 24, 8)
	disThumb := ui.NewSlider(0, 0, 200, 0, rowDis.Handle,
		ui.WithSliderValues(20, 50, 80), ui.WithSliderDisabledThumbs(false, true, false))
	xui.ItemWidth(disThumb, 218)
	disVal := ui.NewLabel(0, 0, 96, 0, "20/50/80", rowDis.Handle).SetMuted()
	xui.ItemWidth(disVal, 96)
	disThumb.OnValuesChange(func(vals []float64) {
		disVal.SetText(fmt.Sprintf("%.0f/%.0f/%.0f", vals[0], vals[1], vals[2])).Redraw()
	})

	xui.ItemFill(hint(v3.Handle, "范围整体拖拽(draggableTrack: 按住已选区间平移, 保持跨度)"))
	rowTr := xui.HStack(v3.Handle, 24, 8)
	tr := ui.NewSlider(0, 0, 200, 0, rowTr.Handle,
		ui.WithSliderRangeValue(20, 70), ui.WithSliderStep(5), ui.WithSliderDraggableTrack())
	xui.ItemWidth(tr, 218)
	trVal := ui.NewLabel(0, 0, 80, 0, "20 - 70", rowTr.Handle).SetMuted()
	xui.ItemWidth(trVal, 80)
	tr.OnValuesChange(func(vals []float64) {
		trVal.SetText(fmt.Sprintf("%.0f - %.0f", vals[0], vals[1])).Redraw()
	})

	xui.ItemFill(hint(v3.Handle, "动态增减节点(点击轨道新增 / 垂直拖出或 Delete 删除, 2~4 个)"))
	rowEd := xui.HStack(v3.Handle, 24, 8)
	ed := ui.NewSlider(0, 0, 200, 0, rowEd.Handle,
		ui.WithSliderValues(25, 75), ui.WithSliderStep(5), ui.WithSliderEditable(2, 4))
	xui.ItemWidth(ed, 218)
	edVal := ui.NewLabel(0, 0, 120, 0, "25/75", rowEd.Handle).SetMuted()
	xui.ItemWidth(edVal, 120)
	ed.OnValuesChange(func(vals []float64) {
		parts := make([]string, len(vals))
		for i, v := range vals {
			parts[i] = fmt.Sprintf("%.0f", v)
		}
		edVal.SetText(strings.Join(parts, "/")).Redraw()
	})

	xui.ItemFill(hint(v3.Handle, "垂直刻度(标签在轨道左侧, 数值气泡默认在右侧)"))
	rowVM := xui.HStack(v3.Handle, 78, 16)
	vm := ui.NewSlider(0, 0, 0, 60, rowVM.Handle,
		ui.WithSliderVertical(),
		ui.WithSliderStep(10),
		ui.WithSliderValues(40),
		ui.WithSliderMarks(
			ui.SliderMark{Value: 0, Label: "低"},
			ui.SliderMark{Value: 50, Label: "中"},
			ui.SliderMark{Value: 100, Label: "高"},
		),
	)
	vmVal := ui.NewLabel(0, 0, 48, 0, "40", rowVM.Handle).SetMuted()
	xui.ItemWidth(vmVal, 48)
	vm.OnValuesChange(func(vals []float64) { vmVal.SetText(fmt.Sprintf("%.0f", vals[0])).Redraw() })

	// ---- 右列 3: 标签输入 ----
	_, vt := autoCard(colR.Handle, 10)
	xui.ItemFill(ui.NewCardTitle(0, 0, 0, "标签输入", vt.Handle))
	xui.ItemFill(ui.NewCardDescription(0, 0, 0,
		"TagInput: 回车成标签 / 逗号分隔 / 退格删末个 / 点 × 删除; 胶囊排满自动换行并撑高", vt.Handle))

	tagVal := ui.NewLabel(0, 0, 0, 0, "标签: -", vt.Handle).SetMuted()
	xui.ItemFill(tagVal)
	tags := ui.NewTagInput(0, 0, 0, 0, vt.Handle,
		ui.WithTagInputPlaceholder("输入后回车…"),
		ui.WithTagInputTags("Go", "xcgui"))
	xui.ItemFill(tags)
	tagVal.SetText("标签: " + strings.Join(tags.Tags(), " / ")).Redraw()
	tags.OnChange(func(v []string) {
		tagVal.SetText("标签: " + strings.Join(v, " / ")).Redraw()
	})

	xui.ItemFill(hint(vt.Handle, "上限 3 个(达到上限后提交被忽略, 输入文字保留)"))
	xui.ItemFill(ui.NewTagInput(0, 0, 0, 0, vt.Handle,
		ui.WithTagInputMax(3), ui.WithTagInputTags("设计", "开发", "发布"),
		ui.WithTagInputPlaceholder("已达上限")))

	xui.ItemFill(hint(vt.Handle, "禁用 / 校验失败"))
	xui.ItemFill(ui.NewTagInput(0, 0, 0, 0, vt.Handle,
		ui.WithTagInputDisabled(), ui.WithTagInputTags("不可编辑")))
	xui.ItemFill(ui.NewTagInput(0, 0, 0, 0, vt.Handle,
		ui.WithTagInputInvalid(), ui.WithTagInputTags("待校验")))
}
