> 台账索引: [ANTD-AUDIT.md](../ANTD-AUDIT.md)

## 八、Pagination

### 8.1 结论

antd Pagination 的价值在**完整分页语义**: 受控 / 非受控页码、总页数折叠与省略号、上一页 / 下一页(含文字链接口径)、每页条数切换与 `pageSizeOptions`、快速跳转 `showQuickJumper`、`showTotal` 总数与当前区间、简洁形态、尺寸档、整控件禁用、单页隐藏、对齐方式, 以及改 `pageSize` 时的 `recommendPage` 位置保持。视觉全部换成 shadcn(`pagination.tsx` + Button 的 ghost / outline), 不搬 antd 蓝色选中底与 24 / 40 尺寸档。

本库有两个承担分页的形态: ① 独立 `pagination`(`components/pagination.go`, 单元素自绘: 完整 / 简洁 / 仅导航 / 仅图标、固定 7 槽折叠、上一页 / 下一页、键盘方向键逐条移动、focus-visible 环); ② `DataTable` 内置页脚(总行数 + 每页行数 Select + 第 x / y 页 + 首页 / 上一页 / 下一页 / 末页, 服务端分页走 `OnQueryChange`)。antd Table 的 `pagination` 是内嵌的 Pagination 实例; 本库表格页脚不走 `pagination` 组件, 两套形态按载体分工。结论: **不新增组件**, 缺口按 8.7 批次补在现有 `pagination` 与 `DataTable` 页脚上; `itemRender` / `classNames` 等 React 插槽与 DOM 属性归 8.3 不搬。

### 8.2 特性汲取表

