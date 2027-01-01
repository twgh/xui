> 台账索引: [ANTD-AUDIT.md](../ANTD-AUDIT.md)

## 五、DatePicker

### 5.1 结论

antd DatePicker 在本库对应已有的 `date-picker`（自绘触发区 + `popoverPanel` + `calendar`）以及独立的 `calendar` / `time-picker`，不另起新组件。antd 页面里值得借鉴的是**粒度与边界语义**：`picker` 五种粒度（月 / 年 / 季 / 周）、`format`（自定义显示 + 多格式解析）、`allowClear` 清除钮与 `onClear`、`minDate` / `maxDate`（同时限制选日与面板切换）、`defaultPickerValue` / `pickerValue` + `onPanelChange`（面板日期控制）、任意日期 / 函数式预设、范围 `allowEmpty` 与 `previewValue` 悬停预览；触发区 / 弹层 / 面板的视觉与骨架继续按 shadcn（outline 触发区 + Popover + Calendar 格）。`showTime` / `disabledTime` / `onOk` / `showNow` 与 `multiple` 明确不做：时间由独立 TimePicker 承担，多选会把值模型与触发区形态一起推翻（理由见 5.3）。结论：**不新增组件**，把批次 A（P1）、批次 B（P2）与批次 C（P2）全部补在现有 `date-picker`（面板逻辑落在 `calendar.go`）上：`DatePickerType` 五种粒度、格式 / 分隔符、清除钮、`minDate` / `maxDate` 夹取、尺寸与整控件禁用、触发区键盘 / 焦点、面板受控与事件、页脚 / 预设扩展均已落地；批次 C 按单触发区形态落地范围 `allowEmpty`（逐端小 × 清空）/ 端点锁定 / `OnCalendarChange`、`WithDatePickerPreview` 悬停预览与 `WithDatePickerShowWeek` 周数列（核实 antd / rc-picker 源码：`showWeek` 是日期面板左侧 ISO 周数列，周粒度默认开）。

### 5.2 特性汲取表

