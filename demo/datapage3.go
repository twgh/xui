package main

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/twgh/xcgui/widget"
	"github.com/twgh/xcgui/xc"
	"github.com/twgh/xui"
	ui "github.com/twgh/xui/components"
	"github.com/twgh/xui/icons"
)

// ===== 页 22: 数据3(单元格控件矩阵) =====
//
// 一页看完 DataColumn.Cell 的十种真实控件: 常显输入框 / 时间 / 颜色 / 单按钮在这里,
// 开关 / 下拉 / 复选在「数据」页, 日期 / 评分在「数据2」页。

// 数据3 表的列下标, 与 buildDataPage3 的 DataColumn 顺序一致。
const (
	cCellColName = iota
	cCellColNote
	cCellColTime
	cCellColColor
	cCellColButton
)

func buildDataPage3(body *widget.LayoutEle) {
	// 铺满型页面: 表格跟随窗口长高(同「数据」页), 不在下方留一大片空白。
	_, v := stretchCard(body.Handle, 10)
	xui.ItemFill(ui.NewCardTitle(0, 0, 0, "单元格控件", v.Handle))
	xui.ItemFill(ui.NewLabel(0, 0, 0, 40,
		"DataColumn.Cell 的真实控件: 常显输入框(原生 Edit) / 时间框 / 颜色选择 / 单按钮 / 多按钮操作。每可见行一个实例、滚动复用, "+
			"控件列自动只读(双击不弹共享输入框), 点击由控件自己消费 —— 输入框的回调里只改数据即可, 光标不会被刷新顶到末尾。",
		v.Handle).SetMuted().SetAutoWrap())
	xui.ItemFillHeight(v)

	// 每行的原始数据: 备注 / 提醒时间 / 标记色都由单元格控件读写这一份。
	// 30 行 / 每页 10 行: 翻开下一页能直接看出控件实例被复用后回填的是新行的值。
	rows := [][]string{
		{"同步任务 1", "每天 03:00 全量同步", "03:00", "#3b82f6"},
		{"备份任务 1", "保留最近 30 天", "01:30", "#22c55e"},
		{"清理任务 1", "仅清空缓存目录", "22:00", "#f59e0b"},
		{"报表任务 1", "周一早上生成周报", "08:15", "#a855f7"},
		{"索引任务 1", "增量索引, 失败重试 3 次", "04:45", "#ef4444"},
		{"告警任务 1", "只推送严重级别", "18:20", "#06b6d4"},

		{"同步任务 2", "只同步变更过的文件", "03:30", "#8b5cf6"},
		{"备份任务 2", "冷备到归档盘", "02:10", "#10b981"},
		{"清理任务 2", "清空 30 天前的日志", "21:00", "#f43f5e"},
		{"报表任务 2", "每天生成日报", "07:45", "#0ea5e9"},
		{"索引任务 2", "全量重建, 停写窗口内跑", "05:00", "#eab308"},
		{"告警任务 2", "值班群 @所有人", "19:00", "#ec4899"},

		{"同步任务 3", "手动触发, 不做定时", "10:00", "#6366f1"},
		{"备份任务 3", "每周日打包上传", "09:20", "#14b8a6"},
		{"清理任务 3", "只清临时目录", "23:10", "#fb923c"},
		{"报表任务 3", "月底汇总, 需要审批", "16:30", "#d946ef"},
		{"索引任务 3", "只重建失败的分片", "06:15", "#84cc16"},
		{"告警任务 3", "仅邮件, 不推 IM", "", "#0891b2"}, // 空时间: 显示占位符

		{"同步任务 4", "跨机房同步, 限速 50MB/s", "00:30", "#f97316"},
		{"备份任务 4", "异地备份, 保留 90 天", "02:50", "#4ade80"},
		{"清理任务 4", "清理回收站", "22:45", "#facc15"},
		{"报表任务 4", "季度报表, 含图表", "11:00", "#c084fc"},
		{"索引任务 4", "低峰期滚动重建", "05:30", "#38bdf8"},
		{"告警任务 4", "短信 + 邮件双通道", "17:10", "#fda4af"},

		{"同步任务 5", "整点增量, 错过补跑", "00:15", "#0ea5e9"},
		{"备份任务 5", "数据库逻辑备份", "01:00", "#22d3ee"},
		{"清理任务 5", "清理 90 天前的快照", "23:30", "#a3e635"},
		{"报表任务 5", "推广日报, 含同比", "09:05", "#e879f9"},
		{"索引任务 5", "分词器升级后重建", "06:40", "#fbbf24"},
		{"告警任务 5", "静默期不发, 只记日志", "21:25", "#2dd4bf"},
	}
	cols := []ui.DataColumn{
		{Title: "任务", Width: 120},
		{Title: "备注(常显输入框)", Cell: ui.InputCell(
			func(row int) string { return rows[row][cCellColNote] },
			func(row int, s string) {
				rows[row][cCellColNote] = s
				fmt.Printf("输入框: %s → %q\n", rows[row][cCellColName], s)
			})},
		{Title: "提醒时间", Width: 116, Cell: ui.TimePickerCell(
			func(row int) (int, int, bool) { return splitClock(rows[row][cCellColTime]) },
			func(row int, h, m int, ok bool) {
				if !ok { // 弹层底部"清空"
					rows[row][cCellColTime] = ""
					fmt.Printf("时间: %s → 未设置\n", rows[row][cCellColName])
					return
				}
				rows[row][cCellColTime] = fmt.Sprintf("%02d:%02d", h, m)
				fmt.Printf("时间: %s → %s\n", rows[row][cCellColName], rows[row][cCellColTime])
			})},
		{Title: "标记色", Width: 148, Cell: ui.ColorPickerCell(
			func(row int) string { return rows[row][cCellColColor] },
			func(row int, hex string) {
				rows[row][cCellColColor] = hex
				fmt.Printf("颜色: %s → %s\n", rows[row][cCellColName], hex)
			})},
		{Title: "操作", Width: 84, NoHide: true, Cell: ui.ButtonCell("查看", func(row int) {
			fmt.Printf("按钮: 查看 %s(%s, %s)\n", rows[row][cCellColName], rows[row][cCellColTime], rows[row][cCellColColor])
		})},
		{Title: "更多", Width: 132, NoHide: true, Cell: ui.ButtonGroupCell([]ui.CellButton{
			{Icon: icons.IconPencil, Variant: ui.ButtonGhost, OnClick: func(row int) {
				fmt.Printf("多按钮: 编辑 %s\n", rows[row][cCellColName])
			}},
			{Icon: icons.IconTrash2, Variant: ui.ButtonGhost, OnClick: func(row int) {
				fmt.Printf("多按钮: 删除 %s\n", rows[row][cCellColName])
			}},
		})},
		// 对照: 同一格里的 3 个动作钮不建元素, 由 Render 自绘 + OnCellClickAt 命中。
		{Title: "图标操作", Width: 104, NoHide: true, Render: func(p *xui.Painter, c ui.DataCell) {
			ui.PaintIconButtonsCell(p, c, cCellIconActions)
		}},
	}
	dt := ui.NewDataTable(0, 0, 0, 0, v.Handle, cols,
		ui.WithDataTableNoSearch(),        // 矩阵演示不需要关键字筛选
		ui.WithDataTableColumnToggle(),    // 工具栏「视图」: 列头隐藏掉的列要从这里勾回来
		ui.WithDataTablePageSize(10))
	xui.ItemFill(dt)
	xui.ItemFillHeight(dt) // 表格吃满卡片剩余高度(铺满型页面)
	dt.OnCellClickAt(func(row, col int, cell xc.RECT, x, y int32) {
		if col < 0 || col >= len(cols) || cols[col].Title != "图标操作" {
			return
		}
		switch ui.CellIconButtonAt(cell, len(cCellIconActions), x, y) {
		case 0:
			fmt.Printf("图标: 编辑 %s\n", rows[row][cCellColName])
		case 1:
			fmt.Printf("图标: 复制 %s\n", rows[row][cCellColName])
		case 2:
			fmt.Printf("图标: 删除 %s\n", rows[row][cCellColName])
		}
	})
	dt.SetRows(rows)
}

// cCellIconActions 是「图标操作」列自绘的三个动作钮(顺序 = 命中下标)。
var cCellIconActions = []string{icons.IconPencil, icons.IconCopy, icons.IconTrash2}

// splitClock 把 "HH:mm" 拆成时 / 分; 空串或解析失败返回 ok=false(时间框画占位符)。
func splitClock(s string) (int, int, bool) {
	if s == "" {
		return 0, 0, false
	}
	h, m, ok := strings.Cut(s, ":")
	if !ok {
		return 0, 0, false
	}
	hh, err1 := strconv.Atoi(h)
	mm, err2 := strconv.Atoi(m)
	if err1 != nil || err2 != nil {
		return 0, 0, false
	}
	return hh, mm, true
}
