> 台账索引: [ANTD-AUDIT.md](../ANTD-AUDIT.md)

## 十六、Radio

### 16.1 结论

antd Radio 值得汲取的是**配置式 options 批量条目、组级 block 等分、按钮样式(Radio.Button 的描边/实心/尺寸档)、条目级禁用与焦点回调/方法**；圆形单选的核心状态、组值、方向键组内导航、禁用/只读/校验与 Field 集成，现有 `Radio` / `RadioGroup` 已覆盖。结论：**不新增组件**，就地补在 `radio.go` / `radiogroup.go`；按钮样式不搬 antd 的蓝色皮肤与尺寸 token，按 shadcn toggle 令牌(描边用 bg-muted 选中、实心用 bg-primary 选中)绘制。

### 16.2 特性汲取表

| 编号 | 特性 | antd 语义 | 本库处理 | 优先级 | 状态 |
|---|---|---|---|---|---|
| RD1 | 受控 / 非受控单选 | `checked` / `defaultChecked` / `value` / `onChange(e.target.value)` | 已落地：`Radio` 用 `WithRadio...` 初始态 + `Selected` / `SetSelected` / `Select` / `OnChange(func(bool))`；组用 `WithRadioGroupValue` / `Value` / `SetValue` / `OnChange(func(string))`；程序化写入不触发回调 | P0 | 已落地 |
| RD2 | 条目级禁用 | `Radio disabled` / `options[].disabled` | 已落地：`SetDisabled` / `Disabled` 已有，补齐构造期 `WithRadioDisabled()` 与 `RadioItem.Disabled`；组级禁用再启用时按条目自身禁用状态恢复 | P0 | 已落地 |
| RD3 | 组 options 批量 | `options: string[] \| Option[]{label, value, disabled?}` | 已落地：`RadioItem{Value, Text, Disabled}` + `WithRadioGroupItems(...)` / `AddItems(...)`；`Text` 空回落 `Value`，`Disabled` 等价 `WithRadioDisabled()`，组级禁用 / 校验 / 初始值照常级联 | P1 | 已落地 |
| RD4 | 组值与回调 | `value` / `defaultValue` / `onChange(e.target.value)` | 已落地：`WithRadioGroupValue` / `Value` / `SetValue` / `OnChange` / `FieldValue`；组值统一 `string`；`SetValue` 不触发回调、传空清空全部；同父兄弟交给原生单选互斥，跨层条目由组取消 | P0 | 已落地 |
| RD5 | 排列方向 | `orientation: horizontal \| vertical` / `vertical`(已弃用) | 已落地：竖向为默认(shadcn `grid gap-2`，对应 antd vertical)；横向用 `WithRadioGroupHorizontal()` / `SetHorizontal(true)` / `Horizontal()`；不另设方向枚举与弃用别名 | P0 | 已落地 |
| RD6 | 组级禁用 | `Radio.Group disabled` 整组失效 | 已落地：`WithRadioGroupDisabled()` / `SetDisabled(v)`；条目自身禁用状态独立记录，重新启用后恢复；禁用期间新 `Attach` 的条目同样禁用 | P0 | 已落地 |
| RD7 | block 撑满 | `block` 使 RadioGroup 宽度撑满父容器、条目 `flex:1` 居中 | 已落地：`WithRadioGroupBlock()` / `SetBlock(v)` / `Block()`；横向条目按 `Weight=1` 等分且内容居中(圆形与按钮样式一致)，竖向保持铺满；运行时切换立即重排重绘 | P1 | 已落地 |
| RD8 | 按钮样式条目 | `Radio.Button` / `optionType="button"` | 已落地：`RadioOptionType`(`Default` / `Button`) + `WithRadioGroupOptionType` / `SetOptionType` / `OptionType`；单独条目可用 `WithRadioButton()`；相邻间距归零成无缝分段组，首尾保留外圆角、中间直角；值语义 / 键盘 / 只读 / 否决 / 禁用 / 校验 / Field 与圆形完全一致 | P1 | 已落地 |
| RD9 | 按钮选中风格 | `buttonStyle: outline \| solid` | 已落地：`RadioButtonStyleOutline`(选中 bg-muted) / `RadioButtonStyleSolid`(选中 bg-primary + primary-foreground)；`WithRadioGroupButtonStyle` / `SetButtonStyle` / `ButtonStyle`，独立条目用 `WithRadioButtonStyle` | P1 | 已落地 |
| RD10 | 按钮尺寸档 | `size: large \| middle \| small`(只对按钮样式生效) | 已落地：`RadioButtonSizeSmall`(28) / `Medium`(32) / `Large`(36) + `WithRadioGroupSize` / `SetSize` / `Size`，独立条目用 `WithRadioButtonSize`；按钮高 / 字号 / 内距与外侧圆角随档位变化，组直下条目高度由组统一更新 | P2 | 已落地 |
| RD11 | focus() / blur() 与焦点回调 | `Radio` 方法 `focus()` / `blur()`；焦点进出事件 | 已落地：`Focus()`(禁用不动作) / `Blur()`(仅在焦点位于本控件时归还宿主窗口，不改选中态)；`OnFocus(func())` / `OnBlur(func())` 在真实焦点进入 / 离开时各触发一次(点击 / 键盘 / 方法调用)，焦点环重绘同步 | P2 | 已落地 |
| RD12 | 表单绑定 | `Form.Item` 绑定单选框 | 已落地：`Field.Attach(Radio / RadioGroup)` 自动级联 invalid / disabled 与焦点环代理；`FieldValue()` 单个选中返回 `"1"`、组返回选中值，必填 = 组内无选中；无需 `valuePropName` 这类映射配置 | P1 | 已落地 |

