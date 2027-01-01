> 台账索引: [ANTD-AUDIT.md](../ANTD-AUDIT.md)

## 十八、Switch

### 18.1 结论

antd Switch 值得汲取的是**状态文案、加载态、点击回调与焦点方法**: `checkedChildren / unCheckedChildren` 让开关直接携带状态文案并在切换时换边, `loading` 在执行中显示旋转图标并暂时禁用交互, `onClick(checked, event)` 与 `onChange` 分离, 以及 `focus() / blur()` 方法与焦点回调; 开关的受控 / 非受控、disabled、medium / small 两档、空格切换、只读与否决、校验态与 Field 集成, 现有 `Switch` 已覆盖。结论: **不新增组件**, 就地补在 `switch.go`; 文案只接受纯文本, 不搬任意 ReactNode、`classNames / styles`、Semantic DOM 与 React / DOM 属性。

### 18.2 特性汲取表

| 编号 | 特性 | antd 语义 | 本库处理 | 优先级 | 状态 |
|---|---|---|---|---|---|
| SWT1 | 受控 / 非受控 | `checked` / `defaultChecked` / `onChange(checked, event)`; 5.12 起 `value` / `defaultValue` 为其别名 | 已落地: `WithSwitchChecked`(初始值直接落位不播过渡) / `SetChecked` / `Checked` / `Toggle` / `OnChange(func(bool))`; 另有可否决 `OnCheckedChange(func(bool) bool)` 与只读 `WithSwitchReadOnly`; 程序化 `SetChecked` 不触发回调与否决 | P0 | 已落地 |
| SWT2 | 禁用 | `disabled` 失效状态 | 已落地: `WithSwitchDisabled` / `SetDisabled` / `Disabled`; 50% 透明、点击与空格不响应、不可聚焦、not-allowed 指针 | P0 | 已落地 |
| SWT3 | 尺寸 | `size: medium`(22 高) / `small`(16 高) | 已落地(按 shadcn 两档, 不搬 antd 数值): `WithSwitchSize(SwitchDefault 32×18 / SwitchSm 24×14)` | P0 | 已落地 |
| SWT4 | 开关文案 `checkedChildren / unCheckedChildren` | 选中 / 未选时开关内显示的内容(ReactNode, 可为文字或图标); 配文案后轨道按内容加宽, 切换时内容随滑块换边 | 已落地: `WithSwitchCheckedChildren(text)` / `WithSwitchUnCheckedChildren(text)`(及 `SetCheckedChildren` / `SetUnCheckedChildren` / 读取方法); 纯文本自绘, 轨道按两侧较宽文案加宽, 选中文案在左、未选文案在右(远离滑块一侧), 随滑块过渡从各自区域边缘滑入 / 滑出; 空串 = 该状态无文案; 图标 / 任意节点不搬(见 18.3) | P1 | 已落地 |
| SWT5 | 加载中 `loading` | 滑块内显示旋转加载图标; 合并进禁用(不可点击 / 聚焦, 透明度 0.65), `aria-busy` | 已落地: `WithSwitchLoading` / `SetLoading(bool)` / `Loading()`; 滑块中心绘制 `loader-circle` 旋转图标(运行时 `xui.Spin`, 默认 10 / sm 8px)并暂时禁用交互(点击 / 空格 / `Toggle` / 聚焦), 关闭后恢复原禁用状态; 加载透明度 0.65(shadcn 禁用仍为 0.5); 程序化 `SetChecked` 仍生效; 图标按滑块反色, 亮暗主题都可辨 | P1 | 已落地 |
| SWT6 | 点击回调 `onClick` | `onClick(checked, event)` 在改变回调之后触发, 与 `onChange` 分离; 键盘空格触发的点击同样计入 | 已落地: `OnClick(func(checked bool))`; 鼠标点击与空格激活均触发, 参数为本次尝试的目标态(只读 / 被否决回滚时仍按尝试值回调, 但 `OnChange` 不触发); 禁用 / 加载中不触发; 程序化 `SetChecked` / `Toggle` 不触发 | P2 | 已落地 |
| SWT7 | 焦点方法与回调 | 方法 `focus()` / `blur()`; 焦点进出回调 | 已落地: `Focus()`(禁用 / 加载中不动作) / `Blur()`(只在焦点位于本控件时归还宿主窗口); `OnFocus(func())` / `OnBlur(func())` 在真实焦点进出时各触发一次; 焦点环仍只由键盘焦点显示 | P2 | 已落地 |
| SWT8 | 表单绑定 | `Form.Item` 默认绑定 `value`, 需 `valuePropName="checked"`(FAQ) | 已落地: `Field.Attach(Switch)` 自动级联 invalid / disabled 与焦点环代理; `FieldValue()` 打开为 `"1"`、关闭为空串, 必填校验直接可用, 无需 valuePropName 这类映射配置 | P1 | 已落地 |
| SWT9 | 样式钩子与 DOM 属性 | `classNames / styles`(root / content / indicator, 支持对象或函数)、Semantic DOM、`id` / `title` / `tabIndex` / `autoFocus` | 不做: 外观走主题令牌与固定结构, 无组件级样式钩子; 自动聚焦用 `Focus()`, 其余 DOM 属性无对应桌面语义 | P2 | 不做 |

