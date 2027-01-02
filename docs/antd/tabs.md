> 台账索引: [ANTD-AUDIT.md](../ANTD-AUDIT.md)

## 十一、Tabs

### 11.1 结论

antd Tabs 的价值在**平级内容分区的标签栏语义**: 受控 `activeKey` / `defaultActiveKey` / `onChange`、单项禁用、标签图标、标签栏左右附加内容、纵向位置、可关闭 / 可新增的编辑式页签(`editable-card` + `onEdit`)、溢出容纳与滚动回调、面板显隐 / 销毁语义, 以及 roving focus 键盘导航。视觉全部不搬(蓝色 `#1677ff` 指示条、选中蓝字、卡片式页签、48/40/32 三档高度、32px 标签间距、40 高卡片头), 换成 shadcn `tabs` 的 default / line 两变体与现有几何。

本库已有 `tabs`(`tabs.go`, 列表 Element + 每标签一个 Button, 全部自绘)已覆盖大部分核心语义: default / line 两变体、横向与纵向堆叠、`WithTabsWrap` 换行、行内前置图标、单标签禁用与选中项禁用自动回退、index 与字符串值双模型(`Active` / `ActiveValue`)、可否决切换(`OnValueChangeVeto`)、无选中态 `-1`(对应 `value=null`)、`BindPanel` 面板显隐、整块列表一个 Tab 站点 + `←/→/↑/↓` / `Home/End` / `Enter·Space`(automatic / manual)、focus-visible 环、line 变体指示条 300ms 滑动、default 变体选中态 150ms 淡入淡出。

缺口与待办: ① **点击回调**已补齐(批次 B) —— `OnTabClick(func(index))` 每次点击可用标签都回调(含重复点击当前项), 禁用项 / 程序化 `SetActive` 不触发, 点击同时切换时先回调它再触发 `OnChange` / `OnValueChange`; ② **可关闭 / 可新增页签**已补齐(批次 C) —— `WithTabsClosable` + `TabsItem.Closable *bool`(nil 跟随组级), 标签内末端 20×20 命中区画固定 lucide `x`, `OnTabClose(func(index) bool)` 可否决, `RemoveTab(index)` 程序化移除; `WithTabsAddable` 在列表末尾放 24×24 幽灵 `+` 钮(固定 lucide `plus`, 独立原生 Button 作 Tab 站点, 点击 / Enter / 空格触发 `OnTabAdd`), `AddTab(item, value...)` / `SetItems(items)` 动态增删; 关当前项回退右邻(末尾回退左), 允许关空(`Active()=-1`, `+` 钮仍在); 增删后等宽重算、纵向 / 换行高度同步、`values` 与 `BindPanel` 绑定前移; ③ 附加内容由外层流式布局行组合承担; 溢出容纳已用 `WithTabsWrap` 换行覆盖(不做滑动条与折叠菜单); ④ 卡片式外观、尺寸档、`indicator` 自定义宽度 / 对齐、`bottom` / `right` 位置、`renderTabBar` / 吸顶、自定义节点图标 / 标签、拖拽排序归 11.3 不做。结论: **不新增组件**, 补在现有 `tabs.go`; 批次 A / B / C 全部落地。

### 11.2 特性汲取表