| 编号 | 特性 | antd 语义 | 本库处理 | 优先级 | 状态 |
|---|---|---|---|---|---|
| DTP1 | 值与单选 | `value` / `defaultValue`（dayjs）、`onChange(date, dateString)`、清空回传 `null`；默认格式 `YYYY-MM-DD` | 已落地：`WithDatePickerValue` / `Value()` / `SetValue` / `Clear` / `OnChange(time.Time)`；`Text()` 给中文日期串、零值为未选；程序化 `SetValue` 不回调 | P0 | 已落地 |
| DTP2 | 年 / 月粒度（`picker=month/year`） | 12 个月 / 十年段 + 前后各 1 年的年份网格，选中即提交并关闭；默认显示 `YYYY-MM` / `YYYY`；RangePicker 同样支持 | 已落地：`WithDatePickerType(DatePickerMonth / DatePickerYear)`，月 3×4、年 3×4（当前十年段 + 前后各 1 年）网格复用格子悬停 / 选中令牌，回填归零到月首 / 1 月 1 日，默认中文显示 `2026年10月` / `2026年`；范围模式共用同一网格面板（起点 → 终点两次点击） | P1 | 已落地 |
| DTP3 | 周 / 季度粒度（`picker=week/quarter`） | 周视图整周可选（默认 `YYYY-wo`，周视图 `showWeek` 默认 true）；季度 4 格网格（`YYYY-\QQ`） | 已落地：同一套 `WithDatePickerType` 枚举；周按整行命中 / 悬停 / 选中并自动带 ISO 周数列，回填该周周一，显示 `2026年第43周`；季度 2×2 网格回填季首日，显示 `2026年第4季度`；键盘按网格 / 整周移动 | P2 | 已落地 |
| DTP4 | 格式与范围分隔符 | `format` 支持字符串 / 函数 / 格式数组（展示取第一个、解析支持多格式）；RangePicker `separator` 可换（默认箭头，6.3） | 已落地：默认按粒度中文格式（日期 / 周 / 月 / 季 / 年）；`WithDatePickerFormat(layouts ...string)`（Go 时间布局：第一个显示、其余供解析）、`WithDatePickerFormatFunc(fn)` 自定义显示、`WithDatePickerSeparator(s)`（默认 `" - "`）；可输入形态按多布局解析；范围单触发区仍用单一 placeholder | P1 | 已落地 |
| DTP5 | 清除（`allowClear` / `onClear`） | 默认显示清除钮，有值时悬停 / 聚焦出现 ×；点击清空且不展开面板，触发 `onChange(null)` 与 `onClear`（6.5） | 已落地：`WithDatePickerClear(on bool)`（默认开，对齐 `allowClear`；`false` 关）与 `OnClear`：有值且悬停 / 聚焦 / 弹层打开时在右侧显示 ×（同 Input 清除钮，可输入形态放日历钮左侧），点击清空不弹层、焦点留在触发区，`OnChange(零值)` 与 `OnClear` 各触发一次（范围另回调 `OnRangeChange(零值, 零值)`）；程序化 `Clear()` 只回调 `OnClear` | P1 | 已落地 |
| DTP6 | 范围选择（RangePicker） | 两月并排、两次点击成区间、`order` 默认 true 自动排序；首次点击为待选范围，补齐 / 清空触发 `onChange`；`onCalendarChange` 给待选与端别 | 已落地：`WithDatePickerRange` / `WithDatePickerRangeValue` / `Range()` / `SetRange` / `OnRangeChange`；首点落起点弹层保持打开、次点补终点自动关闭，终点早于起点自动交换（等价 `order`）；首点即以 `to=零值` 回调（可当 pending，端别由 `to.IsZero` 区分）；已选完整区间后再点重新开始 | P0 | 已落地 |
| DTP7 | 范围开区间 / 端点约束 | `allowEmpty: [from, to]` 允许起始或结束留空（`onChange` 可回 `[dayjs, null]`）；RangePicker `disabled: [from, to]` 分别禁用两端；`onCalendarChange` 带 `info.range` | 已落地，单触发区不拆双输入框：`WithDatePickerRangeEmpty(from, to)` 允许逐端留空 —— 被允许留空且当前有值的端在悬停 / 聚焦 / 弹层打开时于该端文字后显示小 ×，点击只清这一端不开弹层（回调 `OnRangeChange` + `OnCalendarChange`；两端都清空按整范围清除走 `OnChange(零值)` + `OnRangeChange` + `OnClear`）；面板点选只有起点→补终点、只有终点→补起点并归一到 `(所点日期, 终点)`、完整区间→重新开始；`WithDatePickerRangeDisabled(from, to)` 锁定端点 —— 面板只改另一端，锁定起点时早于起点的点选忽略、锁定终点时晚于终点的点选忽略、两端都锁定点选不生效（不交换，锁定端保持原值；预设 / 今天页脚仍一次给完整区间）；开启后触发区按「起点 分隔符 终点」分段绘制，空端显示淡色占位词「开始日期 / 结束日期」；`OnCalendarChange(fn(from, to, end))` 在面板点选 / 键盘选中 / 单端清除时触发（`end`: 0 起点 / 1 终点；预设 / 今天页脚与程序化 `SetRange` 不触发） | P2 | 已落地 |
| DTP8 | 禁选日期（`disabledDate`） | `disabledDate(current, info{from, type})`：单格禁用，范围起点与面板粒度可参与判定 | 已落地：`WithDatePickerDisabledDate(fn func(time.Time) bool)`（旧名 `WithDatePickerDisabled(fn)` 已改名，空参 `WithDatePickerDisabled()` 为整控件禁用）+ `CalendarDisableBefore/After/Weekend/Dates/Any`（禁用格灰显、不可点 / 悬停 / 选中；周 / 月 / 季 / 年整段首尾都被禁才算禁用）；`info.from` / `info.type` 未传（范围起点用闭包 + `OnRangeChange` 自行维护；粒度内部按自身粒度判定） | P0 | 已落地 |
| DTP9 | 最小 / 最大日期（`minDate` / `maxDate`） | 限制可选日期，并同时约束面板切换范围（翻页、年月下拉不能越界） | 已落地：`WithDatePickerMinDate(t)` / `WithDatePickerMaxDate(t)`：越界日期禁选（与 disabledDate 取并集）、翻页按钮到界禁用、年 / 月下拉只列范围内项、键盘翻页夹取，范围模式两端一致；`WithDatePickerYearRange` 仍只限年份下拉 | P1 | 已落地 |
| DTP10 | 面板日期控制 | `defaultPickerValue` 每次展开重置面板日期；`pickerValue` 受控面板日期；`onPanelChange(value, mode)` 面板翻页 / 换粒度的回调 | 已落地：`WithDatePickerDefaultMonth(t)`（每次 Open 重置）、`PickerValue()` / `SetPickerValue(t)`（受控面板日期，打开不被覆盖）、`OnPanelChange(fn func(month time.Time, t DatePickerType))`（翻页 / 下拉切月 / 键盘跨页 / 今天各回调一次，程序化 `SetValue` / `SetPickerValue` / `SetViewDate` 不回调） | P2 | 已落地 |
| DTP11 | 预设（`presets`） | `{label, value: Dayjs / (() => Dayjs)}[]`，RangePicker 给 `[start, end]`，支持函数式延迟取值；antd 放面板左侧竖栏 | 已落地：`WithDatePickerPresets` 支持相对今天的 `Days/To`（`CalPreset`）、具体日期 `CalendarPreset{At, AtTo}`、函数式取值 `Fn func() (from, to time.Time)`；单选取 from、范围取起止并归一到当前粒度，页脚幽灵钮自动换行；不搬左侧竖栏视觉 | P2 | 已落地 |
| DTP12 | 额外页脚 / 今天 / 此刻 | `renderExtraFooter(mode)` 面板底部任意页脚内容；默认"今天"快捷选择；`showNow` 在时间面板给"此刻" | 已落地：`WithDatePickerFooter(items ...CalendarFooterItem)` 透传文本 / 按钮 / 禁用项，与预设共用页脚（自动换行并计入弹层高度）；今天可用 `CalPreset("今天", 0, 0)` 或页脚项；Calendar 底层 `WithCalendarFooter` / `WithCalendarFooterToday` 保持；"此刻"随 showTime 不做 | P2 | 已落地 |
| DTP13 | 开合与定位 | `open` / `defaultOpen` / `onOpenChange`；`placement` 四角（默认 bottomLeft），空间不足翻转 | 已落地：`Open()` / `Close()` / `IsOpen()` / `WithDatePickerOnOpenChange` / `OnOpenChange`；`WithDatePickerDefaultOpen()`；`WithDatePickerSide(PopoverSide)` / `WithDatePickerAlign(PopoverAlign)`（透传 popoverPanel，自动翻转并夹进工作区）；默认普通形态左对齐间距 4、可输入形态右对齐间距 10 / alignOffset -8 | P2 | 已落地 |
| DTP14 | 尺寸 / 状态 / 整控件禁用 | `size` 三档（40 / 32 / 24）、`status: error/warning`、整控件 `disabled` | 已落地：invalid 红边红环（`WithDatePickerInvalid` / `SetInvalid`、Field 级联）；`WithDatePickerSize(SelectSize)`（default 32 / sm 28，可输入形态 Edit 内边距同步，不做 large）；整控件 `WithDatePickerDisabled()` / `SetDisabled(bool)` / `Disabled()`（原 `WithDatePickerDisabled(fn)` 更名为 `WithDatePickerDisabledDate(fn)`）；warning 不搬 | P1 | 已落地 |
| DTP15 | 焦点事件与方法 | 共同方法 `focus()` / `blur()`；RangePicker `onFocus` / `onBlur` 带 `info.range` | 已落地：`OnFocus(func())` / `OnBlur(func())`（普通形态挂触发区 SetFocus / KillFocus，可输入形态挂原生 Edit，禁用不触发）、`Focus()` / `Blur()`（按形态转交触发区或 Edit，Blur 只在焦点位于本控件时归还宿主窗口）；RangePicker 的 `range` 端别信息无对应 UI，不搬 | P2 | 已落地 |
| DTP16 | 键盘 | 日期面板可键盘操作；`inputReadOnly` 让输入框只读（避免移动端虚拟键盘） | 已落地：Calendar 键盘网格（日粒度方向键 7 列 + 自动翻月、PageUp/Down 换月、Shift+PageUp/Down 换年、Home/End 行首尾；周粒度按整周；月 / 季 / 年按网格移动与翻页；Enter/Space 选中、focus ring/50%）；普通触发区是 Tab 站点，Enter / Space / ↓ 开层、键盘焦点画 focus-visible 环，弹层打开后焦点交给内嵌月历、ESC 关闭并归还焦点；可输入形态 ↓ 开层、Enter 提交、失焦收尾；`inputReadOnly` 由"普通触发区 / 可输入形态"二选一自然表达 | P1 | 已落地 |
| DTP17 | 悬停预览（`previewValue`） | 6.0 起默认 `hover`：鼠标悬停面板选项时输入字段的值临时变为该值，移出恢复，不提交 | 已落地：`WithDatePickerPreview(true)`（默认关）—— 悬停日期格 / 粒度单元 / 预设页脚时触发区用淡色临时显示候选值：单选显示悬停日期；范围已选起点未选终点显示 `起点 - 悬停格`（自动归一起止先后），完整区间 / 空范围显示悬停的单个日期，悬停预设显示预设区间；移出面板 / 关闭弹层恢复；不写 `Value()` / `Text()`、不触发回调、不写可输入形态的原生 Edit（可输入形态不预览）；锁定端约束拒绝的点选不预览；实现为 Calendar `WithCalendarOnPreview(fn(from, to, ok))` 只读通知 | P2 | 已落地 |
| DTP18 | 周数列展示（`showWeek`） | 5.14 起 DatePicker 面板左侧显示 ISO 周数列（rc-picker DatePanel：`showWeek` = 周数前缀列，周视图默认开、其它默认关） | 已落地：`WithDatePickerShowWeek(on bool)` 透传 Calendar 周数列（ISO、周一开头；不设置时周粒度默认开、其它粒度默认关，`false` 可关掉周粒度的周数列）；弹层宽度 / 页脚换行按带周数列重算；Calendar `WithCalendarWeekNumbers(on ...bool)` 可显式开关（周粒度不再强制）；周数格仅展示（周粒度整行可点选），不做额外"当前周"高亮（选中 / 今天已由格子着色表达） | P2 | 已落地 |

