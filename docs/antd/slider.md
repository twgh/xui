> 台账索引: [ANTD-AUDIT.md](../ANTD-AUDIT.md)

## 六、Slider

### 6.1 结论

antd Slider 的价值在**刻度体系与范围交互的完整语义**: `marks` 分段刻度(含 `step=null` 只落刻度、点击刻度标签把最近滑块移到该刻度)、`dots` 步进点、`included` 包含 / 并列关系、`startPoint` 单值高亮起点、数值 Tooltip(`formatter` 自定义 / `null` 隐藏、`open` 常显常隐、`placement`)、`disabled` 数组按 handle 禁用(禁用 handle 作为其他 handle 的移动边界)、`range.draggableTrack` 已选区间整体平移、`range.editable` + `minCount` / `maxCount` 动态增减节点, 以及 `keyboard` 开关与 `focus()` / `blur()` 方法。视觉全部换成 shadcn: 轨道 / 已选区间 / 滑块沿用现有 `slider.tsx` 的几何与令牌, 刻度文字 / 圆点 / 气泡用 shadcn 令牌自绘或复用运行时 Tooltip; antd 的蓝色轨迹 / 10px 手柄 / 圆点配色不搬。现有 `slider`(`components/slider.go`)已覆盖单值 / 范围 / 多滑块、`min` / `max` / `step` 吸附、垂直 / 反向、整体禁用、`minStepsBetweenThumbs`、`largeStep`、`thumbAlignment=edge`、点击跳转 / 拖动 / 键盘、`OnChange` / `OnValuesChange` / `OnValuesCommit` 与 Field 集成; antd 的 `range` 布尔开关与 number / 数组双形态, 在本库由 `values` 数组长度自然表达(1 单值 / 2 范围 / 3+ 多点)。结论: **不新增组件**, 缺口按 6.7 批次补在现有 `slider` 上。

### 6.2 特性汲取表

