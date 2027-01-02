> 台账索引: [ANTD-AUDIT.md](../ANTD-AUDIT.md)

## 二十一、Card

### 21.1 结论

antd Card 值得汲取的是**卡片容器上的交互语义**: 底部等宽操作组 `actions`、加载占位 `loading`、悬停浮起 `hoverable`、形态变体 `variant`(`outlined / borderless`)与嵌套内部卡 `type="inner"`、`Card.Meta`(头像 + 标题 + 描述)与 `Card.Grid`(网格内嵌卡片, 悬停高亮), 以及标题 / 右上角操作区 / 封面 / 内容 / 页脚的组合结构; 尺寸 `medium / small`、标题与说明、页脚已有。页签卡片(`tabList` / `activeTabKey` / `onTabChange`)、标签栏附加内容与 `cover` 的任意节点布局由现有 `card` + `tabs` 组合承担, 不内建页签头; `classNames / styles`、Semantic DOM 与 React / DOM 属性不搬。视觉全部不搬(antd 的 `#1677ff` 主色、24 内边距、56 / 38 卡头高、阴影层数、Grid 24 内距与 `33.33%` 浮点宽度), 几何沿用 shadcn `card.tsx` 的 `rounded-xl` / `ring-1 ring-foreground/10` / `--card-spacing` 16(12) 口径。结论: **不新增组件**, 就地补在 `card.go`(新增 `CardMeta` / `CardGrid` / `CardGridCell` / `CardActionBar`, 闭包另带 `textopt.go` 与依赖 `skeleton`)。

### 21.2 特性汲取表