| 编号 | 特性 | antd 语义 | 本库处理 | 优先级 | 状态 |
|---|---|---|---|---|---|
| PAG1 | 基础分页 / 受控页码与总数 | `total`(默认 0)、`current` / `defaultCurrent`(1)、`pageSize` / `defaultPageSize`(10)、`onChange(page, pageSize, info?)`; 页码越界夹取 | 已落地: `SetTotal` / `SetPageSize` / `SetPage` / `Page` / `PageCount` + `OnChange(func(page int))`; 页码 1 起、默认每页 10、总页数至少 1、越界夹紧; 受控由调用方在 `OnChange` 里 `SetPage`(程序化 `SetPage` 不回调); 不设 `defaultCurrent`(构造后 `SetPage` 即初始值); `OnChange` 只给页码, 每页条数变化在 `DataTable` 走 `OnQueryChange` | P0 | 已落地 |
| PAG2 | 页码折叠 / 省略号 / 上一页下一页 | 页数多时首末页 + 省略号折叠; 「上一步和下一步」示例可改文字链接; 到端点禁用 | 已落地: 超过 7 页固定 7 槽三段折叠(首段 / 中段 / 末段), 槽位恒定防整行宽度跳位; 省略号为 MoreHorizontal 图标不可点不可聚焦; 上一页 / 下一页 = chevron + 文案(`WithPrevText` / `WithNextText`, 文字链接口径已覆盖), 到边界 50% 透明不可点; 四种形态: 完整 / 简洁(`WithPaginationSimple`) / 仅导航(`WithPaginationNavOnly`) / 仅图标(`WithPaginationHideText`) | P0 | 已落地 |
| PAG3 | 每页条数切换 | `showSizeChanger`(boolean 或 SelectProps)、`pageSizeOptions` 默认 `10/20/50/100`、`total > totalBoundaryShowSizeChanger(50)` 时默认开、`onShowSizeChange(current, size)` | 部分落地: 由 `DataTable` 页脚承担 —— 「每页」标签 + 原生 Select(默认 `10/20/30/40/50`, `WithDataTablePageSizes` 可配), 页脚始终显示(不对齐 antd 的 total>50 阈值); 改每页条数回第一页(`recommendPage` 见 PAG4); 独立 `Pagination` 不含切换器, 需要时用 `WithPaginationNavOnly` + 外部 `Select` 组合; `onShowSizeChange` 不另设, DataTable 统一走 `OnQueryChange` | P1 | 部分落地 |
| PAG4 | 改每页条数保留位置 | 6.7 起 `onChange(page, pageSize, info.recommendPage)`: `pageSize` 变化时给出保留当前数据位置的推荐页码 | 已落地: `DataTable` 页脚 `WithDataTableKeepPageOnResize(on ...bool)`(默认关; 不传参开启 / 传 false 关闭): 改每页行数时按旧页首行序号换算新页码 `(page*oldSize)/newSize` 并夹取(`dataKeepPage`), `OnPageChange` / `OnQueryChange` 给出换算后的页码; 未开启时保持回第一页; 排序 / 筛选仍回首页, 独立 `Pagination` 无该概念 | P2 | 已落地 |
| PAG5 | 快速跳转 | `showQuickJumper`(boolean 或 `{goButton}`): 「跳至 [ ] 页」输入框, 回车或 goButton 跳转(越界夹取) | 已落地: `DataTable` 页脚 `WithDataTableQuickJumper(on ...bool)`(默认关)加「跳至 [ ] 页」输入框(复用 `Input` 前缀 / 后缀弱化文字 + 聚焦全选, 不增 Tab 站点); 回车 **或失焦** 提交, 越界夹取到 `[1, PageCount]`, 非数字 / 空串回填当前页, 合法跳页后同步回填新页码; 非法 / 原页不触发 `OnPageChange` / `OnQueryChange`; 独立 `Pagination` 仍保持纯链接块(不内嵌 Edit, 形态待评估) | P1 | 已落地 |
| PAG6 | 显示总数与区间 | `showTotal(total, range)` 自定义文本; 常见「Total 85 items」与「1-20 of 85 items」(`range` 为当前起止序号) | 已落地: `DataTable` 页脚 `WithDataTableTotalFormatter(func(total, from, to int) string)`: 回调拿当前数据集总数(本地筛选后 / 远程 `remoteTotal` / 虚拟单页全量)与当前页起止序号(1 起, 空数据 0/0, 末页夹到 total), 返回空串清空文本; 未设置时保持「共 N 行」/「筛选出 x / y 行」; 勾选统计仍优先显示; 独立 `Pagination` 不画总数, 由外部 `Label` 组合 | P1 | 已落地 |
| PAG7 | 简洁形态 | `simple` 显示「当前页/总页数」+ 前后箭头, 中段页码区是输入框(可键入跳页); `{readOnly: true}` 关闭输入 | 已落地(shadcn 口径): `WithPaginationSimple` 只显示页码、不显示上一页 / 下一页, 对齐 shadcn 文档的 Simple 示例; 与 antd `simple` 的「1/5 + 输入框」形态不同 —— 可输入跳页归 PAG5, `readOnly` 不另做 | P1 | 已落地 |
| PAG8 | 整控件禁用 | `disabled`: 整块分页失效置灰, 页码 / 箭头 / 跳转 / 大小切换均不可操作 | 已落地: `WithPaginationDisabled()` / `SetDisabled(bool)` / `Disabled()`: 整条按 `disabled:opacity-50` 把前景 / 边框 / 省略号颜色与宿主底色 `Card` 对半预混, 无悬停 / 按压位移 / 焦点环, 不可点 / 不可键盘 / 退出 Tab(`Enable` + `EnableFocus` + `EnableSwitchFocus` 关闭, 指针 not-allowed); 程序化 `SetTotal` / `SetPageSize` / `SetPage` 仍生效, 解除后恢复 | P1 | 已落地 |
| PAG9 | 隐藏单页 | `hideOnSinglePage`: 只有一页时隐藏分页器(默认 false) | 已落地: `WithPaginationHideOnSinglePage()` / `SetHideOnSinglePage(bool)`: 页数 ≤ 1 时不绘制条目、不响应命中 / 键盘且退出 Tab, 元素高与布局项高度声明一起收为 0(父级流式布局随之收缩); 恢复时原样写回并逐级重排祖先, 不用 `Show(false)`(避免布局项声明被重置为 Disable, 见 DESIGN 第八节 197); 页数回到 ≥ 2 自动展开 | P1 | 已落地 |
| PAG10 | 尺寸档 | `size`: `large` 40 / `medium` 32 / `small` 24 三档 | 已落地: `WithPaginationSize(SelectSize)`: 只取 default 32 / sm 28 两档(不做 24 / 40); sm 链接方形 28、文字 13、图标间距 4、上一页 / 下一页内边距收窄(5 / 8)、圆角按按钮 sm 同口径 `min(--radius-md, 12)`; `cy <= 0` 按尺寸档默认高; 隐藏文字仍是同尺寸方形 | P2 | 已落地 |
| PAG11 | 对齐方式 | `align: start \| center \| end`(5.19): 分页条在容器内左 / 中 / 右 | 已落地: `WithPaginationAlign(PaginationAlign)`(`PaginationAlignCenter` 默认 / `PaginationAlignStart` / `PaginationAlignEnd`): 只改链接条内容起点(`pagContentX`), 窄容器放不下仍夹到左缘; 不涉及 `DataTable` 页脚 | P2 | 已落地 |
| PAG12 | 收起部分页码 | `showLessItems`: 减少显示的页码槽位(如 5 页码减到 3 个), 适合窄容器 | 已落地: `WithPaginationCompact()`: 页数 > 5 时折叠从 7 槽缩到恒定 5 槽(靠前 `[1][2][3][…][n]` / 靠后 `[1][…][n-2][n-1][n]` / 中段 `[1][…][p][…][n]`, 页数 ≤ 5 全列); 槽位数恒定防宽度跳, 键盘 / 命中 / 焦点环沿用同一套条目序列 | P2 | 已落地 |