| 编号 | 特性 | antd 语义 | 本库处理 | 优先级 | 状态 |
|---|---|---|---|---|---|
| SL1 | 单值 / 范围 / 多滑块 | `value` / `defaultValue` 支持 number 与 number[]; `range` 开双滑块; 多点组合用多元素数组 | 已落地: `WithSliderValues` / `WithSliderRangeValue`, 数组长度 = 滑块数(1 单值 / 2 范围 / 3+ 多点); 自动升序、夹取值域、按最小间距拉开; `Value` / `Values` / `ValueAt` / `SetValue` / `SetValues` / `SetValueAt` | P0 | 已落地 |
| SL2 | 值域与步进 | `min` / `max` / `step`(默认 1); 取值吸附到 `min + n×step` 并夹取值域 | 已落地: `WithSliderRange` / `WithSliderStep`(step=0 为连续, 对齐 Base UI / shadcn); `step=null`(仅 marks / min / max 可选)归 SL7 | P0 | 已落地 |
| SL3 | 垂直 / 反向坐标轴 | `vertical`、`orientation`(同时给时 orientation 优先)、`reverse` | 已落地: `WithSliderVertical` / `WithSliderInverted`; 反向同时翻转视觉与方向键走向; 不另开 orientation 同义项 | P0 | 已落地 |
| SL4 | 整体禁用 | `disabled=true` 整体失效 | 已落地: `WithSliderDisabled` / `SetDisabled`, 不可点 / 不可聚焦 / 50% 组级透明预混(滑块不透出下层区间) | P0 | 已落地 |
| SL5 | 禁用指定 handle | `disabled` 可传 `boolean[]`, 按索引禁用对应 handle; 禁用 handle 作为移动边界, 其他 handle 无法越过; 禁用 handle 不可拖 / 不可键盘; 任一 handle 禁用时 `editable` 自动关闭; 全部禁用等价整体禁用 | 缺口: 现有仅整体禁用; 需新增与 `values` 对齐的逐 thumb 禁用标志, 接入拖动 / 键盘 / 点击跳转(相邻可用 thumb 被夹在禁用 thumb 之间), 组级禁用解除后保留各 thumb 自身状态 | P1 | 已落地 |
| SL6 | 键盘与 keyboard 开关 | `keyboard` 默认 true; `←↓` / `→↑` 一个步进、`Home` / `End` 到 min / max、`PageUp` / `PageDown` 两次单步(±2 步); `keyup` 触发 `onChangeComplete` | 部分落地: 方向键(step, 连续时 ±5%)、`Shift+方向` 与 `PageUp` / `PageDown` 走 `largeStep`(默认 step×10, 可 `WithSliderLargeStep` 覆盖)、`Home` / `End`、inverted 反向、focus-visible 环已有; 缺口: 无 `keyboard` 关闭开关(只能整体禁用); 保留现有 `largeStep` 步幅与每次按键触发 `OnValuesCommit` 的口径, 不改成 antd 的 ±2 步 / keyup | P1 | 已落地 |
| SL7 | marks 刻度标记 | `marks` 以数值为键标注刻度(可为 `{label, style}`), 位置在轨道旁; 可点击标签把最近 handle 移到该刻度; `step=null` 时可选值仅有 marks、`min`、`max` | 缺口: 需 `SliderMark{Value, Label}` + `WithSliderMarks`; 越界刻度忽略; 水平在轨道下方 / 垂直在左侧排布, 相邻标签重叠时避让; 点击标签移动最近可用 thumb; 新增 marks 吸附模式(拖动 / 点击 / 键盘都在 marks、min、max 中取最近值) | P1 | 已落地 |
| SL8 | dots 步进点 | `dots` 在每个有效步进位置画圆点, 落在已选区间内为激活态 | 已落地: `WithSliderDots`, 按 step 在轨道上画等距圆点(同 antd dot 几何: 直径 8px、2px 描边在圆内, 内芯取 Card, 激活描边 Ring / 未激活描边 Border); 点过密时按最小 12px 间距抽稀; 纯展示, 不参与命中 | P2 | 已落地 |
| SL9 | included 包含关系 | `included` 默认 true: marks 场景下已选区间连续高亮; false 表示并列, 不画连续已选轨道(marks / dots 也不着激活色) | 缺口: `WithSliderIncluded(false)` 不画已选区间、marks / dots 不着激活色; 不影响取值与交互 | P1 | 已落地 |
| SL10 | startPoint 单值高亮起点 | 单滑块模式高亮轨道的起始值, 默认 `min`; 用于以中点 / 任意值为原点的双向填充 | 缺口: `WithSliderStartPoint`, 只改单值模式下已选区间与 marks / dots 激活区间的几何起点(水平 / 垂直 / inverted 统一走 `geoFrac`); 多滑块忽略 | P2 | 已落地 |
| SL11 | 数值 Tooltip | 悬停 / 聚焦 / 拖动 handle 时显示当前值; `formatter` 自定义内容、`null` 隐藏; `open=true` 常显 / `false` 常隐; `placement` 默认水平 `top`、垂直 `right`; 自动避让工作区; 自动模式多滑块只显示活动 handle 一个气泡; 拖整段轨道不显示 | 缺口: `WithSliderTooltipFormatter` / `WithSliderTooltipHide` / `WithSliderTooltipOpen` / `WithSliderTooltipSide`; 气泡复用运行时 Tooltip 的 shadcn 视觉(手动锚点模式), 跟随 thumb 中心并夹进工作区, 非激活窗不抢焦点; 默认数值文本四舍五入到两位小数 | P1 | 已落地 |
| SL12 | 范围整体拖拽 | `range.draggableTrack`: 拖已选区间整体平移, 保持跨度、按 step 吸附、两端夹进 `[min, max]`; `step=null` 时不支持; 有禁用 handle 时不生效; 拖动整段不显示 Tooltip | 缺口: `WithSliderDraggableTrack`; 按下点落在首尾已选区间内部且不是 thumb 时进入整体平移, 以按下快照为基准偏移, 松手 commit; 与 editable 互斥 | P2 | 已落地 |
| SL13 | 动态增减节点 | `range.editable` + `minCount` / `maxCount`: 点击轨道空白新增节点(达 `maxCount` 后改为移动最近 handle), 新节点立即聚焦可拖; 拖 handle 垂直离开轨道 >130px 松手删除; `Delete` / `Backspace` 删除当前节点; 数量受 `minCount` / `maxCount` 限制; 与 `draggableTrack` 互斥; 任一 handle 禁用时整体关闭 | 缺口: `WithSliderEditable(minCount, maxCount)`; 点击轨道空白在命中值处插入 thumb(按 step / marks 吸附、不与已有值重合), `Delete` / `Backspace` 删除活动 thumb, 拖出阈值用逻辑像素; 删除后焦点前移; 值顺序与索引联动(禁用标志 / 回调值) | P2 | 已落地 |
| SL14 | 变更 / 完成事件 | `onChange` 值变化时连续触发; `onChangeComplete` 在 `mouseup` / `keyup` 触发(`onAfterChange` 已废弃) | 已落地: `OnChange(func(float64))`(单值兼容) / `OnValuesChange(func([]float64))` / `OnValuesCommit(func([]float64))`(拖动松手与键盘调整时) | P0 | 已落地 |
| SL15 | focus() / blur() 与焦点回调 | 方法 `focus()` / `blur()`; `onFocus` / `onBlur` | 缺口: 现有只在点击时内部 `SetFocus`, 未导出 Focus / Blur / OnFocus / OnBlur; 参考 Checkbox / DatePicker 口径: `OnFocus` / `OnBlur` 挂 SetFocus / KillFocus 成对触发、禁用不触发, `Blur()` 归还宿主窗口焦点 | P2 | 已落地 |
| SL16 | Form / Field 集成 | `Form.Item` 直接受控 number / number[] | 已落地: `FieldValue`(值文本) / `SetFieldState`(级联禁用) / `FieldDisabled`; Slider 没有 invalid 红态(antd 也无 status), 不做 | P1 | 已落地 |

