> 台账索引: [ANTD-AUDIT.md](../ANTD-AUDIT.md)

## 十四、InputNumber

### 14.1 结论

antd InputNumber 的价值在**数值输入语义**: 值域 / 步进 / 精度、高精度 `stringMode`、`formatter` / `parser` / `decimalSeparator`、清除、失焦提交、滚轮、拨轮形态、步进回调的 `offset / type / emitter` 与超范围错误态; 视觉全部不搬(antd 的 40/32/24 尺寸、上下实心箭头、拨轮外观、`filled / borderless / underlined` 变体、warning 配色)。本库新建 `input-number`(嵌入 `input` 的壳体 / 原生 Edit / 前后缀 / 清除钮, 通过 Input 的附加件钩子接管右侧上下箭头列 / 拨轮 −+ 按钮), 内部用**定点十进制**(`math/big.Int` + 小数位)做解析 / 加减 / 夹取 / 四舍五入, 普通模式与 `stringMode` 共用同一套数值引擎。与既有 `Input.WithStepper` 的分工: `WithStepper` 是轻量步进器(提交时吸附到 `min + n×step` 刻度), `input-number` 对齐 antd(**step 只作用于步进, 不吸附手输值**; 另有精度 / 格式化 / 清除 / 滚轮 / 拨轮 / onStep 信息等)。明确不做: 形态变体 `variant`、`classNames / styles` / Semantic DOM、`addonBefore / addonAfter`、`status: warning`、`clearIcon / label / tabIndex` 清除钮配置、大号 `size="large"`。

### 14.2 特性汲取表