### 8.3 不搬

- **antd 视觉与 token**: `#1677ff` 激活字色 / 蓝色悬停、`itemActiveBg`、`itemSize` 32 / `itemSizeSM` 24 / `itemSizeLG` 40、`borderRadius` 6 / 8、大小切换器与简化形态的样式 —— 全部换成 shadcn 令牌与现有 `pagination.tsx` 几何(链接 32 方形、rounded-lg、ghost / outline、gap-2、省略号 MoreHorizontal; `sm` 若做只走 28 档)。
- **`itemRender(page, type, originalElement)` 与自定义条目渲染**: `Pagination` 为单元素自绘, 无逐条目元素 / ReactNode 渲染钩子; 桌面无 SEO `<a href>` / Router Link 需求(翻页走 `OnChange`), 自定义前后页文案已由 `WithPrevText` / `WithNextText` 覆盖。
- **`components` 插槽(6.6 替换 sizeChanger)与 `SelectProps` 透传**: React 组件级替换概念; 本库用独立 `Select` 或 `DataTable` 页脚内置选择器。
- **`classNames` / `styles` 语义化结构(6.0)**: DOM 概念, 不做组件级样式钩子。
- **`showTitle` 原生 tooltip 页码提示**: 浏览器 `title` 属性; 桌面需要提示可另配 `Tooltip`, 不在分页内建。
- **`responsive` 屏幕断点自动尺寸**: 尺寸档本身暂缓(PAG10), 桌面热区保持固定 32, 不按窗口宽度自动切档; 窄容器由流式布局与 `WithPaginationHideText` 处理。
- **`simple` 的「1/5 + 输入框」形态与 `{readOnly}`**: 本库简洁形态对齐 shadcn(只有页码), 可输入跳页归 PAG5, 不再叠第二套简单形态。
- **尺寸档 `large` 40 / `small` 24**: 本库输入类组件口径只取 default 32 / sm 28, 不搬 24 / 40。
- **`totalBoundaryShowSizeChanger` 自动阈值**: `DataTable` 页脚始终显示每页选择器(页脚本来就有), 不按 `total` 阈值隐藏。
- **DOM / 无障碍 / 路由属性**: `href` / Next.js `<Link>`、`aria-current` / `aria-label`、`onChange` 第三参 `info` 对象、`onShowSizeChange` 独立回调(`DataTable` 统一 `OnQueryChange`)、RTL 镜像 —— 桌面无对应物。

### 8.4 shadcn 映射

```
[上一页] [1] [2] … [n] [下一页]                   ← 独立 Pagination: 单元素自绘, 内容居中
   └─ 当前页 outline; 其余 ghost; 省略号 MoreHorizontal; gap-2
[共 120 行]  每页 [10 ▾]  第 3 / 12 页  [⏮][◀][▶][⏭]  跳至 [ 3 ] 页   ← DataTable 页脚(总行数 / 每页 / 翻页 / 跳转)
```

