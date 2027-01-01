> 台账索引: [ANTD-AUDIT.md](../ANTD-AUDIT.md)

## 七、TimePicker

### 7.1 结论

antd TimePicker 的价值在**完整的时间选择语义**: 输入或从浮层选择(`format` 决定时 / 分 / 秒 / 上午下午列)、`hourStep` / `minuteStep` / `secondStep` 步长、`disabledTime` 动态禁用与 `hideDisabledOptions`、`allowClear` / `onClear`、`showNow` 此刻与 `renderExtraFooter` 页脚、`previewValue` 悬停预览、`defaultOpenValue`、`changeOnScroll`、`needConfirm` 确认按钮、12 小时制, 以及 `size` / `status` / `placement` / `open` 与 `focus()` / `blur()`, 还有 `TimePicker.RangePicker` 范围时间(`order` 自动排序、分端 `disabledTime`)。

本库已有独立 `time-picker`(与 `date-picker` 配对; DatePicker 的 `showTime` 明确不做、时间由 TimePicker 承担, 见 5.3): 触发区是 outline 按钮(时钟图标 + `HH:mm`), 弹层是 `popoverPanel` 里的两列原生 ListBox(时 / 分, 28×8 可见、选择即生效、弹层保持打开), 已覆盖基本选择 / 空态(`SetEmpty` / `Empty` / `Clear` / `OnClear` / `WithTimePickerClearable`) / invalid / Field; 视觉沿用 shadcn 令牌(触发区同 DatePicker, 条目自绘: 选中 `bg-primary` + `primary-foreground`、悬停 `bg-accent` 150ms)。

结论: **不新增组件**, 缺口按 7.7 补在现有 `time-picker`(`components/timepicker.go`)上: 批次 A 为核心补齐(格式与秒列、步长、禁用时间、触发区清除钮、尺寸档、整控件禁用、键盘开层与弹层列间导航), 批次 B 为面板增强(12 小时制、开合与定位、焦点回调、悬停预览、页脚 / 此刻、默认打开值、滚动即改变、关闭动作), 批次 C 为结构扩展(可输入形态 TP17、范围选择 TP18)。**确认按钮 `needConfirm` 不搬**: 保持"选择即生效、弹层保持打开"的现有口径(见 7.3)。**补充关闭动作**: 双击同一项 / Enter 关闭并归还焦点; 可选页脚「关闭」项(`WithTimePickerCloseButton`, 默认关, 选值点选时已生效, 只关层不提交, 见 TP19 / 7.6)。

### 7.2 特性汲取表