| 编号 | 特性 | antd 语义 | 本库处理 | 优先级 | 状态 |
|---|---|---|---|---|---|
| IN1 | 值域 / 步进 / 精度 | `min` / `max` / `step`(number 或 string), 默认 ±MAX_SAFE_INTEGER / 1; `precision` 固定小数位, 未配时取「值的小数位与 step 的小数位」较大者; 失焦 / 回车 / 步进时夹取值域并按精度取整; **step 只决定每次步进量, 不把任意手输值吸附到刻度** | 已落地: `WithInputNumberMin/Max/Step`(及 `...String` 高精度形态)、`WithInputNumberPrecision(n)`(-1 = 自动); 默认不设上下界(Go 侧定点十进制不需要 JS 安全整数上限)、step 默认 1; 输入过程不夹取不取整, 失焦 / 回车 / 步进才夹取并按精度四舍五入(半数远离零); 与 `Input.WithStepper` 的「吸附刻度」语义不同, 见 14.3 | P0 | 已落地 |
| IN2 | 值 / 受控 / onChange | `value` / `defaultValue` / `onChange(number\|string\|null)`; 空值 = null; 程序化受控值可以超出 min/max(不夹取), 以错误样式展示; 动态改 min/max 不触发 onChange, 只标超范围 | 已落地: `WithInputNumberValue(float64)` / `WithInputNumberValueString(string)`; `Value() (float64, bool)` / `ValueString() string` / `HasValue() bool`; `SetValue(float64)` / `SetValueString(string)` / `Clear()` 程序化写入**不回调**且不夹取(超范围保持原值并标错误态); `OnChange(func(v float64, hasValue bool))` + `OnChangeString(func(v string, hasValue bool))`(空值 `hasValue=false`, 字符串为 ""); `SetMin/SetMax` 只重算 `OutOfRange()` 与错误态、不回调 | P0 | 已落地 |
| IN3 | 高精度 `stringMode` | 值以字符串进出, 支持 `step="0.00000000000001"` 这类高精度小数 | 已落地: `WithInputNumberStringMode(on ...bool)` + 内部定点十进制(`decNum`, `big.Int` 未缩放值 + 小数位), 手输 / 步进 / 夹取 / 取整全程不经过 float64; `ValueString / SetValueString / OnChangeString / OnStepString` 恒为规范十进制字符串(去尾零); `WithInputNumberMinString / MaxString / StepString` 接受高精度字符串; 普通模式同样走该引擎, `Value()` / `OnChange` 只是转成 float64 | P1 | 已落地 |
| IN4 | 格式化 `formatter` / `parser` / `decimalSeparator` | `formatter(value, {userTyping, input})` 定制展示, `parser(str)` 还原数值, `decimalSeparator` 换小数点; 输入中也可格式化 | 已落地: `WithInputNumberFormatter(func(value string, info InputNumberFormatInfo) string)`(入参是规范十进制字符串, 保精度)、`WithInputNumberParser(func(text string) string)`(返回十进制字符串, "" = 非法)、`WithInputNumberDecimalSeparator(sep)`; 默认解析剥掉货币符号 / 千分位逗号 / 空白, 保留数字 / 字母 / 正负号 / 小数点(字母会让解析失败, 不会静默吞掉); **键入过程中不重写文本**(避免光标与输入法跳动), 提交 / 步进 / 失焦 / 程序化写入时应用 formatter | P1 | 已落地 |
| IN5 | 步进按钮与拨轮 | `controls`(bool 或 `{upIcon, downIcon}`)默认显示上下按钮; 到边界对应按钮禁用; `mode="input"` 右侧上下按钮列, `mode="spinner"` 拨轮(左 − 右 +, 默认 plus/minus 图标) | 已落地: `WithInputNumberControls(on ...bool)`(不传 = 开)、`WithInputNumberControlIcons(up, down)`(lucide path / icons 常量)、`WithInputNumberMode(InputNumberModeInput / InputNumberModeSpinner)`; 默认 `input` 形态右侧 20 宽上下箭头列(lucide chevron-up/down), `spinner` 形态左侧 −(24×24) + 右侧 +(24×24); 到边界图标置灰、按下被吞但不响应; 禁用 / 只读时不响应; 悬停 accent 底 + 按下图标下沉 1px | P0 | 已落地 |
| IN6 | 键盘 | `keyboard` 默认 true: ↑/↓ 步进(Shift 10× step), Enter 提交并触发 `onPressEnter`; `keyboard=false` 只关方向键, Enter 仍提交 | 已落地: `WithInputNumberKeyboard(on ...bool)`; ↑/↓ 一步(Shift 时 10× step, 用 `GetAsyncKeyState` 读 Shift), 到边界忽略; Enter 走提交(夹取 + 精度格式化 + 必要时 OnChange)并回调 `OnPressEnter`; 禁用 / 只读时不响应方向键 | P0 | 已落地 |
| IN7 | 滚轮改值 | `changeOnWheel` 允许鼠标滚轮改数值; 仅在输入框聚焦时生效, 触发 `onStep` 的 `emitter="wheel"` | 已落地: `WithInputNumberChangeOnWheel(on ...bool)`; 聚焦时开启滚轮事件、失焦立即关闭(未聚焦时滚轮照常滚外层页面, 不劫持); 累加 `WM_MOUSEWHEEL` 增量满 120 走一步(反向先清零累计), 步进回调 emitter = wheel | P1 | 已落地 |
| IN8 | 失焦提交 `changeOnBlur` | 默认 true: 失焦时把超范围值夹回范围并按精度格式化, 值变化 / 被夹取时触发 `onChange`; false 时不提交 | 已落地: `WithInputNumberChangeOnBlur(on ...bool)`; 失焦提交 = 解析文本 → 夹取 → 按精度取整 → 与当前值不同则 OnChange → 重写展示文本; 非法文本回退到最近有效值(无值则清空); 空文本清空值并回调; `changeOnBlur=false` 时失焦不解析不改写; 禁用 / 只读不提交 | P1 | 已落地 |
| IN9 | 清除 `allowClear` | 有值(含 0)且悬停 / 聚焦时显示清除钮, 点击清空为 null 并触发 `onChange(null)` 与 `onClear` | 已落地: `WithInputNumberClear(on ...bool)`(默认关, 不传 = 开) + `OnClear(func())`; 复用 Input 的清除钮(24×24 幽灵 ×, 有文本且悬停 / 聚焦显示, 只读 / 禁用隐藏); 点击后清空文本 → `OnChange(false)` / `OnChangeString("", false)` → `OnClear()` → 焦点回输入框; 值为 0 时文本 "0" 非空同样可清; 清除钮配置对象(`clearIcon / disabled / label / tabIndex`)不搬 | P1 | 已落地 |
| IN10 | 前后缀 | `prefix` / `suffix` 任意节点 | 已落地(文本形态): `WithInputNumberPrefix(s)` / `WithInputNumberSuffix(s)`(muted 与输入同字号) + `WithInputNumberLeadingIcon(icon)`(前置 16px 图标); 不开放任意节点, 复杂前后缀用 `input-group` 组合 | P1 | 已落地 |
| IN11 | 尺寸 | `large` 40 / `medium` 32 / `small` 24 | 已落地(只取 default 32 / sm 28, 同本库 Select / DatePicker / TimePicker 口径): `WithInputNumberSize(SelectSizeDefault / SelectSizeSm)`; sm 高 28、圆角 `min(--radius-md, 10)`、上下文字内边距收为 5/3; `large` 不搬 | P1 | 已落地 |
| IN12 | 禁用 / 只读 / 校验 / Field | `disabled` / `readOnly` / `status: error \| warning`; `Form.Item` 受控 | 已落地(只取 error): `WithInputNumberDisabled / ReadOnly / Invalid` + 运行时 `SetDisabled / SetReadOnly / SetInvalid`; `status` 的 warning 不搬; 超范围用错误样式(与 antd FAQ「以错误样式展示超出范围的数值」一致, 复用 Input 的 destructive 边框 + 红环); Field 集成: `FieldValue()`(规范十进制字符串, 空值 ""), `SetFieldState(invalid, disabled)`, `FieldDisabled()` | P0 | 已落地 |
| IN13 | `onStep` 信息 | `onStep(value, {offset, type: 'up' \| 'down', emitter: 'handler' \| 'keyboard' \| 'wheel'})` | 已落地: `InputNumberStepInfo{Offset, Type, Emitter}` + `InputNumberStepType`(`InputNumberStepUp / Down`, `String()` 返回 "up"/"down") + `InputNumberEmitter`(`InputNumberEmitterHandler / Keyboard / Wheel`, `String()` 返回 "handler"/"keyboard"/"wheel"); `OnStep(func(v float64, info InputNumberStepInfo))` / `OnStepString(func(v string, info))`; Offset 恒为正的本次步进量(Shift 时 10× step) | P1 | 已落地 |
| IN14 | 焦点与光标 | Ref: `focus({cursor: 'start' \| 'end' \| 'all'})` / `blur()`; `onFocus` / `onBlur` | 已落地: `InputNumberCursor`(`InputNumberCursorStart / End / All`) + `Focus(cursor ...InputNumberCursor)`(默认 End)、`Blur()`、`OnFocus / OnBlur`; 禁用时 Focus 不动作, Blur 只在焦点位于本控件时归还宿主窗口 | P1 | 已落地 |
| IN15 | 形态变体 `variant` | `outlined / filled / borderless / underlined` | 不做: 统一走 shadcn Input 壳体(bg-background + border-input + 焦点环), 不提供形态变体 | P2 | 不做 |
| IN16 | 样式钩子与语义 DOM | `classNames / styles`、Semantic DOM(root / prefix / suffix / input / actions / action / clear) | 不做: 外观走主题令牌, 无 DOM 语义类 / 行内样式钩子 | P2 | 不做 |
| IN17 | `addonBefore / addonAfter` | 已废弃, 建议改用 Space.Compact | 不做: 需要前后附加内容用本库 `input-group`(四向 addon)组合 | P2 | 不做 |
| IN18 | 清除钮配置对象 | `allowClear: {clearIcon, disabled, label, tabIndex}` | 不做: 只取 bool 开关; 清除钮固定 lucide X, 不进 Tab 序列(点击不抢输入框焦点), 无障碍标签由桌面控件自绘决定 | P2 | 不做 |