| 部位 | 规格 |
|---|---|
| 链接条(现有) | 沿用 `pagination.tsx` + Button: 页码 / 省略号 32×32(`size-8`)、rounded-lg、条目间距 2(`gap-0.5`); 当前页 outline(`bg-background` + `border-border`, 悬停 `bg-muted`)、其余 ghost(悬停 `bg-muted`); 上一页 / 下一页 = 图标 16 + 文案, 靠图标侧 6 / 靠文字侧 10、图标与文字间距 6; 内容水平居中, 窄容器左对齐兜底; `focus-visible` 环画在条目上(ring-3 ring-ring/50), 按下位移 1px |
| 整体禁用(PAG8, 已落地) | 整条按 50% 预混(与 Button / Checkbox / Slider 禁用口径一致, 前景 / 边框 / 省略号颜色与宿主底色 `Card` 对半混); 不响应悬停 / 点击 / 键盘, 不画焦点环; 退出 Tab |
| 单页隐藏(PAG9, 已落地) | 不绘制条目、命中与键盘全部失效、退出 Tab; 元素高与布局项高度一起收为 0(父级流式布局收缩), 恢复时写回原声明; 不用 `Show(false)` |
| 快速跳转(PAG5, 已落地) | `DataTable` 页脚 `Input`(h-28 sm 档宽 104, `Input` 自带前缀「跳至」/ 后缀「页」弱化文字, 聚焦全选): 回车提交并夹取到 `[1, PageCount]`, 非数字 / 空串回填当前页; 与其他页脚控件同高 32 基线 |
| 总数区间(PAG6, 已落地) | `DataTable` 页脚左侧 `totalLabel` 沿用 muted text-sm; 默认「共 n 行」/「筛选出 x / y 行」; `WithDataTableTotalFormatter` 可改成「第 a-b 条 / 共 n 条」等自定义格式(空串清空); 独立形态由外部 `Label` 组合 |
| 对齐(PAG11, 已落地) | `WithPaginationAlign(PaginationAlignStart/Center/End)` 只改链接条内容起点, 窄容器夹到左缘; 不涉及 DataTable 页脚(页脚是左右两端布局) |
| 尺寸档(PAG10, 已落地) | `WithPaginationSize(SelectSize)`: default 32 / sm 28 两档(不做 24 / 40); sm 文字 13、图标-文字间距 4、上一页 / 下一页内边距 5 / 8、圆角 `min(--radius-md, 12)`; 文字与图标居中、隐藏文字仍是同尺寸方形 |
| 紧凑槽位(PAG12, 已落地) | `WithPaginationCompact()`: 页数 > 5 时 7 槽折叠 → 5 槽(靠前 / 靠后带相邻页, 中段首末 + 当前页), 槽位数恒定; 省略号仍不可点 / 不可聚焦 |
| 装饰 / 焦点 | 省略号、提示文字与空白不建可聚焦元素; 若新增独立文字 / 分隔元素必须 `EnableMouseThrough(true)` + `EnableFocus(false)` + `EnableDrawFocus(false)`(见 DESIGN 210) |

### 8.5 建议 API

```go
// 已有(保持不变)
func NewPagination(x, y, cx, cy int32, hParent int, opts ...PaginationOption) *Pagination
WithPrevText(s string) / WithNextText(s string)
WithPaginationSimple() / WithPaginationNavOnly() / WithPaginationHideText()
SetTotal(total int) *Pagination
SetPageSize(size int) *Pagination
SetPage(page int) *Pagination   // 程序化写入不触发 OnChange
Page() int / PageCount() int
OnChange(fn func(page int)) *Pagination

// 批次 A 已落地(2026-12-25): 整体禁用 / 单页隐藏(PAG8 / PAG9)
WithPaginationDisabled() PaginationOption
func (g *Pagination) SetDisabled(v bool) *Pagination
func (g *Pagination) Disabled() bool
WithPaginationHideOnSinglePage() PaginationOption
func (g *Pagination) SetHideOnSinglePage(v bool) *Pagination

// 批次 B 已落地(2026-12-27): 尺寸档 / 对齐 / 紧凑槽位(PAG10 / PAG11 / PAG12)
type PaginationAlign int // PaginationAlignCenter(默认) / PaginationAlignStart / PaginationAlignEnd
WithPaginationAlign(a PaginationAlign) PaginationOption
WithPaginationSize(s SelectSize) PaginationOption // 仅 default 32 / sm 28
WithPaginationCompact() PaginationOption          // 紧凑槽位(5 槽恒定)

// DataTable 页脚扩展: PAG5 / PAG6 已落地(批次 A), PAG4 已落地(批次 B)
WithDataTableQuickJumper(on ...bool) DataTableOption                            // 已落地: 页脚「跳至 [ ] 页」, 默认关
WithDataTableTotalFormatter(fn func(total, from, to int) string) DataTableOption // 已落地: 总数 / 区间文本
WithDataTableKeepPageOnResize(on ...bool) DataTableOption                        // 已落地: 改每页行数保留位置(默认关, 保持现有回首页)
```