| 编号 | 特性 | antd 语义 | 本库处理 | 优先级 | 状态 |
|---|---|---|---|---|---|
| TP1 | 值与单选(基本 / 受控) | `value` / `defaultValue`(dayjs)、`onChange(time, timeString)`; 未选回 `null`; 默认格式 `HH:mm:ss` | 已落地(时分整数模型): `WithTimePickerValue(hour, minute)` / `Hour()` / `Minute()` / `SetTime(h, m)`(程序化不回调) / `Text()` "HH:mm" / `OnChange(func(hour, minute int))` / `Empty()`; 读写夹取 0–23 / 0–59; 未选 / 清空语义由 `Empty()` 与 `Text()==""` 表达; 秒随 TP2 补 `Second()` / `SetHMS`; 不引入 dayjs, 无 timeString 第二参数(取 `Text()`) | P0 | 已落地 |
| TP2 | 格式与列(选择时分 / 秒) | `format` 默认 `HH:mm:ss`; 浮层中的列随 `format` 变化, 略去某部分对应列就消失(时 / 分 / 秒) | 新增 `WithTimePickerFormat(layouts ...string)`(Go 布局, 口径同 DatePicker DTP4: 第一个显示、其余供可输入解析), 由布局推导列集与顺序(时 / 分 / 秒, 省略则不出列); 默认保持 `15:04` 两列(不破坏现有 `Text()` / 表格单元格 / demo); 含秒时增第三列, 值补 `Second()` / `SetHMS(h, m, s)`; `Text()` / `FieldValue()` 按布局输出 | P1 | 已落地 |
| TP3 | 步长选项 | `hourStep` / `minuteStep` / `secondStep`(默认 1): 列只展示步长的倍数 | 新增 `WithTimePickerHourStep(n)` / `MinuteStep(n)` / `SecondStep(n)`(默认 1); 列内容按 `0, n, 2n…` 生成, 滚动定位按"值→索引"映射; 当前值不在网格上时保留原值显示、列表无选中项, 点选后落到网格并回调 | P1 | 已落地 |
| TP4 | 禁用时间 | `disabledTime(now)` 返回 `disabledHours` / `disabledMinutes(selectedHour)` / `disabledSeconds(selectedHour, selectedMinute)`(可随已选时分动态变化); `hideDisabledOptions` 默认 false(禁用项显示但不可选) | 新增 `WithTimePickerDisabledTime(fn func(hour, minute, second int) (hours, minutes, seconds []int))`(按当前值返回各列禁用项, nil = 不禁用)与 `WithTimePickerHideDisabledOptions(on ...bool)`: 禁用项默认置灰、不可选、不高亮、键盘跳过; 隐藏模式从列中移除, 并随已选小时 / 分重建下属列(选中项重定位) | P1 | 已落地 |
| TP5 | 清除(`allowClear` / `onClear`) | `allowClear` 默认 true: 有值时悬停 / 聚焦出现 ×; 点击清空而不展开面板, `onChange(null)` 且 `onClear`(6.5); `AllowClearConfig` 可配图标 / 禁用 / 无障碍字段 | 已有: `SetEmpty` / `Empty` / `Clear()`(只回调 `OnClear`) / `OnClear` / `WithTimePickerClearable`(弹层底部"清空"按钮, 默认关); 已补: 触发区右侧 ×(与 DatePicker DTP5 同款: 24×24 幽灵钮, 有值且悬停 / 聚焦 / 弹层打开显示, 禁用不显示); `WithTimePickerClear(on bool)` 默认 true(`false` 关); 用户点击 × 清空且不打开弹层、焦点留触发区、回调 `OnClear`(`hour/minute` 回调无法表达空值, 清空语义由 `OnClear` + `Empty()` 承担, 不强行触发 `OnChange`); 保留旧 `WithTimePickerClearable` 的页脚清空钮(点了清空并关闭弹层); `AllowClearConfig` 的无障碍 / DOM 字段不搬 | P1 | 已落地 |
| TP6 | 尺寸档(`size`) | `size`: `large` 40 / 默认 32 / `small` 24 | 只取 default 32 / sm 28(输入类组件口径, 复用 `SelectSize`), 新增 `WithTimePickerSize(SelectSize)`; `cy=0` 按尺寸档高度, sm 的圆角 / 字号 / 图标 / 内边距与 DatePicker 同口径; 弹层与列保持 28 项高不随尺寸变 | P1 | 已落地 |
| TP7 | 整控件禁用(`disabled`) | `disabled` 禁用全部操作 | 已有: 禁用观感(50% 预混)与 `SetFieldState(invalid, disabled)` 级联; 已补: 构造期 `WithTimePickerDisabled()`、运行时 `SetDisabled(bool)` / `Disabled()`(口径同 DatePicker DTP14); 禁用不可点、不可聚焦、不可开层、不显示清除钮、不触发焦点回调 | P1 | 已落地 |
| TP8 | 校验状态与表单 | `status: error / warning / success / validating`; `Form.Item` 受控 | 已落地: `WithTimePickerInvalid()` / `SetInvalid(bool)`(destructive 边框 + 红环, 暗色不同浓度) + Field 集成(`SetFieldState` 级联校验 / 禁用、`FieldValue()` "HH:mm"、`FieldDisabled()`); warning / success / validating 不搬(7.3) | P1 | 已落地 |
| TP9 | 键盘(触发区 + 弹层列) | 输入框 / 面板可键盘操作(上下换项、确认 / 关闭) | 已有: 触发区是 Tab 站点(`xui.AttachWindow`)、弹层两列是原生 ListBox(点击 / 原生方向键选中); 已补: 触发区 `Enter` / `Space` / `↓` 开层与 focus-visible 环(同 DatePicker DTP16)、`Esc` 关层归还焦点; 打开后焦点交给第一列, `↑↓` 换项(跳过禁用)、`←→` / `Tab` 在时 / 分 / 秒 / 上午下午列间切换、`Enter` 关闭并归还焦点、最后一列 `Tab` 或 `Esc` 关闭; 程序化 `Open()` 不显示键盘环 | P1 | 已落地 |
| TP10 | 12 小时制(`use12Hours`) | `use12Hours` 默认 false; 开启后默认 format `h:mm:ss a`, 浮层增上午 / 下午列 | `WithTimePicker12Hours()`; 内部仍存 0–23, 小时列展示 `12, 01..11` + `上午 / 下午` 列(选 12 上午 = 00、12 下午 = 12); 默认显示 `下午 03:04` 口径(配 `WithTimePickerFormat` 时按布局的 `03` / `PM` 输出); `Text()` 与解析往返一致 | P2 | 已落地 |
| TP11 | 开合与定位(`open` / `placement`) | `open` / `onOpenChange(open)`; `placement` 四角(默认 `bottomLeft`), 空间不足翻转 | 已有: `Open()` / `Close()` / `IsOpen()`、弹层默认下方左对齐间距 4 并翻转 / 夹进工作区; 已补: `OnOpenChange(func(bool))`(ESC / 失焦 / 主动关都走, 状态真变化才回调一次)、`WithTimePickerDefaultOpen()`、`WithTimePickerSide(PopoverSide)` / `WithTimePickerAlign(PopoverAlign)`(口径同 DatePicker DTP13) | P2 | 已落地 |
| TP12 | 焦点方法与回调 | 方法 `focus()` / `blur()`(通用属性含 `onFocus` / `onBlur`) | `OnFocus(func())` / `OnBlur(func())`(挂 `SetFocus` / `KillFocus`, 成对一次, 禁用不触发)、`Focus()` / `Blur()`(作用于触发区; `Blur()` 归还宿主窗口焦点); 可输入形态由原生 Edit 焦点转入(TP17) | P2 | 已落地 |
| TP13 | 悬停预览(`previewValue`) | 6.0 起默认 `hover`: 悬停面板选项时输入框值临时变为该时间, 移出恢复、不提交 | `WithTimePickerPreview(on bool)`(默认关, 对齐 DatePicker DTP17) —— 悬停某列条目时触发区淡色显示候选时间(其余列取当前值), 移出 / 关闭恢复; 不写 `Hour()` / `Minute()` / `Text()`、不回调; 禁用条目不预览 | P2 | 已落地 |
| TP14 | 附加内容 / 此刻(`renderExtraFooter` / `showNow`) | `renderExtraFooter` 面板底部任意内容; `showNow` 面板显示"此刻"按钮(4.4); `addon` 已废弃 | 已有: `WithTimePickerClearable` 在弹层底部放"清空"按钮(占页脚位); 已补: 泛化页脚 `WithTimePickerFooter(items ...CalendarFooterItem)`(文本 / 按钮 / 禁用项, 与 DatePicker DTP12 同款, 自动换行并通知弹层重算高度)与 `WithTimePickerShowNow()`(页脚"此刻"幽灵钮: 把值设为当前系统时间并回调 `OnChange`, 弹层保持打开); "清空" / "此刻" / 自定义页脚项共用一行; `addon` 不搬 | P2 | 已落地 |
| TP15 | 默认打开值(`defaultOpenValue`) | 未选值时打开面板的初始时间(demo 用 `defaultOpenValue` 把空值面板定位到 `00:00:00`) | 已有: 未选值打开固定定位 00:00; 已补: `WithTimePickerOpenValue(hour, minute, second int)` 只改无值打开时各列的定位 / 高亮, 不写值、不触发回调; 有值时始终以当前值为准; 空态基准落进 `disabledTime` 禁用集合时顺延到最近可选的时 / 分 / 秒(如禁用 00-07 点则空态打开定位 08:00), 不把禁用项画成选中, 点其他列也不会把这个禁用值当基准写进结果 | P2 | 已落地 |
| TP16 | 滚动即改变(`changeOnScroll`) | `changeOnScroll` 默认 false: 滚动列时改变值(官方与 `needConfirm` 搭配) | `WithTimePickerChangeOnScroll()`(默认关) —— 滚动停止后把列首项(视口顶部第一行)写为值并回调 `OnChange`、弹层保持打开(本库无确认钮, 直接生效); 选中项对齐列首行, 列尾空占位行 + 底内边距让首尾项都能滚到首行; 滚轮步进可选 `WithTimePickerWheelOneRow()`(默认关: 原生每格 3 行; 开启后拦原生滚动, 每 120 增量走一行); 程序化 `scrollTo`(打开定位 / `SetTime` / 重建列)不触发 | P2 | 已落地 |
| TP17 | 可输入形态(输入或选择 / `inputReadOnly`) | 基本 demo 可直接在输入框键入时间; `inputReadOnly` 让输入框只读(避免移动端虚拟键盘); `needConfirm=false` 时失焦即提交 | 已落地: 新增 `WithTimePickerEditable()`(复用 DatePicker 可输入形态骨架: 原生 Edit 承载文字 / 光标 / IME + 右侧时钟图标钮开弹层; 按 `format` 多布局解析, 构成合法时间即回写并回调、Enter / 失焦收尾、解析失败恢复当前值、清空文字 → `SetEmpty` + `OnClear`; 范围模式退回普通触发区); `inputReadOnly` 由普通 / 可输入形态二选一自然表达, 不另开选项 | P2 | 已落地 |
| TP18 | 范围时间(`RangePicker`) | `TimePicker.RangePicker`: 属性同 DatePicker RangePicker + 分端 `disabledTime`(`type: start / end`) + `order` 默认 true 自动排序; `onCalendarChange` 给待选区间与端别 | 已落地(按本库范围口径, 单触发区 `起点 - 终点`, 不拆双输入框): `WithTimePickerRange()` / `WithTimePickerRangeValue(...)` / `Range()` / `SetRange(...)` / `OnRangeChange(...)`, 弹层左右两组列(起点 时 / 分 [/ 秒 / 上午下午] ｜ 终点 同构, 中间 1px 竖分隔线)点选即时生效; `WithTimePickerRangeOrder(on bool)` 默认 true(结束早于起点自动交换, false 不交换并把改动的端夹到另一端); `WithTimePickerRangeDisabledTime(fn(end int, hour, minute, second int) (hours, minutes, seconds []int))` 分端禁用; `OnCalendarChange` 给本次改动的端别(0 起点 / 1 终点); 空态两组以打开基准(`WithTimePickerOpenValue`)铺满后应用改动, 触发区空态显示「开始时间 - 结束时间」淡色占位词; 逐端留空不做(整范围清除沿用 TP5, 范围模式清除另回调 `OnRangeChange(零值)`); 页脚「此刻」把起止都设为当前时间且只回调 `OnRangeChange` | P2 | 已落地 |
| TP19 | 关闭动作(双击 / Enter / 页脚关闭按钮) | 非 antd 特性(本库补充): 选值即时生效, 补齐关闭弹层的操作 | 保持"选值即时生效"不变(不改 `OnChange` 时机): 500ms 内再次点到同一列的同一项(双击)或 `Enter` 关闭弹层、焦点归还触发区; 新增 `WithTimePickerCloseButton(on ...bool)` 在页脚显示「关闭」项(默认关; 选值点选时已生效, 只关层不提交 / 不暂存), 页脚"此刻 / 清空 / 自定义项"与默认弹层高度不受影响 | P2 | 已落地 |