### 6.3 不搬

- **antd 视觉与 Design Token**: `#91caff` / `#1677ff` 蓝、10 / 12px 手柄、2 / 2.5 边框、`dotBorderColor` / `railBg` / `trackBgDisabled` 等 token, 以及 `handleActiveOutlineColor` 外框 —— 全部按 shadcn 令牌与现有 `slider.tsx` 几何(轨道 h-1 muted、已选 primary、滑块 size-3 白底 + ring 描边、hover / 拖动 / focus-visible 环)出图。
- **`classNames` / `styles` 语义化插槽与 rc 级渲染钩子**: `root / track / tracks / rail / handle / mark` 的 class / style 对象与函数形态、废弃的 `railStyle` / `trackStyle` / `handleStyle`、`dotStyle` / `activeDotStyle`、`handleRender` / `activeHandleRender` 都是 React / DOM 概念, 不引入; 刻度标签只取纯文本, 复杂标签 / 自定义外观用外部元素或后续绘制钩子解决。
- **React / DOM 专属属性**: `id` / `className` / `style` / `tabIndex` / `autoFocus` / `aria*` / `onFocus` 的 DOM 事件对象、`getPopupContainer`、`autoAdjustOverflow`(弹层定位与工作区夹取由本库自行处理)、`onBeforeChange` / `count` / `allowCross` / `pushable`(rc 级, antd 未暴露; 本库 values 始终升序不交叉, 最小间距已由 `WithSliderMinStepsBetweenThumbs` 表达)。
- **`range` 布尔 / 对象双形态与受控 / 非受控命名**: 本库由 `values` 数组长度决定单值 / 范围 / 多点, `value` / `defaultValue` 的受控与非受控统一为构造选项 + `SetValue(s)` 程序化写入(不触发回调), 不另加 `range` 开关或 `defaultValue` 别名; 废弃的 `onAfterChange` 由 `OnValuesCommit` 承担。
- **`vertical` 与 `orientation` 双开关**: 只保留 `WithSliderVertical`, 不另加同义字段。
- **带输入框同步 / 带 icon 的滑块**: antd 页面是组合示例(InputNumber 双向同步、轨道两端放图标), 不是 Slider 内置能力; 本库由调用方用 `Input`(步进器) / `Label` / 图标元素在流式布局里组合, 后续可在 demo 补示例卡, 不新增 Slider 联动 API。
- **多点组合 demo 的渐变轨道、RTL 镜像**: 自定义轨道配色与 RTL 方向不在本库范围; marks / dots 的激活色一律用主题令牌。

