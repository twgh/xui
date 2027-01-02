> 台账索引: [ANTD-AUDIT.md](../ANTD-AUDIT.md)

## 二十、Badge

### 20.1 结论

antd Badge 的价值是**挂在元素右上角的徽标数 / 状态点 / 缎带**: `count` + `showZero` + `overflowCount` 封顶、`dot` 小红点、`status` 五种状态点(含 `processing` 扩散环) + `text`、`color`(13 个预设色 + 任意色)、`offset`、`size`、不包裹元素的独立使用、包裹任意元素(图标 / 头像 / 按钮)、原生悬停提示 `title`, 以及 `Badge.Ribbon` 缎带(`text` / `color` / `placement`)。视觉不搬(antd 的红 / 绿 / 蓝 / 琥珀原色、CSS 定位与滚动数字实现、`ScrollNumber` 逐位滚动与 zoom 进出场动效、`classNames / styles` / Semantic DOM)。

本库已有的 `badge` 是 shadcn 的**标签式徽章**(文字胶囊, `separator.go`), 与 antd Badge 的"角标 / 指示器"是两种组件, 不合并; 本次新建组件 `indicator`(registry key `indicator`, 含 `Indicator` 与 `Ribbon` 两个类型, 文件 `indicator.go` / `ribbon.go`)。它是 LayoutEle 载体: 包裹形态把子元素建在 `Content().Handle` 里, 在 `Paint_End` 于内容之上绘制指示器, 并用右 / 上下对称的 padding 绘制带容纳徽标(xcgui 把绘制裁剪在元素自身矩形内); 独立形态不调 `Content()`, 元素自身按指示器量宽量高。状态色取 shadcn 令牌与语义色(亮 / 暗各一套), `processing` 的扩散环复用运行时 `xui.Spin` 定时器(1s 周期), 缎带按"高 22 + 距顶 8 + 伸出 8 + 8×6 折角"自绘。结论: **新建 `indicator` 组件**, 其余按 20.3 不搬。

### 20.2 特性汲取表