### 7.3 不搬

- **antd 视觉与 token**: `#1677ff` 选中底、32px 条目高、6px 圆角、蓝色 hover / 清除钮、三档尺寸里的 40 / 24、`filled / borderless / underlined` 形态变体、`status` 的 warning / success 配色、页脚按钮样式 —— 全部换成 shadcn 令牌(触发区同 DatePicker / outline Button, 弹层 `popoverPanel`, 条目沿用现有 ListBox 自绘: 选中 `bg-primary` + `text-primary-foreground`、悬停 `bg-accent` 150ms; 尺寸只取 default 32 / sm 28)。
- **确认按钮 `needConfirm`**: 与现有"选择即生效、弹层保持打开(继续改另一列)"的口径冲突; 不做"确认前暂存、点确定才提交"的弹层形态, 也不加确定 / 取消页脚; 提交时机由 `OnChange` 承接, `changeOnScroll` 在本库直接即时生效(TP16)。
- **`status: warning / success / validating`**: shadcn 只有 `aria-invalid`(destructive), 不做 warning 等其余状态; 校验只留 invalid(TP8)。
- **形态变体 `variant`(outlined / filled / borderless / underlined)**: 本库输入类组件只有 outline 形态(+ sm 尺寸), 不做其余三种变体。
- **自定义 `prefix` / `suffix` / 废弃的 `suffixIcon` / `clearIcon`**: 固定 lucide(`clock` / `x`), 不开放 ReactNode 插槽或自定义图标名参数(同 DatePicker / Cascader 口径)。
- **`AllowClearConfig` 的无障碍 / DOM 字段**: `label` / `tabIndex` / `clearIcon` 是 DOM a11y 概念, Go 侧不引入; 清除只保留开关(TP5)。
- **React / DOM 专属 API 与自定义渲染**: `classNames` / `styles` 语义 DOM、`cellRender(current, info{subType})`、`components`(自定义面板 / 输入框 / `nowButton` / `okButton`)、`getPopupContainer`、`id` / `name` / `aria*`、原生键盘 / 焦点事件对象、已废弃的 `addon` / `popupClassName` / `popupStyle`、dayjs / Moment.js 自定义日期库与 `locale` 对象(界面中文固定; 格式用 Go 布局)—— Go 侧不作等价物; 复杂单元格外观后续如确有需求再开绘制钩子。
- **双输入框范围形态 / 逐端留空**: 本库范围统一单触发区(与 DatePicker 的 5.3 / DTP7 同一决定); TimePicker 范围(TP18)也只用 `起点 - 终点` 单触发区, 不拆双框、不逐端留空。
- **`disabledTime` 的 `disabledMilliseconds`**: 本库时间精度到秒, 不做毫秒列与毫秒禁用。

