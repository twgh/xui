> 台账索引: [ANTD-AUDIT.md](../ANTD-AUDIT.md)

## 二十二、Descriptions

### 22.1 结论

Ant Design Descriptions 值得汲取的是**只读字段组合的排版语义**: 标题 `title` + 右上额外区 `extra`、`items` 的 `label / children / span`(`span="filled"` 铺满当前行剩余列)、`column` 每行项数(默认 3)与响应式列数断点、`layout` 水平 / 垂直、`bordered` 边框表格(标签格浅底 + 网格 + 圆角)、`colon` 冒号(默认开; 带边框时不画)、`size` 大 / 中 / 小三档留白, 以及每行末项自动补满行尾、跨列超出本行时夹到剩余列。本库没有对应的 shadcn 组件, 也没有既有组件承担详情字段列表(Table 是数据表、Card 是卡片容器), 因此**新建 `descriptions` 组件**。

实现路线: 根是 `LayoutEle`(竖排, 只放标题行与列表体), 标题行 = 标题 `Label`(Weight 1, 空标题也占位把额外区推到最右) + 右侧 `Extra()` 槽位(横向流式容器, 可放编辑按钮等真实控件); 列表体是一块**纯自绘的 `Element`**, 按容器宽度同步量出每项标签 / 内容的折行、跨列与行高, 把总高度写回布局项并通知最近的可滚动框架(或窗口)重排。正文用自绘文字(按词折行, 不依赖 Label 的原生折行), 因此标签与内容都是 `string` 纯文本; 任意 ReactNode 插槽、样式钩子 / Semantic DOM、响应式 `span` 对象与旧 JSX 写法不搬(见 22.3)。视觉不搬 antd 的 `#1677ff` 系与 24px 单元格横距、`fontWeightStrong 600` 标题, 颜色 / 间距按 shadcn 令牌口径重做(`Foreground / MutedForeground / Muted / Border / RadiusLg`)。

### 22.2 特性汲取表

