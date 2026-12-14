package ui

import (
	"time"

	"github.com/twgh/xcgui/xc"
	"github.com/twgh/xcgui/xcc"
	"github.com/twgh/xui"
)

// ===== 表格里的常见单元格形态 =====
//
// 两类用途, 不要混:
//   - **只画(展示)**: 在 DataColumn.Render 里调 PaintBadgeCell / PaintIconTextCell,
//     或自己用 Painter 画。不建元素、不参与焦点与 Tab 链, 适合徽章、状态图标、
//     操作图标这类纯展示内容;
//   - **真实控件(交互)**: DataColumn.Cell + SwitchCell / SelectCell / CheckboxCell /
//     ComboboxCell / DatePickerCell / RatingCell(或自定义工厂)。
//     每个可见行一个实例、滚动复用, 焦点 / 键盘 / 弹层都是真的。
//
// 可交互的单元格不要"画一个控件外观 + OnCellClick 模拟": 焦点、键盘和弹层都缺,
// 一用就能看出是假的; 反过来说, 纯展示也不要用真实控件 —— 那是每行一个多余的元素。
//
// 绘制类助手统一假设单元格已经铺过行底色, 不再自己填充背景(只画内容本身)。

// DataCellControl 是 DataColumn.Cell 返回的真实单元格控件。
type DataCellControl struct {
	// Handle 是控件根元素句柄。
	Handle int
	// Sync 把当前行的数据刷进控件。模板实例新建 / 滚动复用 / 数据刷新时都会调用;
	// 回调里没有 Rc(控件自己随宿主布局摆放), 只有 Row / Col / Text 有意义。
	Sync func(cell DataCell)
	// Backdrop 可选: 表格每帧绘制该行前, 把这一行的最终底色交给控件。会铺满自身
	// 矩形的控件(Switch / Checkbox / Rating 这类)要跟着它, 否则行悬浮 / 勾选时
	// 露出一块卡片白底。
	Backdrop func(bg xui.Color)
}

// SwitchCell 返回一个"真实开关"列: 每行一个 xui.Switch, 状态由 get 取,
// 用户切换后调 onChange(row, checked)。用法:
//
//	{Title: "启用", Width: 64,
//		Cell: ui.SwitchCell(
//			func(row int) bool { return enabled[row] },
//			func(row int, v bool) { enabled[row] = v },
//		)}
//
// 控件列自动只读(双击不会弹输入框), OnCellClick 也不会为它触发。
func SwitchCell(get func(row int) bool, onChange func(row int, checked bool)) func(host int) DataCellControl {
	return func(host int) DataCellControl {
		sw := NewSwitch(0, 0, host)
		if sw == nil {
			return DataCellControl{}
		}
		// 行底色由表格每帧下发: 开关的焦点环内边距会铺满自身矩形, 不跟随行底色的话
		// 悬浮 / 勾选行上会露出默认的卡片白底。
		rowBg := xui.Current().Card
		sw.SetBackdrop(func(*xui.Theme) xui.Color { return rowBg })
		row := -1
		sw.OnChange(func(checked bool) {
			if row < 0 || onChange == nil {
				return
			}
			r := row
			// 延后一拍再交给调用方: 回调里常见的做法是改数据 + Refresh/SetRows, 那会
			// 重建行模板并把正在派发事件的开关本身销毁。放到下一次界面线程回调里执行,
			// 事件派发已经结束, 重建是安全的。
			xc.XC_CallUT(func() { onChange(r, checked) })
		})
		return DataCellControl{
			Handle: sw.Handle,
			Backdrop: func(bg xui.Color) {
				rowBg = bg
			},
			Sync: func(c DataCell) {
				row = c.Row
				if get != nil {
					// 模板复用 / 刷新是"把数据刷上去", 不是一次交互, 不能滑一下。
					sw.setCheckedSilently(get(c.Row))
				}
			},
		}
	}
}