| 编号 | 特性 | antd 语义 | 本库处理 | 优先级 | 状态 |
|---|---|---|---|---|---|
| TAB1 | 受控 / 默认激活值 `activeKey` / `defaultActiveKey` / `onChange` | `activeKey` 受控当前项 key, `defaultActiveKey` 初始化(默认第一项), `onChange(activeKey)` 切换回调 | 已落地: 索引模型 `WithTabsActive(i)`(默认 0, `-1` = 无选中) / `SetActive` / `Active` / `OnChange(func(index))`; 字符串值模型 `WithTabsValues(...)` + `ActiveValue` / `SetActiveValue` / `OnValueChange(func(value))`(key 即 value); 用户路径经 `OnValueChangeVeto` 可否决(antd 无), 程序化 `SetActive` 不走否决但同步通知回调(设同值早退不通知) | P0 | 已落地 |
| TAB2 | 单标签禁用 `disabled` | `TabItemType.disabled` 禁用某一项, 点击 / 键盘都不响应 | 已落地: `TabsItem.Disabled` / `WithTabsDisabledAt(indexes...)` / `SetDisabled(i, bool)` / `Disabled(i)`; 禁用项不响应点击、方向键跳过、文字与图标按宿主 50% 预混; 选中项被禁用自动回退最近可用标签(全禁用则清空选中 `-1`), 程序化 `SetActive` 仍可选中禁用项 | P0 | 已落地 |
| TAB3 | 标签图标 `icon` | `TabItemType.icon`(5.12) 与 `label` 并列显示在标签头 | 已落地: `TabsItem.Icon`(lucide path 或整段 SVG, 行内前置 16px + gap 6, 有图标时左内边距 4) + `SetIcon(i, path)`; 任意 ReactNode 图标不搬 | P1 | 已落地 |
| TAB4 | 标签居中 `centered` | 标签簇在标签栏内居中展示(默认左对齐成簇) | 不单开选项: 标签始终等宽铺满列表、文字在各自标签内居中(shadcn `flex-1 justify-center`), 没有"左对齐标签簇"形态; 想要标签簇整体居中, 给列表定宽后由外层布局居中即可 | P2 | 不做 |
| TAB5 | 指示条自定义 `indicator` | `{ size?: number \| (origin: number) => number; align: 'start' \| 'center' \| 'end' }`(5.13) 自定义指示条宽度与对齐 | 不搬: line 变体指示条已有(横向 2px 下划线贴当前行底边 / 纵向 2px 竖条贴标签右侧, 整标签宽, 切换 300ms 滑动), 宽度与对齐按 shadcn `inset-x-0` 固定几何, 不开放 `size` / `align` 旋钮 | P2 | 不做 |
| TAB6 | 滑动容纳更多标签(「滑动」demo) | 30 个标签时标签栏可左右 / 上下滑动容纳更多标签; FAQ: 依赖 flex 布局给明确宽度 | 以换行替代: `WithTabsWrap()`(本库扩展)在可用宽装不下时按最小标签宽 72 计算最少行数并把标签数均衡到各行, 每行等宽左对齐、行距 4; 尺寸事件节流到下一轮 UI 循环再重排, 行数变化同步元素与布局项高度并逐级通知祖先重排; 不提供滚动条 / 拖动滑动 | P1 | 已落地 |
| TAB7 | 滚动回调 `onTabScroll` | 标签栏滚动时回调 `{ direction: 'left' \| 'right' \| 'top' \| 'bottom' }`(4.3) | 不做: 溢出用 `WithTabsWrap` 换行(TAB6), 无横向 / 纵向滚动形态, 不设滚动方向事件 | P2 | 不做 |
| TAB8 | 标签栏附加内容 `tabBarExtraContent` | 标签栏左右额外元素: `ReactNode \| { left, right }` | 组合承担(不内建插槽): 外层流式布局行 `HStack` 放 左附加 + Tabs + 右附加(操作钮用现有 Button 等); 列表底色与标签几何不变 | P1 | 已落地 |
| TAB9 | 尺寸档 `size` | `large` / `middle`(默认) / `small` 三档, token 高 48 / 40 / 32、字号 16 / 14 / 14; 页头用大号、弹窗窄容器用小号 | 不做: shadcn tabs 单一几何 —— 列表 h-8(32)、p-[3px]、标签 text-sm font-medium、图标 16; 不设三档; 弹窗内窄容器由外层布局限宽 | P2 | 不做 |
| TAB10 | 页签位置 `tabPosition` 的 top / left | `top` 默认; `left` 标签栏在内容左侧竖排 | 已落地 top / left 等价: 横向默认(列表在顶, 面板由调用方放列表下方); `WithTabsVertical()` / `WithTabsOrientation(TabsVertical)` 把标签纵向堆叠成左列(标签左对齐、高 24、line 指示条贴右侧), 面板由调用方在右侧布局 —— 等价 `left`; 见 TAB11 | P1 | 已落地 |
| TAB11 | 页签位置 `tabPosition` 的 bottom / right 与移动端回退 | `bottom` / `right` 反向位置; 移动端 `left` / `right` 自动切回 `top` | 不做: 指示条几何固定(横向下划线在下 / 纵向竖条在右), `bottom` / `right` 需翻转指示条与外层顺序; 桌面无响应式断点概念, 不做移动端自动回退 | P2 | 不做 |
| TAB12 | 卡片式页签 `type=card` | 卡片式页签外观(`cardBg` / `cardGutter` / `cardHeight` 等 token), 不提供垂直样式 | 不搬视觉: 保持 shadcn 的 `TabsDefault`(bg-muted 胶囊列表 + 选中 bg-background / 暗色 bg-input/30 + border-input) 与 `TabsLine`(透明列表 + 下划线) 两个变体, 不新增卡片外观 | P2 | 不做 |
| TAB13 | 可关闭页签 `closable` / `closeIcon` / `onEdit('remove')` | `type="editable-card"` 时每项 `closable` 默认 true、`closeIcon` 可自定义(传 null/false 隐藏关闭钮); `onEdit(targetKey, 'remove')` 通知移除 | 已落地(批次 C): `WithTabsClosable(on ...bool)` 组级默认 + `TabsItem.Closable *bool` 单标签覆盖(nil 跟随组级); 标签内末端 20×20 命中区画 14px 固定 lucide `x`(颜色跟随标签文字, 悬停 `bg-accent` 圆角底, 禁用项不响应, 沿用 default / line 外观不搬卡片); 点关闭钮只关该项不切换、不触发 `OnTabClick`; `OnTabClose(func(index) bool)` 可否决(false 保留, 返回 true 由组件移除), `RemoveTab(index)` 程序化移除不经过回调; 关当前项回退右邻(末尾回退左), 允许关空(`Active()=-1`, 值回调空串, `+` 钮仍在); 等宽 / 换行高度同步, `values` 同步删, `BindPanel` 绑定前移 / 被移除面板隐藏解绑; `closeIcon` 任意节点不搬 | P1 | 已落地 |
| TAB14 | 可新增页签 `addIcon` / `hideAdd` / `onEdit('add')` / 自定义触发器 | editable-card 列表末尾默认显示 `+`(默认 PlusOutlined, `addIcon` 可自定义), `hideAdd` 隐藏; 「自定义新增页签触发器」demo 隐藏默认加号, 外部按钮调 `onEdit('add')` | 已落地(批次 C): `WithTabsAddable(on ...bool)` 在列表末尾放 24×24 幽灵 `+` 钮(16px 固定 lucide `plus`, 悬停 `bg-accent`, 独立原生 Button 作 Tab 站点, 点击 / Enter / 空格都触发, 键盘焦点环带 + 内描边); `OnTabAdd(func())` 由 `+` 钮触发(回调里调 `AddTab` 并按需 `SetActive`); `AddTab(item TabsItem, value ...string) int32` 末尾追加并重建(不自动选中, `values` 同步 / 未传补空串), `SetItems(items []TabsItem)` 整体替换(夹取选中与值、清越界面板); 外部自定义触发器直接调 `AddTab` 即可, 不必开 `addable`; 不搬 `addIcon` / `removeIcon` 自定义节点(`WithTabsAddable(false)` 即隐藏) | P1 | 已落地 |
| TAB15 | 点击回调 `onTabClick` | 标签被点击即回调 `onTabClick(key, event)` —— 点当前激活项也会触发, 与 `onChange`(值变化)区分 | 已落地(批次 B): `OnTabClick(func(index))` 每次点击可用标签都触发(含重复点击当前项, 不因选中值未变早退); 禁用项 / 越界不触发; 程序化 `SetActive` / `SetActiveValue` 不触发; 点击同时导致切换时先回调 `OnTabClick` 再触发 `OnChange` / `OnValueChange`(切换被否决时点击回调仍已发生); 无事件对象 | P1 | 已落地 |
| TAB16 | 面板内容与生命周期 `children` / `destroyOnHidden` / `forceRender` | `TabItemType.children` 面板内容; `destroyOnHidden`(默认 false)隐藏时销毁; `forceRender`(默认 false)隐藏时也渲染 | 已落地等价: 面板元素由调用方创建, `BindPanel(index, hEle)` 按选中项 `Show` 显隐并 `XEle_AdjustLayout` 父级重排(未绑定索引不影响任何元素, 传 0 解除); 元素常驻 = `forceRender` / 默认不销毁; 需要 `destroyOnHidden` 语义时在 `OnChange` 里自行销毁 / 重建, 不设这两个开关 | P1 | 已落地 |
| TAB17 | 切换动画 `animated` | `boolean \| { inkBar, tabPane }`, 默认 `{ inkBar: true, tabPane: false }` | 部分落地: inkBar = line 变体指示条 300ms `PresenceOnce` 滑动(常开无开关; default 变体选中态底色 / 文字色 150ms 淡入淡出); tabPane = `BindPanel` 即时 `Show` / 隐藏, 不做面板切换动画(shadcn 无此动画) | P2 | 部分落地 |
| TAB18 | 折叠更多菜单 `more` / `MoreProps` / `popupClassName` | 标签溢出时收进末尾下拉菜单(默认 Ellipsis 图标、hover 触发), 可自定义 `more.icon` 与菜单属性 / 类名 | 不做: 溢出由 `WithTabsWrap` 换行解决(TAB6), 不做省略号下拉 / 折叠菜单 / 自定义图标 / DOM 类名 | P2 | 不做 |
| TAB19 | 自定义页签头 `renderTabBar` / 吸顶 / `tabBarGutter` / `tabBarStyle` | `renderTabBar` 替换整个 TabBar 做二次封装(官方 demo 用 react-sticky-box 吸顶); `tabBarGutter` 标签间距, `tabBarStyle` 样式对象 | 不做: 不做 render prop / 任意节点替换; 几何固定(shadcn p-[3px] h-8 / line gap-1 4px), 不设间距 / 样式钩子; 吸顶由页面滚动容器(ScrollArea)与布局承担 | P2 | 不做 |
| TAB20 | 可拖拽标签(官方 demo, dnd-kit) | 用外部 dnd-kit 实现标签拖拽排序, 非 antd 内建 API | 不做: 标签顺序由 items 顺序决定; 批次 C 已落地动态条目, 调用方按新顺序 `SetItems` 重建即可, 不内建拖拽交互 | P2 | 不做 |
| TAB21 | 键盘导航与焦点 | 标签头 roving tabindex, `←/→` 切换, 焦点落当前激活项 | 已落地: 整块列表一个 Tab 站点; `←/→/↑/↓` 移动焦点(跳过禁用、端点不循环)、`Home/End` 首末; automatic(默认)移动即切换, manual(`WithTabsActivation(TabsManual)` / `WithTabsManual`) `Enter/Space` 才切换; focus-visible 只在键盘焦点时画(列表外扩环带 + 标签内描边), 鼠标按下退出; 键盘挂窗口级(见 DESIGN 第八节 152) | P0 | 已落地 |