### 14.3 不搬

- **antd 视觉与 token**: `#1677ff` 聚焦边、上下实心三角按钮、22px 操作列、`handleBg / handleBorderColor`、`filled / borderless / underlined` 变体、warning 配色 —— 全部换成 shadcn Input 壳体令牌与 lucide 图标; 上下箭头列 / 拨轮按钮按本库输入框内嵌幽灵钮口径(悬停 `bg-accent`、按下下沉 1px、到边界置灰)。
- **`step` 吸附刻度**: antd InputNumber 的 step 只用于步进, 手输 33(min 0 step 10)不会变成 30; 本组件照搬 antd。既有 `Input.WithStepper` 仍保留吸附刻度语义(轻量步进器), 两者互不影响。
- **输入中即时 formatter 重写**: antd 在 `userTyping` 时也会调用 formatter 并恢复光标; 本库输入框是原生 Edit, 每次键入重写文本会打断光标与输入法, 所以键入过程只解析不重写, 提交 / 步进 / 失焦 / 程序化写入时才格式化展示。
- **`variant` 形态变体 / `classNames` / `styles` / Semantic DOM**: 统一主题令牌与固定几何。
- **`addonBefore / addonAfter`**: 已废弃; 需要前后附加内容用 `input-group`。
- **`status: "warning"`**: shadcn 只有 destructive(`aria-invalid`), 只取 error → `invalid`; 超范围(受控值越界 / 动态改界)复用错误样式。
- **清除钮配置对象(`clearIcon / disabled / label / tabIndex`)**: 只取 bool 开关; 清除钮固定 X 图标、不参与 Tab 导航。
- **`size="large"`**: 本库尺寸档统一 default 32 / sm 28。
- **`ReactNode` 前后缀**: 只取文本 + 可选前置图标; 复杂内容用 `input-group` 组合。
- **`decimalSeparator` 多字符 / 本地化货币符号**: 只按给定分隔符替换展示与解析, 不做 locale 千分位自动分组。