### 7.4 shadcn 映射

```
┌────────────────────────────┐
│ 🕐 09:30                 × │ ← 触发区: outline 按钮(同 DatePicker); 有值且悬停/聚焦显清除钮
└────────────────────────────┘
   ┌────────┬────────┬────────┬────────┐
   │   08   │   29   │   00   │  下午  │ ← 列随 format: 时 / 分 / 秒 / 上午下午
   │   09 ✓ │   30 ✓ │   01   │  上午  │   每列 64 宽、8 项可见(28×8)、列间 8
   │   10   │   31   │   02   │        │   选中 bg-primary + primary-foreground; 悬停 bg-accent
   ├────────┴────────┴────────┴────────┤
   │ 此刻   清空                        │ ← 页脚(可选): 幽灵按钮, 放不下自动换行
   └────────────────────────────────────┘
```

| 部位 | 规格 |
|---|---|
| 触发区 | 同 DatePicker 普通形态 / outline Button: h-8(sm h-7)、rounded-lg、border-input、bg-background、px-2.5、左侧 Clock 图标 16、text-sm、未选占位符 muted(默认"选择时间"); 悬停 / 弹层打开 bg-accent + accent-foreground; invalid destructive 边框 + ring-3 ring-destructive/20(暗色 /40); disabled 50%; 键盘 focus-visible ring-3 ring-ring/50(TP9); 窄容器 NoWrap + 裁剪 |
| 清除钮 | 同 DatePicker / Input 清除钮: X 图标 16、24×24 幽灵钮、右侧 8; 有值且悬停 / 聚焦 / 弹层打开显示, 禁用不显示; 点击命中优先于开层 |
| 弹层 | 复用 `popoverPanel`: bg-popover、rounded-lg、ring-foreground/10、shadow-md、p-3 内边距; 默认下方左对齐间距 4, 放不下翻转并夹进工作区; 列数 / 页脚变化时 `resize` + 重定位, 不闪不跳 |
| 列 / 条目 | 沿用现有原生 ListBox + `DrawItem` 自绘: 每列 64 宽、8 项可见(28×8)、滚动单位为行步进(项高+1, 保证多列选中项同高, 见 DESIGN 第八节 72)、容器 p-1; 条目 h-7(28) rounded-md、text-sm; 选中 bg-primary + primary-foreground、悬停 bg-accent 150ms(`HoverItem`)、禁用 opacity-50 且不高亮; 秒列 / 上午下午列同规格 |
| 页脚 | 顶部 1px 分隔线; 项为幽灵按钮(h-6 / 24、px-2、rounded-md、悬停 accent), 一行放不下自动换行并通知弹层重算高度; "此刻" / "清空"(`WithTimePickerClearable`) / 自定义页脚项共用 |
| 图标 / 装饰 | 固定 lucide(clock / x); 分隔线、空白、列容器等纯装饰元素关焦点三件套(`EnableMouseThrough(true)` + `EnableFocus(false)` + `EnableDrawFocus(false)`, 见 DESIGN 210) |

### 7.5 建议 API