| 编号 | 特性 | antd 语义 | 本库处理 | 优先级 | 状态 |
|---|---|---|---|---|---|
| BAD1 | 包裹定位 / 基本用法 | 包裹任意子元素(图标 / 头像 / 按钮等), 指示器绝对定位在右上角, 中心对齐角点(`translate(50%, -50%)`); 计数外一圈 1px 背景色环 | 已落地: 子元素建在 `Content().Handle` 的流式内容区; 锚点 = 内容区右上角, 指示器中心对齐锚点; 计数 / 圆点外画 1px `Background` 令牌色环; 绘制走 `Paint_End`(子元素之后); 包裹层 Auto 宽高 = 内容 + 绘制带, 上下对称留带使内容在居中行里与未包裹兄弟对齐 | P0 | 已落地 |
| BAD2 | 计数 `count` / `showZero` / 文本计数 | 展示的数字; 为 0 时默认隐藏, `showZero` 显示 0; `count` 可为 ReactNode | 已落地: `WithIndicatorCount(n)` / `SetCount` / `Count`; 0 默认隐藏, `WithIndicatorShowZero()` / `SetShowZero` 显示 0; 自定义文本 `WithIndicatorCountText(s)` / `SetCountText`(原样显示、不参与封顶, "0" 按 0 处理); 图标 / 组件节点不搬(见 20.3); 负计数照常显示为数字 | P0 | 已落地 |
| BAD3 | 封顶 `overflowCount` | `count > overflowCount` 显示为 `${overflowCount}+`, 默认 99 | 已落地: `WithIndicatorOverflowCount(n)` / `SetOverflowCount`, 默认 99; 恰好等于不封顶; 文本计数不参与 | P0 | 已落地 |
| BAD4 | 小红点 `dot` | 不显示数字只显示小圆点; `dot` 与 count 同时给时非 0 计数被点取代, count=0 仍按 0 隐藏(配 `showZero` 则显示 0) | 已落地: `WithIndicatorDot()` / `SetDot` / `Dot`; 6px 圆点 + 1px 背景色环; 与 count / showZero 的优先级完全按 antd 源码口径(见 20.6) | P0 | 已落地 |
| BAD5 | 状态点 `status` + `text` | `status: success \| processing \| default \| error \| warning`; 独立形态为点 + 右侧文字(间距 8, 14px 前景色); `processing` 带 0.8→2.4 倍扩散淡出环(1.2s ease-in-out) | 已落地: `IndicatorStatus`(None / Success / Processing / Default / Error / Warning) + `WithIndicatorStatus` / `SetStatus`, `WithIndicatorText` / `SetText`; 颜色: success 绿 / processing 蓝 / default `MutedForeground` / error `Destructive` / warning 琥珀(亮暗两套语义色, 与 toast 状态色同口径); 扩散环用运行时 `xui.Spin`(1s/圈) 画 0.8→2.4 倍、透明度 0.5→0 的圆, 离开状态点 / 隐藏 / 销毁停表; 包裹形态下状态点在右上角, 文字画在内容右侧(间距 8) | P0 | 已落地 |
| BAD6 | 独立使用(不包裹元素) | 没有 children 时徽标本身作为普通行内元素展示(count / dot / 状态点 + 文字), 可自定颜色与样式 | 已落地: 不调 `Content()` 即独立形态, 元素按徽标内容自撑尺寸(计数含 2px 环带 / 圆点 8×8 / 状态点 16 槽 + 3 + 文字宽, 行高 20), 直接放进流式布局; 调用 `Content()` 后切包裹形态(构造/切换时自动重算 padding 与重排) | P1 | 已落地 |
| BAD7 | 颜色 `color` | 13 个预设色(blue / purple / cyan / green / magenta / pink / red / orange / yellow / volcano / geekblue / lime / gold) + 任意 CSS 色值; 作用于计数 / 圆点底色与状态点色 | 已落地: `WithIndicatorColor(xui.Color)` / `SetColor`、`WithIndicatorColorFunc(func(*xui.Theme) xui.Color)` / `SetColorFunc`(切主题实时重算); `IndicatorPresetColor(name)` 返回 13 个预设色(antd 6 号色, `pink` 与 `magenta` 同色, 未知名字返回 `xui.None`); 未自定义时计数 / 圆点取 `Destructive`、状态点取语义色; 自定义底色时文字色按亮度自动挑深 / 浅对比色(antd 固定白字, 见 20.3) | P1 | 已落地 |
| BAD8 | 位置偏移 `offset` | `[left, top]`: 相对默认右上角锚点水平 / 垂直偏移(源码: 正 x 向右, 正 y 向下) | 已落地: `WithIndicatorOffset(dx, dy)` / `SetOffset` / `Offset()`; 作用包裹形态的角锚点(正 dx 向右、正 dy 向下), 上下 / 右侧绘制带随 offset 调整避免被裁; 独立形态没有包裹角, 忽略(见 20.3) | P1 | 已落地 |
| BAD9 | 尺寸 `size` | `medium`(默认, 胶囊高 20) / `small`(胶囊高 14); 圆点与状态点 6px 不随档位变 | 已落地: `WithIndicatorSize(IndicatorSizeMedium / IndicatorSizeSmall)` / `SetSize` / `Size`; 20 / 14 高、圆角随高变化; 单字符宽 = 高、多字符 = 文字宽 + 左右 8 内距; `size="default"` 旧别名不收 | P1 | 已落地 |
| BAD10 | 悬停提示 `title` | `title` 是原生 tooltip 文本; 不传时计数形态默认回落原始 count, `null` / `false` 移除 | 已落地: `WithIndicatorTitle(s)` / `SetTitle(s)`、`WithIndicatorNoTitle()` / `SetNoTitle()`; 用 xcgui 原生 `SetToolTip`(等价 HTML 原生 title), 默认计数形态回落原始计数文本(raw count 或文本计数), 显式 title 覆盖, 空串 / NoTitle 清除; 提示绑在包裹层(antd 在指示器 span 上, 见 20.3) | P2 | 已落地 |
| BAD11 | 缎带 `Badge.Ribbon` | 包住卡片, 在右上 / 左上角画一条带底部折角的缎带: `text` / `color` / `placement: start \| end`(默认 end) | 已落地: 独立类型 `Ribbon`(随 `indicator` 下发): `NewRibbon(x,y,cx,cy,text,parent,opts...)` + `WithRibbonPlacement(RibbonPlacementEnd 默认 / RibbonPlacementStart)` / `WithRibbonColor` / `WithRibbonColorFunc` + `Content()` / `SetText` / `SetPlacement` / `SetColor` / `SetColorFunc` / 读取方法; 高 22、距内容顶 8、左右内距 8、圆角 `RadiusSm`(折角侧外下角收直角); 底色默认 `Primary` + `PrimaryForeground`, 自定义色自动挑对比字色; 折角 8×6 三角形 = 底色 `Darken(0.25)`(≈ brightness 75%); End 向右伸出 8px / Start 向左伸出 8px(包裹项 `-8` 左边距抵消内容偏移) | P1 | 已落地 |
| BAD12 | 视觉与样式钩子 | `classNames` / `styles`(root / indicator / content, 支持对象或函数)、Semantic DOM、`prefixCls`、`scrollNumberPrefixCls`、`style` / `className` / `rootClassName`、RTL | 不做: 外观走主题令牌与固定几何, 无 DOM / 样式钩子; 无 RTL 桌面语义; 滚动数字 `ScrollNumber` 逐位滚动与 zoom 进出场动画不搬(见 20.3) | P2 | 不做 |
| BAD13 | 其他(React 写法与旧别名) | 受控 / 非受控写法、`count` 传图标节点、`size="default"` 旧别名、`title={false}`、`onChange` 类回调 | 不做: `Set*` 程序化写入即受控口径且不回调(展示组件无回调); `count` 只收数字或纯文本; `size="default"` 不收(用 `IndicatorSizeMedium`); `title={false}` 用 `WithIndicatorNoTitle` 表达; 无事件对象 / DOM 属性 | P2 | 不做 |