| 编号 | 特性 | antd 语义 | 本库处理 | 优先级 | 状态 |
|---|---|---|---|---|---|
| DESC1 | 标题与额外区 `title` / `extra` | 顶部一行: 标题(16 / 粗体 / 超宽省略)、右上额外操作区(`margin-inline-start: auto`), 标题下间距 20 | 已落地: `WithDescriptionsTitle` / `SetTitle` / `Title`; `Extra()` 返回右侧槽位(横向流式、按内容自撑), 可放任意控件(如编辑钮); 标题 `Label` 16(小号 14)常规字重、Weight 1 占左列把额外区推到最右; 标题行与列表间距 16 / 12 / 12; 标题空且额外区未用时整行隐藏并清掉外边距(不占位) | P0 | 已落地 |
| DESC2 | 条目模型 `items` | `items: [{ key, label, children, span }]`, 旧 `Descriptions.Item` 子节点写法已不推荐; `label / children` 可为任意 ReactNode | 已落地(纯文本模型): `DescriptionsItem{Key, Label, Content, Span}` + `WithDescriptionsItems` / `SetItems` / `AddItem` / `SetItem` / `RemoveItem` / `Items`; `Label / Content` 为字符串(可含 `\n`), 按列宽自动折行; 用索引操作条目, `Key` 仅作调用方标识; 任意 ReactNode 标签 / 内容不搬(见 DESC10) | P0 | 已落地 |
| DESC3 | `column` 每行项数与响应式 | 数字默认 3; 也可传断点对象 `{ xs, sm, md, lg, xl, xxl, xxxl }` 按屏幕断点级联(默认 map: xs 1 / sm 2 / md 3 / lg 3 / xl 3 / xxl 3 / xxxl 4) | 已落地: `WithDescriptionsColumn(n)` / `SetColumn` / `Column`(默认 3, <1 按 1); 响应式改为 `WithDescriptionsResponsive(DescriptionsBreakpoint{MinWidth, Column}...)` / `SetResponsive`(按**容器宽度**取命中的最大 `MinWidth`, 都不命中回落基础列数); 不采用 antd 的默认屏幕断点映射(桌面列表常嵌在窄卡片里, 默认恒 3 列更可预期, 显式断点才切换) | P0 | 已落地 |
| DESC4 | 跨列 `span` 与 `filled` | 默认 1; 数字占 N 个项宽; 行内总和超出 `column` 时该项只占剩余列并结束本行(开发期告警); `span="filled"` 铺满当前行剩余列并换行; 每行最后一项自动补满行尾 | 已落地: `DescriptionsItem.Span`: 0 / 1 = 单列, >1 = 跨列, `DescriptionsSpanFilled`(任意负数)= 铺满当前行剩余列并结束本行; 行分配与 antd `getCalcRows` 同口径(超出夹到剩余列, 不告警不报错; 每行末项自动补满); 响应式 span 对象不搬 | P0 | 已落地 |
| DESC5 | `layout` 水平 / 垂直 | `horizontal`(默认): 标签与内容同一行; `vertical`: 每行先标签行再内容行, 同列对齐 | 已落地: `WithDescriptionsLayout(DescriptionsHorizontal / DescriptionsVertical)` / `SetLayout` / `Layout`; 水平无边框: 标签列宽按文字量测(自然宽不超单元格 60%, 超出折行), 内容占剩余宽; 垂直无边框: 标签在上、内容在下, 同列内容对齐到本行最高标签之后(标签与内容间距 4) | P0 | 已落地 |
| DESC6 | 带边框 `bordered` | 表格外观: 外框圆角、行 / 列分隔线、标签格浅底、单元格内边距(默认 16×24 / medium 12×24 / small 8×16); 水平带边框每项 = 标签格 + 内容格(内容跨 `2*span-1` 子列); 垂直带边框标签格在上、内容格在下 | 已落地: `WithDescriptionsBordered(...)` / `SetBordered` / `Bordered`; 自绘网格: 外框 1px `Border` + `RadiusLg` 圆角; 标签格 `Muted` 底(只有贴外缘的角随表格圆角); 单元格内边距 12×16 / 8×16 / 6×12(大 / 中 / 小); 水平: 2N 个等宽子列, 标签格 1 子列、内容格 `2*span-1` 子列(列宽确定, 不搬 antd 的 auto table layout); 垂直: 每行先标签行后内容行, 同行标签 / 内容各自垂直居中, 跨列按 N 列等分 | P0 | 已落地 |
| DESC7 | 冒号 `colon` | 默认 `true`; 标签后显示 `:`(左 2 / 右 8); `bordered` 时隐藏; `colon={false}` 关闭 | 已落地: `WithDescriptionsColon(bool)` / `SetColon` / `Colon`(默认 true); 只在无边框形态画(水平与垂直都按 antd 的 label 渲染逻辑带冒号), 带边框形态永不画; 冒号与标签同色(`MutedForeground`); 无冒号时标签与内容保留 10px 间距 | P0 | 已落地 |
| DESC8 | 尺寸档 `size` | `large`(默认)/ `medium` / `small`, 差异在单元格内边距与项间距; 旧 `default` 别名已废弃 | 已落地: `DescriptionsSizeLarge / Medium / Small` + `WithDescriptionsSize` / `SetSize` / `Size`; 正文始终 14 / 行高 20; small 标题缩为 14 / 20; 留白: 带边框单元格 12×16 / 8×16 / 6×12, 无边框行距 16 / 12 / 8、列距 16 / 16 / 12、标题下间距 16 / 12 / 12; 不提供 `default` 别名 | P1 | 已落地 |
| DESC9 | 运行时更新 | React 侧改 `items` / `bordered` / `layout` / `column` / `size` / `colon` 即重渲染 | 已落地: `SetItems / AddItem / SetItem / RemoveItem` 与 `SetBordered / SetLayout / SetColumn / SetSize / SetColon / SetResponsive / SetTitle / Refresh` 全部同步重算布局并逐级重排祖先; 额外区用 `Extra()` 取槽位后往里加控件(显示时自动带出标题行) | P1 | 已落地 |
| DESC10 | 任意 ReactNode 标签 / 内容 | `label` / `children` 可放徽标、开关、链接、按钮等任意节点 | 不做: `Label / Content` 固定为纯文本(按宽度折行), 需要状态徽标 / 按钮 / 链接等富内容时用 `Card` / `Item` 组合或在 `Extra()` 槽位放操作; 避免网格里混排控件高度异步测量 | P1 | 不做 |
| DESC11 | 样式钩子与语义结构 | `classNames` / `styles`(root / header / title / extra / label / content, 支持对象或函数)、已废弃的 `labelStyle` / `contentStyle`、`prefixCls` / `rootClassName`、Semantic DOM、DOM 属性 | 不做: 外观走主题令牌与固定几何, 无组件级样式钩子; 部件语义通过 Go 类型与访问器表达(`Title/SetTitle`、`Extra()`、`Items/SetItems`) | P2 | 不做 |
| DESC12 | React / JSX 写法与旧别名 | `<Descriptions.Item>` 子节点写法、`column` / `span` 的响应式对象、`size="default"`、`onItemClick` 等 DOM 事件属性 | 不做: 只用 `items` 切片 + 索引操作(不提供 JSX 子节点); 响应式只做列数断点(见 DESC3), span 只收数字 / 负数 filled; `size` 只认 Large / Medium / Small 三档; 无 DOM 事件 | P2 | 不做 |