```go
// 已有(保持不变)
func NewTimePicker(x, y, cx, cy int32, hParent int, opts ...TimePickerOption) *TimePicker
WithTimePickerPlaceholder(s string)     // 默认 "选择时间"
WithTimePickerValue(hour, minute int)   // 初始值; 秒默认 0
WithTimePickerInvalid()
WithTimePickerClearable()               // 弹层底部"清空"按钮(保留)
Hour() / Minute() int
SetTime(hour, minute int) *TimePicker   // 程序化写入不回调; 秒保持不变(TP2 的 SetHMS)
SetEmpty() / Empty() / Clear() / Text() / FieldValue()
OnChange(func(hour, minute int)) / OnClear(func())
SetInvalid(v bool) / SetFieldState(invalid, disabled bool) / FieldDisabled() bool
Open() / Close() / IsOpen()

// 新增(批次 A, 已落地): 格式 / 步长 / 禁用时间 / 清除 / 尺寸 / 禁用 / 键盘(TP2–TP7, TP9)
WithTimePickerFormat(layouts ...string)       // Go 布局: 第一个显示、其余供可输入解析; 空 = "15:04"; 决定列
WithTimePickerHourStep(n int) / WithTimePickerMinuteStep(n int) / WithTimePickerSecondStep(n int)
WithTimePickerDisabledTime(fn func(hour, minute, second int) (hours, minutes, seconds []int)) // nil = 不禁用
WithTimePickerHideDisabledOptions(on ...bool) // 默认 false: 禁用项置灰可见; true: 从列中移除
WithTimePickerClear(on bool)                  // allowClear: 默认 true
WithTimePickerSize(SelectSize)                // default 32 / sm 28
WithTimePickerDisabled()
Second() int
SetHMS(hour, minute, second int) *TimePicker
SetDisabled(v bool) *TimePicker / Disabled() bool

// 新增(批次 B, 已落地): 12 小时制 / 开合定位 / 焦点 / 预览 / 页脚 / 默认打开值 / 滚动即改(TP10–TP16)
WithTimePicker12Hours()
WithTimePickerDefaultOpen()
WithTimePickerSide(s PopoverSide) / WithTimePickerAlign(a PopoverAlign)
WithTimePickerPreview(on bool)                     // previewValue: 默认 false(对齐 DatePicker)
WithTimePickerFooter(items ...CalendarFooterItem) // renderExtraFooter; 自动换行
WithTimePickerShowNow()                            // showNow: 页脚"此刻"幽灵钮
WithTimePickerOpenValue(hour, minute, second int)  // defaultOpenValue: 无值打开时列定位
WithTimePickerChangeOnScroll()                     // changeOnScroll: 滚动落稳即回调
WithTimePickerCloseButton(on ...bool)              // 可选页脚"关闭"项(默认 false): 选值已即时生效, 点击只关闭弹层, 不提交 / 不暂存值
OnOpenChange(fn func(open bool)) *TimePicker
OnFocus(fn func()) / OnBlur(fn func()) *TimePicker
Focus() / Blur() *TimePicker

// 新增(批次 C, 已落地)
WithTimePickerEditable()                      // 可输入形态: 原生 Edit + 时钟图标钮; inputReadOnly 由形态表达
WithTimePickerRange()                         // 范围时间: 单触发区"起点 - 终点"
WithTimePickerRangeValue(fromHour, fromMinute, toHour, toMinute int)
WithTimePickerRangeOrder(on bool)             // order: 默认 true 自动排序; false 不交换并夹取
WithTimePickerRangeDisabledTime(fn func(end int, hour, minute, second int) (hours, minutes, seconds []int)) // end: 0=起点 1=终点
Range() (fromHour, fromMinute, toHour, toMinute int)
RangeSeconds() (fromSecond, toSecond int)     // 格式含秒列时取起止秒
RangeMode() bool
SetRange(fromHour, fromMinute, toHour, toMinute int) *TimePicker // 程序化写入不回调; order 开启时自动交换
OnRangeChange(fn func(fromHour, fromMinute, toHour, toMinute int)) *TimePicker
OnCalendarChange(fn func(fromHour, fromMinute, toHour, toMinute int, end int)) *TimePicker
```

> 范围模式下 `Hour()` / `Minute()` / `Second()` 返回起点值, `SetTime` / `SetHMS` 把起止都设为该值; 无值打开时默认宽度: 普通 160 / 可输入 200 / 范围 220。

### 7.6 交互与键盘