// SelectCell 返回一个"真实下拉框"列: 每行一个 xui.Select(sm 尺寸, 宽度跟随列宽),
// 当前值由 get 取, 用户选中后调 onChange(row, value)。
//
//	{Title: "状态", Width: 120,
//		Cell: ui.SelectCell(
//			[]ui.SelectItem{{Value: "todo", Text: "待办"}, {Value: "done", Text: "已完成"}},
//			func(row int) string { return tasks[row].Status },
//			func(row int, v string) { tasks[row].Status = v },
//		)}
//
// 触发区固定 28 高(表格行内 shadcn 下拉的尺寸), 弹层是独立窗口, 会被 List 的
// 可视区正常遮挡。
func SelectCell(items []SelectItem, get func(row int) string, onChange func(row int, value string)) func(host int) DataCellControl {
	return func(host int) DataCellControl {
		sel := NewSelect(0, 0, 0, cellSelectH, host,
			WithSelectSize(SelectSizeSm), WithSelectItems(items))
		if sel == nil {
			return DataCellControl{}
		}
		// 宽度跟着列走: 布局项 Fill + 左右 p-2 内边距; 高度固定由构造函数给。
		xc.XWidget_LayoutItem_SetWidth(sel.Handle, xcc.Layout_Size_Fill, 0)
		xui.ItemMargin(sel, cellPadX, 0, cellPadX, 0)
		row := -1
		sel.OnChange(func(it SelectItem) {
			if row < 0 || onChange == nil {
				return
			}
			r := row
			// 同 SwitchCell: 延后一拍, 允许回调里重建表格(会销毁正在派发事件的控件)。
			xc.XC_CallUT(func() { onChange(r, it.Value) })
		})
		return DataCellControl{
			Handle: sel.Handle,
			Sync: func(c DataCell) {
				row = c.Row
				v := ""
				if get != nil {
					v = get(c.Row)
				}
				sel.SetValue(v) // SetValue 不触发 OnChange
			},
		}
	}
}

// CheckboxCell 返回一个"真实复选框"列: 每行一个 xui.Checkbox, 状态由 get 取,
// 用户切换后调 onChange(row, checked)。
//
//	{Title: "完成", Width: 64,
//		Cell: ui.CheckboxCell(
//			func(row int) bool { return tasks[row].Done },
//			func(row int, v bool) { tasks[row].Done = v },
//		)}
//
// 列宽给到 64(复选框 40 宽 + 居中); 与行首的原生勾选列不是一回事 —— 这是业务列。
func CheckboxCell(get func(row int) bool, onChange func(row int, checked bool)) func(host int) DataCellControl {
	return func(host int) DataCellControl {
		cb := NewCheckbox(0, 0, 0, 0, "", host)
		if cb == nil {
			return DataCellControl{}
		}
		// 复选框会铺满自身矩形(含焦点环内边距), 跟随行底色否则悬浮 / 勾选行露白块。
		rowBg := xui.Current().Card
		cb.SetBackdrop(func(*xui.Theme) xui.Color { return rowBg })
		row := -1
		cb.OnChange(func(checked bool) {
			if row < 0 || onChange == nil {
				return
			}
			r := row
			// 同 SwitchCell: 延后一拍, 允许回调里重建表格(会销毁正在派发事件的控件)。
			xc.XC_CallUT(func() { onChange(r, checked) })
		})
		return DataCellControl{
			Handle:   cb.Handle,
			Backdrop: func(bg xui.Color) { rowBg = bg },
			Sync: func(c DataCell) {
				row = c.Row
				v := false
				if get != nil {
					v = get(c.Row)
				}
				// 静默写入: 模板创建 / 滚动复用 / 双击编辑刷新都不是用户点击,
				// 不能让勾号再播一遍过渡(否则每滚出一行都闪一下)。
				cb.setCheckedSilently(v)
			},
		}
	}
}