### 11.3 不搬

- **antd 视觉与 token**: `#1677ff` 指示条 / 选中蓝字、悬停 `#4096ff`、激活 `#0958d9`、未选 `rgba(0,0,0,0.88)`、`cardBg` / `cardGutter` / `cardHeight`(40/48/32) / `cardPadding`(8px 16px)、`horizontalItemGutter` 32、`horizontalItemPadding` 12px 0、`verticalItemPadding` 8px 24px、`titleFontSize` 14 / 16、`zIndexPopup` 1050 —— 全换成 shadcn 令牌与现有几何。
- **卡片式外观 `type=card` / `editable-card`**: 只保留 shadcn 的 default / line 两个变体; 可关闭 / 可新增沿用现有标签外观自绘关闭钮与加号钮(固定 lucide `x` / `plus`), 不搬 antd 卡片边框 / 底色 / 圆角。
- **尺寸三档 `size`、`tabBarGutter`、`tabBarStyle`**: 几何固定(shadcn 列表 h-8 / p-[3px] / text-sm / 图标 16); 不设 large/middle/small 与间距 / 样式钩子。
- **`indicator` 自定义宽度 / 对齐 / 函数式宽度**: 固定整标签宽、贴边对齐(shadcn `inset-x-0`), 不开放旋钮。
- **`tabPosition` 的 `bottom` / `right` 与移动端自动回退**: 只支持 top(横向)与 left 等价(纵向堆叠); 反向位置需翻转指示条与外层顺序, 不做; 桌面无断点概念。
- **滑动标签栏与 `onTabScroll` / `more` 折叠菜单 / `popupClassName`**: 溢出由 `WithTabsWrap` 换行承担, 不做滚动条 / 省略号下拉 / 自定义图标 / DOM 类名。
- **`renderTabBar` / 吸顶 / 自定义节点内容**: `renderTabBar`(react-sticky-box) 是 React render prop; `label` / `icon` / `closeIcon` / `addIcon` / `removeIcon` 的任意 ReactNode 不搬, 本库是文本 + lucide path 模型。
- **`destroyOnHidden` / `forceRender` / `animated` 开关**: 面板由调用方持有并 `BindPanel` 显隐(常驻 = forceRender), 销毁由调用方在 `OnChange` 里处理; 指示条滑动常开, 面板无切换动画。
- **可拖拽标签 demo(dnd-kit)**: 非 antd 内建能力, 不内建拖拽换序。
- **React / DOM 专属 API**: `key` / `event` 对象 / `onEdit` 的 action 事件签名 / `more` 的 DropdownProps / 任意节点插槽 —— Go 侧用索引 / 字符串值 + 闭包回调。
- **antd 三级选项卡的使用建议**: 更次级的页签用 `Radio.Button` —— 本库由现有 `radio` 横向组 / `toggle-group` 组合, 不属 `tabs` 能力。