- **值模型与提交**: 内部存 `hour 0–23 / minute 0–59 / second 0–59`(秒未显式设置恒 0); 触发区未设置时画 muted 占位符; 点列条目立即写值、重绘触发区并回调 `OnChange`, 弹层保持打开(继续改另一列); `SetTime` / `SetHMS` / `SetEmpty` 程序化写入不回调, `SetTime` 的夹取保持现状; `Text()` / `FieldValue()` 按 `format` 输出(默认 `HH:mm`), 未设置返回空串。
- **格式与列(TP2 / TP10)**: 列由 `format` 决定(时 / 分 / 秒 / 上午下午, 省略的列不出现); 默认 `"15:04"` 两列; `WithTimePicker12Hours()` 后小时列 `12, 01..11` + `上午 / 下午` 列, 内部仍存 0–23(12 上午 = 00、12 下午 = 12), `Text()` 默认 `下午 03:04` 口径; 列数变化时弹层宽度重算并重定位。
- **步长(TP3)**: 时 / 分 / 秒列只列步长倍数(`0, n, 2n…`); 选中项按值映射到索引定位; 值不在网格上时触发区仍显示原值、列里无选中项, 用户点选后落到网格; 步长与 12 小时制 / 秒列可叠加。
- **禁用时间(TP4)**: `disabledTime` 回调按当前已选时 / 分 / 秒返回三列禁用项; 禁用项默认置灰、不可选、不高亮(被 `disabledTime` 禁用的当前值也不画选中态)、键盘跳过; `hideDisabledOptions` 为 true 时直接从列中移除, 已选小时 / 分变化后重建下属列并恢复选中项定位; 当前值本身落进禁用集合时不强改值(只影响可选项); 空态(清空后)基准 `openValue` / 缺省 00:00 落进禁用集合时顺延到最近可选时 / 分 / 秒, 选其他列也以顺延后的基准为准(不会把禁用的 0 点带进结果)。
- **清除(TP5)**: 有值且悬停 / 聚焦 / 弹层打开时触发区显示 ×; 点击 × 清空不打开弹层、焦点留触发区, `Empty()` 变 true、`Text()` 空串, 回调 `OnClear` 一次(不触发 `OnChange`, hour/minute 回调无法表达空值); 程序化 `Clear()` 只回调 `OnClear`、`SetEmpty()` 静默; 禁用不显示 ×; `WithTimePickerClearable` 的页脚"清空"点了 `Clear()` 并关闭弹层。
- **开合(TP11)**: 点触发区 / `Enter` / `Space` / `↓` 打开, `Open()` 程序化打开不画键盘焦点环; 打开时各列滚到当前值居中(无值滚到 `WithTimePickerOpenValue`, 默认 00:00); 点外部 / `Esc` / `Close()` / 关闭动作(双击同一项 / `Enter` / 页脚「关闭」)关闭, 关闭时焦点在弹层内则归还触发区; `OnOpenChange` 只在状态真变化时回调一次(ESC / 失焦 / 主动关都走); `defaultOpen` 只初始展开一次; `side` / `align` 放不下翻转并夹进工作区。
- **键盘与焦点(TP9 / TP12)**: 触发区是 Tab 站点, `Enter` / `Space` / `↓` 开层并画 focus-visible 环, `Esc` 关层归还焦点, `Tab` 离开关层; 弹层打开后焦点交给第一列, `↑↓` 换项(跳过禁用)、`←→` / `Tab` 在列间移动、`Enter` 关闭并归还焦点、最后一列 `Tab` 或 `Esc` 关闭并归还焦点; `OnFocus` / `OnBlur` 只在焦点进入 / 离开各触发一次(禁用不触发), `Focus()` / `Blur()` 移动 / 归还焦点。
- **悬停预览(TP13)**: `WithTimePickerPreview(true)` 时悬停某列条目, 触发区淡色临时显示候选时间(其余列取当前值); 移出列 / 关闭弹层恢复; 不写值、不回调、不写可输入形态 Edit; 禁用条目悬停不预览。
- **页脚 / 此刻(TP14)**: `WithTimePickerFooter` 文本 / 按钮项与"此刻" / "清空"共用页脚, 放不下自动换行并通知弹层重算高度; "此刻"把时 / 分 / 秒换成当前系统时间并回调 `OnChange`(弹层保持打开, 与点选列条目一致); 按钮禁用项不可点。
- **滚动即改变(TP16)**: 开启后列滚动落稳时取该列首项(视口顶部第一行)写值并回调 `OnChange`, 弹层保持打开; 选中项对齐列首行, 列尾 6 行空占位 + 底内边距 15 让首 / 尾项都能滚到首行(不被滚动上限钳掉); 滚轮步进可选 `WithTimePickerWheelOneRow()`(默认关: xcgui 原生滚轮 3 倍滚动单位 = 3 行; 开启后组件拦截, 按增量每 120 走一行); 程序化 `scrollTo`(打开定位 / `SetTime` / 重建列)不触发; 与点到某条目的冲突时以最后落稳状态为准、同一次滚动只回调一次。
- **关闭动作(TP19)**: 选值仍即时生效; 500ms 内再次点到同一列的同一项(双击)关闭弹层(切换项 / 列不算双击、跨关闭重开不继承计时); `Enter` 关闭并归还焦点; `WithTimePickerCloseButton()` 在页脚末位追加「关闭」项(默认不显示, 与此刻 / 清空同样式), 选值点选时已生效, 点击只关闭弹层、不改值不额外回调, 页脚自动换行与弹层高度照常重算。
- **可输入形态(TP17)**: 触发区变成 InputGroup(默认宽 200): 文字区是原生 Edit(左 12 / 上 7 / 右 4 / 下 5 内边距, sm 收窄), 右侧幽灵时钟图标钮开弹层、清除钮在其左侧; 按 `format` 多布局解析(第一个用于显示, 其余也参与; 输入可写 AM/PM 或 上午 / 下午, 全角冒号按半角处理, 12 小时制零填充小时 `03` 也接受一位输入), 构成合法时间即回写并回调 `OnChange`(不回写输入框以免打断输入; 不完整的单个数字如 `1` 不回写, 等 Enter / 失焦再收尾), Enter / 失焦收尾: 空文字走 `SetEmpty` + `OnClear`, 解析失败恢复当前值; 点击文字区归 Edit, 只有右侧图标钮与清除钮归触发区; 范围模式退回普通触发区; `inputReadOnly` 不另开选项(普通触发区就是只读形态)。
- **范围模式(TP18)**: 单触发区分段绘制 `起点 - 终点`(空态显示 `开始时间` / `结束时间` 淡色占位词, `Text()` / `FieldValue()` 返回空串, 默认宽 220); 弹层左右两组列(起点 时 / 分 [/ 秒 / 上午下午] ｜ 终点 同构, 中间 1px 竖分隔线, 两组间距 24), 点选 / 键盘 / 滚动即时更新对应端; 空态首次改动先以打开基准(`WithTimePickerOpenValue` 或 00:00:00, 逐端顺延禁用项)铺满两端再应用; `order` 默认 true(结束早于起点自动交换), false 不交换并把改动的端夹到另一端; 分端禁用 `WithTimePickerRangeDisabledTime(end, h, m, s)`(未设时回落到通用 `disabledTime`); 值变化回调 `OnRangeChange` 与 `OnCalendarChange`(带本次改动端别 0 起点 / 1 终点), 同值不重复回调; 整范围清除走 `OnClear`(+ `OnRangeChange(零值)`); 页脚「此刻」把起止都设为当前时间且只回调 `OnRangeChange`; `SetRange` 按 order 归一(程序化不触发 `OnCalendarChange`); 悬停预览按对应端候选值 + 同一 order 规则显示候选区间。

### 7.7 落地批次

1. **批次 A(P1 核心补齐)** — 已落地: TP2 格式与列(秒列 + 列显隐)、TP3 步长、TP4 禁用时间 / `hideDisabledOptions`、TP5 触发区清除钮(`allowClear` 默认开 + `OnClear`)、TP6 尺寸档、TP7 整控件禁用、TP9 触发区键盘开层 + 弹层列间导航 + focus-visible 环。
2. **批次 B(P2 面板增强)** — 已落地: TP10 12 小时制、TP11 开合回调与定位、TP12 焦点方法与回调、TP13 悬停预览、TP14 页脚 / 此刻、TP15 默认打开值、TP16 滚动即改变、TP19 关闭动作(双击 / Enter / 可选页脚「关闭」)。
3. **批次 C(P2 结构扩展)** — 已落地: TP17 可输入形态、TP18 范围选择。
4. 其余按 7.3 不搬。每批落地后: 更新本表状态 → `已落地`, 完成记录进 [CHANGELOG.md](../CHANGELOG.md); 不写日期。

### 7.8 实现前探针验证