| 编号 | 特性 | antd 语义 | 本库处理 | 优先级 | 状态 |
|---|---|---|---|---|---|
| CARD1 | 组合结构(title / extra / cover / body / footer) | `title` 卡片标题、`extra` 右上角操作区、`cover` 封面、`children` 内容、`Card.Meta` 灵活内容; 卡头 `title` 与 `extra` 左右分布 | 已落地: `NewCardHeader` + `TitleStack`(标题 / 说明按 gap 竖排) + `ActionStack`(贴右上、跨两行、窄卡 <300 时换到标题下方); `ContentStack` 内容区、`Card.Footer` 页脚(`border-t + bg-muted/50`)、`Card.Image` / `Card.ImageData` 通栏封面槽与 `FullBleed` 通栏块; 任意节点插槽不搬(见 21.3) | P0 | 已落地 |
| CARD2 | 底部操作组 `actions` | 卡片底部操作组, `Array<ReactNode>`; 上边框、每项等宽居中、项间 1px 竖分隔线, 悬停变主色 | 已落地(新增): `Card.Actions(actions ...CardAction) *CardActionBar` 作为卡片直接子项贴底(等宽分格、上边框 `Border`、项间竖线、悬停 `Accent` 底 + 文字图标 `MutedForeground→Foreground` 过渡); `CardAction{Icon, Text, OnClick, Disabled}` + 运行时 `Add / SetActions / SetText / SetIcon / SetDisabled / Disabled / OnAction`; 操作项整块自绘鼠标命中区(不进 Tab 链, 同 antd 的不可聚焦 span), 需要键盘可达的操作放 `CardFooter` + `Button`; 项高 44, 内容图标 16(可省) + 文本 14 | P0 | 已落地 |
| CARD3 | 尺寸 `size` | `medium`(默认, 内边距 24 / 卡头 56) / `small`(内边距 12 / 卡头 38); 旧 `default` 别名已废弃 | 已落地(按 shadcn 几何): `WithCardSize(CardSizeDefault 16 / CardSizeSm 12)` + `Card.Size()` / `TitleSize()`(16 / 14) + `WithCardSpacing(px)` / `SetSpacing(px)` 任意 `--card-spacing` 同步内容区与页脚; 卡头高度不固定(内容自撑), 不搬 antd 24 内边距与 56 / 38 卡头 | P0 | 已落地 |
| CARD4 | 形态变体 `variant`(旧 `bordered`) | `outlined`(默认, 有边框) / `borderless`(无边框, 在灰底上使用); `bordered` 5.24 起废弃改为 `variant` | 已落地(新增): `CardVariant`(Outlined 默认 / Borderless / Inner) + `WithCardVariant` / `SetVariant` / `Variant`; `outlined` = `Card` 底 + `ring-1 foreground/10`; `borderless` 去掉描边保留卡片底色; 不提供旧 `bordered` bool 别名 | P0 | 已落地 |
| CARD5 | 内部卡片 `type="inner"` | 嵌套在普通卡片内部展示多层级信息: 卡头浅底、灰色边框, 与父卡片区分层级 | 已落地(新增): 合并为 `CardVariantInner`(`WithCardVariant(CardVariantInner)` / `SetVariant`): 底色 = `Card` 与 `Muted` 各半的实色(≈ `bg-muted/50`, 避免半透明重复合成), 描边与圆角同 outlined, 内容区 / 页脚 / 分格排版与普通卡一致; antd 的 `inner` 与 `bordered` 两个正交开关收敛为单一 `variant` 三档 | P1 | 已落地 |
| CARD6 | 悬停浮起 `hoverable` | 鼠标移过时卡片浮起(叠加三层阴影, 边框透明化) | 已落地(新增): `WithCardHoverable()` / `SetHoverable(bool)` / `Hoverable()`; 悬停时描边 `foreground/10 → foreground/20` + 底部 3px 内阴影带(黑 7%, 随 `xui.Hover` 过渡淡入), 不改变布局与子项; 因元素绘制裁剪在自身矩形内, 无法像 CSS 那样向外投影, 用内描边加深 + 底部内阴影近似(见 21.3); 窗口级 `MouseMove` 跟踪, 子元素与滚动容器内也稳定 | P0 | 已落地 |
| CARD7 | 加载占位 `loading` | 内容加载中: 卡片主体换成 Skeleton(标题 + 段落四行脉冲), 头部 / 封面 / 操作组照常显示 | 已落地(新增): `WithCardLoading()` / `SetLoading(bool)` / `Loading()`; 加载态隐藏卡片内容子项(内容区 / 页脚 / 通栏块 / 图片), 显示内置骨架块(标题条 40% 宽 + 三行 12 高占位, 末行 60% 宽, 跟着卡片宽度重算; 脉冲走 `Skeleton` 的 `xui.Pulse`, 退出加载即停表); 操作组不隐藏(同 antd actions 在加载态仍渲染); 隐藏子项的布局声明逐个保存并在恢复时写回(防 `Show(false)` 清成 `Layout_Size_Disable`); 构造后继续添加的子项在下一帧自动隐藏 | P0 | 已落地 |
| CARD8 | `Card.Meta` 头像 + 标题 + 描述 | `avatar` 头像 / 图标、`title` 标题、`description` 描述三栏(头像左、标题与描述右) | 已落地(新增): `NewCardMeta(x, y, cx, hParent, title, description) *CardMeta` + `AvatarSlot()`(按需启用左侧槽位, 宽度自撑, 激活后与文本列间距 12) + `TitleLabel()` / `DescriptionLabel()` + `SetTitle` / `SetDescription` / `Title` / `Description`; 标题 16 前景色、描述 14 弱化色, 文本列 Weight 1 并在尺寸变化时把子标签锁成实测宽(防 DESIGN 8.101 塌成 0 宽); 任意 avatar 节点由调用方建在 `AvatarSlot()` 里(常用 `Avatar` / 图标) | P1 | 已落地 |
| CARD9 | `Card.Grid` 网格内嵌卡片 | 卡片内容区按网格排布的格子(默认 33.33% 宽 = 三列, 每格内边距 24), 悬停浮起; 有 Grid 时卡片内容区不留内边距 | 已落地(新增): `Card.Grid() *CardGrid`(卡片直接子项通栏容器, 横向自动换行, `SetCols(n)` / `Cols()` 默认 3 列) + `CardGrid.Cell(hoverable ...bool) *CardGridCell`(每格等宽 = 容器宽 / 列数整数除, 宽度变化重新分列并逐级重排); 格子内边距 = 卡片 spacing(default 16 / sm 12, 随 `SetSpacing` 同步), 内部竖排可放任意控件; 格子悬停高亮: `Accent` 底淡入(内缩 2、`RadiusLg`), `hoverable=false` 关闭; 悬停跟踪用窗口级 `MouseMove` | P1 | 已落地 |
| CARD10 | 页签卡片 `tabList` / `activeTabKey` / `defaultActiveTabKey` / `onTabChange` / `tabProps` / `tabBarExtraContent` | 卡片头部下方内建 Tabs: 标题列表、受控 / 默认激活 key、切换回调、标签栏附加内容、透传 Tabs 属性 | 组合承担(不内建): 页签栏直接用现有 `Tabs` 放进卡片: 卡片头样式用通栏头行(高 44、左右内距 = 卡片 spacing、底边 1px `Border`)+ `TabsLine` + `WithTabsFitContent()`(标签按内容宽排列、簇贴左、间距 24, 指示条 = 文字宽, 不再被等分拉长)+ 右侧额外操作(如 `ButtonLink` 「更多」), 内容面板 `BindPanel` 放下方内容区; 也可用 `TabsDefault` 胶囊放进内容区; 不设内建 `tabList` / `activeTabKey` 开关(本库卡头是 `ContentStack` 里的组合, 与 antd 内建 head 结构不同, 内建会冲突); `tabBarExtraContent` 由头行的右侧槽承担(同 Tabs 台账 TAB8); antd 的蓝色下划线 / 卡片式页签外观不搬, 指示条按 shadcn `foreground` | P1 | 组合承担 |
| CARD11 | 样式钩子与语义结构 | `classNames` / `styles`(root / header / title / extra / cover / body / actions, 支持对象或函数)、Semantic DOM、`prefixCls`、`rootClassName`、废弃的 `headStyle` / `bodyStyle` | 不做: 外观走主题令牌与固定结构, 无组件级样式钩子; 部件语义通过 Go 类型与容器访问器表达(`TitleStack` / `ActionStack` / `ContentStack` / `Footer` / `FullBleed` / `AvatarSlot` 等) | P2 | 不做 |
| CARD12 | React / DOM 写法与旧别名 | `size="default"` 旧别名(→ `medium`)、`bordered` 旧 bool、`type="inner"` 独立开关、`tabList[].tab` 旧字段、`onTabChange(key)` 事件对象、`id` / `style` / `className` | 不做: `size` 只收 `CardSizeDefault / CardSizeSm`; `bordered` 用 `WithCardVariant` 表达; `inner` 合并进 `CardVariantInner`; 无事件对象与 DOM 属性; 页签切换用 `Tabs.OnChange` / `OnValueChange` | P2 | 不做 |