// ComboboxCell 返回一个"可搜索下拉"列: 每行一个 xui.Combobox(sm 尺寸, 宽度跟随列宽),
// 触发区点开是带搜索框的弹层; 当前值由 get 取, 用户选中后调 onChange(row, value)。
//
//	{Title: "状态", Width: 132,
//		Cell: ui.ComboboxCell(
//			[]ui.SelectItem{{Value: "todo", Text: "待办"}, {Value: "done", Text: "已完成"}},
//			func(row int) string { return tasks[row].Status },
//			func(row int, v string) { tasks[row].Status = v },
//		)}
//
// 选项少(约十个以内)用 SelectCell 更直接; 需要边打字边过滤时用这个。
func ComboboxCell(items []SelectItem, get func(row int) string, onChange func(row int, value string)) func(host int) DataCellControl {
	return func(host int) DataCellControl {
		cb := NewCombobox(0, 0, 0, cellSelectH, host,
			WithComboboxSize(SelectSizeSm), WithComboboxItems(items))
		if cb == nil {
			return DataCellControl{}
		}
		xc.XWidget_LayoutItem_SetWidth(cb.Handle, xcc.Layout_Size_Fill, 0)
		xui.ItemMargin(cb, cellPadX, 0, cellPadX, 0)
		row := -1
		cb.OnChange(func(picked []SelectItem) {
			if row < 0 || onChange == nil || len(picked) == 0 {
				return
			}
			r, v := row, picked[0].Value
			// 同 SwitchCell: 延后一拍, 允许回调里重建表格。
			xc.XC_CallUT(func() { onChange(r, v) })
		})
		return DataCellControl{
			Handle: cb.Handle,
			Sync: func(c DataCell) {
				row = c.Row
				v := ""
				if get != nil {
					v = get(c.Row)
				}
				cb.SetValue(v) // SetValue 不触发 OnChange
			},
		}
	}
}

// DatePickerCell 返回一个"日期选择"列: 每行一个 xui.DatePicker(sm 高, 宽度跟随列宽),
// 点开是真正的月历弹层; 当前日期由 get 取, 用户选中后调 onChange(row, t)。
// get 返回零值表示这一格没有日期(显示占位符)。
func DatePickerCell(get func(row int) time.Time, onChange func(row int, t time.Time)) func(host int) DataCellControl {
	return func(host int) DataCellControl {
		dp := NewDatePicker(0, 0, 0, cellSelectH, host)
		if dp == nil {
			return DataCellControl{}
		}
		xc.XWidget_LayoutItem_SetWidth(dp.Handle, xcc.Layout_Size_Fill, 0)
		xui.ItemMargin(dp, cellPadX, 0, cellPadX, 0)
		row := -1
		dp.OnChange(func(t time.Time) {
			if row < 0 || onChange == nil {
				return
			}
			r := row
			// 同 SwitchCell: 延后一拍, 允许回调里重建表格。
			xc.XC_CallUT(func() { onChange(r, t) })
		})
		return DataCellControl{
			Handle: dp.Handle,
			Sync: func(c DataCell) {
				row = c.Row
				var t time.Time
				if get != nil {
					t = get(c.Row)
				}
				dp.SetValue(t) // SetValue 不触发 OnChange
			},
		}
	}
}

// RatingCell 返回一个"星级评分"列: 每行一个 xui.Rating(sm 尺寸, 5 星),
// 当前分值由 get 取, 用户点选 / 键盘改值后调 onChange(row, value)。
// 要半星 / 自定义星数时自己写 Cell 工厂(构造时传对应 RatingOption)。
func RatingCell(get func(row int) float64, onChange func(row int, value float64)) func(host int) DataCellControl {
	return func(host int) DataCellControl {
		rt := NewRating(0, 0, 0, 0, host, WithRatingSize(RatingSmall))
		if rt == nil {
			return DataCellControl{}
		}
		// 星星区会铺满自身矩形(含焦点环), 跟随行底色否则悬浮 / 勾选行露白块。
		rowBg := xui.Current().Card
		rt.SetBackdrop(func(*xui.Theme) xui.Color { return rowBg })
		row := -1
		rt.OnChange(func(v float64) {
			if row < 0 || onChange == nil {
				return
			}
			r := row
			// 同 SwitchCell: 延后一拍, 允许回调里重建表格。
			xc.XC_CallUT(func() { onChange(r, v) })
		})
		return DataCellControl{
			Handle:   rt.Handle,
			Backdrop: func(bg xui.Color) { rowBg = bg },
			Sync: func(c DataCell) {
				row = c.Row
				var v float64
				if get != nil {
					v = get(c.Row)
				}
				rt.SetValue(v) // SetValue 不触发 OnChange
			},
		}
	}
}