### 16.3 不搬

- **antd 视觉**：蓝色选中、按钮背景/描边 token、antd 字号与圆角档 —— 按 shadcn 令牌与现有 Toggle / Radio 绘制，不换 antd 皮肤。
- **`classNames` / `styles` 语义 DOM**：`root / icon / label` 与组 `root / item / itemIcon / itemLabel` 的对象 / 函数式样式是 React 概念，不做组件级样式钩子。
- **`name` 与原生表单提交**：桌面无 DOM `input[type=radio]` 分组，组内关系由 `RadioGroup` 结构承担，表单状态由 Field 系列承担。
- **`title` / `id` / `required` / `onChange` 的逐 option 字段**：标题等纯 DOM 属性不做；必填走 Field；单选项回调可用 `AddItem` 返回的 `Radio.OnChange` 或组回调。
- **任意 ReactNode 标签**：`text` 为纯文本自绘；复杂行用 `Radio` + 独立 `Label` / `FieldChoiceCard` 组合。
- **非字符串选项值**：`number` / `boolean` 值统一转 `string`(与 `CheckboxGroup` / `FieldValue` 口径一致)，由调用方格式化。
- **Grid / Col 栅格**：布局归外层流式容器；组只提供 `block` 等分与 `Horizontal` 横向排列。
- **弃用的 `vertical` 别名与独立 `Radio.Button` 类型**：方向由默认竖向 + `SetHorizontal` 表达，按钮样式是 `Radio` 的选项/形态而非第二个类型。

### 16.4 shadcn 映射

```
圆形: ○ 未选(border-input)          ◉ 选中(bg-primary + 白点)   [现有 Radio]
按钮描边: 未选 bg-card/border-input  悬停/选中 bg-muted/foreground
按钮实心: 未选 bg-card/border-input  悬停 bg-muted → 选中 bg-primary + primary-foreground
```

| 部位 | 规格 |
|---|---|
| 按钮壳体 | 高度 28/32/36(Small/Medium/Large)，圆角 RadiusMd / RadiusLg；相连组间距 0，首项外侧角 / 末项外侧角保留，中间项直角；1px 边框；正文文字居中 |
| 按钮状态 | outline 未选 bg-card + border-input、悬停 bg-muted，选中 bg-muted + foreground；solid 未选同上，选中 bg-primary + border-primary + primary-foreground；禁用逐层 50% 且文字与宿主底色预混；invalid 红边 + 常驻红环；focus-visible 灰环与 invalid 同用内缩 3px 的环带画法 |
| 组布局 | 竖向条目铺满整行；横向非 block 按文字自然宽(主题切换重算)；block 横向等分并内容居中；按钮样式相邻无缝且间距恒 0 |
| 条目数据 | `RadioItem{Value, Text, Disabled}` 与逐个 `AddItem` 等价；`Text` 空回落 `Value` |