### 18.3 不搬

- **antd 视觉**: 蓝色 `#1677ff`、44×22 / 28×16 轨道、白色把手阴影、内容用 margin 做换位的实现、按下内缩 —— 按 shadcn `switch.tsx` 的令牌与几何(32×18 / 24×14, 禁用 0.5); 文案只延长胶囊轨道。
- **任意 ReactNode 文案**: `checkedChildren / unCheckedChildren` 只接受纯文本; 图标 / 组件节点不做(需要图标用文本符号或外部 `Label`)。
- **`classNames` / `styles` 与 Semantic DOM**: `root / content / indicator` 的对象 / 函数式样式是 React / DOM 概念, 不做组件级样式钩子。
- **`value` / `defaultValue` 别名**: Go API 以 `WithSwitchChecked` + `SetChecked` 表达初始值与程序化写入, 不另设同义入口。
- **事件对象第二参数**: `onChange(checked, event)` / `onClick(checked, event)` 的 React 事件对象不暴露, 只回传 `checked`。
- **`id` / `title` / `tabIndex` / `autoFocus` / `name`**: 表单与无障碍属性由桌面宿主 / Field / `Focus()` 承担, 不照搬 DOM 属性。
- **受控 / 非受控的两种 React 写法**: 本库控件统一「内部持值 + 用户操作后更新并回调, `Set*` 程序化写入不回调」, 见 DESIGN 第四节末的语义汇总口径。

### 18.4 shadcn 映射

```
轨道: default 32×18 / sm 24×14 圆形胶囊, 选中 bg-primary, 未选 bg-input(暗色 input/80)
滑块: default 16 / sm 12 圆形, 两侧各留 1px; 亮色 bg-background, 暗色选中 primary-foreground / 未选 foreground
文案: 选中 PrimaryForeground(左) / 未选 MutedForeground(右), default 11px / sm 10px
加载: 滑块中心 loader-circle 旋转, default 10px / sm 8px
```

| 部位 | 规格 |
|---|---|
| 元素尺寸 | 轨道左右上下各留 `switchRingPad=3`(焦点环 / 校验环与点击热区); 轨道含文案时宽 = `inset(1) + 滑块 + 间距(4) + 较宽文案 + 远端内距(5)`, 不低于基础宽 32 / 24; 高不变 |
| 文案区 | 选中态在左、未选态在右, 区域宽 = 较宽文案宽; 文案在区域内水平 + 垂直居中并裁剪在自身区域内, 随 `thumbPos` 从外侧边缘滑入 / 滑出(选中向左滑入、未选向右滑出, 反向对称) |
| 文案状态色 | 选中 PrimaryForeground / 未选 MutedForeground; 禁用 50%、加载 65% 按轨道有效底色预混后绘制(不给文字叠 alpha, 同 DESIGN 第四节末禁用口径) |
| 加载图标 | 滑块中心绘制 `icons.IconLoaderCircle`, 按墙钟 1s/圈旋转(`xui.Spin`); 选中用 Primary、未选用 MutedForeground(暗色用 Background), 禁用 / 加载时随组级透明一起预混; 关闭加载时显式停表 |
| 状态 | 禁用: 轨道 / 滑块 / 文案 / 加载图标整体 50%; 加载: 合并禁用交互、整体 65%; `aria-invalid` 红边 + ring-3 destructive/20(暗色 /50、/40), focus-visible ring-ring/50 规则与无文案时一致 |

### 18.5 建议 API

```go
// 已有: Switch（switch.go）
WithSwitchSize / WithSwitchChecked / WithSwitchDisabled / WithSwitchInvalid / WithSwitchReadOnly
Checked / SetChecked / Toggle / SetReadOnly / ReadOnly / SetDisabled / Disabled
SetInvalid / Invalid / SetFocusRingProxy / FocusRingProxy / SetBackdrop
OnChange(func(bool)) / OnCheckedChange(func(bool) bool)
FieldValue / SetFieldState / FieldDisabled

// 新增: 文案 / 加载 / 点击回调 / 焦点
func WithSwitchCheckedChildren(text string) SwitchOption
func WithSwitchUnCheckedChildren(text string) SwitchOption
func WithSwitchLoading() SwitchOption
func (s *Switch) SetCheckedChildren(text string) *Switch
func (s *Switch) SetUnCheckedChildren(text string) *Switch
func (s *Switch) CheckedChildren() string
func (s *Switch) UnCheckedChildren() string
func (s *Switch) FitWidth() *Switch
func (s *Switch) SetLoading(v bool) *Switch
func (s *Switch) Loading() bool
func (s *Switch) OnClick(fn func(checked bool)) *Switch
func (s *Switch) Focus() *Switch
func (s *Switch) Blur() *Switch
func (s *Switch) OnFocus(fn func()) *Switch
func (s *Switch) OnBlur(fn func()) *Switch
```

### 18.6 交互与键盘