### 20.3 不搬

- **antd 视觉与精确动效**: `#ff4d4f` / `#52c41a` / `#1677ff` / `#faad14` 原色、`box-shadow: 0 0 0 1px #fff` 环、CSS `line-height` / `translate(50%,-50%)` 实现、`ScrollNumber` 的逐位滚动与 `ant-zoom-badge-in/out` 缩放进出场、`processing` 的 1.2s `ease-in-out` 动画、`filter: brightness(75%)` —— 全部换成主题令牌 / 语义色 / 固定逻辑几何; 扩散环周期用运行时 `xui.Spin` 的 1s(与全库旋转一致), 折角加深用 `Color.Darken(0.25)` 近似。
- **绝对定位溢出、不占布局空间**: xcgui 的元素绘制被裁剪在自身矩形内, 父元素也裁剪子元素, 所以包裹层必须留绘制带: 计数 / 圆点右侧留"半宽 + 环", 上下对称留"半高 + 环"(行按包裹层整高居中, 对称留带让被包裹内容仍与未包裹兄弟对齐); 缎带在伸出侧留 8px。代价是包裹层 Auto 宽高 = 内容 + 绘制带(antd 用绝对定位不占位); 缎带在左上方时子卡片会比列宽少 8px 并向右让出 8px。隐藏态(计数 0、无 dot/status)绘制带归 0, 包裹层等于子元素尺寸。
- **自定义底色的文字对比**: antd 计数 / 缎带固定用白字, 亮色预设(黄 / 金 / 浅绿)上可读性差; 本库按底色亮度自动挑深 / 浅文字色(`indicatorContrastText`), 未自定义时仍用主题的 `DestructiveForeground` / `PrimaryForeground`。
- **`title` 的挂载本体**: antd 把 title 挂在指示器 span 上; 本库指示器是画出来的, 原生 tooltip 绑在包裹层(悬停包裹区即显示, 被包裹子元素自己的提示优先)。
- **独立形态的 `offset`**: 没有包裹角可锚, 独立形态忽略 offset(20.2 BAD8); 包裹形态完整实现。
- **任意 ReactNode**: `count` 只接受数字或纯文本(`WithIndicatorCountText`), `text` / Ribbon `text` 为纯文本; 图标 / 组件节点不搬。
- **`classNames` / `styles` / Semantic DOM / `prefixCls` / `scrollNumberPrefixCls` / `style` / `className` / `rootClassName`**: DOM / CSS 概念, 不开放组件级样式钩子。
- **RTL / 移动端 / DOM 属性(`id`·`tabIndex` 等)**: 桌面无对等语义。
- **React 受控 / 非受控写法与回调**: 本库统一「内部持值 + `Set*` 程序化写入」, `Indicator` / `Ribbon` 是展示组件, 不提供 `onChange` / 回调; 程序化 `Set*` 只重算布局 + 重绘。
- **`size="default"` 旧别名、`title={false}`、`onChange` 等旧写法**: 分别由 `IndicatorSizeMedium`、`WithIndicatorNoTitle()`、`Set*` 表达。
- **状态色不属于 shadcn 令牌**: shadcn neutral 主题没有 success / warning / info 令牌, 状态点语义色按与 toast 相同的做法在组件里用固定色值(亮 / 暗各一套, 每帧现算不缓存)。