### 8.6 交互与键盘

- **值模型(现有)**: 页码 1 起; `SetTotal` / `SetPageSize` / `SetPage` 都会夹到 `[1, PageCount]`(`PageCount` 至少 1, `total=0` 仍是一页); 程序化修改不触发 `OnChange`, 只有鼠标点击(按下与抬起落在同一可点条目)触发; 到首 / 末页时上一页 / 下一页禁用且不可命中。
- **折叠(现有)**: ≤7 页全部列出; 超过 7 页固定 7 槽三段(首段 / 中段 / 末段); 省略号不可点也不可聚焦。
- **鼠标与焦点(现有)**: 悬停走 `HoverItem`(150ms + 缓动, 下标为键); 当前页 outline、其余 ghost; 按下位移 1px; 键盘焦点 `focus-visible` 环画在当前条目上(鼠标点击不画); 点击后焦点落在被点条目。
- **键盘(现有)**: 整块是单个 Tab 站点(与 antd 每个链接一个 Tab 站点的浏览器口径不同, 省 Tab 次数); 进入后 ← / → / ↑ / ↓ 在可点条目间移动(跳过省略号与边界禁用项)、Home / End 到首末、Enter / Space 激活, 到端点不循环; 键盘处理挂窗口级 `KeyDown`(元素开 `EnableSwitchFocus` 后框架会先吃掉方向键, 故不能在元素回调里拦, 见源码注释)。
- **DataTable 页脚(现有)**: 左侧总行数(筛选中「筛选出 x / y 行」, 勾选时显示已选统计); 右侧「每页」Select + 「第 x / y 页」+ 首页 / 上一页 / 下一页 / 末页(到端点禁用); 排序 / 筛选 / 改每页行数回第一页; 服务端分页下翻页 / 改行数 / 排序 / 筛选统一回调 `OnQueryChange(DataTableQuery{Page(0 起), PageSize, Filter, Sorts})`。
- **批次 A 新增(已落地)**: `disabled` 整条 50% 预混且不可点 / 不可键盘 / 退出 Tab / 无焦点环, 程序化 `SetTotal` / `SetPageSize` / `SetPage` 仍生效(PAG8); `hideOnSinglePage` 在页数 ≤ 1 时整块无条目无命中、元素高与布局项高度收为 0, 页数回到 ≥ 2 恢复原高并重排祖先(PAG9); `DataTable` 页脚快速跳转聚焦全选当前页码, 回车或失焦提交并夹取到 `[1, PageCount]`, 非数字 / 空串回填当前页, 合法跳页 / 非法输入都同步回填当前页码, 原页不重复触发回调(PAG5); 总数格式化回调拿数据集总数与当前页起止序号(空数据 0/0, 末页 to 夹到 total), 返回空串清空, 勾选统计仍优先(PAG6); 独立 `Pagination` 翻页(鼠标点击 / 键盘激活)在 `OnChange` 回调之后对元件立即重绘(不整窗重绘), 连点下一页即时响应。
- **批次 B 新增(已落地)**: 尺寸档 default 32 / sm 28(`WithPaginationSize`): sm 链接方形 28、文字 13、图标间距 4、上一页 / 下一页内边距同步收窄(5 / 8), 上一页 / 下一页宽度按新字体重新量, 焦点环 / 按下位移 / 禁用预混几何随之(PAG10); 对齐 `WithPaginationAlign`: start / center / end 只改内容起点, 窄容器夹到左缘(PAG11); 紧凑槽位 `WithPaginationCompact`: 页数 > 5 时恒定 5 槽(靠前 / 靠后带相邻页, 中段首末 + 当前页), 键盘移动 / Home/End / 焦点环沿用同一序列(PAG12); `DataTable` 开启 `WithDataTableKeepPageOnResize` 后改每页行数按旧页首行换算新页码并夹取(`OnPageChange` / `OnQueryChange` 给出换算后的页码), 排序 / 筛选仍回首页(PAG4)。