- **切换路径**: 鼠标点击走原生 Check 按钮事件, 空格走元素 KeyDown(原生 Check 按钮不响应空格); 两者统一先问 `OnCheckedChange` 否决, 放行后写状态 -> 滑块过渡 -> `OnChange` -> `OnClick`。`OnClick` 参数是本次尝试的目标态; 只读与否决回滚时 `OnChange` 不触发, `OnClick` 仍按尝试值触发。
- **程序化写入**: `SetChecked` / `Toggle` 不改选中态以外的回调约定(`SetChecked` 不触发回调与否决, `Toggle` 走否决 + `OnChange` 但不触发 `OnClick`); loading 期间 `Toggle` 为空操作, `SetChecked` 照常生效。
- **加载态**: `SetLoading(true)` 进入合并禁用(元素 `Enable(false)` + 关闭焦点 / Tab + not-allowed 指针), 显示旋转图标并按 65% 绘制; `SetLoading(false)` 按 `SetDisabled` 的实际状态恢复可交互并停掉旋转定时器; `SetDisabled(false)` 在加载中不会解禁。
- **文案**: 文案在滑块对侧, 选中在左、未选在右; 切换时随滑块位置滑入 / 滑出并裁剪在各自区域; 只有一侧文案时另一侧留空; 运行时 `SetCheckedChildren` / `SetUnCheckedChildren` 立即重量元素宽度并沿父链重排, 清空两侧文案恢复 32 / 24 基础宽。
- **焦点**: `Focus()` 把键盘焦点搬到开关(禁用 / 加载中不动作); `Blur()` 只在焦点在本控件时通过宿主窗口 `SetFocusEle(0)` 归还焦点, 不改选中态; `OnFocus` / `OnBlur` 在真实焦点进出时各一次; 空格仍只切换不滚动页面。
- **Field**: `FieldValue` 返回 `"1"` / `""`; `Field.Attach` 自动级联 invalid / disabled; 校验失败为轨道红边 + 常驻红环, 不依赖焦点。

### 18.7 落地批次

1. **已有能力** — SWT1 / SWT2 / SWT3 / SWT8 由现有 `Switch` 承担。
2. **批次 A(P1)** — SWT4 文案(`WithSwitchCheckedChildren` / `WithSwitchUnCheckedChildren` / `Set*` / 读取方法 / `FitWidth`)、SWT5 加载(`WithSwitchLoading` / `SetLoading` / `Loading`)。
3. **批次 B(P2)** — SWT6 `OnClick`、SWT7 `Focus` / `Blur` / `OnFocus` / `OnBlur`。
4. 其余按 18.3 不搬; 每批落地后更新本表状态 → `已落地`, 完成记录进 [CHANGELOG.md](../CHANGELOG.md), 不写日期。

### 18.8 实现前探针验证

- 文案: default / sm 两档随单字 / 双字中文、英文、两侧不等宽文案加宽轨道(按较宽者), 选中在左 / 未选在右, 切换中不溢出轨道、不压滑块; 动态改文案后矩形变化、同行兄弟重排无残影; 清空文案恢复 32 / 24 与原有几何; 150% DPI 下文案居中不裁剪。
- 加载: 滑块中心旋转图标可见(10 / 8px), 鼠标 / 空格 / `Toggle` / 焦点 / Field 联动均被拦住, `SetLoading(false)` 后恢复; 亮 / 暗主题图标与滑块对比明显; 关闭加载与销毁后 `Spin` 停表。
- 回调: 鼠标与空格走同一路径, `OnChange` 先于 `OnClick`; 只读 / 否决时 `OnChange` 不触发、`OnClick` 收到尝试值; 禁用 / 加载不触发; 程序化写入不触发 `OnClick`。
- 焦点与回归: `Focus` / `Blur` / `OnFocus` / `OnBlur` 成对且不改选中态; 只读 / 否决 / 禁用 / 校验红边与常驻红环 / 选择卡片 / 表格单元格 / 暗色与 150% DPI 无回归。

### 18.9 验收要点

- 文案轨道宽度按较宽文案计算且两档一致; 切换与回滚时文案位置与滑块方向一致; 改文案 / 清空文案即时重排并重绘。
- loading 期间所有用户交互被拦住、程序化 `SetChecked` 仍生效; 关闭加载恢复禁用前状态(自身禁用 / Field 禁用不被误开); 加载图标旋转且停表正常。
- `OnClick` 与 `OnChange` 分离且顺序固定; 只读 / 否决 / 禁用 / 加载口径一致; `Focus` / `Blur` / `OnFocus` / `OnBlur` 与 Checkbox / Radio 同款。
- 既有能力回归: 两档尺寸、空格切换、只读回滚、否决、aria-invalid、Field 校验与禁用级联、选择卡片、表格单元格、暗色主题与 150% DPI、纯布局元素无原生焦点框。
- `registry.json` 的 `switch` 闭包按新增依赖更新(补 `group.go`), 逐组件单独安装 + `go build ./ui` 通过; demo 表单2 页补文案 / 加载示例; `go test ./...` / `go vet ./...` / `go build ./...` 全绿。