### 22.3 不搬

- **antd 视觉与 token**: 标题 600 字重、`extra` 的 `colorText` / label 的 `colorTextTertiary`、`colorFillAlter` 标签底、`colorSplit` 分隔线、边框圆角 8、单元格横距 24、56/38 之类的尺寸档 —— 全部换成 shadcn 令牌与口径: 标题 `Foreground` 16(小号 14)常规字重、标签 `MutedForeground`、内容 `Foreground`、标签格底 `Muted`、网格 / 外框 `Border`、圆角 `RadiusLg`、单元格横距 16 / 12。
- **任意 ReactNode 标签 / 内容**: 值域固定为 `string`(支持 `\n` 与按列宽折行), 网格里每个格子都是同步量测的自绘文字; 徽标 / 按钮 / 链接等富内容请用 `Card` / `Item` 组合, 或把操作放到 `Extra()` 槽位。
- **`column` / `span` 的响应式对象**: 不按屏幕断点自动改列数; 需要窄容器换行时显式传 `WithDescriptionsResponsive(MinWidth, Column)` 断点(组件按自身宽度判定, 可放进任意窄卡片); `span` 只支持整数与负数 "铺满剩余列"。
- **antd 的 auto table layout**: 带边框形态的列宽是确定的等分网格(每项按 span 占子列), 不按内容长度做浏览器式自动列宽; 标签较长时按格内宽度折行, 避免同列间距随内容跳动。
- **冒号在带边框形态的显示**: 与 antd 一致, `bordered` 时标签格不画冒号; `WithDescriptionsColon(false)` 只在无边框的水平 / 垂直形态生效。
- **样式钩子与 Semantic DOM**: `classNames / styles / labelStyle / contentStyle / prefixCls / rootClassName` 与 `data-*` 属性是 React / CSS 概念, 不开放组件级样式钩子; 需要改几何用尺寸档 / 列数 / 断点 / 容器宽度。
- **JSX 子节点写法与旧别名**: 只保留 `DescriptionsItem` 切片与索引操作(`AddItem / SetItem / RemoveItem`), 不提供 `<Descriptions.Item>` 式子节点; `size="default"` 改用 `DescriptionsSizeLarge`; 不做 `onItemClick` 等 DOM 事件。
- **垂直无边框的冒号**: 按 antd 的标签渲染路径保留冒号(默认开), 要隐藏用 `WithDescriptionsColon(false)`; 带边框形态(水平 / 垂直)始终不画。

### 22.4 shadcn 映射

shadcn 没有 descriptions 组件。字段列表按本库既有的 `Card` + 表单文字口径组合(antd 只借排版与字段语义):

```
 ┌──────────────────────────────────────────────────────────────┐
 │ User Info                                        [编辑]        │  标题 Label 16(Weight 1) + Extra() 槽位(真实控件, 靠右)
 │                                                              │  标题行下间距 16 / 12 / 12
 │ UserName:  Zhou Maomao   Telephone: 1810000000   Live: …      │  无边框水平: N 列等分; 标签 muted + 冒号, 内容 foreground
 │ Remark:    empty         Address(span 2): No. 18, Wantang …   │  末项自动补满行尾; 长内容按列宽折行, 行高取最高项
 │                                                              │
 │ ┌─────────────┬──────────────┬─────────────┬───────────────┐ │  带边框水平: 2N 子列(标签 1 + 内容 2×span−1)
 │ │ Product     │ Cloud DB     │ Billing     │ Prepaid       │ │  标签格 bg-muted, 外框 Border + RadiusLg
 │ ├─────────────┼──────────────┼─────────────┼───────────────┤ │  垂直带边框: 每行先标签行再内容行
 │ │ Config Info │ Data disk type: MongoDB…  (span 3)         │ │  单元格 padding 12×16(中 8×16 / 小 6×12)
 │ └─────────────┴──────────────┴─────────────┴───────────────┘ │
 └──────────────────────────────────────────────────────────────┘
无边框垂直: 标签行在上、内容行在下(内容对齐到本行最高标签之后, 间距 4)
```