### 5.3 不搬

- **antd 视觉**：`#1677ff` 选中底、`#e6f4ff` 范围底、cell 36×24、6px 圆角、三档里的 `large` 40、`filled / borderless / underlined` 变体、左侧 presets 竖栏、蓝色 hover / active shadow、RangePicker 虚线 / 箭头分隔样式、`variant` / `bordered` —— 全部换成 shadcn 令牌（outline 触发区 + `popoverPanel` + Calendar 格：cell 28 / rounded-md / `primary` 选中 / `accent` 悬停 / `muted` 范围中段）；尺寸只取 default 32 / sm 28（按本库输入类组件口径，不做 large）。
- **`showTime` / `disabledTime` / `onOk` / `showNow` / `defaultOpenValue` / `needConfirm`**：时间选择由独立 `time-picker`（时 / 分两列、选即生效、可清空）承担，DatePicker 保持纯日期与"选择即生效、无确认按钮"（antd 纯日期默认也是选后即提交）；不把日期 + 时间 + 确认钮塞进同一弹层。TimePicker 目前没有秒列与确认钮，若需要时间约束 / 秒，后续在 TimePicker 上扩。
- **`multiple` 多选及 `tagRender`**：会把值模型拆成单选 / 范围 / 多选三套，触发区还要改成 chips 容器；桌面日期表单极少多选，需要多日期集合用 `calendar` 或调用方自行收集，不做。
- **双输入框范围形态**：antd RangePicker 有起止两个输入框（各自 placeholder / id / `onFocus` 的 `range` 端别、`allowEmpty` 逐端清空）；本库范围是单一触发区显示 `起 - 止`，可编辑形态也只支持单选，不拆双框；开区间 / 端点锁定 / `OnCalendarChange` 已按单触发区形态落地（见 DTP7）。
- **React / DOM 专属 API 与自定义渲染**：`classNames` / `styles` / 语义化 DOM、`cellRender` / `dateRender`、`panelRender`、`components`（自定义面板、输入框、`nowButton` / `okButton`）、`prefix` / `suffix` / `suffixIcon` / `prevIcon` / `nextIcon` / `superPrevIcon` / `superNextIcon` / `clearIcon`、`getPopupContainer`、`id` / `name` / `required`、`onSelect`（已废弃）、`locale` 对象（界面中文固定；周起始保留 Calendar 层 `WithCalendarWeekStart`，DatePicker 不另开 locale）、`mode`（面板内部状态，粒度由 `picker` 表达）、`allowClear` 配置对象（`clearIcon` / `tabIndex` / `label` 无障碍字段）、`format` 的掩码对齐 / `LT`·`LTS` 等 dayjs token 体系与自定义日期库、`buddhist-era` 佛历 —— Go 侧不引入等价物或由既有形态自然表达；`preserveInvalidOnBlur` 维持现状（失焦恢复当前值、清掉无效输入 = antd 默认 false），`inputReadOnly` 由"普通触发区 / 可输入形态"区分，`order` 已在范围模式自动交换。
- **`status: warning`**：shadcn 只有 `aria-invalid`（destructive），不做 warning。