### 14.4 shadcn 映射

```
┌────────────────────────────────────────────┐
│ ￥  1,234.50  RMB  ×  ▲                     │  ← 默认 input 形态(右侧上下箭头列)
│                       ▼                     │
└────────────────────────────────────────────┘
┌────────────────────────────────────────────┐
│  −  1,234.50  ×  +                         │  ← spinner 拨轮形态(左 − 右 +)
└────────────────────────────────────────────┘
```

| 部位 | 规格 |
|---|---|
| 根 / 壳体 | 复用 `Input`(原生 Edit 载体): h-8(32) / sm h-7(28, 圆角 `min(--radius-md,10)`, 上下文字内边距 5/3), rounded-lg, border-input, bg-background, 焦点环 `FocusFrameCorners`(3px ring/50 + 1px ring 边), 校验 / 超范围 = destructive 边框 + 红环(暗色 /40 环、/50 边), 禁用 `bg-input/50` + 文字 50% 预混 |
| 文字区 | 原生 Edit(光标 / 输入法 / 选区 / 右键全原生), 字色 `Foreground`(禁用预混), 占位符 `MutedForeground`, 插入符 `Primary`; 左右内边距由 Input 按前置图标 / 前缀 / 后缀 / 清除钮 / 数字附加件自动让位 |
| 前缀 / 后缀 | 前缀: 16px 图标(leadingIcon, `MutedForeground`) + 前缀文字(与输入同字号 muted); 后缀文字画在清除钮左侧、控件列左侧; 均随禁用 50% |
| 上下箭头列(默认形态) | 右侧 20×24 列(距右内缘 6), 上下各半 20×12: 图标 12px lucide `chevron-up` / `chevron-down`(`MutedForeground`, 悬停 `AccentForeground`), 悬停半块 `bg-accent` 圆角 3, 按下图标下沉 1px; 到边界图标 `ScaleAlpha(0.4)` 置灰且不响应(点击仍被吞, 不穿透到 Edit 选字) |
| 拨轮(spinner 形态) | 左侧 − / 右侧 + 各 24×24(距左 / 右内缘 6), 圆角 5, 图标 16px lucide `plus` / `minus`(可 `WithInputNumberControlIcons` 覆盖); 悬停 / 按下 / 置灰同箭头列 |
| 清除钮 | 复用 Input 清除钮: 24×24 幽灵 ×(sm 仍 24, 壳 28 够放), 有文本且悬停 / 聚焦显示, 禁用 / 只读隐藏; 位于控件列左侧、后缀文字右侧 |
| 输入框宽度 | 由调用方决定(通常 `xui.ItemFill` 或固定宽如 150 / 200); 组件不设默认宽度 |
| 纯装饰 / 焦点 | 附加件全部自绘在 Input 壳体内部(不建子元素), 无额外焦点站点; 输入框本身是原生 Edit 的 Tab 站点 |