### 11.4 shadcn 映射

```
default 变体                               line 变体
┌──────────────────────────┐              概览    详情
│ [ 账户 ] [ 密码 ] [ 通知 ] │              ────
└──────────────────────────┘              透明列表 gap-1, 选中 2px 下划线贴当前行底边
bg-muted rounded-lg p-[3px] h-8, 选中 bg-background
```

| 部位 | 规格 |
|---|---|
| 列表 | h-8(32) 横向 / 纵向 h-fit 竖排(标签高 24); rounded-lg; default bg-muted + p-[3px]; line 透明 + gap 4; 标签等宽(横向 `flex-1` / 纵向满宽左对齐); `WithTabsWrap` 换行时每行等宽、行距 4、高度自撑 |
| 标签 | rounded-md; text-sm, 字体沿用默认字号(中文回退按常规, 不强行 700); 未选 text-foreground/60 → 悬停 foreground(`xui.Hover` + `xui.Fade` 过渡); 选中 default bg-background(暗色 bg-input/30 + border-input), line 透明; 禁用文字 / 图标与 muted 各半预混; 行内图标 16 + gap 6, 有图标左内边距 4; 文字 `whitespace-nowrap` 不折行, 变窄时省略号裁剪(有关闭钮时在关闭钮左侧区域居中) |
| 关闭钮 / 新增钮 | 关闭钮: 标签内右侧 20×20 命中区(距右缘 3px 垂直居中), 画 14px 固定 lucide `x`, 颜色跟随标签文字, 悬停画 `bg-accent` 圆角底 + `foreground`; 禁用项不响应。新增钮: 24×24 幽灵按钮, 16px 固定 lucide `plus`, 未悬停 foreground/60 → 悬停 `Accent` 底 + foreground; 独立原生 Button(Tab 站点), 键盘焦点在列表层画 3px 环带 + 自身 1px `ring` 描边 |
| 指示条 | line 变体: 横向 2px `foreground` 下划线贴当前行底边(换行时贴当前行), 纵向 2px 竖条贴标签右侧; 切换 300ms `PresenceOnce` 四边插值滑动, 过渡中不让标签矩形覆盖位置; 增删条目 / 关当前项后停掉旧过渡, 按当前选中标签矩形重新落位 |
| 焦点 | 整块列表一个 Tab 站点(有 `+` 钮时 `+` 是紧随其后的第二个原生 Tab 站点); focus-visible 环 = 列表上外扩 2px 的 3px `ring/50` 环带 + 标签内 1px `ring` 描边(`+` 钮同理), 仅键盘焦点显示; 鼠标按下退出 |
| 面板 / 外部动作 | 面板是调用方元素, `BindPanel(index, hEle)` 显隐 + 父级重排; 左右附加内容由外层 `HStack` 行组合(TAB8) |
| 状态 / 边界 | 禁用 50% 预混、选中项禁用自动回退、`-1` 无选中(隐藏全部绑定面板、值回调空串)、否决切换; 可关闭 / 可新增已落地(关闭只关该项、可否决、关当前项回退右邻 / 末尾左邻、允许关空 `-1`, 增删仅鼠标点 ×、无键盘删除快捷键); 无卡片变体 / 尺寸档 / 滚动 / 拖拽排序 |