### 6.4 shadcn 映射

```
              ┌───────┐
              │  50   │ ← 数值 Tooltip: shadcn 气泡(水平在滑轨上方, 垂直在右侧)
              └───┬───┘
    ○━━━━━━━━━━━━━●━━━━━━━━━━━━○      ← 轨道 h-1 muted / 已选 primary; thumb size-3 白底 + ring
    0        25        50       100  ← marks: text-xs, 区间外 muted-foreground, 区间内 foreground
    ○        ○         ○        ○    ← dots: 步进点 8px 描边圆点(内芯 Card; 区间外 border 描边, 区间内 ring 描边)
```

| 部位 | 规格 |
|---|---|
| 轨道 / 已选区间 / 滑块 | 沿用现有 shadcn `slider.tsx` 几何与令牌; `included=false` 只画轨道、不画已选区间; `startPoint` 改单值模式已选区间的几何起点; 全部在 Slider 自身 `onPaint` 里绘制, 不建额外子元素 |
| marks | 刻度标签 12px: 未激活 muted-foreground、落在已选区间内 foreground; 水平在轨道下方 8px 居中, 垂直在轨道左侧右对齐 / 居中; 相邻标签重叠时按量宽避让(跳过或省略号); 轨道上的刻度短线 2px 宽(以刻度值为中心, 与步进点 / 滑块同心)、伸出轨道 6px, 先于轨道画并伸到轨道中线(轨道盖住轨道内部分, 端点刻度顶进圆角不留缝), 轨道两端在有端点刻度时外扩到刻度线外缘; 未激活 muted-foreground/50、激活 foreground/60; 点击标签的命中由 Slider 的 `LButtonDown` 按标签矩形判定, 纯装饰不建元素、不登记焦点 |
| dots | 直径 8px 描边圆点(同 antd dot): 2px 描边在圆内、内芯取宿主表面色 Card, 未激活描边 Border、激活描边 Ring(primary 的中间色, 与滑块描边同色); 按 step 等距排布, 与轨道中线对齐; 先画刻度短线再画圆点(圆点盖住短线靠近轨道的一段); 点过密时按最小 12px 间距抽稀; 不参与命中 |
| 数值气泡 | 复用运行时 `Tooltip` 的气泡视觉(shadcn 令牌), 跟随 thumb 中心定位(水平默认上方, 垂直默认右侧, 可配), 超出工作区翻转 / 夹取; 拖整段轨道时不显示; 非激活窗不抢焦点 |
| 禁用 handle | 该 thumb 按组级 50% 与宿主底色预混(同整体禁用口径, 不透明), 无 hover / drag / focus-visible 环; 其他 handle 到它为止被夹住; 点击 / 键盘跳过它 |
| editable | 新增 thumb 出现即获焦点并可直接拖; 垂直拖出 >130 逻辑像素进入删除态(该 thumb 淡化 / 半透明), 松手移除; 达到 `maxCount` 后点击轨道改为移动最近可用 thumb |
| 装饰 / 焦点 | marks / dots / 标签 / 气泡都不进 Tab 顺序; 若后续把标签或气泡做成元素, 纯装饰部分必须 `EnableMouseThrough(true)` + `EnableFocus(false)` + `EnableDrawFocus(false)`(见 DESIGN 210) |

### 6.5 建议 API