### 14.5 建议 API

```go
// inputnumber.go(新建, 嵌入 Input)
type InputNumberMode int

const (
    InputNumberModeInput   InputNumberMode = iota // 默认: 右侧上下箭头列
    InputNumberModeSpinner                        // 拨轮: 左 − 右 +
)

type InputNumberStepType int

const (
    InputNumberStepUp InputNumberStepType = iota
    InputNumberStepDown
)

func (t InputNumberStepType) String() string // "up" / "down"

type InputNumberEmitter int

const (
    InputNumberEmitterHandler InputNumberEmitter = iota // 点箭头 / 拨轮按钮
    InputNumberEmitterKeyboard                          // ↑/↓ 键
    InputNumberEmitterWheel                             // 鼠标滚轮
)

func (e InputNumberEmitter) String() string // "handler" / "keyboard" / "wheel"

type InputNumberStepInfo struct {
    Offset  float64            // 本次步进量(正数; Shift 时 10×step)
    Type    InputNumberStepType
    Emitter InputNumberEmitter
}

type InputNumberFormatInfo struct {
    UserTyping bool
    Input      string // 当前输入框原始文本
}

type InputNumberCursor int

const (
    InputNumberCursorEnd   InputNumberCursor = iota // 默认: 光标到末尾
    InputNumberCursorStart                          // 光标到开头
    InputNumberCursorAll                            // 全选
)

type InputNumberOption func(*InputNumber)

// 值 / 值域 / 步进 / 精度
WithInputNumberValue(v float64)
WithInputNumberValueString(s string)
WithInputNumberMin(v float64)
WithInputNumberMax(v float64)
WithInputNumberStep(v float64)          // 默认 1; <=0 忽略
WithInputNumberMinString(s string)      // 高精度字符串(可配 stringMode)
WithInputNumberMaxString(s string)
WithInputNumberStepString(s string)
WithInputNumberPrecision(n int)         // >=0 固定小数位; -1 = 自动(值与 step 小数位取大)
WithInputNumberStringMode(on ...bool)   // 不传默认开

// 格式化 / 解析
WithInputNumberFormatter(fn func(value string, info InputNumberFormatInfo) string)
WithInputNumberParser(fn func(text string) string)
WithInputNumberDecimalSeparator(sep string)

// 外观 / 行为
WithInputNumberControls(on ...bool)             // 默认 true
WithInputNumberControlIcons(up, down string)    // lucide path / icons 常量
WithInputNumberMode(m InputNumberMode)
WithInputNumberKeyboard(on ...bool)             // 默认 true
WithInputNumberChangeOnWheel(on ...bool)        // 默认 false
WithInputNumberChangeOnBlur(on ...bool)         // 默认 true
WithInputNumberClear(on ...bool)                // allowClear, 默认 false
WithInputNumberPlaceholder(s string)
WithInputNumberPrefix(s string)
WithInputNumberSuffix(s string)
WithInputNumberLeadingIcon(icon string)
WithInputNumberSize(SelectSize)                 // SelectSizeDefault 32 / SelectSizeSm 28
WithInputNumberInvalid()
WithInputNumberDisabled()
WithInputNumberReadOnly()

// 回调
WithInputNumberOnChange(fn func(v float64, hasValue bool))
WithInputNumberOnChangeString(fn func(v string, hasValue bool))
WithInputNumberOnStep(fn func(v float64, info InputNumberStepInfo))
WithInputNumberOnStepString(fn func(v string, info InputNumberStepInfo))
WithInputNumberOnClear(fn func())
WithInputNumberOnPressEnter(fn func())
WithInputNumberOnFocus(fn func())
WithInputNumberOnBlur(fn func())

func NewInputNumber(x, y, cx, cy int32, hParent int, opts ...InputNumberOption) *InputNumber

InputNumber:
  Value() (float64, bool) / ValueString() string / HasValue() bool
  SetValue(v float64) *InputNumber / SetValueString(s string) *InputNumber / Clear() *InputNumber
  Min() (float64, bool) / Max() (float64, bool) / Step() float64 / Precision() int
  SetMin(v float64) / SetMax(v float64) / SetStep(v float64) // 不回调, 只重算超范围 / 展示
  StringMode() bool / OutOfRange() bool
  OnChange(func(float64, bool)) / OnChangeString(func(string, bool))
  OnStep(func(float64, InputNumberStepInfo)) / OnStepString(func(string, InputNumberStepInfo))
  OnClear(func()) / OnPressEnter(func()) / OnFocus(func()) / OnBlur(func())
  Focus(cursor ...InputNumberCursor) *InputNumber / Blur() *InputNumber
  SetInvalid(bool) *InputNumber / Invalid() bool
  SetDisabled(bool) *InputNumber / Disabled() bool
  SetReadOnly(bool) *InputNumber / ReadOnly() bool
  FieldValue() string / SetFieldState(invalid, disabled bool) / FieldDisabled() bool
  // 继承 Input 的 Enable / SetFocus / GetText 等元素方法
```