### 20.4 shadcn 映射

shadcn 没有对应组件(自带的 `badge` 是标签式胶囊, shadcn 的 Avatar / Sidebar / FloatButton 各自带内置角标); 以下按本库既有口径组合: `destructive` 令牌做默认计数底色(与 FloatButton 的数字徽标同色), `Background` 做环带(与 Avatar 徽标环同口径), 状态色同 toast 语义色, Ribbon 用 `Primary` / `PrimaryForeground` 与 `RadiusSm`。

```
  包裹形态(徽标中心对齐内容区右上角)          独立形态
  ┌────────────┬─┐                        (5) (99+) (NEW) (●)      ● Success
  │  [ 🔔 ]  5 │ │                        计数胶囊 / 圆点 / 自定义    ● Processing(扩散环)
  └────────────┴─┘                        ← 右/下 padding 撑出外框   ● Default / ● Error / ● Warning
     内容区     绘制带(右 11 + 上下 11)

  缎带 Ribbon(end)                      缎带 Ribbon(start)
  ┌───────────────────────┐┌─┐          ┌─┐┌───────────────────────┐
  │ Ribbon 卡片      ▓▓▓▓▓ │▓│          │▓││▓▓▓▓▓  Ribbon 卡片      │
  │                  ▓▓▓▓▓ │▓│          │▓││▓▓▓▓▓                  │
  │                   ╲ 折角│ │          │ ││ 折角╱                  │
  └───────────────────────┘└─┘          └─┘└───────────────────────┘
```