### 8.7 落地批次

1. **批次 A(P1 交互补齐)** — 已落地: PAG8 整体禁用(`WithPaginationDisabled` / `SetDisabled` / `Disabled`)、PAG9 单页隐藏(`WithPaginationHideOnSinglePage` / `SetHideOnSinglePage`)、PAG6 总数区间与自定义格式化(`WithDataTableTotalFormatter`)、PAG5 快速跳转(`WithDataTableQuickJumper`, `DataTable` 页脚「跳至」输入; 独立 `Pagination` 形态待评估)。
2. **批次 B(P2 形态与扩展)** — 已落地: PAG10 尺寸档(`WithPaginationSize`, default 32 / sm 28)、PAG11 对齐(`WithPaginationAlign`)、PAG12 紧凑页码槽位(`WithPaginationCompact`, 恒定 5 槽)、PAG4 改每页条数保留位置(`DataTable` 的 `WithDataTableKeepPageOnResize`)。
3. 其余按 8.3 不搬。每批落地后: 更新本表状态 → `已落地`, 完成记录进 [CHANGELOG.md](../CHANGELOG.md); 不写日期。

### 8.8 实现前探针验证

- 整体禁用(PAG8): 透明元素重绘不擦底(见 DESIGN 28) —— 禁用后旧悬停 / 焦点环像素不能残留; 禁用时不进 Tab(或进了不响应)与 `EnableFocus` / `AttachWindow` 登记口径; 解除禁用后悬停 / 焦点恢复; 程序化 `SetPage` 仍更新页码。
- 单页隐藏(PAG9): 隐藏时元素占位还是 0 高? 已改为元素高与布局项高度一起收为 0 并逐级重排祖先(不用 `Show(false)`, 规避 DESIGN 197); 隐藏后旧条目像素清干净; 键盘 / 命中全部失效; 页数从 1 变 2(或反向)时立即重绘与可操作。
- 快速跳转(PAG5): `DataTable` 页脚窄容器下「跳至 [ ] 页」是否被挤出 / 换行; 原生 Edit 与筛选框 / 每页 Select 的 Tab 顺序; 回车提交后的夹取与首页 / 末页按钮禁用状态同步; 空串 / 非数字 / 0 / 超页数输入的口径; 中文 IME 组合输入不误跳; 远程分页只触发一次 `OnQueryChange`。
- 总数区间(PAG6): 筛选后分母取筛选结果、区间按当前页 × 每页行数计算、末页 `to` 夹到 total; 0 行、远程分页(`remoteTotal`)与虚拟滚动页脚(无翻页)的文本; 自定义格式化返回空串时的占位。
- 改每页行数保位(PAG4): 旧 `(page, oldSize)` 到新页码的换算与夹取; 远程 query `Page` 同步; 与排序 / 筛选回首页互不干扰。
- 尺寸档 / 对齐(PAG10 / PAG11): sm 28 档文字 / 图标居中与上一页 / 下一页宽度重算; 对齐在窄容器仍夹取; 与 `DataTable` 页脚 32 高控件基线对齐; 150% DPI 下像素对照。
- 主题 / 暗色: 禁用预混、悬停、outline 当前页、focus-visible 环在亮 / 暗主题的令牌; 切主题重绘 (paint 实时取令牌, 不缓存颜色)。
- 分发: 改动在 `pagination.go` / `datatable.go` 内, 若新增 helper 同步 `registry.json` 的 `pagination` / `data-table` 闭包; 临时项目 `add pagination` / `add data-table` / `add --all` 后 `go build ./ui` 通过; `go test ./...` / `go vet ./...` 全绿。