### 16.5 建议 API

```go
// 已有: Radio / RadioGroup（radio.go / radiogroup.go）
WithRadioInvalid() / WithRadioReadOnly() / SetInvalid / Invalid
SetSelected / Selected / Select / SetReadOnly / ReadOnly / SetDisabled / Disabled
SetFocusRingProxy / SetBackdrop / OnChange / FieldValue / SetFieldState / FieldDisabled

// 新增: Radio 条目选项与焦点（RD2 / RD8–RD11）
func WithRadioDisabled() RadioOption
func WithRadioButton() RadioOption
func WithRadioButtonStyle(s RadioButtonStyle) RadioOption
func WithRadioButtonSize(s RadioButtonSize) RadioOption
func (r *Radio) Focus() *Radio
func (r *Radio) Blur() *Radio
func (r *Radio) OnFocus(fn func()) *Radio
func (r *Radio) OnBlur(fn func()) *Radio

// 新增: Radio 按钮类型（RD8–RD10）
type RadioOptionType int
const (
	RadioOptionTypeDefault RadioOptionType = iota
	RadioOptionTypeButton
)
type RadioButtonStyle int
const (
	RadioButtonStyleOutline RadioButtonStyle = iota
	RadioButtonStyleSolid
)
type RadioButtonSize int
const (
	RadioButtonSizeMedium RadioButtonSize = iota // 32
	RadioButtonSizeSmall                         // 28
	RadioButtonSizeLarge                         // 36
)

// 现有: RadioGroup（已有组值 / 只读 / 否决 / 禁用 / 校验 / 横向 / Field）
AddItem(value, text string, opts ...RadioOption) *Radio
Attach(r *Radio, value string) *Radio
Value() string / SetValue(value string) / OnChange(func(string)) / OnValueChangeVeto(func(string) bool)
SetDisabled(bool) / SetInvalid(bool) / SetSpacing(int32) / SetHorizontal(bool) / SetFocusRingProxy(bool)

// 新增: 批量条目 / block / 按钮样式 / 尺寸 / 焦点环代理
type RadioItem struct {
	Value    string
	Text     string // 空回落 Value
	Disabled bool
}
func WithRadioGroupItems(items ...RadioItem) RadioGroupOption
func (g *RadioGroup) AddItems(items ...RadioItem) *RadioGroup
func WithRadioGroupBlock() RadioGroupOption
func (g *RadioGroup) SetBlock(v bool) *RadioGroup / Block() bool
func WithRadioGroupOptionType(t RadioOptionType) RadioGroupOption
func (g *RadioGroup) SetOptionType(t RadioOptionType) *RadioGroup / OptionType() RadioOptionType
func WithRadioGroupButtonStyle(s RadioButtonStyle) RadioGroupOption
func (g *RadioGroup) SetButtonStyle(s RadioButtonStyle) *RadioGroup / ButtonStyle() RadioButtonStyle
func WithRadioGroupSize(s RadioButtonSize) RadioGroupOption
func (g *RadioGroup) SetSize(s RadioButtonSize) *RadioGroup / Size() RadioButtonSize
```

### 16.6 交互与键盘

- **选择**：鼠标点击任意位置(圆形/文字/按钮)与空格选中；`Enter` 不选中；组内 ↑↓←→ 在可用项间循环移动并选中、Home/End 到首末，跳过禁用项；只读时方向键只搬焦点、换选被否决时还原到上一个被接受的值；程序化 `SetValue` 不触发否决与回调。
- **按钮样式**：同为 `Button_Type_Radio` 载体，共用原生单选互斥 / 空格 / 组内方向键 / 只读回滚 / 否决 / 禁用与校验；按钮组相邻无缝，`Btn` 高度随尺寸档变化，block 横向等分居中；条目文字始终居中。
- **block**：横向等分时每项 `Weight=1` 且内容居中；竖向仍铺满整行；切换 block / 选项形态 / 尺寸会同步重排、更新条目尺寸并重绘；换主题重新量宽。
- **禁用与级联**：`WithRadioDisabled()` / `RadioItem.Disabled` 只影响该条；组级禁用记录各条自身状态，重新启用后恢复；Field 级联走 `SetFieldState`；禁用不触发焦点回调。
- **焦点**：`Focus()` 把键盘焦点搬到条目(禁用时不动作)；`Blur()` 只在焦点在本控件时通过宿主窗口 `SetFocusEle(0)` 归还焦点，不改选中态；`OnFocus` / `OnBlur` 在真实焦点进出时各一次；焦点环仍只由键盘焦点显示，按钮样式与圆形同款。
- **Field**：`Radio` 的 `FieldValue` 选中返回 `"1"`，`RadioGroup` 返回当前组值；`Field.Attach` 自动级联 invalid / disabled，必填校验在组无选中时报错。