### 11.5 现有与建议 API

```go
// 已有: tabs.go
func NewTabs(x, y, cx int32, hParent int, labels []string, opts ...TabsOption) *Tabs
func NewTabsItems(x, y, cx int32, hParent int, items []TabsItem, opts ...TabsOption) *Tabs
type TabsItem struct {
    Text     string // 标签文字
    Icon     string // 行内前置图标(lucide path 或整段 SVG)
    Disabled bool
    Closable *bool // nil 跟随 WithTabsClosable; true / false 单标签覆盖
}

type TabsVariant int     // TabsDefault / TabsLine
type TabsOrientation int // TabsHorizontal / TabsVertical
type TabsActivation int  // TabsAutomatic / TabsManual
WithTabsVariant / WithTabsActive(i int32) / WithTabsOrientation / WithTabsVertical
WithTabsActivation / WithTabsManual / WithTabsDisabledAt(indexes ...int32)
WithTabsValues(values ...string) / WithTabsWrap()
WithTabsClosable(on ...bool) / WithTabsAddable(on ...bool) // 组级开关, 不传默认开

Tabs: Active() / SetActive(i int32) / ClearActive() / Activate(i int32)
      ActiveValue() / SetActiveValue(v string)
      SetText(i, text) / SetIcon(i, icon) / SetDisabled(i, disabled) / Disabled(i)
      AddTab(item TabsItem, value ...string) int32 // 末尾追加(不自动选中); 配置了 values 时同步(未传补空串)
      RemoveTab(index int32) *Tabs                 // 程序化移除, 不经过 OnTabClose; 关当前项回退右邻 / 末尾左邻
      SetItems(items []TabsItem) *Tabs             // 整体替换; 选中越界夹到最后, 值截断 / 补齐, 清越界面板
      BindPanel(index int32, hEle int) / OnChange(fn func(int32)) / OnValueChange(fn func(string))
      OnTabClick(fn func(index int32)) // 每次点击可用标签都触发(含当前项); 禁用 / 程序化不触发
      OnTabClose(fn func(index int32) bool) // 点关闭钮先问它, false 保留; 程序化 RemoveTab 不触发
      OnTabAdd(fn func())                   // + 钮点击 / Enter / 空格触发; 回调里调 AddTab
      OnValueChangeVeto(fn func(value string) bool)
```