### 5.4 shadcn 映射

```
┌──────────────────────────────┐
│ 📅 2026年10月22日          × │ ← 普通形态: outline 按钮; 有值且悬停/聚焦显清除钮
└──────────────────────────────┘
   ┌────────────────────────────┐
   │ ‹     2026年 ⌄  10月 ⌄   › │ ← 标题行; 粒度面板换成 12 月 / 10 年 / 4 季网格
   │ 一 二 三 四 五 六 日   周数 │ ← 可选周数列(WithCalendarWeekNumbers)
   │ 28 29 30  1  2  3  4    44 │ ← 格 28 / rounded-md; 选中 primary; 今天 accent
   │ …                          │
   ├────────────────────────────┤
   │ 今天   未来 30 天           │ ← 页脚: 预设 / 额外页脚(幽灵钮, 自动换行)
   └────────────────────────────┘
```

| 部位 | 规格 |
|---|---|
| 触发区 | 普通形态 = outline Button：h-8（sm h-7）、rounded-lg、border-input、bg-background、px-2.5、左侧 Calendar 图标 16、text-sm、未选占位符 muted；悬停 bg-accent / text-accent-foreground；invalid destructive 边框 + ring-3 ring-destructive/20（暗色 /40）；disabled 50%；键盘 focus-visible ring-3 ring-ring/50；可输入形态 = InputGroup（原生 Edit 文字区 + 右侧 24×24 幽灵日历图标钮） |
| 清除钮 | 同 Input / Combobox 清除钮：X 图标 16、24×24 幽灵钮、右侧 8；有值且悬停 / 聚焦才显示（含弹层打开 / 可输入形态聚焦）；普通形态位于文字右侧，可输入形态放在日历图标钮左侧；disabled 不显示 |
| 弹层 | 复用 `popoverPanel`：bg-popover、rounded-lg、ring-foreground/10、shadow-md、p-1；下方优先 / 放不下上翻 / 夹进工作区；普通形态左对齐间距 4，可输入形态右对齐间距 10 / alignOffset -8；粒度面板与页脚变化时 resize 后重定位，不闪不跳 |
| 日历面板 | 单月基准 212×256（cell 28、p-2、固定 6 行不跳高）；多月并排 1–4 个月；选中 bg-primary + primary-foreground，今天 bg-accent，悬停 bg-accent（150ms），非本月 muted，范围中段 bg-muted、两端 primary，禁用 opacity-50；focus-visible ring-3 ring-ring/50；月 / 年 / 季网格与周视图复用同一套格圆角、悬停、选中令牌 |
| 页脚 | 顶部分隔线 1px；项为幽灵按钮（h-6 24、px-2、rounded-md、悬停 accent），一行放不下自动换行，高度变化通知弹层重算；预设 / 今天 / 额外页脚共用 |
| 图标 / 装饰 | 固定 lucide（calendar / chevron-left / chevron-right / x）；分隔线、空白、越界格、网格容器等纯装饰元素关焦点三件套（`EnableMouseThrough(true)` + `EnableFocus(false)` + `EnableDrawFocus(false)`，见 DESIGN 210） |

### 5.5 建议 API

