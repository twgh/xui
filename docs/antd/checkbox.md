> 台账索引: [ANTD-AUDIT.md](../ANTD-AUDIT.md)

## 四、Checkbox

### 4.1 结论

antd Checkbox 值得汲取的是**组批量 options、组级禁用、全选三态联动与焦点回调**；视觉与三态交互本库已有 shadcn / Base UI 权威实现。现有 `Checkbox`（三态、disabled、readOnly、可否决 `OnCheckedChange`、invalid、纯指示器 40×32 热区、选择卡片 / Field 适配）与 `CheckboxGroup`（组值、父项三态联动、`Attach` 跨层条目、组级禁用 / 校验、间距）已覆盖大部分语义；本次缺口集中在 CheckboxGroup 的批量条目（CB4）、父项三态计数排除禁用子项（CB7）、横向布局（CB10），以及 Checkbox 的焦点回调（CB11）。结论：**不新增组件**，就地补在 `checkbox.go` / `checkboxgroup.go`。

### 4.2 特性汲取表

| 编号 | 特性 | antd 语义 | 本库处理 | 优先级 | 状态 |
|---|---|---|---|---|---|
| CB1 | 受控 / 非受控 checked | `checked` / `defaultChecked` / `onChange(e.target.checked)`；受控值由外部状态回写 | 已落地：`WithCheckboxChecked`(初始直接落位不播过渡) / `SetChecked` / `Checked` / `OnChange(func(bool))`；另有可否决 `OnCheckedChange(func(bool) bool)`，程序化 `SetChecked` 不经过否决 | P0 | 已落地 |
| CB2 | 单条禁用 | `disabled` 失效状态 | 已落地：`WithCheckboxDisabled` / `SetDisabled` / `Disabled`；50% 透明、不可点击 / 聚焦、not-allowed 指针 | P0 | 已落地 |
| CB3 | 不确定态 | `indeterminate` 只负责样式控制，用于全选半选；可与 `checked` 同时给 | 已落地：`WithCheckboxIndeterminate` / `SetIndeterminate` / `Indeterminate`，减号同选中配色；按 Radix / Base UI 互斥三态处理（设 indeterminate 清 checked，用户点击 / 空格后落到选中）；不搬"与 checked 同时为 true 的独立样式位" | P0 | 已落地 |
| CB4 | 组 options 批量 | `options: string[] \| Option[]{label, value, disabled?}`，从数组生成组内条目 | 已落地：`CheckboxItem{Value, Text, Disabled}` + `WithCheckboxGroupItems(...)` / `AddItems(...)`；`Text` 空回落 `Value`，`Disabled` 等价 `WithCheckboxDisabled()`，组级禁用 / 校验 / 初始值照常级联 | P1 | 已落地 |
| CB5 | 组值 | `value` / `defaultValue` / `onChange(checkedValue[])` | 已落地：`WithCheckboxGroupValues` / `Values` / `SetValues` / `OnChange(func([]string))` / `FieldValue`（逗号连接）；值顺序按条目加入顺序；`SetValues` 程序化写入不触发回调 | P0 | 已落地 |
| CB6 | 全选 / 半选联动 | 官方"全选"示例用 `indeterminate` + 受控数组手动算父项 | 已落地：`CheckboxGroup.SetParent(parent)` 自动同步父项（全选 / 半选 / 未选），点父项把所有可切换子项切成同一状态 | P0 | 已落地 |
| CB7 | 禁用子项与父项三态 | 官方示例未给内置语义 | 已落地：`syncParent` 只统计可切换条目（禁用子项不参与，没有可切换条目时父项保持未选），`onParentChange` 仍只切可用子项 | P1 | 已落地 |
| CB8 | 组级禁用 | `Checkbox.Group disabled` 整组失效 | 已落地：`WithCheckboxGroupDisabled` / `SetDisabled` → 条目与父项一起禁用；重新启用按禁用前各条目自己的状态恢复（单独禁用的条目不会被误开）；禁用期间新增条目自动禁用 | P0 | 已落地 |
| CB9 | 嵌套 Checkbox + 外部布局 | 官方"布局"示例把 `Checkbox` 嵌在 `Checkbox.Group` 内，再配 Row/Col 栅格 | 已落地：`Attach(c, value)` 允许条目放在任意容器（Field / 行 / 列 / 选择卡片）并按组值参与联动；`Add` 仍用于直接子项 | P1 | 已落地 |
| CB10 | 组横向排列 | antd 用 Grid/Col 做多列布局 | 已落地：`WithCheckboxGroupHorizontal()` / `SetHorizontal(bool)` / `Horizontal()`，横向条目按文字自然宽、竖向铺满，主题切换重新量宽；多列网格由外层流式布局行 + 多个组组合，不内置 Grid/Col | P1 | 已落地 |
| CB11 | onFocus / onBlur 与 focus() / blur() | `onFocus` / `onBlur` 回调与方法 `focus()` / `blur()` | 已落地：`OnFocus(func())` / `OnBlur(func())`（挂 `AddEvent_SetFocus` / `AddEvent_KillFocus`，参考 Rating）与 `Blur()`（宿主窗口 `XWnd_SetFocusEle(hWnd, 0)` 归还焦点）；禁用时不触发 | P2 | 已落地 |
| CB12 | 表单绑定 | `Form.Item` 需 `valuePropName="checked"`（默认绑 `value`，对 Checkbox 不适用） | 已落地：`Field.Attach(Checkbox / CheckboxGroup)` 自动级联禁用 / 校验 / 焦点环代理；`FieldValue()` 单选框选为 `"1"`、组返回逗号连接值，必填校验直接可用，无需 valuePropName 这类映射配置 | P1 | 已落地 |