**实测(批次 A)**: 单测已验证 —— `TestPaginationDisabledAndHidden` / `TestPaginationShouldHide`(禁用 / 隐藏后条目不可点、键盘寻址为空、单页条件)、`TestDataQuickJumpPage`(合法 / 前后空白 / 0 与负数夹到 1 / 超页数夹到末页 / 空格与小数非法)、`TestDataTablePageRange`(本地中页 / 末页不满 / 空数据 0-0 / 远程 remoteTotal / 虚拟单页全量)、`TestDataTableQuickJumpAndFormatterOptions`; 另修了两处实现细节: `hideOnSinglePage` 折叠走"记住元素高与布局项高度声明 → 收为 0 → 恢复写回 + 逐级重排祖先"而非 `Show(false)`(规避 DESIGN 197), `Pagination` 闭包补 `cursor.go`(controlCursor 指针); demo 导航2 页已补「整体禁用」「单页隐藏(条数 5↔50)」「数据表页脚：跳至 + 总数区间」示例; `go test ./...` / `go vet ./...` / `go build ./...` 全绿, 临时项目 `add pagination` / `add data-table` / `add --all` 后 `go build ./ui` 均通过。仍待验收: demo 实机点击(禁用不可点 / 单页隐藏折叠展开后卡片无空白与残影 / 页脚「跳至」回车跳页与越界夹取)、暗色主题、150% DPI 像素对照。

**实测(批次 B)**: 单测已验证 —— `TestPaginationCompactLinks`(20 页逐页恒定 5 槽 + 三种排布 + ≤5 页全列 + 非紧凑仍 7 槽)、`TestPaginationSizeAndAlign`(default 32 / sm 28、sm 字体 13 / 圆角 cap 12 / 内边距收窄、start / center / end 与窄容器夹取)、`TestDataKeepPage`(旧页首行换算与非法值)、`TestDataTableKeepPageOption`(默认关 / 无参开 / false 关); demo 导航2 页补「尺寸档 sm 28」「紧凑槽位」「对齐: 靠左 / 靠右」「数据表: 改每页行数保留位置」示例; `go test ./...` / `go vet ./...` / `go build ./...` 全绿, `registry.json` 的 `pagination` 闭包补 `select_model.go`(SelectSize), 临时项目 `add pagination` / `add data-table` / `add --all` 后 `go build ./ui` 均通过. 实机验收(demo 导航2, 150% DPI): 默认与 sm 的当前页方形实测 48 / 42 物理像素(= 32 / 28 逻辑像素), sm 行文字与间距同步收窄; 紧凑槽位显示 `1 … 10 … 20` 恒定 5 槽; 对齐靠左 / 靠右分别贴内容区左右缘且不被裁切; 「改每页行数保留位置」表从第 3 / 9 页(5 行, K-11..K-15)切到每页 10 行后停在第 2 / 5 页且首行仍为 K-11; 暗色主题下当前页 outline、悬停态与整体禁用 50% 预混正常。

### 8.9 验收要点

- 既有能力不回归: 四种形态、固定 7 槽折叠与等宽稳定、上一页 / 下一页内距与图标间距、边界禁用 50%、鼠标命中与按下位移、单 Tab 站点 + 方向键 / Home / End / Enter / Space、focus-visible 环、程序化 `SetPage` 不回调; `DataTable` 页脚总行数 / 每页 Select / 第 x/y 页 / 四向翻页按钮与服务端 `OnQueryChange`。
- PAG8: 整体禁用不可点 / 不可键盘 / 无悬停 / 无焦点环 / 50% 预混, 程序化 `SetTotal` / `SetPage` 仍生效, 解除后恢复。
- PAG9: 页数 ≤ 1 时整块无条目无命中, 元素高度收为 0 且父级流式布局随之收缩; 从 1 页变多页立即恢复原高与可操作。
- PAG5: 快速跳转输入合法页码回车跳到该页(越界夹取), 非法输入不崩; 远程分页触发一次 `OnQueryChange`; 页脚窄容器不溢出。
- PAG6: 总数 / 区间随筛选、页码、每页行数更新, 末页与 0 行口径正确, 自定义格式化可用。
- PAG4: 开启 `WithDataTableKeepPageOnResize` 后改每页行数首条数据位置保持, 换算页码夹取正确, 排序 / 筛选仍回首页; 默认关闭时行为不变。
- PAG10 / PAG11 / PAG12: default / sm 两档像素与宽度重算(含隐藏文字方形); 对齐左右夹取; 紧凑槽位 5 槽恒定不跳。
- 暗色主题、150% DPI、纯装饰元素无原生焦点框、`registry.json` 的 `pagination` / `data-table` 闭包逐组件单独安装 + `go build ./ui` 通过; demo 分页示例卡(nav2page)补禁用 / 跳转 / 单页隐藏示例; `go test ./...` / `go vet ./...` 全绿。