```go
// 选择器粒度（对应 antd picker）: 日(默认) / 周 / 月 / 季 / 年
type DatePickerType int

const (
	DatePickerDate DatePickerType = iota
	DatePickerWeek
	DatePickerMonth
	DatePickerQuarter
	DatePickerYear
)

func NewDatePicker(x, y, cx, cy int32, hParent int, opts ...DatePickerOption) *DatePicker
// cy 传 0 用尺寸档高度（default 32 / sm 28）；cx 传 0 用默认宽度 200

// ---- 已有（保持不变）----
WithDatePickerValue(t time.Time)
WithDatePickerRange() / WithDatePickerRangeValue(from, to time.Time)
WithDatePickerPlaceholder(s string)
WithDatePickerEditable()                  // 仅单选；范围自动退回普通触发区
WithDatePickerInvalid()
WithDatePickerPresets(presets ...CalendarPreset)
WithDatePickerYearRange(from, to int)
WithDatePickerCellSize(px int32)
WithDatePickerOnOpenChange(fn func(open bool))
Value() / Range() / Text() / SetValue(t) / SetRange(from, to) / Clear()
Open() / Close() / IsOpen()
OnChange(fn func(time.Time)) / OnRangeChange(fn func(from, to time.Time)) / OnOpenChange(fn func(open bool))
SetInvalid(v bool) / SetFieldState(invalid, disabled bool)
FieldValue() string / FieldDisabled() bool

// ---- 新增（已落地）----
WithDatePickerType(t DatePickerType)       // 粒度: 默认 DatePickerDate
WithDatePickerFormat(layouts ...string)    // Go 布局: 第一个显示, 其余供可输入解析; 空 = 按粒度中文格式
WithDatePickerFormatFunc(fn func(time.Time) string) // 可选: 自定义显示(仅显示, 解析仍按 layouts / 默认)
WithDatePickerSeparator(s string)          // 范围分隔符, 默认 " - "
WithDatePickerClear(on bool)               // allowClear: 默认 true, false 关闭
WithDatePickerMinDate(t time.Time)         // 限制选日 + 面板切换
WithDatePickerMaxDate(t time.Time)
WithDatePickerSize(s SelectSize)           // 只取 default 32 / sm 28
WithDatePickerDisabled()                   // 整控件禁用
WithDatePickerDisabledDate(fn func(time.Time) bool) // 禁选日期（旧名 WithDatePickerDisabled(fn) 已更名）
WithDatePickerDefaultMonth(t time.Time)    // defaultPickerValue: 每次打开重置面板日期
WithDatePickerFooter(items ...CalendarFooterItem) // renderExtraFooter 的文本 / 按钮形态
WithDatePickerDefaultOpen()
WithDatePickerSide(s PopoverSide) / WithDatePickerAlign(a PopoverAlign) // placement
WithDatePickerShowWeek(on bool)            // showWeek: 面板周数列(未设置时周粒度默认开, 其它默认关)
WithDatePickerRangeEmpty(from, to bool)    // allowEmpty: 逐端可留空, 触发区单端 × 清空
WithDatePickerRangeDisabled(from, to bool) // disabled: [from, to] 锁定端点(只改另一端)
WithDatePickerPreview(on bool)             // previewValue: 悬停面板时触发区淡色预览

// ---- 新增方法（已落地）----
OnClear(fn func()) *DatePicker
OnFocus(fn func()) / OnBlur(fn func()) *DatePicker
Focus() / Blur() *DatePicker
SetDisabled(v bool) / Disabled() bool
PickerValue() time.Time / SetPickerValue(t time.Time) *DatePicker
OnPanelChange(fn func(month time.Time, t DatePickerType)) *DatePicker
OnCalendarChange(fn func(from, to time.Time, end int)) *DatePicker // 范围端点变化(end: 0=起点 1=终点; 面板点选 / 键盘选中 / 单端清除时触发, 预设与程序化不触发)

// ---- 预设扩展（已落地）----
type CalendarPreset struct {
	Label string
	Days  int          // 既有: 相对今天的天数(单选) / 范围起点
	To    int          // 既有: 范围终点相对今天的天数
	At    time.Time    // 新增: 具体日期(范围起点)
	AtTo  time.Time    // 新增: 具体日期(范围终点)
	Fn    func() (from, to time.Time) // 新增: 点击时求值(函数式取值)
}
func WithDatePickerPresets(presets ...CalendarPreset) DatePickerOption // 已有, 预设类型扩展
```

### 5.6 交互与键盘