### 4.3 不搬

- **antd 视觉**：蓝色 `#1677ff` 勾选、antd 字号 / hover 描边、主题 token —— 已按 `checkbox.tsx` 落地 shadcn 令牌，不换 antd 皮肤。
- **`classNames` / `styles` 语义 DOM**：`root / icon / label` 的对象 / 函数式样式是 React / DOM 概念，不做组件级样式钩子。
- **任意 ReactNode 标签**：本库 `text` 为纯文本内嵌绘制；复杂行用独立 `Label` / `FieldChoiceCard` / 布局容器组合（已有 `BindToggle` / `BindFor` / 选择卡片）。
- **`CheckboxChangeEvent` 事件对象**：`e.target.checked` 在 Go 侧直接是 `OnChange(func(checked bool))`；可否决语义用 `OnCheckedChange`。
- **`name` / 原生表单提交 / ConfigProvider 级联**：桌面无 DOM 表单，绑定与校验由 Field 系列承担。
- **`indeterminate` 纯样式独立位**：不与 `checked` 同时成立；按 Base UI / Radix 互斥三态处理（设 `indeterminate` 清 `checked`）。
- **Grid / Col 栅格**：布局归外层流式布局容器，不在 CheckboxGroup 内建栅格系统；组只补横向排列（CB10）。
- **number / boolean 组值**：组值统一 `string`（与 `FieldValue` / `SelectItem` 一致），数值由调用方格式化。

### 4.4 shadcn 映射

```
□ 未选（border-input）        ☑ 选中（bg-primary + 白勾）
⊟ 半选 / 不确定（bg-primary + 减号）
全选 ── CheckboxGroup.SetParent ──> 子项全选 = 选中 / 部分 = 半选 / 全不选 = 未选
```

| 部位 | 规格 |
|---|---|
| 指示器 | size-4（16）rounded-[4px]；未选 border-input（暗色 bg-input/30）；选中 / 半选 bg-primary + border-primary，勾 / 减号 primary-foreground；focus-visible border-ring + ring-3 ring-ring/50；invalid 常驻 ring-destructive/20（暗色 /40）且红边优先；disabled 各图层 50% |
| 文字 / 标签 | 8px 间距、text-sm foreground；禁用 muted；元素左 4px 起；点击文字与指示器等价切换 |
| 纯指示器 | 16 方框居中在 40×32 热区；外部标签用 `BindToggle` / `BindFor` 关联 |
| 组 | 竖向 gap-2（8）、条目铺满；横向同 gap 8、条目按文字自然宽（对齐 RadioGroup）；组是纯布局容器，不画底、不聚焦 |
| 状态 / 过渡 | 勾选过渡走运行时 `HoverItem`（无定时器）；组级 disabled / invalid 级联到条目与父项，重新启用恢复条目自身禁用状态 |