### 11.6 交互与键盘

- **切换路径**: 点击 / 方向键(automatic) / `Enter·Space`(manual) 统一走可否决入口, `OnValueChangeVeto` 任一返回 false 取消切换(焦点已移到目标); 程序化 `SetActive` / `SetActiveValue` 不走否决但同步通知 `OnChange` / `OnValueChange`(同值早退)。点击另走 `OnTabClick`: 每次点击可用标签都先回调它(含重复点击当前项, 不因选中值未变早退), 再走切换与 `OnChange` / `OnValueChange`; 禁用项与程序化 `SetActive` 不触发 `OnTabClick`。
- **关闭 / 新增**: 点关闭钮(鼠标命中 20×20 区, 禁用项不响应)只关该项不切换、不回调 `OnTabClick`。关闭前先问 `OnTabClose(index)`, 返回 false 保留且无任何状态变化; 返回 true 由组件移除(回调里要异步确认时返回 false 并自行 `RemoveTab`)。`RemoveTab` / `SetItems` 是程序化入口, 不经过 `OnTabClose`。关当前项: 右邻顶到同下标成为选中(末尾则回退左邻), 关空 `Active()=-1`、全部绑定面板隐藏、`OnValueChange` 收空串、列表保留可继续 `+`; 关当前项之前的下标: 同一个标签仍在选中, 下标前移并通知新下标 / 同值; 关当前项之后的下标: 选中不变不通知。面板绑定随下标前移(保持面板跟住标签), 被移除项的面板先隐藏再解绑; `values` 同步删。`AddTab` 只追加不切换选中(常见写法: 回调里 `idx := AddTab(...); SetActive(idx)`), `+` 钮只触发 `OnTabAdd`, 未注册时无动作; `+` 钮是独立原生 Button(Tab 链可聚焦, Enter 原生触发、空格由 KeyDown 补齐, 焦点环在列表层画环带), 外部自定义新增触发器直接调 `AddTab` 即可。动态增删复用按钮槽位(删条目隐藏尾部冗槽而非销毁当前点击的按钮), 重建后按当前条目数重算等宽 / 纵向高度 / 换行行数并通知祖先重排; 换行下 `+` 钮优先放末行空位, 放不下另起一行; 标签文字 `nowrap` + 省略号, 变窄不折行。
- **键盘**: 标签列表是一个 Tab 站点(开 `WithTabsAddable` 时 `+` 钮是紧随其后的原生 Tab 站点); 列表内 `←/→/↑/↓` 相邻移动(跳过禁用, 端点不循环), `Home/End` 首末; automatic 默认(焦点移动即切换), manual 用 `WithTabsActivation(TabsManual)` 或 `WithTabsManual()` 时 `Enter/Space` 才激活; Tab 移出列表; focus-visible 环只在键盘焦点时画, 鼠标点击后退出。
- **禁用 / 回退 / 无选中**: 禁用项不响应点击、不进焦点; 当前选中项 `SetDisabled(true)` 自动落到最近可用标签, 全禁用清空到 `-1`; `WithTabsActive(-1)` / `SetActive(-1)` / `ClearActive()` 表示无选中, 绑定面板全部隐藏、`OnValueChange` 收空串、键盘从第一个可用标签进入(对应 Base UI `value=null`)。
- **面板**: `BindPanel(index, hEle)` 只交换 `Show` 并重排父级, 元素常驻(调用方管理生命周期); 未绑定的索引无副作用, 传 0 解除绑定。
- **换行**: `WithTabsWrap()` 只作用于横向; 按实际元素宽计算行数 / 每行个数 / 等宽, 尺寸事件延迟到下一轮 UI 循环执行, 行数变化时同步自身高度并逐级通知祖先; 纵向忽略。
- **纵向**: 标签纵向堆叠在左列, 文本左对齐, line 指示条为右侧 2px 竖条; `←/→` 与 `↑/↓` 都可移动焦点。
- **指示条**: line 变体切换时从旧标签矩形滑到新标签(300ms, 每次切换新 `PresenceOnce` 过渡, 旧过渡按序号停写), 非过渡中每帧跟住当前标签矩形, 换行 / resize 不落后; default / line 的选中态底色与文字色 150ms 淡入淡出(`HoverItem`, 初始与重建 Snap 到位)。
- **主题**: paint 实时取 `xui.Current()` 令牌; 暗色 default 选中用 `bg-input/30 + border-input` 而非 `bg-background`; 禁用按宿主 50% 预混; 悬停颜色走 `xui.Hover` + `xui.Fade` 无定时器。
- **边界**: 标签只有文字 + 行内图标(不折行, 超宽省略号), 不支持任意节点内容; 横向标签等分构造时的 `cx`(未开换行时不随元素缩放重排); 关闭钮仅鼠标可点, 不设键盘删除快捷键; 无滚动 / 折叠 / 面板动画 / 反向位置 / 拖拽排序(11.3 不做)。