- **打开 / 关闭**：普通触发区点击、Enter / Space / ↓ 打开（触发区是 Tab 站点，键盘焦点画 focus-visible 环）；可输入形态点右侧日历图标或按 `↓` 打开；打开后焦点交给内嵌月历（方向键 / Enter 直接可用）；单选选中即回填、关闭并回调（antd 纯日期默认也是无确认的提交模式）；范围首点起点弹层保持打开、次点终点后关闭；`Esc` / 点外部 / `Close()` 关闭并在状态真正变化时回调一次 `OnOpenChange(false)`，ESC 关闭后焦点归还触发区 / Edit；清除钮点击不打开弹层；`defaultOpen` 仅初始展开一次。
- **粒度**：`date` 粒度下标题行的年 / 月下拉只切视图、不发选中值（保持现有 react-day-picker 语义）；`month / year / quarter` 网格点击即选中并关闭（范围模式共用同一网格面板，两次点击落两端）；`week` 整行可选、回填周一并关闭；`month` 回填月首日、`quarter` 回填季首日、`year` 回填 1 月 1 日；`Text()` / `FieldValue()` 按粒度中文格式输出（或 `format` 覆盖）；选中后再次打开时面板定位到选中值所在页。
- **范围**：两次点击落端点，第二次早于第一次自动交换（`order` 语义）；完整区间后再点重新开始；首点即以 `to=零值` 回调 `OnRangeChange`（pending）；`allowEmpty` 开启时单端值可保留并在触发区只显示已填端（分段绘制给空端显示淡色占位词「开始日期 / 结束日期」），单端 × 只清该端、两端都清空才走整范围清除回调；端点锁定（`disabled: [from, to]`）时面板只改另一端，点选被锁定端约束拒绝时忽略（不交换），预设 / 今天页脚仍一次给完整区间；`OnCalendarChange(from, to, end)` 在面板点选 / 键盘选中 / 单端清除时按本次改动的端别回调。
- **清除**：有值且悬停 / 聚焦 / 弹层打开显示 ×；用户点击清空值（`OnChange(零值)` + `OnClear` 各一次，范围另回调 `OnRangeChange(零值, 零值)`），不展开面板，焦点留在触发区；可输入形态同时清空 Edit 文本；程序化 `Clear()` 只触发 `OnClear`（与 TimePicker 一致），`SetValue(零值)` 静默；禁用不显示清除钮；开启范围空端后，允许留空的已填端另带小 ×，只清该端不关弹层。
- **悬停预览**：`WithDatePickerPreview(true)` 时鼠标悬停日期格 / 粒度单元 / 预设页脚，触发区用淡色临时显示候选值（单选显示悬停日期；范围在已选起点未选终点时显示 `起点 - 悬停格` 并归一先后；完整区间 / 空范围显示悬停的单个日期；悬停预设显示预设区间）；移出面板或关闭弹层恢复；不写 `Value()` / `Text()`、不触发回调、不写可输入形态的原生 Edit；锁定端约束拒绝的点选不预览。
- **周数列**：`WithDatePickerShowWeek(true)` 在弹层月历左侧显示 ISO 周数列（周一开头），未设置时周粒度默认开、其它粒度默认关，`false` 可关掉周粒度的周数列；弹层宽度与页脚换行按带周数列重算。
- **禁选 / 边界**：禁用格灰显不可点 / 不可悬停；`minDate` / `maxDate` 与 `disabledDate` 取并集，越界格禁选，翻页按钮到界禁用，年 / 月下拉只展示范围内项，键盘翻页到头夹取；范围两端都按同一规则校验；预设 / 今天落到禁用或越界日期不提交（保持原值）。
- **预设 / 页脚**：预设点击一次给出值（单选即选中关闭，范围补齐两端并关闭）；函数式预设每次点击时求值；`CalendarFooterItem` 文本 / 按钮项与预设共用页脚，按钮禁用态不可点；页脚自动换行后弹层高度重算并保持在上 / 下方不越工作区。
- **面板控制**：`WithDatePickerDefaultMonth` 每次打开重置面板日期（不设置时保持现状：打开定位到已选日期）；`SetPickerValue` 程序化切换面板日期且不被打开动作覆盖，用户翻页仍会通过 `OnPanelChange` 通知外部；`OnPanelChange` 在翻页 / 年下拉 / 月下拉 / 键盘跨页 / 今天时按（面板当前日期, 粒度）回调；程序化 `SetValue` / `SetPickerValue` / `SetViewDate` 不触发它。
- **可输入形态**：解析布局跟随 `format`（多布局）与既有中文日期 / 相对日期（今天 / 明天 / N 天后…）；输入过程中一旦构成合法日期即回写并回调（保持现状）；Enter / 失焦收尾；解析失败恢复当前值（= antd `preserveInvalidOnBlur=false` 默认）；清空文字得到未选值；只读输入用普通触发区形态，不另开 `inputReadOnly`；未实现双端范围输入。
- **键盘**：面板打开后方向键按 7 列移动并跨月、`PageUp` / `PageDown` 换月、`Shift+PageUp` / `PageDown` 换年、`Home` / `End` 到行首尾、`Enter` / `Space` 选中；周粒度按整周移动、月 / 季 / 年按网格移动与翻页；触发区 `Enter` / `Space` / `↓` 开层、`Esc` 关层并归还焦点、`Tab` 离开并关层；可输入形态下 Home / End / 退格 / 光标保持原生，不被面板抢键。
- **焦点 / 悬停预览 / 当前周**：`OnFocus` / `OnBlur` 只在焦点进入 / 离开各触发一次，禁用不触发；`Focus()` / `Blur()` 按形态作用于触发区或 Edit；`previewValue` 悬停格 / 预设时触发区临时淡色显示候选值，移出 / 关闭恢复且不写 `Value()` / 不回调、不写可输入形态的 Edit 文本；`showWeek` 在月历左侧显示 ISO 周数列，周粒度默认开、其它粒度可经选项打开。

### 5.7 落地批次

1. **批次 A（P1 常用补齐）** — 已落地：DTP2 年 / 月粒度、DTP4 格式 / 分隔符、DTP5 清除钮 + `OnClear`、DTP9 `minDate` / `maxDate`、DTP14 尺寸档 + 整控件禁用（`WithDatePickerDisabled` 零参 + `SetDisabled`/`Disabled`，禁选日期更名为 `WithDatePickerDisabledDate`）、DTP16 普通触发区键盘开层 / 焦点环 + 打开后聚焦内嵌月历。
2. **批次 B（P2 面板与事件增强）** — 已落地：DTP3 周 / 季度粒度、DTP10 面板日期控制 + `OnPanelChange`、DTP11 预设具体日期 / 函数值、DTP12 页脚透传（`WithDatePickerFooter`）、DTP13 `defaultOpen` / `placement`、DTP15 `OnFocus` / `OnBlur` + `Focus()` / `Blur()`。
3. **批次 C（P2 增强）** — 已落地：DTP7 范围 `allowEmpty`（`WithDatePickerRangeEmpty`，单端 × 逐端清空 + 面板补端状态机）、端点锁定（`WithDatePickerRangeDisabled`，`calRangeAfterClickEx` 端点约束）、独立 `OnCalendarChange`；DTP17 `WithDatePickerPreview` 悬停预览（Calendar `WithCalendarOnPreview` 只读通知，日期格 / 粒度单元 / 预设均可预览，不写值不回调）；DTP18 `WithDatePickerShowWeek` 透传 ISO 周数列（核实 rc-picker 语义，周粒度默认开、`WithCalendarWeekNumbers(on ...bool)` 可显式关闭）。
4. 其余按 5.3 不搬。每批落地后：更新本表状态 → `已落地`，完成记录进 [CHANGELOG.md](../CHANGELOG.md)；不写日期。