| 部位 | 规格 |
|---|---|
| 标题行 | 根 `LayoutEle` 第 1 个子项; 横向流式、垂直居中、间距 12; 标题 `Label` Width Weight 1 / Height Fixed(24; 小号 20), 字号 16(小号 14) 常规字重; 额外槽 `LayoutItem` Auto 宽高(横向流式, 子控件按自身尺寸); 标题为空且额外槽未显示时整行隐藏并清掉下外边距(隐藏项不占位, 见 DESIGN 第八节 256); 显示时重新写回布局项宽高声明 |
| 列表体 | 根第 2 个子项, 纯自绘 `Element`: 宽 Fill、高 Fixed(由自身按宽度量出); 宽度变化 / 主题变化 / 数据或选项变化时排队重算; 高度变化才写回 `SetHeight` + `LayoutItem_SetHeight(Fixed)` 并通知最近的 `LayoutFrame` 或窗口重排; 不参与焦点 / Tab, `EnableMouseThrough(true)` 让点击穿透到父容器 |
| 文字 | 正文统一 14 / 行高 20; 标签 `MutedForeground`, 内容 `Foreground`; 折行按词(空格分段 / 显式 `\n` 分段 / 超长词按字符硬切), 空串不占行; 垂直居中绘制在每一行 20 高的矩形里 |
| 无边框水平 | N 列等分(整数除法, 余数不超过 N−1); 单元格宽 = 跨列宽 − 行内右间距(本行末项不留); 行内右间距 / 行间距按尺寸 16 / 12 / 8; 标签列宽 = 文字自然宽 + 间距(冒号 2+`:`+8 或 10), 上限为单元格 60%, 超出折行; 内容占剩余列宽并折行; 行高 = 本行最高项; 末行不留下间距 |
| 无边框垂直 | 同行先排标签行再排内容行; 标签行高 = 本行最高标签, 内容行高 = 本行最高内容, 两者间距 4(任一侧为空则为 0); 行块之间间距同尺寸档; 每项标签与内容都按单元格宽折行(标签折行时预留冒号位) |
| 带边框水平 | 2N 个子列等宽平分(整数除法); 每项 = 标签格(1 子列)+ 内容格(`2*span-1` 子列); 行高 = 本行最高文字块 + 2×padV; 标签 / 内容各自在格内水平左对齐、垂直居中(padH / padV 内); 标签格填 `Muted`, 只在表格外缘的角按 `RadiusLg` 收圆角; 内部分隔线画在标签格右缘与内容格右缘(最右不画), 行间线画在每行底边(末行不画), 最后描 `RadiusLg` 外框 |
| 带边框垂直 | N 列等分(按 span 跨列); 每行块 = 标签行(最高标签 + 2×padV) + 内容行(最高内容 + 2×padV); 标签格填 `Muted`, 第一行最左 / 最右标签格分别收上左 / 上右圆角; 标签行与内容行之间一条横线, 行块之间一条横线, 项与项之间一条竖线, 最后描外框 |
| 冒号 | 只在无边框形态绘制; 画在标签文本最后一行末尾右侧 2px 处, 宽度取 `:` 的实测宽; 右间距 8 在折行宽度里已预留; 带边框形态不画 |
| 焦点 / 交互 | 列表体与标题行是展示容器: 不参与 Tab 链、不画焦点框、鼠标穿透; 只有 `Extra()` 里的真实控件(按钮 / 链接)保留自己的焦点与键盘语义 |

### 22.5 建议 API