### 14.6 交互与键盘

- **输入中**: 原生 Edit 键入任意文本(负号 / 小数点 / 非法文本都允许留在框里); 能解析且在值域内 → 立即更新内部值并回调 `OnChange` / `OnChangeString`(键入过程中不按精度取整、不夹取); 解析失败或超范围 → 不更新值不回调, 文本原样保留; 文本清空 → 清空值并回调 `OnChange(false)`。
- **提交(失焦 / 回车)**: 解析文本 → 夹取值域 → 按精度四舍五入 → 若与当前值不同则更新并回调 `OnChange`; 无论是否变化都按 formatter / 精度重写展示文本; 非法文本回退到最近有效值(无有效值则清空); 空文本清空值。`WithInputNumberChangeOnBlur(false)` 时失焦不提交不改写(回车仍提交)。
- **步进**: 上下箭头 / 拨轮按钮、↑/↓ 键、滚轮都走同一条 `stepBy`: 禁用 / 只读忽略; 到上界忽略上步、到下界忽略下步; `base = 当前值(无值按 0)` ± `offset`(Shift 时 10× step), 夹取 → 按精度取整 → 与当前值不同则回调 `OnChange`, 并回调 `OnStep(value, {offset, type, emitter})`; 点击按钮后焦点留在输入框且光标到末尾。
- **滚轮**: 只有 `WithInputNumberChangeOnWheel` 且输入框聚焦时接收(聚焦开启元素滚轮事件、失焦关闭), 未聚焦时滚轮交回外层滚动容器; 增量累加满 120 走一步, 反向先清零累计; 消费本次滚轮消息。
- **清除**: 开启 `allowClear` 后, 有文本(含 "0")且悬停 / 聚焦时显示 ×; 点击清空 → `OnChange(false)` / `OnChangeString("", false)` → `OnClear()` → 焦点回输入框; 禁用 / 只读不显示不可点; 程序化 `Clear()` 不回调。
- **超范围**: 程序化 `SetValue(99)` 配 `max=10` 或动态 `SetMax(10)` 让当前值越界时, 不夹取不改值不回调, `OutOfRange()` 为 true 并以 destructive 错误样式描边(对应用户受控值与动态值域); 用户下一次提交 / 步进 / 键入合法值时自动恢复正常。
- **键盘 / 焦点**: ↑/↓ 步进(Shift 10×, 到边界忽略), Enter 提交并回调 `OnPressEnter`; `WithInputNumberKeyboard(false)` 只关 ↑/↓, Enter 仍提交; `Focus(InputNumberCursorStart / End / All)` 把光标放到开头 / 末尾或全选, 禁用时不动作; `Blur()` 只在焦点位于本控件时归还宿主窗口; 原生 Edit 的 Tab 站点 / 选区 / 输入法 / 复制粘贴全部保留。
- **禁用 / 只读 / 校验 / Field**: 禁用 = Input 禁用态(壳体 50% 预混、文字预混变淡、清除钮隐藏、箭头列置灰不响应、不可聚焦); 只读 = 可聚焦、可选可复制, 但键入 / 步进 / 滚轮 / 清除全部不生效(外观不灰); `SetFieldState(invalid, disabled)` 级联用户校验与禁用, 超范围错误态独立于 `Invalid()`(用户显式校验)但共用错误样式; `FieldValue()` 返回规范十进制字符串(空值 "")。
- **主题**: 壳体 / 焦点环 / 校验环 / 文字色 / 占位符 / 插入符由 Input 的 `OnThemeChangeFor` 同步; 箭头 / 拨轮图标每次 paint 实时取 `xui.Current()`, 切主题即时更新。

