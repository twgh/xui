# xui — shadcn 风格的 xcgui 自绘组件库: 自定义指南

> 这份文档随 `xui init` / `xui init -n` 安装到你的组件目录(默认 `ui/`, 也可用别的目录名), 与组件源码放在一起。源码注释里的
> "见 DESIGN 第 N 节"指的就是这里, **"见 DESIGN N / 第八节 N 条"指同目录的 `DESIGN-PITFALLS.md` 第八节**(它是本文第八节的完整正文,
> 编号一一对应; 本文第八节只留索引) —— 章节与条目编号稳定, 只增不改。
>
> **按需查**:
> - 改主题 / 换配色 → **第三节**(令牌表 + "绘制时取令牌"的规则)
> - 改组件外观 → **第四节**(以 Button 为例的解剖 + 每个组件的技术路线)
> - 改交互语义(悬停/焦点/禁用/校验失败) → 先看**第四节末尾的语义汇总表**
> - 碰到 xcgui 的怪行为(不刷新 / 透明失效 / 布局塌陷 / 事件不触发 / 文字量错) → **第八节索引** + 同目录 `DESIGN-PITFALLS.md` 的第八节, 按关键词找
> - 要调某个 xcgui API → **第九节**, 那里逐条标注了实测结论与坑
> - 安装更新 / 目录结构 / 已知限制 → **第五~七节**
>
> 全部结论基于 xcgui **1.4.3** 的真实窗口验证(含 150% DPI、亮/暗主题与多显示器场景), 不是凭文档或经验猜的;
> 组件实现以组件目录下的 `*.go` 为准。交互语义的原始参考是 shadcn-ui 的 React 源码, 文中"对齐"均指与它一致。

---

## 一、先拆解 shadcn 到底做了什么

shadcn-ui 不是传统意义的"组件库依赖",它由四个机制构成:

| 机制 | 说明 |
|---|---|
| **copy-not-install** | 组件不是 npm 包。`npx shadcn add button` 把 `button.tsx` **源码复制**进你项目的 `components/ui/` 目录。代码归你所有,可随意改,git 跟踪,CLI 可更新 |
| **行为/视觉分层** | Radix UI 提供"无头"原语(状态机、键盘导航、无障碍),零视觉;Tailwind 提供视觉。shadcn = 二者的意见组合,以源码形式暴露 |
| **设计令牌 = CSS 变量** | 主题是一组 CSS 自定义属性(`--background` `--primary` `--radius`…),组件代码里**只引用变量名,绝不写死颜色**。暗色模式 = 同名变量换值。因此上千个社区主题可以即插即用 |
| **变体系统** | 每个组件有命名变体(button: default/secondary/destructive/outline/ghost/link)和尺寸(sm/default/lg/icon),由 cva 声明式映射"变体→样式" |

**关键认知:xcgui 的原生控件就是"无头"层。** 它丑,但事件、状态、焦点、输入法、滚动全都齐全。官方 BeautifyButton 等示例已验证:嵌入原生控件 + `AddEvent_Paint` 自绘 + `EnableBkTransparent(true)` 隐藏原生外观,即可完整复刻 shadcn 的分层。

### 概念映射表

| shadcn | xui 对应物 |
|---|---|
| Radix 无头原语 | xcgui `widget` 原生控件(行为层,现成) |
| Tailwind 视觉 | `drawx.Draw` + paint 事件自绘(视觉层) |
| CSS 变量 | Go `Theme` 结构体 + **绘制时**取 token |
| `components/ui/` 拷贝源码 | 用户项目组件目录拷贝 .go 源码 |
| `npx shadcn add button` | `xui add button` CLI |
| registry.json | 组件清单(CLI 按它拷贝源码) |
| lucide 图标 | 内嵌 SVG 字符串 + `svg.SetUserFillColor` 按主题着色 |
| cva 变体 | 枚举 variant/size + 纯函数 `(variant, state) → token` |

---

## 二、总体架构:哪些是依赖,哪些拷贝

```
github.com/twgh/xcgui            行为层(原生控件,现成)
        ↑
github.com/twgh/xui               运行时模块(go.mod 依赖,不拷贝)
  ├─ theme.go                      主题管理器 + 令牌定义
  ├─ color.go                      Color 类型(Hex 解析,底层 xc.HexRGB2RGBA)
  ├─ themes/                       内置 light/dark + 移植的 shadcn 主题
  ├─ icons/                        内嵌 lucide SVG(上千个,MB 级)
  ├─ draw.go                       绘制助手(圆角卡片/焦点环/文字度量/阴影)
  └─ state.go                      HoverTracker 等状态跟踪
        ↑
用户项目 <组件目录>/*.go          组件源码(CLI 拷贝,用户所有)
  ├─ theme.go                      用户自己的主题(init 时拷贝)
  ├─ button.go
  └─ dialog.go
        ↑
用户应用
```

**边界原则:基础设施走依赖,用户会改的走拷贝。**

- 运行时模块走 go.mod:主题管理器需要全局注册/订阅;图标库是 MB 级内嵌资源;绘制助手的 bug 修复靠版本升级。这些是"Radix + Tailwind"的角色。
- 组件源码拷贝:这是用户定制的发生地(shadcn 的核心卖点——"组件是起点,不是黑盒")。
- **组件文件要写得"薄"**:paint 细节尽量调用运行时助手,拷贝文件里主要剩下"变体→token 映射 + 几笔绘制调用"。越薄,拷贝模式的升级风险越小。shadcn 正是这样(cn、Slot、Radix 全在依赖里,拷贝的文件基本是 JSX + 类名)。

---

## 三、主题系统(核心中的核心)

### 3.1 令牌集:与 shadcn 一一对应

```go
type Theme struct {
    Name string // 主题名(调试 / 主题切换菜单用)

    Background, Foreground Color // 窗口底色 / 默认正文文字

    Card, CardForeground       Color
    Popover, PopoverForeground Color // 弹出层(菜单、下拉)底色

    Primary, PrimaryForeground         Color // 主操作色 / 其上的文字
    Secondary, SecondaryForeground     Color // 次要填充
    Muted, MutedForeground             Color // 弱化填充(输入框底、禁用底) / 弱化文字(说明、占位符)
    Accent, AccentForeground           Color // 悬停高亮
    Destructive, DestructiveForeground Color // 破坏性操作

    Border, Input, Ring Color // Input 通常与 Border 相同; Ring = 焦点环

    Chart1, Chart2, Chart3, Chart4, Chart5 Color // --chart-1..5(组件库不画图表, 供用户应用取用)
    Sidebar, SidebarForeground, SidebarPrimary, SidebarPrimaryForeground,
    SidebarAccent, SidebarAccentForeground, SidebarBorder, SidebarRing Color

    Radius              int32 // 基准圆角 px
    FontDefault, FontMono FontSpec
}
```

> **字段命名约定**: 字段名 = shadcn CSS 变量的**直接 CamelCase, 不做缩写** —— `--accent-foreground` → `AccentForeground`。缩写会迫使批量转译社区主题时带一张特例表。
> 两处与上游的差异要知道:① `DestructiveForeground` 是本组件库的**扩展令牌** —— nova 预设已删除 `--destructive-foreground`(破坏性按钮直接写死白字), 我们保留它以便组件取"破坏色上的文字"; **当前没有任何组件消费它**(库里破坏性一律软色调 `bg-destructive/10 + text-destructive`, 没有实心红底), 改它不会改变外观。② `--chart-1..5` 与 `--sidebar-*` 已建模(`Chart1..5` / `Sidebar*`): **chart 色板只提供给用户应用**(组件库不画图表), **sidebar 令牌由 `ui.Sidebar` 使用**(分组/条目/描边/焦点环取自 `Sidebar` / `SidebarForeground` / `SidebarAccent*` / `SidebarBorder` / `SidebarRing`);其中 `SidebarPrimary` / `SidebarPrimaryForeground` **当前没有消费点** —— 上游只用它们画"团队/项目 logo 方块", 本库侧栏没有那个区块, 保留字段是为了机械转译社区主题时不丢值。机械转译社区主题时这两组都要填上(内置主题已按它们换算好)。
> 基准圆角与 shadcn 一致: `--radius` 在 nova 预设下 = 0.625rem = 10px, 对应 `Theme.Radius = 10`。

Color 封装 uint32,提供 `xui.Hex("#fafafa")`(底层 `xc.HexRGB2RGBA`)。主题文件长得和 CSS 一样,任何 shadcn 社区主题都能机械转译成 Go(`init` 生成的 `theme.go` 默认取内置主题的**副本** —— `light = *xui.Light`):

```go
var dark = &xui.Theme{
    Name:       "dark",
    Background: xui.Hex("#09090b"),
    Foreground: xui.Hex("#fafafa"),
    Primary:    xui.Hex("#fafafa"),
    ...
    Radius:     8,
}
```

### 3.2 关键决策:绘制时解析 token,组件永不缓存颜色

官方 BeautifyButton 示例把颜色缓存在结构体字段里,再用 SetThemeColor 重算——**这是让主题系统难做的反模式**。xui 组件一律:

```go
func (b *Button) onPaint(hEle, hDraw int, pbHandled *bool) int {
    t := xui.Current          // 每帧取当前主题
    bg := t.Primary             // 绘制时解析
    ...
}
```

推论:
- **主题切换 = 换全局指针 + Redraw**,所有组件下一帧自动用新色。这正是 CSS 变量的工作方式,而且是零成本的。
- 变体逻辑是纯函数 `(variant, state) → token`,不开窗口也能单元测试。

### 3.3 主题管理器

```go
xui.SetTheme(&myTheme)      // 切换 + 通知已注册窗口重绘(内部 XWnd_Redraw)
xui.OnThemeChange(fn)       // 需要同步原生 API 颜色的地方订阅(如 SetTextColor), 返回反注册函数
xui.Dark / xui.Light    // 内置主题(*Theme)
```

组件若只在 paint 里取色,**无需订阅**;只有同步给原生 API 的颜色(文字色、窗口底色)才需要回调。

**API 形状决策**:内置主题用**包级函数** `xui.Light / xui.Dark`,**不提供 `xui.Themes` 命名空间对象**。Go 里"包本身就是命名空间",用一个全局单例对象当模块不合惯例(收益只是省一个点号,代价是多一个可变全局 + godoc 层级更深)。将来做第七节 P4 的"主题画廊"(几十上百个主题, 包级函数会污染根包名)时,正确解法是新增 **`xui/themes` 子包**(`themes.Get(name)` / `themes.All`, 与本组件库 `icons` 子包同构),根包保留这两个函数作默认兜底;届时 `xui.Light` 迁到 `themes.Light` 保留别名即可, 非破坏。

> 相关实现约定:`OnThemeChange` 返回的反注册函数**必须真的生效**(Go 函数值不可比较, 用 `&f == &fn` 比函数地址恒为假 → 反注册是空操作; 用自增 id 做句柄);窗口底色绑定(`BindWindowBackground`)由管理器持有, `UnregisterWindow` 会一并解绑, 避免主题切换时对失效句柄调 `XWnd_*` 弹错误框;**组件构造函数里的主题订阅一律用 `xui.OnThemeChangeFor(元素句柄, fn)`**(元素销毁时自动反注册, 见第八节 54), 裸 `OnThemeChange` 只用于非元素的长生命周期订阅。

---

## 四、组件解剖:以 Button 为例

分层套路(四步,所有组件通用):

1. **嵌入原生控件** `*widget.Button` —— 行为(点击/状态/焦点)白拿
2. **EnableBkTransparent(true)** —— 灭掉原生外观
3. **paint 事件画壳** —— 背景(变体×状态)、边框、焦点环
4. **文字交给原生绘制** —— 不置 `pbHandled`,原生文字/图标接着画,清晰且 DPI 正确;只有 per-state 文字色、图标按钮、复选框勾这类需求才手工 `DrawText`

```go
package ui

type ButtonVariant int

const (ButtonPrimary ButtonVariant = iota // 实心主按钮
    ButtonSecondary                     // 弱化填充
    ButtonOutline                       // 边框按钮
    ButtonGhost                         // 幽灵按钮, hover 才有底色
    ButtonDestructive                   // 破坏性(软色调))

type ButtonSize int

const (ButtonSizeSm      ButtonSize = iota // 高 28
    ButtonSizeDefault                   // 高 32
    ButtonSizeLg                        // 高 36)

type Button struct {
    *widget.Button
    variant  ButtonVariant
    size     ButtonSize
    icon     string // 非空时绘制图标替代文字(WithIcon)
    iconSize int32  // 图标绘制边长(WithIconSize); 0 = 默认 18
}

type ButtonOption func(*Button) // 函数选项模式, 等价 cva 的 variants 参数

func WithVariant(v ButtonVariant) ButtonOption  { return func(b *Button) { b.variant = v } }
func WithSize(s ButtonSize) ButtonOption        { return func(b *Button) { b.size = s } }
func WithIcon(path string) ButtonOption         { return func(b *Button) { b.icon = path } }
func WithIconSize(size int32) ButtonOption      { return func(b *Button) { b.iconSize = size } }

func NewButton(x, y, cx, cy int32, text string, hParent int, opts ...ButtonOption) *Button {
    b := &Button{Button: widget.NewButton(x, y, cx, cy, text, hParent)}
    for _, o := range opts {
        o(b)
    }
    b.EnableBkTransparent(true)
    b.AddEvent_Paint(b.onPaint)
    return b
}

func (b *Button) onPaint(hEle, hDraw int, pbHandled *bool) int {
    t := xui.Current
    d := drawx.NewByHandle(hDraw)
    d.EnableSmoothingMode(true)
    var rc xc.RECT
    xc.XEle_GetClientRect(hEle, &rc)

    state := xc.XBtn_GetStateEx(hEle)        // Stay/Down/Disable
    bg, border := resolve(t, b.variant, state) // 纯函数: (变体,状态)→token
    radius := t.ScaledRadius(hEle)           // 内部按 XWnd_GetDPI 缩放

    if bg != xui.None {
        d.SetBrushColor(bg)
        d.FillRoundRect(&rc, radius, radius)
    }
    if border != xui.None {
        d.SetLineWidth(1)
        d.SetBrushColor(border)
        d.DrawRoundRect(&rc, radius, radius)
    }
    return 0 // 原生文字继续绘制
}
```

### 各组件技术路线(每个 = 一份 paint 配方)

| 组件 | 载体 | 方案 | 参考 |
|---|---|---|---|
| AppWindow | 原生 window.Window 封装 | 无系统标题栏(样式不含 Icon/Btn_*): 阴影圆角 + 自绘 `[图标][标题 Weight][自定义按钮区][最小化/最大化/关闭]`; 双击标题栏最大化/还原; 内容区 = 纵向流式 Weight 1(第八节 76) | 窗口 |
| Button | embed Button | paint 壳, 原生文字(WithIcon 时自绘图标);加载指示器可在 inline-start/end(1s/圈, 图标与颜色可换);运行时 `SetSize` 切高度档并沿父链重排;As Link = `NewLinkButton`(Link 变体 + 手型 + 系统打开 URL);`ButtonDashed` 的虚线边框按圆角轮廓采样后自己切段画(drawx 没有虚线样式, 见第八节 221) | BeautifyButton 示例 |
| FloatButton | embed Button | 带投影的悬浮动作钮(桌面扩展): 元素 = 视觉圆 + 四周 5px 留白(投影/焦点环都在留白里, 元素裁剪不出去);投影是三层外扩的半透明黑;`PinTo` 用绝对坐标贴住**窗口或普通 Element** 的角, 父级尺寸变化时重贴(布局容器会被重排改写位置, 见第八节 220);`FloatButtonGroup` 把条目做成触发钮的同父兄弟, `Presence` 驱动滑入/淡出与图标 45° 旋转 | Ant Design FloatButton / FloatButton.Group |
| Card | LayoutEle(布局容器) | 圆角面板 + ring 描边; 内容区是 Fill 子项、左右内边距用元素 padding / 上下用外边距(随卡片缩放, 见第八节 129), 高度可按内容自撑(Auto), 见第八节 56; 页脚是横向布局容器(内边距 + items-center), 见第八节 95; 形态变体 outlined / borderless / inner(底色实色混 Muted 50%)、hoverable(窗口级 MouseMove 跟踪 + 描边加深 + 底部内阴影带)、loading(隐藏内容子项为骨架块, 布局项宽高/外边距置 0 + reflowAfterResize, 见第八节 256)、`CardActionBar`(等宽分格单元素自绘)、`CardMeta`(头像槽 + 文本列锁宽)、`CardGrid`/`CardGridCell`(横向换行、格宽 = 容器宽/列数、悬停 Accent 底) | Ant Design Card 的交互语义(视觉仍按 card.tsx) |
| Collapsible | LayoutEle(根 + 内容) + Button(触发区) | 竖向流容器: 触发区由调用方创建 Button 后 `BindTrigger` 绑定(展开态同步 Button 的 aria-expanded 视觉); 内容高度收起 0 / 展开 Auto, 切换时 200ms 逐帧重排祖先并整窗重绘(第八节 97) | collapsible.tsx + radix collapsible(高度 CSS 变量动画示例) |
| AspectRatio | LayoutEle(布局容器) | 宽度驱动高度: 尺寸事件按新宽度算高写回, 延迟到下一轮消息并逐级重排祖先(同第八节 93 的三段式); 内容区随比例框同步尺寸, 见第八节 94 | shadcn/radix aspect-ratio |
| Alert | LayoutEle + Label/Element | 卡片底 + 1px border; 图标/文本列横向流式, 标题/描述按宽度量高后写回, 动作槽按内容自撑; 见第八节 90 | alert.tsx(radix-nova) |
| Empty | LayoutEle + Label/Element | 竖向居中的空状态: Body(p-6/gap-6) + Header(gap-2) + Content(gap-4); 媒体是自绘图标块(icon 变体 size-10 圆角 bg-muted); Header 最大宽 384(容器可用宽更窄时取整宽); 不画边框(上游 `border-dashed` 无宽度), 需要边框放进 Card | empty.tsx(radix-nova) |
| Field | LayoutEle + Label/Element | 表单字段组合: Field/Set/Group 全是流式布局容器; Label/Description 走 Label, Separator 自绘线 + 背景压字, Error 多条 Label 去重; 横向 Content 固定 240(第八节 101) | field.tsx(radix-nova) |
| Checkbox/Radio | embed Button | 画方框/圆 + 勾线, 文字原生;只读/否决要回滚原生已落地的勾选(第八节 198);纯指示器按 40×32 扩热区;焦点进出挂 `AddEvent_SetFocus/KillFocus` 转发回调, `Blur()` 用宿主窗口 `SetFocusEle(0)` 归还焦点;Radio 的按钮样式复用同一原生单选载体, 按 shadcn toggle 令牌画圆角壳体(首尾外角无缝 / 焦点环内缩 3px / 禁用预混) | BeautifyCheckBox/RadioButton 示例 |
| CheckboxGroup / RadioGroup | LayoutEle(竖向/横向组) | 组值 + 父项三态联动(Checkbox, 只统计可切换条目), 跨层条目用 Attach 入组;组级禁用/校验/焦点环代理作用于条目;批量条目与横向排列(宽按文字自然重算)对齐 RadioGroup;RadioGroup 另支持 block 等分与按钮样式(optionType=button + 风格/尺寸档) | checkbox.tsx(parent 语义)/ radio-group.tsx |
| Input | embed Edit | 只画边框+焦点环, 原生光标/IME | BeautifyEdit 示例 |
| Textarea | embed Edit | Input 的多行预设 + **随内容自动长高**(第八节 166): 上下内边距 8(py-2)、最小高 64(min-h-16); 行数取原生 Edit 的显示行数(含折行), 内容装得下, 不挂滚动条 | textarea.tsx(radix-nova) |
| InputGroup | LayoutEle(外框 + 三行) + 裸 Input | 输入框与 addon 共用一层边框/焦点环: 内层是 `WithInputBare` 裸输入, 环/禁用/校验由容器画; addon 四向(inline-start/end、block-start/end), 内容可 Text/Icon/Button/IconButton/Kbd/Spinner/MenuButton/自定义; 复合 addon(多控件、下拉菜单、按钮尺寸档)见第八节 165 | input-group.tsx |
| InputNumber | embed Input(壳体 / Edit / 前后缀 / 清除钮) + 附加件钩子 | 数字输入框: 定点十进制(`big.Int` 未缩放值 + 小数位)做解析 / 加减 / 夹取 / 四舍五入, 普通模式与高精度 `stringMode` 共用; 值域 / 精度 / formatter·parser·decimalSeparator / 清除 / 滚轮 / 失焦提交 / 拨轮 / 超范围错误态 / Field; 附加件(右侧 20 宽上下箭头列或拨轮左 − 右 +)通过 Input 的 `inputNumberHook` 接口接管占位 / 绘制 / 动作(Input 不直接引用 InputNumber 类型, 单独安装 input 仍可编译); **step 只作用于步进, 不吸附手输值**; 键入过程只解析不重写文本(提交 / 步进 / 失焦 / 程序化写入才格式化) | input-number-cn(Ant Design, 只借交互语义) + Input 壳体 |
| Questionnaire | LayoutEle(根 + 每题容器 + 选项行命中区) + 原生 Input + Button | 多步状态机: 每题一个 Fill/Auto 容器, 切题只 Show 当前题(隐藏会清掉布局声明, 重新显示要重写尺寸再逐级 reflow, 见第八节 197); 选项行是自绘 LayoutEle、必须关鼠标穿透(第八节 185), 指示器/快捷键角标/边框全在 paint 回调按 token 画; 动作行 = HStack + Weight 撑子靠右, 按钮显隐后要按文字恢复宽高; 键盘挂宿主窗口 KeyDown + 当前问卷焦点判定(同 152) | questionnaire.tsx(base-nova) + @shadcn/react headless 文档 |
| Switch | 纯自绘 Element | 轨道+滑块, 尺寸预设; hover 过渡走运行时 `anim.go`(第八节 45); aria-invalid 红边 + 常驻红环, 空格切换, `SetDisabled` 关鼠标与键盘(第八节 146); 状态文案(选中在左 / 未选在右, 轨道按较宽文案加宽, 随滑块滑入滑出)、loading(滑块内 loader 旋转 + 合并禁用, 透明度 65%)、`OnClick` 与 `Focus` / `Blur` / `OnFocus` / `OnBlur`(借鉴 Ant Design Switch 的状态语义, 视觉仍按 shadcn) | — |
| Label/Separator/Badge | 纯 Element | paint;`Label.SetAutoWrap()` 按当前宽度量折行高度并自撑,宽度/文本/字体变化时重排(量高口径见第八节 90);Separator 按**整设备像素**对齐 1px 线, 颜色可 `WithSeparatorColor` / `SetColor` 覆盖, 垂直可 `WithSeparatorStretch` 撑满父级高(= self-stretch) | — |
| Indicator / Ribbon | LayoutEle(包裹层) + Paint_End 自绘 | 徽标数 / 状态点 / 缎带(桌面扩展, 借鉴 Ant Design Badge, 与上面的标签式 `Badge` 是两种组件): 包裹形态把子元素建在 `Content().Handle`, 在 Paint_End 画右上角指示器, 用右 / 上下对称 padding 绘制带容纳徽标(元素与父级都会裁剪绘制); 独立形态不调 `Content()`, 用右 / 下 padding 让空 LayoutEle 的 Auto 外框等于徽标自身尺寸; 计数 / 红点 / 状态点(processing 扩散环用 `xui.Spin`)/ 颜色 / offset / 尺寸 / 原生 tooltip; `Ribbon` 在卡片右上或左上画 22 高的带折角缎带 | Ant Design Badge / Badge.Ribbon |
| Descriptions | LayoutEle(根: 标题行 + 额外槽) + 自绘 Element(列表体) | 只读字段组合(桌面扩展, 借鉴 Ant Design Descriptions): 根 `LayoutEle` 竖排, 标题 `Label`(Weight 1)+`Extra()` 槽位(真实控件)与列表体分离; 列表体纯自绘, 按容器宽度同步量出跨列 / 水平·垂直 / 带边框的行高与折行, 总高度变化时写回 `Fixed` 并重排最近的 `LayoutFrame` 或窗口; 无边框 N 列等分(标签+冒号与内容同行或上下两行)、带边框 2N 子列(水平)或 N 列(垂直)的标签格 `Muted` 底 + 1px 网格 + `RadiusLg` 外框、`span` / 负数铺满剩余列与每行末项补满、三档尺寸留白、按容器宽度断点切列数 | Ant Design Descriptions(只借排版语义, 视觉按 shadcn 令牌) |
| Image | 纯自绘 Element(缩略图) + 宿主窗口透明 Element(预览覆盖层) | 图片(桌面扩展, 借鉴 Ant Design Image): 缩略图按来源(本地文件/已解码图/字节)同步解码, 尺寸按图片比例自动推导且只给宽时高度随宽度等比回写, 支持 Contain/Cover/Fill、CPU 侧圆角位图、占位(Skeleton/Spinner/Progress)、失败兜底与 alt 空/失败面板、悬停眼睛罩; 点击打开覆盖宿主窗口 Body 的预览层(每窗口懒创建单实例, 150ms `Presence` 淡入淡出, 打开时注册窗口键盘钩子吞键 / 关闭注销并还原焦点, 窗口缩放重排与最小化挂起); 预览支持缩放(1~50、步长 0.5、锚点公式、滚轮/按钮/键盘/双击)、90° 旋转与屏幕轴翻转(源 NRGBA 重生成变换位图)、任意倍率可拖的夹紧平移(小图在视口留白内移动停留, 大图夹在溢出量内)、底部胶囊工具栏(6+1 动作, 复位钮常驻、默认禁用)与左侧计数·两侧箭头; `ImageGroup` 显式登记多图共享预览 | Ant Design Image(只借交互语义, 视觉按 shadcn 深色覆盖层与令牌) |
| Progress | 纯自绘 Element | h-1 圆角轨道 + 指示器(宽度 = value/max, 值变化 150ms 过渡); max 可配, 不确定态短条往返, 指示器颜色可覆盖; `ProgressField` = 标题+百分比+条(第八节 145) | BeautifyProgressBar 配方移植成 token + progress 文档 |
| Slider | 纯自绘 Element | **弃用原生 SliderBar**(滑块按钮 BkInfo 残留压不住, 见第八节 25), 自实现拖拽/点击跳转/键盘; 值数组(单值/范围/多滑块)、垂直、禁用、最小间距、inverted、onValueCommit(第八节 144); 两端按 `thumbAlignment=edge` 对齐(滑块边缘贴轨道端点), largeStep 走 Shift+方向键 / PageUp·PageDown | BeautifySliderBar 示例 + slider.tsx 的 `thumbAlignment="edge"` |
| Rating | 纯自绘单元素 | 5 星(可配)、整星/半星、只读/禁用; lucide 描边星 + 同色实心 SVG 多边形叠画(半星沿中轴线闭合); 悬停预览 + 点击提交; 焦点环只围星星区; 键盘挂窗口级(同第八节 152) | 社区 rating 通行语义(shadcn 无官方组件) |
| NativeComboBox | embed ComboBox | 画输入框; 下拉 ListView 弹层在 `AddEvent_Combobox_Popup_List` 里半接管(第八节 30) | 库文档 FAQ |
| Tabs | LayoutEle(列表底) + Button × N(全自绘) | paint(default/line 两变体, 行内图标 + 单标签禁用); 整块列表一个 Tab 站点 + 内部方向键(键盘挂窗口级, 见第八节 152/155); `BindPanel` 按选中项显隐面板; 换行/纵向/`activationMode`/value 语义 | tabs.tsx(radix-nova) |
| Dialog | 纯 Element 覆盖层 | 全窗遮罩元素(自绘黑 10% + backdrop-blur) + 面板子元素;ESC/点遮罩关闭, Tab 焦点循环(第八节 33);可滚动内容用内嵌 ScrollArea(第八节 91);`Header()` / `Footer()` 返回布局容器(标题/描述在头部槽内), 见语义表「对话框/面板内容槽」 | — |
| AlertDialog | 复用 Dialog 覆盖层 | 同一套遮罩/模糊/焦点陷阱/模态栈;面板按 default/sm 排头部与页脚, media 自绘;点遮罩不关、焦点强制 Cancel(第八节 91);`OnOpenChange` / `SetOpen` 转发 Dialog(与 Sheet 同口径);`Header()` / `Footer()` 同 Dialog | alert-dialog.tsx + Base UI AlertDialog(复用 Dialog Root) |
| Menu | 原生菜单 | `XMenu_EnableDrawBackground/EnableDrawItem` + `AddEvent_Menu_Draw_Background/DrawItem`(第八节 36) | xcgui 文档 |
| Tooltip | FloatWindow | paint, 异型透明窗口 + 进出场 fade/slide(第八节 24/47); 上下左右四方向 + align/sideOffset + 自动翻转夹紧(第八节 156), 延迟/skipDelay、键盘焦点触发、快捷键块 | tooltip.tsx(radix-nova) |
| Table | 原生 List + 项模板 | 表头/行底/边框/滚动条全自绘(绘制回调按**单元格**触发, 见第八节 40); 原生 Table(Shape 系)与 shadcn 语义不符, 不单独做; 另有 `TableColumn.Align`(原生文本对齐)、`Table.SetColumns` 换列结构(重建适配器, 见 169)、内部 `onCellExtra` 单元格扩展钩子(见 167/168) | Basic/List 示例 |
| DataTable | LayoutEle(工具栏 + Table + 页脚) | 在 Table 之上做排序/筛选/分页/双击编辑: `view` = 过滤 + 稳定多键排序后的原始行下标, 排序与分页全部在 Go 侧做(不启用原生 `SetSort`, 见第八节 162); 排序图标由 Table 的内部表头扩展钩子绘制(另注册 DrawItem 会被底色盖掉); 表头悬停 / 列拖拽订阅表头元素鼠标事件(见 176), 显示顺序存在 `order`、隐藏列位置保留; 筛选是带清除钮的 Input(清除按钮要自己广播变更, 见 163); 页脚每页行数用 Select、翻页用 outline 图标钮; 空状态画在 List 的 `PAINT_END`(见 162); cy=0 时根高度按工具栏/每页行数/页脚配好(见 164); 勾选列 / 列头菜单 / 分面筛选 / 富单元格分别见 167~175 | shadcn data-table 文档(tasks 示例 + TanStack Table 的 autoResetPageIndex / enableSortingRemoval / multiSort 语义) |
| Tree | 原生 Tree + 项模板 | `XE_TREE_DRAWITEM` 自绘行底/参考线/chevron, 模板子元素保留(第八节 42); 勾选模式在模板里加 16px 占位、复选框由 DrawItem 自绘, 状态按项 ID 存并由直接子项聚合(第八节 170) | 库文档 |
| Pagination | 纯自绘单元素 | 条目行 `[上一页][页码…][下一页]`, 逐项 hover 过渡; 上一页/下一页内距 = 图标侧 6 / 文字侧 10、图标-文字间距 6(上游 `pl-1.5!` + `px-2.5` + `gap-1.5`), 隐藏文字仍是 32 方块; 恒定槽位折叠(第八节 53); 简洁 / 仅导航 / 只留图标三种形态; 一个 Tab 站点 + 内部方向键(键盘必须挂窗口级, 第八节 152/153); 元素高 = 视觉高 + 1(按压预留), 放进固定高行时行高要给足(见 208); 尺寸档 default 32 / sm 28(`WithPaginationSize`, sm 走 13 号字与按钮 sm 的圆角 / 间距), 内容对齐 `WithPaginationAlign(center / start / end)`(窄容器夹左缘), 紧凑槽位 `WithPaginationCompact`(页数 > 5 时恒 5 槽) | — |
| Steps | 纯自绘单元素 | 横向等宽列(圆点在上、标题/说明居中)或竖向固定行高(圆点在左、文字在右); 状态 = 已完成(主色实心 + 对勾) / 进行中(主色环 + 主色编号) / 未达(边框环 + 弱化编号) / 出错(破坏色实心 + X, 指向它的连接线也转破坏色), 按 `current` 推导、`StepItem.Status` 可单步覆盖; 已完成段连接线取主色, `StepItem.Percent` 在进行中圆点上画进度弧; `StepItem.Icon` 非空时圆点内改画该图标(代替序号/对勾/X, 状态由圆点/连接线颜色区分); 默认只有已完成步可点回, `WithStepsClickable` 放开任意非禁用步、`StepItem.Disabled` 单步禁用; `WithStepsSize(StepsSmall)` 走独立几何/字号表、`WithStepsInitial` 只偏移编号; 一个 Tab 站点 + 内部方向键(键盘挂窗口级, 同第八节 152), 方向键在所有步骤间移动焦点、Enter/Space 激活可点步, 按任意键即切键盘焦点态; 焦点环外扩 3px, 元素四周预留 pad; `SetBackdrop` 跟随宿主底色 | shadcn 无官方 stepper, 社区通行语义 + Ant Design Steps |
| Timeline | 竖向/水平 LayoutEle + 每项一个 LayoutEle | 轴线与节点由条目自绘, 节点列先铺宿主底色擦除; 竖向: 圆点对齐**第一个可见子项**的垂直中心、条目间距用底部内边距表达, 轴线连续; 水平: 条目等分容器宽, 尺寸变化时实测各条内容高并按共享轴线写上下内边距; 内置 Label 时间/标题/说明, 内容槽可继续加任意元素; 节点支持实心/空心/语义色/自定义图标/加载态; 首条无上游线、末条无下游线 | 社区 timeline 通行语义 + Ant Design Timeline(shadcn 无官方组件) |
| Icon | 直通 D2D 几何绘制 | lucide path → 描边几何 + `DrawGeometry`(圆角样式), 色点走 `FillGeometry`(第八节 43); 回落折线描边 / `svg.Svg` | svg 包 |
| NativeSelect | NativeComboBox(value 封装) | 载体就是 NewNativeComboBox: 触发区自绘 + 原生弹层(第八节 30), 在其上提供 `<option value>` 字符串语义(Value/SetValue/OnValueChange); 整体禁用 = `WithNativeSelectDisabled` / `SetDisabled`(整组 50% 半透明: 底色保持卡片色、边框/文字/箭头各乘 50%, 不聚焦、弹层打不开) | native-select.tsx(radix-nova) |
| Select | Button(触发区, 全自绘) + 可选透明原生 Edit(搜索) + popoverPanel + ScrollArea | 触发区与 NativeComboBox 同一套 paint 规则 + 可选 prefix 图标/文字、suffix 图标/文字、清除钮、loading 旋转图标; 弹层是自建阴影窗(popover.go 骨架), 不可搜索单选默认 item-aligned(第八节 71/74), 多选 / 标签 / 可搜索单选默认常规锚定(side/align/sideOffset/alignOffset), 可用 `WithSelectAlignItem(false)` 强制常规锚定; 条目自绘(悬停/焦点 = bg-accent, 选中右侧 check, 禁用置灰; 多选切换保持打开、行右侧 check 标出全部选中项), 分组标签/分隔线/空态/新建行是自绘 Element; 多选/标签触发区 chips(可 × 移除, 超宽或 maxTagCount 折叠 +N, 退格删末尾), 搜索形态触发区透明 Edit 输入即过滤(默认匹配 Text/Value, 可选字段/自定义/关闭/排序; 弹层非激活不抢焦点), 无匹配显示空态行; 清除 / 加载 / 前后缀; 滚动用 ScrollArea(条目超出高度才出); 非搜索键盘 ↑↓/Home/End/Enter/Space/Esc/Backspace 走弹窗 KeyDown 钩子+typeahead, 搜索键盘由 Edit 处理; Focus/Blur/ScrollTo/OnFocus/OnBlur/OnActive | select.tsx(base-nova) + Ant Design select-cn(多选 / 标签 / 搜索 / 清除 / 加载 / 前后缀语义, 见 ANTD-AUDIT 第十七节) |
| Cascader | Button(触发区, 全自绘) + popoverPanel + 横向列(每列一个 ScrollArea) | 单浮层多列级联: 列按 chain 动态展开/收起, 每列独立 ScrollArea, 列宽按最长文字量到 160~240、高上限 320; 路径值 + changeOnSelect(单击父级只生成淡色临时值并展开下一列, 双击同一父项或点外部才确认, Esc 取消; 叶子仍单击提交) / 悬停预览; 弹层顶部搜索行把列视图换成完整路径平铺结果(结果行池 50 + 空态), Esc 先清词再关弹层; 多选(`WithCascaderMultiple`): 行首复选框级联三态 + 触发区 chips(SHOW_PARENT / SHOW_CHILD, MaxTagCount, 单个移除, Backspace 删末尾) + 搜索结果联动勾选; 条目同 ComboboxItem, 路径祖先 muted / 末段 foreground; 键盘 ↑↓/←→/Home·End/Enter(多选空格切勾选); 尺寸·校验·禁用·只读与 Select 同口径 | cascader-cn(Ant Design, 只借交互语义) |
| TreeSelect | Button(触发区, 全自绘) + 可选透明原生 Edit(搜索) + popoverPanel + ScrollArea | 树选择(桌面扩展): 弹层是按**展开集拍平**的自绘行(普通 Element, 高亮由组件状态驱动; 不用原生 Tree 做载体 —— 项模板只在可见排版时实例化, 第八节 51), 每行 = 缩进 `6+depth×16` + chevron 槽 16(收起朝右 / 展开朝下 / 待加载中旋转, 叶子留空槽位) + 可选复选框 16(三态, 同 Cascader) + 可选节点图标 + 标题, 单选 / 普通多选已选右侧 Check; 单选点标题选中关闭(父节点也可选, `Unselectable` 除外; `ExpandActionClick` 下有子节点的标题只展开), 普通多选节点互不关联, 复选模式父子级联且**值 = 已选叶子集合**(strictly 独立), chips 按 ShowParent(默认)/ ShowChild / ShowAll 回填; 搜索保留命中节点及其祖先并全部展开, 被过滤隐藏的已选值保留, 切换值后按 autoClearSearchValue 清词回完整树; 打开时自动展开已选节点的祖先; 展开收起后弹层变高变矮并保持锚定(上方翻出时贴回触发区); `LoadData` + `IsLeaf` 节点级异步加载(过滤时不触发); 触发区 / 搜索 Edit / chips / 清除 / 前后缀 / 焦点与 Select 同口径 | tree-select-cn(Ant Design, 只借交互语义) + shadcn 无官方 tree, 行视觉取 Select 条目 |
| AutoComplete | Combobox 输入形态 + suggest 分支(裸 Edit + popoverPanel + ScrollArea) | 自由文本建议: 输入框文字即值, 下拉只作辅助; 复用 Combobox 的弹层 / 条目 / 滚动 / 过滤, 但值语义相反(失焦 / Esc 不回退文本, 不要求选中); 有候选时才开层, 过滤到 0 条显示空态; 键盘 ↑↓/Enter/Esc 与 backfill(临时回填不触发回调、不重过滤); 清除钮只在有文字且悬停 / 聚焦时显示, 选中建议后先收起直到再次悬停 / 点击 / 输入; `SetItems` 在弹层打开时原地重建行不关层; 无下拉箭头 | auto-complete-cn(Ant Design, 只借交互语义) + Combobox 输入形态 |
| Mentions | Input 多行壳体(原生 Edit) + popoverPanel + ScrollArea | 提及输入框(桌面扩展, 借鉴 Ant Design): 多行文本框里按前缀(默认 @, 可多个)触发候选, 弹层锚定**前缀所在行**下方/上方(放不下自动翻转并夹进工作区), 非激活不抢输入焦点; 过滤(默认按 Value 不区分大小写包含 / 自定义 / 关闭), 选中把 [前缀, 光标) 替换为 prefix+Value+split(默认 " ", 去重前后分隔符 / 裁剪光标后重复值后缀, 光标落在分隔符后; 光标落在已有提及词内部时整词替换到词尾, 不残留旧名字), `OnSearch(search, prefix)` 支持异步 `SetLoading` + `SetItems`(加载行图标按墙钟旋转 1s/圈, 退出加载态 / 关层 / 销毁停表); ↑↓ 跳过禁用循环 / Enter 选中(无可用项关闭) / Esc 关闭, 弹层关闭后按键交还原生(Enter 换行, 多行 Enter 的 WM_CHAR 换行也要吞, 见第八节 248); 默认高 32(cy=0, 上下内边距 5 + 行高 22 刚好装下单行不出滚动条, 溢出悬停才出细滚动条), `WithMentionsAutoSize` 按显示行数长高(minRows/maxRows 夹取, 到上限恢复滚动), 清除钮在右上角首行; 校验只取 error(invalid) / 禁用 / 只读 / Field; `ParseMentions` 静态解析; 位置 / 坐标 / 替换全程按 rune 下标(见第八节 249) | mentions-cn(Ant Design, 只借交互语义) + Input 多行 / popoverPanel / ComboboxItem 条目 |
| Transfer | 纯自绘单元素 + 两个原生 Edit(搜索框) | 双栏穿梭: 左栏源列表(items 顺序) + 中间 32 宽图标操作钮(上 ChevronRight 右移 / 下 ChevronLeft 左移) + 右栏目标列表(targetKeys 顺序); 行点击切换勾选, Shift+点击在过滤后可见列表内做区间选择; 表头 16px 三态复选框(全选 / 半选减号 / 未选)只统计过滤后可见且未禁用项, 被过滤隐藏的选中保留; 右移前置 concat、左移剔除, 移动后清空源侧选中, 回调顺序 清选中 → OnSelectChange → OnChange; 单向模式右栏行尾移除钮(无复选框 / 无全选, 只留右移钮), 移除回调 direction=left; 双栏独立搜索(默认大小写不敏感包含 Label, 自定义 filterOption, Esc 清空)只过滤显示不清选中; 分页每栏独立页码 + 页脚简单分页器(前后 ghost 钮 + 当前/总页); 整体禁用 50% 透明(ScaleAlpha 与宿主底混合)并禁用 Edit; invalid 两栏边框换 Destructive; Field 集成(FieldValue = targetKeys 用 "," 连接 / SetFieldState); 根元素 Tab 站点, 键盘挂窗口级 KeyDown 分派(↑↓ 移聚焦行跳过禁用 / Home·End / ←→ 切栏 / Space 切勾选 / Enter 移动 / Ctrl+A 全选当前栏 / PageUp·Down 翻页), 聚焦行 2px Ring 描边且仅在 FocusedByKeyboard 时画(键盘操作先 NoteKeyboard); 搜索框左右在复选框 / 计数对齐基础上再各外扩 2px(左缘在复选框左缘外 2px), Edit 聚焦时父级 LButtonDown 不抢焦点(见第八节 245); 自绘滚动条 6px 可拖拽(命中区贴列表右缘 10px, 点轨道把滑块中心跳到点击处, SetCapture 拖出元素继续); 滚轮每格 3 行, pPt 先由屏幕物理坐标换算成元素内逻辑坐标(见第八节 247), 到边界 / 内容不足时手动转发外层 LayoutFrame(见第八节 246) | transfer-cn(Ant Design, 只借交互语义) + shadcn Card/Checkbox/Input/Button 的视觉 |
| ColorPicker | Button(触发区, 全自绘) + popoverPanel(LayoutEle 内容) | 触发区同 Select 的 paint(左侧 16px 色块 + hex + chevron); 弹层内容自上而下: SV 方块 / 色相条 / 预设色 / Hex 输入。**SV 方块 = 纯色相底 + 两层 alpha 渐变**(横向 白(255)→透明, 纵向 透明→黑(255))—— 不要用"白→纯色""纯色→黑"两组实色渐变, 中段会出现灰调偏移, 取到的 s/v 与显示对不上; 色相条 = 六段 60° `GradientFill2` 且每段右边界 +1 盖住抗锯齿缝, 指示器是**白色实心圆 + 深色外圆**(元素比条高 8px, 圆才不会被上下裁掉); **所有圆/环都用"两层实心 `FillEllipse`"而不是 `StrokeRound`** —— 1~2px 描边落在半像素上, 圆边会毛糙, 拖动时 6px 宽胶囊的黑边还会一会儿 1px 一会儿 2px(看着像"深色底左右不均"), 实心圆叠加则天然对称且平滑, 环的"挖洞"用面板底色(`t.Popover`)盖出来。**选中环与圆点之间必须留 1px 缝**: 环色(`Ring`)和选中的色块经常同色(选中蓝 / 主色也是蓝), 去掉缝以后环、缝里的 border 淡边、圆点挤在一起, 看着就是"双圈甜甜圈"; 预设色每行 5 个圆点、行上下留 5px 给选中环(否则环的上下被元素矩形裁掉, 只剩左右两段弧), 命中测试按圆内判定(空白区不响应); Hex 用 Input(`#` 前缀, 满 6 位才应用, 回写时用 syncing 标志防止 Edit_Changed 把半成品解析成颜色)。SV/色相条按下即取色并 `SetCapture`, 指针拖出元素仍可调, 但**色相位置要先夹进 [0, w-1]**: 拖出右边界会算出 h>360, `math.Mod` 把它折回 0, 滑块瞬移到最左继续拖(左边同理折到最右); 预设色列宽用浮点算再四舍五入, 整数截断会让圆心列列左移; 触发区用 **BnClick**(原生 Button 不向外部派发 LButtonUp, 用 LButtonUp 会"点了没反应"); 过渡键一律一次性(第八节 183)。**批次 C 扩展**: 弹层默认 296×328(触发区仍 232 宽, `WithColorPickerWidth` 只改触发区); SV 色卡 272×156 圆角 6; 色相条 / 透明度条为 8px 窄胶囊轨道(半径 4, 圆角拼法见第八节 243; 圆角填充 / 描边统一走 D2D 圆角矩形几何, 见第八节 244), 滑块列右侧当前颜色预览块(只有色相条时 28×28 圆角 6, 开启透明度两条轨道时 44×44 圆角 8; 半透明棋盘格底, 纯展示不参与焦点 / 点击); 透明度开启后值恒 8 位 `#rrggbbaa`(关闭恒 6 位), 色相条下加棋盘格底透明度条, 百分比输入放底部输入行末尾(与格式 + 主输入同行, 对齐 antd, 触发区半透明色块同样棋盘格底); 输入区左侧无边框格式下拉(HEX / RGB / HSB, 非激活小窗, 可 `WithColorPickerDisabledFormat` 锁定), 按格式 1 / 3 个输入框; 预设可分组折叠(`ColorPickerPresetGroup`, 折叠重算高度后 `resize` + `Relocate` 贴回触发区); `WithColorPickerSide / Align / SideOffset` 走 `popupPosition`; `WithColorPickerHideText` 只留色块 + chevron 默认宽 64(弹层固定 296); 滑条指针位置按 `x/(w-1)` 映射(见第八节 242); SV / 色相 / 透明度 / 预设注册 Tab 站点并画键盘焦点环, 方向键 / Home / End / Enter 统一挂**面板窗口级** `OnKeyDown` 按焦点元素分派(元素开 `EnableSwitchFocus` 后框架会先抢方向键, 见第八节 152) | 生态 color-picker 约定 + shadcn Slider 的 thumb 观感 |
| FileDialog | 纯门面(不建元素) | 系统原生对话框: 打开/多选走 `wutil.OpenFileEx`, 保存走 `SaveFileEx`(默认覆盖提示), 选择文件夹自己拼 `BrowseInfoW` + `SHBrowseForFolderW`(`wutil.OpenDir` 的标题写死, 这里要支持 `WithFileDialogTitle`); `FileFilter{Name, Patterns}` 自动格式化成 "名称 (通配符)", 多选默认最多返回 10 个; 取消 = 空串/nil; 原生模态会自己跑消息循环, 必须在 UI 线程(事件回调)里调用 | 桌面应用约定; 不套 xui 主题 |
| InputOTP | 每格一个原生 Edit(32×32) + 自绘壳 | 文字居中用原生 `SetTextAlign(Center\|Center_V)`(单行 Edit 程序 SetText 同样生效; 不要用 border 挤位置, 会切字, 见第八节 110); 字符一律在 `AddEvent_Char` 拦截后自己落格(替换已填格 + 非法字符不入格 + 自动前进), 粘贴在 KeyDown 拦 Ctrl+V 读剪贴板分发; 相邻格共享边 = 每格画 top/bottom/right、首格加 left、中段格的 left 用底色擦掉(防 2px 叠边); aria-invalid 的组外圈画在容器 PAINT_END(子元素之后, 普通 paint 会被格子盖掉) | input-otp.tsx(input-otp 包) |
| Accordion | LayoutEle + Button(check, 全自绘) + Collapsible | 每项 = 触发钮(Toggle 式全自绘: 文字 hover 下划线**手绘 1px 线**, 箭头随开合换 ChevronUp/Down, 高度固定 40) + 一个 Collapsible 做高度过渡; 条目间 1px 分隔线(末项没有); single 互斥在 item.setOpen 里关其它项, 只通知一次; 内容区 pb-2.5 用 10px 透明占位(不能用外边距, 见第八节 111); **根级 `SetDisabled` 与两级可否决** = `OnValueChangeVeto(func(next []string) bool)`(Root 的 cancel, 参数是"将要变成的完整集合") + 条目 `OnOpenChangeVeto(func(open bool) bool)`(Item 的 cancel), 用户交互(点击 / 空格回车 / Toggle)才经过, 程序化 SetValue / SetOpen 不经过; 被否决时把原生 Check 的勾选位翻回去(与 Checkbox 同一套回滚, 见第八节 198) | accordion.tsx + Base UI Accordion Root/Item 的 `onValueChange` / `onOpenChange` 的 `eventDetails.cancel()` |
| Popover | popoverPanel(阴影窗) + LayoutEle | 复用 datepicker/select 的弹层底座, 内容区改成布局容器: 离屏显示一次量出 Auto 高(第八节 115), 再按 side/align 摆放并在工作区内翻转/夹取; 默认点击触发, 失焦/ESC 关闭; 触发方式可组合(`WithPopoverTrigger`: Click 默认 / Hover / Focus / ContextMenu), 悬停窗口级命中 + `mouseEnterDelay/mouseLeaveDelay`(默认 100ms), 悬停与焦点打开不抢焦点(Focus/鼠标点击同配 Click 时由点击开合), `WithPopoverDestroyOnHide()` 关闭即销毁内容并在下次打开重建; 公开 `NewPopover` 与 Header/Title/Description 助手。内容里嵌了会自己弹窗的控件(ColorPicker / Select / DatePicker)时要 `WithPopoverKeepOnBlur(true)`: 那些控件一点就会让本卡片失焦关掉, 取色/下拉面板却还开着, 用户看到"卡片闪没" | popover.tsx(radix-nova) + Ant Design popover-cn(多触发 / 悬停延时 / 关闭即销毁语义, 见 ANTD-AUDIT 第二十四节) |
| HoverCard | popoverPanel(非激活模式) + LayoutEle | 同 Popover, 但窗口带 `WS_EX_NOACTIVATE`、不调用 SetForegroundWindow、不靠 KillFocus 关闭(第八节 116); **600ms** 悬停打开 / 300ms 离开关闭, 指针仍在卡片上时关闭检查自动续期; 键盘聚焦触发区立即打开、失焦按 300ms 关(面板本身仍不抢焦点); 窗口失焦时收起, 重新激活后恢复的焦点不会重开卡片(需重新悬停/聚焦); 默认卡片 256(w-64)/ 内边距 10(p-2.5)/ sideOffset 4 / alignOffset 4 | hover-card.tsx(base-nova) + Base UI PreviewCard(默认 delay 600 / closeDelay 300) |
| Avatar | 纯自绘 Element | 圆形图片用 CPU 居中裁剪 + 抗锯齿圆形蒙版生成 RGBA, `XImage_LoadFromDataRGBA` + `XDraw_ImageEx` 绘制(第八节 117); 无图回落首字母, 右下角徽标; AvatarGroup 用横向布局负间距叠放 | avatar.tsx(radix-nova) |
| Command | LayoutEle + 原生 Edit + ScrollArea | 搜索行(自绘图标 + 透明 Edit + 下边框) + ScrollArea 列表; 分组/条目是自绘 Element, 输入即过滤(跳过禁用, 可用 `WithCommandFilter` / `SetFilter` 换匹配规则), ↑↓/Home/End/Enter 在 Edit 的 KeyDown 里接管; 选中态 = `Muted` + `Foreground`(图标/快捷键同步), 根圆角 `RadiusXl`、列表上限 288; 选中不自动关闭(交给 Dialog/Popover 组合) | command.tsx(cmdk) |
| Sheet | 复用 Dialog 覆盖层(模态栈/焦点陷阱/遮罩) | 面板贴边: 左右占满高、上下按内容撑开; 面板与其直接子元素整体平移做滑入(第八节 120), 遮罩 bg-black/50; 页脚按钮纵向铺满; 只画贴边侧 1px 边框; `Header()` / `Footer()` 与 Dialog 同一套内容槽(页脚纵向) | sheet.tsx(base-nova) |
| Drawer | 复用 Sheet | 底部 max-h-80vh + 顶部抓手 + 上方圆角; 抓手按住捕获鼠标, 拖过面板高 1/3 关闭、否则回弹(第八节 121); 方向可改 top/left/right; 底部抓手可用 `WithDrawerSwipeHandle(false)` 关掉(仍可点遮罩 / ESC 关闭) | drawer.tsx(vaul) |
| Menubar | 自绘根条 + 每个菜单一个 popoverPanel + 自绘条目 Element | 原生 `XMenu_Popup` 阻塞、期间主窗口收不到鼠标移动, 无法做悬停切换, 因此弹层自绘条目(与 Menu 共用 menu_model.go 的条目模型); 打开后鼠标移到其它触发区即切换; ↑↓/Home/End/Enter/←→/ESC/Tab; 子菜单是第二个激活弹层, 父层 `keepOnBlur` 防止失焦关闭(第八节 122~125); 整条 `SetDisabled` 只忽略用户交互并关闭已开弹层, `OnOpenChange` 只在"任一打开 / 全部关闭"变化时发; 单选组可按组读值/设值/监听变化(条目文本即组值) | menubar.tsx(base-nova) + Base UI Menubar Root 的 disabled / onOpenChange |
| NavigationMenu | 自绘根列表 + **一个共享 popoverPanel(非激活)** | 所有菜单共用一个视口: 贴列表左下方、宽高随当前菜单内容变化, 切换时不重开窗口; 触发区/顶级链接是全自绘 Button; 内容页是 LayoutEle(链接行助手 `Link`/`LinkIn` + 任意控件); **50ms** 悬停打开、**50ms** 离开收起、关闭后 300ms 内切其它触发区立即打开(第八节 137 的轮询同时负责链接 hover 与收起判定); 触发区/链接悬停与展开取 `Muted`(展开 50%); 链接可带 16px 前置图标与当前页底色 | navigation-menu.tsx(base-nova) |
| Carousel | 根 Element + 裁切视口 + 每页一个 LayoutEle | 每页宽 = 视口宽 − gap(16), 过渡 300ms 用 `xui.Presence` 每帧重写各页矩形; 循环用"模总长"折回, 首尾相接、不需要克隆页(第八节 141); 拖拽走窗口级起手 + `SetCaptureEle` 跟手(第八节 140); 上/下张是内容外侧 48px 的圆形 Button | carousel.tsx(radix-nova, embla) |
| Resizable | 分组 = LayoutEle(横向/纵向) + 面板 = LayoutEle + 分隔条 = 自绘 Element | 面板按百分比分配主轴空间, 像素宽按累计边界取整(每个手柄固定 4px); 分隔条画 1px `bg-border` 线 + 可选 4×24 抓手; 拖拽把鼠标捕获到**分组**(手柄会随布局移动, 不能当坐标原点), 键盘挂窗口级(同 152): 方向键 5%、Home/End 到边界、双击复位(第八节 157) | resizable.tsx(radix-nova) + react-resizable-panels v4 |
| StatusBar | LayoutEle(整条 + 三槽) + 自绘 Element(条目/抓手) | 整条横向流式: 左 Weight1 / 中 Auto / 右 Weight1(开头一段 Weight 撑子把条目顶到行尾) / 抓手 Fixed16; 顶边 1px 按设备像素对齐(同 Separator), 条目自绘 + `xui.Hover` 过渡, 抓手 `SetCapture` + `GetCursorPos` 屏幕物理增量 ÷ 窗口 DPI 调 `Window.SetSize`; 尺寸读数挂宿主 `WM_SIZE`; 提示走 `Tooltip.BindTip(TipTop)` | 桌面状态栏通行形态(shadcn 无官方组件, 语义由本库定死) |

非 Button 载体的组件(hover 态自管)用运行时提供的 `HoverTracker`(基于 `AddEvent_MouseStay/MouseLeave`,已确认存在)。

尺寸预设对标 shadcn(`h-9 px-4` 之类),经 DPI 助手换算。

### 与 shadcn 对齐的语义(权威汇总)

> **这是交互语义的唯一汇总表**;改任何组件的交互前先查这里,再回到 shadcn 官方源码确认。每条的根因/实测见第八节对应条目。

| 语义 | shadcn 源码依据 |
|---|---|
| **hover 过渡 = 150ms cubic-bezier(0.4,0,0.2,1)**(tailwind `transition-*` 默认值); 组件侧 `xui.Hover(ele, 悬停中)` / `xui.HoverItem(hOwner, idx, 悬停中)` + `xui.Fade(静止色, 悬停色, hv)`, 叠加层用 `ScaleAlpha(hv)` | button/tabs/switch/badge 的 `transition-all`; table/select/checkbox 的 `transition-colors`; 见第八节 45 |
| hover:bg-primary/80(实心)/80 透明度 | button.tsx variant.default |
| focus-visible 键盘才显示焦点框,ring-3 ring-ring/50,边框变 Ring 色;destructive 变体**覆写**为 border-destructive/40 + ring-destructive/20;焦点内芯**先铺宿主底色再叠 bg** —— bg 可能是半透明色(destructive/10), 直接叠在 halo 上会变成 30% 红、内芯比光环还深, 浏览器里两者是各自独立合成在页面底色上的;幽灵/链接(bg=None)铺 Card 即"透明底透出面板色"(halo 画在元素矩形内, 口径同 FocusFrame) | button/input/checkbox 的 focus-visible:* |
| **Tab 焦点遍历 = 运行时跨层收集**: 窗口级 KeyDown 深度优先收集整棵元素树里的 Tab 站点(原生交互控件 + 用 `xui.AttachWindow(h, true)` 显式登记的自绘 Element), Shift+Tab 反向;xcgui 原生只在同一父容器内循环, 不能直接依赖 | 见第八节 218 |
| 文本输入框点击聚焦也显示环(浏览器对文本控件恒匹配 focus-visible);禁用 = `bg-input/50`(暗色另有 `dark:bg-input/80`)再按组级乘 50%, 字色预混变淡 | input.tsx + 第八节 61 |
| 文本域 = 输入框同款壳体/焦点环/校验环/禁用态 + **高度随内容自动增长**(min-h 64、上下内边距 8, 内容装得下所以没有滚动条);选中/输入法/右键菜单全部是原生多行 Edit 行为 | textarea.tsx(`field-sizing-content` / `min-h-16` / `py-2`) + 第八节 166 |
| disabled:opacity-50 原色半透明 | 各组件 disabled:* |
| **禁用/未选态的半透明令牌要"乘"不要"覆盖", 且先铺宿主底色**(暗色 input/border 令牌自带 alpha) | checkbox/radio/switch/input.tsx + 第八节 61 |
| active:translate-y-px 按下整体下沉 1px(含文字→文字手动绘制);元素高 = 视觉高 + 1px 按压预留(视觉高用 `ButtonSize.Height()` 取,Default 32 / Sm 28 / Xs 24 / Lg 36),**放进固定高行时行高要给 `Height()+1`**,只给视觉高时按下态下边框会被裁平(见第八节 208);**aria-haspopup 触发区(菜单/下拉)不下沉**;aria-expanded 展开时 outline/ghost 换 bg-muted、secondary 保持 secondary 底 | button.tsx 基类 + aria-expanded 变体 + 第八节 208 |
| **button group**: 首尾保留外圆角、相邻边收直角;xs/sm/icon-xs/icon-sm 在组内圆角统一成 rounded-lg;直系子项相邻边框自然并成 1px;组内嵌组时直接子项间距 8(gap-2);文本块/分隔条拉伸到按钮视觉高 | button-group.tsx + button.tsx 的 `in-data-[slot=button-group]` 规则 + 第八节 86 |
| **button 加载态**: 行内前置图标位置换成 lucide loader-circle(纯图标按钮替换图标), 1s/圈 linear 持续旋转, 常配 `disabled`;只负责视觉, 是否禁用由调用方决定;`WithButtonLoadingAtEnd` 把转圈放到 inline-end(有尾随图标时替换它)并同时开启加载态, `WithButtonLoadingIcon` 换图标、`WithButtonLoadingColorFunc` 换颜色 | shadcn button 文档的 spinner 示例(`LoaderCircleIcon animate-spin` + disabled, `data-icon="inline-end"`)+ 第八节 87 |
| **button 运行时尺寸 / As Link / 光标**: `SetSize(ButtonSize)` 切换高度档(方形档同时改宽, 自动宽按钮重新量宽并沿父链重排);`NewLinkButton(x,y,cx,cy,text,url,parent,opts...)` = Link 变体 + 手型光标 + 点击用系统默认程序打开 URL(`SetLinkURL` 可改地址, 空串不响应);普通控件默认箭头, 需要手型时 `UsePointerCursor(true)` 全局开启, 禁用控件恒 not-allowed | 上游 As Link 用 `asChild` 包 `<a>`(Go 侧没有 Slot, 由按钮调 `ShellExecuteW`); Tailwind v4 默认 cursor 是箭头, pointer 只在显式 `cursor-pointer` 处出现 |
| **虚线按钮(dashed)**: 透明底 + 1px 虚线边框(暗色为 input 15% 白, 与 outline 同档), 悬停底色换 bg-muted、边框提亮一档、文字保持前景色;禁用与 outline 同口径(50% 半透明);虚线节拍 4 实 / 3 空(逻辑像素) | Ant Design Button 的 `type="dashed"`(桌面扩展, 上游 shadcn 没有该变体);悬停强调色按主色彩度分流 —— 自定义彩色主色转主色, 默认黑白主色转 ring 档(近白主色会把整圈虚线亮成一条白线);虚线由圆角轮廓采样自绘, 见第八节 221 |
| **悬浮按钮(FloatButton)**: 圆形/方形两形状 × default(卡片底 + 1px 边框)/ primary(主色实心, 悬停 80% 不透明度);方形可带图标 + 文字并按内容量宽(圆形忽略文字);投影三层外扩、按下整体下沉 1px、键盘焦点环画在按钮外侧;`PinTo` 贴角不参与流式布局 | Ant Design FloatButton(桌面扩展)。组展开见下一条 |
| **悬浮按钮组(FloatButtonGroup)**: 触发钮点击或悬停展开(默认点击), 条目按 placement(top/bottom/left/right)沿触发钮滑出并淡入(150ms), 触发图标同步旋转 45°(+ → ×);收起语义同 antd(点组内条目只执行动作、不收起;点击模式点触发钮或组外任意位置收起 —— 组外点击用宿主窗口的 WindProc 旁听, 不做遮罩以免吞掉那一次点击;悬停模式在指针离开"触发钮 + 全部条目"的并集后 120ms 收起);组只在**父容器矩形内**展开(超出的条目会被父级裁剪);条目是触发钮的**同父兄弟**(绝对定位, 每帧由 apply 重绘) | Ant Design FloatButton.Group 的 trigger / open / placement;悬停判定用整组并集(同 Tooltip/HoverCard 的判定口径) |
| **徽标数 / 状态点 / 缎带(Indicator / Ribbon)**: 包裹形态(子元素建在 `Content().Handle`)在内容右上角挂计数(默认破坏性色, 单字符圆、多字符胶囊高 20 / 小号 14, 超 `overflowCount` 默认 99 显示 `99+`, count=0 默认隐藏可 `ShowZero`, 文本计数不封顶)、小红点(6px, 与 count=0 按 0 处理)、状态点(success 绿 / processing 蓝并带 0.8→2.4 倍扩散环 / default muted / error destructive / warning 琥珀; 可带文字画在内容右侧)或状态点包裹; 独立形态(不调 `Content()`)按徽标自身占位, 状态点为点 + 文字(间距 8); 内容优先级: 计数被忽略且设了 status 或 color → 状态点, 否则 dot 且非 0 → 圆点, 否则有计数且非隐藏 → 计数; 颜色 `WithIndicatorColor` / 主题函数 + 13 个 `IndicatorPresetColor` 预设(自定义底色自动挑对比字色); `WithIndicatorOffset`(包裹角锚点, 独立形态忽略)、`WithIndicatorSize`; 原生悬停提示 `WithIndicatorTitle`(默认计数原文, `NoTitle` 清除); `Ribbon` 在卡片右上(end)/左上(start)画高 22 缎带(顶距 8、左右内距 8、外伸 8 + 8×6 加深折角, 默认主色 / 自定义色自动挑字色) | Ant Design Badge / Badge.Ribbon(桌面扩展, 只借交互语义); 包裹层与缎带层占绘制带(见第七节已知差异); 状态色同 toast 为组件内固定语义色(亮暗各一套) |
| destructive 软色调(bg-destructive/10 + 红字) | button.tsx / badge.tsx |
| radio 选中 = bg-primary 实心圆 + size-2 白点(bg-primary-foreground); **RadioGroup = 组值 + 竖向 gap-2(8)**: 方向键在可用项间移动并选中(↑↓←→ 循环)、Home/End 到首末、空格选中当前项; 同父兄弟交给原生互斥, 放进 Field 的跨父级条目由组手动取消; Tab 按桌面惯例遍历各项(非 radix 的 roving tabindex); 批量条目 `RadioItem{Value,Text,Disabled}` 与 `AddItem` 等价; `block` 横向等分居中; 按钮样式 `RadioOptionTypeButton` 相邻无缝成段(描边选中 bg-muted / 实心选中 bg-primary + primary-foreground), 尺寸档 Small/Medium/Large = 28/32/36 高; `Focus` / `Blur` / `OnFocus` / `OnBlur` 同 Checkbox 口径 | radio-group.tsx + 第八节 143 |
| checkbox size-4 rounded-[4px] border-input;未选**亮色无底色 / 暗色 dark:bg-input/30**;选中 bg-primary + 白勾;不确定态(`checked="indeterminate"`)画减号、点击落到选中;空格切换;禁用 = 上面每个图层各乘 50%;**只读(readOnly)保留焦点与键盘可达性, 但用户点击/空格不改状态**;`OnCheckedChange` 返回 false 可否决本次切换(鼠标/空格/Toggle 同一条路径);纯指示器(无文字)按 after:-inset-* 扩出约 40×32 的点击热区;`OnFocus` / `OnBlur` 在真实焦点进出时各触发一次, `Blur()` 把焦点交还宿主窗口(不改变勾选态) | checkbox.tsx + Radix Checkbox indeterminate + Base UI readOnly/onCheckedChange + 第八节 61/198 |
| **CheckboxGroup**: `NewCheckboxGroup(parent, WithCheckboxGroupValues/Disabled/Invalid/Spacing/Items/Horizontal)` + `Add(value,text,opts...)` / `AddItems(CheckboxItem...)` / `Attach(c, value)` / `SetParent(parentCheckbox)`;父项三态(全选 / 部分选中 / 未选)与子项双向联动, **只统计可切换条目**(单独禁用的子项不参与, 其余可用项全选时父项为选中; 点父项也只切换可用子项);批量条目 `CheckboxItem{Value,Text,Disabled}` 与逐条 Add 等价;横向排列 `WithCheckboxGroupHorizontal` / `SetHorizontal` / `Horizontal` 按文字自然宽量宽(主题变化重算), 多列用外层流式布局组多个组;组值 `Values/SetValues/OnChange` 只在集合真正变化时通知;组级禁用/校验失败/焦点环代理级联到条目;条目放进 Field 等子容器时用 Attach 仍参与组 | Base UI Checkbox 的 `parent` 语义 + 组值/Attach/批量条目/横向由本库补齐(上游没有 CheckboxGroup 组件) |
| **AutoComplete 自动完成**: 带建议列表的自由文本输入框 —— 输入文字本身就是值, 下拉只作辅助输入; 键入触发 `OnChange(value)`(文本变化时) + `OnSearch(value)`, 选中建议(点击 / Enter)回填 `item.Value`、关闭弹层、触发 `OnSelect(item)` + 值变化时 `OnChange`, **不触发 `OnSearch`**; 清除钮触发 `OnChange("")` + `OnClear` 且不展开弹层; 程序化 `SetValue` 不触发回调。打开(点击 / 聚焦 / ↓ / `Open`)显示全部候选, 输入才按当前文本过滤(默认大小写不敏感包含 Value / Text, 可自定义或关闭); `defaultActiveFirstOption` 默认高亮首项(可关); 原始候选为空时点击 / `Open()` 都不弹层, 过滤到 0 条显示空态"没有找到结果。"而不关闭; 禁用项保留但置灰, 键盘 / 默认高亮跳过; `backfill` 开启时 ↑↓ 只把高亮项 `Value` 临时写进输入框(不触发回调、不按回填文字重过滤), Enter 落值, Esc / 失焦还原原输入; Esc 只关弹层不回退文本, 失焦亦然; `OnOpenChange` 只在弹层真实开合变化时通知; 弹层默认 ≥ 触发区宽(至少 200)并随内容加宽, `WithAutoCompletePopupWidth(px)` 固定宽; 不画下拉箭头, 清除钮只在有文字且悬停 / 聚焦时显示(选中建议后先收起直到再次悬停 / 点击 / 输入); 切到其他软件再切回窗口时恢复的焦点不算新的聚焦, 不自动重开弹层(点输入框 / Tab 重新聚焦 / 继续打字才打开) | auto-complete-cn(Ant Design, 只借交互语义) + combobox 输入形态 / 弹层 |
| **Mentions 提及输入框**: 多行原生 Edit 里输入前缀(默认 `@`, 可多个)触发候选弹层 —— 弹层锚定前缀所在行(下方默认, 放不下翻到行上方并夹进工作区), 非激活不抢焦点; 触发词 = 光标前最靠后的前缀到光标之间的搜索词, 默认校验搜索词不能含 `split`(默认 `" "`), 可自定义 `ValidateSearch`; 邮箱场景连续 `@` 时第二个 `@` 属于搜索内容(中间无空白 / 无其它前缀); 默认过滤按 `Value` 不区分大小写包含(可自定义 / `WithMentionsFilterOff` 关闭); 有效触发且搜索词 / 前缀变化时回调 `OnSearch(search, prefix)`(含刚输入前缀的空搜索词), 回调里 `SetLoading(true/false)` 与 `SetItems` 可异步更新候选(加载中只显示禁用的"加载中..."行, 图标按墙钟旋转 1s/圈, 退出加载态 / 关层 / 销毁停表, Enter 被吞不换行); 过滤到 0 条显示空态"没有找到结果。"(可 `WithMentionsNotFound` 覆盖)而不关闭弹层; 弹层打开时 ↑↓ 在可见未禁用行间循环(跳过禁用 / 隐藏)、Enter 选中高亮(无高亮落到首条可用项; 无可用项关闭弹层)、Esc 关闭并忽略本次测量(文本再变化才重新触发), 弹层关闭后 Enter 原生换行 / 方向键移动光标, `OnPressEnter` 只在弹层未打开时回调; 选中(点击行或 Enter)把 `[前缀, 光标)` 替换为 `prefix+Value+split`: 前缀前文本以 `split` 结尾先去掉再补一个(非空时), 光标后文本去掉与目标值剩余部分重复的前缀并去掉一个前导 `split`, 光标落在插入段之后; 光标落在已有提及词内部(前缀后、旧名字未走完)时整词替换到词尾(如 `@alice ` 光标移到 `@` 后选 bob → `@bob `, 不残留旧名字); 随后 `OnChange(新文本)`(文本变化时) → `OnSelect(item, prefix)`, 不触发 `OnSearch`; 清除钮(右上角首行, 有文本且悬停 / 聚焦显示)点击清空 → 关闭弹层 → `OnChange("")` → `OnClear()`, 焦点留在输入框; 程序化 `SetValue` 不回调、`SetItems` / `SetLoading` 不回调; 默认高 32(cy=0, 上下内边距 5 + 行高 22 刚好装下单行不出滚动条, 溢出悬停才出细滚动条), `WithMentionsAutoSize` 按显示行数自动长高(`WithMentionsRows` / `WithMentionsMaxRows` 夹取, 到上限恢复滚动); 只取 error → `invalid`, 禁用关闭弹层不可聚焦, 只读可聚焦复制但不触发 / 不可选 / 不可编辑; Field 集成 `FieldValue` / `SetFieldState` / `FieldDisabled`; `ParseMentions(text, prefixes, split)` 解析 `{Prefix, Value}`(空 prefixes 默认 `@`, 空 split 默认 `" "`, 空格按连续空白 / 换行切分, 每段首个命中的前缀且值非空) | mentions-cn(Ant Design, 只借交互语义) + 输入组 / 自动补全弹层 |
| **Transfer 穿梭框**: 左栏 = items 中不在 targetKeys 的项(items 顺序), 右栏 = targetKeys 顺序映射到 items(缺失键忽略); 行点击切换勾选、Shift+点击在过滤后可见列表内按点击行新勾选态勾选 / 取消区间可用项(锚点随普通点击更新, 搜索 / 全选 / 移动 / 程序化改值重置); 表头三态全选只统计过滤后可见且未禁用项, 全选态点击取消可见可用项、半选 / 未选点击勾选可见可用项(隐藏选中保留), 无可用项时复选框禁用; 操作钮仅对应侧有选中且未禁用项时可点; 右移前置 concat、左移剔除, 移动清空源侧选中, 回调顺序 清选中 → OnSelectChange(source,target) → OnChange(targetKeys,direction,moveKeys), 回调参数为副本; 单向模式右栏行尾移除钮(行点击不选中、无复选框 / 无全选), 移除回调 direction=left; 双栏独立搜索(默认大小写不敏感包含 Label, 非空才调自定义 filter, 过滤不清选中, 页码归 1、滚动归顶、Shift 锚点重置, Esc 清空回调 OnSearch(dir,"")), 程序化 SetSearchValue 不回调; 分页每栏独立页码并夹取, 表头全选作用于全部过滤结果; 整体禁用 50% 透明不可交互(Edit 一并禁用), 单项禁用不可选 / 不可移动 / 不参与全选; invalid 只取 error → Destructive 边框(不做 warning); FieldValue = targetKeys 用 "," 连接; 键盘: 根元素 Tab 站点 + 窗口级 KeyDown 分派, ↑↓ 跳过禁用、Home/End、←→ 切栏、Space 切勾选、Enter 移动、Ctrl+A 全选当前栏、PageUp/Down 翻页滚动、聚焦行自动滚入; 行悬停 bg-accent、选中 bg-muted、聚焦行 2px Ring; 滚轮每格 3 行(pPt 先换算元素内逻辑坐标, 见第八节 247)、滚动条 6px 可拖拽(命中区 10px, 点轨道居中, SetCapture 拖出继续), 到边界 / 内容不足转发外层 ScrollArea; 程序化 SetItems / SetTargetKeys / SetSelectedKeys / SetSearchValue 不回调 | transfer-cn(Ant Design, 只借交互语义) + shadcn Card/Checkbox/Input/Button 的视觉 |
| **InputNumber 数字输入框**: 值以定点十进制存储(`big.Int` + 小数位), 解析 / 加减 / 比较 / 四舍五入不经过 float64; `min` / `max` / `step`(默认 1, 不设上下界), `precision` 显式固定小数位, 未配时展示精度取「值的小数位」与「step 的小数位」较大者(step 0.1 → 3 显示 "3.0"); **step 只作用于步进, 不吸附手输值**(33 配 step 10 提交后仍是 33, 与 `Input.WithStepper` 的吸附刻度语义区分); 键入过程: 合法且在范围内即时更新值并回调 `OnChange` / `OnChangeString`(不取整不夹取), 非法或超范围文本不改值不回调, 空文本清空并回调 `hasValue=false`; 失焦 / 回车提交: 夹取值域 → 按精度四舍五入(半数远离零) → 值变化才回调 → 重写展示, 非法文本回退最近有效值, `changeOnBlur=false` 时失焦不提交; 步进(上下箭头 / 拨轮 / ↑↓ 键 / 滚轮): 到边界忽略对应方向, `Shift` 时 10× step, 点击后焦点留在输入框, 每次回调 `OnStep(v, {Offset, Type, Emitter})`(offset 恒为正, emitter = handler / keyboard / wheel); 滚轮只有开启 `changeOnWheel` 且聚焦时接收(聚焦开启元素滚轮事件、失焦关闭, 未聚焦不劫持页面滚动), 增量累加满 120 走一步, 反向先清零累计; `allowClear` 有文本(含 "0")且悬停 / 聚焦显示 ×, 点击清空 → `OnChange(false)` → `OnClear()` → 焦点回输入框, 禁用 / 只读隐藏; 默认右侧 20 宽上下箭头列(chevron 12, 上下各半), 拨轮形态左 − 右 + 各 24×24(plus / minus 16), 到边界图标置灰且吞点击不穿透 Edit; 受控超范围(`SetValue(99)` 配 max 10)或动态改界(`SetMin/SetMax`)不夹取不回调, `OutOfRange()` 为 true 并以 destructive 错误样式描边; formatter 接收规范十进制字符串, parser 返回十进制字符串(默认解析剥掉货币符号 / 千分位 / 空白、保留字母让解析失败), `decimalSeparator` 同时作用于展示与解析, **键入中不重写文本**(提交 / 步进 / 失焦 / 程序化才格式化); 尺寸 default 32 / sm 28(圆角 min(--radius-md,10)、上下内边距 5/3); 只取 error 校验不做 warning; FieldValue 为规范十进制字符串; 程序化 `SetValue / SetValueString / Clear / SetMin / SetMax / SetStep` 不回调 | input-number-cn(Ant Design, 只借交互语义) + Input 壳体 / 令牌 |
| **Field ↔ 控件状态联动**: `Field.Attach(controls...)` 把控件接进字段, `SetInvalid` / `SetDisabled` 级联到已接控件;自定义控件实现 `SetFieldState(invalid, disabled)` 与 `FieldDisabled() bool`(`FieldControl` 接口)即可接入;字段禁用时保留控件原本的单独禁用状态, 重新启用不会误开;`WithFieldFocusProxy` / `SetFocusRingProxy` 让 FieldLabel / 选择卡片代理键盘焦点环 | field.tsx 的 `data-invalid` / `data-disabled` 级联 + FieldLabel 的 focus-ring 选择器 |
| **Field ↔ FieldError 同源**: `Field.AttachError(*FieldError)` 把错误区接进字段后, `Field.SetErrors(...)` 写文案并自动置 `invalid`(空文案即清除并恢复标签/控件配色);错误区自己 `SetErrors` 也会把所在字段切到校验失败态(沿父链找字段, 放在字段直属或 `Content()` 里都行)。调用方不再需要"先 SetInvalid 再 SetErrors"两步 | field.tsx 的 `FieldError` + `data-invalid` 同状态 |
| **Field 必填与校验器**: `WithFieldRequired()` / `SetRequired` 在标签后追加破坏性色 `*`(默认文案 "This field is required.", 可用 `WithFieldRequiredMessage` / `SetRequiredMessage` 覆盖); `WithFieldValidator` / `AddValidator(func(value string) error)` 注册字段级规则。`Validate()` 一次收集必填与全部校验器文案, 写入已接错误区并置 invalid, 通过时清空; `ValidationErrors()` 取最近结果, `Value()` 读第一个可报告值的已接控件。控件取值走可选接口 `FieldValueProvider`(`FieldValue() string`, 空串 = 未填写): 内置文本/选择/勾选/日期类控件均已实现, 自定义控件实现该接口即可参与 | Input#Required(标签 `*` + required 属性) + Field 的 Validation and Errors(`data-invalid` + `FieldError`); Go 侧没有浏览器约束校验, 由 Field 统一执行 |
| **FieldGroup 组级校验**: `NewFieldGroup` 返回 `*FieldGroup`(内嵌布局容器, 原有用法不变); `Fields()` 按视觉顺序深度优先列出组内全部字段(含 Content / 普通容器 / 嵌套组), `Validate()` 逐字段校验并各自展示错误(不在第一个失败处停下), `Submit(fn)` 校验通过后才执行提交回调并返回是否通过 | 官方 Form 节与 Validation and Errors; 上游由 `<form>` + RHF/Standard Schema 驱动, Go 侧把等价入口收敛在 FieldGroup |
| **Field 响应式取向**: `FieldResponsive` = 宽度 ≥ 448(上游 `@md/field-group` 容器查询 = 28rem)时横排、不足时竖排, 窗口/卡片尺寸变化跨断点自动切换; `SetOrientation` 运行时可切、`Horizontal` 查实际结果。切换时: 标签竖排满宽 / 横排按权重吃剩余, `Content` 横排固定 240、竖排满宽, 直属的"Fill 宽 + 高度非 Auto"控件(Input/Button 等)横排收成 240(对应 responsive 的 `[&>*]:w-auto`)、竖排恢复满宽; 断点重排在 `AfterFunc` 里做, 不在尺寸事件里重入布局 | field.tsx 的 `orientation="responsive"`(`@md/field-group:flex-row` / `[&>*]:w-auto`) |
| **Choice Card(整卡可选)**: `NewFieldChoiceCard` + `Label/Description/Content` + `Attach(Checkbox/Radio/Switch)`; 卡片是唯一命中区(内容文字与指示器都鼠标穿透), 点整卡 = 聚焦指示器 + 切换/选中; 选中 = bg-accent + border-primary, 指示器宿主底色跟随卡片(不留异色方块), 键盘焦点环由卡片代理; `SetActive` / `Active` 查改选中态; RadioGroup 里被别的卡片换下时 Radio 不会回调 `false`, 需在组 `OnChange` 里对其余卡片批量 `SetActive(false)` | 官方 Field 的 Choice Card 示例(FieldLabel 包裹 Field)+ 第八节 185 |
| **只读(readOnly)统一口径**: Input / Textarea / Switch / Radio / RadioGroup 的只读 = 仍可聚焦、可 Tab、可选中复制, 但**用户操作不改值**, 程序化 `SetValue` / `SetChecked` / `SetSelected` 照常生效; 与禁用(`Enable(false)` / `SetDisabled`)分属两档(禁用要灰掉并关焦点)。原生 Check 按钮的勾选位在事件到达前**已经改掉**, 只读与否决都在 `XE_BUTTON_CHECK` 里回滚把状态退回去(见第八节 198); RadioGroup 只读还要还原"上一个被接受的值" —— 同父项互斥已经把原选项取消掉了, 只把新项退回去会变成谁都没选 | Base UI 的 `readOnly`(Checkbox / Switch / Radio / RadioGroup Root)+ 第八节 198 |
| **label for 点击关联**: `Label.BindFor(hEle)` 点标签聚焦目标控件(目标禁用时不响应), `BindToggle(hEle, fn)` 聚焦后再执行切换(Choice Card 的"整块可点"); 独立 Label 另有 `SetDisabled`(字色按 peer-disabled 变淡)、`SetInvalid`(字色转破坏性色, 对应 aria-invalid)、`SetAlignRight` | Base UI Label 继承原生 `<label>` 的 `htmlFor` + label.tsx 的 `peer-disabled:opacity-50` |
| card 描边 = ring-foreground/10(非 Border 令牌), rounded-xl;卡片头 = 一行两列(左列标题+说明 `1fr`, 右列动作 `auto`), 动作区贴右上、跨标题与说明两行顶端对齐(gap-1 = 4);页脚 = 全宽 `border-t + bg-muted/50`、内容垂直居中、四边内边距跟随卡片尺寸(default 16 / sm 12)、只有下两角随圆角 | card.tsx + `card.go` 的 `CardHeader` / `CardFooter` |
| **card 段间距(`--card-spacing` 任意值)**: `WithCardSpacing(px)` / `SetSpacing(px)` 一次改内容区的左右内距、上下外边距与页脚内距(只改 `Card.Padding` 字段不会下发, 布局会错位); **有页脚时内容区底部内距归 0** —— 上游是 `has-data-[slot=card-footer]:pb-0`, 内容与页脚之间的间距由页脚自己的上内边距提供 | card.tsx 的 `--card-spacing`(Spacing 示例 16/20/24/32)+ Spacing Variable Changelog |
| **card 形态 / 悬停 / 加载 / 操作组 / Meta / Grid(antd Card 语义)**: 形态 `CardVariantOutlined`(默认 bg-card + ring foreground/10) / `CardVariantBorderless`(无描边) / `CardVariantInner`(底色 = Card 与 Muted 各半实色 ≈ bg-muted/50); `hoverable` 悬停描边 `foreground/10→/20` + 底部 3px 内阴影带(黑 7% 随 `xui.Hover` 过渡, 画不出外投影, 见第七节); `loading` 隐藏内容子项(操作组保留)并显示骨架块(标题条 40% + 三行 12 高, 末行 60%, 脉冲走 `Skeleton` 的 `xui.Pulse`, 退出即停表); 底部操作组等宽分格、上边框 + 项间竖线、悬停 Accent 底、`OnClick` 先于 `OnAction`、禁用项不响应(整块鼠标命中区, 不进 Tab 链, 同 antd); `Card.Meta` = 左头像槽(按需启用, 右距 12) + 右标题 16 / 描述 14 弱化(文本列 Weight 1 并把子标签锁成实测宽, 同第八节 101); `Card.Grid` 通栏横向换行, 格宽 = 容器宽 / 列数(默认 3), 格子内边距 = 卡片 spacing, 悬停 Accent 底内缩 2、`hoverable=false` 关闭; 页签卡片由 `Card` + `Tabs` 组合承担(不内建 `tabList`; 卡片头样式 = 通栏头行高 44 + 底边 1px Border + 左侧 `TabsLine` 定宽标签簇 + 右侧额外操作); 描边在 `Paint_End` 画(满宽页脚 / 操作组 / 封面不会盖掉边框), 页脚 / 操作组 / `Card.Image` 只在卡片最上 / 最下可见外缘收 `RadiusXl` 圆角(见第八节 257) | Ant Design Card(`actions` / `loading` / `hoverable` / `variant` / `type=inner` / `Card.Meta` / `Card.Grid`) + 第八节 256/257 |
| **aspect ratio** = 只有比例一个参数, **宽度驱动高度**(高度 = 宽度 / ratio);宽度变化(窗口缩放、布局分配)时自动重算;内容区铺满比例框, 不裁剪溢出内容 | radix aspect-ratio(`@radix-ui/react-aspect-ratio`, CSS aspect-ratio 语义) + 第八节 94 |
| alert = bg-card + 1px border + rounded-lg(内边距 10/8); 可选图标 size-4 下移 2、与文本列间距 8; 标题 text-sm 中等字重、描述 text-sm muted, 行间 2; destructive = 标题/图标 destructive、描述 destructive/90; 动作槽贴右上, **无图标/无动作时对应列不占位**; 标题/描述按宽度折行、高度随内容自撑 | alert.tsx(radix-nova) + 第八节 90 |
| **alert 自定义配色**: `WithAlertColors(bg, border, fore, desc)` / `SetColors` 四层分别覆盖底色、描边、标题与图标、描述色(对应官方 Custom Colors 示例用 className 覆盖), 覆盖后**不再随变体与主题取色**; 未给的四层仍走变体语义 | alert.tsx 的 Custom Colors 示例 |
| **aria-invalid**(表单校验失败): 边框变 destructive + ring-3 destructive/20(暗色 border /50、ring /40), **常驻不要求焦点**;与 focus-visible 同时成立时红色优先(变体顺序里 aria-invalid 在后);指示器未选中时没有自己的填充, 红环必须先用宿主色盖住指示器矩形, 否则环会从内部透出来 | button.tsx / input.tsx / select.tsx / checkbox.tsx / radio-group.tsx + 第八节 69 |
| badge h-5 胶囊(rounded-4xl) | badge.tsx |
| switch 轨道 32x18(选中 bg-primary/未选 bg-input, **暗色未选是 dark:bg-input/80**),滑块 16 圆、两侧各留 1px;dark 下选中滑块用 primary-foreground、未选用 foreground;**禁用时轨道与滑块一起乘 50%**(滑块不跟班会剩一颗全亮白圆);`SetDisabled` 同时关鼠标与键盘(原生 `Enable(false)` 不禁鼠标聚焦, 见第八节 146);**aria-invalid** = 轨道描边 destructive + ring-3 destructive/20(暗色 /50、/40), 常驻不要求焦点;空格键切换(原生 Check 按钮不响应空格, 组件自补) | switch.tsx(radix-nova) + 第八节 61/146 |
| switch 元素比轨道每边大 3px:给 focus-visible / aria-invalid 的 ring-3 留绘制空间,同时外扩点击热区(≈ after:-inset-*) | switch.tsx |
| **Toggle / ToggleGroup**: 悬停与按下同为 bg-muted、文字 foreground(outline 描边 border-input);组默认间距 8(上游 spacing=2),spacing=0 才无缝(首尾保留外角、相邻边直角、描边合并);纵向组条目等宽;整组 disabled 只忽略用户交互,程序化 SetValue 仍生效;`OnValueChangeVeto(values)` 的参数是切换后的完整集合,否决时回滚按下态且用户回调不触发 | toggle.tsx / toggle-group.tsx + Base UI ToggleGroup 的 `eventDetails.cancel()` |
| **Toast 同 ID upsert**: `ToastOptions.ID` 相同的 Show 复用同一条通知并原地 Update(内容/类型/动作/时长, 重置倒计时),不新增卡片;正在退场的旧条不复用;`Toaster.Update/Close/Get` 按 ID 寻址,条目销毁时自动摘表 | Base UI Toast manager 的 `add({id})` upsert / `update` / `close` |
| **DatePicker 开合与输入解析**: `OnOpenChange` 在打开(含编程 `Open`)时给 true,选中 / ESC / 失焦 / `Close` 给 false;可输入形态在文字构成合法日期时立即同步选中值并回调 `OnChange`,解析失败保持原值且不回写输入框(不打断键入) | date-picker 文档的 Input / Natural Language 示例 + Popover `onOpenChange` |
| progress = h-1 rounded-full bg-muted 轨道 + bg-primary 指示器; 宽度 = **百分比 (value−min)/(max−min)**, max 可配(默认 100)、min 可配(默认 0, 可给负值域如 -50~50); **值变化时宽度按 150ms 过渡**(对应 Indicator 的 transition-all, 从当前显示值续跑, 中途再改值不跳变); 指示器颜色可覆盖; **value=null 的不确定态**用 30% 短条沿轨道三角波往返 | progress.tsx + Base UI Progress Root 的 min/max + 第八节 145 |
| **ProgressField** = 标题行(左标题 / 右百分比)+ 进度条, 高 32(标题 20 + 间距 8 + 条 4), 对应文档 Labels 示例(Field + ProgressLabel + ProgressValue); 数值格式可覆盖 | progress 文档 + 第八节 145 |
| **sheet**: 遮罩 bg-black/50; 面板 **bg-popover**(base-nova), 左右 h-full w-3/4 max-w-sm、上下 w-full h-auto, 贴边侧 1px border; 头部 p-4(**gap-0.5**)、页脚 p-4(gap-2) 按钮纵向铺满; 右上角关闭钮 **top-3 right-3(icon-sm = 28)**; 点遮罩/ESC/X 关闭, Tab 焦点陷阱同 Dialog; 进出场从贴边侧滑入/滑出; `OnOpenChange` / `OnClosing` / `SetOpen` 与 Dialog 同口径 | sheet.tsx(base-nova) + 第八节 120 |
| **对话框/面板内容槽(Header / Footer)**: Dialog / Sheet / AlertDialog 都提供 `Header()` / `Footer()`, 返回布局容器(对应 DialogHeader / SheetHeader / DialogFooter 等)。标题与描述是头部槽的前两个子项, 追加控件排在它们后面(**不调 SetTitle / SetDescription 时头部就只剩自定义内容**); Dialog / AlertDialog 页脚横向(自定义内容在左、按钮靠右), Sheet 页脚纵向(自定义在按钮上方), AlertDialog(sm) 在按钮行上方。两个槽的高度按内容**自排**(量布局占位, 标题/描述的上下外扩用负外边距抵消); 追加控件后用 `xui.ItemFill` / `xui.ItemWidth` 声明宽度(高度用 Fixed/Auto), 打开中改完调用 `Refresh()`。`Title()` / `Description()` 返回 Label 只用于改样式, 文本仍走 `SetTitle` / `SetDescription`。**页脚带是 bg-muted/50 叠在面板底色上**: 会铺宿主底色的自绘控件(如 Checkbox)要按页脚实际颜色 `SetBackdrop`(`t.Popover.Mix(t.Muted, 0.5)`), 否则默认的 `t.Card` 会在灰带上露出一块白底 | dialog.tsx 的 `DialogHeader` / `DialogFooter` + sheet.tsx 的 `SheetHeader` / `SheetFooter`(children 任意控件) |
| **drawer**: 底部面板 max-h-[80vh]、上方两角 rounded-lg、border-t; 顶部抓手 w-[100px] h-2 mt-4 rounded-full bg-muted(可用 `WithDrawerSwipeHandle(false)` 关掉); 抓手按住下拖过 1/3 关闭、未过阈值回弹; 头部/页脚同 Sheet | drawer.tsx(vaul) + 第八节 121 |
| **menubar**: 根条 h-9 rounded-md border p-1 gap-1; 触发区 rounded-sm px-2 py-1 text-sm, 悬停 bg-accent、展开 bg-muted; 弹层 min-w-[12rem] rounded-md border p-1, sideOffset 8 / alignOffset -4; 条目 px-2 py-1.5 text-sm, 悬停 bg-accent, 勾选/单选指示器在左(pl-8), 快捷键右对齐; **打开后悬停其它触发区即切换**; ←→ 切换顶级、↑↓/Home/End 移动、Enter 选中、ESC 关闭还焦点、Tab 关闭; 子菜单悬停/Enter 向右展开; 整条 `SetDisabled` 只忽略用户交互并关闭已开弹层, `OnOpenChange` 只在"任一打开 / 全部关闭"变化时发; 单选组支持按组读值/设值/监听(条目文本即组值) | menubar.tsx(base-nova) 的 Root props + 现有自绘几何 + 第八节 122~125 |
| **navigation menu**: 根列表 gap-0; 触发区 h-9 px-2.5 rounded-lg text-sm, 悬停 / 按下 / 展开 bg-muted(展开 50%, 悬停回全亮), chevron 12 随展开旋转 180°(300ms); 顶级普通链接同触发区样式; **所有菜单共用一个视口**, 贴列表左缘下方 sideOffset 8、p-1、rounded-lg bg-popover, 宽高随当前菜单内容变化; 内容链接行 p-2(标题 20 + 间距 4 + 说明 20, 说明为空则 36), 可带 16px 前置图标, 当前页 bg-muted/50, 悬停 / 键盘高亮 bg-muted + focus-visible 环; 悬停 50ms 打开、离开 50ms 收起、关闭后 300ms 内切其它触发区立即打开; ←→ 移动顶级焦点、↓ 进入内容、↑↓/Home/End 选链接、Enter 激活、ESC/Tab 关闭; 内容页面切换时从切换方向滑入 208px + 淡入(350ms) | navigation-menu.tsx(base-nova) + 第八节 137~139 |
| **carousel**: 每页 basis-full 整页位移, 页间 16 间隙(`-ml-4` + `pl-4`); 上/下张 = outline + icon-sm + rounded-full 按钮, 在内容左右(纵向时上下)48px 处, 到边界禁用、loop 时始终可用; ←/→ 在轮播内控件获焦时翻页; 循环首尾相接(最后一张的下一页紧跟第一张); 拖拽跟手、松手吸附最近一页(阈值 6 区分点击); **页码指示点** `Dots(hParent)` = 每页一个 6px 圆点(间距 6、行高 10, 尺寸可改), 当前页 `Foreground`、其余 `Border`, 随页落定与页数变化重绘, 纯展示(鼠标穿透、不进 Tab) | carousel.tsx + embla 默认 loop=false/align=start + 第八节 140/141 |
| **resizable**: 分组内面板按**百分比**分主轴空间, 手柄各占固定 4px, 窗口缩放时保持相对比例; 分隔条 = 1px `bg-border` 视线 + 4px 热区, `withHandle` 时中间一根 4×24 圆角抓手; 拖动只伸缩两侧面板(相邻到 min 后继续挤压同侧更远的), 增长端受 max; ←/→(纵向 ↑/↓)每次 **5 个百分点**、Home/End 到边界、双击分隔条把"有显式默认值的那一侧"复位; 分隔条是一个 Tab 站点(运行时的跨层遍历, 见第八节 218), 也可点击获得焦点, focus-visible 画一条更粗的 ring 色单线; 一侧面板收到 0 时分隔线贴到分组边缘(与外层边框重合)且抓手隐藏; 光标 col-resize / row-resize; **面板可折叠**(`WithResizableCollapsible` / `WithResizableCollapsedSize`): 分隔条聚焦后 Enter 折叠/展开相邻面板(优先前一个, 它不可折叠时看后一个), 折叠尺寸默认跟随 min、可显式低于 min, 释放的份额按比例分给其它面板, 展开恢复折叠前百分比(不低于 min); 折叠态的相邻分隔条拖出或按方向键先恢复再调整; **面板/分隔条可单独禁用**(`SetDisabled`, 与组级叠加): 相邻任一面板禁用则分隔条不可拖/不可聚焦/不画抓手, 双击与 Enter 一起失效 | resizable.tsx + react-resizable-panels v4(方向键 5%、双击复位) + 第八节 157 |
| **sidebar**: 展开 16rem(256)/ 图标栏 3rem(48), floating/inset 收起宽度 = 48+16+2 = 66(面板 50); Header/Footer = p-2 + gap-2, Group = p-2, 组间 gap-2; 菜单按钮 h-8 text-sm(sm h-7 text-xs / lg h-12), 选中 = bg-sidebar-accent + 加粗; outline 变体 = bg-background + 1px sidebar-border(悬停边框转 accent); 徽章/动作钮贴右(right-1), 动作钮 20×20、`showOnHover` 只在悬停时显示(选中只换图标色, 不显示动作); 子菜单 mx-3.5 + 1px 竖线 + px-2.5, 子项 h-7; **有子菜单的条目右侧有 chevron(展开转 90°), 点击整行开合(200ms 高度过渡)**; **自定义内容槽 `Content()`**: 返回横向布局容器(子项垂直居中、间距 8)替代默认图标 + 文字, 用来放团队切换器 / 用户卡(头像 + 两行文字 + 尾部图标), 内容占按钮内边距盒(四周 8, SizeLg 可用高 32), 点内容任意位置等同点整行; 折叠成图标栏时内容整体隐藏、回落居中图标, 徽章 / 动作 / 子菜单 chevron 仍画在内容之上; **icon 折叠**: 菜单项压成 32×32 只留居中图标, 分组标签/子菜单/徽章/动作/chevron 隐藏(点图标不切换子菜单), 悬停菜单项弹右侧 tooltip(delay 0); **offcanvas 折叠**: 面板整体滑出视野(gap 256→0), 内容不缩窄; 宽度过渡 200ms(Ctrl+B 或触发钮/rail); inset 变体 = 外层 sidebar 底色 + 主内容区 m-2(收起态靠侧栏一侧再加 8)圆角卡片; rail = 内缘 16px 热区, 悬停出 2px sidebar-border 线, 点击开合; **加载骨架行**(`SidebarMenuSkeleton`): 32 高、16px 图标块 + 16 高文字条(宽度按 50~90% 随机, 可配), 2s 不透明脉冲, 图标栏只留图标块 | sidebar.tsx(radix-nova) + 第八节 158 |
| slider = **纯自绘**(普通 Element, 不用原生 SliderBar——其滑块按钮 BkInfo 残留绘制压不住, 见第八节 25):轨道 h-1 bg-muted + 已完成区间 bg-primary + 滑块 size-3 border-ring bg-white(字面量 white),滑块热区 hover / 拖动中 / focus-visible 显示 ring-3; **值用数组表达**(长度 = 滑块数量: 1 个普通、2 个范围、3 个以上多滑块), 单滑块区间从值域下限的几何位置画到滑块、多滑块画首尾之间; 相邻滑块间距受 `minStepsBetweenThumbs` 约束 | slider.tsx + 第八节 144 |
| rating 星级评分 = **纯自绘**(普通 Element): lucide 描边星 + 同色**实心多边形**叠画(星形左右对称, 半星沿 x=12 中轴线闭合), 空星描边 = `muted-foreground/50`、实心/半星 = `primary`; 每颗星左半 = i+0.5(半星模式)或 i+1、右半 = i+1, 星间空隙算前一颗星右端, 星星区左右留白与 Fill 拉宽后的空区不响应; 悬停预览、点击提交, **再次点击当前值归 0(allowClear 默认开, `WithRatingAllowClear(false)` 关)**, 清零后指针没动不恢复悬停预览; 只读仅展示、禁用 opacity-50 且不可聚焦; 整块一个焦点元素, ←/↓ 减一档、→/↑ 加一档、Home/End 两端(到端点不循环), 键盘改值立即触发 OnChange 并画 focus-visible 环(环带只围星星区, 不用 `p.FocusFrame` 的元素整矩形), `WithRatingKeyboard(false)` 把方向键交回 xcgui 的焦点切换; 键盘处理挂窗口级(同第八节 152), 嵌套布局里的 Tab 边界见第八节 157; **尺寸档** `RatingSmall/Medium/Large`(星边长 15/20/25, 自然宽高按它算, 只在构造时给); **文案展现** `WithRatingLabels([]string)` 在星星区右侧画 ceil(当前值或悬停预览)-1 对应的文案, 半星按 ceil 取上一档, 值为 0 不画; `OnHoverChange(fn)` 在预览变化时回调(-1 = 离开/清除); **自定义图标** `WithRatingIcons(outline, full, half)` 三态成套(半星须沿 x=12 闭合), 悬停那颗星放大 1.1 倍(走运行时 `xui.HoverItem`, 命中矩形不变); `OnFocus` / `OnBlur` / `OnKeyDown(vk)` 透出焦点与按键事件(键盘关闭时按键仍转发), `Blur()` 把焦点交还宿主窗口 | 社区 rating 通行语义(shadcn 无官方组件) + Ant Design Rate |
| slider 元素沿轨道方向比可见轨道多 18(两端各 9 = 滑块半径 6 + ring 3, 见第八节 26); 水平 `cx` / 垂直 `cy` 是**可见轨道长度**; **滑块两端对齐 = Base UI 的 `thumbAlignment="edge"`(默认, 对齐 slider.tsx 的设置)**: 值在 min/max 时滑块的**边缘**贴轨道端点(两端各内缩半个滑块), 不再溢出轨道; `WithSliderThumbAlignment(SliderThumbCenter)` 回到"中心贴端点"的旧语义; 垂直默认轨道 160(radix `min-h-40`), 值从下往上 | slider.tsx 的 `thumbAlignment="edge"` + Base UI Slider 的 `thumbAlignment` + 第八节 144 |
| slider 交互全自实现:点击跳转(按在滑块上不跳值、按轨道把最近滑块跳过去)+ LButtonDown 起 `XEle_SetCapture` 拖拽 + MouseStay/MouseLeave 自跟踪 hover(拖完移开光环即消失, 与 shadcn 一致)+ 方向键(水平 ←→ / 垂直 ↑↓; 连续 ±5%、有 step 时一步)/**Shift+方向键与 PageUp·PageDown 走 largeStep**(默认 step×10、连续时为值域一半, `WithSliderLargeStep` 覆盖)/Home/End; `inverted` 反转取值方向; 禁用 = `SetDisabled`(鼠标与键盘一起关), **轨道/已完成区间/滑块逐层乘 50%**(上游是 Control 整体 opacity-50); `OnValuesChange` / `OnValuesCommit` 对应 onValueChange / onValueCommit | Base UI Slider 的 `largeStep` + 第八节 144 |
| tabs 列表 rounded-lg p-[3px] h-8 bg-muted,标签等宽 rounded-md,未选 text-foreground/60、选中 bg-background(暗色 `bg-input/30 + border-input`, 否则白色卡片在暗色列表上变成一块更黑的方块);line 变体透明列表 + **gap-1** + 底边 h-0.5 下划线(换行时贴**当前行**底边);标签 text-sm **font-medium(500)≈中文常规粗细,勿用 Bold(700)**(实测对比);行内图标 size-4 + gap-1.5 + `has-data-[icon=inline-start]:pl-1`;单标签禁用 = 文字/图标 50% 预混 + 不响应点击/方向键;focus-visible 环画在内部焦点标签上(整块列表一个 Tab 站点, ←/→/↑/↓ + Home/End + Enter/Space, 见第八节 155) | tabs.tsx + 第八节 155 |
| **tabs 可否决切换与无选中态**: `OnValueChangeVeto(func(value string) bool)` 在选中值落地**之前**询问, 任一返回 false 即取消这次切换 —— 鼠标点击、方向键(automatic 模式)与 Enter/空格(manual 模式)是同一条路径, 程序化 `SetActive` / `SetActiveValue` 不经过否决(同 Dialog 的 `OnClosing` 口径); 无选中 = `WithTabsActive(-1)` / `SetActive(-1)` / `ClearActive()`, 没有高亮标签、`BindPanel` 关联的面板全部隐藏、值回调收到空串, 键盘从第一个可用标签起进入 | Base UI Tabs 的 `value=null` + `onValueChange` 的 `eventDetails.cancel()` |
| **select 只读与触发区文案**: `WithSelectReadOnly` 的弹层仍可打开、条目仍可高亮浏览, 但选中不落值也不发 `OnChange`(只把弹层关掉), 触发区不置灰 —— 与 Checkbox / Radio 的 readOnly 同语义, 区别于 `SetDisabled`(灰、不可聚焦、不可展开); `WithSelectValueText(fn)` 只改**触发区**文字(加前缀/单位/多字段拼接), 弹层条目显示各自的 `Text`; 没有格式化时 `Text` 为空回落 `Value`(触发区与量宽一致) | Base UI Select Root 的 `readOnly` + `<Select.Value>` 传函数 |
| **select 弹层定位与 typeahead**: 默认 **item-aligned**(盖住触发区、选中项正对触发区); `WithSelectAlignItem(false)` 改成常规锚定, 位置由 `WithSelectSide`(默认 bottom) / `WithSelectAlign`(默认 center) / `WithSelectSideOffset`(默认 4) / `WithSelectAlignOffset`(默认 0) 决定, 翻转/夹工作区几何与 Popover / Menu 共用。弹层打开时键入可打印字符(A-Z / 0-9 / 小键盘 / 空格续接)按**标签前缀**跳转: 750ms 会话窗口, 从当前高亮后一位环形查找(跳过禁用), 同字符连按在匹配项间循环(列表里有 llama 这类同首双字母时按前缀增长); ESC / 关闭清空会话 | Base UI Select 的 Positioner props(`alignItemWithTrigger` / `side` / `align` / `sideOffset` / `alignOffset`)+ 内部 useTypeahead(resetMs 750) |
| **select 多选 / 标签 / 搜索**: `WithSelectMultiple` 多选 = 有序 `values`、触发区 chips(可点 × 单个移除, 搜索词为空时 Backspace 删末尾, 放不下或超过 `WithSelectMaxTagCount` 折叠 `+N`)、点击 / Enter / Space 切换且弹层保持打开、选中项右侧 Check, `WithSelectMaxCount(n)` 达到上限后未选项按禁用态展示且不可选(已选项仍可取消), 回调 `OnSelect / OnDeselect / OnChangeItems`(单选保留 `OnChange(item)`); `WithSelectTags` 标签 = 多选 + 搜索输入未匹配文本时下拉末尾出现同文本新建行(点击 / 回车创建为自定义标签, `OnChangeItems` 同步); `WithSelectSearch` 单选框默认关、多选 / 标签默认开: 触发区叠透明原生 Edit(输入法 / 选区 / 粘贴原生), 弹层 `newPopoverPanelEx(..., activate=false)` 非激活不抢 Edit 焦点, 输入即过滤(默认按 Text 与 Value 不区分大小写包含, `WithSelectOptionFilterProp` 限定字段 / `WithSelectFilter` 自定义 / `WithSelectFilterOff` 关闭 / `WithSelectFilterSort` 组内稳定排序), `OnSearch(query)` 只在键入变化时回调, 过滤到 0 条显示空态行(高 40 居中 muted, `WithSelectNotFound` 可配), 多选 / 标签选中后清空搜索词; 标签片段可按 `WithSelectTokenSeparators` / `WithSelectTokenize` 自动拆分批量选中 / 创建; 关闭弹层清空搜索词还原显示 | Ant Design select-cn + Base UI Select 语义; 搜索输入复用 Combobox 输入形态的透明 Edit 与宿主窗口外点关闭 |

| tooltip = bg-foreground rounded-md px-3 py-1.5 text-xs text-background + size-2.5 旋转方块箭头(**只画露在气泡外的三角**, 见第八节 89/156),延迟 0、移出后 300ms 内跳过延迟;四方向(side)+ align + sideOffset, 放不下自动翻对侧并夹进工作区;内容可带右侧快捷键块(Kbd, 此时 pr 收到 6);键盘焦点进入也显示, 鼠标点击产生的焦点不显示;窗口为异型透明,气泡外真透明 | tooltip.tsx + 第八节 156 |
| select 触发区 h-8 rounded-lg border-input **bg-transparent(放卡上 = Card 色)** + 右侧 chevron-down 用 **text-muted-foreground 全色**(非前景半透明);触发区对滚轮无响应(`EnableEvent_XE_MOUSEWHEEL(false)`);弹层 = **默认 item-aligned 定位**(盖住触发元素, 选中项正对触发位置, select.tsx `position="item-aligned"`), `WithSelectAlignItem(false)` 改常规锚定(side/align/sideOffset/alignOffset);弹层条目 = p-1 容器 + 条目 h-7(28) rounded-md hover:bg-accent + 选中项右侧 Check 图标 + 打开时自动高亮选中项;可打印字符按标签前缀跳转(typeahead);ring-1 描边画在 `XE_PAINT_END`(内缩 1px, 见第八节 30);内容高度自适应(≤10 项不出滚动条);**弹层不做进场淡入**(上游是 fade-in-0 100ms, 整窗 alpha 在这个异型窗上会概率性冻结 → 弹层看不见还吞点击, 见第八节 30/69);**aria-invalid** = 红边框 + ring-3 destructive/20(暗色 /40), 见上表 | select.tsx(base-nova) + combobox.go(弹层接管路线见第八节 30) |
| menu 弹层 = **阴影弹窗**(rounded-lg 由阴影窗 nAngeleSize 逐像素画出 + shadow-md 投影, 官方 DrawMenu 同款, 见第八节 36/64) + bg-popover + ring-1 ring-foreground/10(内缩 1px); **p-1 = 菜单 SetBorderSize(4)**(默认 3); 进场**不做动画**(与原生菜单一致, 弹出即全内容 —— 整窗 alpha 会透出背景文字、只淡内容会先出一帧空白面板, 两种都闪, 见 99; 位移/缩放会崩, 见 64); 条目 h-7(28) rounded-md px-1.5, hover/focus bg-accent + 文字变 accent-foreground; destructive 红字 + hover bg-destructive/10(dark /20); disabled 文字 50% alpha 不响应; **前置图标 `MenuIcon`**(16px, left-6, 文字从 28 起, 同 shadcn 条目内联 SVG); 勾选/单选选中项右侧 Check 图标(right-2 size-4), **未选中也保留右侧 24(pr-8)**, 单选组内互斥; 分组标签 text-xs muted; 分隔栏 1px bg-border **全宽**(-mx-1; 原生槽高仅 4px, shadcn my-1 的 9px 不可达, 已知差异); 快捷键右对齐 text-xs muted; `MenuInset` 对普通条目 / `Label` / `Sub` 都可用(pl-7, 文字左缘 28); 弹层宽 = `Width(w)` 显式指定, 否则 max(触发区宽, 128)(shadcn `w-(--radix-dropdown-menu-trigger-width) min-w-32`); 无触发区的右键菜单 = 内容自适应 + 128 下限; 子菜单 = 内容自适应 + min-w-96; **所有条目宽度按自绘字体显式算**(原生菜单字体与自绘 14px 不一致, 留自然宽会裁长文本, 见第八节 99); **右键触发区 `NewContextMenu`** = 窗口级右键事件 + 触发区矩形命中(含子元素), `SetEnabled` / `OnOpenChange` | dropdown-menu.tsx + context-menu.tsx + menu.go(原生菜单皮肤, 见第八节 36/64/99) |
| table 表头 = h-10(40) px-2, 文字 foreground, 只有一条 1px 底边(border);数据行 = p-2 + text-sm(36), 行 `border-b`, **最后一行不画**;行悬浮 `hover:bg-muted/50`, 选中 `data-[state=selected]:bg-muted`;表体无外框/无圆角/无纵向网格线(外框交给 Card), 容器 `overflow-x-auto`, `caption-bottom text-sm`;自适应列宽按**元素当前宽度**算, 由组件订阅元素尺寸事件自愈(见第八节 60) | table.tsx + table.go(原生 List 接管路线见第八节 40) |
| **data table 列头**: 可排序(或可隐藏)列的表头**点击弹菜单**(升序 / 降序 / 隐藏), 不平铺直接排序;菜单**锚定在该列表头正下方**(按下后拖到别处松开也不会跟鼠标跑, 见 174);升序降序是 `Menu.Check` 勾选项, **再点当前项 = 取消排序**(保留"升→降→取消"的能力), 平局保持原顺序;图标随状态 `arrow-up-down`(muted)/`arrow-up`/`arrow-down`;排序或筛选变化都**回到第一页**(autoResetPageIndex);**Shift+点击表头** = 直接把该列加入/循环多列排序(升 → 降 → 取消), 不弹菜单, 次键箭头后有次序数字(2、3…);菜单本身固定单列排序;可交互表头有**悬停 / 按下底色**, 且可**拖拽表头列换位**(4px 起判, 目标边界画主色竖线; 顺序在列显隐之间保留, 见 176) | shadcn data-table 的 `DataTableColumnHeader`(ArrowUpDown/ArrowUp/ArrowDown + EyeOff)+ TanStack 默认 `enableSortingRemoval` / `autoResetPageIndex`;多列排序与列拖拽是 TanStack sorting/columnOrder 的桌面交互形态 |
| **data table 分面筛选**: 配了 `DataColumn.FilterOptions` 的列在工具栏多一个触发区(`⊕ 列名`), 点开是 **Popover + Command 面板** —— 顶部可搜索选项、条目左侧勾选框右侧**当前行数**、**点一项不关闭**(可连续多选)、列表底部"分割线 + 清除筛选"(点它只清选择, 面板不关);触发区右侧用**胶囊**列出已选(最多两个, 3 个起收敛成"N 个已选"), 有选中时壳铺 `secondary`、无选中是描边;列内多选是 **OR**、列间是 **AND**, 与关键字筛选叠加, 值比较是单元格**原始文本**相等;关键字或分面生效时工具栏出现"重置"(文字 + X)。工具栏顺序 = 定宽筛选框 → 分面触发区 → 重置 → 剩余空间 → 视图(输入框定宽, 触发区左缘固定, 胶囊只向右长) | tasks 示例的 `DataTableFacetedFilter`(Popover + Command 多选 + 已选 badge + 计数 + Clear filters 行) |
| **data table 空态文案**: `WithDataTableEmptyText(s)` / `SetEmptyText` 覆盖内置的两句(无数据"暂无数据"、筛选无命中"没有匹配的数据"); 设置后两种空态共用这一句(对应官方示例的 "No results.") | tasks 示例的 `emptyMessage` |
| **data table 筛选/分页**: 顶部输入即过滤(不区分大小写、子串匹配; 默认匹配所有列, 可用 `WithDataTableFilterColumns` 限定); 页脚 = 总行数(筛选中显示"筛选出 x / y 行") + 每页行数下拉(默认 10) + "第 x / y 页" + 首页/上一页/下一页/末页(到端点禁用); 改每页行数默认回第一页, `WithDataTableKeepPageOnResize` 开启后按旧页首行换算新页码并夹取(排序 / 筛选仍回首页); 行点击在无勾选模式下沿用 Table 的原生单选, `OnRowClick` 回传**原始数据**下标(勾选模式下改为组件自己命中并吞掉按下消息, 见 8.170) | tasks 示例的 DataTablePagination / DataTableToolbar; 行点击回调是本组件库扩展 |
| **data table 单元格文字色**: `DataColumn.TextColor(cell)` 按值给**普通列**(未设 `Render`)上色, 取色发生在原生单元格模板创建 / 滚动复用时(回调里只有 Row / Col / Text 可用, 要随悬停 / 选中换色得改自绘); 自绘列直接在自己的 `Render` 里按 `DataCell.Hover` / `DataCell.Selected` 取色 | tasks 示例的金额 / 状态着色 |
| **data table 单元格真实控件**: `DataColumn.Cell` 把该列换成真实控件(内部按列生成 List 项模板: 每列一个宿主 layout, 控件挂在宿主下随行滚动); 每可见行一个实例、滚动复用, 每次复用都按新行同步; 控件列**自动只读**, 点击由控件自己消费(`OnCellClick` 不触发); 内置工厂 `SwitchCell` / `SelectCell` / `CheckboxCell` / `ComboboxCell` / `DatePickerCell` / `RatingCell` / `InputCell` / `TimePickerCell` / `ColorPickerCell` / `ButtonCell`(开关 / 下拉 / 复选 / 可搜索下拉 / 日期 / 评分 / 常显输入框 / 时间 / 颜色 / 单按钮); 徽章 / 图标文字 / 按值上色这类纯展示内容仍用 `Render` + `PaintBadgeCell` / `PaintIconTextCell` 自绘 —— 真实控件有焦点 / 键盘 / 弹层, 代价是每行一个元素; 会"铺满自身矩形"的控件通过 `TableCell.Backdrop` 跟随行底色(悬浮 / 勾选不露白块); 可交互的格子不要用"画外观 + OnCellClick 模拟" | shadcn 的"表格内 Switch / Select 单元格"; 展示用绘制、交互用控件 |
| **data table 单元格控件选型(输入框与按钮)**: 同是文本, "偶尔改一列"用 `WithDataTableEditing` 的双击原地编辑(全表共享一个输入框), "常显可编辑"才用 `InputCell`(每可见行一个原生 Edit, 几百行以上的大表不要用); `InputCell` 的 `onChange` **每敲一个字**就回调, 回调里只改数据 —— 在里面 `SetCellValue` / `Refresh` 会重建行、销毁正在输入的控件(焦点与光标每次按键都丢), 要重算排序 / 筛选请攒到输入结束之后; 同值 Sync 不重写, 刷新不会清掉输入框里的文字。行操作列只有**一个**动作时用 `ButtonCell`(默认 sm + outline; 焦点环 / Tab / Enter / 禁用态都是真的), 两三个动作用 `ButtonGroupCell`(每行一排真实按钮, 各自变体 / 图标 / 回调); 行操作不要自绘成"假按钮" —— 悬停 / 按压 / 焦点 / 键盘 / 禁用这些状态自己画不全, 而控件只为可见行创建, 并不费多少元素 | tasks 的 DataTableRowActions 是自绘图标钮; 本库用真实控件换完整的交互状态 |
| **data table 行勾选**: 最左勾选列 `w-8` 居中复选框; 表头复选框**普通点击 = 整页全选**(全选 / 不确定两态), **Shift+点击 = 整个筛选结果跨页全选/清空**(`SelectAllFiltered` / `AllFilteredSelected`); 勾选状态按原始行下标保存, 翻页 / 排序 / 筛选都不丢; 勾选行整行铺 `bg-muted`, 与 hover(`bg-muted/50`)叠色; **双击行内复选框 = 两次点击**(勾→取消 / 取消→勾, 第二次由 `LButtonDBClick` 补切并吞掉, 不进入编辑); 有勾选时页脚把总行数换成"已选 x / y 行"(y = 筛选后行数, x 统计全部筛选结果而不只是当前页) | tasks 示例的 DataTableRowSelection / TanStack 的 getIsAllPageRowsSelected + getFilteredSelectedRowModel; 跨页全选对应 selectAllRows 口径; 双击语义同 Tree 勾选框(见第八节 170) |
| **data table 虚拟滚动**(`WithDataTableVirtualScroll`): 一次展示全部筛选结果(不翻页); 表头复选框普通点击与 Shift+点击都 = 全部筛选结果(虚拟滚动没有"当前页"); 页脚只留总行数 / 已选统计, `SetPage` / `PageCount` / `OnPageChange` 不生效; 排序 / 筛选 / 换数据回到顶部(autoResetPageIndex 的等价语义), 勾选 / 编辑 / 列显隐 / 分面筛选与分页一致; 大数据量的排序 / 筛选仍在 Go 侧按全部行计算 | 本库扩展(shadcn 的虚拟滚动由 TanStack 组合, 无对应组件); 底层是原生 List 虚表 |
| **data table 列显隐**: 工具栏右侧"视图"钮(图标 + 文字、outline 8 高)弹 `Menu.Check` 列清单, 逐列勾选即显隐; 至少保留一列; 隐藏列的内容仍参与排序与关键字筛选 | tasks 示例的 DataTableViewOptions |
| **data table 富单元格**: `DataColumn.Render(p, DataCell)` 自绘徽章 / 状态图标 / 优先级等**纯展示**内容, 该列**不写原生文本**; 行操作按钮用 `ButtonCell` / `ButtonGroupCell`(真实控件), 不要自绘; 一格要分多个热区(标签 / 链接 / 迷你图点选)时用 `OnCellClickAt` 拿单元格矩形与点击点 | tasks 示例 columns.tsx 的 cell 渲染函数 |
| **data table 数值编辑**: `DataColumn.EditNumeric` = 输入过程只保留数字 / 最多一个小数点 / 开头负号, 提交时至少一位数字才落盘(空 / 只有符号不写回); 加载原值时不做过滤(带格式的旧值不会被静默改写) | 金额 / 数量列 |
| **data table 固定选项编辑**: `DataColumn.EditOptions` 非空时**单击**弹选择菜单(当前值带勾), 选中立即提交, **不出现文本输入框**; 空 = 普通文本编辑, `ReadOnly` 优先; 菜单**等左键松开后**再打开(避开这次点击的松开 — 底部行菜单向上翻时会直接点掉第一项), 锚定在单元格下方; 双击固定选项列不再进入文本编辑 | shadcn tasks 的状态/优先级是 Badge + 行操作菜单; 本库把枚举列的内联编辑收敛成选择菜单 |
| tree 行高 32(h-8), 视觉矩形左右内缩 4(mx-1), 圆角 rounded-md(6);行悬浮/选中都 bg-accent(同 select/menu 条目);每级缩进 16(size-4), 祖先层级画 1px 参考线(border 色);chevron size-4 text-muted-foreground, 收起朝右/展开朝下(= rotate-90 两态), 叶节点不画但留空槽位(文字全树对齐);条目文字 text-sm foreground;**勾选模式**(`WithTreeCheckable`, 构造选项): chevron 后 16px 复选框(与文字间距 4); 父节点全选 = primary 底 + primary-foreground 勾, 部分 = primary 底 + 减号半选, 未选 = border-input 空心(暗色 input/30 底); 点复选框只切勾选、不改变原生单选行(同 8.170 的吞消息), 双击复选框 = 两次切换(先勾后取消或相反)且吞掉原生展开/收起, 点父节点级联全部后代、祖先按直接子项聚合; `Checked/SetChecked/CheckedKeys/OnCheckChange`, `CheckedKeys` 为前序快照且包含全选的父节点; 半选父节点点一下落到全选, 再点取消整棵;shadcn 无官方 tree, 语义为社区通行实现 + 本组件库令牌 | shadcn 无官方 tree, 语义为社区通行实现; 原生 Tree 接管路线见第八节 42 |
| **tree-select 弹层树**: 行 28 高(同 Select 条目), 每级缩进 16, chevron 槽 / 复选框 / 节点图标都是 16 的槽位、槽间 4, 叶子留空 chevron 槽位(标题全树对齐); 不画缩进参考线(那是 `tree` 组件的语义); 点 chevron 展开 / 收起(只读也可), 点标题 = 单选选中关闭 / 普通多选切换 / 复选切换, `WithTreeSelectExpandAction(Click)` 下有子节点的标题只展开, `DoubleClick` 下单击仍选中、双击展开(单选首次点击即关闭); **复选级联**: 父勾选级联全部可选叶子(禁用节点整棵子树不参与, `DisableCheckbox` 只禁自己、后代照常参与), 子项变化回算父级全选 / 半选 / 未选, 没有可选叶子的父级置灰, 待加载分支保持未选且让祖先不能算全选; **值 = 已选叶子集合(树序)**, `ShowParent`(默认)/ `ShowChild` / `ShowAll` 只改 chips 回填; `CheckStrictly` 下每个节点独立、值可含父节点; `maxCount` 按值计数(级联 = 叶子数), 达上限后不可再选的节点按禁用态渲染、键盘跳过, 勾选父级会超限时整次不生效(取消总是允许); **搜索**: 默认同时匹配 Title 与 Value(antd 默认只匹配 value, 本库不照搬), 过滤保留命中节点及其祖先并全部展开, 禁用子树不命中, 被过滤隐藏的已选值保留; 切换值后默认清空搜索词(`autoClearSearchValue`)并回到搜索前的展开集(搜索中勾选的节点祖先会展开); **键盘**: 关闭时 ↑↓/Enter/Space 打开; 打开时 ↑↓ 移高亮(跳过禁用 / 超限, 到边界停)、← 收起或回父级、→ 展开或进首个子节点、Home/End、Enter/Space 选中 / 切换 / 展开不可选节点(键盘 Enter 选中不受 ExpandAction 影响, 同 antd)、Esc 关闭(搜索词非空先清词)、Backspace 删末尾 chip; 搜索形态 ←→ 交给 Edit 文本光标; 非搜索形态可打印字符 typeahead | tree-select-cn(Ant Design, 只借交互语义) + Select / Cascader 的既有口径 |
| pagination 入口居中(justify-center), 页码 32 方形(ghost / 当前页 outline), 上一页/下一页 = chevron(size-4)+文字, 到边界按禁用画(50% 透明且不响应鼠标), 页数 >7 折叠成 首/末页 + 当前页±1 + 省略号(不可点);本实现用**恒定 7 槽位**(见第八节 53);三种形态 = 完整 / 简洁(只有页码) / 仅导航(只有上一页下一页, 配"每页行数"选择器), 另有只留 chevron(对应文字上的 `hidden sm:block`);**键盘**: 整块一个 Tab 站点, 进入后 ←/→/↑/↓ 在条目间移动(跳过省略号与到边界的导航项)、Home/End 首末、Enter/空格激活, 到端点不循环, 焦点环只画在**当前条目**上且仅键盘获焦时出现(见第八节 152/153); 尺寸档 default 32 / sm 28(`WithPaginationSize`)、对齐 start / center / end(`WithPaginationAlign`, 窄容器夹左缘)、紧凑折叠 5 槽(`WithPaginationCompact`, 页数 > 5 时槽位恒定) | pagination.tsx + 第八节 53/152/153 |
| steps 步骤条 = 横向等宽列(圆点居中、标题/说明在下方)或竖向固定行高(圆点在左、文字在右), 四态(已完成 = 主色实心圆 + 对勾、进行中 = 主色环 + 主色编号、未达 = 边框环 + 弱化编号、出错 = 破坏色实心 + X), 已完成段连接线取主色、指向出错步的连接线转破坏色; 状态按 `current` 推导, `StepItem.Status` 可单步覆盖; `StepItem.Percent`(1..100) 在进行中圆点上画主色进度弧(连接线不重复表达进度); `StepItem.Icon` 非空时圆点里画该图标(见 `xui.Painter.Icon`, 支持 `icons.IconXxx` / path / 整段 SVG), 四态都画它、代替序号/对勾/X, 状态只由圆点与连接线颜色区分(同 Ant Design / Element Plus 的 step icon 口径); **默认只有已完成步可点回**, 当前/未达步不响应鼠标(不给"点了没反应"的悬停暗示), `WithStepsClickable` 放开任意非禁用非当前步、`StepItem.Disabled` 单步禁用但保留显示与键盘浏览; `WithStepsSize(StepsSmall)` 用独立几何/字号表(圆点 20、标题 18/说明 14), `WithStepsInitial(n)` 只偏移显示编号; 整块一个 Tab 站点, ←/→/↑/↓ 在**所有步骤**间移动焦点(未达步可只读浏览, 光标可见)、Home/End 首末、Enter/空格激活可点的聚焦步; **按任意键即切键盘焦点态**, 鼠标点过后直接按方向键也能立刻看到焦点环(否则内部焦点在动、画面不动, 用户会认为键盘失效); 焦点环画在圆点外侧(元素四周预留 3px); 环/圆点用两层实心 `FillEllipse`(同 ColorPicker), 挖洞用 `SetBackdrop` 指定宿主底色(默认 `Card`) | 社区 stepper 通行语义 + Ant Design Steps(shadcn 无官方组件) |
| timeline 时间轴 = 每项一个 LayoutEle(内容槽) + 条目自绘轴线/节点: 轴线 2px `border`; 竖向 start 轴线在左、内容在右, end 轴线在右、内容右对齐, alternate 轴线居中、左右交替(第一条在左); 水平 start 轴线在顶、内容在下, end 轴线在底、内容在上, alternate 轴线居中、上下交替(第一条在上), 各条等分容器宽度; 水平条目高 = 内容高 + 上下内边距, 全部等于共享轴线推出的一条总高, 尺寸变化时实测重排; 竖向圆点对齐条目**第一个可见子项**的垂直中心, 条目间距 = 非末条的底部内边距(24, `WithTimelineGap`), 轴线画满内边距跨过间距; 节点默认实心圆点 10px `primary` + 7px 宿主底色光环, `TimelineOutlined` 改空心环, icon = 16px 自定义图标, loading = 16px 运行时旋转指示器; 节点色支持 primary / destructive / muted 与自定义主题色函数, 图标与加载态同样取节点色; 内置时间(text-xs muted)/标题(text-sm medium)/说明(text-sm muted 单行省略)三个 Label, 也可继续往条目里加 Label / Item / Card; **首条不画上游线、末条不画下游线**; 轴线/节点每帧用宿主底色擦除(默认 `Card`, `WithTimelineBackdrop`/`SetBackdrop` 跟随宿主) | 社区 timeline 通行语义 + Ant Design Timeline(shadcn 无官方组件) |
| collapsible: 根容器竖向流(触发区 + 内容区); 触发区是普通按钮(可绑定任意 Button), 点击切换, 展开态走 Button 的 aria-expanded 视觉(bg-muted); 内容收起时隐藏且不占布局, 展开时高度按内容自撑; 用户切换可经 `OnOpenChangeVeto(func(open bool) bool)` 否决(Base UI Root 的 `eventDetails.cancel()`), 程序化 `SetOpen` 不经过; **本实现**展开/收起带 200ms 高度过渡, 收起动画结束后才隐藏内容(radix presence 语义) | collapsible.tsx + Base UI Collapsible Root + radix CollapsibleContent 的 `--radix-collapsible-content-height` 动画示例 + 第八节 97 |
| tooltip 绑定元素自身有弹层(如 NativeComboBox)时, 弹层打开要主动调 `HideTooltip(hEle)`——弹层窗口接管鼠标后触发元素收不到 MouseLeave | tooltip.go / combobox.go |
| scroll area: 页面/长内容滚动用 `ui.ScrollArea`(原生 LayoutFrame 载体, 见第八节 66): **只做纵向**(内容区恒铺满视口宽); 滚动条**鼠标移入容器才显示、离开淡出**(同 radix 的 `type=hover`, 150ms; 用元素透明度实现, 不改变布局宽度)、10px 轨道 + 8px 圆头滑块(`rounded-full bg-border`)、轨道透明; 滑块悬停**不换色**; **`WithScrollAreaScrollbarAlways` 改成常显**(对应 `type="always"`, 元素 alpha 拉满、不挂悬停判定, 内容不足时仍由原生自动隐藏); 滚轮悬停任意子元素都滚动(原生控件如 List 自吃 —— 嵌套滚动常态); 该规格统一在 `scrollbar.go` 的 `styleScrollBar` + `showScrollBarOnHover`, Table / Tree / NativeComboBox 弹层 / 多行 Input 同用(**滑块配色与容器不同**: 这四个载体在原版里是浏览器原生滚动条, 用"前景色淡化 + 悬停加深", 见第八节 21) | scroll-area.tsx(w-2.5 p-px `rounded-full bg-border`; `ScrollBar` 的 `orientation`/显隐策略 —— 本实现只做纵向, 见"已知差异"表) |
| **disabled:opacity-50 是组级透明**:组件自绘的**形状**(壳体/轨道/勾/滑块/圆点)**逐层各乘 50%**(`ScaleAlpha`, 见第八节 61);**按钮文字/图标用"前景色×卡片色对半混"预混后绘制**(等于整组 50% 合成; 亮色页上禁用实心钮白字仍=255, 暗色下才会正确变暗);不要直接给文字加 alpha —— 文字叠在已半透明的壳体上会二次透出按钮底色。复选框/单选框的标签保持原色, 输入框禁用文字同样预混后交给原生 Edit。radio 的 Label 不跟随禁用 | button/checkbox/radio/tabs/switch/slider/input.tsx |
| **input 内嵌附加件**(input-group): 前置图标 size-4(16) / 前后缀文字(muted, 与输入同字号) / 清除钮(×)与密码显隐钮(眼睛) size-6(24) 幽灵钮 + 圆角 radius-5 + hover:bg-accent / 计数 `n/max` text-xs(12), 超上限变 destructive; 全部**自绘在壳体内部**, 不建子元素(子元素会被原生 Edit 的绘制盖住), 文字区左右内边距按附加件实际宽度算(`syncPadding`), 内容为空或未悬停 / 未聚焦时清除钮不画但**留位**(打字过程中文字不左右跳; 显隐与焦点环同口径) | input-group 示例 + 第八节 78/79 |
| **input group 复合 addon**: addon 内容可以是多个控件(图标 + 文字 + 按钮 + Kbd); 含按钮的 inline addon 整体向容器边缘外扩 5(-0.3rem), 只含 Kbd 外扩 2(-0.15rem), **每个 addon 只外扩一次**(不按按钮个数累加); InputGroupButton 的 xs/sm/icon-xs/icon-sm 只改高度(24/28), 字号固定 text-sm; 下拉菜单按钮默认 icon-xs, 点击弹出菜单(原生模态); **点 inline addon 的文字/图标/空白区 = 聚焦输入框**(按钮子项是独立命中目标, 保持自己的点击语义), 与浏览器里点 `<label>` 侧的内容一致 | input-group.tsx 的 addon cva(has-[>button]:ml/-mr、has-[>kbd])+ InputGroupButton size + `InputGroupAddon.onClick` 的 `querySelector('input').focus()`; 见第八节 165 |
| input 步进器: 右侧 −/+ 内嵌按钮(size-6) + ↑/↓ 键 ±1 步 + 回车提交 + 失焦校正; 输入过程中允许任意文本(含负号/小数点), 只有步进/回车/失焦才解析 —— 超出值域夹取、不在刻度上吸附到最近刻度、解析失败回退最近一次有效值; 步长小数位决定显示精度(0.1 → "1.2", 不出现浮点尾巴); 到边界时对应按钮画成不可点 | 社区通行 stepper 语义(shadcn 无官方 stepper), 见 78 |
| input 密码遮挡沿用浏览器口径: 遮挡符是**实心圆点 (U+25CF)**, 明文/密文切换后焦点与光标留在末尾 | input.tsx(type=password) + 第八节 79 |
| **input 长度硬上限**: `WithMaxLength(n)` 按**字符数**截断(中文算 1), 覆盖打字、粘贴与输入法上屏; 单行保留原插入符位置(最多挪到截断点), 多行回末尾; `SetValue` 程序化写入同样受约束(原生 `SetText` 不派发变更事件, 见第八节 209); 与 `WithCounter` 配套时计数照旧显示, 只是超不过上限 | 原生 `<input maxLength>` 语义; 截断实现见第八节 209 |
| dialog 面板 = w-full sm:max-w-sm(384) rounded-xl bg-popover p-4 gap-4 + ring-1 ring-foreground/10(ring 画在面板矩形**外侧** 1px, 直接描面板矩形会被遮罩灰吞掉, 见第八节 33);标题 text-base(16)/描述 text-sm(14) muted,header gap-2 | dialog.tsx |
| dialog 关闭钮 = 幽灵图标钮 size-7(28×28) top-2 right-2(X 图标 size-4);页脚 -mx-4 -mb-4 贴面板左右与底边、border-t、bg-muted/50、p-4、gap-2、右对齐(只有下两角随圆角) | dialog.tsx |
| dialog 遮罩 bg-black/10(固定黑色,不随主题;**只铺 Body 区, 不铺阴影窗口的阴影带**——铺上去会把窗口自身投影再压暗 10%, 四角最明显;**backdrop-blur-xs 已实现**——物理像素抓窗快照(PrintWindow 不缩放, DIB 必须给物理尺寸)+融合降采样+半分辨率盒式模糊+成对平均放大+BkM 图片填充,见第八节 47) | dialog.tsx(语义权威) + 第八节 47 条 6/10 |
| dialog 打开时焦点进第一个可聚焦控件,Tab/Shift+Tab 在对话框内循环(焦点陷阱),ESC / 点击遮罩 / 关闭钮关闭;标题/描述按面板宽折行(量高见第八节 90),`WithDialogScroll` 让内容区滚动、头部与页脚固定 | radix dialog 语义 |
| **dialog 开合状态**: `OnOpenChange(func(bool))` 覆盖 Show / Hide / SetOpen / ESC / 点遮罩 / 关闭钮 / Close 全部路径(同一状态不重复通知), `SetOpen(bool)` 是受控入口; `WithDialogDismissOutside`(Base UI 的 `disablePointerDismissal` 取反)与 `WithDialogEscClose` 各自开关遮罩 / ESC 关闭; `OnClosing(func() bool)` 在关闭前询问, 任一返回 false 即拦下(未保存内容提醒), 程序化 `Hide` / `SetOpen(false)` 不经过否决; `WithDialogInitialFocus` / `WithDialogFinalFocus` 指定打开与关闭后的落点(Dialog 默认首项、AlertDialog 固定 Cancel; 关闭后不指定时还焦点给下层模态) | Base UI Dialog Root 的 `open` / `onOpenChange` / `disablePointerDismissal` / `closeOnEscape` + Popup 的 `initialFocus` / `finalFocus` |
| **弹层开合回调统一形态**: `Select.OnOpenChange`(打开后 true; ESC / 失焦 / 点外部 / Close 统一经弹层 `OnHide` 通知 false)、`Menu.OnOpenChange`(true 在弹出前、false 在关闭后 —— 原生菜单 Popup 是阻塞的, 只描述"这一次弹出"), 与 Popover / HoverCard / ScreenPopup / ContextMenu / Dialog 同名同义 | Base UI 各 Root 的 `onOpenChange` |
| alert-dialog 面板 = max-w-xs(320;default 在 <640 断点也是 320,桌面 384) rounded-xl bg-popover p-4 gap-4 + ring-1 ring-foreground/10;标题 text-base(行高 24)、描述 text-sm muted,header gap-1.5(6);**没有右上角关闭钮** | alert-dialog.tsx(radix-nova) |
| alert-dialog 头部:default 左对齐;sm 居中(grid + place-items-center);media = size-10(40) rounded-md bg-muted + size-6 图标,destructive 用 bg-destructive/10 text-destructive(暗色 /20);default+media 时 media 与文本并排(media 跨两行、gap-x-4),sm+media 时 media 堆在标题上方(mb-2) | alert-dialog.tsx |
| alert-dialog 页脚 = 与 dialog 相同的 -mx-4 -mb-4 帯;default 右对齐一行,sm 是 grid-cols-2 两个等宽按钮;Action 默认 primary、Cancel 默认 outline(可改变体) | alert-dialog.tsx |
| alert-dialog 交互:点遮罩**不关闭**(radix onInteractOutside preventDefault),ESC 关闭,打开时焦点强制落在 Cancel(radix onOpenAutoFocus),Cancel/Action 点击后关闭;Tab 焦点陷阱 | radix alert-dialog 语义 |
| 多层模态(对话框里再开 AlertDialog):同一宿主窗口维护打开顺序的模态栈,**只有栈顶**响应 ESC / Tab / 遮罩点击;后打开的弹层 z 序更高,关闭上层后焦点还给下层最近聚焦的控件 | 本组件库实现(radix 用嵌套 portal + 各层 DismissableLayer,语义一致) |
| **中文 500 字重 ≈ 常规**: Label 默认常规、按钮文字常规(用粗体字形实现 500 会明显偏粗); 标签比描述"看着粗"是**颜色**差(foreground 近黑 vs muted 灰), 实测笔画同宽 | label.tsx 500 + 实测像素 |
| 令牌表 nova 预设 neutral 色板(oklch 已换算 hex) | index.css :root/.dark |
| **字体单位**: xcgui 字体 size 是 pt 不是 px, FontHandle 统一按 px×0.75 换算(14px→11pt); 按 px 直接当 pt 会让全局文字放大 1.33× | font.go(见第八节 31) |
| calendar 卡片 = **bg-background**(上游 calendar 根就是这个底色 + `p-2`, 没有 popover 的 ring 皮肤; 弹层里用 `WithCalendarFlat` 免双层底色); 格子 = `--cell-size` 方格(设计值 `--spacing(7)` = 28) + rounded-md(6); **默认尺寸 212×256 = 设计基准 1:1**(格子 28 / 字号 = 主题默认字号), 且所有几何(内边距/格子/标题/星期行/页脚/字号)都按**元素宽度等比缩放**, 高度决定 6 行之间的行距(多余空间均摊) —— 元素拉大时内容一起变大, 不会只剩空白; 想要更大的格子用 `WithCalendarCellSize(px)` 显式指定 —— 格子按 px 固定、内边距/字号/标题随 px/28 等比放大, 宽度只决定左右留白(整块居中; `cx` 传 0 时组件自己按 `NaturalWidth()` 算宽); 元素比自然宽还窄时**整块退回按宽度等比缩放**(否则会出现"格子没变大、只有字变大"); 反过来说, **要让日历跟着容器宽一起长就别配格子尺寸** —— 那类场景让宽度驱动(格子/字号一起等比放大)才不会有"网格居中、两边大片留白"的怪样子, 格子尺寸只适合弹层这类宽度固定的场合; 标题行高 = 格高, 年月**两个热区**居中(font-medium + chevron-down, 悬停/展开 bg-accent), 左右各一个 ghost 翻页钮(size-8, hover bg-accent, chevron 16); 星期行 0.8rem muted; **固定 6 行**(月份切换卡片高度不跳, 弹层尺寸恒定); 选中 bg-primary + text-primary-foreground, 今天 bg-accent, 悬停 bg-accent(150ms 过渡), 非本月 text-muted-foreground; 周起始日默认周一(中文习惯), `WithCalendarWeekStart` 可调 | calendar.tsx(react-day-picker v9 的 classNames) + calendar.go |
| calendar 年月下拉 = 点标题热区弹出自绘列表(月 12 项 / 年 = 视图年±50 可配), 面板 bg-popover rounded-md + ring, 行高按"12 行塞满可用高度"自适应(16..26), 当前值右侧 check, 超出可视高度时滚轮滚动 + 2px 细滚动条, 面板内点击=取值、面板外点击=关闭、点另一个标题热区=直接切换; 只改显示月份不动选中日期(react-day-picker `captionLayout="dropdown"` 语义) | react-day-picker 的 dropdown 形态 + calendar.go |
| calendar 禁用日期 = `disabled` matcher(内置禁用过去/未来/周末/日期数组 helper), 禁用格 text-muted-foreground opacity-50, **不可点、无悬停** | react-day-picker 的 `disabled` + `.rdp-disabled` |
| calendar 范围选择(mode="range")= 两次点击落 from/to: 第二次早于起点时**交换两端**(react-day-picker `addToRange`), 完整选中后再点 = 重新开始; 中段铺满格子的 **bg-muted** 色带 + 文字保持 foreground(两端单侧圆角), 两端实心 bg-primary + text-primary-foreground; 起止同一天只画一个实心格; 只落了 from 时未完成区间仅高亮起点; 每次点击都回调 `WithCalendarOnRangeSelect(fn(from, to))`(to 为零 = 未选完); 跨月时色带在两个月块之间不连续(块间有 gap-4, 与上游"每月一张独立表格"一致); **显示月份恒对齐起点**(同上游 `defaultMonth={from}`)—— 区间比可见月数长时终点在窗口外, 翻页可看, 是上游同款行为而非缺陷 | react-day-picker v9 的 range_start/range_middle/range_end modifiers + CalendarDayButton 的 data-range-* |
| calendar 多月并排(numberOfMonths, 1~4)= 翻页按钮在**整块**左右两端(shadcn 的 nav 横跨所有月份), 每个月各有自己的年月下拉; 下拉/翻月只作用于被操作的那个月(整块窗口一起平移); "非本月"按各自月份块判定; **选中/范围端点只画在本月格上** —— 同一天会同时出现在相邻块的 outside 区(如 9 月块的拖尾就是 10 月上旬), 按日期判定会让端点在隔壁块重复高亮(实测: 范围两端 + 隔壁块一份 = "3 个选中"), outside 重复格只画弱化文字; 宽度 = 月数×单月 + 月间距, 高度与单月相同 | calendar.tsx 的 months/month/nav classNames + numberOfMonths; outside 不重复画选中是本实现决策 |
| calendar 周数(showWeekNumber)= 每月左侧一列 ISO 周数(宽 = 一个格子, 列头留空), 行号取**该行里的周一**的 ISOWeek(周一开头的行就是行首; 周日开头的行 +1 天, 否则周日会被算进上一周); 周数列不参与命中; 默认宽度因此比单月多一格(`CalWidthForWeekNumbers`) | react-day-picker `showWeekNumber` + `WeekNumber` 组件(w-(--cell-size)) |
| calendar 预订日期(booked)= `WithCalendarStrike(fn)` 给日期画删除线(helper `CalendarStrikeDates`); **被划线的格子不再叠禁用态的 50% 变淡** —— shadcn booked 示例 = disabled + `opacity-100` 的 line-through, 若照搬"禁用整格 opacity-50", 半透明灰线压半透明灰字等于什么都没画(实测不可见); 划线不影响可点性, 需要同时禁用请再传 `WithCalendarDisabled` | shadcn calendar 的 booked dates 示例(modifiers + modifiersClassNames line-through) |
| calendar 页脚 = 卡片全宽 1px border-t + 上下 6px + 24px 按钮行, 项水平居中、间距 8, **一行放不下自动换行**(高度跟着长); 按钮 ghost 化(muted-foreground → 悬停 bg-accent + accent-foreground), 纯文本项只有文字; 元素未指定高度时启用页脚自动长高 | shadcn calendar 的 footer 示例(含 flex-wrap 的 Presets)+ `WithCalendarPresets` |
| calendar 键盘网格 = 日历根元素是一个 Tab 站点, 进入后维护"焦点日"(初始 = 已选日期 / 今天 / 页首单元): 日粒度 ↑↓←→ 按 7 列移动(跨出可见月份自动翻页, 多月并排时整块平移), PageUp/PageDown 换月(日期不存在时收到月末)、Shift+PageUp/PageDown 换年, Home/End 到行首/行尾, Enter/空格 = 选中焦点日(与点击同一套状态机); 周粒度方向键按整周移动、Home/End 到周首 / 周末; 月 / 季 / 年粒度按网格列 / 行移动、PageUp/Down 翻页(年 / 十年), Enter/空格选中当前单元; 焦点单元用 `focus-visible` 环(3px ring/50, 只在键盘操作后画, 鼠标点击拿到的焦点不画); 隐藏越界日期(`WithCalendarHideOutsideDays`)时空格子不落点; 年月下拉打开时方向键交还面板 | react-day-picker 的 CalendarDayButton 键盘语义 + 第八节 152(方向键必须先挂窗口级 KeyDown) |
| date picker 触发区 = **Button variant="outline"**(不是 Input): h-8(sm h-7) rounded-lg border-input bg-background, 左侧 size-4 calendar 图标 + 文字, hover bg-accent / 文字 accent-foreground; 未选择显示占位符(muted); 弹层 = 自建阴影窗 + Calendar(sideOffset=4, 下方放不下翻上方, 夹在**显示器工作区**内 —— 扣掉任务栏, 见第八节 74); 进场 fade-in 100ms; 选中即回写+关闭+回调, 点外部(弹层失焦)/ESC 关闭; 触发区是 Tab 站点, Enter / 空格 / ↓ 打开弹层, 键盘焦点画 focus-visible 环(3px ring/50), 打开后焦点交给内嵌月历(方向键 / Enter 直接可用), ESC 关闭并归还焦点; `OnOpenChange` 与弹层开合同一口径(打开含编程 `Open` 为 true); **点触发区关闭后 250ms 内不再重开**(弹层 KillFocus 先于触发区 LButtonUp, 否则表现为"点两次才关掉"); aria-invalid 同 Button; 有值且悬停 / 可见焦点 / 弹层打开时右侧显示清除钮(同 Input 清除钮, 可输入形态在日历图标钮左侧; 普通触发区仅键盘焦点算可见焦点, 与焦点环同口径, 鼠标点选日期关层后不残留; 按钮按环宽内缩并随高度缩, sm 28 高为 20px), 点击清空不弹层、焦点留在触发区, 依次回调 `OnChange(零值)` 与 `OnClear`(范围另回调 `OnRangeChange(零值, 零值)`); `WithDatePickerClear(false)` 关闭; `WithDatePickerDisabled` / `SetDisabled` 整控件禁用 | date-picker 文档示例(Button outline + Popover + Calendar) + datepicker.go / popup.go |
| date picker 范围/粒度/格式/预设/可输入 = `WithDatePickerRange`(日 / 周弹层并排两个月, 月 / 季 / 年单网格面板; 第一次点击落起点**保持打开**, 补上终点才关闭; 触发区显示 "起点 - 终点", 未完时只显示起点; `Range()/SetRange/OnRangeChange`)、`WithDatePickerType(DatePickerDate/Week/Month/Quarter/Year)`(周整行选中 ISO 周一并带周数列, 月 3×4 / 季 2×2 / 年 3×4 十年段网格; 回填规范值: 周=周一 / 月=月首 / 季=季首 / 年=1 月 1 日; 默认中文格式 `2026年10月22日` / `2026年第43周` / `2026年10月` / `2026年第4季度` / `2026年`)、`WithDatePickerTodayHighlight(on bool)`(今天 / 当前粒度单元高亮: 日 / 周默认开, 月 / 季 / 年网格默认关; false 关闭日 / 周今天高亮, true 可打开网格高亮)、`WithDatePickerFormat(layouts ...string)`(第一个显示, 其余供可输入解析) / `WithDatePickerFormatFunc(fn)` / `WithDatePickerSeparator(s)`、`WithDatePickerPresets`(相对今天的 `Days/To`、具体日期 `At/AtTo`、函数式 `Fn`) 与 `WithDatePickerFooter(CalendarFooterItem...)`(文本 / 按钮页脚, 自动换行并重算弹层高度)、`WithDatePickerYearRange` / `WithDatePickerDisabledDate`(禁选日期, 周 / 月 / 季 / 年整段首尾都被禁才算禁用) / `WithDatePickerMinDate` / `WithDatePickerMaxDate`(越界禁选 + 翻页按钮到界禁用 + 年月下拉与键盘翻页夹取)、`WithDatePickerSize(SelectSize)`(sm 28 高, 可输入形态 Edit 内边距同步)、`WithDatePickerDefaultMonth`(每次打开重置面板日期) / `SetPickerValue` / `PickerValue`(面板日期) / `OnPanelChange(month, 类型)`(用户翻页 / 下拉 / 换页回调)、`WithDatePickerDefaultOpen` / `WithDatePickerSide` / `WithDatePickerAlign`(显式四方位 + 交叉轴对齐, 自动翻转夹取); **范围空端 / 端点锁定**: `WithDatePickerRangeEmpty(from,to)`(允许逐端留空: 悬停 / 聚焦 / 弹层打开时允许留空且已填的那一端文字后显示小 ×, 点击只清该端不开弹层, 回调 `OnRangeChange` + `OnCalendarChange`; 两端都清空走 `OnChange(零值)` + `OnRangeChange` + `OnClear`; 面板点选只有起点→补终点、只有终点→补起点并归一到 `(所点日期, 终点)`、完整区间→重新开始; 触发区分段绘制, 空端显示淡色占位词「开始日期 / 结束日期」) / `WithDatePickerRangeDisabled(from,to)`(锁定端点: 面板只改另一端, 锁定起点时早于起点的点选忽略、锁定终点时晚于终点的点选忽略、两端都锁定点选不生效, 不交换而是保留锁定端原值; 预设 / 今天页脚仍一次给完整区间) / `OnCalendarChange(fn(from, to, end))`(面板点选 / 键盘选中 / 单端清除时回调, end: 0 起点 / 1 终点; 预设 / 今天页脚 / 程序化不触发); **悬停预览**: `WithDatePickerPreview(true)`(默认关, 悬停日期格 / 粒度单元 / 预设页脚时触发区淡色显示候选值: 单选=悬停日期; 范围已选起点未选终点=`起点 - 悬停格` 归一先后, 完整区间 / 空范围=悬停的单个日期, 预设=预设区间; 移出 / 关闭恢复; 不写 `Value()` / `Text()`、不回调、不写可输入形态 Edit, 可输入形态不预览; 锁定端拒绝的点选不预览; 日期格之间没有死区 —— 行间隙 / 月块间隙 / 周数列按最近一格归属(月 / 季 / 年网格的格间 gap 同样吸附), 指针在格间移动时高亮与预览保持连续不闪烁, 点击与悬停同一套索引); **周数列**: `WithDatePickerShowWeek(on bool)`(弹层月历左侧 ISO 周数列, 未设置时周粒度默认开、其它默认关, false 可关周粒度周数列; 弹层宽度 / 页脚换行按带周数列重算); **可输入形态** `WithDatePickerEditable` = InputGroup: 文字区是原生 Edit(宽度跟触发区走, 见第八节 93), 右侧 ghost 日历钮(32 高 24px / sm 28 高 20px, 与清除钮同样按环宽内缩)打开弹层, 文字构成合法日期即同步选中值并回调(解析失败不回写、不打断键入), Enter/失焦收尾(解析按自定义格式与粒度默认格式, 兼容 `ParseDateText`: 2026-10-22 / 2026年10月22日 / 今天/明天/后天/大后天 / N天后 / N周后), ↓ 键打开弹层; 弹层按上游 Input 示例右对齐 / sideOffset 10 / alignOffset -8; 范围模式不支持可输入(自动退回普通触发区); `OnFocus` / `OnBlur` / `Focus()` / `Blur()`(普通形态落在触发区, 可输入形态落在 Edit) | date-picker 文档的 Range / Input 示例 + calendar 的 Presets 示例 + datepicker.go |
| time picker = 触发区同 date picker(clock 图标 + 按格式渲染的时间 / 占位符; 右侧清除钮 × 有值且悬停 / 键盘聚焦 / 弹层打开时显示, 点 × 清空不弹层、焦点留触发区、只回调 OnClear; sm 28 高; focus-visible ring、Enter / Space / ↓ 开层; 禁用 50% 不可聚焦) + 弹层滚动列(列由 Go 布局决定: `15` / `03` 时列、`04` 分列、`05` 秒列、`PM` 或 12 小时制出上午/下午列; 默认 `15:04` 两列; 每列 64 宽、8 项可见(28×8)、p-1 内边距、列间 8); 载体是**原生 ListBox**(滚动 / 滚轮原生, 点击走元素 LButtonUp + HitTestOffset, 不依赖原生选中项), 条目背景与文字自绘 —— 选中 bg-primary + text-primary-foreground, 悬停 bg-accent(150ms 过渡), 禁用置灰不高亮; 步长只列倍数; disabledTime 按当前时 / 分 / 秒动态禁用(默认置灰, hideDisabledOptions 从列中移除并重建; 空态基准落进禁用集合时顺延到最近可选时 / 分 / 秒, 不把禁用项画成选中, 点其他列也不带出禁用值); 12 小时制 = 12,01..11 + 上午/下午列, 内部仍存 0-23, 文本默认 "下午 03:04"(AM/PM 中文显示 上午/下午); **选择即生效但弹层保持打开**(继续改另一列), 点外部 / ESC 关闭并归还焦点; 双击同一项 / Enter / 可选页脚「关闭」项(`WithTimePickerCloseButton`, 默认关, 与此刻 / 清空同样式, 只关层不提交)关闭并归还焦点; 键盘焦点留在宿主由弹层窗口 OnKeyDown 接管: ↑↓ 换项(跳过禁用)、←→ / Tab 切列、Home / End、Enter 关闭、最后一列 Tab 或 Esc 关闭; 打开时选中项滚到列表中间(行步进 = 项高+1, 见第八节 72); 页脚 = 自定义项 + "此刻" + 旧 Clearable "清空" + 可选"关闭"(都是幽灵项, 自动换行撑高, 此刻设为当前系统时间并回调; 关闭只在 showCloseButton 开启时出现, 点击关闭弹层不暂存值); 悬停预览淡色显示候选不写值(条目行缝归最近一项, 同月历格子 indexAt, 上下移动不闪); changeOnScroll 滚动落稳取视口首项(顶部第一行)写值, 选中项对齐首行, 列尾 6 行空占位 + 底内边距 15 让首尾项都能滚到首行(程序化滚动按落点屏蔽); 滚轮步进可选 `WithTimePickerWheelOneRow()`(默认关: 原生每格 3 行; 开启后拦原生滚动, 每 120 增量走一行); defaultOpenValue 只改无值打开时定位 / 高亮 | shadcn 无官方 time-picker, 语义取社区通行形态(Popover + 滚动列表) + antd TimePicker + timepicker.go |
| toast(sonner) = 默认右下角堆叠(新的在最下), 位置六种: 四角 + `ToastTopCenter`/`ToastBottomCenter`(居中时左右按 Body 居中); 卡宽 356、与内容区边缘 24、卡间距 10; 卡片 bg-popover + border + rounded-lg + shadow-md, 内边距 16, 图标 20(与文字间距 10), 标题 13px font-medium / 描述 13px 可折行, 动作按钮 h-26 bg-muted hover:bg-accent, **关闭按钮默认隐藏**(同 shadcn 的 sonner), 显示时在右上角; 类型(success/error/warning/info)默认只改图标与图标色, `WithToastRichColors()`(或单条 `ToastOptions.RichColors`)开启 sonner 的 richColors: 卡面/描边/标题描述文字按类型上色(亮/暗两套色值); 自动关闭 **4s**、**悬停任一条暂停全部倒计时**、超出可见条数(默认 3)移除最旧; **两条以上折叠堆叠**(Base UI 的 stacked viewport): 最前一条(最新)贴边保持原尺寸, 后面每层中心水平对齐、向堆叠方向各多露 12px(`--peek`)、逐层缩放 0.9/0.8…(下限 0.5), 被完全盖住的区域不画内容; 鼠标进入**整组**(判定用整组并集矩形, 缝隙也算, 免得展开/收起抖动)则展开成平铺(间距 10)并同时暂停全部倒计时, 离开收起; 展开/收起与增删卡片后的归位都是 **180ms 的矩形过渡**(`xui.PresenceOnce`, 每次都用新键, 中途反向会从当前矩形接着走), **只有已经收在折叠位上的后排卡片**不画内容(缝里只剩 16 的内边距), 展开/收起过渡途中照常画 —— 内容裁在卡片边缘, 展开时就是随卡片长大逐步露出来; 判据是"目标折叠 + 元素矩形正好等于折叠目标尺寸"这种当前状态, 不依赖任何到位回调; 进场淡入 + 从堆叠方向滑入 12px(200ms), 退场淡出 + 向侧边(居中时向上/下)滑出 24px(180ms); 类型快捷入口 `Success/Error/Warning/Info`, `Duration < 0` = 常驻 | sonner 默认值(宽度/offset/gap/4s/pauseTimers/visibleToasts=3) + shadcn 的 sonner.tsx(theme 交给令牌; 不传 closeButton) + 第八节 75 |

| item = 容器 rounded-md + border-transparent、text-sm;default gap-4(16) + p-4(16),sm gap-2.5(10) + px-4(16)/py-3(12);variants = 透明 / border-border / bg-muted/50;中间行 = Media + Content(吃剩余宽) + Actions,Header/Footer 占整宽;Media icon = size-8(32) rounded-sm border bg-muted + 16 图标,Content gap-1(4);**Header/Footer 的 justify-between 用 `xui.ItemWeight` 撑开第一个子项**(布局没有 justify-between);动作之间用 Item 的行间距,不是上游 gap-2 | item.tsx + item.go(Content 宽度见第八节 104) |
| breadcrumb = 列表 text-sm muted-foreground、桌面间距 sm:gap-2.5(10)、flex-wrap;条目内 gap-1.5(6);当前页 foreground;分隔符 chevron size-3.5(14),也可用文字(`NewBreadcrumbSeparatorText`,按字号量宽);省略号 size-9(36) 居中 size-4 图标,可点击(悬停 Accent 底、键盘焦点环、Enter/空格);链接 hover 过渡到前景色 | breadcrumb.tsx(base-nova) + breadcrumb.go(文本自绘的原因见第八节 105) |
| kbd = h-5(20) min-w-5(20) rounded-sm bg-muted px-1 text-xs font-medium muted-foreground,宽度随文字;KbdGroup 间距 gap-1(4) | kbd.tsx |
| skeleton = **bg-muted**(base-nova)rounded-md + animate-pulse 2s(1 → 0.5 → 1);脉冲相位由 `xui.Pulse` 提供,不自己起定时器;默认主题里 Muted 与 Accent 同值, 自定义主题里按 Muted 走才是上游口径 | skeleton.tsx + anim.go |
| **item 列表项**: rounded-md + text-sm, 变体 default 透明 / outline 1px border / muted `bg-muted/50`; 尺寸档 default(gap 16 + p 16) / sm(gap 10 + px 16 py 12) / **xs(gap 8 + px 10 py 8, Content 内间距 0)**; 中间行 = Media + Content(吃剩余宽) + Actions, Header/Footer 整宽; icon 媒体块 = 32 方形底板 + 16 图标, xs 档按 `Item.MediaSize()` 缩到 24(`WithItemMediaSize`); 行高随内容自撑, 内容区宽度由尺寸事件按行内实测宽锁 Fixed(第八节 104) | item.tsx(base-nova) + 第八节 103/104 |
| spinner = Loader2 size-4(16) animate-spin 1s/圈;相位由 `xui.Spin` 提供;图标可用 `WithSpinnerIcon` 换掉(仍整圈旋转) | spinner.tsx + anim.go |
| toggle = inline-flex items-center gap-1(4) rounded-lg text-sm font-medium;default 透明底, hover 与按下/选中**都是** bg-muted + text-foreground;outline 加 border-input, hover 同样 bg-muted;尺寸 h-8 min-w-8 px-2.5(default)/ h-7 min-w-7 text-[0.8rem](sm)/ h-9 min-w-9(lg), 图标 16(sm 14);focus-visible border-ring + ring-3 ring-ring/50;aria-invalid 红边框 + 红环;disabled opacity-50 | toggle.tsx(base-nova) |
| toggle group = 横向 flex w-fit、默认 spacing=2(8px);spacing=0 时条目 px-2(图标侧 1.5)、首项只保留左外角、末项只保留右外角(分段控件), outline 的相邻边框合并;纵向 orientation=vertical + items-stretch;单选同组互斥且可全部取消, 多选各自独立;整组 disabled;切换可由 eventDetails.cancel 否决 | toggle-group.tsx(base-nova) |
| popover = bg-popover + 1px ring(foreground/10) + rounded-lg + shadow-md, 默认 w-72(288) + p-4(16), sideOffset=4; 默认点击 trigger 开合, 点外部(失焦)/ESC 关闭, ESC 后焦点回触发区; 下方优先, 放不下自动翻到上方/左右, 并夹在显示器工作区内; **`alignOffset` 在 align 之上沿交叉轴平移**(上下方位正数向右、左右方位正数向下, 口径同 Floating UI 的 `alignmentAxis`), 偏移在摆放之后、夹进工作区之前应用, 贴边时仍会被夹回; 内容高度按子项自撑, 也支持固定高; 进场只淡入。**触发方式**: `WithPopoverTrigger(...)` 多选, 默认 Click(shadcn 口径, 不改成 antd 的 hover 默认); Hover 由宿主窗口级 `MouseMove` 命中触发区(ScrollArea / 嵌套行内的触发区也能响应), 延迟 `WithPopoverMouseEnterDelay`(默认 100ms)打开, 移出触发区与卡片后 `WithPopoverMouseLeaveDelay`(默认 100ms)关闭, 指针移进卡片保持打开(卡片窗口 MouseMove 取消关闭计时、MouseLeave 重新调度, 仍在触发区/卡片上每 120ms 续期); Focus 在触发区 SetFocus 打开, 失焦 120ms 后确认(焦点仍在触发区子树或弹层窗口为前台则保留), 同时配 Click 时鼠标点击产生的焦点交由点击开合、键盘 Tab 仍走 Focus; ContextMenu 在宿主窗口 `RButtonUp` 用触发区矩形命中打开、右键别处收起; Hover / Focus 以不激活方式显示且不做初始聚焦(不抢焦点), 点击内容时才激活面板, 未配 Click 时点击触发区本身不收起; Click / ContextMenu / 程序化 `Open` 仍激活面板并执行 `InitialFocus`; ESC 在宿主聚焦时由宿主窗口 KeyDown 兜底关闭; 宿主窗口 `KillFocus`(切到其它应用)时立即 `requestClose`(延后确认前台不是弹层窗口才关)并置 `skipRestoreFocus`, 切回恢复的 `SetFocus` 不重开, 按 Tab / 点击宿主清标记; 纯 Focus 触发另绑触发区 `LButtonDown`(点空白关层后焦点仍在按钮上也能再点开, 延后到面板失焦结算后再补开)。`WithPopoverDestroyOnHide()` 关闭后立即摘掉面板与内容引用并在下一轮消息销毁旧窗, 下次打开重新执行内容构建回调(默认面板懒建一次复用, 内容变化用 `Refresh`) | popover.tsx(radix-nova) + Base UI Positioner 的 `alignOffset` + Ant Design popover-cn(trigger 多选 / 悬停延时 / destroyOnHidden) |
| hover card = 同 popover 的面板外观但默认 w-64(256) + p-2.5(10) + alignOffset 4; 悬停 trigger 600ms 打开, 移出 trigger/卡片 300ms 关闭; 键盘聚焦触发区立即打开、失焦按 300ms 关; 窗口失焦收起后, 重新激活恢复的焦点不重开卡片; 卡片可交互且**不抢焦点**(非激活窗口), 指针还在卡片上时关闭检查续期; 进场只淡入(不做 zoom/slide) | hover-card.tsx(base-nova) + Base UI PreviewCard 默认 delay 600 / closeDelay 300 |
| avatar = 圆形 sm 24 / default 32 / lg 40; 图片居中裁剪, 无图 fallback bg-muted + muted-foreground(默认 14 / sm 12); AvatarBadge 在右下角(size 8/10/12 + 2px 背景色环 + primary 底, **底色/图标色/直径可覆盖** —— 对应上游 `className="bg-green-600 dark:bg-green-800"` 与 Badge with Icon 的用法; 底色走主题函数, 图标色不指定时按底色亮度自动挑前景/背景色), AvatarGroup 用 `-space-x-2`(负 8)叠放、组内头像带 2px 背景色环, 计数头像同尺寸 | avatar.tsx(radix-nova) + Badge 示例 |
| command = 搜索行 = **InputGroup chip**: 面板 p-1(4) + 行内 p-1(4) 的两层内边距 + 32 高的圆角块(`bg-input/30` 底 + `border-input/30` 描边, 亮色也有底色; 按不透明度叠加而不是把令牌 Mix 进底色 —— 暗色 input 是"白 15%", Mix 会把 alpha 一起插值成不透明而明显偏亮), 块内 size-4 搜索图标(离块左 8) + 6 间距 + 透明输入框(右侧留 10), **没有下边框**; 条目 h-8(32) px-2 rounded-sm, 选中 bg-muted + text-foreground; 分组标签 text-xs muted + p-1; 列表 max-h-288(到底边再留 4); 空状态 py-6 居中; 输入即过滤(可用 `WithCommandFilter` / `SetFilter` 换匹配规则), ↑↓ 循环并跳过禁用, Home/End, Enter 选中, ESC 清空; 选中不自动关闭(CommandDialog 由 Dialog + Command 组合) | command.tsx(cmdk) |
| **combobox** = 三种触发形态: 默认"触发按钮 + 弹层搜索框 + 建议列表"(上游 Popup) / `WithComboboxInput` "输入框即触发层"(上游 Basic, 弹层只列条目, 仅单选) / `WithComboboxEditable` "可编辑组合框"(本库扩展, 见本节末); **打开或清空搜索词时, 键盘高亮落在当前选中项**(与 select 打开即定位选中项一致, 避免勾与 bg-accent 分离、误按 Enter 改值), 输入搜索词后高亮落到第一条匹配项(Enter 直接选中搜索结果; 可用 `WithComboboxAutoHighlight(false)` 关掉, 打字不移动高亮, 由 ↓/Home/End/悬停点亮), 选中项被过滤掉/禁用/没有选中值时回落到第一条, 无匹配时不高亮任何行; 多选取数据顺序里第一个已选中项; **多选可开 `WithComboboxChips`** 用 chips 展示已选项(每枚可点 × 移除, 搜索框为空时退格删末尾, 宽度不够折叠成 `+N`; 上游是换行长高, 本库触发区定高); `WithComboboxClear` 有值且悬停 / 聚焦 / 弹层打开时在右侧显示清除钮替代箭头(点击清空全部并触发 OnChange, 无值或未交互时仍显示箭头; 选中条目后先收起, 再次悬停 / 点击 / 输入出现); 条目显示/搜索用 `SelectItem.Text`, 为空回落到 `Value`(Text ≈ 上游 itemToStringLabel, Value ≈ itemToStringValue); 鼠标悬停/停留即把高亮移到该行, ↑↓/Home/End 在可见条目间循环跳过禁用; 单选选中即关, 多选点击切换并保持打开; **输入框形态(`WithComboboxInput`, 单选)** = 触发区就是原生输入框, 点开/↓ 会全选已选文字(直接打字是替换), 弹层只列条目且不抢焦点、打字即开, 删空文字即清值(判定推迟一轮消息, 见第八节 202), ESC 关列表 / 关闭态 ESC 清值, 关闭后输入框恢复显示标签, 点触发区外收起弹层; **`WithComboboxEditable`(独立选项, 单选, 本库扩展)** = 可编辑组合框: 触发区换成可编辑输入框, 接受任意文字, **打字不搜索、不过滤、也不自动打开列表**; 点右侧箭头或 ↓ 才展开固定选项的全量列表(打开不预亮条目, Enter 留给提交文字; ↓ 再点亮第一项)。文字在 Enter / 失焦 / 点触发区外时提交 —— 与某条目的 Text/Value 精确相等(不区分大小写)时选中该条目, 否则整段文字作为自定义值(Text=Value=文字, OnChange 回传该 SelectItem); 提交空文字 = 清空值, ESC 放弃未提交文字(恢复原值); 与 `WithComboboxInput` 互斥、后写的生效 | command.tsx(cmdk) 的 value 驱动 data-selected + select.tsx(radix) 打开定位 + combobox.tsx(base-nova) 的 chips / clear / autoHighlight; 高亮落点与折叠规则由本库定死 |
| **cascader** = 触发区同 select(路径文字 / 占位符 / 有值悬停 / 键盘聚焦显示清除钮: 右侧箭头切成 ×, 点击清除区清空), 弹层 = popoverPanel + 横向列(每列一个 ScrollArea, 列间 1px border); 点父项在右侧展开下一列, 叶子提交并关闭, `WithCascaderChangeOnSelect` 允许提交任意层级, `WithCascaderExpandOnHover` 悬停只预览列、点击叶子才提交; 打开按已选路径恢复列并滚到高亮, 未选时不预高亮; 强高亮(accent 混前景色实底)只跟当前操作路径, 点另一个父项或方向键移开后旧行立刻恢复, 不会留底色; 鼠标悬停另一项用标准 accent 浅底; 勾只属于选中路径(`changeOnSelect` 有临时值时以临时值为准, 旧值立刻让位); 鼠标移出列表后浅底留在最后停留项(Select 同), 键盘接管时清掉; 键盘 ↑↓ 列内移动(跳过禁用)、→ 进子列、← 回父列、Home/End、Enter 提交/展开; 搜索行在弹层顶部(Command 形态), 输入后列视图换成完整路径平铺结果(祖先 muted / 末段 foreground, 上限 50, 空态"没有找到结果。"), ↑↓/Enter 选结果、Esc 先清词再关弹层; 节点禁用置灰不可展开/提交; `WithCascaderMultiple` 多选 = 行首 16px 自绘复选框(全选 / 半选减号 / 未选 / 禁用), 父级勾选级联全部可选后代(禁用子树不参与聚合), 值始终是叶子路径集合(`Values` / `SetValues` / `OnValuesChange`, 忽略 changeOnSelect), 点复选框或叶子行切换、点父项文字只展开, 勾选后弹层不关; `SHOW_PARENT`(默认)把全选父级收敛为一个父级路径 chip、`SHOW_CHILD` 逐叶子列出, chips 可 × 单个移除、超宽或超 `MaxTagCount` 折叠 "+N", 搜索框为空时 Backspace 移除末枚 chip; 搜索结果行带复选框, 切换时弹层 / 搜索词 / 焦点保持; 空格切换当前行勾选、Enter 展开父项或切换叶子 | cascader-cn(Ant Design, 只借交互语义) + select.tsx / combobox.tsx(base-nova) 的视觉 |
| **tag input**(shadcn 无官方组件, 语义由本库定死): 外壳 = Input 同款 h-8(32) 圆角壳 / 焦点环 / 校验环 / 禁用态;内部是 h-5(20) 的 Badge 胶囊(text-xs、secondary 底 + 右侧 ×)与等高的裸 Edit;胶囊排满一行换行, 外壳按行数自撑(行高 22 / 行距 4 / 上下内边距 5), 输入区不足 48 就整行挪到下一行;回车提交当前段, 输入中遇到分隔符(默认 `,` `，` 换行)立即把前面各段切成标签、最后一段留在输入框;trim 首尾空白、空串忽略、默认精确匹配去重(重复静默忽略), 到上限 / 校验器拒绝时输入文字保留不清空;输入框为空时 Backspace 删末个标签, 非空按原生删字符;点 × 删除对应标签(双击也要命中), 点空白 / 删完都把焦点交回输入框;禁用 = 整组 50% + Edit 关焦点与键盘;`OnChange([]string)` 只由交互触发, 程序化改值不广播;载体是"自绘外壳 + 一个 `SetRectEx` 定位的裸 Edit 子控件", 量高必须延迟到下一轮消息(见第八节 187) | 社区 tag input 通行语义(Enter / 分隔符提交、Backspace 删末个、× 删除) + 本库自定(去重 / 上限 / 校验 / 换行 / 回调边界) + 第八节 187 |
| **status bar**(shadcn 无官方组件, 语义由本库定死): 窗口底部整宽横条 h-7(28) `bg-card` + 顶边 1px `bg-border`, 左右内边距 8、槽间距 2; **左/中/右三槽都返回 LayoutEle, 可放任意控件**, 左右槽各 Weight 1、中槽 Auto(右槽开头一段 Weight 撑子把条目顶到行尾) ⇒ 中槽按**整条**中心对齐(右下抓手占 16 会让它左偏半个抓手宽), 不是"左右剩余空间"的中心; 内置条目 h-5(20) rounded-sm text-xs, 行内图标 12 + gap 4 + 左右内边距 6, 静止透明底 + muted-foreground 字, hover 150ms 过渡到 bg-accent + foreground 字(`xui.Hover`/`Fade`)、按下叠一层 accent/50, 禁用 50% 字色且不响应 hover/点击, active = primary 实心底 + primary-foreground; 点击在 `LButtonUp` 触发, 程序化 `SetText`/`SetIcon` 不触发; 条目与抓手默认绑**朝上**的 Tooltip(可用 `WithStatusBarTooltip` 注入外部管理器), 提示文字为空即解绑; 槽间可用 `NewStatusBarSeparator` 画 12 高 1px 竖线; **尺寸条 = 右下角 16×16 的 NWSE 抓手 + 可选实时尺寸读数**: 抓手是贴窗口右下角的方块(外层套一个整条高的 `LayoutEle`, 用 `SetAlignV(Bottom)` 把它压到底; 条的右侧内边距在抓手启用时收到 0, 否则抓手会被 8 内边距推离窗口角), 线条在方块内再内缩 3; 按住抓手拖改**宿主窗口**大小(不做内容缩放/zoom), 拖动以屏幕**物理**坐标增量 ÷ 窗口 DPI 换算成逻辑像素、抓手上 `SetCapture` 跟手(抓手会随窗口缩放移动, 元素坐标不能当基准), **拖动期间抓手自己的气泡被压住、收手时立即收起**(被捕获的元素收不到 MouseLeave, 不压的话气泡会在缩放中反复冒出并停在旧位置, 见 DESIGN-PITFALLS 188), 最大化态与缩到下限(默认 320×240, 可配)都不动作; 读数是 `W × H` **逻辑像素**, 跟宿主 `WM_SIZE` 实时刷新; 抓手可 `WithStatusBarGrip(false)` / `SetGrip` 关掉, 读数可 `WithStatusBarSizeReadout` / `SetSizeReadout` 开关; 条目是自绘 Element, 不声明焦点(状态栏不占用 Tab 序列) | 桌面状态栏通行形态; 三槽权重与中槽对齐口径、抓手 DPI 换算/下限、尺寸读数、点击与提示边界均由本库定死(无官方 tsx) + 第八节 157/185/186 |
| **message**: MessageGroup = 同一发送者的消息竖排(gap-2 = 8); Message 根 = 页眉 → 正文行 → 页脚(间距 10), 正文行 = 头像槽(按内容量宽、底对齐; 放 `ui.NewAvatar` 即 32 圆头像) + 内容列(吃剩余宽); `align=end` 整行镜像(头像在右、内容列子项右对齐); 页眉/页脚 text-xs(12) medium、muted-foreground、左右内边距 12, **按头像槽缩进到内容列**(有头像时让出"头像 + 行间距", 缩放时随行宽更新), **页眉恒 start 对齐**(上游 header 不随 align 镜像)、页脚 end 时右对齐; **页眉/页脚/头像按需创建**, 没调用的槽不占布局也不留间距; 内容用 ghost 全宽气泡时调 `SetMetaFlush(true)` 把页眉/页脚内边距收成 0(上游 `group-has-data-[variant=ghost]` 的等价); 内容列里的 Fill 子项按列实际宽度锁 Fixed(第八节 101) | message.tsx |
| **bubble**: 根 = 文本气泡 + 可选反应条; 宽按文字量测、上限父级 80%(ghost 恒全宽、无内边距), 圆角 xl; 内容区 px-3(12) py-2(8) text-sm(14) leading-relaxed; **7 变体** = default(primary)/secondary/muted/tinted(primary 淡化)/outline/ghost/destructive(红 10%, 暗色 20%); `WithBubbleOnClick` 时悬停换深一档底色(对应上游把 BubbleContent 渲染成 button/a 的 hover); 反应条 = 高 24 的胶囊(文字 12、muted 底、卡片色 3px 环)叠在底/顶边(压过 6), 默认 end 侧起排、距边 12, 可点击; **本实现是文本气泡** —— 附件/按钮这类富内容作为相邻子项放进 `Message.Content()`, 不要塞进气泡 | bubble.tsx |
| **marker**: 单行 min-h-4(16)、行内 gap-2(8)、text-sm(14) muted-foreground; default 透明; border 底部 1px + pb-2(8); separator 文字居中、两侧各一条 1px 横线(线长吃剩余宽、距文字 4); 行首可放 16px 弱化图标 | marker.tsx |
| **trace**: 列表竖向 gap-1(4)、宽铺满; 行 = [16 图标][标题(吃剩余宽、超宽省略号)][描述(text-xs muted/70)][尾图标], 行内 gap-2(8)、垂直居中; 状态 running = 标题微光扫过, error = 标题/图标 destructive, pending = 60% 不透明; 可点击行悬停文字转前景色(error 保持红), 松开左键回调; 行内子元素要转发悬停/点击(点标题时事件不会冒泡到行); TraceCollapsible = 触发行右侧 chevron 展开转 90°(200ms 高度过渡同 Collapsible), 内容左缩进 24、上间距 6 | trace.tsx + collapsible.tsx |
| **attachment**: rounded-xl border bg-card; 水平 = [媒体][内容(吃剩余宽)][动作], 垂直 = 媒体全宽方形在上、内容与动作在下; 三档尺寸: 媒体 40/32/28、间距 8/10/6、内边距 8/6/4; **五状态**: done 常规、idle 虚线边框、uploading/processing 标题微光、error 红边框 + 媒体红底 + 描述红字; `WithAttachmentOnClick` 整块可点(悬停加深底色, 对应上游 AttachmentTrigger 覆盖层); 动作钮 = ghost icon-xs, 垂直时排在内容下方右侧 | attachment.tsx + button |
| **message scroller**: 根 = 滚动视口 + 悬浮按钮(不占布局); 内容区竖向 gap-8(32, 可改); 条目 = 宽铺满/高自撑, `AddItem(id, scrollAnchor)` 注册; `autoScroll` 默认关, 开启后**只在贴底时**跟随, 任意上滚立即放手、回底重新跟随; **非滚动交互(点击容器内任意位置 / 容器内焦点按 ↑↓、Home/End、PageUp/Down、空格)也算用户接管, 立即取消跟随**(上游可聚焦 viewport 的 click/keydown); 追加内容时若新增轮次(锚点)只有一个 → 把该轮第一个锚点顶到视口顶部、上方保留上一条 peek 64px(流式回复在下方长高时锚点保持不动); 贴底且一次追加多个轮次 → 直接贴底; 前置历史默认把"原第一条"滚回原视口位置(`WithMessageScrollerPreserveOnPrepend(false)` 改为追加口径); 首次落点 defaultScrollPosition = end(默认)/start/last-anchor; 边缘阈值 8px; 浮动按钮离底 16px 居中、200ms 滑入 / 400ms 滑出, 只在对应方向还能滚时出现, 点击 220ms 平滑滚到端点; `ScrollToMessage` 可对齐 start/center/end/nearest; `ScrollState` = {还能向上/还能向下}; `CurrentAnchorID` = 视口顶部所在轮次的锚点; 滚轮 60px/格 | @shadcn/react message-scroller(Provider/Root/Viewport/Content/Item/Button)+ message-scroller.tsx |
| **questionnaire**: 根 = 进度(12/medium/muted)→ 当前题 → 动作行, 题间 gap-16、选项间 gap-8; 每一步只显示一道题(选项 + 可选自由输入), 切题 = 容器 Show/hide 并重排(见第八节 197); 选项行 = 自绘命中区(LayoutEle, 最小高 44, rounded-lg 边框, padding 12/10, 行内 gap 10), 指示器 16(单选圆 / 多选圆角方框, 选中 = primary 底 + 白点/白勾) + 标题 14 medium + 可选描述 14 muted + 快捷键角标 20(mono 10, 右对齐); 悬停叠 muted/50、选中叠 muted、选中边框 primary/40, 校验失败整组红边 + 下方红色错误文案; 单选点行即换选, 多选点击切换; 可选题显示 Skip, 必答题必须作答; 动作行 = Previous / Skip(仅可选题)/ Next / Submit(最后一题), 空文案回落默认; **↑/↓ 在选项间移动**(单选顺带选中, 跳过禁用项), **←/→ 切题**(不校验当前题), **Enter** 在已选/已填写时继续、未作答时触发校验, **Ctrl+Enter** 校验并继续/提交; 自由输入聚焦时字母/数字快捷键让位; 自由输入可带可见 label(`QuestionnaireInput.Label`, 对应官方"placeholder is not a label", 空串不占布局); 自定义校验 `WithQuestionnaireValidate` 在内置必填通过后执行(被跳过的题与禁用题不跑), 返回非空文案即显示该错误; 字母 A-Z / 数字 1-9 快捷键每题独立分配、禁用项不占号、选中不自动前进; 提交只带"有答案且未被跳过"的题(多选按定义顺序、自由输入追加末尾), 跳过的题从答案里排除; 条件题 `SetItemDisabled` 整体移出进度/导航/校验/提交, 进度文案默认 "Question X of Y"(可换); `SetItem` 外部受控跳题不校验 | questionnaire.tsx(base-nova) + @shadcn/react questionnaire 无头原语文档(code / examples) |

| **input 文件形态**(对应 `<input type="file">`): `WithFileInput(dlgOpts...)` = 只读显示 + 右侧"选择文件"文字钮(幽灵底、悬停 accent、高度 22), 点它调系统对话框; 显示文本只取**文件名**(多选 = `首个文件名 +N`), 完整路径在 `Files()` / `OnFilesChange`; 取消不改值; 必填 = 没选文件(`FieldValue()` 返回空串) | 浏览器 file input 的 "Choose file / No file chosen" + 上游 `file:*` 样式 |
| **textarea 行数与拖拽**: `WithTextareaRows(n)` 的最小高度按**实际行高**实时换算(与创建参数的 cy 二选一, rows 优先); `WithTextareaResize()` 在右下角画两条 45° 短线作抓手, 拖动改的是**最小高度**(内容更高时仍自动长高, 等价 CSS min-height + field-sizing-content), 拖动用屏幕物理坐标增量 ÷ 窗口 DPI 换算, 抓手区用斜向调整光标 | 原生 `<textarea rows>` 与默认 resize 手柄 |
| **select 悬停高亮开关**: `WithSelectHighlightOnHover(false)` 时**初始高亮照旧**落在选中项/首项, 键盘也能移动它; 鼠标悬停**不产生任何视觉反馈**(既不搬高亮也不画淡底/描边, 与上游 `highlightItemOnHover=false` 一致); 默认模式悬停会把高亮搬到指针下的条目(见第八节 217) | Base UI Select Root 的 `highlightItemOnHover` |
| **tooltip 可移入与箭头内距**: `WithTipHoverable()` 让气泡窗口去掉 `WS_EX_TRANSPARENT` 接收鼠标 —— 光标从锚点移进气泡时保持显示, 离开气泡才收: 离开确认延迟 200ms, 按锚点/气泡两个矩形判定(见第八节 214); 命中区与可见气泡一致, 不会压进锚点(见第八节 216); `WithTipArrowPadding(px)` 让箭头中心离气泡两端至少这么远(默认 0 = 只保证三角形落在气泡内) | Base UI Tooltip 的 `disableHoverableContent=false` 与 `arrowPadding` |
| **badge 焦点环与校验态**: 可点击徽章(OnClick / NewLinkBadge)进 Tab 链、Enter/空格触发; **aria-invalid 只有 1px destructive 描边**(官方未聚焦不出现环; 与 Input / Textarea / Select 不同); focus-visible 仍画 3px 环, 走"环带 + 内芯"画法(元素最外 3px 是半透明环带, 胶囊底色与 1px 描边画在内缩 3px 的矩形上; 外扩环会被元素裁掉); `WithBadgeInvalid` / `SetInvalid` = 描边 destructive | badge.tsx 的 `focus-visible:ring-[3px]` / `aria-invalid:*` |
| **tabs 选中态过渡与指示条滑动**: 选中项被 `SetDisabled` 禁用时自动落到最近的可用标签(全都禁用则清空选中), 程序化 `SetActive` 仍可选中禁用项; line 变体的下划线/竖条在切换时从旧标签**滑到**新标签(300ms, 对齐 antd ink bar 0.3s; 运行时过渡表驱动), 不在过渡中时每帧跟住当前标签矩形(缩放/换行重排不会落后); default / line 两变体的触发区底色与文字色随选中态淡入淡出(150ms `HoverItem`, 初始与重建由 `SnapHoverItem` 钉到位不播启动动画) | Base UI Tabs 的 disabled fallback + 标签的 `transition-all` + antd ink bar 时长 |
| **switch 滑块位移**: 切换时滑块从一端滑到另一端(150ms, 运行时一次性过渡), 回滚(只读/否决)同样跟着回, 构造时的初始值直接落位不滑动 | switch.tsx 的 thumb `transition-transform` |
| **switch 状态文案 / 加载态 / 点击回调**(借鉴 Ant Design Switch): 文案 `WithSwitchCheckedChildren` / `WithSwitchUnCheckedChildren` 选中在左、未选在右(滑块对侧), 轨道按两侧较宽文案加宽(几何仍按 shadcn 胶囊, 文案 default 11px / sm 10px); 两段文案区在静止态共享中段, 但随 `thumbPos` 反向滑出时始终隔着滑块宽, 不会叠字, 裁剪在各自区域内; 文案与加载图标在禁用 / 加载时按轨道有效底色预混, 不叠 alpha; loading(`WithSwitchLoading` / `SetLoading`) 合并禁交互(点击 / 空格 / `Toggle` / 焦点), 滑块中心 `loader-circle` 用运行时 `Spin` 旋转(关闭加载显式停表), 整体 65%(显式禁用仍 50%), 图标取滑块反色; `OnClick(func(bool))` 与 `OnChange` 分离(先 `OnChange` 后 `OnClick`; 只读 / 否决回滚时 `OnChange` 不触发而 `OnClick` 仍按尝试的目标态触发; 禁用 / 加载与程序化 `SetChecked` / `Toggle` 不触发); `Focus` / `Blur` / `OnFocus` / `OnBlur` 同 Checkbox / Radio, `Focus` 在禁用 / 加载中不动作 | Ant Design Switch 的 checkedChildren / unCheckedChildren / loading / onClick / focus·blur, 视觉按 shadcn switch.tsx |
| **radio group 横向**(本库扩展): `WithRadioGroupHorizontal` / `SetHorizontal` 把条目横排 —— 条目宽按文字量成**固定宽**(横向主轴是宽度, Fill 会让每条独占一行), 换主题时重新量; 上游只有竖向 `grid gap-2` | 本库扩展(上游只有竖向) |
| **radio group 配置式条目与按钮样式**(借鉴 Ant Design Radio): `WithRadioGroupItems` / `AddItems(RadioItem...)` 批量条目; `WithRadioGroupBlock` / `SetBlock` 横向等分并居中(圆形与按钮一致); `WithRadioGroupOptionType(RadioOptionTypeButton)` 把条目绘成相邻无缝的按钮单选框, `WithRadioGroupButtonStyle` 描边/实心、`WithRadioGroupSize` 三档尺寸(只对按钮样式生效); 单独条目用 `WithRadioButton` / `WithRadioButtonStyle` / `WithRadioButtonSize`; 选中值/键盘/只读/否决/禁用/校验/Field 与圆形单选共用一套语义, 只换视觉; `WithRadioDisabled` 与 `RadioItem.Disabled` 等价单条禁用; `Focus` / `Blur` / `OnFocus` / `OnBlur` 补齐焦点方法与回调(视觉不搬 antd 皮肤, 按钮按 shadcn toggle 令牌) | Ant Design Radio.Group 的 options / block / optionType / buttonStyle / size 与 Radio 的 focus / blur, 视觉按 shadcn toggle |
| **card 通栏与窄卡头部**: `FullBleed(cy)` 是**卡片的直接子项**(内容区的左右内边距是元素 padding, 子项逃不出去), 宽度铺满卡片、按创建顺序参与竖排; 卡片头宽度 < 300 时动作列从右上角换到标题下方(容器查询 `@container/card-header` 的等价) | card.tsx 的 `-mx-(--card-spacing)` 与 `@container/card-header` |
| **menu 定位 / 单选组值 / 整菜单禁用**: `Side` / `Align` / `Offset(side, align)` 对应 content 的 side / align / sideOffset / alignOffset(默认 bottom + start + 4), 放不下仍翻对侧再夹工作区; `SetRadioGroupValue(group, value)` / `RadioGroupValue` / `OnRadioGroupChange` 用**条目文本**当组值(菜单是一次性对象, 状态由调用方持有); `SetDisabled(true)` 全部条目按禁用态构建 | Base UI MenuContent 的 side/align/sideOffset/alignOffset + DropdownMenuRadioGroup + Menu Root 的 disabled |
| **table 说明文字与合计行**: `SetCaption(text)` / `SetFooter(cells...)` 是**与表格同父、排在表格之后的兄弟元素**(原生 List 的行区铺满整块客户区, 没有表外横带可画), 合计行 = 数据行高 + border-t + bg-muted/50, 列文本按列定义对齐; 两者同时用时合计行在上、说明在最下(上游 caption 是最后一个子节点) | table.tsx 的 `TableCaption`(caption-bottom)与 `TableFooter` |
| **data table 服务端分页**: `WithDataTableRemote()` 后 rows 就是**当前页**, 本地不再排序/筛选; 总数由 `SetTotalRows` 给, 翻页/改每页行数/排序/筛选都只发 `OnQueryChange(DataTableQuery)` 由调用方去取数; 行回调给的是**页内**下标 | TanStack Table 的 manualPagination / manualSorting / manualFiltering |
| **progress 独立标签与数值**: `NewProgressLabel` / `NewProgressValue(bar, ...)` 把标题与百分比拆成可自由摆放的部件(对应 ProgressLabel / ProgressValue), 数值订阅 Progress 自动刷新, 格式可 `SetFormat` 覆盖 | progress.tsx 的 ProgressLabel / ProgressValue |
| **avatar 图片状态**: `OnImageStatus(func(ok bool))` 在每次换图/改圆半径后回报是否加载成功(注册时立即回调一次), `ImageLoaded()` 读当前状态 | Base UI Avatar.Image 的 `onLoadingStatusChange` |
| **scroll area 滚到元素**: `ScrollTo`(顶对齐) / `ScrollIntoView`(已可见不动, 贴最近边) / `ScrollToCenter`, 只对本容器内容区里的元素有效; 元素矩形是**内容坐标**(滚动只作用于绘制), 直接与视口高度比较即可 | 浏览器 `ScrollIntoView` 的 start / nearest / center |
| **descriptions 字段列表**(借鉴 Ant Design Descriptions): items = 标签 + 内容 + `Span`(跨列 / `DescriptionsSpanFilled` 铺满剩余列), 行分配与 antd `getCalcRows` 同口径(超出本行夹到剩余列、每行末项自动补满); `column` 默认 3; 响应式列数由 `DescriptionsBreakpoint{MinWidth, Column}` 按**容器宽度**取命中最高的断点(不按屏幕断点自动切); `layout` 水平(标签在左) / 垂直(标签在上、内容在下); `bordered` 自绘网格: 标签格 `Muted` 底、单元格 `Border` 分隔线、外框 `RadiusLg`, 水平 2N 子列(标签 1 + 内容 `2*span-1`)、垂直每行先标签行再内容行; 冒号只在无边框形态显示; 三档 `size` 只改留白(标题 small 14); 正文 14/20、按词与 `\n` 折行; 标题 `Label`(Weight 1, 空标题也占位把额外区推到最右) + `Extra()` 槽位(真实控件, 保留自己的焦点与键盘); 标题与额外区都空时整行隐藏并清掉外边距, 重显时写回布局项宽高; 列表体是纯展示(无焦点 / 不拦截鼠标), 宽度或主题变化时重量并通知祖先重排 | Ant Design Descriptions 的 items / column / span(filled) / layout / bordered / colon / size + 本库宽窄断点(见第七节已知差异); 无 shadcn 对应组件 |
| **image 可预览图片**(借鉴 Ant Design Image): 缩略图尺寸 `cx/cy`(0 = 按图比例自动推导, 只给宽时高度随宽度回写)、`ImageFit`(Contain/Cover/Fill)、`WithImageRadius` CPU 物理像素圆角位图、`WithImageBackdrop` 宿主底色; 占位 4 形态(`Skeleton` / `Spinner` / `Progress` + `SetLoading` / `SetProgress`); 来源本地文件 / `image.Image` / 字节(png/jpeg/gif), 失败显示 `ImageOff` + alt 或 `WithImageFallback` 兜底图; 悬停眼睛罩走 `xui.Hover`; 点击打开覆盖宿主窗口 Body 的预览层(每窗口懒创建单实例, 遮罩默认黑 85% 可关/可调, 150ms `Presence` 淡入淡出, 打开注册窗口 `KeyDown` 回调并吞掉全部按键 / 关闭按 id 注销并还原焦点); 缩放默认 1~50、步长 0.5、按钮/键盘/滚轮(光标锚点 ×1.1 每 120)/双击(放大到指针或复位)、缩小到下限平移归零; 旋转 90° 与屏幕轴向翻转由源 NRGBA 重生成位图(无插值损失), 复位回默认; 平移在任意倍率都可拖并实时夹在每轴 `|显示−视口|/2` 内(小图可留在视口留白内, 不回弹); 工具栏底部居中 6+1 动作(复位钮常驻、默认禁用不跳位), 两侧箭头与左上计数仅多图组显示; `ImageGroup` 用显式登记替代 React 上下文, `OnChange(current, prev)` / `OnOpenChange(open, current)` / `OnTransform` | Ant Design Image 的 preview / preview.group / transform 语义 + 桌面本地图片来源; 遮罩模糊 / 自定义节点 / 远程 URL / 触摸 / 回弹不做(见第七节已知差异) |

### 变体/尺寸与上游的映射、已知差异

对照 shadcn 官方源码。**令牌名**要求与 CSS 变量逐字符对应(见 3.1),**组件变体名**是 Go API、不参与批量转译, 允许更直白, 但差异必须记在这里:

| 组件 | 映射 / 实现 | 说明 |
|---|---|---|
| Button variant | `ButtonPrimary` = shadcn 的 `default`(用 primary 色), 另有 `ButtonDefault` 别名 | 上游把这个变体叫 `default`; 其余 secondary/outline/ghost/destructive/link 同名 |
| Button size | `ButtonSizeXs/Sm/Default/Lg` = h-6/h-7/h-8/h-9(24/28/32/36); `ButtonSizeIcon/IconXs/IconSm/IconLg` = size-6/7/8/9 方形 | 与上游 8 档一一对应(实测吻合); 方形档 cx 传 0 即用预设边长; xs/sm/icon-xs/icon-sm 在按钮组内统一成 rounded-lg(见 86) |
| Button 行内图标/触发区态/加载 | `WithButtonLeadingIcon` / `WithButtonTrailingIcon`(对应 `data-icon=inline-start/end`, 间距 4/6、图标侧内边距收窄为 6/8); `WithButtonAlign(ButtonAlignStart/Between)` 对应示例里加在 Button 上的 justify-start / justify-between(整宽触发区文字靠左、尾随图标贴右); `WithButtonRounded` = rounded-full; `WithButtonExpanded` = aria-expanded; `WithButtonHasPopup` = aria-haspopup(按下不下沉); `WithButtonLoading` = LoaderCircleIcon + animate-spin(1s linear); `WithButtonLoadingAtEnd` 放 inline-end 并开启加载态、`WithButtonLoadingIcon` / `WithButtonLoadingColorFunc` 换图标/颜色 | 上游的 `has-data-[icon=...]` / `aria-expanded` / `active:not-aria-[haspopup]` / spinner 示例;Go 侧无 asChild/Slot |
| Button 运行时尺寸 / As Link / 光标 | `SetSize(ButtonSize)` 切高度档(方形档同步宽, 自动宽按钮重新量宽并逐级重排祖先);`NewLinkButton(x,y,cx,cy,text,url,parent,opts...)` + `SetLinkURL/LinkURL`(Link 变体 + 手型 + `ShellExecuteW`);`UsePointerCursor(bool)` 全局把手型光标用于普通可点控件, 禁用控件恒 not-allowed | Tailwind v4 默认 cursor 是箭头(pointer 只在显式 `cursor-pointer` 处); 上游 As Link 用 `asChild` 包 `<a>`, Go 侧由按钮直接调系统打开 |
| ButtonGroup | `NewButtonGroup(hParent, WithButtonGroupOrientation(...))` + `NewButtonGroupText` + `NewButtonGroupSeparator`; 组宽高按内容自撑, 首尾外角、嵌套组 8px 间距 | 对应 button-group.tsx 的 `ButtonGroup/ButtonGroupText/ButtonGroupSeparator`(role=group);不适用部分同下表的 Slot/data-* 钩子 |
| Badge variant | default/secondary/outline/destructive/ghost/link 六档齐全 | 悬停样式恒生效(**shadcn 写作 `[a]:hover:*`, 只有包在链接里才生效**; Go 侧没有链接概念) |
| Badge 悬停 | `ghost` = hover 出 bg-muted, `link` = hover 加下划线 | 下划线手绘(无下划线标志位, 见下方"下划线") |
| **Badge 图标侧内距与链接形态** | 有图标那一侧内距收窄到 6(`has-data-[icon=inline-start/end]:px-1.5`), 另一侧仍是 8(px-2), 内容在不对称的内距之间居中; `NewLinkBadge(x, y, cx, cy, text, url, parent, opts...)` = link 变体 + 手型光标 + 点击用系统默认程序打开 URL(对应官方把 Badge 渲染成 `<a href>` 的示例), `SetLinkURL` 可改目标(空串 = 只留样式, 不再打开) | badge.tsx 的图标内距示例 + 官方 link 示例 |
| Card | `WithCardSize(CardSizeSm)` = `--card-spacing` 4→3(16→12);`WithCardSpacing(px)` / `SetSpacing(px)` 用任意值(16/20/24/32);`card.Footer(0)` 创建内边距跟随尺寸、内容已垂直居中的页脚;`card.TitleSize()` 返回标题字号(16 / sm 14);`card.Image(path)` / `card.ImageData(img)` 创建通栏图片槽(宽度铺满、高度按图片比例随卡宽自适应、贴卡片外缘一侧圆角跟随卡片);`WithCardVariant(CardVariantOutlined/Borderless/Inner)` / `SetVariant` / `Variant`;`WithCardHoverable` / `SetHoverable` / `Hoverable`;`WithCardLoading` / `SetLoading` / `Loading`;`card.Actions(CardAction{Icon,Text,OnClick,Disabled}...)` → `CardActionBar`(`Add`/`SetActions`/`SetText`/`SetIcon`/`SetDisabled`/`Disabled`/`OnAction`);`NewCardMeta(x,y,cx,parent,title,description)` → `AvatarSlot`/`TitleLabel`/`DescriptionLabel`/`SetTitle`/`SetDescription`/`Title`/`Description`;`card.Grid()` → `CardGrid.SetCols`/`Cols`/`Cell(hoverable...)` → `CardGridCell.SetHoverable`/`Hoverable` | 标题字号上游是 `text-base` + `font-medium`, 中文下 500 回落常规 → `NewCardTitle` 用 16 常规(不是粗体); sm 卡片标题要自己 `SetFontSize(card.TitleSize())`(构造器拿不到所属卡片); 页脚内容要放进 `footer.Content()`(那一层才有内边距); 有页脚时内容区底部内距自动归 0(上游 `has-data-[slot=card-footer]:pb-0`); `CardFooter.SetPadding(px)` 可单独调页脚; 图片槽是卡片直接子项, 放在 `ContentStack` 之前才在内容上方; 描边在 `Paint_End` 画(否则被满宽页脚 / 操作组 / 封面盖掉); 页脚 / 操作组 / 封面只在卡片最上 / 最下外缘收圆角(见第八节 257); `CardActionBar`/`CardGrid`/`CardMeta` 复用 `card.go` 同文件, `CardGridCell` 是卡片内竖排容器(内边距四边 = 卡片 spacing), `SetSpacing` 同步格子内距与骨架块; 隐藏 loading 子项会保存 / 写回布局项宽高、外边距与元素矩形(见第八节 256) |
| Collapsible | `NewCollapsible(x, y, cx, cy, parent, WithCollapsibleOpen/Disabled/Duration)` + `Content()` / `ContentStack(space)` + `BindTrigger(*Button)`; 状态 `Open/SetOpen/Toggle/OnOpenChange/OnOpenChangeVeto` | 对应 collapsible.tsx 的 `Collapsible/CollapsibleTrigger/CollapsibleContent`; 根容器固定竖向流(上游根是任意 div); 内容高度带 200ms 过渡(上游只暴露 CSS 变量, 动画要自己加类); `OnOpenChangeVeto` = Base UI Root 的 `onOpenChange` 里 `eventDetails.cancel()`(只拦用户交互); 示例根节点上的 `data-[state=open]:bg-muted` 未内置, 需要时在外面包一层带底色的容器 |
| AspectRatio | `NewAspectRatio(x, y, cx, cy, ratio, parent)` + `SetRatio` / `Ratio` / `Content()` / `ContentStack(space)` | ratio = 宽 / 高; `cy > 0` 或布局项高度声明成 Fill/Weight/Fixed 时由调用方管高度, 比例不生效(同 CSS 宽高都确定时 aspect-ratio 失效); 上游的 `className`(圆角/底色)映射为内容区自绘或元素背景, 组件本身不画任何东西 |
| Alert | `NewAlert(..., WithAlertVariant/WithAlertIcon/WithAlertTitle/WithAlertDescription)` + `Action()`; 标题/描述由组件内部持有 | 对应 alert.tsx 的 `Alert` + `AlertTitle/AlertDescription/AlertAction`; Go 侧是整体自撑高度的组件; 需要自定义文字样式时用 `Title()` / `Description()` 改字体后 `Refresh()`; 动作槽按内容宽(上游固定预留 pr-18=72, 本实现由动作实际宽度缩短文本列) |
| Empty | `NewEmpty(x,y,cx,cy,parent)` + `Header()` / `Content()` / `Body()`;`NewEmptyMedia(parent, icon, WithEmptyMediaVariant(...))`、`NewEmptyTitle`、`NewEmptyDescription` | 对应 empty.tsx 的 `Empty/EmptyHeader/EmptyMedia/EmptyTitle/EmptyDescription/EmptyContent`; media 变体 default/icon, default 用 24 图标、icon 用 40 圆角 bg-muted + 24 图标; Header 最大宽 384(容器可用宽更窄时取整宽), 由 Body 水平居中; 不画边框(上游默认 `border-dashed` 无宽度, 没有可见边框), 需要边框放进 Card; 上游 md:p-12 响应式内边距未做(统一 p-6) |
| Field | `NewField(..., WithFieldOrientation(FieldVertical/FieldHorizontal/FieldResponsive)/WithFieldInvalid/WithFieldDisabled/WithFieldFocusProxy/WithFieldRequired/WithFieldRequiredMessage/WithFieldValidator)` + `Label/Title/Description/Content/Attach/AttachError/SetInvalid/SetErrors/SetDisabled/SetFocusRingProxy/SetOrientation/Horizontal/SetRequired/Required/SetRequiredMessage/AddValidator/Validate/Value/ValidationErrors`;`NewFieldSet/FieldGroup/FieldLegend/FieldSeparator/FieldError`;`FieldGroup.Fields/Validate/Submit`; 整卡可选 `NewFieldChoiceCard` + `Label/Description/Content/Attach/SetActive/Active` | 对应 field.tsx 的 `Field/FieldSet/FieldGroup/FieldLegend/FieldLabel/FieldTitle/FieldDescription/FieldSeparator/FieldError` + `data-invalid`/`data-disabled` 级联; `Attach` 接收 `FieldControl`(`SetFieldState` + `FieldDisabled`), 内置控件均已实现, 自定义控件也可接入; `AttachError` + `SetErrors` 让错误区与校验态同源(见语义表); **必填/校验器/组级校验见语义表**(取值走可选的 `FieldValueProvider`); 字段禁用保留控件原本的单独禁用状态; **响应式取向 / Choice Card 见语义表**; DOM 级 label htmlFor 用 `Label.BindFor/BindToggle`(元素句柄绑定); 横向 `Content` 默认 240 宽(嵌套布局只认 Fixed 宽, 见第八节 101), 用 `xui.ItemWidth` 覆盖; `FieldError` 单条错误默认单行(对 `Labels()` 的 Label 调 `SetAutoWrap()` 可折行), 多条去重并用 "•" 列表 |
| CheckboxGroup | `NewCheckboxGroup(parent, WithCheckboxGroupValues/Disabled/Invalid/Spacing)` + `Add(value,text,opts...)` / `Attach(c,value)` / `SetParent(parentCheckbox)` + `Values/SetValues/SetDisabled/SetInvalid/SetSpacing/SetFocusRingProxy/OnChange` | 对应 Base UI Checkbox 的 `parent`(父项全选/半选/未选三态)与本库补齐的组值; 上游 shadcn 没有 CheckboxGroup 组件, 组值/Attach 是扩展; 组级状态级联到条目, `SetFieldState` 让 Field 也能直接 Attach 整组 |
| Dialog | `NewDialog(hWnd, WithDialogWidth/WithDialogCloseButton/WithDialogScroll/WithDialogDismissOutside/WithDialogEscClose/WithDialogInitialFocus/WithDialogFinalFocus)` + `SetTitle/SetDescription/AddFooter/BindTrigger/BindClose/Content/ScrollArea/Refresh/SetOpen/IsOpen/OnOpenChange/OnClosing` + `Header/Footer/Title/Description` | 对应 dialog.tsx 的 `DialogContent` + `DialogHeader/Title/Description/Footer/Close/Trigger`; **`Header()` / `Footer()` 返回布局容器**, 标题/描述是头部槽的前两个子项, 页脚自定义内容与 `AddFooter` 按钮共存(见语义表「对话框/面板内容槽」); `WithDialogScroll` 对应文档的 Scrollable Content / With Sticky Footer; `OnOpenChange` / `OnClosing`(可否决关闭) / 初始·结束焦点对齐 Base UI Root 与 Popup 的 props; `WithDialogOverlayColor` / `WithDialogOverlayAlpha` 覆盖遮罩(默认黑 10%, Sheet 50%); 缩放动画不做(见第八节 47) |
| Label | `NewLabel` + `SetMuted/SetMedium/SetBold/SetFontSize/SetColorFunc/SetWrap/SetAutoWrap/SetAlignLeft/Center/Right` + `BindFor`(点击聚焦目标, = `htmlFor`) / `BindToggle`(聚焦 + 切换, Choice Card 整块可点) + `SetDisabled/Disabled` + `SetInvalid/Invalid` | 对应 label.tsx 的原生 `<label>` + `peer-disabled:opacity-50`; 上游 `htmlFor` 是字符串 ID, Go 侧以元素句柄绑定; Field 内的标签配色仍由 Field 统一联动 |
| AlertDialog | `NewAlertDialog(hWnd, WithAlertDialogSize/WithAlertDialogTitle/WithAlertDialogDescription/WithAlertDialogMedia/WithAlertDialogMediaImage/WithAlertDialogMediaTone)` + `AddCancel/AddAction/BindTrigger` + `CancelButton/ActionButton/SetMedia/SetMediaImage/SetMediaTone/SetOpen/OnOpenChange` + `Header/Footer/Title/Description` | 对应 alert-dialog.tsx 的 `AlertDialogContent` + `Header/Title/Description/Footer/Media/Action/Cancel/Trigger`; `size` 是枚举 `AlertDialogSizeDefault/Small`; 媒体块由组件自绘(不建子控件), 图标与图片互斥, 图片居中裁剪成圆角矩形(与 Avatar 同一套 CPU 蒙版, 见第八节 213); `AddCancel` 固定 outline、`AddAction` 的变体由调用方给(可用 `CancelButton().SetVariant(ButtonGhost)` 改变体); 头部/页脚内容槽同 Dialog(页脚自定义内容 default 与按钮同行、sm 在按钮行上方); 遮罩配色同 Dialog |
| Separator | `WithSeparatorVertical` 支持垂直 | 上游 `data-vertical:w-px` |
| Tabs | `NewTabsItems` / `TabsItem{Text,Icon,Disabled}`(行内图标与单标签禁用) + `WithTabsDisabledAt` / `SetDisabled` / `SetIcon` / `SetText`; `WithTabsVertical` 垂直(标签堆叠、左对齐、指示条在右侧); `WithTabsWrap` 横向换行(上游没有: 每行均衡、高度随行数增加、line 下划线贴当前行底边); `WithTabsFitContent` 横向按内容宽排列(标签簇贴左、间距 24、总宽随内容收缩并写回 Fixed 宽, line 指示条 = 文字宽); `WithTabsActivation`/`WithTabsManual` 对应 `activationMode`; `WithTabsValues` + `ActiveValue`/`SetActiveValue`/`OnValueChange` 对应受控 value; `BindPanel` 按选中项显隐面板(对应 TabsContent 的显隐); 键盘: 整块一个 Tab 站点, ←/→/↑/↓ + Home/End + Enter·空格(第八节 155) | 上游 `data-[variant=line]:*` / `data-[orientation=vertical]:*` / `activationMode`; 换行、按内容宽排列与 `BindPanel` 是本组件库扩展; `forceMount` 在 Go 侧天然等价(元素常驻, 由 BindPanel 显隐); line 变体的指示条切换带 300ms 滑动(见语义表), 选中态底色 / 文字色 150ms 淡入淡出, 选中项被禁用时自动回退 |
| Tooltip | `Bind` / `BindTip(hEle, text, opts...)` + `WithTipSide`(上/下/左/右, 默认自动) / `WithTipAlign`(start/center/end) / `WithTipOffset`(sideOffset) / `WithTipDelay` / `WithTipShortcut`(内容右侧 Kbd) / `WithTipMaxWidth`; 全局 `SetDelay` / `SetSkipDelay`(默认 0 / 300ms); 受控 `Show` / `Hide` / `IsOpen` | 上游 `side` / `align` / `sideOffset` / `delayDuration` / `skipDelayDuration`; 上游一个 Tooltip 是"一个 trigger + 一个 content", 本组件库是**一个管理器绑定任意多个元素**(每个元素可各自配置方向/延迟), 因为桌面端控件是原生子元素; `TooltipProvider` 的共享延迟语义收进 `SetDelay`/`SetSkipDelay`; `WithTipHoverable()` = `disableHoverableContent=false`(气泡可移入), `WithTipArrowPadding(px)` = 箭头与气泡两端的最小距离 |
| Toggle | `ToggleVariantDefault/Outline`、`ToggleSizeDefault/Sm/Lg` = h-8/h-7/h-9(32/28/36)、`WithTogglePressed/Icon/Invalid/Disabled`、`WithToggleSize/WithToggleVariant` + `SetPressed/SetIcon/SetInvalid/SetDisabled/SetSize/SetVariant/OnChange` | 对应 toggle.tsx 的 variant/size; 尺寸与内距 = default `h-8 px-2.5 gap-1` / sm `h-7 text-[0.8rem]` / lg `h-9`, 图标画布 18/16/18(视觉等价上游 16/14); 悬停与按下同为 `bg-muted`; 组内 spacing=0 时条目 px 收成 8(图标侧 6); 原生 Check 按钮不响应空格/回车, 键盘切换由组件在 KeyDown 里补(与鼠标共用 OnChange); shadow-xs 不绘制(同其他自绘壳体) |
| ToggleGroup | `NewToggleGroup(hParent, WithToggleGroupVariant/Size/Spacing/Multiple/Vertical/Disabled)` + `AddItem(value, text, opts...)` + `Value/SetValue/OnChange/SetSpacing/SetVertical/SetDisabled/Disabled/Vertical/OnValueChangeVeto` | 对应 toggle-group.tsx; 单选(type=single)允许全部取消(radix 语义), 组级 variant/size 覆盖条目自己的同名选项(context.variant || variant); spacing 用逻辑像素(默认 8 = 上游 spacing=2), `WithToggleGroupConnected` = spacing 0; 纵向组(orientation=vertical)条目等宽; 整组 disable 只忽略用户交互, 程序化值仍生效; `OnValueChangeVeto` 对应 Base UI 的 `eventDetails.cancel()` |
| Slider | `WithSliderRange(min,max)` / `WithSliderStep(step)` | 对应 radix 的 min/max/step; 默认仍是 0~100 连续 |
| Progress | `NewProgress(..., WithProgressMin/Max/Indeterminate/IndicatorColor/IndicatorColorFunc/TrackColor/TrackColorFunc/Radius)` + `Min/SetMin/Max/SetMax/Value/SetValue/Percent/SetIndeterminate/SetIndicatorColor(Func)/SetTrackColorFunc/SetRadius/OnChange`; 复合 `NewProgressField(..., WithProgressFieldTitle/Value/Min/Max/Format/Indeterminate/IndicatorColor/TrackColor/Radius)` | 对应 progress.tsx + Base UI Root 的 `value/min/max`(百分比 = (value−min)/(max−min), 支持负值域); **轨道底色与圆角可配**(上游 Track 是独立部件, 可传 className 改 bg-* / rounded-*, Go 侧收敛成 TrackColor + Radius); **值变化时指示器宽度 150ms 过渡**(transition-all, 中途改值从当前宽度续跑); `value=null` 的不确定态用短条往返表达; 默认数值文本 = 四舍五入的百分比, 可用 `WithProgressFieldFormat` 换成 "3 / 5" 这类; 需要自由摆放时用 `NewProgressLabel` / `NewProgressValue(bar, ...)`(对应 ProgressLabel / ProgressValue, 数值自动跟随) |
| NativeComboBox 触发区 | `WithNativeComboBoxSize(NativeComboBoxSizeSm)` = h-7 + `rounded-[min(--radius-md,10px)]` | 对应 select.tsx 的 `data-[size=sm]` |
| Calendar | `WithCalendarSelected/WeekStart/OnSelect` + `WithCalendarFlat`(弹层内嵌不画卡片); 尺寸 `CalWidth/CalHeight`(单月 212×256) + `CalFooterHeight`, 自定义宽度时用 `CalHeightFor(width)` / `CalFooterHeightFor(width)` 配高度(或 cy 传 0 自动); 格子大小 `WithCalendarCellSize(px)`(默认 28, 传 0 恢复跟随宽度; 配了它就用 `cal.NaturalWidth()/NaturalHeight()` 定尺寸, 别用包级 `CalWidth()`) + 实例方法 `NaturalWidth/NaturalHeight`; 键盘网格(方向键 / PageUp·Down / Home·End / Enter)见第四节末; 年月下拉 `WithCalendarYearRange(from,to)`; 禁用 `WithCalendarDisabled(fn)` + `SetDisabled` + helper `CalendarDisableBefore/After/Weekend/Dates/Any`; 划线 `WithCalendarStrike(fn)` + `SetStrike` + `CalendarStrikeDates`; 页脚 `WithCalendarFooter(items...)` / `WithCalendarFooterToday` / `WithCalendarPresets(CalPreset(label,days,to)...)`(预设支持 `CalendarPreset{At,AtTo,Fn}` 具体日期 / 函数式取值) / `AddFooterItem/Button/Text` / `ClearFooter` / `FooterRect`; **范围/多月/周数**: `WithCalendarRange` + `WithCalendarSelectedRange(from,to)` + `WithCalendarOnRangeSelect` + `SelectedRange/SetRange/RangeMode`, `WithCalendarMonths(n)`(1~4), `WithCalendarWeekNumbers(on ...bool)`(显式 true / false, 周粒度默认开), `WithCalendarOnPreview(fn(from, to, ok))`(悬停预览只读通知: 日期格 / 粒度单元传该单元日期, 预设页脚传解析后的区间, 移出或打开年月下拉传 ok=false), `WithCalendarCaptionLabel`(纯文字标题 = captionLayout="label"), `WithCalendarHideOutsideDays`(隐藏越界日期 = showOutsideDays=false); **粒度与边界**: `WithCalendarType(DatePickerDate/Week/Month/Quarter/Year)`(周整行选周一、月/季/年单网格面板, 忽略多月并排)、`WithCalendarMinDate/MaxDate`(越界禁选 + 翻页/下拉/键盘夹取)、`OnViewChange(fn(view))`(用户翻页回调, 程序化 `SetViewDate/SetMonth` 不触发)、`SetViewDate/ViewDate`(页锚点)、`SetSelected/SetRange` 按粒度归一、`WithCalendarTodayHighlight(on bool)`(今天 / 当前单元高亮; 日 / 周默认开, 月 / 季 / 年网格默认关); 尺寸 helper `CalWidthFor(months)` / `CalWidthForWeekNumbers(months)` / `CalHeightForMonths(width,months)` / `CalFooterHeightForMonths` | react-day-picker 的 props(mode/numberOfMonths/showWeekNumber);固定 6 行 + 等比缩放 + 页脚换行 + 粒度网格是本实现决策 |
| DatePicker / TimePicker | `WithDatePickerPlaceholder/Value/Invalid` / `WithTimePickerPlaceholder/Value/Invalid/Clearable` + 运行时 `SetInvalid`; 程序化开关 `Open/Close/IsOpen`; **空态** TimePicker 另有 `SetEmpty/Empty/Clear/OnClear`(弹层底部"清空"只在 `WithTimePickerClearable` 时出现, 清空后触发区回到 muted 占位符、`Text()` 返回空串); DatePicker 另有 `Clear/SetValue/Text/OnOpenChange` + `WithDatePickerOnOpenChange`、`OnClear`/`OnFocus`/`OnBlur`/`Focus()`/`Blur()`；`WithDatePickerClear(on)`(默认 true, 有值且悬停/可见焦点显示清除钮——普通触发区仅键盘焦点算可见焦点, 可输入形态聚焦即算; 用户点击清空回调 `OnChange(零值)` + `OnClear`, 范围另回调 `OnRangeChange(零值, 零值)`; 程序化 `Clear()` 只回调 `OnClear`); **粒度**: `WithDatePickerType(DatePickerDate/Week/Month/Quarter/Year)`(周/月/季/年面板与默认中文格式见第四节末); **范围**: `WithDatePickerRange` + `WithDatePickerRangeValue` + `Range/SetRange/OnRangeChange/RangeMode`(日/周两月并排, 月/季/年单网格); **格式**: `WithDatePickerFormat(layouts...)` / `WithDatePickerFormatFunc(fn)` / `WithDatePickerSeparator(s)`; **预设与页脚**: `WithDatePickerPresets`(相对今天 / `At`·`AtTo` / `Fn`) / `WithDatePickerFooter(CalendarFooterItem...)`; **年份与边界**: `WithDatePickerYearRange` / `WithDatePickerDisabledDate(fn)`(旧名 `WithDatePickerDisabled(fn)` 已更名为 `WithDatePickerDisabledDate`, 空参 `WithDatePickerDisabled()` 表示整控件禁用) / `SetDisabled/Disabled` / `WithDatePickerMinDate/MaxDate`; **尺寸与面板**: `WithDatePickerSize(SelectSize)`(sm 28 高) / `WithDatePickerTodayHighlight(on bool)`(今天 / 当前粒度单元高亮: 日 / 周默认开, 月 / 季 / 年网格默认关) / `WithDatePickerCellSize(px)`(放大弹层月历, 默认 28) / `WithDatePickerDefaultMonth(t)` / `SetPickerValue(t)` / `PickerValue()` / `OnPanelChange(fn(month, 类型))` / `WithDatePickerDefaultOpen` / `WithDatePickerSide` / `WithDatePickerAlign`; **可输入形态**: `WithDatePickerEditable`(可输入触发区, 按自定义格式与粒度默认格式解析并兼容 `ParseDateText(s)`, 输入构成合法日期即回写; 弹层按上游示例右对齐、间距 10、alignOffset -8); **空端 / 端点锁定 / 预览 / 周数列**: `WithDatePickerRangeEmpty(from,to)` / `WithDatePickerRangeDisabled(from,to)` / `OnCalendarChange(fn(from,to,end))` / `WithDatePickerPreview(on)`(悬停预览, 默认关) / `WithDatePickerShowWeek(on)`(周数列, 周粒度默认开) | 选项名带组件前缀(组件同在 package ui); 弹层骨架 `popup.go` 是两个组件的内部实现, 随组件一起拷贝 |
| 校验失败态(aria-invalid) | `WithButtonInvalid` / `WithInputInvalid` / `WithNativeComboBoxInvalid` + 运行时 `SetInvalid(bool)` | 选项名带组件前缀, 因为组件同在 `package ui`(Button/Input/NativeComboBox 三处语义相同); 详见语义表 |
| Input 内嵌附加件 | `WithLeadingIcon` / `WithPrefixText` / `WithSuffixText` / `WithClearButton` / `WithPasswordToggle`(配合 `SetPasswordVisible(bool)` / `PasswordVisible()`) / `WithCounter(max)`; **文件形态** `WithFileInput(dlgOpts...)` / `WithFileInputMulti` / `WithFileInputMaxFiles` + `SetFiles/Files/ClearFiles/OnFilesChange`; **原生 Edit 覆盖** `WithInputSelectColor` / `WithInputCaretWidth` / `WithInputAutoSelect` + `Undo/Redo`; 步进器 `WithStepper(min,max,step)` + `SetNumber/Number/OnStep`(`WithStepperArrows` 换成上下三角 = 原生 number 输入框形态, `WithStepperAutoHide` 让按钮只在悬停/聚焦时出现; 悬停底色/按下保持底色 + 箭头下沉 1px, 与 −/+ 一致) | shadcn 的 input-group 是"输入框 + 兄弟 addon"的复合结构(`InputGroupAddon` 里还能放按钮), 我们是**壳体内部自绘**的简化形态(不建子元素): 前置图标 + 前后缀文字 + 两个 ghost 钮(清除/眼睛) + 计数; 计数放在壳内右侧(上游示例是输入框**下方**右对齐的一行); stepper 上游没有官方组件, 语义取社区通行形态; 显隐切换需重排(见第八节 84) |
| Textarea | `NewTextarea(x, y, cx, cy, parent, opts...)`(`opts` 与 Input 相同, 另加 `WithTextareaRows(n)` / `WithTextareaResize()`) + `SetValue` / `SetRows` / `Refresh`; `cy` = 最小高度(0 = 64) | 对应 textarea.tsx: Input 的多行预设, 上下内边距 8(py-2)、min-h-16 + **field-sizing-content 自动长高**(见第八节 166); 行数取原生 Edit 的显示行数, 所以换行/缩放/换字体都对得上; 内容永远装得下 → 不挂滚动条; 需要固定高度或溢出滚动条时用 `Input` + `WithMultiline`(高度写在创建参数里) |
| Mentions | `NewMentions(x,y,cx,cy,parent, WithMentionsItems/Value/Placeholder/NotFound/Prefix/Split/Filter/FilterOff/ValidateSearch/Placement/AutoSize/Rows/MaxRows/AutoFocus/Clear/Loading/Invalid/Disabled/ReadOnly/OnChange/OnSearch/OnSelect/OnClear/OnFocus/OnBlur/OnOpenChange/OnPressEnter)` + 运行时 `Value/SetValue/Items/SetItems/SetLoading/Open/Close/IsOpen/SetPlaceholder/SetInvalid/Invalid/SetDisabled/Disabled/SetReadOnly/ReadOnly/OnChange/OnSearch/OnSelect/OnClear/OnFocus/OnBlur/OnOpenChange/OnPressEnter/Focus/Blur/FieldValue/SetFieldState/FieldDisabled`; `MentionsItem{Value,Label,Disabled}`、`MentionsEntity{Prefix,Value}`、`ParseMentions(text, prefixes, split)` | 对应 antd Mentions 的交互语义(不搬视觉): 默认 `prefix="@"`、`split=" "`(rc-mentions 源码缺省, 选中后带空格)、默认过滤按 Value 不区分大小写包含; `OnSearch` 用于异步候选; 弹层非激活锚定前缀行; 光标落在已有提及词内部时整词替换到词尾(rc 只替换到光标会残留旧名字); 默认 32 高用上下内边距 5(6 时内容 34 会让单行也常驻滚动条, 见第八节 250); 加载行图标 `xui.Spin` 旋转; 形态变体 / 尺寸 / 样式钩子 / JSX Option / ReactNode 内容 / warning / `allowClear` 配置对象 / `getPopupContainer` 等 React 专属属性不做; 多行 Enter 的 KeyDown 消费需同时吞 WM_CHAR 换行(见第八节 248) |
| Input Group | `NewInputGroup(..., WithInputGroupInvalid/Disabled)` + `Addon(InputGroupInlineStart/InlineEnd/BlockStart/BlockEnd)` + `Input/Textarea/Search` + `AttachControl(hEle)`/`Controls()`; addon 内容 `Text` / `Icon` / `Button` / `IconButton` / `Kbd` / `Spinner` / `MenuButton(text, icon, build)` / `Content()`; `SetInvalid/SetDisabled/Focus` | 对应 input-group.tsx 的 `InputGroup/InputGroupAddon/InputGroupButton/InputGroupInput/InputGroupTextarea`: 按钮默认 ghost + xs、字号跟正文、圆角按 InputGroupButton 语义(147); 一个 addon 可放多个控件, 外扩量按 addon 整体算(165); 点 inline addon 的非按钮区聚焦输入框(对 `InputGroupAddon.onClick`); **`AttachControl` 让外部控件吃到容器的焦点环判断 / Focus 落点 / 禁用态**(对应 `data-slot=input-group-control` 的 Custom Input); `MenuButton` 用原生菜单(模态)承载下拉, 上游是 radix 非模态菜单 |
| InputNumber | `NewInputNumber(..., WithInputNumberValue/ValueString/Min/Max/Step/MinString/MaxString/StepString/Precision/StringMode/Formatter/Parser/DecimalSeparator/Controls/ControlIcons/Mode/Keyboard/ChangeOnWheel/ChangeOnBlur/Clear/Placeholder/Prefix/Suffix/LeadingIcon/Size/Invalid/Disabled/ReadOnly/OnChange/OnChangeString/OnStep/OnStepString/OnClear/OnPressEnter/OnFocus/OnBlur)` + 运行时 `Value/ValueString/HasValue/SetValue/SetValueString/Clear/Min/Max/Step/Precision/SetMin/SetMax/SetStep/StringMode/OutOfRange/OnChange/OnChangeString/OnStep/OnStepString/OnClear/OnPressEnter/OnFocus/OnBlur/Focus(cursor)/Blur/SetInvalid/Invalid/SetDisabled/Disabled/SetReadOnly/ReadOnly/FieldValue/SetFieldState/FieldDisabled` | 对应 antd InputNumber 的交互语义(不搬视觉): `InputNumberModeInput` 默认右侧上下箭头列 / `InputNumberModeSpinner` 拨轮左 − 右 +; `InputNumberStepInfo{Offset,Type,Emitter}` 与 `InputNumberStepType` / `InputNumberEmitter` 的 `String()` 对应 antd onStep 的 info; `InputNumberFormatInfo{UserTyping,Input}` 对应 formatter 的 info; 数值进出用 `Value() (float64, bool)` / `ValueString() string` + `OnChange(func(float64,bool))` / `OnChangeString(func(string,bool))`(空值 hasValue=false); `Focus(InputNumberCursorStart/End/All)` 对应 focus({cursor}); 附加件经 Input 的 `inputNumberHook` 接口接入(单独安装 input 不依赖本文件); 尺寸只取 default 32 / sm 28, 不做 large; 形态变体 / 样式钩子 / addon / 清除钮配置对象 / warning / ReactNode 前后缀 / 键入中重写 formatter 不做 |
| Card 头 | `ui.NewCardHeader(parent, space)` + `TitleStack` / `ActionStack`; `Card.FullBleed(cy)` = 通栏块(卡片直接子项); `ui.NewCardMeta(..., title, description)` + `AvatarSlot()`; `card.Actions(...)` 底部操作组; `card.Grid()` + `.Cell()` 网格 | 对应 `CardHeader` + `CardAction`(上游是 grid 1fr_auto); 动作区跨两行贴右上; 卡片头宽 < 300 时动作列换到标题下方(容器查询的等价); 通栏块对应上游的负外边距 edge-to-edge 块, 但**不能**做成内容区子项(见第八节 212); `CardMeta` 对应 antd `Card.Meta`(头像槽按需启用, 只收纯文本标题 / 描述); `Actions` 对应 antd `actions`(项固定为图标 + 文本 + 回调, 不进 Tab 链); `Grid` 对应 antd `Card.Grid`(通栏容器 + 等宽格, 默认 3 列) |
| ScrollArea | **本组件库形态**: 原生 LayoutFrame 载体 + 主题化滚动条(10px 轨道 + 8px 圆头滑块, 与 Table/Tree/NativeComboBox/多行 Input 共用 `scrollbar.go` 的统一收敛); 显隐同 radix 的 hover 淡入(150ms 淡入淡出), `WithScrollAreaScrollbarAlways` 可改常显(`type="always"`); 只做纵向(上游 ScrollBar 有 horizontal 档); 隐藏页恢复可见后要延迟重排一次页面, 否则子控件命中区停在旧滚动位置; 滚到元素用 `ScrollTo` / `ScrollIntoView` / `ScrollToCenter` | 页面滚动容器; 语义与踩坑见第八节 66 |
| Menu 条目缩进 / 图标 / 右键触发 | `MenuInset` = shadcn 的 `inset` prop(`data-inset:pl-7`, 文字左缘 28; 条目/Label/Sub 都支持); `MenuIcon(path)` = 条目内联前置图标(16px, left-6); `NewContextMenu(hEle, build)` = `ContextMenu` + `ContextMenuTrigger`(右键触发区, 每次右键重建菜单, `SetEnabled`/`OnOpenChange`); 定位 `Side` / `Align` / `Offset(side, align)`(= side / align / sideOffset / alignOffset, 默认 bottom + start + 4); 单选组 `SetRadioGroupValue(group, value)` / `RadioGroupValue` / `OnRadioGroupChange`(条目文本即组值); 整菜单禁用 `SetDisabled`; 根级 `OnOpenChangeVeto`(弹出前返回 false 取消本次弹出; 原生菜单关闭不可拦截)/ `OnItemHighlighted(func(text string))`(热条目变化, 鼠标与键盘都触发, 空串 = 离开全部条目) | inset 用于和带前置图标的条目文字对齐; 高亮底仍是整行; 右键触发走窗口事件做区域命中(元素右键不冒泡), 见第八节 99 |
| NativeSelect | `NewNativeSelect(x,y,cx,cy,hParent, values, WithNativeSelectPlaceholder/Size/Value/Invalid/Disabled)` + `Value/SetValue/OnValueChange/SetDisabled/Disabled` | 对应 native-select.tsx(浏览器原生 `<select>` + 外壳): 弹层完全是原生 ComboBox 弹窗(与 NewNativeComboBox 一致), 组件只补 `value` 字符串语义(`<option value>` / `onChange(e.target.value)`); 未选中时 Value() 返回空串, SetValue 匹配不上会取消选中; 禁用 = `<select disabled>` + 外壳 `opacity-50` 的等价口径(整组 50% 半透明: 底色保持卡片色、边框/文字/箭头各乘 50%, 不聚焦、不进 Tab、弹层打不开) |
| Select | `NewSelect(..., WithSelectPlaceholder/Size/Items/Groups/Value/Values/Multiple/Tags/MaxCount/MaxTagCount/Search/Filter/FilterOff/OptionFilterProp/FilterSort/TokenSeparators/Tokenize/DefaultActiveFirst/NotFound/PopupWidth/Clear/Loading/PrefixIcon/PrefixText/SuffixIcon/SuffixText/Invalid/Disabled/ReadOnly/ValueText/HighlightOnHover/AlignItem/Side/Align/SideOffset/AlignOffset/OnChange/OnChangeItems/OnSelect/OnDeselect/OnClear/OnSearch/OnOpenChange/OnFocus/OnBlur/OnActive)` + `Value/Values/Selected/SelectedItems/SetValue/SetValues/SetItems/SetGroups/SetPlaceholder/SetInvalid/Invalid/SetDisabled/Disabled/SetReadOnly/ReadOnly/SetLoading/Loading/SetMaxCount/SetValueText/SetHighlightOnHover/HighlightOnHover/FitWidth/Open/Close/IsOpen/Focus/Blur/ScrollTo/OnChange/OnChangeItems/OnSelect/OnDeselect/OnClear/OnSearch/OnOpenChange/OnFocus/OnBlur/OnActive/FieldValue/SetFieldState/FieldDisabled`; 条目 `SelectItem{Value,Text,Icon,Disabled}`、分组 `SelectGroup{Label,Items}` | 对应 select.tsx(base-nova) + Ant Design Select 语义: 不可搜索单选默认 item-aligned(弹层盖住触发区、选中项正对触发区, 两种盒子高度按**中心**对齐, 同 NativeComboBox 弹层的推导), 多选 / 标签 / 可搜索单选默认常规锚定下方起始, `WithSelectAlignItem(false)` 强制常规锚定(`WithSelectSide/Align/SideOffset/AlignOffset` 对应 Positioner 的 side/align/sideOffset/alignOffset); 宽 = max(触发区宽, min-w-36) 或 `WithSelectPopupWidth` 固定; 键盘 ↑↓(跳过禁用/超限)/Home/End 移动高亮, Enter/空格 选中/切换/创建标签, ESC 关闭并把焦点还给触发区, 多选 Backspace 删末尾 chip, 非搜索可打印字符 typeahead(750ms 前缀), 搜索形态键盘由触发区透明 Edit 处理(Home/End/左右保留文本光标); 打开即把焦点放到选中项(radix 语义); 点击选中同值也通知(同 radix onValueChange); 清除钮 / loading / prefix / suffix / 空态 / 标签新建行见语义表; 与 NativeComboBox 的取舍: 弹层自持(可富条目), 原生弹窗行为不复刻 |
| TreeSelect | `NewTreeSelect(..., WithTreeSelectNodes/Value/Values/Placeholder/DisplayText/Multiple/Checkable/CheckStrictly/ShowParent/ShowChild/ShowAll/MaxCount/MaxTagCount/MaxTagTextLength/Search/Filter/FilterOff/FilterProp/NotFound/AutoClearSearch/DefaultExpandAll/DefaultExpandedKeys/ExpandAction/LoadData/Size/Invalid/Disabled/ReadOnly/Clear/PrefixIcon/PrefixText/SuffixIcon/SuffixText/Side/Align/SideOffset/AlignOffset/PopupWidth/OnChange/OnSelect/OnClear/OnSearch/OnExpand/OnOpenChange/OnFocus/OnBlur/OnActive)` + `Value/Values/Selected/SelectedNodes/SetValue/SetValues/SearchValue/Nodes/SetNodes/SetPlaceholder/SetDisplayText/SetInvalid/Invalid/SetDisabled/Disabled/SetReadOnly/ReadOnly/SetMaxCount/FitWidth/Expand/Collapse/IsExpanded/ExpandedKeys/ExpandAll/CollapseAll/Open/Close/IsOpen/Focus/Blur/ScrollTo/OnChange/OnSelect/OnClear/OnSearch/OnExpand/OnOpenChange/OnFocus/OnBlur/OnActive/FieldValue/SetFieldState/FieldDisabled`; 节点 `TreeNode{Value, Title, Icon, Children, Disabled, DisableCheckbox, Unselectable, IsLeaf}` | 对应 tree-select-cn 的交互语义(不搬视觉): 单选 / 普通多选 / 复选级联 / strictly 四种值模型见语义表; `Value` 全树唯一(重复取后者), `SetNodes` 替换数据时丢弃不存在的值并重算展开集; 程序化 `SetValue / SetValues / Expand* / Set*` 不触发回调, `OnExpand` 只对用户操作回调; 弹层按 side / align / offset 常规锚定(默认 bottom + start + 4, 不做 Select 的 item-aligned —— 高度随展开变化), 宽 = max(触发区宽, 192) 或 `WithTreeSelectPopupWidth`, 高上限 320; `LoadData(node, done)` 的 `done` 可跨 goroutine, 空结果转叶子 |
| InputOTP | `NewInputOTP(..., WithInputOTPLength/Pattern/SeparatorAfter/Value/Invalid/Disabled/ReadOnly)` + `Value/SetValue/Clear/Focus/SetInvalid/SetDisabled/SetReadOnly/OnChange/OnComplete`; 预置过滤 `InputOTPPatternDigit/Alphanumeric/Any` | 对应 input-otp.tsx(底层 input-otp 包): 键入打进已填格 = **替换**并前进一格(同上游), 非法字符不入格; ←/→/Home/End 移动, Backspace 清当前格、空格时退格清前一格, Delete 清当前格; Ctrl+V 从当前格起分发粘贴(非法字符跳过, 焦点停最后写入格); 全满触发 OnComplete; 文字居中由原生 `SetTextAlign(Center|Center_V)` 负责(不要用 border 挤位置, 见第八节 110), 只有空格子用对称 border 把原生 caret 顶到格心; **只读** = 原生 ReadOnly + 事件拦截双保险, 可聚焦 / 可选中复制 / 在 Tab 链里, 程序化 SetValue 仍生效(区别于 Disabled); 上游的"跨格拖动选择"没有对应物(每格独立 Edit) |
| Accordion | `NewAccordion(..., WithAccordionType(AccordionSingle/AccordionMultiple))` + `AddItem(value, title, WithAccordionItemDisabled)` + 条目 `Open/SetOpen/Toggle/SetDisabled/Content/ContentStack/Trigger`; 根 `Value/SetValue/OnChange` | 对应 accordion.tsx(radix): 触发区文字左对齐(上游无水平内边距; 我们留 4px 给内嵌环带, 见第八节 112)、箭头贴右、触发区高 40(py-2.5 + text-sm), hover:underline 手绘 1px 线(无过渡), focus-visible 环 rounded-lg; 箭头是 ChevronUp/Down 两枚图标互换(上游也是互换, 无旋转动画); 条目间 1px 分隔线(Item 的 not-last:border-b, 末项没有); 内容底部 pb-2.5 用末尾的透明占位表达(挂在开合时、高度扣掉行间距, 见第八节 111); single = 单开互斥且允许全部收起(radix type="single" collapsible), multiple 各自独立; disabled 只禁触发区, 已展开内容保留 |
| Popover | `NewPopover(hTrigger, WithPopoverContent(build)/Width/Height/Padding/Gap/Side/Align/AlignOffset/InitialFocus/FinalFocus/DefaultOpen/Controlled/KeepOnBlur/OnOpenChange/Trigger(PopoverTriggerClick/Hover/Focus/ContextMenu)/MouseEnterDelay/MouseLeaveDelay/DestroyOnHide)` + `Open/Close/SetOpen/IsOpen/Content/Refresh`; `PopoverHeader/Title/Description` 助手 | 对应 popover.tsx 的 `Popover/PopoverTrigger/PopoverContent`(Header/Title/Description)+ Base UI Root/Popup 的 `open/defaultOpen/onOpenChange/initialFocus/finalFocus`; `WithPopoverAlignOffset` = Positioner 的 `alignOffset`(交叉轴带符号偏移); 打开后默认聚焦内容区第一个可聚焦控件, 关闭时只有 ESC(或显式 `finalFocus`)才搬回焦点 —— 点窗口其它控件关掉时不抢焦点; `WithPopoverControlled(true)` 让触发区只发意图、由调用方 `SetOpen` 定状态; 普通元素的触发区补了 Enter/空格开合; 内容宽铺满、高自撑(空内容保留 p-4); 触发区可以是任意元素(Button 走 BnClick, 普通元素走 LButtonUp); 弹层窗口是自建阴影窗, 无 zoom/slide 动画; 内容里嵌会自己弹窗的控件(ColorPicker / Select / DatePicker)时 `WithPopoverKeepOnBlur(true)`, 关闭改由宿主窗口的 `WM_LBUTTONDOWN` 负责(见第八节 184); 触发方式多选与悬停/焦点/右键、`WithPopoverDestroyOnHide()` 见语义表 popover 行(antd popover-cn 第二十四节) |
| HoverCard | `NewHoverCard(hTrigger, WithHoverCardContent/Width/Padding/Side/Align/AlignOffset/Delay/OnOpenChange)` + `Open/Close/SetOpen/IsOpen/Content/Refresh` | 对应 hover-card.tsx; 默认 `openDelay=600ms` / `closeDelay=300ms`、卡片 256 / 内边距 10 / sideOffset 4 / alignOffset 4(`WithHoverCardAlignOffset`); 触发区键盘聚焦立即打开、失焦按 closeDelay 关; 面板是非激活窗口, 打开后不抢焦点; 内容里的子元素都会挂 MouseLeave, 离开后按指针位置决定是否真正关闭 |
| Avatar | `NewAvatar(x,y,cx,cy,parent,fallback,WithAvatarSize/Image/ImageData/Ring/Interactive/Badge/BadgeColor/BadgeColorFunc/BadgeIconColor/BadgeSize)` + `SetImage/SetImageData/SetFallback/SetIcon/SetBadge/SetBadgeColor/SetBadgeIconColor/SetBadgeSize/SetSize/SetRing/SetInteractive/OnImageStatus/ImageLoaded`; `NewAvatarGroup(parent, WithAvatarGroupSize)` + `Add(fallback, opts...)` / `AddCount(n)` / `AddCountIcon(icon)` | 对应 avatar.tsx 的 `Avatar/AvatarImage/AvatarFallback/AvatarBadge/AvatarGroup/AvatarGroupCount`; 徽标底色/图标色走主题函数(切主题实时重算), 自定义底色时图标色按对比度自动挑(见语义表); `SetSize` 连布局项一起改并按新直径重建圆形蒙版(只改矩形会被父级下次布局压回去); `SetIcon` 让无图头像居中放图标(计数头像可用 `AddCountIcon`); `WithAvatarInteractive` 打开焦点与 Tab(作 Popover/Menu 触发区, 键盘焦点环画在圆内侧 2px —— 元素尺寸就是直径, 没有外侧空间); 图片走本地文件或 `image.Image`(png/jpeg/gif), 圆形蒙版在 CPU 侧生成, **边长恒等于元素物理尺寸**(逻辑直径 × DPI)并按**整块元素矩形 1:1 绘制**: 位图比目标矩形大时框架会按位图自身像素落图、多出的部分被元素矩形裁掉, 圆的四边被切平(右下角变直角); 按 2×/4× 逻辑尺寸生成再下采样还会把 1px 抗锯齿边抹成硬台阶。色环 / 焦点环的 2px 由**位图自己扣半径**让出(`circleInset`), 不靠内缩绘制矩形; 徽标画在头像内右下角, 整个徽标盒(含 2px 环)**再向内缩同样宽度** —— 盒角落在圆外时, 环色与卡片同色会把圆的右下角啃成直角 |
| Indicator / Ribbon | `NewIndicator(x,y,cx,cy,parent, WithIndicatorCount/CountText/OverflowCount/ShowZero/Dot/Status/Text/Color/ColorFunc/Offset/Size/Title/NoTitle)` + `Content()`(进入包裹形态) + `SetCount/Count/SetCountText/CountText/SetOverflowCount/OverflowCount/SetShowZero/ShowZero/SetDot/Dot/SetStatus/Status/SetText/Text/SetColor/SetColorFunc/Color/SetOffset/Offset/SetSize/Size/SetTitle/SetNoTitle/DisplayText` + `IndicatorPresetColor(name)`; `NewRibbon(x,y,cx,cy,text,parent, WithRibbonPlacement/WithRibbonColor/WithRibbonColorFunc)` + `Content/SetText/Text/SetPlacement/Placement/SetColor/SetColorFunc/Color`; 枚举 `IndicatorStatus`(None/Success/Processing/Default/Error/Warning)、`IndicatorSize`(Medium/Small)、`RibbonPlacement`(End/Start) | 对应 badge-cn 与 Badge.Ribbon 的交互语义(不搬视觉): 包裹形态子元素建在 `Content().Handle`(Auto 宽高 = 内容 + 绘制带), 不调用即独立形态; 程序化 `Set*` 不回调(展示组件无回调), 自动重算 padding / 重排祖先 / 重绘; 隐藏态绘制带归 0; 计数 / 状态点判定优先级与 antd 源码一致; processing 扩散环用运行时 `xui.Spin`(1s/圈, antd 为 1.2s)并显式停表; 原生提示用 `SetToolTip`(默认回落 raw count, 绑在包裹层), 独立形态忽略 offset; 缎带高 22 / 距顶 8 / 外伸 8 / 8×6 折角(`Darken(0.25)`), start 位置给包裹项 `-8` 左边距; 滚动数字动效、任意节点、样式钩子、RTL、DOM 属性不做 |
| Descriptions | `NewDescriptions(x,y,cx,cy,parent, WithDescriptionsTitle/Bordered/Column/Layout/Size/Colon/Items/Responsive)` + `Extra()` / `Title/SetTitle/Items/SetItems/AddItem/SetItem/RemoveItem/Bordered/SetBordered/Column/SetColumn/Layout/SetLayout/Size/SetSize/Colon/SetColon/Responsive/SetResponsive/Refresh`; `DescriptionsItem{Key, Label, Content, Span}`、`DescriptionsBreakpoint{MinWidth, Column}`、枚举 `DescriptionsSize`(Large/Medium/Small)、`DescriptionsLayout`(Horizontal/Vertical)、`DescriptionsSpanFilled` | 对应 descriptions-cn 的排版语义(不搬视觉): 宽铺满、高按内容自撑(列表体按宽度同步量高后写回 Fixed 高度并重排祖先); `Label / Content` 为纯文本(支持 `\n`, 按列宽折行); `Span` 0/1 单列、>1 跨列、负数铺满剩余列并换行, 行末自动补满; `column` 默认 3, `WithDescriptionsResponsive` 按容器宽取命中最高的 `MinWidth`(都不命中回落基础列数); 带边框水平按 `2*column` 子列等分, 垂直每行标签行 + 内容行, 标签格 `Muted`、网格 `Border`、外框 `RadiusLg`; 冒号只画在无边框形态; 尺寸留白(Large 12×16 / Medium 8×16 / Small 6×12, 无边框行距 16/12/8); `Set*` 运行时改写并重排, 不触发回调; `Extra()` 槽位可放任意控件(编辑按钮等), 标题空且无额外区时标题行隐藏并清外边距 |
| Image | `NewImage(x,y,cx,cy,parent, WithImageSrc/ImageData/ImageBytes/Alt/Fit/Placeholder/Fallback/Preview/PreviewSrc/PreviewData/PreviewBytes/PreviewOptions/Radius/Backdrop/Group)` + `SetSrc/SetImageData/SetBytes/Clear/Src/Loaded/Err/ImageSize/SetAlt/Alt/SetFit/Fit/SetPlaceholder/Placeholder/SetFallback/SetLoading/Loading/SetProgress/Progress/SetLoadingProgress/SetRadius/Radius/SetBackdrop/SetPreviewEnabled/PreviewEnabled/SetPreviewSrc/SetPreviewImageData/SetPreviewBytes/SetGroup/Group/OpenPreview/ClosePreview/IsPreviewOpen/OnLoad/OnError/OnOpenChange/OnTransform`; `NewImageGroup(opts ...ImagePreviewOption)` + `Count/Images/Current/IsOpen/Preview/Close/Next/Prev/OnChange/OnOpenChange/OnTransform`; 枚举 `ImageFit`(Contain/Cover/Fill)、`ImagePlaceholder`(None/Skeleton/Spinner/Progress)、`ImageTransform{X,Y,Rotate,Scale,FlipX,FlipY}`、`ImageTransformAction`(FlipY/FlipX/RotateLeft/RotateRight/ZoomOut/ZoomIn/Reset/Close/Prev/Next/Wheel/DoubleClick/Move)、`WithImagePreviewMinScale/MaxScale/ScaleStep/Movable/Wheel/Mask/MaskAlpha/MaskClosable/CloseOnEsc` | 对应 image-cn 的交互语义(不搬视觉): 缩略图同步解码(文件 / `image.Image` / 字节), 只给宽时高度随宽度自动回写, 无图占位 160×100; Cover 用 `SetClipRect` 裁切, 圆角在 CPU 侧按物理像素生成蒙版位图; 占位 `Skeleton` 脉冲 / `Spinner` 旋转 / `Progress` 百分比+条; 失败显示 `ImageOff`+alt, 兜底图只显示不预览; 预览层每窗口懒创建单实例、覆盖 Body、`Presence` 150ms、键盘注销与焦点还原、最小化挂起恢复; 缩放锚点以指针 / 中心为基准, 拖拽在任意倍率可用并夹在每轴 `|显示−视口|/2` 内(无回弹), 旋转/翻转由 NRGBA 重生成位图; 工具栏固定 6+1 动作与图标(复位钮常驻、默认禁用; 连点经 `LButtonDBClick` 也触发动作)、箭头首尾禁用不回绕; 组以 `WithImageGroup/SetGroup` 显式登记取代上下文, 切换保留原组下标; `OnTransform` 动作同 antd, 关闭 / 切换也上报; 远程 URL / 自定义节点 / blur / 触摸 / getContainer / 旧别名 / 样式钩子不搬 |
| Command | `NewCommand(x,y,cx,cy,parent, WithCommandPlaceholder/EmptyText/OnSelect/OnChange/OnEscape)` + `AddGroup(label)` / `AddSeparator` + `CommandGroup.AddItem(value,text, WithCommandItemIcon/Shortcut/Keywords/Disabled/OnSelect)` + `Focus/Query/SetQuery/Clear/SetPlaceholder` | 对应 command.tsx(cmdk) 的基础形态; 过滤为不区分大小写的包含匹配(可配 keywords), 不是 cmdk 的 command-score; 列表高度 = cy - 36(cy 传 0 = 336); `CommandDialog` 用 `ui.NewDialog` + `Command` 组合(无单独的 CommandDialog 类型) |
| Toast | `NewToaster(hWnd, ...)` + `Show(ToastOptions)`(标题/描述/类型/图标覆盖/动作/关闭按钮/时长/`ID`/`OnClose/OnAutoClose/OnDismiss`) + `Success/Error/Warning/Info/Loading` 快捷方法 + `Promise(fn, ToastPromise{Loading, Success, Error})`; `WithToastPosition/Width/Offset/Gap/Duration/MaxVisible/RichColors/CloseButton`; 实例 `Update/Close/Handle`; Toaster 另有 `Update(id, opts)` / `Close(id)` / `Get(id)`(同 ID upsert 的显式入口) | sonner 的 `toast` API 的 Go 形态; 位置六种(四角 + `ToastTopCenter`/`ToastBottomCenter`), `richColors` 通过 `WithToastRichColors` / `ToastOptions.RichColors` 开启; `ToastOptions.ID` 相同即原地更新(Base UI Toast manager 的 upsert); `Loading`/`Promise` 的转圈图标由 `xui.Spin` 驱动(退出加载态要显式停表, 见第八节 154), `Promise` 的 fn 在 goroutine 跑、结果经 `xc.Auto` 回 UI 线程 |
| ScreenToast | `NewScreenToaster(hAnchor, ...)` + 与 Toast 相同的 `Show/Success/Error/Warning/Info/Loading/Promise/Update/Close`; `WithScreenToastWidth/Offset/Gap/Duration/MaxVisible/RichColors/CloseButton` | 屏幕右下角的独立置顶通知(不是窗口内 Toast): 每条一个 `Window_Transparent_Shaped` 小窗, 不占任务栏、不抢焦点; hAnchor 只用来选显示器、驱动过渡与随宿主销毁清理; 卡片排版/绘制共用 `toast.go`; 难点见第八节 177 |
| ScreenPopup | `NewScreenPopup(hAnchor, WithScreenPopupWidth/Height/Offset/Padding/Gap/Duration/Focusable/CloseButton/Header/OnOpenChange/Content)` + `Show/Hide/Toggle/IsOpen/FitContent/Content/Handle/Destroy` | 屏幕右下角的常驻**面板**(不是通知): 单个 `popoverPanel`(阴影窗)承载任意 xui 内容, 手动显隐、不堆叠, 默认不自动关闭(`WithScreenPopupDuration` 设显示后自动关闭, 不因悬停暂停); `WithScreenPopupHeader(标题)` 在内容上方自带标题 + 右上角 X, `WithScreenPopupCloseButton` 只要 X; **默认不抢焦点**(显示/点击都不激活, 内容拿不到键盘焦点), `WithScreenPopupFocusable(true)` 改为可点击激活: 显示仍不抢前台, 用户点弹窗后才被系统激活、内容可输入(失焦不自动关, ESC 收起); 开关状态(含 X / 超时)走 `WithScreenPopupOnOpenChange`; 显隐都走 100ms 淡入淡出(元素 alpha 与窗口阴影浓度一起变), 关闭淡出中重新 `Show` 会从当前透明度反向淡入; 自动高按内容量, 内容增删后调 `FitContent`; 随锚点窗口销毁; 难点见第八节 181/182 |
| Tray | `NewTray(hWindow, iconPath, tips, WithTrayMenu/WithTrayIconHandle/WithTrayLeftClick)` + `SetIcon/SetIconHandle/SetTips/Show/Hide/Balloon/Destroy/Visible` | 系统托盘图标 + themed 右键菜单; 默认左键还原并前台化绑定窗口; 托盘事件走 `AddEvent_TrayIcon`; 监听 `TaskbarCreated` 在 Explorer 重启后恢复; xcgui 托盘 API 是进程级全局状态, 同一进程只建一个; 细节见第八节 178 |
| Pagination | **本组件库扩展**: shadcn 的 Pagination 是纯展示组件, 省略号要手拼; 我们做了自动折叠(第八节 53) | 见 53 |
| Pagination(形态/键盘) | `WithPaginationSimple()`(只有页码) / `WithPaginationNavOnly()`(只有上一页下一页) / `WithPaginationHideText()`(只留 chevron); 键盘 ←/→/↑/↓、Home/End、Enter/空格; 尺寸档 `WithPaginationSize(SelectSize)`(default 32 / sm 28)、对齐 `WithPaginationAlign`(center / start / end, 窄容器夹左缘)、紧凑槽位 `WithPaginationCompact()`(7 槽 → 5 槽, 槽位恒定) | 见 152/153; 尺寸 / 对齐 / 紧凑取自 Ant Design 语义, 几何按 shadcn 令牌 |
| DataTable | `NewDataTable(x,y,cx,cy,parent, []DataColumn{Title,Width,Sortable,Compare,Align,Render,TextColor,Cell,Hidden,NoHide,FilterOptions,EditOptions,EditNumeric,ReadOnly}, WithDataTableSearch/NoSearch/PageSize/PageSizes/FilterColumns/Selection/ColumnToggle/Editing/VirtualScroll/Remote)` + `SetRows/AddRow/Refresh/SetColumns`、`SetFilter/Filter`、`SetSort/Sort`、`SetSortKeys/SortKeys`、`SetPage/Page/PageCount`、`SetPageSize/PageSize`、`TotalRows/SetTotalRows/FilteredRows/Remote/OnQueryChange`、`Selected/SetSelected/ClearSelection/IsSelected/SelectedCount`、`SelectAllFiltered/AllFilteredSelected`、`SetColumnVisible/ColumnVisible`、`SetFacet/FacetValues/ResetFilters`、`OnCellClick/OnCellClickAt`(后者给出单元格矩形与点击点, 供一格多按钮自绘命中)、`OnSortChange/OnSortKeysChange/OnPageChange/OnFilterChange/OnFacetChange/OnRowClick/OnCellClick/OnSelectionChange/OnCellEdit` | 对应 shadcn data-table 文档(tasks 示例, TanStack Table): 排序键是 **DataSortKey 数组**(主→次; 列头菜单仍单列, Shift+点击表头建多列), 关键字筛选是工具栏输入框的子串匹配, 分面筛选是 `DataColumn.FilterOptions`(工具栏多选钮), 分页在页脚(可选虚拟滚动, 见下一条); 列头 = `Asc/Desc/Hide` 菜单 + 悬停底色 + 拖拽换位, 勾选 = `WithDataTableSelection`(普通点表头 = 整页, Shift+点 = 跨页全选筛选结果), 列显隐 = `WithDataTableColumnToggle`, 富单元格 = `DataColumn.Render`, 双击原地编辑 = `WithDataTableEditing`(Enter/失焦提交、Esc 取消; `OnCellEdit` 返回 false 拒绝提交; `DataColumn.ReadOnly` 排除该列, 自绘列也能编辑; `DataColumn.EditOptions` 非空时**单击**弹固定选项菜单 —— 状态/优先级这类枚举列不出现文本输入框; `DataColumn.EditNumeric` 的列在输入时只保留数值); **服务端分页** `WithDataTableRemote` 把 rows 当当前页、总数走 `SetTotalRows`, 翻页/排序/筛选只发 `OnQueryChange`(见语义表); 未做行拖拽(见第八节 162~176 与差异表) |
| DataTable | **本组件库形态**: `NewDataTable` 自带工具栏/表格/页脚三段; shadcn 的 data-table 是"用户用 TanStack 组合"的模式, 没有对应组件 —— 我们把它收敛成一个可复用控件 | 见 162~176;底层用到 `Table.HeaderCellRect`(表头单元格矩形缓存)、`Table.RowHeight`(数据行高, 内联编辑反推单元格矩形)、`Menu.PopupAtElementRect`(按元素内子矩形锚定弹出, 见 174)与表头元素鼠标事件(见 176) |
| DataTable(未做) | 行拖拽 | 原生 List 没有行拖拽; 排序/筛选/分页后"显示顺序"与原始行顺序是两回事, 拖拽要回写业务数据并定义跨页/筛选下的落点语义, 不是组件能单方面决定的 |
| DataTable(模式) | 分页(默认) / 虚拟滚动(`WithDataTableVirtualScroll`) | 两种模式共用排序/筛选/勾选/编辑/列显隐/空状态. 分页: 表格体只装当前页(默认 10 行, 推荐 20~50), 页脚有页码/每页行数/翻页; 虚拟滚动: 一次展示全部筛选结果, 原生 List 只给可见行填文本, 页脚只留总行数/勾选统计, `SetPage`/`PageCount`/`OnPageChange` 不生效(排序/筛选/换数据回到顶部). 原生 List 的滚动绘制只跟可见行数有关, 两种模式帧时间相同; 1M 行时把全部行装进普通 List 会额外复制约 1GB 到原生适配器, 分页/虚拟滚动都不复制. 真正随总行数增长的是 Go 侧排序/筛选与业务数据本身 —— 50 万行以上请用 `DataColumn.Compare` 提供快速比较, 或把排序/筛选移出 UI 线程 |
| DataTable(排序口径) | 数字(允许 `¥$€£,` 与 `%`)按数值、英文与数字段按自然顺序(同 `localeCompare numeric:true`); **中文按 UTF-8 码位**, 不按拼音 | Go 侧没有浏览器中文拼音排序; 需要业务语义时用 `DataColumn.Compare` 自定义 |
| Resizable | `NewResizableGroup(x,y,cx,cy,parent, WithResizableVertical/Disabled/OnResize)` + `AddPanel(WithResizableSize/Min/Max)` + `AddHandle(WithResizableGrip)`; `Sizes/SetSizes/OnResize/SetDisabled/Disabled`; 面板是流式容器, 内容直接放进去 | 对应 resizable.tsx 的 `PanelGroup/Panel/Handle`; 未做 `collapsible/collapsedSize`(Enter 折叠)、`preserve-pixel-size`、F6 在分隔条之间跳焦点、面板/分隔条级 disabled; 尺寸只支持百分比(上游还能写 px/rem); 面板是容器而非独立元素, 没有 `data-panel` 之类的 DOM 钩子 |
| StatusBar | `NewStatusBar(x,y,cx,cy,parent, WithStatusBarHeight/Grip/SizeReadout/MinWindowSize/Tooltip)` + `Left/Center/Right/Bar/Grip/Tooltip/Height/GripEnabled` + `SetGrip/SetSizeReadout` + `AddLeft/AddCenter/AddRight`; `NewStatusBarItem(hParent,text, WithStatusBarItemIcon/Tooltip/OnClick/Disabled/Active/Width)` + `Text/SetText/SetIcon/SetTooltip/SetDisabled/SetActive/OnClick`、`NewStatusBarSeparator` | 本组件库自定扩展, 上游没有 status-bar; 抓手只改宿主窗口尺寸(浏览器式 zoom / 内容缩放不在组件边界内), 尺寸读数是逻辑像素; 三槽是流式容器而非 DOM children, 中槽按整条中心、右槽条目靠尾; 条目是自绘 Element, 不声明焦点(状态栏不占用 Tab 序列) |
| Message | `NewMessageGroup(x,y,cx,cy,parent)` + `NewMessage(x,y,cx,cy,parent, WithMessageAlign)` + `Header()/Content()/AvatarSlot()/Footer()` + `SetMetaFlush(bool)` + `NewMessageMeta(parent, text)` | 对应 message.tsx 的 `MessageGroup/Message/MessageAvatar/MessageContent/MessageHeader/MessageFooter`; 上游头像 `self-end` 与"有页脚时上移 32px(`-translate-y-8`)"在本实现里等价于页脚排在正文行**下方**(头像仍贴底), 观感一致; 页眉/页脚在头像显示时按"头像宽 + 行间距"缩进, 文字与内容列对齐(上游这两个节点就在 MessageContent 里), end 消息页眉也右对齐; 头像/页眉/页脚是槽位而非必填节点 —— 不用就不占布局; ghost 气泡的页眉/页脚内边距收窄改成显式 `SetMetaFlush(true)`(Go 侧没有 CSS has 选择器, 也读不到气泡变体) |
| Bubble | `NewBubble(hParent, text, WithBubbleVariant/Align/MaxWidth/OnClick)` + `SetText/SetVariant/AddReaction/SetReactionsSide/SetReactionsAlign`; `NewBubbleGroup(x,y,cx,cy,parent)` | 对应 bubble.tsx 的 `BubbleGroup/Bubble/BubbleContent/BubbleReactions`; 气泡**只承载文本**(上游 BubbleContent 可放任意 children) —— 附件/按钮这类富内容放 `Message.Content()`; 反应条从"任意 children"收敛成"文字胶囊 + 点击回调"(见差异表); 最大宽度默认 80%, `WithBubbleMaxWidth` 覆盖; 宽度依赖父级实际宽度, 构造后与父级尺寸变化时自动重量 |
| Marker | `NewMarker(x,y,cx,cy,parent, WithMarkerVariant/Icon/Shimmer/Vertical)` + `Content(text)`; `NewMarkerIcon(parent, icon)` | 对应 marker.tsx 的 `Marker/MarkerIcon/MarkerContent`; 变体 `MarkerDefault/MarkerBorder/MarkerSeparator`; 内容是单行自绘文本(超宽省略号), separator 变体按文字量宽、两侧横线自动吃到剩余宽度; `WithMarkerShimmer(true)` 让内容走流式"微光扫过"(进行中状态, 相位由运行时 Spin 驱动); `WithMarkerVertical(true)` 改纵向堆叠(图标在上、两者居中, 文字按量宽) |
| Trace | `NewTrace(x,y,cx,cy,parent)` + `NewTraceLine(x,y,cx,cy,parent, WithTraceStatus/Icon/Title/Description/TrailingIcon/OnClick)` + `Title()`; `NewTraceCollapsible(x,y,cx,cy,parent, WithTraceCollapsibleOpen/Trigger/OnOpen)` + `Trigger()/Content()/ContentStack(space)` | 对应 trace.tsx 的 `Trace/TraceLine/TraceIcon/TraceTitle/TraceDescription/TraceCollapsible`; 行宽铺满父级(上游 `w-fit`), 点击热区是整行; 状态 `TraceStatusNone/Running/Error/Pending`; 折叠段 = Collapsible + 触发行右侧 chevron(展开转 90°), 内容缩进 24 |
| Attachment | `NewAttachment(x,y,cx,cy,parent, WithAttachmentState/Size/Orientation/Icon/Width/OnClick)` + `SetText(title,desc)` / `Title()/Description()/Media()/MediaSlot()/Actions()/Action(icon,fn)/SetState/State`; `NewAttachmentGroup(x,y,cx,cy,parent)` | 对应 attachment.tsx 的 `Attachment/AttachmentMedia/AttachmentContent/AttachmentTitle/AttachmentDescription/AttachmentActions/AttachmentAction/AttachmentTrigger/AttachmentGroup`; 水平朝向默认铺满父级(上游 `w-fit`), 横排多个时用 `WithAttachmentWidth` 收窄; 垂直朝向宽 96 / 有内容 120; 媒体只有图标块 —— 图片走 `MediaSlot()` 自己放(上游另有 image 变体) |
| MessageScroller | `NewMessageScroller(x,y,cx,cy,parent, WithMessageScrollerAutoScroll/DefaultScrollPosition/EdgeThreshold/PreviousItemPeek/ScrollMargin/ButtonDirection/ButtonStyle/PreserveOnPrepend)` + `AddItem/PrependItem/RemoveItem/Item/Content/ContentStack/SetViewPadding` + `ScrollToEnd/ScrollToStart/ScrollToMessage/ScrollToMessageAligned` + `ScrollState/CurrentAnchorID/VisibleMessageIDs` + `OnScrollStateChange/OnVisibilityChange/SetAutoScroll`; 条目 `ScrollAnchor(bool)` / `Remove()` | 对应 @shadcn/react 的 `MessageScroller.Provider/Root/Viewport/Content/Item/Button` 与三个 hook: Go 侧一个对象持有全部状态, `ScrollState` = `useMessageScrollerScrollable`, `OnVisibilityChange` = `useMessageScrollerVisibility`; 高度默认 Weight 1(与 ScrollArea 一致), 放在 Auto 高的父级里要显式 `LayoutItem_SetHeight(Fixed, h)`; 条目要用 `AddItem` 注册, 直接往 `Content()` 塞的元素不参与 id / 锚点跟踪; 前置历史默认保位, `WithMessageScrollerPreserveOnPrepend(false)` 改为走追加口径; 浮动按钮默认 `ButtonOutline` + `ButtonSizeIconSm`, `WithMessageScrollerButtonStyle` 换变体/尺寸档(边长按档位方形宽取) |
| Transfer | `NewTransfer(x,y,cx,cy,parent, WithTransferItems/TargetKeys/Titles/ItemUnit/NotFound/SearchPlaceholder/Search/Filter/OneWay/Pagination/ShowSelectAll/Height/Disabled/Invalid/OnChange/OnSelectChange/OnSearch)` + `Items/SetItems/TargetKeys/SetTargetKeys/SourceSelectedKeys/TargetSelectedKeys/SetSelectedKeys/SearchValue/SetSearchValue/SetDisabled/Disabled/SetInvalid/Invalid/OnChange/OnSelectChange/OnSearch/FieldValue/SetFieldState/FieldDisabled`; 数据模型 `TransferItem{Key,Label,Disabled}`、方向 `TransferDirection`(`TransferLeft/TransferRight`, `String()` 返回 "left"/"right") | 对应 antd Transfer 的 `dataSource/targetKeys/selectedKeys/onChange/onSelectChange/titles/operations/oneWay/showSearch/filterOption/onSearch/pagination/showSelectAll/disabled/status/locale`; 差异: 组件内部持有 targetKeys 与选中集合(用户交互后先更新内部再回调, 程序化 Set* 不回调; antd 只支持受控); `operations` 固定为图标钮(不接受文案 / 自定义元素); `selectAllLabels/selectionsIcon` 与分页时的全选下拉不搬(分页仍用三态全选复选框, 作用于全部过滤结果); 自定义渲染 `render/children/footer`、`classNames/styles` / 语义 DOM、`rowKey` 函数、`onScroll` 事件对象、warning 状态不做; 搜索默认匹配不区分大小写包含 Label(antd 默认大小写敏感 `includes`); 键盘是单元素 Tab 站点 + 窗口级方向键模型(antd 靠原生复选框 / 按钮 Tab 顺序); 行高 32 / 默认总高 320 / 栏内边距 8 为 shadcn 口径; 搜索框左右在复选框 / 计数对齐基础上再各外扩 2px; 滚动条为自绘 6px 可拖拽细条(命中区 10px) |
| 不适用 | `asChild`(Slot)、`data-slot`/`data-state`/`data-variant` 钩子、compound 子组件拆分、props 透传 | React/DOM 形态, Go 侧没有对应物 |
| 令牌 | `--chart-1..5` / `--sidebar-*` 已进 `xui.Theme`(Chart1..5 / Sidebar*) | chart 色板供你的应用取用(组件库不画图表); sidebar 令牌由 `ui.Sidebar` 使用; 机械转译新主题时两组一并填 |

**下划线(Button link / Badge link / Accordion 触发区)**: xcgui 没有下划线文本标志位(`TextFormatFlag_` 里没有), 字体侧 `FontStyle_Underline` 在 D2D 文本路径下也不渲染(见第八节 110), 只能手绘: 宽度用 `xui.TextWidth` 量, y = 行盒中心 + 0.3em + offset(`underline-offset-4` 用 4px; Accordion 的 hover:underline 没有 offset, 用行盒底边 - 2px), 1px 线(`button.go` / `separator.go` / `accordion.go`)。

---

## 五、安装与更新

命令与开关的清单只有一份: **`xui --help`** —— 它由你手上那个二进制印出来, 不会超前也不会滞后(本文随数据源下发, 而 CLI 可能是上个 tag 的, 照本文敲一个新开关结果报"未知选项"时, 以 `--help` 为准)。日常只有三条入口: 新项目 `xui init -n <名字>`、追加组件 `xui add <组件...>`、刷新已装 `xui update`(省略组件名 = 已装的全部 + 已在的文档)。下面只讲清单之外的事: 每条约定为什么这样定、边界在哪。

- **文档也会跟着升级**:组件目录里的 `DESIGN.md`、`DESIGN-PITFALLS.md` 与(普通 `init` 写的)`AGENTS.md` 和组件源码**共用同一套基线判定** —— 没改过就随 CLI 刷新(措辞"更新: 版本升级"), 改过就保留(要 `-o` 才丢弃)。`theme.go` 例外: 它就是给你改主题用的, 存在就一个字都不动, 加 `-o` 也不覆写。
- **文档可以单独点名**:`xui add DESIGN.md` 只拿文档(没跑过 `init` 的项目补齐它, 并连带配套的 `DESIGN-PITFALLS.md` —— 后者是本文第八节的完整正文),`xui update DESIGN.md` 只刷文档(那一份 + 配套文件)、不碰组件, 不存在的文档不创建(那是 `add` 的活)。**裸 `xui update`(不带组件名)= "把这个目录里 CLI 给过的都刷新"**: 已装组件 + 已经在的 `DESIGN.md` / `DESIGN-PITFALLS.md` / `AGENTS.md`(缺的文档不补也不提醒 —— 补齐是 `add`/`init` 的活)。唯一的例外: 老项目里 `DESIGN.md` 已在、配套的 `DESIGN-PITFALLS.md` 还没有时, `update` 会补上它(两份本来就是一份说明书, 不补的话第八节的索引全指向空处; 这不算"新增它没交付过的东西"), `--dry-run` 只预告。文档内容随**数据源**下发(与组件同源, 见下面的「下发的文档与组件同源」), 所以 `XUI_REGISTRY` 钉在哪个 tag, 拿到的说明就是那个 tag 的那一份。
- **默认不覆盖你改过的文件**:逐个比对内容 —— 本地没有则创建、内容一致则跳过、被改过则警告跳过;确认要丢掉本地改动时加 `-o/--overwrite`。判定看"安装基线"(组件目录 `.xui-manifest.json` 里记的上次写入哈希):基线对得上才叫"只是版本升级"(直接替换), 对不上叫"你改过"(默认保留), 该文件没有基线只说"无法判断来源"、不断言你改过。这是 copy-not-install 的前提:代码归你。
- **组件目录**默认 `ui`, 可用 `init -n -p/--path <目录>` 在新项目里就把名字定下来(`main.go` 的 import、README、AGENTS 与安装清单都跟着这个名字;只许项目内的相对目录, 绝对路径或 `..` 跳出会被拒 —— 清单落在组件目录里, 跳出去之后就再也找不到自己的基线), 之后用 `add/update/info -p/--path <目录>` 指过去(`info` 也认它, 否则组件装在 `components/` 时它会答"ui/: 未初始化" —— 那是错的);全局 `-c/--cwd` 先切换工作目录。**包名始终是 `ui`**, 与目录名无关, import 时给别名(`ui "myapp/components"`)。
- **带值的选项两种写法都不接受空值**(`-p ""` 与 `-p=` 一样当场报错): 空目录会把组件直接拷进当前目录根, 空的 `--view=` 会把"只看一个文件"静默变成"全部打印"。值被 shell 变量吃掉时该失败就失败, 不要退化成"少了一个过滤器"。
- **`list` / `search` 的搜索词可以写成位置参数**(`xui search table` 与 `-q table` 等价);给了两个不同的词会报错而不是猜, 同一个词重复给不算矛盾。
- **`-v` 是全局的版本号**(等价 `xui version`), 与上游 shadcn 的 `add -v, --view` 撞名 —— 取舍是把 `-v` 留给版本, 看源码用 `--view`;打 `xui add -v card` 会报错并指你去 `--view`, 不会让你以为这个开关不存在。
- **静默 `-s/--silent` 只压进度输出**:它压掉"创建了哪个文件"这类过程信息, **命令本身的结果照打**(`list` 的组件表、`view`/`--diff` 的源码与差异、`info` 的报告、`version`、`self-update --check` 的对比), 警告与错误也照打到 stderr。所以 `xui list -s` 给你一份没有表头的干净清单, 可以直接 `|` 给脚本; 升级提示走 stderr, 不会混进被 `>` 重定向的源码里。
- **只展示的参数不吞写文件的参数**:`--view` / `--diff` 与 `--dry-run`、`-o/--overwrite`、`--no-install`、`--strict` 同时给会直接报错(它们本来就不写文件, 静默忽略等于让你以为预览生效了)。**过滤值谁都没命中 = 命令失败(退出码 1)**, 不是"没有差异/没有内容": 前者是"你要的东西不存在", 后者是"存在且一样", 混成一句会让脚本以为拿到了正确的空结果(`-j` 里同时给 `matched=false`, 但退出码也照此)。
- **`--dry-run` 没有任何副作用**(init / add / update 都认): 不建目录、不写文件、不写安装清单、不联网动依赖、不调 `xc` 生成 `.syso`, 措辞一律用"将创建 / 将更新 / 将覆盖 / 将跳过"。
- **`-j/--json` 给脚本与 AI 助手读**: `list` / `search` / `info` / `view`、`add` / `update` 的 `--view` 与 `--diff`、`self-update --check` 都支持。字段形状见 README 的表(空的 `files` / `deps` 一律 `[]` 不是 `null`; 过滤值没命中时靠 `matched=false` 区分"没命中"与"没差异")。别的命令不给: 写文件那条路径的输出是过程日志, 收下 `-j` 又不生效是骗人。
- **退出码**: `0` 跑通(有跳过时 stderr 汇总一句"共 N 个文件被跳过")、`1` 命令失败(含 `--view`/`--diff` 的过滤值没命中)、`2` 只在 `--strict` 且有文件被跳过时出现。默认 `0` 是故意的 —— 保守跳过本地改动是正确行为, 不该让人类手里的 `xui update` 报错; CI/agent 要"没更新干净就失败"就跑 `xui update --strict`(可以配 `--dry-run` 先检查一遍)。
- **`update` 不接 `--all`**:`xui update` 省略组件名就已经是"更新组件目录里已装的全部"; 把没装过的组件也一起拷进来是 `xui add --all` 的事, 两个命令不该混在一个开关里。点名一个**一个文件都不在本地**的组件同样只提示 `xui add <组件>`、不替你装(名字叫 update、行为是 add 的情况在显式点名时也一样不许发生); 已装组件缺的个别文件(跨版本升级新增的共享文件)则照常补齐 —— 那不算装新组件, 不补直接编译不过。
- **裸 `update` 怎么认定"已装"**:组件目录的安装清单里记着 `add` / `update` 处理过的组件(含依赖闭包),裸 `update` 照这份记录刷新;老清单没有这份记录时才按文件推断 —— 至少一个文件在场, 且"文件齐全 / 有该组件的专属文件(只被它引用)在场 / 缺的都只是共享助手"三者之一。跨版本升级给组件新增共享助手文件时, 缺这些文件不算没装过(它们正是要补的); 一个文件都不在本地才只提示 `xui add`。
- **新建项目的两个开关分开**:`-f/--force` 只放开"目标目录已存在且非空"这道闸门;`-o/--overwrite` 才决定能不能丢弃本地改动, 而且与组件文件共用上面那套基线判定(`go.mod` / `main.go` / `README.md` / `AGENTS.md` / `.gitignore` 的基线记在同一份清单的 `project_files` 里)。普通 `xui init [ui目录]` 没有"非空目录"这道闸门(`-f` 会直接报错), 它按同一套基线刷新: 没改过的文件随 CLI 升级, 改过的保留(要丢弃加 `-o`)。重跑 `init -n` 时若 `-p` 与上次不同(或忘了带, 默认 `ui`), 会**另起一套**组件目录与安装清单(骨架文件的基线在旧清单里, 新目录找不到) —— CLI 会提醒一句但不阻断, 之后每条命令的 `-p` 别混用。
- **依赖安装**:`xui init -n` 生成后默认在项目目录执行 `go mod tidy`(生成 `go.sum`), 并在缺 `xc` 时 `go install` 后生成 winres 的 `.syso`;离线或想手动控制时加 `--no-install`(`add` / `update` / `init` 都认): 组件与文档照写, 只是不动 `go.mod`; `init -n` 还跳过 tidy 与 xc(`winres/` 照写, 之后自己跑一次 `xc res make --arch amd64,386`)。
- **升级自己**:`xui self-update [版本]` 跑 `go install github.com/twgh/xui/cmd/xui@<目标>`(默认 `@latest`, 也可 `vX.Y.Z` / `main` / `HEAD` / commit 短哈希)。成没成以"跑新二进制拿到的版本"为准;正在运行的 exe 不许就地覆写, 失败时会把它改名成 `.old` 让路重试一次。`--check` 报"当前版本 / 最新 tag / CLI 最后改动的 tag"三行再给结论, 因此**不接受版本参数**(收下又丢掉会让人以为查的是那个版本)。
- **升级提示**:依据是 `registry.json` 的 `cliChange`(CLI 最后一次改动的 tag)。装的版本低于它, 命令正常跑完后才向 stderr 提示一句;数据源没这个字段(旧镜像)才退回比最新 tag, 并说明这是退路。`-s/--silent` 与 `XUI_NO_UPDATE_CHECK=1` 关闭;本地/`go run` 构建不提示;`version` 与 `info` 不联网拉数据源, 所以也拿不到这个依据。
- **配套运行时版本**:组件源码永远跟着最新数据源, 运行时 `github.com/twgh/xui` 只能按 tag 取, 两者的差值就是编译错误(`undefined: xui.Xxx`,因为组件用了新加的运行时助手而项目钉着旧 tag)。`registry.json` 的 `runtime` 声明与当前这组组件**配套**的运行时版本, 所以 `xui update` 会顺带把项目 `go.mod` 的该依赖升到最新发布版(等价 `go get github.com/twgh/xui@<tag>` **再 `go mod tidy`** —— 只 `go get` 的话 `go.sum` 里会留着上个版本的条目, 看着像没升干净), 运行时的修复也一并带上;`--dry-run` 与 `--no-install` 只打印命令, `go.mod` 里 `replace` 了该模块时完全不动你的依赖; 向上找到的那份 `go.mod` 若**既在当前目录之外、又没要求 `github.com/twgh/xui`**, 也不动它(在临时目录或别人的 monorepo 上层跑 CLI 时, 不该去改一个不相干模块的依赖)。
- **数据源**:默认从官方数据源拉组件(永远最新),自动在直连 / Gitee 镜像 / GitCode 镜像 / 加速代理之间选路;拷到一半某个文件拉不到(镜像限速、临时挂起)会自动换下一个源继续,不会留下半套组件源码。`XUI_REGISTRY` 可指向本地目录或任意 `http(s)://` 基址(离线开发 / 锁定组件版本),显式设置时只走你写的地址、失败直接报错(不静默降级)。
- **下发的文档与组件同源**:`DESIGN.md` / `DESIGN-PITFALLS.md` 也从数据源的 `docs/` 取,不是从 CLI 自带的版本读 —— 这样拿到的组件与说明永远是同一份。拉不通(源里没有 `docs/`、代理限流回了个页面)才退回 CLI 自带的那份, 并在 stderr 说明用的是哪一份。`AGENTS.md` 由 CLI 内嵌模板渲染(它要写 `-p <目录>` 这类路径), 那部分才跟 CLI 版本走。
- **registry.json** 是组件清单:每个组件登记 `files`(要拷的文件,含跨文件助手)与 `deps`(依赖的其它组件)。CLI 只拷这些 `.go` 文件;运行时(`github.com/twgh/xui`)与图标子包(`github.com/twgh/xui/icons`)是 Go 模块依赖,不进组件目录。

---

## 六、组件目录与组件依赖

`xui init` / `xui init -n` 之后你的项目里是(目录名默认为 `ui`, 可用 `xui init <目录>` 或
`xui add -p <目录>` 指定别的名字;本文里不带路径前缀的 `xxx.go` 都指这个目录下的文件):

```
<组件目录>/
  theme.go              主题令牌 —— 你的文件, 随意改
  DESIGN.md             本文
  DESIGN-PITFALLS.md    第八节的完整正文(与本文一起下发, 编号一一对应)
  AGENTS.md             给 AI 助手的目录说明(普通 init 才放; init -n 放在项目根)
  button.go card.go …   组件源码(init 只带基础组件, 其余按需 add)
```

- `AGENTS.md` 随 `init` 下发: `init -n` 放在项目根, `init [目录]` 放在组件目录; 它给 AI 助手
  说明运行方式、组件用法与修改规则。和组件源码一样走安装基线: 重复 init 时没改过就随 CLI 刷新,
  改过则保留(要丢弃加 `-o`); `-f` 只管"目标目录已存在且非空"这道闸门, 不决定覆不覆盖。
- 所有组件是**扁平的单包** `package ui`(一个组件一个文件),互相直接调用,没有子包。
- 几个**跨文件助手**会随依赖一起拷进来,不要删:

  | 文件 | 作用 | 被谁依赖 |
  |---|---|---|
  | `scrollbar.go` | 细滚动条皮肤 + 悬停显隐 | table / tree / combobox / input(多行) / scrollarea / dialog(可滚动内容) |
  | `popup.go` | 弹层骨架(定位、阴影、进出场、打开态重落位/光标判定) | datepicker / timepicker / select / popover / hovercard / menubar / navigationmenu |
  | `backdrop.go` | 弹层背景模糊(抓窗快照) | dialog |
  | `sheet.go` | 侧边面板(复用 Dialog 的模态基座) | dialog 的文件清单(模态分支) / drawer |
  | `menu_model.go` | 菜单条目模型与 `MenuOpt` 构造器 | menu / menubar |
  | `chat.go` | 会话组件的共享基件: 自绘单行文本/图标、按单词边界折行与量高、微光文字、虚线边框 | message / bubble / marker / trace / attachment |

- 组件依赖(registry 里的 `deps`):`card → label`、`dialog → button + label`、`alertdialog → dialog`、`combobox → tooltip`、`menu → tooltip`、`empty/field → label`、`item → label + separator`、`sheet → dialog`、`drawer → sheet`、`menubar → button`、`navigationmenu → button`、`carousel → button`、`data-table → table + input + button + label + select`、`input-group → menu`(复合 addon 的 MenuButton)、`status-bar → tooltip`(条目/抓手的悬停气泡)、`trace → collapsible`(折叠段)、`attachment → button`(动作钮)、`message-scroller → button + scroll-area`(浮动按钮与滚动视口)、`questionnaire → button + input + label`(动作钮 / 自由输入 / 文案)、`float-button → tooltip`(悬停提示气泡);`add` 会自动补齐,不用手抄。`dialog` 的 `files` 还包含 `scrollarea.go` / `scrollbar.go`(可滚动内容用),`alertdialog` 共用 `dialog.go` 的面板/遮罩/模态栈。
- 图标不在组件目录里:用 `github.com/twgh/xui/icons` 的常量(只是一条 SVG path 字符串,只把用到的打进二进制,体积增量 0)。
- 升级:`xui update`(已装组件 + 已下发的文档)或 `xui update button`(只更新该组件及其依赖)。

---

## 七、组件覆盖与已知限制

**覆盖边界**: 对齐 shadcn 官方 Components 侧栏的可安装组件; 侧栏 66 个名字里 63 个已提供, 下面这些条目**不在覆盖范围内**(范围决策, 不是遗漏):

| 上游条目 | 不做的原因 |
|---|---|
| Code Block | 全量对齐要在 Go 侧实现 tokenizer(上游 Shiki 13 语法 + ANSI + Streamdown + 选区感知复制), 本库未提供 |
| Direction | 文字渲染只有 LTR, 没有 RTL 布局能力 |
| Typography | 上游是纯样式文档页, 没有可安装组件, 不做或落成 Label 的标题/段落预设 |
| AI Elements | 暂无需求 |

组件与 shadcn 的对应关系见第四节。以下差异是 **xcgui 能力边界**导致的,改组件代码也补不上:

| 差异 | 原因 |
|---|---|
| Input 的文字/光标/选区/IME 由原生 Edit 绘制 | 都在 DLL 内;只开放字体/字色/占位符色/插入符色/文字内边距。要完全控制就得自绘文字并接管光标闪烁、选区命中、IME 组合窗 |
| 英文长文本折行按字符断行(可能在单词中间换行) | Label 载体是原生 Button, 折行算法在 DLL 内, 不按单词边界; 中文不受影响(第八节 90/91) |
| Dialog 没有 zoom-in-95 / AlertDialog 没有 text-balance | 元素级缩放对自绘元素无效(第八节 47); 自绘文字没有平衡排版能力 |
| 没有 `asChild` / `data-slot` / `data-state` | React/DOM 概念, Go 侧没有对应物 |
| Card 的 `overflow-hidden` / 任意内容圆角裁剪、AspectRatio 的圆角裁剪 | xcgui **会按父元素矩形裁剪子元素**(实测, 见第八节 97), 但没有通用的圆角裁剪/overflow-hidden 语义; `Card.Image/ImageData` 贴卡片外缘时用 `XDraw_ImageMaskRect` 做外缘圆角(见第八节 257), 页脚 / 操作组按外缘位置自绘圆角; 其它任意子内容(如通栏块里的自绘块)需要圆角请自己按路径裁(Avatar 的 CPU 蒙版方案可复用) |
| `--chart-*` 色板只有 5 色, 且中性主题下是灰阶 | 上游同样是 5 个槽位循环; Chart 组件按分类序号取色, 超过 5 类会重复, 要区分请自己给足色板。灰阶下饼图百分比标签按片色亮度在正文色/背景色之间取对比更高的那个(第八节 159) |
| Chart 没有 HTML 的响应式容器/Tooltip 组件联动 | 尺寸完全由布局项决定(建议 `ItemFill` 或给定宽高); 悬停提示卡是元素内自绘的小卡片, 不是 `ui.Tooltip` 弹窗(不抢焦点、不新建小窗) |
| 横向柱用一个选项而不是一个类型 | 上游 recharts 是 `<BarChart layout="vertical">` 的形态开关, 这里同样是 `ChartBar + WithChartHorizontal()`: 几何整套旋转 90°(见第八节 161), 不新增 `ChartKind` |
| 径向图与雷达图的刻度语义 | 径向图每层弧长 = 该分类 / 该类最大值(不是占总量, 那与环形图重复); 雷达图半径 = 该点 / 各轴峰值, **不套数值轴的整齐刻度** —— 套了 305 会被抬到 400, 多边形整体缩一圈, 看着像数据没到顶 |
| 雷达图维度 < 3 时不画 | 两点连不成面, 直接留白(调用方应保证 `len(labels) >= 3`) |
| Calendar 不做 RTL(dir=rtl)/波斯·Jalali 历/timeZone/自然语言日期(chrono-node) | 文字渲染只有 LTR; 历法换算与时区数据是另一套领域库, Go 侧没有 chrono-node 的等价物 —— 绝对/相对日期的键入用 DatePicker 的可输入形态(`ParseDateText`)覆盖最常用场景; 范围色带跨月时在两个月块之间不连续(上游同样是每月一张独立表格) |
| Field 横向 `Content` 的嵌套列只认 Fixed 宽 | xcgui 不会把 Weight/Percent 宽度传给嵌套布局的 Fill 子项(实测子项宽恒为 0, 内容不显示); 组件默认 Fixed 240, 用 `xui.ItemWidth` 覆盖(第八节 101) |
| Field 的必填/校验是 Field 层入口, 不是控件属性 | 上游用原生 `required` / `aria-invalid` 交给浏览器与表单库; Go 侧没有表单提交事件, 必填与校验器统一挂在 Field 上(控件以可选 `FieldValueProvider` 提供值), 组级提交用 `FieldGroup.Submit`; 需要"可空"的校验器自行放行空串 |
| EmptyDescription / FieldDescription / FieldError 默认单行 | 标签本身默认单行截断; 需要多行时对返回的 Label 调用 `SetAutoWrap()` 自动折行并长高(也可用 `SetWrap` + `WrappedHeight` 手动量高) |
| Item 的 Header/Footer 没有自动 space-between, 动作之间用 Item 的行间距 | Go 布局没有 justify-between: 用 `xui.ItemWeight` 给靠左的第一个子项撑开; 行内动作也不再单独套 gap-2 容器(嵌套 Auto 宽不量测原生按钮, 见第八节 104) |
| Breadcrumb 链接/当前页是单行自绘文本, 链接本身不参与 Tab 焦点 | Label 的原生 Button 载体按 `TextWidth` 精确设宽会被内部文本内边距截断(第八节 105); 自绘后不折行、不支持富文本, 链接当前为鼠标驱动; 可点击省略号是可聚焦元素, 正常进 Tab 链 |
| Toggle / ToggleGroup 的 outline 不画 shadow-xs | 上游有 1px 浅投影; 本组件库自绘壳体统一不画阴影(Button/Input 同), 在 Card 底上几乎不可见; `border-input` 与悬停/选中底色完整保留 |
| InputOTP 没有"跨格拖动选择"/Ctrl+A 全选 | 每格是独立的原生 Edit, 选择语义无法跨格; 复制/剪切整段验证码也未做(粘贴方向完整) |
| Select 弹层没有 radix 的 scroll-up/down 悬停自动滚按钮 | 自建弹层用 ScrollArea 承载, 滚轮、↑↓/Home/End 与可打印字符 typeahead 都可用(见语义表); 悬停自动滚需要内容区上下命中带 + 逐帧滚动, 后续有需求再加 |
| Select 不搬 antd 的形态变体 / 三档尺寸 / 自定义渲染 / 虚拟滚动 | 统一走 shadcn 触发区壳体与 `popoverPanel` 卡片, 尺寸只保留 default 32 / sm 28; 不提供 `variant` / `large`·`small` / `optionRender`·`popupRender`·`tagRender` / `classNames`·`styles` / `getPopupContainer` 等样式与 DOM 钩子, 也不做虚拟滚动(ScrollArea 全量建行, 高上限 320); `status: warning` 不搬(只取 error → invalid); `labelInValue` 由回调直接回传完整 `SelectItem` 替代 |
| TreeSelect 不搬 antd 的形态变体 / 三档尺寸 / treeLine / treeIcon / switcherIcon / 自定义渲染 / 虚拟滚动 / 受控属性 | 统一走 shadcn 触发区壳体与 `popoverPanel` 卡片, 尺寸只保留 default 32 / sm 28; 弹层不画连接线、chevron 固定 lucide, 节点图标走 `TreeNode.Icon` 数据字段; 不提供 `variant` / `large`·`small` / `treeTitleRender`·`tagRender`·`maxTagPlaceholder`·`dropdownRender` / `classNames`·`styles` / `getPopupContainer` / `virtual`; `treeNodeFilterProp` 默认只匹配 value 的口径不照搬(默认 Title + Value, 同 Select); `fieldNames` / `treeDataSimpleMode` / `labelInValue` 由固定结构体字段与直接回传 `*TreeNode` 替代; `checkable: false`(单节点不出复选框)用 `DisableCheckbox` 表达; 受控 `open / searchValue / treeExpandedKeys / treeLoadedKeys` 用读取方法 + 程序化写入替代 |
| Popover / HoverCard 进场只淡入, 没有 zoom/slide | 自建阴影窗能稳定动画的只有元素 alpha; 整窗位移/缩放会闪或崩(第八节 47/64), 离屏测量与淡入都在第八节 115/116 |
| Popover 不搬 antd 的箭头 `arrow` / 自定义底色 `color` / 样式钩子 / `fresh` | shadcn popover 无箭头, 阴影异型窗叠箭头会破坏圆角与投影; 卡片底色走 `Popover` 令牌, 不做组件级颜色覆盖; `classNames / styles / getPopupContainer / overlay*` 是 DOM 概念; 内容由 Go 构建回调生成, 默认构建一次, `Refresh` 更新、`WithPopoverDestroyOnHide()` 每次重建, 不需要 React 式 `fresh` 缓存开关; 默认触发保留 Click(shadcn 口径), 悬停/焦点/右键需显式组合 `WithPopoverTrigger` |
| HoverCard 内容可鼠标交互, 但非激活窗口不接收键盘焦点 | WS_EX_NOACTIVATE 不抢前台, 这是"悬停预览不打断输入"的前提; 键盘聚焦触发区仍可打开卡片, 但卡片里的控件要键盘操作时用 Popover |
| ScreenPopup 默认拿不到键盘焦点 | 与 HoverCard / ScreenToast 同为非激活窗口: 鼠标悬停与点击正常, 但输入框/文本域无法输入, ESC 也不会被面板收到。需要输入时传 `WithScreenPopupFocusable(true)`: 显示仍不抢前台, 用户点击弹窗后才激活, 输入/ESC 可用, 且失焦不自动关; 或改用 Popover / Dialog。它是单个常驻面板, 默认不自动关闭(可设时长, 计时不因悬停暂停)、不堆叠 —— 需要通知流用 ScreenToaster |
| Command 过滤是包含匹配, 不是 cmdk 的模糊评分; 没有 CommandDialog 类型 | 语义覆盖最常用的搜索/键盘选择; 命令面板弹窗用 `ui.NewDialog` + `Command` 组合 |
| Avatar 只接受本地图片或 `image.Image`, 不支持远程 URL/动图 | 圆形裁剪在 Go 侧生成 RGBA 蒙版; 远程下载与 GIF 播放属于应用层 |
| Sheet 面板没有 shadow-lg, 内容超出面板高时裁剪 | 窗口内的元素没有可用的圆角投影; 内容区高度是面板剩余空间, 需要滚动时在 `Content()` 里放 ScrollArea |
| Drawer 只能从抓手起拖, 且没有 vaul 的橡皮筋阻尼 | 内容区任意位置起拖会与文本选择/按钮点击冲突; 阻尼动画会增加一套每帧缓动, 当前用"跟手 + 松手回弹"覆盖核心手势 |
| Menubar 弹层超高不滚动 | 位置会夹进工作区, 但菜单本身没有滚动条; 需要滚动得自己控制菜单条目数量 |
| Menubar 的条目几何与勾选/单选指示器沿用旧版 | base-nova 是根 h-8 / 条目 28 / 弹层 min-w-36 / 子菜单 min-w-24、指示器在右; 现实现是根 36 / 条目 32 / 弹层 192、指示器在左。改动需要给 Button 补高度/内距覆盖(触发区 24 高)并整页回归, 暂未调整 |
| Menubar 没有 Alt 键访问与 typeahead | 原生 Windows 菜单的 Alt 导航挂在系统菜单栏上; 自绘触发区只覆盖 Tab/方向键这一套可访问路径 |
| NavigationMenu 内容里只有 `Link` 链接行支持键盘高亮/Enter | 视口是非激活窗口, 不接收键盘焦点: 键盘交互由触发区接管(↓ 进入内容后 ↑↓/Home/End/Enter), 自定义放进内容的控件只支持鼠标操作 |
| NavigationMenu 的链接说明只有一行(超宽省略号), 上游是 line-clamp-2 | 链接行高固定 60(标题 20 + 间距 4 + 说明 20 + 上下 16); 两行说明会让每个菜单的视口高度随文案跳变 |
| NavigationMenu 只做共享视口模式, 没有 Sub / viewport=false / Indicator | 每个触发区各开一块弹层可以用 Popover 组合; 视口下方的小箭头(Indicator)在 shadcn 默认示例里也不启用 |
| Carousel 高度必须显式给(构造参数 cy) | 网页里轮播高度由最高的一页撑开; 自绘容器没有可靠的离屏量高通道, 需要随内容长高时把高度交给外层布局控制 |
| Carousel 的按钮槽位固定占 96(左右/上下各 48) | 与 shadcn 示例外层 `px-12` 等价; 不需要按钮时用 `WithCarouselControls(false)`, 内容会占满整个根元素 |
| Carousel 拖拽按"最近一页"吸附, 没有 velocity 惯性 | 桌面鼠标够用; 触摸手势、RTL 与 wheel 翻页未做(embla 的这些能力不在 shadcn 核心弹层语义里) |
| Progress 的不确定态是"短条往返", 上游是空轨道 | shadcn 的 indeterminate 只暴露 `data-state`, 指示器平移到轨道外; 短条往返是"进行中但未知进度"的通行视觉(见第八节 145) |
| Progress 值过渡的缓动是运行时过渡表的 CSS `ease`, 与 `transition-all` 的默认曲线略有差异 | 时长(150ms)、从当前宽度续跑、中途改值不跳变均已对齐; 运行时过渡表只提供这一套缓动, 150ms 内的视觉差异不可辨 |
| Slider 是一个焦点元素, 键盘只调整"当前操作滑块" | 桌面 Tab 惯例是整条滑动条一个焦点; radix 的每 thumb 独立 roving tabindex 需要子元素级焦点, 与自绘单元素冲突(见第八节 144) |
| Sidebar 没有移动端 Sheet 分支 | shadcn 的 `isMobile` 是浏览器媒体查询(窗口 <768px 时把侧栏换成 Sheet); 桌面窗口没有"移动端"这一层, 窄窗口用 offcanvas/icon 收起即可; 没有做断点自动切换 |
| Sidebar 的菜单按钮只支持文字 + 图标 | 上游 `SidebarMenuButton` 接受任意 children(团队切换器、用户卡的"头像 + 两行文字 + 尾部 chevron"); Go 侧是固定形态, 这类内容用 `Header()` / `Footer()` 自己拼容器 |
| Sidebar 的动作钮(菜单项右侧 …)只支持鼠标点击 | 原生 Button 会截走子元素的鼠标事件,BnClick 仍会发到整行 —— 动作钮只能做成按钮内部的命中区, 且键盘激活一律算整行(见第八节 158); 分组标签的 + 是普通 Element 的子元素, 鼠标/键盘都可用 |
| Sidebar 图标栏里内容区仍可滚动 | 上游 icon 折叠是 `overflow-hidden`(只能靠 tooltip 辨认); 我们的 ScrollArea 仍保留滚动/滚动条, 长菜单在 48px 栏里也能滚到 |
| DataTable 没有行拖拽 | 原生 List 没有行拖拽; 排序 / 筛选 / 分页之后"看到的位置"与原始行下标不是一回事, 拖拽落点要由业务定义(是否改原始顺序、跨页怎么放、筛选下隐藏行怎么算), 组件不替调用方决定 |
| DataTable 的表头拖拽只能换显示顺序, 不改 `DataColumn` 下标 | `Render` / `FilterOptions` / 排序键都用稳定的列名下标记; 拖拽只重排 `order`(隐藏列的位置也保留), 避免换位后 Facet / 自定义渲染回调错位 |
| DataTable 的中文按 UTF-8 码位排序 | Go 侧没有中文拼音排序; 数字/英文自然排序已对齐, 业务口径用 `DataColumn.Compare` 覆盖 |
| DataTable 的表头排序只能鼠标点击 | 表头是原生 List 的内部元素, 不是独立的可聚焦控件, 也无法挂键盘处理; 工具栏与页脚的按钮/下拉是普通控件, 正常参与 Tab 遍历 |
| Bubble 的反应条只接受文字, 不渲染 emoji | 自绘文字走系统字体, 常规字体没有彩色 emoji 字形(会画成方块或空白); 上游示例是 `<span>👍</span>`。需要图形化反应时用短文字或自绘图标 —— 胶囊的叠边/悬停/点击语义完整 |
| AttachmentGroup 换行排列, 没有横向滚动吸附 | 上游是 `overflow-x-auto + snap-x` 的触摸横滑组; 桌面鼠标下横向滚动会把附件藏出视野, 这里改成 flex-wrap 全部可见(间距 12)。需要横排单行时自己放进横向流容器 |
| Attachment 垂直朝向的动作钮排在内容下方右侧 | 上游用绝对定位压在媒体块右上角; 自绘布局里动作钮是普通子项, 压在媒体上会与图片/图标叠字, 改为随内容流排在右下 |
| MessageScroller 没有 IntersectionObserver / MutationObserver / content-visibility / 底部渐隐遮罩 | 桌面端用条目矩形实测代替观察器(滚动时按需量测可见集), 视口裁剪由原生滚动视图完成; 遮罩渐变会与自绘内容/滚动条叠色, 不做 |
| 菜单的键盘循环与关闭拦截由原生菜单接管 | 原生菜单不暴露"方向键到端点是否折回"的开关, `WithMenuLoopFocus` 无法提供; 同一条阻塞弹出路径也拦不住关闭(菜单返回时已销毁), `OnOpenChangeVeto` 只对"即将打开"询问 |
| MessageScroller 的浮动按钮只承载图标, 不支持自定义内容 | 上游 `MessageScrollerButton` 的 children/render 可换成任意内容; 这里方向/出现条件/过渡已内置, 变体与尺寸档可用 `WithMessageScrollerButtonStyle` 换, 但没有自定义 render 槽 |
| MessageScroller 不做触摸 / 键盘滚动, 滚轮固定 60px/格 | 视口是原生 LayoutFrame, 自身不是可聚焦控件; 触摸板走系统滚轮消息; 60px = 原生 3 行步进(见第八节 193) |
| Questionnaire 的键盘操作要先点一下选项 | 选项行是整块自绘的单选/多选行, 不是独立可聚焦控件(整个问卷只保留自由输入进 Tab 链); ↑/↓、←/→、Enter、Ctrl+Enter 与字母/数字快捷键由宿主窗口 KeyDown + 当前问卷的焦点判定接管, 鼠标点过选项后生效; 自由输入聚焦时快捷键让位给文字输入 |
| Questionnaire 的选项行是自绘指示器, 不是 Checkbox / Radio 控件 | 行要整块可点、指示器与多行文字垂直对齐、右侧还要放快捷键角标, 原生控件拼不出 44 高的整行命中区; 单选互斥、多选切换、禁用行与校验边框都在组件内实现 |
| FloatButton 的投影是三层半透明黑近似, 不是真高斯模糊; 组展开被父容器裁剪 | 窗口内元素没有可用的投影 API(CSS box-shadow 的模糊等价物), 层数越多越柔但边缘始终是同心轮廓; `FloatButtonGroup` 的条目是触发钮的**同父兄弟**, 父容器按矩形裁剪子元素, 所以组只能在自己的容器内展开 —— 要跨面板悬浮, 把组建在更高一层容器里并在该层最后创建; antd 的 BackTop(滚动到阈值才出现)也未内置, 用 `ScrollArea` 的 `ScrollToTop` + 自己的显隐逻辑组合 |
| Indicator / Ribbon 的包裹层占绘制带, 状态色不属于 shadcn 令牌 | xcgui 的元素绘制与子元素绘制都被裁剪在自身矩形内, 所以包裹形态不能用 antd 的绝对定位溢出不占位: 右侧留"半宽 + 1px 环"、上下对称留"半高 + 环"(行按包裹层整高居中, 对称留带让内容仍与未包裹兄弟对齐), 包裹层 Auto 宽高 = 内容 + 绘制带; 缎带在伸出侧留 8px(左上方时子卡片向右让 8px 并少 8px 宽)。独立形态忽略 offset, 原生提示绑在包裹层(不在画出来的指示器上)。success / processing / warning 的语义色在 neutral 主题里没有对应令牌, 按与 toast 相同的做法在组件内固定亮 / 暗两套色值; 自定义底色(计数 / 缎带)的文字色按亮度自动挑对比色(antd 固定白字); processing 扩散环周期为 1s(运行时 Spin), 非 antd 的 1.2s |
| Descriptions 是纯文本网格模型: `Label / Content` 只收字符串, 列宽等分不按内容伸缩, 默认不按屏幕断点自动改列数 | antd 的 `label / children` 是任意 ReactNode、带边框用浏览器 auto table layout、`column` 对象默认按屏幕断点级联(小屏降到 1~2 列)。本库改为同步量测的自绘文字网格(折行与行高确定, 无异步高度跳动), 列宽 N / 2N 等分, 响应式列数由显式容器断点 `WithDescriptionsResponsive` 决定(桌面列表常嵌在窄卡片, 按容器宽判定更可控); 富内容(徽标 / 按钮 / 链接)用 Card / Item 组合, 或放进 `Extra()` 槽位; `span` 只收整数 / 负数填充(不做响应式 span 对象) |
| Image 的图片来源是本地 / 内存而非 URL, 预览层是宿主窗口内覆盖层且无遮罩模糊 / 触摸 / 回弹 | antd 通过浏览器 `<img>` 抓远程 URL, 预览用 React portal 挂到全屏节点, 支持 `mask.blur`、双指缩放与拖出回弹。桌面版由调用方下载后再用 `WithImageSrc` / `WithImageBytes` / `WithImageData` 传入(标准库解码 png/jpeg/gif); 预览覆盖图片所在宿主窗口的 Body(含自绘标题栏, 顶部控制钮距顶 40 让开 30 高的标题栏)而不是新开屏幕窗口; xcgui 没有可跟随拖拽的可重现背景模糊, 遮罩只支持开关与不透明度; 无触摸手势, 拖拽实时夹紧在边界内不回弹; 无 `classNames` / ReactNode 自定义节点 / 旧属性别名 | antd image 交互 + 第七节能力边界 |
| Card 的 hoverable 没有外投影; actions 不可聚焦; 页签卡片不内建 `tabList` | 元素绘制裁剪在自身矩形内(见第八节 255), 画不出 antd 的三层 `box-shadow`, 悬停"浮起"用描边加深 + 底部内阴影近似; Grid 格子同理用 Accent 底色高亮。antd 的 actions 本来就是不可聚焦的 span, 本库保持鼠标命中区(需要键盘可达的操作用 `CardFooter` + `Button`)。本库卡头是内容区里的组合而非内建 head, 页签卡片用 `Card` + `Tabs` 组合(不内建 `tabList` / `tabProps`); `Card.Meta` 头像槽由调用方建现有控件; `loading` 会隐藏全部内容子项(含放在内容区里的卡头), 操作组保留 | antd card 的 interactions + 第七节能力边界 + 第八节 256 |
| AutoComplete 只支持内置单行输入框与全量建议行 | 没有多行 TextArea / 任意子控件嵌入与虚拟滚动: 建议列表用 ScrollArea 全量建行(同 Combobox / Cascader), 单行输入由原生 Edit 承载; 需要多选 chips 用 Combobox, 需要"必须从候选中选"用 Combobox 输入形态 |
| Transfer 不开放自定义渲染 / 自定义操作文案 / 自定义页脚 | 行固定为复选框 + 文本(+ 单向移除钮), 操作列固定 32 宽图标钮; 复杂行内容用 data-table / tree 或自行组合; 分页页脚固定"‹ 当前/总页 ›", 不搬 antd 分页时的全选下拉与 selectAllLabels |
| Transfer 的搜索框用原生 Edit 承载, 列表行 / 按钮 / 复选框是单元素自绘 | 行不是独立可聚焦控件: 根元素一个 Tab 站点, 用 ↑↓ / ←→ / Space / Enter 操作(鼠标点击行同时把焦点给根元素); 搜索框是原生 Edit 可正常输入 / 选中 / IME, 但 Tab 进入顺序是根元素在前、搜索框在后; 滚轮在列表到边界 / 内容不足时手动转发外层 ScrollArea(见第八节 246); 滚动条是自绘 6px 细条(命中区 10px), 可拖拽滑块 / 点击轨道, 没有原生滚动条的箭头按钮与轨道翻页动画 |
| InputNumber 键入过程中不即时应用 formatter | antd 在 userTyping 时也调用 formatter 并恢复光标; 本库输入框是原生 Edit, 每次键入重写文本会打断光标与输入法, 所以键入时只解析(parser / 默认剥符号), 提交 / 步进 / 失焦 / 程序化写入时才格式化展示 |
| InputNumber 不设默认上下界, 尺寸只取 default / sm | antd 的 ±MAX_SAFE_INTEGER 是 JS 数值上限, 定点十进制不需要; 尺寸档与库内 Select / DatePicker / TimePicker 统一为 32 / 28, 不做 large; warning 状态映射为 destructive 错误样式(受控超范围同样以错误样式标出) |
| InputNumber 的步进按钮不吸附手输值 | antd InputNumber 的 step 只决定每次步进量; 本库既有 `Input.WithStepper` 保留「提交吸附到 min + n×step」的轻量步进器语义, 两者互不影响, 需要刻度吸附时用 `Input` + `WithStepper` |
| Mentions 不支持 JSX 旧写法 / 自定义渲染 / 形态变体, 弹层宽度按内容自适应 | 只取 `[]MentionsItem` 数据驱动与字符串标签 / 空态文案; 不提供 variant / size / classNames / styles / popupRender / 自定义清除图标; 弹层宽 = max(180, 最长条目 + 24), 列表高上限 250, 锚定前缀行(不按整个输入框底部); `split` 缺省值按 rc-mentions 源码取 `" "`(antd 文档默认列留空); 光标落在已有提及词内部时整词替换到词尾(rc 只替换 `[前缀, 光标)`, 旧名字会残留在后面拼成两个名字) |

其余与上游的细小差异(逐项语义、变体映射)已在第四节的两张表里列出。

---

## 八、xcgui 踩坑全集(索引;完整条目见同目录 DESIGN-PITFALLS.md 第八节)

> 编号稳定, 只增不改; 源码注释里的"见第八节 N"按编号查。
> 每条的现象 / 根因 / 修法 / 实测都在 **DESIGN-PITFALLS.md** 的第八节, 下面只列编号与标题。

- **1** 渲染模式二选一
- **2** 2000 回调上限
- **3** 背景管理器累积上限 20
- **4** 主题切换必须 Redraw
- **5** 模态窗口销毁
- **6** DPI(实测 DPI=144 修正)
- **7** Edit 自绘
- **8** 字体
- **9** 拷贝模式的代价
- **10** 元素绘制裁剪
- **11** 实心按钮 hover 用透明度
- **12** cy=0 的控件高度就是 0
- **13** 窗口背景必须用 Leave 状态注册
- **14** 标题文字默认白色
- **15** 窗口样式按标志位组合
- **16** focus-visible 需自行跟踪焦点来源
- **17** 元素 paint 回调里能画位图、也能画 SVG;图标走专用管线
- **18** `XWnd_SetWindowPos` 吃物理像素
- **19** 原生 ComboBox 必须先 `CreateAdapter`
- **20** SliderBar 的滑块几何
- **21** 原生滚动条要手动收敛
- **22** SliderBar 的滑块按钮在 hover 时会冒方块
- **23** 原生绘制的文字不要自己再画一遍
- **24** 异型透明窗口可以做到真透明,且背景对象支持圆角
- **25** 别跟原生 SliderBar 的滑块按钮(原生 Button)纠缠, 要么全套压制要么完全弃用
- **26** Slider 几何要对齐 radix
- **27** `XDraw_FillRoundRect`/`XDraw_DrawRoundRect` 的 nWidth/nHeight 就是圆角半径
- **28** 不整体填充的透明元素必须在 onPaint 开头先铺宿主底色, 否则上一帧像素残留
- **29** LayoutEle 布局语义与文档直觉不符, 全部经实测
- **30** ComboBox 原生弹层的样式接管路线
- **31** xcgui 字体的 size 单位是 pt(磅), 不是像素
- **32** 本文的 API/行为结论对应 xcgui 1.4.3
- **33** Dialog 用"窗口内覆盖元素"实现
- **34** Dialog/文字/量测的一批实测结论
- **35** 暗色下的"半透明令牌 + /NN 修饰"必须做 alpha 乘法
- **36** 原生菜单皮肤的一批实测结论
- **64** 菜单弹窗转阴影窗 + 进场动画的一批实测结论
- **37** 页面容器 Show(false)→Show(true) 后内容空白
- **38** 自绘标题栏的无框窗口组合与鼠标穿透
- **39** 窗口布局(EnableLayout) + 阴影窗口 + 自绘标题栏的一批实测结论
- **40** 原生 List 皮肤接管路线
- **41** LayoutEle 纵向(列)布局也会"溢出换列"
- **42** 原生 Tree 自绘皮肤(Tree 组件实测, 载体路线同 40)
- **43** 图标抗锯齿: 直通 D2D 几何填充(`d2dicon.go` + `icons.go`)
- **44** lucide 图标资源预处理(生成 `icons/` 子包的常量表)
- **45** hover 过渡动画(运行时 `anim.go`)
- **46** 重绘节流 `XC_SetPaintFrequency`(实测; 顺带记一条空操作 API)
- **47** 弹层 / 对话框进出场动画(运行时 `presence.go`)
- **48** `XC_GetTextShowRect` 的 width=0 是"按一个字符宽折行", 不是"不限宽"
- **49** Tooltip 被"迟到的 MouseLeave"秒关: 密集元素上会表现成"提示根本不显示"
- **50** Tooltip 是深色气泡, 压在深色背景上肉眼容易漏看
- **51** 隐藏容器里建的 Tree, 首次显示"只有行底和 chevron, 文字全空"
- **52** ComboBox 弹层高度: 内容高 = n×(项高+1) + 2×pad + 5, 取该值才无滚动且留白对称
- **53** Pagination: 折叠必须"恒定槽位", 且组件在 OnChange 前不要用立即重绘
- **54** 元素销毁事件会为子元素逐个触发(含嵌套), 顺序在窗口 `XE_DESTROY` 之后
- **55** 布局尺寸语义实测全集: `Fill` ≠ "剩余空间", `Weight` 只在父级尺寸"确定"时生效
- **56** Card 是布局容器: 内容区随卡片尺寸自动联动
- **57** 异型透明窗(Shaped)的"整窗透明度"只认第一次调用, 之后永远冻结
- **58** 独立置顶小窗不跟随主题切换重绘, 也不在"已注册窗口"清单里
- **59** "Auto 高的元素"挂在错的父级里时, 它内部 Fill 子项的宽度会按
- **60** "自适应列宽"依赖元素宽度, 而宽度是布局算出来的 —— 必须订阅元素尺寸事件自愈
- **61** 自绘组件的"宿主底色 + 组级半透明"合成规则
- **62** hover 过渡的"最后一帧"不再触发重绘 —— 二值可见物(下划线)淡出会永久残留
- **63** 开着对话框最小化再还原 = 整窗元素绘制/命中全灭, 只能"最小化前挂起、还原后重显"规避
- **65** COM 直通的参数传递(386 / amd64) + "浮点形参"的完整解法
- **66** 页面滚动容器 = 原生 `LayoutFrame`(布局框架)的实测语义
- **67** 自绘标题栏的"最大化/还原"按钮:用 `Button_Type_Max`, 别自己调 `MaxWindow`
- **68** 原生 ComboBox 默认带中文字间距, 弹层 ShapeText 没有 → 打开下拉时文字会"变紧"
- **69** ComboBox 弹层: 原生弹层能转异型透明窗, 但整窗 alpha 淡入不可靠 —— 已取消进场淡入
- **70** Presence 的键必须全局唯一: 撞键 = 新弹层"全透明但仍在", 表现为点击没反应
- **71** 异型/阴影弹窗里, 元素的布局坐标原点是窗口矩形原点(含阴影边距), 不是可见区(卡片)原点
- **72** 手动创建原生 ListBox 做自绘列表(时间框弹层)的实测语义
- **73** 复用的 Shadow 弹窗做淡入: 整窗 alpha 冻结 / 窗口白底 / apply 互搏 / 过渡挂错窗口 / 首帧残留 / DLL 无效句柄 —— 五个坑叠一起才是"闪烁、抖动、闪退"
- **74** 弹层夹边界必须用"显示器工作区", 不是屏幕高度
- **75** 通知(Toast)用窗口内单元素自绘, 悬停暂停走窗口级 GetStayEle, 位置动画必须整窗重绘
- **76** 自绘标题栏窗口的封装: `EnableLayout` 必须调, 双击判定别看 `GetStayEle != 0`, 最大化不用手动去阴影
- **77** 只隐藏不销毁的辅助小窗会让进程挂在 `Run()` 里
- **78** 输入框的内嵌按钮: 动作要放在 `LButtonUp`, 不能放 `LButtonDown`
- **79** 密码框遮挡符默认是 `*`, 要显式设成实心圆点
- **80** 原生 `Edit` 的内边距必须自己给(多行尤其)
- **81** 内嵌按钮在任何状态都要吞掉点击, 否则连点会选中文字
- **82** 原生 `Edit` 不继承窗口字体, 必须显式 `SetFont`
- **83** paint 回调里换过的字体必须还原, 否则会带偏原生文字
- **84** `EnablePassword` 切换不会重排字符步进, 切换后必须手动触发一次重排
- **85** 焦点环/校验环画在元素内部, 内嵌控件要按环宽内缩
- **86** 按钮组(ButtonGroup)的布局/绘制语义
- **87** 持续旋转动画(spinner)与图标旋转
- **88** 高 DPI 下"文字/图标/壳体按下位移不一致"
- **89** 元素半透明时, 同色图元重叠会二次叠色
- **90** 折行文本的高度与 Auto 布局重排
- **91** AlertDialog / 多层模态 / 折行量测的一批结论
- **92** 过渡"到位的那一帧"必须重绘, 否则屏幕停在倒数第二帧
- **93** "宽度被布局拉伸的 Auto 高组件"要自己重算高度, 且改动要逐级通知祖先
- **94** AspectRatio(比例容器): xcgui 没有 aspect-ratio, 只能"宽度驱动高度 + 批量重算"
- **95** CardFooter 的内边距用"内层内容区的元素 padding + 上下外边距"表达, 子项别直接挂在页脚上
- **96** 窗口级 `AdjustLayout` 会重排窗口直属的绝对定位覆盖层(Toast), 不能拿它当"全局重绘"
- **97** 父元素按矩形裁剪子元素; Collapsible 的高度动画可以直接靠它遮罩
- **98** 滚动条的 alpha 是"悬停显隐"状态, 不能跟着弹窗整组淡入一起设置
- **99** 右键触发区与菜单自适应宽度的一批实测结论
- **100** `XDraw_SetFont` 会重置文本对齐状态
- **101** 横向布局里的嵌套布局只认 Fixed 宽(Weight/Percent 不会传给 Fill 子项)
- **102** 元素重排后必须整窗重绘, 否则旧位置文字留下重影
- **103** `XEle_SetPadding` 可用于布局元素; 用带外边距的子容器当 padding 会让 Fill 行超宽
- **104** 横向 Item 的 Content 不能靠 Weight 吃剩余宽度, 要算成 Fixed
- **105** Label 按 `TextWidth` 精确设宽会被省略号截断
- **106** 连续动画: 共享宿主窗口定时器 + 局部矩形重绘 + 只在看不见时停表
- **107** 不透明的圆角控件不要先铺方底擦色
- **108** 原生 Check 按钮不处理键盘激活
- **109** Label 载体的默认上下 border 会裁掉 g/p 的下伸部
- **110** `XEdit_SetTextAlign` 是生效的; 用它给文字"顶居中"的反而是 border 技巧
- **111** 同一窗口里多个高度过渡, 每帧会画出"半新半旧"的中间态
- **112** 真彩/暗色里"整块被填成灰色"的焦点环, 十有八九是漏了"内芯重新铺底"
- **113** 分段拼接的边框(多个格子共享边)必须按"组"算圆角, 且擦边只擦中段
- **114** `Enable(false)` 挡不住鼠标聚焦原生 Edit
- **115** 隐藏窗口里量不出布局的 Auto 高, 要"离屏显示一次"再量
- **116** 不抢焦点的悬停弹层不能走 KillFocus 关闭
- **117** 圆形头像图片: RGBA 蒙版 + `XDraw_ImageEx` 在 D2D 下可用
- **118** 长页面滚到底后, 深层嵌套卡片的命中区与绘制位置可能不同步
- **119** `XWnd_SetWindowPos` 的位置是物理像素, 尺寸是逻辑像素
- **120** 窗口内的侧边面板滑入 = 平移面板及其直接子元素
- **121** 拖拽关闭不能清掉主 presence 过渡
- **122** Menubar 不能用原生菜单做弹层
- **123** 子菜单必须是激活弹层, 父层要在焦点转移期间"免疫失焦"
- **124** 普通 Element 在布局里的 Auto 宽会解析成 0
- **125** `XWnd_GetRect` 返回逻辑像素, `wapi.GetWindowRect` 才是物理像素
- **126** 原生 Edit 的滚动条子元素是"延迟创建"的, 整树 Show(true) 会在第二次显示时把它们点亮
- **127** 相邻弹层之间不能留缝, 光标归属要按"窗口矩形"而不是卡片矩形判定
- **128** 窗口直属的绝对定位浮层要用"布局项置位置"钉住, 才扛得住一切窗口级布局趟
- **129** 容器的内边距不能用子项外边距表达: Fill 子项会按父级全宽解析并溢出
- **130** 横向行里 Weight 宽的嵌套列, 其 Fill 子项要由容器按实测宽锁 Fixed(并在尺寸变化时重新锁定)
- **131** 宿主置顶(SetTop)时, 自建弹层窗口必须用 HWND_TOPMOST; 原生菜单/下拉不用改
- **132** 原生 `XMenu_Popup` 在副屏(显示器原点非 0,0)上把"显示器矩形 × DPI"当边界钳制, 弹层严重错位; 落位要在 Popup_Wnd 回调里用 `SetRect` 自己算
- **134** 原生子菜单的 Y 会把它的底边夹进"父弹窗矩形底边"的缓存值 —— 父弹窗被我们挪过就整体错位一整行
- **135** NativeComboBox 自绘下拉的"屏幕边界"不能写死主屏
- **133** "上方放不下就翻到下方"的判断不能拿虚拟屏原点 (0,0) 当边界
- **136** `Presence` 幂等: 值已经等于目标值时不起过渡、也不会回调 done —— 靠 done 落终态的组件会"布局变了但屏幕没重绘"
- **137** 非激活弹层里的普通元素没有原生 hover 状态、也没有 MouseMove —— 链接悬停与"指针进入内容"都要自己轮询
- **138** 在 KeyDown 回调里同步 `XWnd_SetFocusEle` 会把同一次按键重新派发给新焦点, ←→ 一次移动两项
- **139** 面板 `resize` 之后还有一次布局趟, 会把手动写的滑入位移原地复位
- **140** 元素鼠标事件不冒泡; 拖拽要"窗口级起手 + 捕获元素跟手"
- **141** 循环轮播的折回要用"正模"
- **142** Button 的元素高 = 视觉高 + `pressShift`(按压位移预留), 容器要按"视觉高"居中, 不要按元素高
- **143** Radio 的原生互斥不要逐项手动取消, 键盘搬焦点必须推迟到消息循环
- **144** Slider 的"值数组 / 垂直方向 / 滑块热区"三条几何结论
- **145** Progress 的 max / 不确定态 / 带标签形态
- **146** Switch 的空格键、禁用与 aria-invalid
- **147** Input Group: 内层输入框必须是"裸输入", 焦点环由容器画
- **148** 布局容器放进自建弹层时: 位置参数会被布局覆盖, 内边距只能用元素 padding + 子项锁 Fixed 宽
- **149** xcgui 会把 9pt 及以下的常规字重画成宋体, 从字体文件创建可绕开
- **150** 按钮类文字的 Vcenter 不需要上移 1px
- **151** 中文文本的 Vcenter 要上移半个逻辑像素(只调中文)
- **152** 可聚焦元素(EnableSwitchFocus)的 ←/→ 会被框架当成"切换焦点", 键盘处理必须挂在窗口级
- **153** 分页的三个显示形态与"焦点环画在条目上"
- **154** 转圈图标切出加载态时要显式 `xui.Spin(hEle, false)`
- **155** 标签栏整块是一个 Tab 站点(roving focus), 单标签不能再各自可聚焦
- **156** 提示气泡的四方向定位与"每实例一个过渡键"
- **157** 可调分栏: 百分比换算像素要按累计边界取整, 拖动以分组为坐标原点
- **158** 侧边栏: 原生 Button 会吞掉子元素的点击, 动作钮只能做内部命中区
- **159** 图表: 曲线要自己采样, 悬停要走窗口级命中, 片内文字要按对比挑色
- **160** 平滑的扇形: `XDraw_FillPolygonF` 在 D2D 下没有抗锯齿, 而直通 D2D 拿到的渲染目标没有元素变换
- **161** 横向柱 / 径向 / 雷达: 直角坐标几何可以整体旋转, 但极坐标的命中与量程各有一套语义
- **162** 数据表格: 表头排序图标要挂在 Table 的表头绘制回调里, 点击用 Header_Click
- **163** 输入框的清除按钮: 程序化 SetText 不发变更事件, 内嵌件命中区又是 paint 时建的
- **164** DataTable 的高度: Auto 父级里的 Weight 子项不会撑高, 连 `ItemMinSize` 也不行
- **165** Input Group 复合 addon: 外扩量要加在 addon 上, 按钮高度按尺寸档算
- **166** 文本域自动长高: 行数取原生 Edit 的显示行数, 重排只交给 ScrollArea 框架
- **167** 单元格扩展绘制要走 Table 的内部钩子, 列索引在 `pItem.ISubItem`
- **168** 自绘单元格必须把原生文本清空
- **169** 删列重建列结构: `DeleteColumnAll` 之后必须重建行适配器
- **170** 勾选列与原生单选解耦: 在 `LButtonDown` 里命中测试并吞掉消息
- **171** 分面筛选比的是单元格原始文本, 不是画出来的内容
- **172** 布局项"收起"要同时把宽度和边距归零
- **173** 原生菜单是模态的: 打开期间的重绘会被它关闭时的"还原屏幕"盖回去
- **174** 列头菜单的锚点用绘制缓存里的表头矩形, 不要 `PopupAtCursor`
- **175** 分面筛选面板用 Popover + Command, 触发区是自绘胶囊
- **176** 表头悬停底色与列拖拽: 原生表头只改项状态、不重绘, 必须订阅表头元素的鼠标事件
- **177** 屏幕通知用"每条一个异型置顶小窗", 动画要挂宿主窗口驱动
- **178** 托盘图标: xcgui 托盘 API 是进程级全局状态, 还要自己处理 Explorer 重启
- **179** 承载组件的窗口都会被登记主题重绘: 自建小窗销毁时必须反注册
- **180** 窗口图标要单独设: 任务栏 / Alt+Tab / 任务栏预览窗是三个位置
- **181** 非激活窗口只设 WS_EX_NOACTIVATE 不够: 点击仍会被 xcgui 顶到前台
- **182** 屏幕弹窗复用弹层底座: 尺寸、定位与生命周期要自己算
- **183** 过渡表按"每次交互一个新键"登记会只增不减: 内存与每帧遍历成本随交互次数线性增长
- **184** 标题栏按钮上双击会把窗口顶成最大化; 弹层里再开弹层会让弹层自己关掉
- **185** 布局元素是"纯排版壳": 默认鼠标穿透, 要当命中区必须显式关掉
- **186** 小图形折线用 `DrawLine`, 坐标会被截断到逻辑整数, 图形整体偏左/偏上
- **187** 自绘 chips 容器随内容长高: 输入事件里同步改高度 + 逐级 `AdjustLayout` 会让兄弟项停在旧位置
- **188** 被 `SetCapture` 的元素收不到 `MouseLeave`: 拖动结束后提示气泡不消失
- **189** `XEle_GetWndClientRect` 给的是未裁剪矩形: 滚出视口的控件仍在视口外"命中"鼠标
- **190** 滚轮只发 `WM_MOUSEWHEEL`: 提示气泡不会随页面滚动收起
- **191** 阴影窗口实时拖边框改大小会闪 1~2 帧整窗透明: 在 Size 事件里同步重绘
- **192** List 滚到非整行位置后双击编辑, 输入框会整体上移: 行顶要用真实滚动偏移算, 不能对点击坐标取模
- **193** `ScrollPosYV` 按滚动单位向下吸附, 滚动事件的 pos 是行号: 像素锚点要 `SetLineSize(1,1)` + 自管滚轮
- **194** LayoutFrame 内容元素改高后总大小不更新: 内容与框架各 `AdjustLayout` 一次再读/滚
- **195** 子元素改尺寸不会自动重排 Auto 高的祖先: 沿父链逐级 `AdjustLayout` 到滚动框架
- **196** 同一折行高度内 `SetText` 不重绘: 写完文本立刻 `Redraw`, 再异步 reflow
- **197** `Show(false)` 会把布局项类型重置为 `Layout_Size_Disable`: 重新显示要重写尺寸再逐级重排
- **198** 原生 Check 按钮在通知到达前已经切换: 只读/否决必须回滚勾选状态并补重绘
- **199** 过渡到位那一帧不重绘: Hover/Fade 的终值没落到屏幕, 勾选态残留中间灰
- **200** 自绘元素缩小后旧像素不会被擦除: 重绘新旧矩形并集, 父级尺寸变了才整窗
- **201** 进含 Resizable 的隐藏页时分隔条左右跳动: 主轴尺寸要取父级, 别用慢一拍的自尺寸
- **202** 原生 Edit 替换整段选中文字会先报一次空文本: "删空即清值"要推迟一轮消息确认
- **203** 原生单选按钮互斥不可撤销: 组级只读/否决要在**组**里还原"上一个被接受的值"
- **204** 改文字/改尺寸只刷新旧矩形并集擦不干净: 兄弟会平移, 必须整窗重绘
- **205** 自绘圆形头像的位图要按元素物理尺寸生成、按元素矩形整块绘制, 否则圆边被裁成直角
- **206** 布局项的宽/高类型可读; 原生控件的高度类型是 `Disable` 不是 `Fixed`, 响应式切横排按「Fill 宽 + 非 Auto 高」收窄控件
- **207** 原生控件放进布局父级默认宽为 0: 横向行里的 Label 必须显式 `Auto` 宽, 否则整块看不见
- **208** 按钮元素高 = 视觉高 + 1px 按压预留: 固定高行要给足(Default 33 / Sm 29 / Xs 25 / Lg 37), 否则按下时下边框被削平
- **209** 程序化改 Edit 文本(`SetText` / `AddText`)不派发变更事件: 长度上限这类约束要在写入后补一次, 不能只靠变更回调
- **210** 装饰/布局用的普通 Element 默认可聚焦并画焦点框: 分隔线、容器空白、内容占位块被点到会冒出一圈系统高亮色, 创建时关 `EnableMouseThrough` / `EnableFocus` / `EnableDrawFocus`; 项模板里的控件宿主必须保留 `mouseThrough="false"`, 只用 XML 属性 `enableFocus="false" drawFocus="false"` 关焦点
- **211** 原生 List 的行区铺满整块客户区, 没有"表外横带": 表格的说明文字 / 合计行只能做成同父兄弟元素, 兄弟顺序按 z 序
- **212** 布局项的外边距逃不出父元素的元素 padding: 卡片通栏块必须做卡片的直接子项, 负外边距会让 Fill 子项按错误宽度解析
- **213** 可移入的提示气泡要动态去掉 `WS_EX_TRANSPARENT`, 离开锚点要延迟确认; 判断"光标在气泡内"用物理像素对齐两边矩形
- **214** 可移入提示不能只靠锚点 MouseLeave: 窗口级命中测试会立刻收掉它, 要按锚点/气泡两个矩形判定(包围盒会把按钮外空区算进来)
- **215** RadioGroup 只能声明组容器直下条目的宽度: 选择卡片里的单选指示器一旦 Fill, 会把卡片内容列挤成 0 宽
- **216** 提示窗的宽高是逻辑像素、位置是物理像素: 两边都乘 DPI 会得到 1.5² 倍大的窗口, 命中区压进按钮
- **217** 原生按钮的悬停不挪焦点: Select 的"悬停即高亮"要自己搬高亮, 关掉时纯悬停不画任何反馈
- **218** xcgui 的 Tab 只在同一父容器内循环: 运行时在窗口级补齐跨层遍历, 嵌套控件才能 Tab 进出(Shift+Tab 反向)
- **219** 原生单选的"选中行"右键与空白处拖动都会设它: 勾选模式下别画它, 并吞掉右键/空白处的按下消息
- **220** 布局容器每次重排都会改写子元素位置: 绝对定位的浮层只稳在"窗口直属 / 普通 Element 内部", `Layout_Size_Disable` 只影响尺寸不影响位置
- **221** drawx 没有虚线样式: 虚线边框要沿圆角轮廓采样后展开成 1px 窄带、用一条 D2D 几何一次填充; 逐段描边会让直边(整像素实心)与圆角(跨像素抗锯齿)粗细不匀
- **222** 元素没有高斯模糊: 投影只能多层外扩色块近似; 外扩量要四边都算够、且总量不超过元素四周留白, 否则就是"上少下多"或被裁
- **223** List 项模板能承载真实控件, 但"每列一个宿主"与"每次复用都同步"缺一不可: 只在新实例里写状态, 滚动后控件就停在上一个行
- **224** 会铺满自身矩形的控件(Switch / Checkbox / Rating)放进单元格后, 悬浮 / 勾选行上会露出一块卡片白底, 要靠 Backdrop 跟随行底色
- **225** 虚表滚动会销毁项模板实例, 宿主 / 控件句柄回收复用后"宿主 → 控件"映射必须随销毁清理并在用前验句柄, 否则会往已销毁控件上写
- **226** 把状态刷进带过渡的控件时, 过渡会从 0 重播一遍: 数据回填要用 `SnapHoverItem` / 静默写入落位, 只有真实交互才播动画
- **227** `AddRowText` 只往首列的 `itemID=1` 写文本: 首列是控件列(宿主里没有 shapeText)时一行都加不进去, 整表只剩表头页脚 —— 控件宿主里要留一个 0×0 的空 shapeText, 项模板还要显式写 `heightT`
- **228** 触发区按"弹层是否打开"取外观时, 打开 / 关闭都要自己 `Redraw`: 弹层是独立窗口, 开关它不会重绘宿主里的触发区, 表现为"打开时不高亮、关闭后高亮残留"
- **229** 独立弹层不跟宿主滚动: 宿主窗口滚轮一响就收起激活弹层, 否则页面滚走而弹层停在旧坐标与触发区分离
- **230** 清除钮的显隐与命中必须共用同一份判定(含输入框形态把 Edit 的焦点/悬停合进 Button 的状态), 隐藏的 × 不能仍占命中块吞掉点击; 选中条目后先收起直到再次交互
- **231** 暗色半透明底板不能用 `Mix` 叠令牌(alpha 会被一起插值成不透明灰), 要用 `ScaleAlpha` 做 alpha 乘法
- **232** 焦点 / 校验环不能先整块铺环色再盖半透明内芯(环色会透满整个内部, 暗色校验失败 InputGroup 整块发红); 环带要用 D2D 外/内圆角矩形反向路径挖洞
- **233** 原生 Button 按下时 `Hover` 会掉(`Pressed` 置位): 按悬停显隐的清除钮等要在 `Hover || Pressed` 下保持, 否则点击瞬间闪回箭头
- **234** 要跟随动态位置 / 同时显示多条的气泡, 复用 Tooltip 要走"手动锚点"(`withTipManual`): 每个气泡一个透明锚点子元素 + 独立 Tooltip 实例, 否则窗口级 hitTest 会关掉常显气泡、单实例后显示的顶掉前一个
- **235** 鼠标捕获(capture)期间窗口级 `MouseMove` 静默、最后一段位移可能只随 mouseup 到达: 拖出阈值判定在 `LButtonUp` 还要用释放点再判一次, 拖出元素后的更新以元素级回调为准
- **236** 刻度 / 步进点 / 轨道 / 滑块中心必须共用同一套沿轴坐标: 有 marks / dots 时按"滑块中心贴轨道两端"定位(`useEdgeAlignment` 不内缩, `valueAxisPos` 与 `thumbAxis` 共用 axisSpan), 轨道端点与首尾刻度重合、滑块中心压在点上; 只把刻度移到内缩的滑块中心会让轨道两端多出半个滑块(已选区间例外, 仍按轨道比例画)
- **237** 刻度短线要夹进轨道两端并向轨道内叠 1px、与轨道同走 XDraw `FillRound`(`sliderTickRect`): 值在 min / max 的刻度 `[pos, pos+1]` 会整条落在轨道端点外, 胶囊轨道的圆角又向内收, 不处理就会悬空留楔形白缝; D2D `FillRectColorF` 与 XDraw `FillRound` 在非整数 DPI 下取整不同, 混用会出现 1~2px 错位
- **238** 刻度短线要以步进点中心为轴对称画 2px、先于轨道画并伸到轨道中线, 轨道两端落在刻度线外缘(`trackDrawRect` 外扩 1px, 值轴与刻度 / 圆点 / 滑块中心不动), 步进点按 antd 的 8px 描边圆点画且后画(`sliderTickRect` / `trackDrawRect` / `paintDots` / `onPaint`): 1px 宽的 `[pos, pos+1]` 中心偏右半逻辑像素, 150% DPI 取整后压在圆点右缘, 2px 宽 `[pos-1, pos+1]` 才在任意 DPI 下同心; 短线只叠 1px 够不到胶囊圆角(端点刻度悬空留白缝), 画到中线并让轨道盖住落在轨道内的部分; 圆点 = 8px 描边色实心圆 + 4px 内芯(Card 填充, 激活 Ring / 未激活 Border 描边), 圆点在轨道之后画, 盖住短线靠近圆点的一段
- **239** 原生菜单选择事件在 `XMenu_Popup` 返回之后才异步派发(`XWM_MENU_EXIT → Popup 返回 → 0x700d XWM_MENU_SELECT`): 回调里 `pbHandled` / 返回值拦不住关闭(keep-open 做不到), 弹出同一栈帧里立刻销毁宿主窗口或相关状态会丢掉 `MenuOnSelect` 回调
- **240** 原生菜单给子菜单触发项加 `Menu_Item_Flag_Disable` 只拦点击、仍会悬停展开: 禁用子菜单(含整菜单禁用)的后代必须在 `build` / `applyItemWidths` 跳过不 `AddItem`, 触发项本身保留禁用态
- **241** 16px 小圆角色块描边: `FillRound` + `StrokeRound` 同半径四角会漏色芯, 而"外圈 + 内缩 1px 色芯"两次 `FillRound` 在 150% DPI 下取整偏心(右/上 2px、左/下 1px); 改成同矩形三步: 边框色 `FillRound`(半径 4) → 色芯 `FillRound`(半径 6, 比边框更圆退进描边内侧) → `StrokeRound` 1px 边框(半径 4), 四边各 1 物理像素对称
- **242** 自绘滑条指针位置按 `x/(w-1)` 映射到 0..1(用 `x/w` 时最右端只能到 99%、色相映射 360 会折回 0), 松手在释放点补应用最后一点(Windows 把最后一段移动合并进 mouseup); 带后缀的窄输入框按 文字 + 后缀 + 内边距留宽(透明度百分比框宽 68 才容得下 `100 %`)
- **243** 窄圆角滑条 / 圆角渐变面板没有圆角裁剪: 细胶囊轨道用 `FillRound` 圆角底 + 内缩 radius 的渐变矩形 + 圆帽补色(透明度右帽补不透明当前色)拼出圆角; SV 色卡先铺矩形渐变再用 `fillPolygonsSmooth` 以面板底色盖掉四角外区域再描圆角边
- **244** xcgui 的 `FillRound` / `StrokeRound` 小半径圆角在 150% DPI 下与 D2D 蒙版边界错位(描边弧内缩、胶囊两端锯齿、SV 角漏底色): 圆角填充 / 描边统一改用 D2D 圆角矩形几何(`fillRoundRectSmooth` / `strokeRoundRectSmooth`), 与渐变蒙版共用同一条边界
- **245** 自绘元素里嵌原生 Edit 时, 根元素 `LButtonDown` 里的 `SetFocus()` 会把子 Edit 刚拿到的焦点抢回根元素(点搜索框没反应、打不了字): 命中搜索框区域时不调根元素 `SetFocus()`, 图标区在 `LButtonUp` 聚焦 Edit
- **246** 子元素开 `EnableEvent_XE_MOUSEWHEEL(true)` 后会吞掉外层 ScrollArea 的滚轮(不置 `pbHandled` 也不冒泡): 列表滚不动 / 到边界 / 指针在非列表区时沿父链找 `XC_LAYOUT_FRAME` / `XC_SCROLLVIEW`, 用 `XSView_ScrollPosYV` 手动转发一档
- **247** `XE_MOUSEWHEEL` 回调里的 `pPt` 是屏幕物理坐标(不是元素内逻辑坐标): 先用 `ClientToScreen` + `XEle_GetWndClientRectDPI` + DPI 换算再命中; 滚轮只派发给当前 stay 元素(需 WM_MOUSEMOVE 更新); 滚轮改完 `scroll` 要与旧值比较决定重绘 / 消费
- **248** 多行 Edit 的 Enter 在 KeyDown 置 `pbHandled` 后仍会翻译出 WM_CHAR('\r') 写入换行: 弹层消费 Enter 时还要在 `AddEvent_Char` 里吞掉随后的 '\r'/'\n'(非 Enter 键 / 文本变化清标记, 弹层关闭时 Enter 照常换行)
- **249** 多行 Edit 的 `GetCurPos` / `GetLength` / `RowColToPos` / `PosToRowCol` 都是 rune 下标、`GetText` 换行是 `\n`; `GetPointEx` 的 y 是行底边; `SetSelect` 空选区返回 false 不移动光标; `SetText` / `AddText` 程序化写入不派发 `Edit_Changed` —— 提及的触发 / 替换 / 行列换算全程用 []rune, 定位用 `SetCurPosEx`, 弹层行底取 `GetPointEx`, 程序化写入加 suppress
- **250** 多行 Edit 的默认高度必须 ≥ 行高 + 上下内边距: 少 1~2px(如行高 22 + padY 6×2 = 34 > 32)时空文本 `GetRange()=1` 也会常驻原生滚动条; 提及把上下内边距收到 5 让单行 32 刚好装下, 溢出时才出滚动条
- **251** 动态改 `ScrollArea`(LayoutFrame) 高度时只调 `SetRectEx` 不生效: 还要用 `xui.ItemSize` 同步布局项尺寸, 否则弹层卡片变高而滚动视口仍停在首建高度, 多出来的行被裁在视口外只剩一片空白
- **252** 原生 Button / Edit 开了 `EnableSwitchFocus` 也会在元素 KeyDown 前被框架拿方向键切焦点: 组件键盘要挂窗口级 `AddEvent_KeyDown`(多实例用 allowAddingMultiple)并判 `XWnd_GetFocusEle`; 弹层打开时设高亮/清旧行焦点必须放在 `ShowAt` 之前, 否则先显示旧高亮一帧再消失会闪烁
- **253** 弹层窗口刚 resize 后, 元素级 `Redraw(true)` 只把该元素的矩形画进新缓冲就提交, 其余区域透出背后页面(展开 / 收起必现的一帧闪烁): 行元素只用延迟重绘 `Redraw(false)` 交给框架合并, 需要立刻落地时对**整个弹层窗口** `win.Redraw(true)` 画完整帧; 可见中不要"挪到屏幕外改尺寸再挪回"(位置变化同样被合成, 多露一帧)
- **254** 按句柄登记的 hover 过渡对"新元素第一次以高亮出现"会从 0 淡入(重建行先灭再淡回, 搜索每键一闪, 快速关开有悬停残留): 重建出来的行用 `HoverItem` 按下标登记, 重建 / 显示前 `SnapHoverItem` 钉到当前状态; 悬停行与 active 一样按**节点身份**跨重建保留, 不要按光标位置重算(弹层长高 / 上翻 / 滚动会把别的行点亮); 普通悬停切换照常过渡
- **255** 元素自身与子元素的绘制都被裁剪在自身矩形内(不能绝对定位溢出); 空 Auto `LayoutEle` 的尺寸 = 四边 padding 之和(独立形态靠右/下 padding 撑出盒子); `AddEvent_Paint_End` 在元素及子元素之后绘制(角标 / 缎带要在这里画才不会被内容盖住); HStack 居中按元素自身矩形居中、负上下边距不改变纵向居中(用上下对称绘制带对齐)
- **256** `Show(false)` 的隐藏项布局项类型变 `Layout_Size_Disable`(按元素自身尺寸占位): 加载占位要连布局项宽高 + 四边外边距一起置 0, 恢复时保存写回; 高度变化要 `reflowAfterResize` 通知 Auto 高祖先; 加载态后加的子项在 Paint 里排队补隐藏
- **257** 满宽子项会盖掉父 `Paint` 里画的描边(描边挪到 `Paint_End`); 页脚 / 操作组 / 封面按"是否处于最上/最下可见子项"决定哪侧收圆角; `XDraw_ImageMaskRect` 圆角 RECT 顺序 = Left 左上 / Top 右上 / Right 右下 / Bottom 左下
- **258** 宿主窗口失焦不清 `GetFocusEle`, 重新激活会恢复焦点并再派发 `SetFocus`; 焦点触发弹层在宿主 `KillFocus` 时立即收起并记 `skipRestoreFocus`(延后确认前台不是弹层窗口), `SetFocus` 消费该标记不重开, 点空白后焦点仍在触发区时靠触发区 `LButtonDown` 补开

## 九、本设计依赖的已验证 API 清单(xcgui 1.4.3)

- `Element.AddEvent_Paint / AddEvent_MouseStay / AddEvent_MouseLeave / AddEvent_KeyDown`(widget/element.go:1192, 1288, 1336, 1744);键盘激活见第八节 108
- 焦点: `Element.EnableFocus / EnableSwitchFocus`(后者 = 接受方向键与 Tab 切换焦点; xcgui 原生的 Tab 只在同一父容器内循环, 跨层 Tab 由运行时的 `AttachWindow` / `moveFocusByTab` 补齐, 见第八节 218)、`xc.XEle_EnableDrawFocus(hEle, false)`(关原生焦点框)、`xc.XWnd_GetFocusEle / XWnd_SetFocusEle`、`xc.XWnd_GetChildCount / XWnd_GetChildByIndex` + `XEle_GetChildCount / XEle_GetChildByIndex`(遍历元素树)、`xc.XObj_GetType`(Tab 站点类型白名单)、`xc.XEle_IsEnableFocus / XEle_IsSwitchFocus / XEle_IsKeyTab`(Tab 站点判定)、`xui.FocusElement(hEle)`(内部用 `HostWindowOf` 找宿主窗口, ScrollArea / 弹层里的元素也能设焦点)、`xui.StateOf(hEle).Focused` + `xui.FocusedByKeyboard()`(focus-visible 判定)、`window.NewByHandle(hWnd).AddEvent_KeyDown`(窗口级拦截, 语义见第八节 152)、`window.NewByHandle(hWnd).AddEvent_LButtonDown`(窗口级鼠标按下: 非激活弹层的"点外部收起", 用元素矩形判断内外, 坐标是窗口客户区)
- `Element.AddEvent_Menu_Draw_Background / AddEvent_Menu_DrawItem`(widget/element.go:2056, 2080)
- Menu / ContextMenu(见第八节 36/64/99):`Menu.AddItem / SetItemWidth / SetItemHeight / SetLeftWidth / SetBorderSize / EnableDrawBackground / EnableDrawItem / AddEvent_Menu_Select / AddEvent_Menu_Exit / AddEvent_Menu_PopupWnd`;弹出方式 `PopupAtElement`(元素下方) / `PopupAtElementRect`(元素内子矩形下方, 表头/单元格用, 见 174) / `PopupAtCursor`(光标处);
- Command(见 175):`NewCommand(x,y,cx,cy,parent, WithCommandPlaceholder/EmptyText/OnSelect/OnChange/OnEscape)` + `AddGroup/AddSeparator/Focus/Query/SetQuery/Clear`;条目 `AddItem(value,text, WithCommandItemIcon/Shortcut/Keywords/Disabled/OnSelect/Checked/Count)` + `SetChecked/SetCount`(`Checked`/`Count` 是给分面筛选这类"多选 + 计数"面板加的, 点条目不会自动关闭面板, 关不关由调用方决定);右键触发用 `Window.AddEvent_RButtonUp`(pPt = 逻辑像素, 原点 = 窗口矩形原点)+ `xc.XEle_GetWndClientRect` + `XC_IsHXCGUI / XEle_IsEnable / XWidget_IsShow`;`xui.TextWidth` 按自绘字体自行给菜单条目定宽(原生字体与自绘不一致)
- `drawx.NewByHandle / EnableSmoothingMode / SetBrushColor / FillRoundRect(Ex) / DrawRoundRect(Ex) / GradientFill2/4 / DrawText / TextOut* / Image* / DrawSvg* / SetClipRect / SetLineWidth`
- 持续旋转 / 脉冲 / 高 DPI 位移(见第八节 87/88/177):`xui.Spin(hOwner, active) float64`(相位 0..1, 1s/圈)、`xui.Pulse(hOwner, active) float64`(相位 0..1, 2s/来回, 与 Spin 共用动画定时器、键空间独立;`SetAnimationScale(0)` 冻结)、`xui.SpinDetached(hEle, hOwner, active)`(元素在独立小窗里时, 定时器挂 hOwner、每帧补重绘元素所在小窗)、`Painter.IconRotated(data, rc, color, strokeWidth, angleRadians, scale...)`、`Painter.IconRotatedOffset(..., dx, dy int32)`(按画布物理像素微调)、`Painter.TextF(str, *xc.RECTF, color, align)`(浮点矩形文字, 用于亚逻辑像素位移;整数矩形下与 `Painter.Text` 一致)
- **自绘"非 lucide"小图形走图标管线**, 别手算多边形: svgp 的子路径前加 `!` 就是填充形状(走 FillGeometry), 配 `Painter.Icon(path, rc, color, 0)` 直接出图, D2D 几何按 path+size 缓存。步进器的上下微调箭头就是两条 24 网格 path(三角占满 24 宽、Q 曲线倒角), 每枚箭头给一个**正方形**绘制块(管线按短边铺满)。曾手写"削角 + FillPolygonF 逼近圆弧", 10px 尺寸下不是歪就是糊、底角圆弧还会把墨迹洇到底边外, 全部弃用
- `xc.XBtn_GetStateEx`、`xcc.Button_State_*` 状态
- `xc.RGBA / xc.ParseRGBA / xc.HexRGB2RGBA`(Web 十六进制色直转)
- `svg.NewByString / SetUserFillColor / SetUserStrokeColor / SetSize`
- `ani.NewAnima / AnimaGroup`、`ease` 缓动
- `XWnd_Redraw / XWnd_GetDPI`、`XC_EnableAutoDPI / XC_EnableDPI`
- 显示器工作区(弹层/提示的翻转与夹取): `xui.MonitorWorkArea(hWnd uintptr) (xc.RECT, bool)`(物理像素、已扣任务栏; 必须传 Win32 HWND, 见 74/132/133/135);`xui` 运行时里, 组件文件不单独携带
- LayoutEle:`EnableLayout / IsEnableLayout / EnableHorizon / EnableAutoWrap / EnableOverflowHide / SetAlignH(V) / SetSpace / SetSpaceRow / ShowLayoutFrame / GetWidthIn(HeightIn)`、`xc.XWidget_LayoutItem_SetWidth/Height/SetMargin/SetMinSize`、`xc.XWidget_LayoutItem_GetWidth/Height/GetMargin`、尺寸类型 `xcc.Layout_Size_{Fixed,Fill,Auto,Weight,Percent,Disable}` 与对齐 `xcc.Layout_Align_*`(语义与"Fill≠剩余空间 / Weight 需父级确定尺寸"见第八节 29/41/55;Go 包装无 AdjustLayout, 用 `XEle_AdjustLayout`);`EnableLayout/EnableHorizon/EnableAutoWrap` **只有 LayoutEle 与窗口有**(普通 Element 只能当布局项);**负外边距可用**(竖向按钮组消 1px 按压缝, 见 86)
- `xc.XWidget_LayoutItem_SetPosition(h, l, t, r, b)`(布局项置位置 = 四边 inset 钉住, 让绝对定位浮层扛住窗口级布局趟; 语义与坑见第八节 128)
- 按钮组(见第八节 86): `xc.XDraw_FillRoundRectEx/DrawRoundRectEx`(四角独立半径)、`xc.XEle_SetUserData/GetUserData`(组件角色标记)、`XWidget_GetParentEle` + `XEle_GetChildByIndex/GetChildCount`(首尾判定)、`XEle_GetHeight`(按按钮视觉高定文本/分隔条高度)
- 布局读取/定位:`xc.XEle_GetRectLogic(hEle, *RECT)`(逻辑像素, 坐标相对父元素)、`xc.XEle_GetRect/GetWidth/GetHeight/GetPosition`、`window.AddEvent_Size(xc.WM_SIZE1)`(字号/尺寸变化后重算节流列宽等);`xc.XEle_SetPadding(hEle, l, t, r, b)`(元素级内边距, 已实测: Fill 子项按扣除 padding 后的宽度排版, 见 103)
- 滚动容器(`LayoutFrame`, 见第八节 66):`widget.NewLayoutFrame`(布局盒子 + 滚动视图, 内容总大小自动撑开) + `XLayoutBox_*`(与 LayoutEle 同一套 EnableHorizon/AutoWrap/OverflowHide/Align/Space) + `XSView_SetTotalSize/GetTotalSize/SetScrollBarSize/EnableAutoShowScrollBar/ShowSBarH(V)/GetViewWidth/GetViewHeight/GetViewRect/GetViewPosH(V)/ScrollPosYV(像素)/ScrollPosV(行)/ScrollTop(Bottom)/GetScrollBarH(V)Obj`、`ScrollBar.ShowButton/SetSliderPadding/GetButtonSliderObj` + `AddEvent_Size(xc.XE_SIZE1)`(自愈补排)
- 消息滚动(`messagescroller.go`, 见第八节 193/194): `XSView_SetLineSize(1,1)` 关滚动单位吸附 + `Element.AddEvent_MouseWheel` 自管 60px/格(`*pbHandled=true` 吞掉原生 3px 步进) + `AddEvent_ScrollView_Scroll_V`(回调 pos 是行号, 像素位移用 `GetViewPosV`) + `GetTotalSize/GetViewHeight` 量范围; 内容/尾部 spacer 改高后内容与框架各 `AdjustLayout` 一次; 子元素 `XEle_GetRect` 是内容坐标(滚动不改它); `XEle_InsertChild` 只能插入游离元素(先以 `hParent=0` 创建), `XEle_SetZOrder(0)` 是最底层 —— 叠加顺序靠创建顺序即可
- 流式气泡(`bubble.go`, 见第八节 195/196): 气泡改尺寸后沿 `XWidget_GetParentEle` 链逐级 `XEle_AdjustLayout` 到滚动框架(遇到"框架内容区"交给 `XC_IsHXCGUI(p, XC_LAYOUT_FRAME)` 的父级排), 否则外层 Auto 高不更新; 同一折行高度内 `SetText` 也要 `Redraw(false)` 一次
- `SliderBar.SetRange/SetPos/SetButtonWidth/SetButtonHeight/EnableHorizon/GetButtonObj`、`ProgressBar.SetRange/SetPos/EnableShowText/EnableStretch`、`TabBar.AddLabel/SetSelect/SetLabelWidth`、`ComboBox.CreateAdapter/AddItemText/SetSelItem/EnableEdit/EnableDrawButton/SetDefaultText/SetDropHeight/GetButtonRect`
- 手动建列表(时间框弹层, 见第八节 72):`ListBox.CreateAdapter/AddItemText/SetItemHeightDefault/SetDrawItemBkFlags/GetItemText(i, 适配器列)/GetTemplateObject(i, 模板itemID)/SetSelectItem(不滚动)/GetCount_AD/AddEvent_ListBox_DrawItem/Temp_Create_End/Select/GetScrollBarVObj`;`XShapeText_SetTextColor(h, 0)` 让模板文字全透明、`XWidget_LayoutItem_SetMargin(h, l, t, r, b)`、`xc.XWidget_LayoutItem_SetWidth(…Fill)` 对项模板文字会算出 0 宽(勿用); 点击命中项用 `AddEvent_LButtonUp` + `HitTestOffset`(自动含滚动偏移)、`GetViewPosV` 取实际滚动像素偏移; `AddEvent_ScrollView_Scroll_V` 的 pos 参数是行号不是像素偏移(changeOnScroll / 滚动落点一律取 `GetViewPosV()`)
- `XWnd_SetWindowPos(物理像素)`、`XC_hWindowFromHWnd`、`XEle_GetWndClientRect`、`XWnd_GetClientRect`、`wapi.ShowWindow/SetForegroundWindow/GetSystemMetrics/GetWindowLongPtrW`
- 文件对话框(FileDialog): `wutil.OpenFileEx / SaveFileEx`(`OpenFileOption{Title, DefDir, DefFileName, DefExt, Filters, MaxOpenFiles, Flags}`)、`wapi.OFN_ALLOWMULTISELECT / OFN_EXPLORER / OFN_PATHMUTEXIST / OFN_OVERWRITEPROMPT`、`wapi.BrowseInfoW` + `SHBrowseForFolderW` + `SHGetPathFromIDListW`(`BIF_USENEWUI`)、`xc.XWnd_GetHWND`
- D2D 直通:`xc.XDraw_GetD2dRenderTarget / XDraw_ConvRect / XC_GetD2dFactory`(裸指针;直通绘制必须先用 `ConvRect` 换到画布对齐坐标,见第八节 43)+ **`github.com/twgh/xcgui/wapi/d2d`**(按 edge 的 COM 接口虚表风格封装,ABI 三条硬规则写在包注释里):借用入口 `NewRenderTargetByHandle`/`NewFactoryByHandle`;几何 `NewGeometry`/`NewGeometryFigures`(逐条可指定开/闭)/`Create{Rectangle,RoundedRectangle,Ellipse}Geometry` + `ID2D1Geometry.Usable/GetBounds` + `ID2D1PathGeometry.Open/Base` + `ID2D1GeometrySink.{SetFillMode,BeginFigure,AddLines,EndFigure,Close}`;绘制 `FillGeometry(Color)`/`DrawGeometry(Color)`(任意几何) + 图元 `DrawLine`/`DrawRectangle`/`FillRectangle`/`DrawEllipse`/`FillEllipse`(各带 `*Color` 便利版) + `CreateStrokeStyle`/`RoundStrokeStyleProperties`;其余 `SetTransform`/`GetTransform`/`GeometryCache[K]`(按工厂作废的几何缓存)
- backdrop-blur(见第八节 47):`xc.XImage_LoadFromGoImage`、`xc.XBkM_AddImage(hBkM, state, hImage, id)`、`xc.XBkM_GetObject`、`xc.XEle_GetBkManager`、`xc.XEle_ClearBkInfo`、`xcc.Element_State_Flag_Leave`(元素态, ≠ Window_State_Flag_Leave)、`XWnd_GetChildCount/GetChildByIndex`、`XEle_GetAlpha/GetBkInfoCount`、`wapi.GetWindowRect` + `PrintWindow(PW_RENDERFULLCONTENT)` 抓窗、`XWnd_SetTimer/KillTimer + AddEvent_Timer`
- 排查"窗口可见但屏幕上看不见"(见 57):`user32!EnumWindows` + `GetWindowThreadProcessId` 枚举进程窗口、`IsWindowVisible`、`user32!GetLayeredWindowAttributes`(读 layered alpha/颜色键)、`PrintWindow` 与 `CopyFromScreen` 对照(画了 vs 屏幕上没有)
- `app.GetTextShowRect`(文本测量:限宽换行与绘制共用限宽;返回的 CY **已含行距** —— 13px 字体单行 18 / 两行 36, 见第八节 75)
- 折行文本(见第八节 90/91):`Label.WrappedHeight(width)`(当前字体下按宽度折行的高度;读的是 Label **当前文本**,先 SetText 再量)、`Label.SetWrap()`(只换行,调用方管高度)、`Label.SetAutoWrap()`(按当前宽度自动量高 + 自撑,尺寸/文本/字体变化时重排)、`Label.SetAlignCenter()/SetAlignLeft()`、`Label.SetColorFunc(fn)`(语义字色按当前主题实时解析)、`xui.TextWidth(text, hFont)`(单行真实宽度, dialog 页脚按它定宽)、`xc.XC_IsHXCGUI(h, xcc.XC_LAYOUT_FRAME)`(识别滚动容器框架)、`xc.XWnd_AdjustLayout`(窗口级重排;`XEle_AdjustLayout` 不能直接作用于 LayoutFrame 的内容区)
- `Element.SetBorderSize(左, 上, 右, 下)`:原生 Edit/ComboBox 的**文字内边距**, 也是原生 Button 载体的文字区内缩(默认四边 1); 传**逻辑像素**、由框架随 DPI 自动缩放(实测 150% DPI: Input 传 10, 文字起点距边框 20 物理 ≈ 13.3 逻辑 = 10 + 字形左侧留白) —— 别再乘 `dpi/96`, 会重复放大; Label 清上下内缩的用法见第八节 109
- 窗口真透明:`Window.SetTransparentType(xcc.Window_Transparent_Shaped)` + `Window.SetTransparentAlpha(255)`、`xcc.Window_Transparent_Shaped`(xcconst.go:55);**对原生自建弹窗**(ComboBox 下拉, 只有窗口句柄)同样可用: `xc.XWnd_SetTransparentType / XWnd_SetTransparentAlpha`, 在弹出回调里(显示前)设置, 见第八节 69 —— **单次设置可信, 逐帧改会概率性冻结**(57/69), 原生弹层不做整窗 alpha 动画
- 背景对象美化:`BkManager.AddFill/AddBorder(state, color, id)`、`BkManager.GetObjectObj(id) *bkobj.BkObj`、`BkObj.SetRectRoundAngle/SetMargin/SetAlign/SetRotate/SetFillColor/SetBorderColor`、`xcc.BkObject_Align_Flag_*`(bkmanager.go:69/185, bkobj.go:104/42/50/66/74/90)
- Dialog:`XEle_SetZOrderEx(h, 0, xcc.Zorder_Top)`、`XEle_AdjustLayout`、`XEle_Redraw`、`XEle_GetChildCount/GetChildByIndex`、`XObj_GetType`(→ `xcc.XC_*`)、`XWidget_GetParentEle`、`XWnd_GetRect/Redraw`、`XWnd_SetFocusEle/GetFocusEle`、`xcc.AdjustLayout_No`、`wapi.GetAsyncKeyState`
- 输入组 / 自动补全(见第八节 147/148):`Element.AddEvent_SetFocus / AddEvent_KillFocus`(裸输入框聚焦进出时让外层容器重绘焦点环)、`xui.StateOf(h).Focused`(在容器 Paint 里判焦点)、`Element.AddEvent_LButtonUp(hEle, nFlags, *xc.POINT, *bool) int`(徽章/补全条目的点击回调)、`xui.Hex("#RRGGBB")`(自定义配色, 徽章 `WithBadgeColors`)
- 整组透明度:`xui.SetSubtreeAlpha(v, roots...)`(逐个子元素设 alpha, 不级联)、`xui.SetSubtreeAlphaSkipScrollBars(v, roots...)`(跳过滚动条子树, 弹窗打开时的淡入用, 见 98)、`Element.AddEvent_Show(fn(hEle, bShow, pbHandled))`(元素显示/隐藏事件; 滚动条在宿主隐藏时归零自己的显隐状态)
- Toast(见第八节 75): `XWnd_GetBodyRect`(Body 矩形, 阴影窗口有 band 偏移)、`XWnd_GetStayEle`(窗口级悬停判定)、`XEle_SetXCTimer/KillXCTimer + AddEvent_XC_Timer`(每条通知自己的倒计时)、`XEle_Destroy`、`Element.AddEvent_Destroy_End`、`Window.AddEvent_Size/MouseMove/MouseLeave`、`XEle_SetZOrderEx`
- 屏幕通知(见第八节 177): 独立 `Window_Transparent_Shaped + WS_EX_TOOLWINDOW|WS_EX_NOACTIVATE` 小窗(建窗/显示同弹层)、`XWnd_GetDPI` + `MonitorFromWindow/GetMonitorInfo`(物理工作区换逻辑)、`Window.AddEvent_WindProc`(宿主 `WM_DESTROY` 清理)、`Window.AddEvent_MouseMove/MouseLeave`(整组悬停暂停)、`xui.OnThemeChangeFor`(独立小窗重排)、`xui.Presence`/`xui.SpinDetached`(动画挂宿主)
- 托盘(见第八节 178): `window.NewTrayIcon / TrayIcon.Show/SetIcon/SetTips/SetPopupBalloon/Modify/Reset`、`Window.AddEvent_TrayIcon`(wParam=托盘 ID, lParam=WM_LBUTTONDOWN/WM_RBUTTONDOWN)、`wapi.RegisterWindowMessageW("TaskbarCreated")`(Explorer 重启恢复)、`wutil.HIcon`(只接受文件路径)、`wapi.LoadImageW + wapi.GetModuleHandleW`(从 exe 的 `RT_GROUP_ICON` 资源取 HICON, 免临时文件; `LR_SHARED` 不释放)、`wapi.DestroyIcon`(自有 HICON 释放)、`Window.IsMaxWindow`(左键还原时保持最大化)
- 窗口图标(见第八节 180): `window.Window.SetSmallIcon`(任务栏预览窗口左上角, 也影响任务管理器) / `SetBigIcon`(任务栏 + Alt+Tab); 参数都是 HICON, 可与托盘共用 `wapi.LoadImageW` 从 exe 资源取的 `LR_SHARED` 图标(不释放)
- Table(原生 List 载体):`CreateAdapterHeader/CreateAdapter/AddColumnText/SetHeaderHeight/SetRowHeightDefault/SetRowSpace/SetColumnWidth/SetSplitLineColor/SetDrawRowBkFlags/AddRowText/SetItemText/GetCount_AD/SetSelectRow/GetSelectRow/GetVisibleRowRange/RefreshRow/RefreshData/AddEvent_List_DrawItem/AddEvent_List_Header_DrawItem/AddEvent_List_Temp_Create_End/AddEvent_List_Header_Temp_Create_End/AddEvent_List_Select/GetTemplateObject/GetHeaderTemplateObject/GetHeaderHELE/GetScrollBarVObj`
- ⚠️ `TabBar.SetPadding` 在 xcgui.dll 4.0.0.0 中不存在(调用 panic)
- 直通 D2D(图标抗锯齿, 见第八节 43):`xc.XDraw_GetD2dRenderTarget(hDraw) → *ID2D1RenderTarget`、`xc.XC_GetD2dFactory → *ID2D1Factory`、`xc.XDraw_ConvRect(hDraw, *RECT) / XDraw_ConvXY`(客户区坐标 → 画布对齐物理坐标, 第三方绘图必须先换算); 用到的 D2D 方法: `ID2D1Factory::CreatePathGeometry`、`ID2D1PathGeometry::Open / GetBounds`、`ID2D1GeometrySink::{SetFillMode, BeginFigure, AddLines, EndFigure, Close}`、`ID2D1RenderTarget::{CreateSolidColorBrush, FillGeometry}`
- 官方自绘示例:BeautifyButton / CheckBox / RadioButton / Edit / ProgressBar / SliderBar
- 剪贴板读(InputOTP 粘贴, 见第八节 110 所在组件): `wapi.IsClipboardFormatAvailable(CF_UNICODETEXT) / OpenClipboard(0) / GetClipboardData / CloseClipboard` + `wapi.GlobalLock/GlobalUnlock`; GlobalLock 返回的 uintptr 别直接转 `unsafe.Pointer`(vet 报"可能的误用"), 用同布局的自定义 slice 头读 UTF-16; `wapi.GetAsyncKeyState(VK_CONTROL)` 判 Ctrl(VK 状态位按 `uint16` 与 `0x8000` 比, int16 会溢出)
- 弹层内容测量/非激活显示(Popover/HoverCard, 见第八节 115/116/181): `xc.XWnd_GetDPI`、`SetWindowPos(..., SWP_NOACTIVATE|SWP_SHOWWINDOW)`、`wapi.ShowWindow(hwnd, SW_SHOWNOACTIVATE=4)`、`xcc.WS_EX_NOACTIVATE`、`xc.XEle_SetRect`、`xc.XEle_AdjustLayout`、`Window.AddEvent_WindProc` + 对 `WM_MOUSEACTIVATE` 返回 `MA_NOACTIVATE`(3, 标记 handled); 关闭检查用 `wapi.GetCursorPos` + `wapi.GetWindowRect` 与 `XEle_GetWndClientRect` 的物理换算
- 屏幕弹窗(见第八节 182): `MonitorWorkArea` + `XWnd_GetDPI` 换算工作区、`popoverPanel.MeasureContent` 离屏量高(可点击激活模式下, 量高与显示仍都用 `SW_SHOWNOACTIVATE`, 不主动抢前台)、`content.AdjustLayout` + `bodyLayout.AdjustLayout` 同步新增内容高度、`popoverPanel.HideWithFade` 退场淡出(同一 `presenceKey` 反向实现淡出中重新显示; 屏幕弹窗用 `SetShadowInfo` 的 depth 与元素 alpha 同步降阴影浓度)、`app.AfterFunc` 定时自动关闭(自增代次丢弃已取消的迟到回调)、`xc.WndEventBus.RemoveCallback(hWindow, xcc.XWM_WINDPROC, id)` 反注册宿主销毁监听
- 圆形头像图片(见第八节 117): `xc.XImage_LoadFromDataRGBA(data, w, h)`(非预乘 RGBA, 内部转 BGRA)、`xc.XImage_Destroy`、`drawx.Draw.XDraw_ImageEx(hImage, x, y, w, h)`; `image.Decode`(png/jpeg/gif) 与 CPU 侧蒙版在 `avatar.go`
- Card 图片槽(`card.go`): `xc.XImage_LoadFile(path)` + `xc.XImage_GetWidth/GetHeight` 读原图尺寸,`xc.XImage_LoadFromGoImage(*image.RGBA)` 接已解码图片(同第八节 47 的 backdrop-blur 条目),`xc.XImage_Destroy` 在 `AddEvent_Destroy` 里释放,`Painter.Draw.XDraw_ImageEx` 铺满槽; `AddEvent_Size` 只排队,`app.AfterFunc(0)` 回写固定高度(同第八节 94 的比例容器,高度自身触发的 Size 用 `lastW` 去重),`xc.XC_IsHXCGUI(h, xcc.XC_ELE)` 防晚到回调打到已销毁元素
- 命令面板: 原生 `widget.NewEdit` 透明化(EnableBkTransparent/EnableDrawBorder(false)/EnableDrawFocus(false)/SetBorderSize(0,0,0,0)/EnableAutoSelAll(false)) + `SetDefaultText/SetDefaultTextColor/SetCaretColor/SetTextAlign(Left|Center_V)`; `AddEvent_Edit_Changed` / `AddEvent_KeyDown` 接管 ↑↓/Home/End/Enter/ESC(原生箭头键会先到这里, 标记 handled 即可); 列表滚动用 `ScrollArea` 的 `GetViewHeight/GetViewPosV/ScrollPosYV`
- 字体:`xui.FontSpec{Family, Size, Bold, Italic}`。**没有下划线字段**: `xcc.FontStyle_Underline` 在本框架的 D2D 文本路径下不渲染(实测: 下划线字体与普通字体像素一致), hover:underline 一律手绘 1px 线 —— 宽度取 `xui.TextWidth`, 落点见 Button 的 link 变体与 Accordion 触发区。9pt 以下的**常规**字重由 `FontHandle` 从字体文件创建(GDI+ 取英文族名 + Fonts 注册表找文件), 绕开 xcgui 的小字号宋体替换(见 149); 组件一律用 `FontHandle`, 不要直接 `font.NewEX`
- 弹层键盘钩子(`popoverPanel`, Select 的 ↑↓/Enter 用): `Window.AddEvent_KeyDown`(窗口级, 焦点在子元素上也先于元素分发)、`popoverPanel.OnKeyDown/OnEsc`(popup.go 预留的钩子) + `Element.SetFocus`(焦点即条目高亮)
- 轮播(见第八节 140/141): 纯自绘根 Element + 视口 + 每页一个 LayoutEle; 位移过渡复用 `xui.Presence`(`DropTransitions` 后每帧写各页矩形); 拖拽用窗口级 `AddEvent_LButtonDown/MouseMove/LButtonUp` + `Window.SetCaptureEle` + `AddEvent_KeyDown`(焦点在轮播内才响应); 上/下张用 `Button`(outline + icon-sm + rounded-full); 循环位置取正模
- 可调分栏(见第八节 157): 分组/面板都是 LayoutEle(主轴 Fixed 由百分比算出、交叉轴 Fill); `xc.XEle_GetWndClientRectDPI`(物理客户区矩形 —— 与逻辑坐标的 `XEle_GetWndClientRect` 区分)、`wapi.ClientToScreen`、`wapi.SetCursorPos`、`wapi.LoadImageW(0, wapi.IDC_SIZEWE/IDC_SIZENS/IDC_ARROW, wapi.IMAGE_CURSOR, 0, 0, wapi.LR_DEFAULTSIZE|wapi.LR_SHARED)` + `Element.SetCursor`(col/row-resize 光标)、`Element.AddEvent_LButtonDBClick`(双击复位)
- 侧边面板 / 抽屉 / 菜单栏(见第八节 120~125): `XWnd_GetBodyRect`(遮罩铺 Body)、`XEle_SetAlpha`(遮罩淡入, 不级联子元素)、`XEle_GetRect/SetRect`(面板整体平移, 逻辑像素)、`XEle_SetCapture`(抓手拖拽捕获鼠标)、`wapi.GetCursorPos`(拖拽用屏幕坐标算增量)、`wapi.GetForegroundWindow/SetForegroundWindow`(子菜单与父弹层的焦点归属判定)、`app.AfterFunc`(弹层关闭后延迟把焦点还给触发区, 否则被随后的窗口激活覆盖)
- 官方透明/异型窗口示例:`Advanced/WindowPartiallyTransparent`、`webview/WebViewPartiallyTransparent`
- 图表(见第八节 159): 纯自绘根 Element, 绘制全走 paint 回调里的 `*xui.Painter`(`Line`/`Text`/`FillRound`/`StrokeRound`/`FillRoundCorners`)与 `p.Draw` 的浮点几何(`FillPolygonF` 画扇形与面积带、`FillEllipseF`/`DrawEllipse` 画点与圆环); 悬停靠宿主窗口级 `AddEvent_MouseMove` + `xc.XEle_GetWndClientRect` 命中(ScrollArea 里的元素收不到元素级 MouseMove, 同 156); 隐藏页判定沿 `XWidget_GetParentEle` 链查 `XWidget_IsShow`; 曲线**自己采样**成分段折线(D2D 下曲线绘制是空实现); 提示卡与图例都在同一个 Paint 回调里画, 不建小窗
- 侧边栏(见第八节 158): `wapi.GetCursorPos` + `wapi.ClientToScreen(hwnd, &pt)` + `xc.XEle_GetWndClientRectDPI`(物理客户区矩形) + `xc.XWnd_GetDPI` 换算动作钮命中; `Element.SetZOrder(0)`(构造期抬升 Z 序, `SetZOrderEx` 在窗口未显示时会崩); `Window.AddEvent_MouseMove/AddEvent_MouseLeave`(普通 Element 的悬停兜底); `XWidget_IsShow`; `Painter.TextF` + `xcc.TextFormatFlag_NoWrap|xcc.TextTrimming_EllipsisCharacter`(菜单项长文本省略); `xui.Hover` + `Presence`(宽度 200ms 过渡, 挂宿主窗口)
- 自绘 chips 容器 + 裸 Edit 子控件(TagInput, 见第八节 187): `Element.SetRectEx(x,y,cx,cy,false,xcc.AdjustLayout_No)`(普通 Element 未开布局时给子控件定坐标, 布局趟不会覆盖)、`Edit.AddEvent_Edit_Changed/AddEvent_KeyDown/SetDefaultText/SetDefaultTextColor/SetCaretColor/MoveEnd`、`Element.AddEvent_MouseMove/AddEvent_MouseLeave`(显式 `EnableMouseThrough(false)` 后普通 Element 每次移动都触发, pPt 是元素客户区坐标)、`app.AfterFunc(0, ...)`(把量高推出当前输入/尺寸事件并合并同轮触发)
- 状态栏(StatusBar, 语义见第四节): `xc.XEle_SetPadding`(左右内边距) + `xcc.Layout_Size_Weight/Auto` 三槽 + `EnableMouseThrough`(布局壳保持穿透, 见 185)、`xc.XEle_SetCapture` + `wapi.GetCursorPos`(尺寸抓手拖拽, 屏幕物理增量 ÷ `xc.XWnd_GetDPI`)、`xc.XWnd_GetRect/XWnd_GetClientRect`、`window.Window.SetSize`(底层 `XWnd_SetRect` 吃逻辑像素)、`Window.IsMaxWindow`、`Window.AddEvent_WindProc` + `wapi.WM_SIZE` + `xc.XC_CallUT`、`wapi.LoadImageW(0, wapi.IDC_SIZENWSE, wapi.IMAGE_CURSOR, ...)` + `Element.SetCursor`、`drawx.Draw.DrawLineF/SetLineWidthF`(1px 斜线避免整数截断, 见 186)、`Tooltip.BindTip(..., WithTipSide(TipTop))`、`app.AfterFunc(0, ...)`