```go
// 已有(保持不变)
func NewSlider(x, y, cx, cy int32, hParent int, opts ...SliderOption) *Slider
WithSliderRange(min, max float64) / WithSliderStep(step float64)
WithSliderValues(vals ...float64) / WithSliderRangeValue(from, to float64)
WithSliderVertical() / WithSliderInverted() / WithSliderDisabled()
WithSliderMinStepsBetweenThumbs(n int) / WithSliderLargeStep(step float64)
WithSliderThumbAlignment(a SliderThumbAlignment)
Value() / Values() / ValueAt(i) / SetValue(v) / SetValues(vals...) / SetValueAt(i, v)
SetDisabled(v) / Disabled() / OnChange / OnValuesChange / OnValuesCommit
FieldValue() / SetFieldState / FieldDisabled

// 新增: 刻度与高亮关系(SL7–SL10)
type SliderMark struct {
	Value float64
	Label string // 空 = 只画刻度短线 / 点, 不写文字
}
func WithSliderMarks(marks ...SliderMark) SliderOption
func (s *Slider) SetMarks(marks ...SliderMark) *Slider
func (s *Slider) Marks() []SliderMark
func WithSliderDots(on ...bool) SliderOption        // dots: 每个有效步进位置一个点
func WithSliderIncluded(on bool) SliderOption       // included: 默认 true; false = 并列不填充轨道
func WithSliderStartPoint(v float64) SliderOption   // 单值高亮起点, 默认 min
func WithSliderSnapMarks(on ...bool) SliderOption   // antd step=null: 只能落在 marks / min / max

// 新增: 数值 Tooltip(SL11)
func WithSliderTooltipFormatter(fn func(v float64) string) SliderOption // 返回空串 = 该气泡不显示
func WithSliderTooltipHide() SliderOption                               // formatter=null
func WithSliderTooltipOpen(open bool) SliderOption                      // true 常显 / false 常隐
func WithSliderTooltipSide(side TipSide) SliderOption                   // 水平默认上, 垂直默认右

// 新增: 逐 thumb 禁用 / 键盘开关 / 焦点(SL5 / SL6 / SL15)
func WithSliderDisabledThumbs(disabled ...bool) SliderOption // 与 values 一一对应
func (s *Slider) SetThumbDisabled(index int, disabled bool) *Slider
func (s *Slider) ThumbDisabled(index int) bool
func WithSliderKeyboard(on bool) SliderOption // 默认 true; false 仍可聚焦但不响应键盘调值
func (s *Slider) OnFocus(fn func()) *Slider
func (s *Slider) OnBlur(fn func()) *Slider
func (s *Slider) Focus() *Slider
func (s *Slider) Blur() *Slider

// 新增: 范围交互(SL12 / SL13)
func WithSliderDraggableTrack(on ...bool) SliderOption // 拖已选区间整体平移
func WithSliderEditable(minCount, maxCount int) SliderOption // 动态增减节点(0 = 不限); 与 DraggableTrack 互斥
```

### 6.6 交互与键盘