```go
// 新增: descriptions.go
type DescriptionsSize int
const (
    DescriptionsSizeLarge DescriptionsSize = iota // 默认
    DescriptionsSizeMedium
    DescriptionsSizeSmall
)

type DescriptionsLayout int
const (
    DescriptionsHorizontal DescriptionsLayout = iota // 默认
    DescriptionsVertical
)

const DescriptionsSpanFilled = -1 // Span 取负值 = 铺满当前行剩余列并换行

type DescriptionsItem struct {
    Key     string // 可选标识
    Label   string
    Content string
    Span    int // 0/1 单列, >1 跨列, 负数 = 铺满剩余列
}

type DescriptionsBreakpoint struct {
    MinWidth int32 // 容器宽度 >= MinWidth 时生效
    Column   int
}

type DescriptionsOption func(*Descriptions)
WithDescriptionsTitle(string)          DescriptionsOption
WithDescriptionsBordered(...bool)      DescriptionsOption // 无参 = true
WithDescriptionsColumn(int)            DescriptionsOption
WithDescriptionsLayout(DescriptionsLayout) DescriptionsOption
WithDescriptionsSize(DescriptionsSize) DescriptionsOption
WithDescriptionsColon(bool)            DescriptionsOption
WithDescriptionsItems(...DescriptionsItem) DescriptionsOption
WithDescriptionsResponsive(...DescriptionsBreakpoint) DescriptionsOption

func NewDescriptions(x, y, cx, cy int32, hParent int, opts ...DescriptionsOption) *Descriptions

func (d *Descriptions) Extra() *widget.LayoutEle // 标题行右侧额外槽(首次调用即显示)

func (d *Descriptions) Title() string
func (d *Descriptions) SetTitle(string) *Descriptions
func (d *Descriptions) Items() []DescriptionsItem
func (d *Descriptions) SetItems(...DescriptionsItem) *Descriptions
func (d *Descriptions) AddItem(DescriptionsItem) *Descriptions
func (d *Descriptions) SetItem(index int, item DescriptionsItem) *Descriptions
func (d *Descriptions) RemoveItem(index int) *Descriptions
func (d *Descriptions) Bordered() bool
func (d *Descriptions) SetBordered(bool) *Descriptions
func (d *Descriptions) Column() int
func (d *Descriptions) SetColumn(int) *Descriptions
func (d *Descriptions) Layout() DescriptionsLayout
func (d *Descriptions) SetLayout(DescriptionsLayout) *Descriptions
func (d *Descriptions) Size() DescriptionsSize
func (d *Descriptions) SetSize(DescriptionsSize) *Descriptions
func (d *Descriptions) Colon() bool
func (d *Descriptions) SetColon(bool) *Descriptions
func (d *Descriptions) Responsive() []DescriptionsBreakpoint
func (d *Descriptions) SetResponsive(...DescriptionsBreakpoint) *Descriptions
func (d *Descriptions) Refresh() *Descriptions
```

### 22.6 交互与键盘

- **无交互展示组件**: 列表体不接收焦点 / 键盘 / 鼠标点击(点击穿透到父容器), 不参与 Tab 遍历; `Extra()` 槽位里的按钮 / 链接仍是普通控件, 自带焦点与键盘语义。`Set*` 系列不触发任何回调(本组件没有回调)。
- **高度自撑与重排**: 列表体在宽度变化(`Size` 事件)或绘制时发现宽度与已量测宽度不同时排队重算; 仅在总高度变化时写回元素高度与布局项 Fixed 高度并重排最近的 `LayoutFrame` / 窗口(与 AspectRatio / Timeline 同口径, 不沿父链逐级 `AdjustLayout`, 避免量算趟里的宽度自激); 宽度变了但高度没变只重绘。
- **折行**: 显式 `\n` 分段, 段内按空格贪心装行, 单个词超宽按字符硬切; 文字块高度 = 行数 × 20; 同一行各项独立折行, 行高取最高项; 带边框水平 / 垂直的行高也取本行最高单元格。
- **跨列与换行**: 行分配先按 `column` 累加 span: 放不下时把当前项夹到剩余列并结束本行; `Span` 负数(`DescriptionsSpanFilled`)直接占满剩余列并结束本行; 末尾不足一行的末项自动补满剩余列; 超出整行的 span 夹成整行。
- **空态**: 无条目时列表体高度为 0; 移除全部条目 / 标题清空后, 祖先链自动收缩(总高度变化触发重排与整窗重绘)。
- **响应式列数**: 按容器宽度取所有满足 `MinWidth <= width` 的断点中 `MinWidth` 最大者的 `Column`(非法 `Column < 1` 忽略), 都不命中用基础 `column`; 列数变化会改变行分配, 与条目 / 选项变化走同一条失效重算路径。
- **主题**: 所有颜色在 `Paint` 里从 `xui.Current()` 实时取; 正文折行宽度依赖字体度量, 主题变化时通过 `OnThemeChangeFor` 让布局失效并重算(字体 / 字号变了高度也跟着变); 不再组件里缓存颜色。
- **标题行显隐**: 隐藏时清掉标题行外边距并把标题 `Label` 与标题行都 `Show(false)`(xcgui 隐藏项会保留布局项声明, 重新显示时逐个写回宽高与 Weight, 见 DESIGN 第八节 197/256); `SetTitle` / `Extra()` 改变显隐后立即重排根容器并通知祖先。