// 单元格形态的几何(逻辑像素), 与 shadcn 组件默认尺寸对齐。
const (
	cellSelectH   int32 = 28 // 表格里的 Select 触发器比表单里的 h-9 矮一档
	cellBadgeH    int32 = 18
	cellBadgePadX int32 = 6
	cellIconSize  int32 = 14
	cellIconGap   int32 = 6
	cellPadX      int32 = 8 // 单元格 p-2
)

// CellBadgeTone 是 PaintBadgeCell 的配色档位, 对应 shadcn badge 的变体。
type CellBadgeTone int

const (
	CellBadgeOutline     CellBadgeTone = iota // 描边 + 前景色(默认)
	CellBadgeSecondary                        // 次要填充
	CellBadgeDefault                          // 主色填充
	CellBadgeDestructive                      // 破坏性(淡红底 + 红字)
)

// PaintBadgeCell 在单元格左侧画一个徽章(状态 / 标签列), 文本按小一号字绘制。
// 只画外观, 不接收输入; 返回徽章矩形, 需要在它右侧接着排内容时用(空文本返回零矩形)。
func PaintBadgeCell(p *xui.Painter, rc xc.RECT, text string, tone CellBadgeTone) xc.RECT {
	var zero xc.RECT
	if p == nil || text == "" {
		return zero
	}
	t := xui.Current()
	font := xui.FontHandle(xui.FontSpec{Family: t.FontDefault.Family, Size: t.FontDefault.Size - 2})
	if font == 0 {
		return zero
	}
	w := xui.TextWidth(text, font) + 2*cellBadgePadX
	top := rc.Top + (rc.Bottom-rc.Top-cellBadgeH)/2
	box := xc.RECT{
		Left:   rc.Left + cellPadX,
		Top:    top,
		Right:  rc.Left + cellPadX + w,
		Bottom: top + cellBadgeH,
	}
	fore := t.Foreground
	switch tone {
	case CellBadgeSecondary:
		p.FillRound(&box, t.Secondary, 6)
		fore = t.SecondaryForeground
	case CellBadgeDefault:
		p.FillRound(&box, t.Primary, 6)
		fore = t.PrimaryForeground
	case CellBadgeDestructive:
		p.FillRound(&box, t.Destructive.WithAlpha(26), 6)
		fore = t.Destructive
	default:
		p.StrokeRound(&box, t.Border, 6, 1)
	}
	p.Draw.SetFont(font)
	p.Text(text, &box, fore,
		xcc.TextAlignFlag_Center|xcc.TextAlignFlag_Vcenter|xcc.TextFormatFlag_NoWrap)
	return box
}

// PaintIconTextCell 在单元格里画"小图标 + 文本"(状态 / 优先级列), 图标颜色按传入值
// 取(通常用主题的 MutedForeground), 文本用主题前景色。只画外观, 不接收输入。
func PaintIconTextCell(p *xui.Painter, rc xc.RECT, icon, text string, iconColor xui.Color) {
	if p == nil {
		return
	}
	t := xui.Current()
	x := rc.Left + cellPadX
	if icon != "" {
		top := rc.Top + (rc.Bottom-rc.Top-cellIconSize)/2
		ir := xc.RECT{
			Left:   x,
			Top:    top,
			Right:  x + cellIconSize,
			Bottom: top + cellIconSize,
		}
		p.Icon(icon, &ir, iconColor, 2)
		x += cellIconSize + cellIconGap
	}
	if f := xui.FontHandle(t.FontDefault); f != 0 {
		p.Draw.SetFont(f)
	}
	tr := rc
	tr.Left = x
	tr.Right -= cellPadX
	if tr.Left >= tr.Right || text == "" {
		return
	}
	p.Draw.SetClipRect(&tr)
	p.Text(text, &tr, t.Foreground,
		xcc.TextAlignFlag_Left|xcc.TextAlignFlag_Vcenter|xcc.TextFormatFlag_NoWrap)
	p.Draw.ClearClip()
}