- 多列与列数变化: 秒列 / 上午下午列加入后弹层宽度增加; `ensurePopup` 现为一次性尺寸, 需改成按列数与页脚重算并 `resize` + `Relocate` 重定位 —— 验证切换格式 / 12 小时制 / 页脚显隐时不闪、不跳位、旧边框与条目无残影; 两列 / 三列 / 四列的选中项同高与滚动落点(行步进 = 项高 + 1, 见 DESIGN 第八节 72)。
- 步长 / 动态列: 列项重建(变长 / 变短)后的滚动条、居中定位与值→索引映射; 值不在网格上时无选中项的表现; `hideDisabledOptions` 下选小时重建分钟列后选中项不丢、定位正确; 12 小时制 0 / 12 / 13 / 23 点的下午 / 上午映射与 12 上午 = 00 / 12 下午 = 12 边界。
- 禁用项: 核实原生 ListBox 是否有项级禁用; 没有则在 `ListBox_Select` 事件里拒绝并把原生当前项回退(组件选中态由 `DrawItem` 按自身值画, 注意两者偏差), 禁用项置灰不高亮、键盘上下跳过。
- 清除钮: 触发区 × 的显隐条件(悬停 / 键盘焦点 / 弹层打开 / 禁用)与命中优先于开层; 点击清空后焦点留触发区、弹层不弹; 与页脚"清空"按钮、`WithTimePickerClearable` 并存不冲突; `TimePickerCell`(DataTable)复用不受影响。
- 键盘 / 焦点: 触发区 `AddEvent_KeyDown`(`VK_Enter / VK_Space / VK_Down` 开层、`Esc` 关层)与 DatePicker 同款接线; 弹层窗口打开后聚焦第一列 ListBox 不能触发弹层窗口 `KillFocus` 自关(参考 DatePicker 打开后聚焦内嵌月历); ListBox 原生方向键与弹层窗口 `OnKeyDown` 的分工(Tab / 左右键切列、Enter 选中、Esc 关层、焦点归还触发区), 避免列表吞键或焦点掉出弹层导致关闭。
- 页脚 / 此刻 / 预览: 页脚幽灵按钮自动换行撑高后弹层 `resize` + 重定位, 列表高度固定 8 项不随页脚变、不越工作区; 悬停条目驱动触发区淡色预览时不抖、移出 / 关闭恢复、不写值不回调; 悬停靠 ListBox 条目 `NState` / MouseMove 取, 禁用项不预览。
- 滚动即改变: ListBox 滚动事件与程序化 `ScrollPosYV` 的区分(打开定位 / `SetTime` / 重建列不能触发 `OnChange`); 用户滚轮停止后取首项的判定与去抖; 首 / 尾项也能滚到首行(尾部占位行 + 底内边距对齐上限); 两列同时滚动时回调合并。
- 可输入形态: 原生 Edit 叠在自绘触发区上(同 DatePicker `createEdit`), 右侧图标钮与清除钮命中互不重叠; 解析往返(含 12 小时制 上午 / 下午 与全角冒号)、中文输入、失焦恢复当前值; `syncEditRect` 跟随元素尺寸事件, 布局拉伸后 Edit 宽度正确。
- 范围: 四列 / 六列并排的弹层宽度(2 列 320 / 3 列 392)与工作区夹取、近底部自动向上翻转; 两组列点选即时更新对应端、`order` 自动交换不跳; 分端 `disabledTime` 只影响对应端; 分段绘制、空态占位词与整范围清除回调口径。
- 150% DPI / 暗色主题 / 切主题: sm 28 高触发区、图标 / 清除钮 / 条目对齐; 弹层开着切主题自建弹层窗要自己订阅重绘(见 DESIGN 8.58); 纯装饰元素关焦点三件套(见 DESIGN 210)。
- 逻辑单测: 格式→列集合推导、步长→索引映射、12 小时↔24 小时换算、`disabledTime` 合并、范围 `order` 交换与夹取、`Text()` / `FieldValue()` 格式化。
- 分发: `WithTimePickerSize` 需要 `SelectSize`(`select_model.go`)进入 `time-picker` 闭包(参考 `date-picker` 闭包); `WithTimePickerFooter` 若复用 `CalendarFooterItem`(定义在 `calendar.go`)需把 `calendar.go` 加入 `time-picker` 闭包或把类型抽到公共文件并同步各闭包; 逐组件 `add time-picker` 后 `go build ./ui` 通过, `add --all` 通过; demo 表单4 时间框卡片补示例(秒 / 步长 / 禁用 / 清除 / sm / 亮暗)。

**实测(批次 A+B)**: 已在 demo 表单4 两张新卡片上真实点击 / 键盘操作验证 —— 3 列(`15:04:05` + 分步长 15 + 秒步长 20)选择即时回写且弹层保持打开; 12 小时制小时列 `12, 01..11` + `上午 / 下午` 列, 切上午 / 下午 `Hour()` 在 15 / 3 间正确映射, 文本 `下午 03:04`; 触发区 × 清空不弹层、焦点留触发区、只回调 `OnClear`; 禁用小时置灰不可点 (09:15 → 点 05 无效), 键盘 ↑↓ 只走可选值 (连按 3 次 ↓ 09→12); `hideDisabledOptions` 小时只留 08..18、分钟只留 00 / 15 / 30; 悬停预览悬停分钟 26 触发区淡色显示 `09:26` 而当前值仍 `09:30`; `changeOnScroll` 滚轮把分钟滚到 35 后触发区变 `09:35` 且程序化定位不误触发; 页脚「重置 / 此刻 / 清空」在 160 宽弹层自动换行撑高, 点「此刻」两列滚到当前系统时间并回调、点「重置」回 09:30; `WithTimePickerOpenValue(8,0,0)` 空态打开定位 / 高亮 08:00 且占位符不变, `Side(top)` 向上展开; 键盘 Tab 焦点环 / Enter 开层 / Esc 关闭归还焦点; sm 28 高与整控件禁用 (18:45 点击不开层); 暗色主题下弹层、选中反色、页脚与禁用态正常。实测发现并修正两处问题: 页脚命中用触发区宽度算布局 (绘制用弹层宽度) 导致点「此刻」无效, 改用页脚元素宽度; 滚动位置取 `GetViewPosV()` 而非 `ScrollView_Scroll_V` 的 pos 参数 (后者会算出错误项), 并记录程序化落点屏蔽打开定位 / `SetTime` / 重建列的滚动。`components/timepicker_test.go` 覆盖格式→列、步长、12 小时换算、禁用映射、首项索引、应用选项与回调去重; `go test ./...` / `go vet ./...` / `GOARCH=386 go build ./...` 全绿; `registry.json` 的 `time-picker` 闭包补 `select_model.go` / `calendar.go`、去掉不再需要的 `button` 依赖, 临时项目 `add time-picker` 与 `add --all` 均 `go build ./ui` 通过。关闭交互实测: `WithTimePickerCloseButton()` 实例页脚显示「关闭」, 点击关闭并回调 `OnOpenChange(false)`; 双击小时 10 更新为 10:30 并关闭; Enter 关闭; 普通实例默认无「关闭」页脚, 弹层高度不变。禁用空态实测: 禁用 00-07 / 19-23 点 + 分钟 30 / 45 的实例点 × 清空后重开弹层, 小时高亮 08、禁用行置灰无高亮, 点分钟得到 08:04 而非 00:xx。