### 11.7 落地批次

1. **批次 A（既有能力对照，无需改码）** — TAB1–TAB3 / TAB6 / TAB8 / TAB10 / TAB16 / TAB17(inkBar) / TAB21 已由现有 `tabs` 覆盖, 不新增组件或 API; 本次只登记对照结论与写法(11.4 / 11.5 / 11.6)。
2. **批次 B（P1，已落地）** — TAB15 点击回调: `tabs.go` 新增 `OnTabClick(func(index int32))`; 点击先经 `handleTabClick`(越界 / 禁用拦下, 可用标签回调 `OnTabClick`) 再聚焦与 `setActive`, 点击同时切换时 `OnTabClick` 先于 `OnChange` / `OnValueChange`、被否决时点击回调仍已发生; 程序化 `SetActive` / `SetActiveValue` 不触发 `OnTabClick`; `tabs_test.go` 新增 `TestTabsOnTabClick`; demo 导航2 标签页卡片新增「点击回调」对照示例与状态 Label。
3. **批次 C（P2，已落地）** — TAB13 / TAB14 可关闭 / 可新增页签: `tabs.go` 新增 `WithTabsClosable` / `WithTabsAddable`、`TabsItem.Closable *bool`、`AddTab(item, value...)` / `RemoveTab` / `SetItems`、`OnTabClose` 可否决、`OnTabAdd`; 标签内 20×20 命中区画 14px 固定 lucide `x`(悬停 `bg-accent` 底, 光标坐标换算复用 Sidebar 的口径), 列表末尾 24×24 幽灵 `+` 钮(独立原生 Button: 点击 / Enter / Space 触发, Tab 可聚焦); 按钮槽位复用式重建(删条目隐藏尾部冗槽, 不在点击回调里销毁自身), 增删后重算等宽 / 纵向 / 换行高度并通知祖先重排, 同步 `values` 与 `BindPanel` 绑定(前移 / 隐藏解绑), 关闭当前项回退右邻 / 末尾左邻、允许关空 `-1`; 标签文字加 `nowrap` + 省略号(对齐 shadcn `whitespace-nowrap`, 变窄不折行); `tabs_test.go` 新增 `TestTabsLayoutAddable` / `TestTabsCloseGeometryAndOverride` / `TestTabsDynamicItems` / `TestTabsCloseCallback` / `TestTabsPanelShift`; demo 导航2 标签页卡片新增「可关闭 / 可新增」对照示例(概览固定不可关, 详情 / 日志带 ×, 末尾 +, 状态 Label)。
4. 其余按 11.3 不搬。每批落地后: 更新本表状态 → `已落地`, 完成记录进 [CHANGELOG.md](../CHANGELOG.md); 不写日期。

### 11.8 实现前探针验证