### 21.3 不搬

- **antd 视觉与 token**: `#1677ff` 主色、24px 内容内边距、卡头高 56 / 38、标题 16 / 14 的字重 600、`box-shadow: 0 1px 2px -2px ...` 三层投影、actions 高 48、Grid 24 内距与 `width: 33.33%` 浮点、`inner` 卡头 `#fafafa` 底色 —— 全部换成 shadcn `card.tsx` 的 `rounded-xl` / `ring-1 ring-foreground/10` / `text-base` / `text-sm` + 主题令牌与 `--card-spacing` 16 / 12。
- **外扩阴影**: xcgui 的元素绘制与父级裁剪都把内容限制在元素矩形内(见 DESIGN-PITFALLS 255), 无法像 CSS `box-shadow` 那样把投影画到卡片外面。`hoverable` 改为"描边加深 + 底部 3px 内阴影带"近似"浮起"; Grid 格子的悬停也用底色高亮(`Accent`)代替外投影。
- **任意 ReactNode 插槽**: `title` / `extra` / `cover` / `actions` / `Card.Meta.avatar` / `Card.Grid` 的 children 在 Go 侧都是"调用方把现有控件建在对应容器句柄里", 不是把节点数组塞进配置项; `actions` 项固定为 `Icon + Text + OnClick + Disabled` 模型(图标走 lucide path/SVG, 同全库图标口径), 要放按钮 / 开关等复杂节点请用 `CardFooter` 组合。
- **`Card.Meta` 的固定头像尺寸**: 不内置头像几何, `AvatarSlot()` 只提供左侧自撑槽位(空时不占位), 调用方自己建 `Avatar` / 圆图标并决定 24 / 32 / 40; 标题与描述只接受字符串(要富文本 / 多控件就自己组合在内容区)。
- **内建页签头 `tabList`**: 不把 Tabs 塞进 Card 头部 —— 本库卡头(`CardHeader`)是内容区里的组合而非 antd 内建 head, 两者并存会冲突; 页签卡片 = `Card` + `Tabs` 组合(CARD10), 保留 Tabs 自己的 default / line 外观与键盘, 不搬 antd Card 的 `tabProps` 透传与 `tabList[].tab` 旧字段。
- **`classNames` / `styles` / Semantic DOM / `prefixCls` / `headStyle` / `bodyStyle` / DOM 属性**: CSS / React 概念, 不开放组件级样式钩子; 需要改几何用 `WithCardSpacing` / `SetSpacing` 与嵌套布局。
- **旧别名与正交开关**: `bordered`(用 `variant`)、`type="inner"`(并入 `CardVariantInner`)、`size="default"`(只认 `CardSizeDefault`)、`tabList[].tab`(只认 `TabsItem.Text`)。
- **actions 的键盘可达性**: antd 的 actions 操作项是不可聚焦的 span; 本库同样只做鼠标命中区(悬停 / 按下反馈 + 点击), 不进 Tab 链、不接方向键; 需要键盘操作就改用 `CardFooter` + `Button`。