### 14.7 落地批次

1. **批次 A(P0, 已落地)** — IN1 / IN2 / IN5 / IN6 / IN12: `inputnumber.go`(嵌入 `Input` + `decNum` 定点十进制引擎), 值域 / 步进 / 精度、`Value / SetValue / OnChange / OnChangeString`、右侧上下箭头列与拨轮形态、↑↓/Enter 键盘、禁用 / 只读 / 校验与 Field 集成; `input.go` 增加 `number` 附加件钩子(head / tail 宽度与绘制、步进部件激活、清除回调、sm 圆角 / 内边距覆盖)。
2. **批次 B(P1, 已落地)** — IN3 / IN4 / IN7 / IN8 / IN9 / IN10 / IN11 / IN13 / IN14: 高精度 `stringMode` 与字符串 min/max/step、formatter / parser / decimalSeparator、滚轮改值(聚焦才启用)、失焦提交 `changeOnBlur`、`allowClear` 清除钮 + `OnClear`、前后缀与前置图标、sm 尺寸档、`OnStep` 的 `offset / type / emitter` 信息、`Focus(cursor)` / `Blur()` / `OnFocus` / `OnBlur`。
3. 其余按 14.3 不搬(IN15 / IN16 / IN17 / IN18 等)。每批落地后: 更新本表状态 → `已落地`, 完成记录进 [CHANGELOG.md](../CHANGELOG.md); 不写日期。

### 14.8 实现前探针验证

- **数值引擎**: 定点十进制解析 / 加减 / 比较 / 四舍五入(半数远离零)不经过 float64; `step=0.1` 不出现 `1.2000000000000002`; `precision` 固定小数位, 未配时取「值小数位与 step 小数位」较大者; 字符串模式 `step="0.00000000000001"` 连步 100 次仍精确。
- **步进语义**: step 只作用于步进, 手输 33(min 0 step 10)提交后仍是 33(不吸附 30); 到边界按钮置灰、点击被吞不穿透 Edit、不回调; Shift 10× step; `OnStep` 的 offset / type / emitter 三种来源正确。
- **输入 / 提交**: 键入合法且范围内即时 OnChange(不取整); 超范围 / 非法文本不回调不夹取; 失焦 / 回车夹取 + 按精度取整 + 必要时 OnChange + 重写展示; `changeOnBlur=false` 不提交; 非法文本回退最近有效值。
- **受控超范围 / 动态值域**: `SetValue(99)` max 10 → 值保持 99、`OutOfRange()` true、错误样式、无回调; `SetMin/SetMax` 不触发 OnChange, 只更新超范围状态; 下一步进夹回范围并 OnChange。
- **清除 / 滚轮 / 格式化**: 值为 0 可清; 清除顺序 `OnChange(false)` → `OnClear`; 滚轮未聚焦不拦截页面滚动、聚焦且开启才步进; formatter 展示(如 `$ 1,000`)、parser 还原、decimalSeparator="," 展示 `1,5` 与解析 `1,5`; 键入过程不重写文本。
- **实测(已落地)**: 单测 `components/inputnumber_test.go`: `TestInputNumberDecParseFormat`(定点解析 / 四舍五入 / 格式化 / 浮点转十进制)、`TestInputNumberRangeStepPrecision`(夹取 / 不吸附 / 精度 / 边界 / Shift / OnStep 信息 / 三种 emitter)、`TestInputNumberTypingBlur`(键入合法 / 非法 / 超范围 / 空、失焦提交与 changeOnBlur=false、非法回退)、`TestInputNumberStringMode`(1e-14 步长连步精确、字符串 min/max/step、ValueString / OnChangeString / OnStepString)、`TestInputNumberFormatParser`(formatter / parser / decimalSeparator / 键入不重写)、`TestInputNumberClearWheel`(0 可清 / 回调顺序 / 程序化 Clear 不回调 / 滚轮聚焦门控与累加)、`TestInputNumberOptionsField`(默认值 / 程序化 SetValue 不回调 / SetMin·SetMax 超范围不回调 / OutOfRange / FieldValue·SetFieldState)、`TestInputNumberControlGeom`(默认上下箭头列 / 拨轮左右按钮 / controls=false / 宽度占位); `go test ./...` / `go vet ./...` / `go build ./...` 全绿; 临时项目 `add input` / `add input-number` / `add --all` 后 `go build ./ui` 均通过; 运行时探针实测上下箭头点击 3→4→3、键盘 ↑↓ emitter=keyboard、清除回调顺序、拨轮 +/−、stringMode 1e-14 步进、聚焦后滚轮步进 + formatter 展示、SetValue(99) OutOfRange; 探针窗口 150% DPI 亮 / 暗主题实机截图核对基本 / 清除悬停 × / 拨轮 / 高精度 / 格式化 / 前后缀 / 前置图标 / sm / 禁用 / 只读 / invalid / 超范围错误样式; demo 表单1 新增「数字输入框(InputNumber)」对照卡覆盖基本 / 尺寸 / 清除 / 高精度 / 格式化 / 滚轮键盘 / 前缀后缀 / 超范围 / 禁用只读 / 校验与 Field 示例并编译通过.