- **现有行为(不回归)**: 点击轨道把最近的滑块跳到点击位置并开始拖; 按住滑块拖拽(捕获鼠标, 拖出元素也继续); 多滑块始终升序、不相交, 相邻间距受 `minStepsBetweenThumbs` 约束; 点击后显式 `SetFocus`; 滑块 hover / 拖动 / 键盘焦点显示 ring-3 光环; 整体禁用不可点、不可聚焦; 垂直方向值从下往上增长, inverted 同时翻转视觉与方向键。
- **键盘(SL6)**: `←→` / `↑↓` 一个步进(step=0 连续时 ±5% 值域), `Shift+方向` 与 `PageUp` / `PageDown` 走 `largeStep`(默认 step×10, 可显式覆盖), `Home` / `End` 到两端, inverted 反向; `WithSliderKeyboard(false)` 时焦点仍可落在 Slider(焦点环照常)但不响应键盘调值; 键盘调整仍每次按键触发 `OnValuesCommit`(保持现有口径)。
- **marks / dots / included(SL7–SL9)**: `marks` 的 `Value` 必须在 `[min, max]` 内, 越界忽略、按值升序; 点击标签把最近的可用 thumb 移动到该刻度(不新增节点, 受相邻 thumb 间距 / 禁用边界约束); 刻度吸附模式(`WithSliderSnapMarks`)下可选值只有 `{marks, min, max}`, 拖动 / 点击 / 方向键都取最近的对齐值(Home / End 仍到 min / max); `dots` 只负责展示每个有效步进位置; `included=false` 时不画已选区间, marks / dots 也不着激活色, 取值与交互不变。
- **startPoint(SL10)**: 只影响单值模式的高亮轨道与 marks / dots 激活范围的几何起点(默认 `min`, 值域外夹取), 不改变值域 / 取值 / 键盘; 多滑块始终在首尾 thumb 之间高亮, 忽略 `startPoint`; 与 edge 对齐的滑块活动区间互不干扰。
- **数值 Tooltip(SL11)**: 悬停 / 聚焦 / 拖动 thumb 时显示当前值; 松手后光标仍在 thumb 上则保持, 否则收起; `WithSliderTooltipHide()` 完全隐藏; `WithSliderTooltipFormatter` 返回空串表示该 thumb 不显示气泡; `WithSliderTooltipOpen(true)` 所有 thumb 常显各自气泡, `false` 永远不显示(即使拖动 / 悬停); 自动模式多滑块只保留活动 thumb 一个气泡; 垂直默认右侧、水平默认上方, 超出工作区翻转并夹取; 拖整段轨道时不显示。
- **逐 thumb 禁用(SL5)**: 禁用的 thumb 不可拖、不可键盘、不参与点击命中与 hover 环; 作为固定边界: 左侧可用 thumb 上限为它的值, 右侧可用 thumb 下限为它的值(拖动与键盘都夹住, 保持现有排序与最小间距); 点击轨道只在未禁用 thumb 的可活动区间内找最近项, 被禁用边界隔开或全部禁用时点击无效果; 任一 thumb 禁用时 `editable` 自动关闭; 整体禁用解除后各 thumb 自身禁用状态保留。
- **范围整体拖拽(SL12)**: 按下点落在首尾已选区间内部且不是任何 thumb 热区时进入整段平移(否则仍走 thumb 拖动 / 点击跳转); 以按下时快照为基准把拖动位移换算成值偏移, 按 step / marks 吸附后整体平移, 两端夹进 `[min, max]` 保持跨度; 有禁用 thumb 时整段拖拽关闭; 刻度吸附模式(`WithSliderSnapMarks`)下不支持; 松手触发 `OnValuesCommit`; 拖动中不显示数值 Tooltip。
- **动态增减节点(SL13)**: 点击轨道空白在命中值处插入新 thumb(按 step / marks 吸附, 不与已有 thumb 重合; 已有 thumb 下方仍走点击跳转), 新 thumb 立即获焦点并进入可拖状态; 达到 `maxCount` 后点击改为移动最近可用 thumb; 拖动 thumb 沿垂直于轨道的方向移出超过 130 逻辑像素进入删除态, 松手删除该 thumb, 未超过阈值则恢复为正常拖动; `Delete` / `Backspace` 删除当前活动 thumb; 当前数量等于 `minCount` 时删除不生效; 删除后焦点落到前一个 thumb(没有则落到后一个); 与 `WithSliderDraggableTrack` 互斥(同时开启时忽略整段拖拽); 每次增减都把新值数组交给 `OnValuesChange` / `OnValuesCommit`, 索引与 `WithSliderDisabledThumbs` 对齐。
- **焦点(SL15)**: `Focus()` 把焦点给当前活动 thumb(默认第一个可用 thumb), `Blur()` 归还宿主窗口焦点; `OnFocus` / `OnBlur` 只在焦点进入 / 离开 Slider 时各触发一次, 禁用不触发; 参考 Checkbox / DatePicker 的同一接线口径。

### 6.7 落地批次