| 部位 | 规格 |
|---|---|
| 计数胶囊 | 高 20(小号 14), 圆角 = 高/2; 单字符宽 = 高, 多字符 = 文字宽 + 左右 8 内距(下限 = 高); 字体 `主题字号 - 2`(12); 默认底 `Destructive` + 文字 `DestructiveForeground`; 自定义底色时底色 = 自定义色、文字按亮度自动挑 `#fafafa` / `#0a0a0a`; 胶囊外 1px `Background` 色环 |
| 小红点 | 直径 6 圆 + 1px `Background` 色环; 颜色规则同计数; 中心 = 内容区右上角 + offset |
| 状态点 | 直径 6; 颜色默认 success 绿(亮 `#16a34a` / 暗 `#22c55e`)、processing 蓝(亮 `#2563eb` / 暗 `#60a5fa`)、default `MutedForeground`、error `Destructive`、warning 琥珀(亮 `#d97706` / 暗 `#fbbf24`); `processing` 画扩散环: 半径 3 × (0.8 → 2.4), 透明度 0.5 → 0, 相位来自 `xui.Spin`(1s/圈); 独立形态槽宽 16(容纳扩散环最大半径 7.2)、状态点文字 14px `Foreground`、文字起点 = 槽左 + 19(点右缘到文字 = 8) |
| 独立形态 | 元素 = 空 LayoutEle 的 Auto 外框, 用右 / 下 padding 撑成自身尺寸: 计数 = 胶囊 + 2px 环带; 圆点 = 8×8; 状态点 = 16 + (文字 ? 3 + 文字宽 : 0) × 20; 隐藏时 padding 归 0(尺寸 0) |
| 包裹形态 | 内容区 = 元素客户区去掉 padding 绘制带; 锚点 = 内容区右上角 + `(dx, dy)`; 上下对称绘制带 `V = max(半高 + 环 - dy, 半高 + 环 + dy - 16, 0)`(16 为最小目标边长假设, 防窄目标下缘裁切); 右带 = `max(0, 半宽 + 环 + dx)`, 状态点带文字时再取 `max(右带, 8 + 文字宽)`; 左带恒 0(按 16px 最小目标估算); 隐藏时四边 0 |
| 颜色 | 默认计数 / 圆点 = `Destructive`, 状态点 = 语义色; `WithIndicatorColor` / `SetColor` 直接覆盖, `WithIndicatorColorFunc` / `SetColorFunc` 主题函数每帧现算; `IndicatorPresetColor(name)` 返回 antd 13 个预设色的 6 号色(pink 与 magenta 同色, 未知名字 `None`) |
| 偏移 | `dx > 0` 向右、`dy > 0` 向下; 正 dx 增加右带, 正 dy 减少上带并增加下带, 负 dx 收右带(clamp 0); 独立形态忽略 |
| 缎带 Ribbon | 包裹层 Auto 宽高 = 内容 + 伸出侧 8px; 缎带高 22、顶 = 内容顶 + 8、宽 = 文字宽 + 左右 8, 圆角 `RadiusSm`(End 时右下角 0 / Start 时左下角 0); 默认底 `Primary` + 字 `PrimaryForeground`, 自定义色自动挑对比字色; 折角 8 宽 × 6 高(8×0.75) 实心三角 = 底色 `Darken(0.25)`; End 的角在缎带右下(顶点 `(x+8,y),(x,y),(x,y+6)`), Start 在左下镜像; 文字 12px 居中 |
| 提示 | `SetToolTip`: 默认计数形态为 raw count(`strconv.Itoa(count)` 或自定义文本), 显式 title 覆盖, 空串 / `NoTitle` 清除; 独立 / 包裹的 status 与 dot 默认无提示 |
| 焦点 / 装饰 | 包裹层与缎带层都是 LayoutEle 纯布局 + 装饰元素: `EnableFocus(false)` + `EnableSwitchFocus(false)` + `EnableDrawFocus(false)` + 背景透明 + 不画边框; 不参与 Tab 链与键盘(展示组件), 内部子元素照常交互; 主题切换由窗口重绘触发, 颜色每帧实时取 |

### 20.5 建议 API

```go
// indicator.go(随 indicator 下发, 与 ribbon.go / group.go / textopt.go 同闭包)
type IndicatorStatus int
const (
    IndicatorStatusNone IndicatorStatus = iota
    IndicatorStatusSuccess
    IndicatorStatusProcessing
    IndicatorStatusDefault
    IndicatorStatusError
    IndicatorStatusWarning
)

type IndicatorSize int
const (
    IndicatorSizeMedium IndicatorSize = iota // 计数胶囊高 20(默认)
    IndicatorSizeSmall                       // 计数胶囊高 14
)

type IndicatorOption func(*Indicator)

func WithIndicatorCount(n int) IndicatorOption
func WithIndicatorCountText(s string) IndicatorOption
func WithIndicatorOverflowCount(n int) IndicatorOption
func WithIndicatorShowZero() IndicatorOption
func WithIndicatorDot() IndicatorOption
func WithIndicatorStatus(s IndicatorStatus) IndicatorOption
func WithIndicatorText(s string) IndicatorOption
func WithIndicatorColor(c xui.Color) IndicatorOption
func WithIndicatorColorFunc(fn func(*xui.Theme) xui.Color) IndicatorOption
func WithIndicatorOffset(dx, dy int32) IndicatorOption
func WithIndicatorSize(s IndicatorSize) IndicatorOption
func WithIndicatorTitle(s string) IndicatorOption
func WithIndicatorNoTitle() IndicatorOption

// 13 个预设色名: blue purple cyan green magenta pink red orange yellow volcano geekblue lime gold
func IndicatorPresetColor(name string) xui.Color

func NewIndicator(x, y, cx, cy int32, hParent int, opts ...IndicatorOption) *Indicator

Indicator:
  Content() *widget.LayoutEle   // 进入包裹形态, 子元素建在它的 Handle 里; 不调用 = 独立形态
  // 程序化写入(不回调; 宽高变化自动重排祖先 + 重绘)
  SetCount(n int) *Indicator / Count() int
  SetCountText(s string) *Indicator / CountText() string
  SetOverflowCount(n int) *Indicator / OverflowCount() int
  SetShowZero(v bool) *Indicator / ShowZero() bool
  SetDot(v bool) *Indicator / Dot() bool
  SetStatus(s IndicatorStatus) *Indicator / Status() IndicatorStatus
  SetText(s string) *Indicator / Text() string
  SetColor(c xui.Color) *Indicator / SetColorFunc(fn func(*xui.Theme) xui.Color) *Indicator / Color() xui.Color
  SetOffset(dx, dy int32) *Indicator / Offset() (int32, int32)
  SetSize(s IndicatorSize) *Indicator / Size() IndicatorSize
  SetTitle(s string) *Indicator / SetNoTitle() *Indicator
  DisplayText() string          // 当前显示的计数文本(如 "99+"), 非计数形态返回 ""
  // 继承 widget.LayoutEle 的 Handle / SetPadding 等; 不注册任何事件回调

// ribbon.go(随 indicator 下发)
type RibbonPlacement int
const (
    RibbonPlacementEnd   RibbonPlacement = iota // 右上角(默认)
    RibbonPlacementStart                        // 左上角
)

type RibbonOption func(*Ribbon)
func WithRibbonPlacement(p RibbonPlacement) RibbonOption
func WithRibbonColor(c xui.Color) RibbonOption
func WithRibbonColorFunc(fn func(*xui.Theme) xui.Color) RibbonOption

func NewRibbon(x, y, cx, cy int32, text string, hParent int, opts ...RibbonOption) *Ribbon

Ribbon:
  Content() *widget.LayoutEle   // 承载卡片等内容
  SetText(s string) *Ribbon / Text() string
  SetPlacement(p RibbonPlacement) *Ribbon / Placement() RibbonPlacement
  SetColor(c xui.Color) *Ribbon / SetColorFunc(fn func(*xui.Theme) xui.Color) *Ribbon / Color() xui.Color
```