### 5.8 实现前探针验证

- 新粒度面板：月 3×4 / 年 3×4 / 季 2×2 / 周整行的几何、命中、悬停、键盘与焦点环；弹层随粒度与状态 resize + `Relocate` 不闪、不跳位（参考弹层 resize 的 DPI / 尺寸踩坑）；切换粒度时选中值高亮落在正确网格；范围模式两月的标题 / 翻页 / 年下拉互不串块；`date` 粒度年 / 月下拉仍只切视图不发值。
- `minDate` / `maxDate`：翻页按钮到界禁用与重绘；年 / 月下拉只列范围内项且当前值能滚到；键盘 `PageUp` / `PageDown` / `Home` / `End` 不出界；范围两端（结束不得早于开始）与 `disabledDate` 取并集；预设 / 今天 / 可输入键入落到越界或禁用日期时不提交。
- 清除钮：有值且悬停 / 聚焦才显示（弹层打开 / 可输入聚焦也属于显示条件）；点击命中优先于触发区开层，清完不弹层、焦点留在触发区；普通形态（文字右侧）与可输入形态（日历图标钮左侧）的命中 / 重绘；清空后单选 / 范围 / Edit 文本同步，用户点击、`Clear()`、`SetValue(零值)` 的回调口径按 5.6 各一次且不重复；禁用不显示。
- `format` / `separator`：普通形态 `Text()` / `FieldValue()` 与显示一致、`NoWrap` 不折行；可输入形态回填与解析往返（多布局）；无效输入失焦恢复当前值；中文与自定义 Go 布局混排；范围分隔符与长文本窄容器裁剪。
- 面板控制：`defaultMonth` 每次打开重置（仅设了才生效）；`pickerValue` 受控不被打开动作覆盖也不触发值回调；`OnPanelChange` 在翻页 / 年下拉 / 月下拉 / 换粒度时各触发一次、程序化 `SetValue` / `SetMonth` 不触发；避免在 reflow / 尺寸事件里递归回调。
- 页脚透传：`CalendarFooterItem` 文本 / 按钮 / 禁用项 + 自动换行 + `autoH` 撑高与 `popupPanel` 高度 / 重定位联动，无旧边框 / 空白残影（参考现有预设页脚高度计算）；范围模式与两月面板高度一致。
- 触发区键盘与焦点：普通触发区 `Enter` / `Space` / `↓` 开层、`Esc` 关层并归还焦点、`Tab` 站点顺序；可输入形态 `↓` / `Enter` / 失焦与原生光标、中文 IME 不冲突；`OnFocus` / `OnBlur` 只各触发一次；`Focus()` / `Blur()` 按形态作用到触发区或 Edit；焦点环按 Button focus-visible 令牌绘制。
- 预设扩展：具体日期 / 函数式预设点击时求值一次，范围预设补齐两端；函数返回值先过 `minDate` / `maxDate` / `disabledDate`；页脚下拉后弹层高度不越工作区（翻转 / 夹取）。
- 主题与 DPI：粒度面板 / 周数列 / 清除钮 / sm 触发区（28 高，可输入形态 Edit 内边距同步）在 150% DPI 与亮 / 暗主题下像素对照；弹层开着切主题时重绘（自建弹层窗须自己订阅，见 DESIGN 8.58）；纯装饰元素无原生焦点框。
- `previewValue` / `showWeek`（若进批次 C）：悬停格 / 预设只改触发区显示、不写值不回调、移出 / 关闭恢复、可输入形态不写原生 Edit；`showWeek` 在多个月 / 范围 / 周粒度下的当前周行高亮与周数列对齐。
- 逐组件安装回归：`add date-picker` 闭包后 `go build ./ui`（如新增文件 / 依赖同步 `registry.json`）；`add --all` 通过；`go test ./...` / `go vet ./...` 全绿；demo 表单4 补示例卡验证。

**实测(批次 A+B)**: 已在 demo 表单4 的真实操作中验证 —— 月份 / 年份 / 季度 / 周粒度面板与选中（周整行选周一、回填 `2026年第52周(2026-12-21)`）、月份范围单网格两月端点与中间色带、自定义格式 `2006/01/02` 与分隔符 ` ~ `、预设具体日期与函数式动态一周、页脚文本 / 按钮透传与换行撑高弹层、min/max 越界置灰与次月到界禁用、清除钮（普通 / 可输入形态）、sm 28 高与整控件禁用、可输入形态自定义解析布局 `02/01/2006`、上翻居中弹层、defaultMonth 重置 2025 年 6 月、`OnPanelChange` 翻年回调（`面板: 2027年`）、触发区 Tab 焦点环与 Enter 开层；暗色主题下年 / 月网格、范围面板与页头正常。另用临时探针验证 `defaultOpen` 初始展开、`OnOpenChange` true/false、`OnFocus` / `OnBlur` 各一次、禁用不聚焦、`Clear()` 与范围 `Clear()` 只回调 `OnClear`、`SetPickerValue` 跨重开保持且程序化面板变化不触发 `OnPanelChange`、`minDate` 夹取面板页；`go test ./components -run "TestCal|TestDatePicker|TestParse"` 全绿, 临时探针已删除；`registry.json` 给 `date-picker` 闭包补登 `select_model.go`（提供 `SelectSize` 枚举），临时项目 `add date-picker` / `add calendar` / `add --all` 后 `go build` 均通过。仍待验收: 150% DPI 像素对照、Space / Esc 关闭与焦点归还、范围模式在月 / 季 / 年粒度下的实机点选。