1. **批次 A(P1 刻度与提示)** — 已落地: SL7 `marks`(含点标签跳值与 marks 吸附模式)、SL8 `dots`、SL9 `included`、SL10 `startPoint`、SL11 数值 Tooltip(复用运行时 Tooltip 视觉与定位, `withTipManual` 手动锚点)、SL6 `WithSliderKeyboard(false)` 开关。
2. **批次 B(P1 逐 handle 禁用)** — 已落地: SL5 禁用边界(拖动 / 键盘 / 点击跳转 / 整体禁用恢复 / 与 editable 联动)。
3. **批次 C(P2 范围高级交互)** — 已落地: SL12 `draggableTrack` 整段拖拽、SL13 `editable` 动态增减节点(`minCount` / `maxCount`、`Delete` / `Backspace`、拖出 130px 阈值、与 draggableTrack 互斥)。
4. **批次 D(P2 焦点补齐)** — 已落地: SL15 `Focus()` / `Blur()` / `OnFocus` / `OnBlur`。
5. 其余按 6.3 不搬。每批落地后: 更新本表状态 → `已落地`, 完成记录进 [CHANGELOG.md](../CHANGELOG.md); 不写日期。

### 6.8 实现前探针验证

- marks / dots 占位: 现有元素只沿轨道方向留 `sliderHalo×2` 余量, 水平滑块的上下、垂直滑块的左右没有标签空间 —— 需要新增刻度留白(扩元素尺寸并在布局里体现), 量宽 12px 文字, 相邻标签重叠时避让 / 省略; 暗色 / 150% DPI 下标签位置与像素对齐。
- dots: 大值域小步进(如 0~100 step 1 = 101 个点)时的抽稀阈值与性能; 激活点颜色与已选区间端点对齐。
- `included=false` / `startPoint`: 透明元素重绘不擦底(见 DESIGN 28), 不画已选区间 / 改起点后旧区间像素不残留; 水平 / 垂直 / inverted 三向的 `startPoint` 几何与 edge 对齐互不影响; 单值 vs 多值分支。
- 数值 Tooltip: 气泡跟随 thumb 中心(水平上方 / 垂直右侧)、拖到工作区边缘翻转与夹取、拖动中每帧更新不抖; 弹层是非激活窗不抢焦点也不吞点击(xcgui 窗口激活与 `WM_MOUSEACTIVATE` 行为同现有浮层); 弹层开着切主题要自己订阅重绘(见 DESIGN 8.58); 多滑块只留活动 thumb 气泡、松手后正确收起并清理过渡条目。
- 逐 thumb 禁用: 边界夹取在拖动 / 键盘 / 点击跳转 / 整段平移下一致; 与 `minStepsBetweenThumbs` 叠加; 全部 thumb 禁用与整体禁用观感 / 行为一致; 组级禁用再启用后各 thumb 状态保留(参考 Checkbox 组级禁用)。
- 整段拖拽: 按下命中优先级(thumb 热区 > 已选区间 > 轨道空白); 偏移换算按 step / marks 吸附后两端夹取、跨度不变; 拖动中与点击跳转不打架; 松手 `OnValuesCommit` 只触发一次; 与 `editable` 互斥。
- 动态增减节点: 点击新增 thumb 的插入位置与索引(禁用标志 / 回调值 / `active` 焦点索引跟着重排); `maxCount` 满后的退化行为; 垂直拖出 130px 阈值的手感(逻辑像素, 不随 DPI 缩放)、松手删除与超过阈值但拖回; `Delete` / `Backspace` 删除与 `minCount` 保护; 删除后旧 thumb 像素无残影、容器 reflow 正常。
- 焦点 / 键盘开关: `keyboard=false` 时仍可 Tab 聚焦并显示焦点环但按键不改值; `Focus()` / `Blur()` 真正移动焦点(参考 Checkbox / DatePicker 的单测与探针); `OnFocus` / `OnBlur` 成对且禁用不触发。
- 纯数值逻辑补单测: marks 吸附取最近值、禁用边界夹取、整段偏移夹取、新增 thumb 插入位置、`minCount` / `maxCount` 判定。
- 分发: 若 SL11 复用运行时 Tooltip 组件, `registry.json` 的 `slider` 闭包要补 `tooltip` 依赖; 逐组件安装 `add slider` 后 `go build ./ui` 通过; demo 表单1 滑动条卡片补刻度 / 提示 / 禁用指定滑块 / 可增减示例卡。