### 20.6 交互与键盘

- **形态判定**: 调过 `Content()` 即包裹形态(子元素在 `Content().Handle` 里布局); 否则独立形态。构造与每次 `Set*` 都按当前形态重算 padding: 包裹形态写绘制带, 独立形态用右 / 下 padding 撑出自身尺寸; padding 变化走 `reflowAfterResize`(祖先重排 + 矩形变化整窗重绘), 仅颜色变化直接重绘。
- **内容优先级(按 antd 源码口径)**: `hasCount = count 已设置或文本计数非空`; `isZero = (countSet && count == 0) || countText == "0"`; `ignoreCount = !hasCount || (isZero && !showZero)`。① `ignoreCount && (status != None || color != None)` → **状态点**(文字 = `text`); ② `dot && !isZero` → **小红点**; ③ `hasCount && (!isZero || showZero)` → **计数**(文本计数原样, 数字 > overflowCount 显示 `overflowCount+`); ④ 隐藏。推论: `dot + count=5` 显示点; `dot + count=0` 隐藏; `dot + count=0 + showZero` 显示 "0"; `status + count=5` 显示计数(状态被忽略); `status + count=0`(不显示 0) 显示状态点; 只给 `color`(无 count / status) 显示状态点; 状态点 + dot 同时成立时状态点优先。
- **独立形态**: 计数为胶囊 + 2px 环带(宽高 = 胶囊 + 2), 圆点 8×8, 状态点为 16 槽 + (有文字时 3 + 文字宽) × 20 的行; 文字左对齐垂直居中; 元素 Auto 宽高由右 / 下 padding 撑出, 隐藏时尺寸归 0(流式布局自动跳过)。
- **包裹形态**: 子元素正常流式排在内容区; 指示器中心 = 内容区右上角 + `(dx, dy)`; 状态点带文字时文字画在内容区右侧(`content.Right + 8` 起, 垂直居中于内容区); 隐藏态绘制带归 0、包裹层退化为子元素尺寸, 且隐藏 ↔ 显示切换在居中行里不移动子元素位置(上下对称绘制带)。包裹层应使用 Auto 宽高(不要 `ItemFill`), 行容器高度要大于等于包裹层高度(父容器按矩形裁剪子元素)。
- **程序化写入**: 所有 `Set*` 都不触发回调(组件无回调); 改值/状态/尺寸/偏移/文字会重算 padding 并重排祖先、重绘; 颜色/标题只更新自身绘制与原生 tooltip。重复设置同值直接返回(不重排)。主题切换只触发重绘(颜色每帧 `xui.Current()` 现取, 自定义底色对比字色也每帧算)。
- **提示**: 默认计数形态把原始计数文本(raw count, 不是封顶后的 "99+") 写进 xcgui 原生 tooltip; `WithIndicatorTitle` 显式覆盖; `WithIndicatorTitle("")` / `WithIndicatorNoTitle()` 清除; 隐藏计数后默认提示同步清空; dot / 状态点默认无提示。
- **缎带**: `SetText` 改文字仅重绘; `SetPlacement` 切换左右时重写 padding 与 `-8` 左边距并重排祖先; 颜色 / 主题函数每帧现取; `placement=start` 时包裹层向左多出 8px(父容器左侧需留 ≥8px 空白, 否则伸出段会被父级裁掉)。
- **状态点动画**: `processing` 每次绘制调 `xui.Spin(hEle, true)` 取 0..1 相位画扩散环; 非 processing / 隐藏 / 关闭状态点在绘制里显式 `xui.Spin(hEle, false)` 停表; 元素的隐藏 / 销毁由运行时自动停表与清理。
- **键盘与焦点**: 无键盘交互(展示组件); 包裹层与缎带层关掉焦点三件套, 不接收焦点、不占 Tab 站点; 内部放 Button / Avatar(Interactive) 等控件时交互完全由子控件承担。