### 4.5 现有与建议 API

```go
// 已有: Checkbox（checkbox.go）
func NewCheckbox(x, y, cx, cy int32, text string, hParent int, opts ...CheckboxOption) *Checkbox
WithCheckboxChecked(v bool) / WithCheckboxIndeterminate() / WithCheckboxDisabled()
WithCheckboxReadOnly() / WithCheckboxInvalid()
Checked() / SetChecked(v bool) / Indeterminate() / SetIndeterminate(v bool)
SetDisabled(v bool) / Disabled() / SetInvalid(v bool) / Invalid()
SetFocusRingProxy(v bool) / FocusRingProxy() / Toggle() / FitWidth()
SetBackdrop(fn func(*xui.Theme) xui.Color)
OnChange(fn func(checked bool)) / OnCheckedChange(fn func(checked bool) bool)
FieldValue() / SetFieldState(invalid, disabled bool)

// 新增: Checkbox 焦点（CB11）
OnFocus(fn func()) *Checkbox
OnBlur(fn func()) *Checkbox
Blur() *Checkbox // 把焦点归还宿主窗口，不改变勾选态

// 已有: CheckboxGroup（checkboxgroup.go）
func NewCheckboxGroup(hParent int, opts ...CheckboxGroupOption) *CheckboxGroup
WithCheckboxGroupValues(values ...string) / WithCheckboxGroupDisabled()
WithCheckboxGroupInvalid() / WithCheckboxGroupSpacing(px int32)
Add(value, text string, opts ...CheckboxOption) *Checkbox
Attach(c *Checkbox, value string) *Checkbox // 跨层条目（Field / 布局容器 / 选择卡片）
SetParent(parent *Checkbox) *CheckboxGroup  // 全选 / 半选联动
Values() []string / SetValues(values ...string) / OnChange(fn func(values []string))
SetDisabled(v bool) / Disabled() / SetInvalid(v bool) / Invalid() / SetSpacing(px int32)
SetFocusRingProxy(v bool) / FieldValue() / SetFieldState(invalid, disabled bool)

// 新增: 批量条目（CB4）与横向布局（CB10）
type CheckboxItem struct {
	Value    string
	Text     string // 空回落 Value（对应 antd string[] options）
	Disabled bool
}
func WithCheckboxGroupItems(items ...CheckboxItem) CheckboxGroupOption
func (g *CheckboxGroup) AddItems(items ...CheckboxItem) *CheckboxGroup
func WithCheckboxGroupHorizontal() CheckboxGroupOption
func (g *CheckboxGroup) SetHorizontal(v bool) *CheckboxGroup
func (g *CheckboxGroup) Horizontal() bool
```

### 4.6 交互与键盘

- **切换**：鼠标点击控件任意位置（指示器 / 文字）与空格切换；`Enter` 不切换（与原生 checkbox / Radix 一致）；`Toggle()` 供选择卡片 / 外部标签调用；不确定态用户切换落到选中；只读保留焦点但点击 / 空格不改状态；禁用不可聚焦、不可点。
- **否决与回滚**：`OnCheckedChange` 任一回调返回 false 即取消本次切换，回滚原生 Button 已写下的勾选位并保留进入前的不确定态（见 DESIGN 8.198）；程序化 `SetChecked` / `SetIndeterminate` 不经否决、不触发 `OnChange`。
- **焦点与反馈**：Tab 站点已登记（`xui.AttachWindow`）；focus-visible 灰环只在键盘焦点时画，invalid 红环常驻且优先；外层选择卡片 / FieldLabel 用 `SetFocusRingProxy(true)` 代理环；勾选过渡走运行时过渡（无定时器）；`SetBackdrop` 跟随宿主底色（表格行 / 卡片选中态）。
- **组联动**：父项三态按可切换子项统计（CB7 修复后：全选 = 选中、部分 = 半选、全不选 = 未选；无可用子项保持未选）；点父项只切换可用子项，且只在组值实际变化时通知一次；`CheckboxGroup.OnChange` 按条目加入顺序回传值；组级禁用 / 校验 / 间距 / 焦点环代理透传条目与父项；批量条目（CB4）与逐条 `Add` 等价（顺序、初始值、禁用 / 校验级联一致）。
- **横向布局（CB10）**：与 `RadioGroup` 同款 —— 横向条目按文字量出的自然宽设固定宽、竖向 `ItemFill`；`Attach` 到外层容器的条目宽度交给宿主；主题切换重算宽度；运行时 `SetHorizontal` 立即 relayout；组高始终自撑，组容器不聚焦。
- **焦点回调（CB11）**：`OnFocus` / `OnBlur` 只在真实焦点进入 / 离开时各触发一次（点击聚焦、Tab、`SetFocus` / `Blur`），禁用不触发；`Blur()` 把焦点交还宿主窗口（参考 Rating），不改变勾选态。
- **标签 / Field**：内嵌文字点击即切换；外部标签 `Label.BindFor` 只聚焦、`Label.BindToggle` 聚焦并切换；`Field.Attach` 自动 `SetFieldState` 级联 invalid / disabled，`FieldValue` 单个返回 `"1"` / `""`、组返回逗号连接值；`FieldChoiceCard` 整卡点击等价 `Toggle` 且指示器底色跟随卡片。