### 21.4 shadcn 映射

shadcn 的 `card.tsx` 只有卡片壳 + 卡头 / 标题 / 说明 / 动作 / 内容 / 页脚六件套, 没有 actions / loading / hoverable / variant / Meta / Grid; 以下全部按本库既有令牌与几何组合(antd 只借语义):

```
 ┌──────────────────────────────┐  Card: bg-card rounded-xl ring-1 foreground/10
 │ 标题(title)            ⋯ (extra) │  CardHeader: TitleStack + ActionStack
 │ 说明(description)           │
 ├──────────────────────────────┤  FullBleed / Card.Image: 通栏封面(贴外缘一侧圆角跟随卡片)
 │ 内容(body)                    │  ContentStack: padding 16(12)
 │  ┌─────────┬─────────┬─────┐ │  Card.Grid: 通栏换行, 每格宽 = 卡宽/列数
 │  │ 格 1     │ 格 2     │ 格3 │ │  CardGridCell: 内距 16, 悬停 Accent 底
 │  └─────────┴─────────┴─────┘ │
 ├──────────────────────────────┤  Card.ActionBar: border-t, 等宽格 + 竖分隔
 │  ♡ 收藏   │  ⭐ 评分   │  ↗ 分享 │  项高 44, 图标 16 + 文本 14
 └──────────────────────────────┘

 loading: 内容子项隐藏 → 骨架块(标题条 40% / 三行段落 12 高, 末行 60%)
 variant: outlined(默认) | borderless(无描边) | inner(bg-muted/50 嵌套)
```

| 部位 | 规格 |
|---|---|
| 卡片壳 | `bg-card`(inner = `Card` 与 `Muted` 对半实色) + `rounded-xl`(`RadiusXl`) + `ring-1 foreground/10`(borderless 无描边); 描边在 `Paint_End`(子元素之后)绘制, 满宽子项不会盖掉四边边框; hoverable 悬停描边过渡到 `foreground/20` + 底部 3px 内阴影带(黑 7%) |
| 满宽子项外缘 | 页脚 / 操作组 / `Card.Image` 覆盖到卡片边缘时, 只有贴卡片最上 / 最下外缘的一侧才随 `RadiusXl` 收角(中间夹着的边界保持直角); 封面图用 `XDraw_ImageMaskRect` 裁外缘圆角(圆角矩形映射: Left=左上, Top=右上, Right=右下, Bottom=左下, 探针实测) |
| 卡片头 | 已有规格: 左列 Weight 1 竖排(标题 16 / sm 14 + 说明 14 muted), 右列动作贴右上、顶端对齐; 宽 < 300 动作列换到标题下方 |
| 底部操作组 | 高 44, 宽铺满; 上边框 1px `Border`; 等宽分格(宽 = 格宽 / 项数, 末格收齐右边缘), 项间居中竖线 1px `Border`(上下留 12); 图标 16 + 间距 6 + 文本 14, 居中排布; 默认 `MutedForeground`, 悬停过渡到 `Foreground` 且格底 `Accent` 淡入(首格左圆角 / 末格右圆角随卡片 `RadiusXl`); 禁用项文字与卡片底预混 50%、不响应; 按下项不位移(仅悬停/按下态保持) |
| 加载骨架块 | 独立布局项(左右 `padding` = 卡片 spacing, 上下外边距 = spacing, 与内容区同口径), 垂直间距 8; 标题条高 18(宽 = 内容宽 × 40%, 下限 48), 三行高 12(前两行铺满, 末行 × 60%, 下限 48); 宽度变化 / `SetSpacing` 后重算; 颜色按 `Skeleton` 默认放在 `Card` 上(`Muted` 与 `Card` 混色); 退出加载即 `SetPulse(false)` 停表 |
| `Card.Meta` | 横向行: 左头像槽(Auto 宽高, 启用后右外边距 12) + 右文本列(Weight 1, 竖排间距 2: 标题 16 前景 / 24 高, 描述 14 `MutedForeground` / 20 高); 文本列尺寸变化时把两个标签锁成实测宽 |
| `Card.Grid` / 格子 | 通栏容器: 横向自动换行、间距 0、宽铺满高自撑; 每格固定宽 = 容器宽 / 列数(默认 3), 宽度变化排队一轮消息重新写回并通知祖先重排; 格子内边距 = 卡片 spacing(四边, 计入 Auto 高), 内部竖向流式; 可悬停格子在自身矩形内缩 2 画圆角 `RadiusLg` 底, 颜色 `Fade(卡片底, Accent, hv)` |
| 焦点 / 装饰 | 卡片、格子、骨架块都是纯布局 / 展示容器: 不参与 Tab 链、不画原生焦点框(子控件自身焦点与焦点环不变); 操作组不设焦点; 主题颜色在 paint 里实时取 `xui.Current()`, 悬停过渡走 `xui.Hover` / `xui.HoverItem` |