### 16.7 落地批次

1. **已有能力** — RD1 / RD2(SetDisabled) / RD4 / RD5 / RD6 / RD12 由现有 `Radio` / `RadioGroup` 承担，已在组件与 demo 中验收。
2. **批次 A(P1)** — 已落地：RD3 批量条目(`RadioItem` / `WithRadioGroupItems` / `AddItems`)、RD7 block 等分(`WithRadioGroupBlock` / `SetBlock` / `Block`)、RD8 按钮样式(`WithRadioGroupOptionType` / `SetOptionType` / `OptionType`、`WithRadioButton`)、RD9 描边/实心(`WithRadioGroupButtonStyle` / `SetButtonStyle` / `ButtonStyle`、`WithRadioButtonStyle`)、RD12 Field 回归。
3. **批次 B(P2)** — 已落地：RD10 尺寸档(`RadioButtonSize` / `WithRadioGroupSize` / `SetSize` / `Size`、`WithRadioButtonSize`)、RD11 焦点(`Focus` / `Blur` / `OnFocus` / `OnBlur`、`WithRadioDisabled`)。
4. 其余按 16.3 不搬；每批落地后更新本表状态 → `已落地`, 完成记录进 [CHANGELOG.md](../CHANGELOG.md)，不写日期。

### 16.8 实现前探针验证

- 按钮样式：横向/竖向无缝组的首尾外圆角与中间直角、相邻边单线不叠成 2px；描边选中 bg-muted、实心选中 bg-primary 且文字反色；禁用项 50% 预混、invalid 红边常驻且不压文字；150% DPI 下高度 28/32/36 与文字居中正确。
- block：横向圆形与按钮组按 `Weight=1` 等分、内容居中、右侧不溢出；组宽铺满卡片；竖向保持铺满。
- 批量条目：`Text` 空回落 `Value`、`Disabled` 仅禁用该项；初始值与组回调一致；构造期 `WithRadioGroupItems` 与逐个 `AddItem` 等价。
- 焦点：`OnFocus` / `OnBlur` 在鼠标、Tab、`Focus()` / `Blur()` 下各触发一次；禁用不触发；`Blur()` 后焦点归还宿主窗口且选中态不变。
- 亮 / 暗主题、150% DPI 下按钮组边框 / 圆角 / 环带无漏底色；组容器不出现原生焦点框，按钮与圆形均无布局裁剪。

### 16.9 验收要点

- 批量 options 值 / 顺序 / 禁用 / 初始值 / `OnChange` 与逐个 `AddItem` 一致；`Text` 回落 `Value`。
- 按钮样式组值 / 键盘(空格 + 方向键) / 只读与否决回滚 / 禁用与校验 / Field 必填与圆形单选项一致；描边与实心选中色符合 shadcn 令牌；尺寸档与 block 运行时切换即时重排重绘。
- `Focus` / `Blur` / `OnFocus` / `OnBlur` 行为成对且不改选中态；`SetHorizontal` / `SetBlock` / `SetOptionType` / `SetButtonStyle` / `SetSize` 运行时不丢失选中项与禁用态。
- 既有能力回归：圆形选中/未选/禁用/只读/否决/校验、横向自然宽、Attach 跨层条目、选择卡片指示器、Field 校验与禁用级联、暗色主题与 150% DPI、纯布局元素无原生焦点框。
- `registry.json` 的 `radio` / `radio-group` 闭包不变(只改现有文件)，逐组件单独安装 + `go build ./ui` 通过；demo 表单5 页补按钮样式 / 批量条目 / block 示例卡；`go test ./...` / `go vet ./...` / `go build ./...` 全绿。