### 4.7 落地批次

1. **批次 A(P1 组能力)** — 已落地: CB4 批量条目（`CheckboxItem` / `WithCheckboxGroupItems` / `AddItems`）、CB7 父项三态排除禁用子项、CB10 横向布局（`WithCheckboxGroupHorizontal` / `SetHorizontal` / `Horizontal`，量宽逻辑对齐 RadioGroup）。
2. **批次 B(P2 焦点补齐)** — 已落地: CB11 `OnFocus` / `OnBlur` / `Blur()`（参考 Rating 的焦点消息接线与宿主窗口归还焦点）。
3. 已有能力均为已落地，本次无 P0 项；其余按 4.3 不搬。每批落地后: 更新本表状态 → `已落地`, 完成记录进 [CHANGELOG.md](../CHANGELOG.md); 不写日期。

### 4.8 实现前探针验证

- 横向 `LayoutEle`：`EnableHorizon(true)` 后组内直接子项按 `checkboxNaturalWidth` 设固定宽、竖向 `ItemFill`；运行时 `SetHorizontal` 与主题切换（字体变化）重新量宽；`Attach` 到外层容器的条目宽度不被改；组高自撑，卡内铺满不裁切。
- CB7 三态：禁用子项勾选 / 未勾选四种组合下父项状态正确；点父项跳过禁用子项；`OnChange` 只在组值变化时触发一次、无递归；组级禁用再启用后各条目自身禁用状态保留且父项重新同步。
- CB4 批量条目：`Text` 空回落 `Value`；初始值 / 禁用 / 校验与逐条 `Add` 一致；创建后再 `AddItems` 同样继承组级禁用 / 校验并触发一次父项同步。
- CB11 焦点：`AddEvent_SetFocus` / `AddEvent_KillFocus` 在 Tab / 点击 / `SetFocus()` / `Blur()` 下各触发一次，焦点环重绘状态同步；禁用不触发；选择卡片的焦点环代理不受影响。
- 150% DPI 下指示器居中、横向行高与间距；暗色令牌；组容器不出现原生焦点框（纯布局元素关焦点三件套 / 不登记 Tab）。

### 4.9 验收要点

- CB4 批量选项与逐条 `Add` 的值 / 顺序 / `OnChange` / `FieldValue` 一致；`Text` 回落、禁用项设置正确。
- CB7 可切换子项全选时父项为选中（不受未勾选禁用子项影响）、部分为半选、全不选为未选；点父项只改可用子项；组级禁用行为不回归。
- CB10 横向 / 竖向切换即时重排、条目宽随文字自然宽、主题切换重量宽、`Attach` 条目宽度不受影响。
- CB11 `OnFocus` / `OnBlur` 成对触发、`Blur()` 真正移走焦点且不改勾选态；只读 / 否决 / 禁用不回归。
- 既有能力回归：不确定态点击落到选中、空格切换、focus-visible 环与 invalid 红环、纯指示器 40×32 热区、选择卡片、Field 必填与禁用级联、暗色主题、150% DPI、纯布局元素无原生焦点框。
- `registry.json` 的 `checkbox` 闭包不变（只改现有文件），逐组件单独安装 + `go build ./ui` 通过；demo 表单5 页补示例卡；`go test ./...` / `go vet ./...` 全绿。