- **批次 A 既有边界复核(验收时对照, 无代码改动)**:
  - 受控 / 值: index 与 value 两套读写一致; `SetActive` 设同值不通知、设异值通知一次; `WithTabsActive(-1)` / `ClearActive` 后面板全隐、值回调空串。
  - 否决: 点击 / automatic 方向键 / manual `Enter·Space` 都经过 `OnValueChangeVeto`; 程序化 `SetActive` / `SetActiveValue` 不经过。
  - 禁用与回退: `SetDisabled` 禁用当前项自动回退最近可用, 全禁用清空; 禁用项被点击与键盘跳过。
  - 换行: 窗口由宽变窄 / 变宽后行数、每行等宽、行距与元素高度同步, 祖先 Auto 高卡片让位; 换行后 line 指示条贴当前行底边。
  - 纵向: 左列堆叠、文本左对齐、指示条在右; `←/→/↑/↓` 与 `Home/End` 正确。
  - 键盘与焦点: 整块只有一个 Tab 站点; focus-visible 环只在键盘焦点显示、鼠标点后消失; 列表内空隙点击不留环。
  - 面板: `BindPanel` 显隐 + 父级 `AdjustLayout` 正常, 解除绑定传 0 不报错; 未绑定索引无副作用。
  - 主题: 切浅 / 暗色后列表、选中、禁用、指示条、焦点环实时换色; 暗色 default 选中为 `bg-input/30` + `border-input`。
- **批次 B 实测(已落地)**: 单测 `TestTabsOnTabClick` 覆盖返回自身 / 清空回调 / nil 安全、可用标签(含当前项重复点击)每次回调、禁用与越界不回调; 实机 demo 导航2「点击回调(OnTabClick)」: 点当前项只显示「点击: N」、不触发 `OnChange`, 切到别的标签由 `OnChange` 落到「切换: N」。
- **批次 C 实测(已落地)**: 单测 `TestTabsLayoutAddable`(横向 / 纵向 / 换行 + 钮排布与高度)、`TestTabsCloseGeometryAndOverride`(20×20 命中区 + 单项 `Closable` 覆盖)、`TestTabsDynamicItems`(`AddTab` / `RemoveTab` 回退分支 / `values` 同步 / `SetItems` / `OnTabAdd` / 通知)、`TestTabsCloseCallback`(否决 / 程序化绕过)、`TestTabsPanelShift`(面板绑定前移); 实机 demo 导航2「可关闭 / 可新增」卡(150% DPI, 亮 / 暗主题): 概览固定无 ×, 详情 / 日志带 ×, 点非当前项 × 只关不切换且选中不变、点当前项 × 回退左邻并更新「当前: N」, 宽度随数量重算, 点 + 与 Tab 聚焦后 Enter / Space 均新增并选中, × 悬停 `bg-accent` 与 + 焦点环带正常, 暗色选中为 `bg-input/30 + border-input`; 换行 / line 变体的动态增删未单独做实机截图, 由几何纯函数与共用绘制路径覆盖; 关闭钮不设键盘删除快捷键, 不做拖拽排序。

### 11.9 验收要点

- 批次 A: 11.8 复核项全部通过且不回归现有 `tabs` 行为; `go test ./...` / `go vet ./...` 全绿(无组件改动时也应保持全绿)。
- 批次 B(已落地): `OnTabClick` 语义符合 TAB15 / 11.8; 点击当前项有回调且不触发 `OnChange`; 禁用项 / 程序化不触发; demo 导航2 对照示例与单测补齐; 键盘与焦点环不回归。
- 批次 C(已落地): 关闭 / 新增交互符合 TAB13 / TAB14 / 11.8: 关闭钮命中只关该项、可否决保留、关当前项回退右邻 / 末尾左邻、允许关空 `Active()=-1`; 增删后等宽 / 纵向与换行高度 / `values` / `BindPanel` 同步; `+` 钮点击与键盘(Enter / Space)触发 `OnTabAdd`, 外部触发器用 `AddTab` 等价; 单测见 11.8 全部通过。
- 边界口径: 卡片外观、size 三档、`indicator` 自定义宽度 / 对齐、`bottom` / `right`、滑动与 `onTabScroll`、`more` 折叠菜单、`renderTabBar` / 吸顶、拖拽排序、`destroyOnHidden` / `forceRender` 开关、`animated` 的 tabPane 部分均不做(11.3), 结论与 11.2 一致。
- 回归与分发: 批次 B / C 只改 `tabs.go` / `tabs_test.go` 与 demo 对照(无新增下发文件, `registry.json` 的 `tabs` 闭包不变), 临时项目 `add tabs` + `go build ./ui` 通过; 纯装饰元素无原生焦点框(见 DESIGN 210)。