### 21.5 建议 API

```go
// 已有: card.go
NewCard(x, y, cx, cy, hParent, opts...) *Card
WithCardSize(CardSizeDefault / CardSizeSm) / WithCardSpacing(px)
Card: ContentStack(space) / Footer(cy) / FullBleed(cy) / Image(path) / ImageData(img)
      SetSpacing(px) / Spacing() / Size() / TitleSize() / ContentLeft() / ContentTop() / ContentWidth()
NewCardHeader / NewCardTitle / NewCardDescription / CardHeader.TitleStack / ActionStack
NewCardFooter / CardFooter.Content / ContentStack / SetPadding

// 新增: 形态 / 悬停 / 加载
type CardVariant int
const (
    CardVariantOutlined CardVariant = iota // 默认: bg-card + 描边
    CardVariantBorderless                  // 无描边
    CardVariantInner                       // 嵌套层级: bg-muted/50
)
func WithCardVariant(v CardVariant) CardOption
func WithCardHoverable() CardOption
func WithCardLoading() CardOption
func (c *Card) Variant() CardVariant
func (c *Card) SetVariant(v CardVariant) *Card
func (c *Card) Hoverable() bool
func (c *Card) SetHoverable(on bool) *Card
func (c *Card) Loading() bool
func (c *Card) SetLoading(on bool) *Card

// 新增: 底部操作组
type CardAction struct {
    Icon     string // lucide path / 整段 SVG, 空串 = 仅文字
    Text     string
    OnClick  func()
    Disabled bool
}
func (c *Card) Actions(actions ...CardAction) *CardActionBar
type CardActionBar struct{ /* *widget.Element */ }
func (b *CardActionBar) Add(a CardAction) *CardActionBar
func (b *CardActionBar) SetActions(actions ...CardAction) *CardActionBar
func (b *CardActionBar) SetText(i int32, text string) *CardActionBar
func (b *CardActionBar) SetIcon(i int32, icon string) *CardActionBar
func (b *CardActionBar) SetDisabled(i int32, disabled bool) *CardActionBar
func (b *CardActionBar) Disabled(i int32) bool
func (b *CardActionBar) OnAction(fn func(index int32)) *CardActionBar

// 新增: Card.Meta
func NewCardMeta(x, y, cx int32, hParent int, title, description string) *CardMeta
type CardMeta struct{ /* *widget.LayoutEle */ }
func (m *CardMeta) AvatarSlot() *widget.LayoutEle // 首次调用启用左侧槽位(右间距 12)
func (m *CardMeta) TitleLabel() *Label
func (m *CardMeta) DescriptionLabel() *Label
func (m *CardMeta) SetTitle(s string) *CardMeta
func (m *CardMeta) SetDescription(s string) *CardMeta
func (m *CardMeta) Title() string
func (m *CardMeta) Description() string

// 新增: Card.Grid
func (c *Card) Grid() *CardGrid
type CardGrid struct{ /* *widget.LayoutEle */ }
func (g *CardGrid) SetCols(n int) *CardGrid
func (g *CardGrid) Cols() int
func (g *CardGrid) Cell(hoverable ...bool) *CardGridCell // 不传 hoverable 默认 true
type CardGridCell struct{ /* *widget.LayoutEle */ }
func (cell *CardGridCell) SetHoverable(on bool) *CardGridCell
func (cell *CardGridCell) Hoverable() bool
```