### 14.9 验收要点

- 批次 A / B 全部落地: 14.2 各 IN 状态与 14.8 验证项一致; `go test ./...` / `go vet ./...` / `go build ./...` 全绿; `registry.json` 登记 `input-number`(kebab-case, files 含 `inputnumber.go` + `input.go` + `scrollbar.go` + `group.go` + `filedialog.go` + `select_model.go`, deps 空), 临时项目 `add input-number` 与 `add --all` 后 `go build ./ui` 通过。
- 单测 `components/inputnumber_test.go` 覆盖: 定点十进制解析 / 格式化 / 取整、值域与精度、步进(边界 / Shift / OnStep 信息 / emitter)、键入与失焦提交 / changeOnBlur / 非法回退、stringMode 高精度、formatter / parser / decimalSeparator、清除与 OnClear、滚轮门控与累加、选项默认值 / 程序化不回调 / 动态值域 / OutOfRange / Field 集成、控件几何。
- demo 表单1 页新增「数字输入框(InputNumber)」对照卡: 基本(min 1 max 10 默认 3 + OnChange 状态)、尺寸(default / sm)、带清除(allowClear / 值为 0 / 拨轮 + allowClear)、高精度(stringMode 1e-14 步长)、格式化($ 千分位 / 百分比)、键盘与滚轮(keyboard / changeOnWheel + OnStep 状态)、前缀后缀(￥ / RMB)、超出边界(SetValue(99) 错误样式 + 恢复按钮)、禁用 / 只读 / 校验态 / Field 必填示例; 探针窗口 150% DPI 亮 / 暗主题实机截图核对, demo 编译通过。
- 边界口径: 形态变体 / 样式钩子 / addon / 清除钮配置对象 / warning / large / ReactNode 前后缀 / 输入中重写 formatter 均不做(14.3), 结论与 14.2 一致。
- 文档同步: [DESIGN.md](../DESIGN.md) 组件表 + 语义汇总 + 变体映射 + 已知差异、[README.md](../../README.md) 组件表、[CHANGELOG.md](../CHANGELOG.md) 完成记录、[HANDOFF.md](../HANDOFF.md) 组件覆盖计数。
- 回归与分发: 新增 `inputnumber.go` / `inputnumber_test.go`, 改 `components/input.go`(附加件钩子 / sm 圆角与内边距覆盖) / `demo/form1page.go` / `registry.json`(新增 `input-number` 闭包), 临时项目 `add input` / `add input-number` 与 `add --all` 后 `go build ./ui` 均通过; 探针窗口 150% DPI 亮 / 暗主题实机截图验证; 无新增纯装饰子元素(附加件全部自绘在 Input 壳内)。