**实测**: 已用 demo 表单1 新卡片(亮 / 暗主题)真实操作验证 —— 刻度 marks + dots: 标签在轨道下方按刻度居中、激活刻度文字提亮、步进点等距且激活点为反色, 点击 `75°C` 标签把滑块跳到 75; 仅刻度吸附: 点击滑块后 → 方向键从 50 连跳两格到 100(标签 `极快`), 中间不落非刻度值; `startPoint=50` 的单值滑块高亮 50→80, `included=false` 只画轨道不填充; 数值气泡: 悬停 / 拖动显示自定义 `30°C` 与默认数值(连续值 55.85), 松手指针离开后收起, 垂直滑块默认显示在右侧, 暗色下气泡随主题反色; 逐滑块禁用: 中间滑块淡化, 点击 60 位置移动的是右侧 80 而非锁定的 50(显示 `20/50/56`), 被禁用边界隔开的段不会被越过; 整段拖拽: 按住 20-70 区间中部右拖 → `35 - 85` 跨度不变且按 step 5 对齐; 动态增减节点: 点击轨道空白新增 45(新滑块带 focus 环与气泡并可直接拖), 向下垂直拖出超过 130px(逻辑像素)松手删除回到 `25/75`; 垂直刻度标签 `高/中/低` 在轨道左侧对齐、数值气泡在右侧; `go test ./...` / `go vet ./...` / `GOARCH=386 go build ./...` 全绿(新增 marks 归一 / 刻度吸附 / 单值起点区间 / 禁用边界 / 可编辑插入 / 整段拖拽门槛与位移夹取 / 气泡目标判定 单测); `registry.json` 的 `slider` 闭包补 `tooltip` 依赖并逐组件 `add slider`、`add --all` 编译通过。仍待验收: 150% DPI 像素对照、超长刻度标签在窄容器下的避让省略、常显气泡(`WithSliderTooltipOpen(true)`)多滑块同屏定位。

### 6.9 验收要点

- 现有能力不回归: 单值 / 范围 / 多滑块、连续 / 步进、edge / center、垂直 / inverted、整体禁用、`minStepsBetweenThumbs`、`largeStep`、点击跳转 / 拖动 / 键盘、`OnChange` / `OnValuesChange` / `OnValuesCommit`、Field 集成、亮 / 暗主题、150% DPI。
- 刻度: `marks` 标签位置正确(水平下方 / 垂直左侧)、激活区间着色、点击标签跳值、越界刻度忽略、吸附模式只能落在 marks / min / max; `dots` 等距与抽稀、`included=false` 不画已选区间且不着激活色; `startPoint` 在水平 / 垂直 / inverted 下起点正确、多滑块忽略。
- 数值 Tooltip: 悬停 / 聚焦 / 拖动显示、松手收起、`open` 常显 / 常隐、formatter 与隐藏、多滑块只显示活动 thumb、垂直默认右侧、边缘翻转与夹取、不抢焦点、切主题重绘。
- 逐 thumb 禁用: 禁用 thumb 不可拖 / 不可键盘 / 无环, 其他 thumb 在边界处被夹住, 被边界隔开的点击不生效, 与 editable 联动关闭, 组级禁用恢复后状态保留。
- 范围交互: `draggableTrack` 整体平移保持跨度、按 step 吸附、两端夹取、与 editable 互斥; `editable` 点击新增 / 上限退化移动 / 垂直拖出删除 / `Delete`·`Backspace` 删除 / `minCount` 与 `maxCount`、新 thumb 聚焦可拖、松手 commit 一次。
- 焦点与开关: `WithSliderKeyboard(false)` 可聚焦不调值; `Focus()` / `Blur()` 真正移动焦点; `OnFocus` / `OnBlur` 成对触发、禁用不触发。
- 回归与分发: 纯装饰元素无原生焦点框(见 DESIGN 210); `registry.json` 的 `slider` 闭包(如新增 Tooltip 依赖)逐组件安装 `add slider` 后 `go build ./ui` 通过, `add --all` 通过; demo 表单1 补示例卡; `go test ./...` / `go vet ./...` 全绿。