### 21.6 交互与键盘

- **形态与绘制顺序**: `SetVariant` 只改绘制(底色 / 描边), 不重排; `CardVariantInner` 的底色 = `Card.Mix(Muted, 0.5)`(实色, 避免半透明叠画在子元素重绘时二次合成); `borderless` 只去掉描边, 底色仍是 `Card`。卡片底色在 `Paint` 画、描边在 `Paint_End` 画(满宽的页脚 / 操作组 / 封面不会盖住边框); 页脚与操作组的填充只在它们是卡片最上 / 最下可见直接子项时按 `RadiusXl` 收对应角, `Card.Image` 位于外缘时用 `ImageMaskRect` 裁圆角。
- **悬停**: `WithCardHoverable` / `SetHoverable(true)` 后挂窗口级 `MouseMove` + `MouseLeave`: 指针在卡片矩形内且祖先可见即悬停, 进入 / 移出各重绘一次, 过渡值由 `xui.Hover(hEle, hover)` 驱动(描边颜色与内阴影带一起淡入淡出); 指针在子元素上仍保持悬停, `ScrollArea` 内也生效; 关闭 `SetHoverable(false)` 立即复位并移除监听; 元素销毁时按回调 ID 从窗口反注册。
- **加载**: `SetLoading(true)` 立即隐藏卡片全部直接子项(内容区 / 页脚 / 通栏块 / 图片等, 操作组除外), 记住每个子项的布局项宽高声明与元素矩形, 显示骨架块并开启脉冲; 加载期间新加的直接子项在下一帧 `Paint` 时发现可见就排队隐藏(避免构造时 `WithCardLoading()` 后再塞内容漏出来); `SetLoading(false)` 隐藏骨架块、停脉冲、逐个 `Show(true)` 并写回保存的布局声明, 逐级重排; 重复 `SetLoading(true)` 只补隐藏新子项; `WithCardLoading()` 初始加载态走同一条路径。
- **操作组**: 点击 = 按下与抬起落在同一格(同按钮 / 分页口径): `LButtonDown` 记按下格并进入按下态, `LButtonUp` 命中同格且未禁用才触发; `MouseMove` 更新悬停格(`xui.HoverItem` 过渡), `MouseLeave` 清悬停与按下; 触发顺序: 该格 `CardAction.OnClick` → 操作栏 `OnAction(index)`; 禁用项不进入命中也不触发; 程序化 `SetActions` / `SetDisabled` 不回调; `SetActions` 后重新等分; 操作栏本身不聚焦、不接键盘(见 21.3)。
- **Meta**: 标题 / 描述文本变化由 `Label.SetText` 自撑高度, `SetTitle` / `SetDescription` 同步重排; 头像槽首次 `AvatarSlot()` 才启用并补右间距; 文本列宽度变化时 `AfterFunc` 下一轮把标题 / 描述锁成实测 `Fixed` 宽并重排。
- **页签组合**: 卡片头页签用 `NewTabs(..., WithTabsVariant(TabsLine), WithTabsFitContent())`: 标签宽 = 文字宽(+ 图标 / 关闭钮), 簇贴左、间距 24, 列表总宽随标签内容收缩并声明 `Fixed` 宽(增删标签 / 改文字后重算并通知祖先重排), line 指示条宽度 = 当前标签宽(即文字宽); 放 `demoCardTabHead` 那类通栏头行里, 右侧无限宽槽把额外操作顶到右边。
- **Grid**: 容器宽度变化(`AddEvent_Size`)排队到下一轮消息重新计算格宽(`容器宽 / 列数`, 整数除, 余数最多 `列数-1` px 留在右侧), 写回每个格子的 `SetWidth` 与布局项 `Fixed` 宽, 再 `reflowAfterResize` 逐级通知祖先(格子换行导致容器高度变化时卡片 Auto 高跟着变); `SetCols` / `Cell` 立即排队重算; 格子悬停用窗口级 `MouseMove` 判定(同卡片), 关闭 `SetHoverable(false)` 停监听; 格子无点击语义。
- **间距同步**: `SetSpacing` 同时更新骨架块的左右 padding / 上下外边距并让骨架条重新量宽, 以及所有 Grid 格子的四边内边距, 然后重排。
- **主题**: 所有颜色在 `Paint` 里从 `xui.Current()` 实时取; 悬停 / 聚焦过渡只用运行时 `xui.Hover` / `HoverItem`, 不缓存颜色、不起自建定时器。