### 22.7 落地批次

1. **批次 A(核心)**: 条目模型 / 列数 / 跨列与 `filled` / 行分配 / 水平·垂直 / 冒号 / 尺寸档 / 纯文本折行(无边框). → 已完成
2. **批次 B(带边框与标题行)**: 带边框水平 + 带边框垂直的网格绘制(标签底 / 分隔线 / 圆角外框)、标题 + `Extra()` 槽位与显隐重排. → 已完成
3. **批次 C(运行时与响应式)**: 全部 `Set*` 运行时方法、按容器宽度的列数断点、主题变化重量、demo 基础2 对照卡与暗色验收. → 已完成
4. **不搬**: DESC10 / DESC11 / DESC12 与 22.3 其余项。

### 22.8 实现前探针验证

- 行分配(对照 antd 测试用例): 5 项 3 列 → `[1,1,1]` + `[1,2]`(末项补满); `span=2 + span=2` → 第 2 项夹到 1 并换行; `filled` 在行首 / 行中 / 整行 → 分别占 3 / 剩余列 / 3; `column <= 0` 按 1 列; `column=5` 下 `[1,1,3]` 与 `[2,2]` 等分块与 antd 测试一致。
- 列数断点: `{0:1, 600:2, 1000:4}` 在 0 / 599 / 600 / 999 / 1000 / 1600 宽度下解析为 1 / 1 / 2 / 2 / 4 / 4; 非法 `Column=0` 忽略; 无断点回落基础列数; 未命中任何断点也回落基础列数。
- 视觉(探针 / demo 亮暗 + 缩放): 亮色下外框 / 网格线 / 标签 `Muted` 底清晰, 暗色下边框与标签底分层可辨; 圆角外框与标签底角一致; 带边框水平 Config Info 6 行内容折行且标签垂直居中; 带边框垂直 small 因窗口变窄把 `Automatic Renewal` 与地址标签折成两行, 行高同步长高。
- 动态: demo 基础2「动态更新」卡依次点切换边框 / 布局 / 列数 / 改文案 → 每次祖先页面跟着收缩 / 长高, 无残影; 响应式卡在窗口宽约 936 时从 3 列切到 2 列(断点 ≥900 未命中), 最大化后恢复 3 列。
- 验收: 新增单测 `TestDescriptionsRowsBasic / RowsSpanOverflowClamp / RowsFilled / RowsFilledAtRowStart / RowsEmptyAndColumn / ResolvedColumn / OptionsAndAccessors / Metrics`; `go test ./...` / `go vet ./...` / `go build ./...` 全绿; 逐组件单独安装 `descriptions` 后 `go build ./ui` 通过。

### 22.9 验收要点

- DESC1–DESC9 全部落地项按 22.8 核验通过; DESC10–DESC12 不搬项没有偷偷以别名字段存在。
- 行分配与 antd `getCalcRows` 一致: 跨列超出夹到剩余列、`filled` 铺满并换行、末项补满行尾、单行与空条目不产生多余高度; 所有列宽整数边界之和等于容器宽度(不溢出)。
- 带边框形态的圆角 / 标签底 / 网格线与文字层次正确, 水平与垂直各自的行高、列宽、跨列行为一致; 冒号只在无边框形态出现; 三种尺寸档留白单调递减。
- 标题 / 额外区显隐不残留外边距或占位, 额外区控件可点击且 `SetTitle` 会触发祖先重排; 列表体不进入 Tab 链、不拦截点击。
- 运行时 `Set*` 与容器宽度变化(缩放 / 换列 / 折行)都能重算并通知祖先, 不闪烁、不留旧高度像素; 主题切换后颜色与折行高度同步。
- `registry.json` 新增 `descriptions`(`files: ["descriptions.go"]`, `deps: ["label"]`), 逐组件单独安装 + `go build ./ui` 通过; demo 基础2 补 antd Descriptions 对照示例(基本 / 带边框 / 垂直 / 垂直带边框 small / 响应式 / 动态修改); `go test ./...` / `go vet ./...` / `go build ./...` 全绿。