### 20.7 落地批次

1. **批次 A(P0 核心, 已落地)** — BAD1 / BAD2 / BAD3 / BAD4 / BAD5: `Indicator` 包裹与独立两种形态、计数 / 文本计数 / showZero / 溢出封顶 / 小红点 / 状态点五值与 `processing` 扩散环 / 默认颜色与 1px 环、绘制带与 `Paint_End` 绘制。
2. **批次 B(P1 增强, 已落地)** — BAD6 / BAD7 / BAD8 / BAD9 / BAD11: 独立形态尺寸规则、自定义色 + 主题函数 + 13 预设色 + 对比字色、offset 与绘制带联动、medium / small 尺寸档、`Ribbon` 缎带(End / Start、自定义色 / 主题函数、折角、`SetText` / `SetPlacement`)。
3. **批次 C(P2, 已落地)** — BAD10 原生悬停提示(默认回落 / 显式 / 关闭); BAD12 / BAD13 归 20.3 不搬。
4. 每批落地后更新本表状态 → `已落地`, 完成记录进 [CHANGELOG.md](../CHANGELOG.md); 不写日期。

### 20.8 实现前探针验证

- **xcgui 裁剪与容器语义(探针实测)**: ① 子元素与元素自身的绘制都被裁剪在自身矩形内(元素 20×20 画 40×40 只出现 20×20; 子元素伸出父级被父级矩形截断), 所以"绝对定位溢出"在 xcgui 不可行, 必须用带绘制带的包裹层; ② 空 LayoutEle + Auto + `SetPadding(0,0,30,16)` 的外框是 30×16(没有子元素时 Auto 尺寸 = padding 之和), 这是独立形态"右 / 下 padding 撑出盒子"的依据; ③ LayoutEle + Auto + 子元素 + padding 的外框 = 子元素 + padding(子元素位于 padding 偏移处); ④ `AddEvent_Paint_End`(需 `EnableEvent_XE_PAINT_END`) 在元素及子元素绘制完后执行, 在其里画的指示器压在子元素之上(像素包围盒完整); ⑤ HStack 居中行里元素按自身 rect 居中, 负上下边距不改变纵向居中位置 → 改为上下对称绘制带, 内容中心与未包裹兄弟对齐(实测坏图标 + 未包裹图标中心一致); 横向负右边距会缩小占位并让兄弟重叠(绘制带可能被后创建的兄弟盖住), 包裹形态因此不抵消右带; ⑥ `Ribbon` 的 Fill 子卡片在包裹层里宽度 = 列宽 − 8(伸出侧绘制带); `placement=start` 的 `-8` 左边距在水平行里让包裹层向左伸出 8px、子内容仍对齐原槽位, 与相邻包裹项间距保持均匀。
- **颜色与状态**: 亮 / 暗主题对照: 计数默认 `Destructive`(亮 #e7000b / 暗 #ff6467) + 环 `Background`; 状态点五色亮 / 暗均清晰; 自定义色(预设 green / gold 等)在亮 / 暗底色上文字对比度足够(gold 自动深字)。
- **运行时交互(探针 + demo 150% DPI 实机)**: demo 基础2 新增「徽标数 · 状态点 · 缎带」卡, 亮 / 暗双主题 `PrintWindow` 抓图核对: 包裹图标 / 头像 / 状态点文字、独立计数 / 圆点 / 状态点、`processing` 扩散环、三张缎带卡片(End / 自定义绿 / Start 紫)均正常; 动态行点 `+1` 计数 5→7、`清零` 徽标隐藏且包裹层退化为按钮尺寸、兄弟按钮左移 11px、`显示 0` 后显示 "0"、`圆点` 切为小红点且包裹层收窄到 4px 右带, 运行时重排无残影; `GetToolTip` 实测归属: count 5 → "5"、count 100 → "100"(raw count)、dot/状态点空、`SetCount(0)` 隐藏后空、`SetCount(12)` 恢复 "12"、`SetNoTitle` 清空。
- **遗留观察**: demo 页首帧与滚动后卡片绘制正常; 缎带 `Start` 会覆盖卡片顶部左侧内容(与 antd 一致), 示例卡片给标题留了 12px 顶外边距让开缎带。

### 20.9 验收要点

- 批次 A / B / C 全部落地: 20.2 各 BAD 状态与 20.8 验证一致; `go test ./...` / `go vet ./...` / `go build ./...` 全绿; `registry.json` 登记 `indicator`(kebab-case)闭包含 `indicator.go / ribbon.go / group.go / textopt.go`, 临时项目 `add indicator` 与 `add --all` 后 `go build ./ui` 通过。
- 单测 `components/indicator_test.go` 覆盖: `evaluate` 的计数 / 0 / showZero / 封顶 / 文本计数 / 负计数 / dot / 状态点 / 颜色优先级、`DisplayText`、`indicatorPillWidth`(单 / 多字符、两档高)、`wrappedBands`(计数 / 小号 / 圆点 / 隐藏 / 状态文字右带 / processing 半宽)、offset 对绘制带的影响(正 / 负)、`standaloneSize`(计数 / 小号 / 圆点 / 状态点有无文字 / 隐藏)、`IndicatorPresetColor` 13 色 + pink=magenta + 未知返回 None、`indicatorContrastText` 亮 / 暗底。
- demo 基础2 新卡: 包裹形态(计数 5 / 小红点 / 99+ / 小号 / 预设绿 / 偏移 (6,4) / 头像计数 / 头像绿点 / 头像 + 错误状态点 + "离线")、独立形态(5 / 0 隐藏 / 99+ / NEW / 蓝 25 / 小号 5 / 圆点 / showZero 0 / 金 42 深字)、状态点五色 + 文字、动态变化按钮组、缎带三张卡片; 亮 / 暗双主题 150% DPI 点验正常。
- 边界口径: 状态色为组件内固定语义色(亮暗各一套), 不属于 shadcn 令牌; 包裹层与缎带层占绘制带(非绝对定位溢出); 独立形态忽略 offset; 提示绑包裹层; 任意 ReactNode / 样式钩子 / DOM 属性 / id 等均不做(20.3)。
- 文档同步: [DESIGN.md](../DESIGN.md) 组件表 + 语义汇总 + 组件 API + 已知差异、[README.md](../../README.md) 组件表、[CHANGELOG.md](../CHANGELOG.md) 完成记录、[ANTD-AUDIT.md](../ANTD-AUDIT.md) 组件清单第 19 项、[HANDOFF.md](../HANDOFF.md) 组件覆盖与仓库结构。
- 回归与分发: `components/indicator.go` / `components/ribbon.go` / `components/indicator_test.go` / `demo/base2page.go` / `registry.json`; 临时项目 `add indicator` 与 `add --all` 后 `go build ./ui` 均通过。