### 21.7 落地批次

1. **已有能力** — CARD1 / CARD3 由现有 `card` 承担(标题 / 说明 / 右上动作 / 内容区 / 页脚 / 通栏图片 / 尺寸与 spacing)。
2. **批次 A(P0)** — CARD4 形态变体、CARD6 hoverable、CARD7 loading、CARD2 bottom actions。
3. **批次 B(P1)** — CARD8 `Card.Meta`、CARD9 `Card.Grid`、CARD5 `CardVariantInner`、CARD10 页签卡片组合口径。
4. **不搬** — CARD11 / CARD12 与 21.3 其余项; 每批落地后更新本表状态 → `已落地`, 完成记录进 [CHANGELOG.md](../CHANGELOG.md), 不写日期。

### 21.8 实现前探针验证

- 形态: 三种 `CardVariant` 亮 / 暗双主题底色与描边像素核对(outlined 描边 = 前景 10%、inner 底 = Card 与 Muted 各半实色、borderless 无描边); `SetVariant` 运行时切换无残影。
- 悬停: 卡片内放按钮 / 输入框后移动指针跨过子元素, 卡片悬停态不闪烁、不丢失; 滚动容器内同样生效; 移出窗口时悬停复位; 描边过渡约 150ms 到位且落帧重绘。
- 加载: `WithCardLoading()` 后再建内容区 / 页脚 / 图片全部被隐藏; `SetLoading(false)` 后内容区与页脚(含底部内距归 0)、通栏块、图片高度全部恢复原样; 连续切换 5 次无错位; 骨架条宽度随卡片宽变化(标题 40% / 末行 60%), 脉冲在退出加载后停表。
- 操作组: 3 项 / 2 项 / 1 项下等宽与分隔线位置精确; 点击第 2 项只触发第 2 项回调; 按下后移出再松开不触发; 禁用项悬停无高亮、点击不触发; 动态 `Add` / `SetDisabled` 立即重排重绘; 底部圆角与卡片圆角吻合。
- Meta: 头像槽启用 / 未启用时的左边距与标题宽度; 标题与描述长文本在窄卡下宽度锁定不塌; `SetTitle` / `SetDescription` 即时更新; 与 `Card.Image` 封面组合(antd "支持更多内容配置" 形态)。
- Grid: 3 列 / 2 列 / 1 列下格子宽度与换行行数; 卡片变宽变窄后格子重排、容器与卡片 Auto 高度同步; 格子内放整宽控件(Label / Separator / Button)不被裁; 悬停底色正确出现 / 淡出; `SetSpacing` 后格子内距同步。
- 回归: 既有 demo 卡片头窄卡换行、页脚底部圆角、通栏图片高度自适应、`Field` 选择卡与 `Ribbon` 包裹卡片均无变化; `go test ./...` / `go vet ./...` / `go build ./...` 全绿; 逐组件单独安装 `card` 后 `go build ./ui` 通过。

### 21.9 验收要点

- CARD1–CARD10 全部落地项按 21.8 核验通过; 21.3 不搬项没有偷偷以别名字段存在。
- 加载态隐藏 / 恢复不丢任何子项的布局声明(内容区 Fill/Auto、页脚 Fill/Auto 或 Fixed、图片 Fill/Fixed 高、操作组 Fill/Fixed 高), 多次切换后布局与初始一致。
- hoverable 与 Grid 的悬停跟踪在子元素、`ScrollArea` 内、多卡片同窗并存时均正确, 销毁后窗口回调已反注册。
- actions 等宽 / 分隔 / 底部圆角 / 禁用与悬停口径一致, 回调只触发一次且顺序固定(`OnClick` → `OnAction`)。
- `CardMeta` 文本列宽度锁定在缩放与 `SetSpacing` 后仍正确; Grid 列数变化 / 宽度变化后无溢出、无残影、高度同步。
- `registry.json` 的 `card` 闭包更新为 `files: ["card.go", "textopt.go"]`、`deps: ["label", "skeleton"]`, 逐组件单独安装 + `go build ./ui` 通过; demo 基础3 页补 antd Card 对照示例(形态 / 悬停 / 加载 / actions / Meta / Grid); `go test ./...` / `go vet ./...` / `go build ./...` 全绿。