**实测(批次 C)**: 在 demo「时间框」页两张新卡片上真实操作验证 —— 可输入形态键入 `10:45` 后标签即时更新为 `输入值: 10:45`, 聚焦时清除钮出现在时钟图标左侧; 在默认布局实例键入不合法文字 `上午 09:15` 不回写, 失焦后文字恢复为 `10:45`; 12 小时制 + 多布局实例键入 `上午 09:15` 即时解析为 `Hour=9` 且 `Text()` 为 `上午 09:15`; 清空文字按 Enter 走 `SetEmpty` + `OnClear`, 触发区回到占位词 `09:30`、标签显示已清空; sm 28 高 + `15:04:05` 实例 Edit 与图标居中正常。范围模式: `09:00 - 18:00` 弹层左右两组列(`09 / 00 ｜ 18 / 00`)带 1px 竖分隔线, 点起点小时 10 得到 `10:00 - 18:00`(标签 `上次改动端: 0`), 点终点小时 19 得到 `10:00 - 19:00`(标签 `上次改动端: 1`); 空态 + 秒列 + `WithTimePickerOpenValue(9,30,0)` 实例触发区显示淡色 `开始时间 - 结束时间`, 打开时两组都高亮 `09 / 30 / 00` 且靠近窗口底部自动向上展开, 点终点分钟 31 得到 `09:30:00 - 09:31:00`(`秒 0 / 0`)且弹层保持打开。空态顺延、order 交换与夹取、分端禁用、同值去重、预览、整范围清除由 `components/timepicker_test.go` 覆盖(`TestTPParseTimeText` / `TestTPNormalizeRange` / `TestTPApplyRangeOption*` / `TestTPRangeDisabledByEnd` / `TestTPRangeValueText` / `TestTPClearRange` / `TestTPRangePreview`); `go test ./...` / `go vet ./...` / `GOARCH=386 go build ./...` 全绿; `registry.json` 的 `time-picker` 闭包未新增文件或依赖(改动全部在 `timepicker.go` 内)。

### 7.9 验收要点

- 既有能力不回归: 时 / 分两列选择、选择即生效且弹层保持打开、`SetEmpty` / `Empty` / `Clear` / `OnClear` / `WithTimePickerClearable`、invalid 红边红环、Field 必填与禁用级联、占位符、`Text()` / `FieldValue()`、点外部 / ESC 关闭、暗色主题、150% DPI。
- 格式与列: `format` 决定列集(秒列 / 列显隐)且 `Text()` / `FieldValue()` 一致; 默认仍为 `HH:mm` 两列; 12 小时制小时列与上午 / 下午列、0 / 12 边界、文本往返一致。
- 步长与禁用时间: 步长列只出倍数、值不在网格的表现; `disabledTime` 动态禁用置灰不可选 / 不高亮 / 键盘跳过; `hideDisabledOptions` 移除后重建列选中项正确。
- 触发区: 清除钮显隐 / 命中 / 回调次数; sm 28 高; 整控件禁用不可点、不可聚焦、不可开层且 50%; focus-visible 环; `Enter` / `Space` / `↓` 开层、`Esc` / 最后一列 `Tab` 关层并归还焦点; 弹层内方向键 / 列间切换 / Enter 关闭。
- 增强: `OnOpenChange` 只在状态变化时一次、`defaultOpen` 生效一次、`side` / `align` 翻转与工作区夹取; `OnFocus` / `OnBlur` 成对、`Focus()` / `Blur()` 真实移动焦点; 悬停预览改显示不改值不回调; 页脚项 / 此刻 / 自动换行与弹层高度重算; 默认打开值只影响未选值定位; 滚动即改变不因程序化滚动误触发; 关闭动作: 双击同一项 / Enter 关闭并归还焦点, 默认无「关闭」页脚, `WithTimePickerCloseButton()` 才显示「关闭」且只关层不提交。
- 可输入 / 范围: 解析往返(含 12 小时制 上午 / 下午 / 全角冒号)与失败恢复; 实时回写、Enter / 失焦收尾、空文字 `SetEmpty` + `OnClear`; 单触发区分段与空态占位、`order` 自动排序与不交换夹取、分端禁用、整范围清除与 `OnCalendarChange` 端别。
- 回归与分发: `TimePickerCell` 与 demo 表单4 不回归; `registry.json` 的 `time-picker` 闭包(新增 `select_model.go` / 可能的 `calendar.go`、`button` 依赖)逐组件单独安装 + `go build ./ui` 通过; demo 补示例卡; `go test ./...` / `go vet ./...` 全绿; 纯装饰元素无原生焦点框、弹层开着切主题重绘。