**实测(批次 C)**: 已用 demo 表单4 新卡片亮 / 暗主题真实操作验证 —— 空端范围（`WithDatePickerRangeEmpty(true, true)`）悬停触发区两端文字后各出现小 ×、点击起点 × 只清起点（触发区切成「开始日期 - 终点」、标签 `上次改动: 0`、进入面板点选只有终点时补起点并归一）, 再清终点后整范围清空走 `OnClear`；面板空范围首点落起点保持打开并立即显示「起点 × - 结束日期」分段占位, 次点补终点关闭；锁定起点（`WithDatePickerRangeDisabled(true, false)`）面板只改终点, 早于起点的点选被忽略且面板保持、晚于起点的点选落值关闭；悬停预览（`WithDatePickerPreview(true)`）单选悬停 12/10 触发区淡色显示 `2026年12月10日`、下方当前值仍 `2026年12月19日`, 移出恢复；范围已选起点悬停 1/19 显示淡色 `2026年1月19日 - 2026年1月20日`（先后自动归一）, 悬停页脚「未来 7 天」显示淡色 `2026年12月19日 - 2026年12月26日`, 点选后落值关闭；`WithDatePickerShowWeek(true)` 单月面板左侧出现 49..53/1 周数列且宽度相应加宽, 周粒度 `WithDatePickerShowWeek(false)` 面板无周数列；暗色主题下分段 × / 占位词 / 淡色预览 / 周数列 / 悬停格令牌正常；`go test ./...` / `go vet ./...` 全绿（新增 `TestCalRangeAfterClickEx` / `TestDatePickerRangeOpenText` / `TestDatePickerPreviewDisplay` / `TestDatePickerShowWeekNumbers` / `TestCalendarPreviewInfo` / `TestDatePickerClearRangeEnd` / `TestDatePickerRangeDone`）；`add date-picker` / `add calendar` / `add --all` 闭包编译通过。仍待验收: 150% DPI 像素对照、月 / 季 / 年粒度下的空端与预览。

### 5.9 验收要点

- 粒度：`date / week / month / quarter / year` 单选与范围面板可点、可键盘、命中与悬停正确；回填归零规则（周=周一 / 月=月首 / 季=季首 / 年=1 月 1 日）与默认中文显示、`FieldValue()` 一致；`date` 粒度年 / 月下拉仍只切视图。
- 格式：自定义 Go 布局 / 多布局解析、范围分隔符、可输入形态回填与失效恢复；与 `Text()` / `FieldValue()` 一致，窄容器不折行。
- 清除：× 显隐、点击不弹层且焦点留在触发区、`OnChange(零值)` 与 `OnClear` 触发次数、可输入形态同步清空、禁用不显示。
- 边界：`disabledDate` 既有行为不回归；`minDate` / `maxDate` 禁选 + 翻页 / 下拉 / 键盘夹取 + 预设 / 今天不越界；范围两端校验。
- 开合 / 面板控制：`Open` / `Close` / `IsOpen` / `OnOpenChange` 状态变化才回调；`defaultOpen` 生效一次；`defaultMonth` 每次打开重置；`pickerValue` 受控；`OnPanelChange` 时机正确且程序化改值不触发；`placement` 翻转到界不越工作区。
- 关键交互：预设（相对 / 具体 / 函数值）、页脚文本与按钮（含今天）、自动换行与弹层高度联动、暗色 / 亮色令牌、150% DPI。
- 键盘与焦点：日历网格全部按键、新粒度键盘、触发区 Enter / Space / ↓ / Esc / Tab、可输入形态原生光标与 IME、`OnFocus` / `OnBlur` 成对触发、`Focus()` / `Blur()` 实际移动焦点。
- 状态与表单：invalid 红边红环、disabled 50% 且不可交互、sm 28 高与 Edit 内边距、Field 必填与禁用级联、`SetFieldState` 不回归。
- 批次 C 项（已落地回归）：`allowEmpty` 单端值显示与单端 × 清空、两端都清空走整范围清除回调、空端范围内点选补端与先后归一；`disabled: [from, to]` 锁定端点只改另一端、锁定端约束外的点选被忽略且不交换、两端都锁定点选不生效；`OnCalendarChange` 只在面板点选 / 键盘选中 / 单端清除时触发且 `end` 端别正确；`previewValue` 不改值与不回调、不写可输入形态的 Edit、移出 / 关闭恢复、预设悬停显示区间、锁定端拒绝的点选不预览；`showWeek` 周数列在单月 / 多月 / 范围 / 周粒度下宽度与对齐正确，`false` 可关闭周粒度周数列。
- 回归与分发：既有单选 / 范围 / 预设 / 可输入 / 禁用日期 / 月历键盘全不回归；纯装饰元素无原生焦点框；弹层开着切主题重绘；`registry.json` 的 `date-picker` 闭包（如新增文件 / 依赖同步更新）逐组件单独安装 + `go build ./ui` 通过；demo 表单4 补示例卡；`go test ./...` / `go vet ./...` 全绿。

