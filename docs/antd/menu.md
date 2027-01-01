> 台账索引: [ANTD-AUDIT.md](../ANTD-AUDIT.md)

## 十、Menu

### 10.1 结论

antd Menu(导航菜单)的价值在**持久型导航列表**的三形态与一整套导航语义: 顶部导航(`horizontal`, 下拉子菜单 / 选中指示 / 水平溢出省略)、内嵌菜单(`inline`, 子菜单原地展开 / 缩进 / 缩起为图标栏)、垂直弹出菜单(`vertical`, 子菜单侧边弹出), 以及受控 `selectedKeys` / `openKeys`、`multiple` / `selectable`、分组 / 分隔 / 图标 / `extra` / `danger` / `disabled`、只展开当前父级(手风琴)、`title` 折叠提示与 `triggerSubMenuAction` / 开合延时。视觉全部不搬(蓝底选中、activeBar 下划线、40 高条目、80 宽折叠栏、`#001529` 暗色等), 换成 shadcn 令牌与现有组件皮肤。

本库不新增"大而全"的 Menu 组件: shadcn 本身就把持久导航拆成三件 —— 顶部导航用 `navigation-menu`(触发区 + 共享视口 + 内容链接)或 `menubar`(命令式菜单栏: 触发钮 + 下拉面板 + 多级子菜单), 侧边 / 内嵌导航用 `sidebar`(分组 + 菜单按钮 + 内联子菜单 + 图标栏折叠 + tooltip), 弹出式命令列表用 `menu` 原生弹层 + 窗口级皮肤(见第九节)。现有 API 已覆盖绝大多数可搬语义: 选中态由调用方持有(`SidebarMenuButton.SetActive` / `NavigationMenuLink.SetActive` 等), 展开态用 `SubOpen` / `SetSubOpen` / `ToggleSub` 与父项 `WithSidebarItemOnClick` 组合实现受控 `openKeys` 与手风琴, 条目模型用构造方法 + 闭包替代 `items` / `key`。

缺口与待办: ① 顶部导航的**当前项选中态**已补齐(批次 B): `navigation-menu` 内容链接原有 `SetActive`, 顶级普通链接与菜单触发区补上 `NavigationMenuItem.SetActive(bool)` / `Active()`(对应 antd `selectedKeys` 与子菜单含选中项时触发区高亮; shadcn 顶级 `NavigationMenuLink` 有 `data-active`); ② 水平空间的**溢出省略折叠**已补齐(批次 C): `menubar` / `navigation-menu` 新增可用宽上限(`WithMenubarMaxWidth` / `SetMaxWidth`、`WithNavigationMenuMaxWidth` / `SetMaxWidth`), 放不下的末尾顶级项收进末尾省略号触发菜单(等价 `overflowedIndicator`, 图标固定 lucide Ellipsis); 菜单栏省略号面板把被收起菜单按子菜单递归镜像, 导航菜单省略号面板列被收起顶级项且隐藏菜单的共享视口贴省略号下方打开; ③ `vertical` 弹出形态、运行时切 `mode`、折叠后悬停弹子菜单、内嵌多级子菜单、侧栏 `danger`、组件级 `theme` 等归 10.3 不做。结论: **不新增组件**; 批次 A 只登记现有组合对照, 批次 B / C 已落地。

### 10.2 特性汲取表

| 编号 | 特性 | antd 语义 | 本库处理 | 优先级 | 状态 |
|---|---|---|---|---|---|
| MN1 | 顶部导航形态 `mode=horizontal` | 水平顶部导航; 顶级项可带子菜单(悬停 / 点击下拉)或直接是链接; 选中项高亮(下划线指示条) | 不新增组件, 按内容分流: 导航链接 + 带说明面板用 `navigation-menu`(`AddMenu` 触发区 + 共享视口 `Content.Link` + `AddLink` 顶级链接); 命令式菜单栏(文件 / 编辑…) 用 `menubar`(触发钮 + 自绘下拉面板 + 多级子菜单 + 悬停切换 + 勾选 / 单选 / 快捷键); 两者悬停切换 / 点击开合 / 键盘已有; 顶级当前项选中态见 MN7 | P0 | 已落地 |
| MN2 | 内嵌菜单形态 `mode=inline` | 竖向菜单; 子菜单在父项下方原地展开, 可多级递归; 缩进默认 24; chevron 旋转 | `sidebar`: `AddGroup` 分组 + `AddItem` 菜单按钮 + `AddSub` 内联子菜单(左侧 1px 竖线 + 缩进、200ms 高度过渡、chevron 展开旋转 90°); 选中态 `SetActive`; 内嵌只做一层(同 shadcn sidebar `SidebarMenuSub`), 多级递归归 10.3 | P0 | 已落地 |
| MN3 | 垂直弹出形态 `mode=vertical` | 竖向排列, 子菜单在侧边弹出(不原地展开) | 不做 —— 侧边导航统一用 `sidebar` 内嵌展开; 竖向弹出列表用 `menu` 原生弹层命令菜单; `menubar` 固定横向; shadcn 无 vertical popup nav 对应件 | P2 | 不做 |
| MN4 | 运行时切换菜单类型(「切换菜单类型」demo) | 同一实例在 `inline` / `vertical` / `horizontal` 间动态切换 | 不做 —— 形态由组件类型决定(`sidebar` / `menubar` / `navigation-menu`), 切换需重建实例; Go 侧无 CSS 类切形态概念 | P2 | 不做 |
| MN5 | 缩起内嵌 `inlineCollapsed` + `title` 折叠提示 | `inlineCollapsed` 收起成图标栏(默认宽 80); 折叠后悬停条目显示 `title` 悬浮标题; 父项悬停弹子菜单 | `sidebar`: `WithSidebarCollapsible(SidebarCollapsibleIcon)` + `WithSidebarOpen(false)` / `Toggle` / `SetOpen` / Ctrl+B(可关); 折叠宽 48(3rem, shadcn); `WithSidebarItemTooltip(title)` 悬停提示; 折叠时隐藏文字 / 分组标签 / 徽章 / 动作 / 子菜单(同 shadcn `group-data-[collapsible=icon]`); 父项悬停弹子菜单归 10.3 不做 | P0 | 已落地 |
| MN6 | 展开受控 / 默认展开 / 手风琴 `openKeys` / `defaultOpenKeys` / `onOpenChange` / 只展开当前父级 | `openKeys` 受控展开数组, `defaultOpenKeys` 初始展开, `onOpenChange(openKeys)` 通知; 「只展开当前父级菜单」demo 用受控 openKeys 只保留一个 | `sidebar`: 子菜单默认展开(AddSub 后 `SetSubOpen(false)` 即起手收起), `SubOpen()` / `SetSubOpen(bool)` / `ToggleSub()` 读写; 用户点击父项(含键盘回车 / 空格走原生 Button)时先 `ToggleSub` 再回调 `WithSidebarItemOnClick`, 在回调里读 `SubOpen()` 并 `SetSubOpen(false)` 关其它父项 → 等价受控 openKeys 与手风琴; 不另设 keys 数组 / `OnOpenChange`; `menubar` 弹出子菜单由自身管理开合 | P0 | 已落地 |
| MN7 | 选中模型 `selectedKeys` / `defaultSelectedKeys` / `selectable` / `multiple` / `onSelect` / `onDeselect` | 选中 key 数组(受控 / 非受控), `multiple` 多选, `selectable=false` 禁止选中, 点已选项取消并调 `onDeselect` | 状态由调用方持有: `sidebar` `WithSidebarItemActive` / `SetActive` / `Active` 逐项控制 —— 单选在点击回调里清旧项, 多选多项同时置 true, 取消选中在回调里按 `Active()` 翻转, 不设选中态即 `selectable=false`; `navigation-menu` 内容链接 `SetActive` / `Active` 已有, 顶级普通链接与菜单触发区也支持 `SetActive(bool)` / `Active()`(批次 B: `bg-muted/50`, 悬停回 `bg-muted`; 菜单触发区可由调用方在子项激活时置 true, 对应子菜单含选中项时标题高亮); `menubar` / `menu` 的勾选 / 单选由 `Check` / `Radio` + `OnRadioGroupChange` 承担; 无 key 数组(Go 指针 / 闭包即条目身份) | P0 | 已落地 |
| MN8 | 声明式条目模型 `items` / `ItemType` / `key` | `items: ItemType[]`(MenuItem / SubMenu / Group / Divider), `key` 唯一标志, 回调带 `key` / `keyPath` / `domEvent` | 声明式数组不搬, 用构造方法: `Sidebar` 的 `AddGroup` / `AddItem` / `AddSub` / `AddSeparator`, `Menu` / `Menubar` 的 `Item` / `Check` / `Radio` / `Label` / `Separator` / `Sub`; 回调闭包直接绑定条目, 不设 key / keyPath / 事件对象(同 9.3) | P0 | 已落地 |
| MN9 | 条目图标 `icon` | 任意 ReactNode 图标 | 统一 lucide path: `Sidebar` `AddItem(text, icon)` / `SetIcon(path)`, `MenuIcon(path)`(`menu` / `menubar`), `NavigationMenuLink.SetIcon(path)`; 任意 ReactNode 不搬 | P1 | 已落地 |
| MN10 | 条目额外内容 `extra` | 右侧额外节点 ReactNode(5.21), 如标签 / 自定义控件 | 文本 / 徽章 / 动作覆盖常见形态: `menu` / `menubar` 的 `MenuShortcut`(右对齐小字), `sidebar` 的 `WithSidebarItemBadge` / `SetBadge` + `WithSidebarItemAction` / `SetAction`(20×20 动作钮) / `Content()` 内容槽; 任意 ReactNode 不搬 | P1 | 已落地 |
| MN11 | 危险条目 `danger` | 菜单项错误状态样式, 用于删除等危险操作 | 弹出菜单 / 菜单栏已有 `MenuDestructive`(`menu` / `menubar`: 红字 + hover 红淡底); `sidebar` 不做 danger 变体(与 shadcn sidebar 一致, 无 destructive 菜单按钮样式), 危险操作放弹层菜单或行尾动作钮 | P2 | 不做 |
| MN12 | 禁用 `disabled` | `MenuItemType.disabled` / `SubMenuType.disabled` | `sidebar` `WithSidebarItemDisabled` / `SetDisabled`(整行含子菜单开合禁用, 50% + 不响应); `menu` / `menubar` `MenuDisabled()`(条目与子菜单触发项禁用, 禁用子菜单不可展开) + `Menu.SetDisabled(true)` / `Menubar.SetDisabled(v)` 整菜单禁用; `navigation-menu` `NavigationMenuItem.SetDisabled(v)`(禁用中的菜单自动收起) | P0 | 已落地 |
| MN13 | 子菜单 SubMenuType(`children` / `icon` / `disabled` / `onTitleClick`) | 递归 `children`; 点击子菜单标题 `onTitleClick`; `icon` / `disabled` | `menubar` `Sub(text, build, opts)` 可递归(弹出面板, 悬停 / 点击 / → 展开; 子菜单与父面板重叠 4px); `menu` `Sub` 可递归(原生菜单); `sidebar` `AddSub()` 一层内嵌(同 shadcn sidebar); `icon` = `MenuIcon` / 父项 icon 参数; `disabled` = `MenuDisabled` / `WithSidebarItemDisabled`; `onTitleClick` = 父项 `WithSidebarItemOnClick`(点击 / 键盘激活后回调, 此时子菜单已切换) | P0 | 已落地 |
| MN14 | 分组 `MenuItemGroupType` 与分隔线 `MenuDividerType`(`dashed`) | `type: 'group'` 分组标题 + `children`; `type: 'divider'` 分隔线, 可 `dashed` | `sidebar` `AddGroup(label)`(组标签 / 组动作 / 骨架行) + `AddSeparator()`; `menu` / `menubar` `Label(text)`(分组标签) + `Separator()`; `dashed` 虚线不搬(shadcn 分隔线统一 1px 实线 `bg-border`) | P1 | 已落地 |
| MN15 | 主题 `theme: light \| dark` 与子菜单 `theme` | 组件内建 light / dark; `SubMenuType.theme` 让子树换主题 | 由全局主题系统承担 —— 各组件绘制实时取 `xui.Current()` 令牌, 切主题自动重绘, 无需组件 `theme` 开关; 子树单独主题不搬(全局令牌统一) | P0 | 已落地 |
| MN16 | 子菜单触发方式与延时 `triggerSubMenuAction` / `subMenuOpenDelay` / `subMenuCloseDelay` | `hover`(默认) / `click`; 打开延时默认 0s、关闭延时默认 0.1s | `menubar` 悬停与点击都可展开子菜单(移出 / 切行收拢, 即时); `sidebar` 内嵌子菜单点击 / 键盘开合(同 antd inline); 不设 `triggerSubMenuAction` 开关与开合延时配置(延时配置归 10.3 不搬) | P1 | 已落地 |
| MN17 | 水平溢出折叠 `overflowedIndicator` | 水平空间不足时自动把放不下的顶级项收进省略号下拉(默认 `<EllipsisOutlined />`, 可自定义); FAQ 要求 flex 布局给明确宽度才生效 | 已落地: `menubar` `WithMenubarMaxWidth(px)` / `SetMaxWidth(px)`、`navigation-menu` `WithNavigationMenuMaxWidth(px)` / `SetMaxWidth(px)` 设定可用宽上限; 超宽时按"左留白 + gap + 省略号宽 + 右留白"算能放下几个, 末尾放不下的收进末尾省略号触发区(固定 lucide `Ellipsis`, 无自定义图标); 菜单栏省略号面板把每个被收起顶级菜单作子菜单条目并递归镜像(共享 `menuItem`, 勾选/单选/回调同步, 子菜单最小宽 128 / 重叠 4px); 导航菜单省略号面板列被收起项(当前页 `bg-muted/50`, 悬停 `muted`), 链接点击回调并收起, 菜单项在省略号下方打开共享视口; 不做自动量父级 `Fill` 宽(只认显式 MaxWidth) | P2 | 已落地 |
| MN18 | 预渲染 / 关闭销毁 `forceSubMenuRender` | 子菜单展示前先渲染进 DOM(默认 false) | 不做 —— `sidebar` 子菜单常驻布局元素(高度过渡, 收起隐藏), `menubar` / `navigation-menu` 面板懒创建、每次打开按调用方状态重建, 无 DOM 预渲染概念 | P2 | 不做 |
| MN19 | 事件与回调 `onClick` / `onSelect` / `onDeselect` / `onOpenChange` | 回调参数 `{ item, key, keyPath, selectedKeys, domEvent }`; `onOpenChange(openKeys)` | 闭包 / 现有回调承担: 点击 `WithSidebarItemOnClick` / `MenuOnSelect` / `MenuOnCheck`; 单选组 `OnRadioGroupChange`; 开合 `Menubar.OnOpenChange(bool)` / `NavigationMenu.OnValueChange(value)` / `sidebar` 父项回调 + `SubOpen()`; 无事件对象 / keyPath / 数组参数(调用方持有状态即真相) | P1 | 已落地 |
| MN20 | 开发者注意事项与 FAQ(ul / li 结构、只支持 `Menu.*` 子元素、二次渲染、flex 响应式) | DOM 结构约束、HOC 封装要求、二次渲染收集嵌套结构; flex 容器需 `minWidth: 0; flex: auto` | 不做 —— React / DOM 实现细节, Go 侧无对应概念; 响应式省略对应 MN17 溢出折叠(不是 CSS 布局前提) | P2 | 不做 |
| MN21 | 样式 / 定位钩子 `style` / `popupClassName` / `popupOffset` | 根节点样式、子菜单弹出层类名与偏移量 | 不搬 —— 外观统一走主题令牌 + 固定几何; 弹出定位用现有选项(`Menu.Width` / `Side` / `Align` / `Offset`, `WithNavigationMenuWidth`, 菜单栏子菜单固定重叠 4px), 不设 CSS 类 / 自定义偏移钩子 | P2 | 不做 |
| MN22 | 缩进与展开图标 `inlineIndent` / `expandIcon` | inline 缩进宽度可调(默认 24); 子菜单展开图标可自定义 ReactNode | 不搬 —— 内嵌缩进固定 shadcn sidebar 几何(`mx-3.5` + `border-l` + `px-2.5`), 展开箭头固定 lucide `ChevronRight`(展开旋转 90°) / `ChevronDown`, 不设几何 / 图标参数 | P2 | 不做 |

### 10.3 不搬

- **antd 视觉与 token**: `#1677ff` / `#e6f4ff` 选中、activeBar 2px 下划线、`itemHeight` 40、`itemMarginBlock` / `itemMarginInline` 4、`itemBorderRadius` 8、`iconSize` 14、`groupTitleColor` / 组标题 14、`inlineCollapsed` 宽 80、`dropdownWidth` 160、`darkItemBg` `#001529` / `darkPopupBg` / `darkSubMenuItemBg` `#000c17`、`zIndexPopup` 1050、危险红 `#ff4d4f` —— 全换成现有 shadcn 皮肤令牌(`sidebar-*` / `menubar` / `navigation-menu` / `menu` / `popover` / `accent` / `muted` / `destructive`)。
- **统一 Menu 组件、三种 `mode` 共用同一实例与运行时切换菜单类型**: shadcn 按形态拆组件(顶部 `navigation-menu` / `menubar`、侧栏 `sidebar`、弹层 `menu`), 本库跟随; 运行时切换形态由调用方重建对应组件。
- **`mode="vertical"` 竖向弹出子菜单形态**: 侧边导航用 `sidebar` 内嵌展开; 竖向弹出列表用 `menu` 原生弹层命令菜单; 不为持久竖向弹出导航单开形态。
- **`inlineCollapsed` 折叠态悬停弹出子菜单**: shadcn sidebar 折叠为图标栏时同样隐藏子菜单(`group-data-[collapsible=icon]:hidden`), 只保留 `WithSidebarItemTooltip` 提示; 不搬 antd 的折叠态弹出子菜单。
- **内嵌多级子菜单递归**: `sidebar` 内嵌子菜单只做一层(同 shadcn `SidebarMenuSub`), 更深层级拆成多个分组或页面; 弹出菜单(`menu` / `menubar`)可递归。
- **DOM / React 结构约束与 FAQ**: `ul` / `li` 子元素限制、只支持 `Menu.*` 子元素、二次渲染收集结构、flex 布局 `minWidth: 0; flex: auto` 前提 —— React / DOM 专属, Go 侧无对应概念(溢出行为归 MN17)。
- **任意 ReactNode 内容**: `label` / `icon` / `extra` / `expandIcon` / `overflowedIndicator` / `title` 的任意节点渲染; 本库是文本 + lucide path + 闭包模型, 复杂行用 `Content()` 内容槽(侧栏)或 `Handle()`(导航菜单内容区)放自定义控件。
- **`items` 数组与 `key` / `keyPath` / `domEvent`**: 构造方法 + 闭包绑定, 指针 / 闭包即条目身份; 无事件对象。
- **`selectedKeys` / `openKeys` 数组与 `onOpenChange(openKeys)`**: Go 侧状态由调用方持有(`SetActive` / `SetSubOpen`), 回调只给"发生了什么"(`WithSidebarItemOnClick` / `Menubar.OnOpenChange`)。
- **`dashed` 虚线分隔**: shadcn 分隔线统一 1px 实线 `bg-border`。
- **组件级 / 子树 `theme` 开关**: 主题由 `xui` 全局主题系统切换, 组件实时取令牌; 不做单个菜单 / 单个子菜单换主题。
- **`forceSubMenuRender` / `popupClassName` / `popupOffset` / `inlineIndent` / `subMenuOpenDelay` / `subMenuCloseDelay` / `triggerSubMenuAction` 开关**: DOM 预渲染 / 样式类 / 几何与延时的细粒度旋钮; 本库几何按 shadcn 固定, 子菜单即时展开, 悬停与点击都可触发(不单设开关)。
- **`sidebar` 的 `danger` 条目**: shadcn sidebar 无 destructive 变体; 危险操作放 `menu` / `menubar`(`MenuDestructive`)或行尾动作钮。
- **`overflowedIndicator` 自定义图标与自动量父宽**: 省略号图标固定 lucide `Ellipsis`(16); 宽度只认显式 `MaxWidth`, 不自动读父级 `Fill` 宽(Go 侧父级可用宽需调用方/布局系统给出)。

### 10.4 shadcn 映射

```
顶部导航: navigation-menu                   菜单栏: menubar
[开始使用 ▾] [组件 ▾] 文档                 [文件] [编辑] [视图]
      └ 共享视口(p-1, sideOffset 8)             └ 下拉面板(bg-popover, p-1)
         Link 标题 + 一行说明 / 当前页             Item / Check / Radio / Sub ›
内嵌侧栏: sidebar
┌──────────────┐  分组标签 text-xs muted · 选中 bg-sidebar-accent + medium
│ 分组         │  菜单按钮 h-8 图标 16 · 子菜单 mx-3.5 border-l px-2.5 · h-7
│  ▸ 项目      │  chevron 旋转 / 200ms · 缩起 48 图标栏 + tooltip
└──────────────┘
```

| 部位 | 规格 |
|---|---|
| 顶部导航(`navigation-menu`) | 触发区 h-9(36) px-2.5 rounded-lg text-sm, 悬停 / 按下 / 展开 `bg-muted`(展开 50%, 悬停回全亮), chevron 12 旋转 180°; 共享视口 `popoverPanel`(p-1、sideOffset 8、工作区夹取), 内容切换 350ms 滑入 208 + 淡入; 内容链接行: 标题 14 + 说明 14 muted(说明可空则行高 36), 悬停 `bg-muted`, 当前页 `SetActive` → `bg-muted/50`(悬停回 `bg-muted`), 前置图标 16; 顶级普通链接同触发区样式, 顶级当前项 `SetActive` → `bg-muted/50`(悬停回 `bg-muted`, 菜单触发区可标所属栏目) |
| 菜单栏(`menubar`) | 根 h-9(36) rounded-md `bg-background` + 边框 + p-1 gap-1, 触发区 sm ghost(text-sm); 弹层 `bg-popover` rounded-md 1px 边框 shadow-md、最小宽 192, 子菜单最小宽 128、与父面板重叠 4px; 条目 h-8(32) px-2 text-sm, 悬停 `bg-accent`; 前置图标 16 / 勾选·单选指示器在左(文字从 32 起)、快捷键右对齐 text-xs muted、`MenuDestructive` 红字 + hover 红淡底、禁用 50%; Label text-sm medium、分隔线 1px `bg-border`(沿用现有 menubar 规格, 本批不改几何) |
| 内嵌侧栏(`sidebar`) | 展开 256(16rem) / 图标栏 48(3rem); 分组 p-2、组标签 h-8 px-2 text-xs muted; 菜单按钮 h-8(默认) / h-7(sm) / h-12(lg), 图标 16 + 文字 text-sm(超宽省略), 选中 `SetActive` → `bg-sidebar-accent` + medium; 子菜单 `AddSub`: `mx-3.5` + 1px `border-l sidebar-border` + `px-2.5`, 子项 h-7, 200ms 高度过渡; 折叠态隐藏文字 / 组标签 / 徽章 / 动作 / 子菜单, 悬停弹 `Tooltip`; Rail / 触发钮 / Ctrl+B 开合 |
| 横向溢出折叠(省略号) | 菜单栏: 省略号触发钮 sm ghost 28×28 居中 `Ellipsis` 16, 与触发区同一套悬停 / 展开底色; 省略号面板每个被收起菜单一行(标题 14 + chevron 16), 子菜单递归镜像(共享菜单项状态), 子菜单最小宽 128 / 重叠 4px; 导航菜单: 省略号触发钮 36×36(h-9 方形, 与触发区同高) 居中 `Ellipsis` 16; 溢出面板最小宽 160 + p-1, 行高 36, 当前页 `bg-muted/50` / 悬停 `muted`; 隐藏菜单的共享视口贴省略号下方(sideOffset 8)打开 |
| 条目 / 复用部件 | 弹出菜单条目沿用 `menu_model.go`: `Item` / `Check` / `Radio` / `Label` / `Separator` / `Sub` + `MenuShortcut` / `MenuIcon` / `MenuDisabled` / `MenuDestructive` / `MenuInset` / `MenuGroup` / `MenuOnSelect` / `MenuOnCheck`; `menubar` 与原生 `menu` 共用同一模型 |
| 选中 / 展开状态 | `sidebar` `WithSidebarItemActive` / `SetActive` / `Active`; `navigation-menu` 内容链接与顶级项 `SetActive` / `Active`; `sidebar` `SubOpen` / `SetSubOpen` / `ToggleSub`; `menubar` `OnOpenChange` / `SetDisabled`; `navigation-menu` `Value` / `SetValue` / `OnValueChange` / `Close` |
| 折叠提示 | `WithSidebarItemTooltip` / `SetTooltip`(折叠成图标栏后悬停弹右侧 Tooltip; 对应 antd `title`); 不配则无提示 |
| 装饰 / 焦点 | 分隔线 / 组标签 / 图标等纯装饰元素不进焦点链, 若新增须 `EnableMouseThrough(true)` + `EnableFocus(false)` + `EnableDrawFocus(false)`(见 DESIGN 210); 菜单按钮 / 链接复用原生按钮焦点环与键盘激活 |

### 10.5 现有与建议 API

无需新增组件类型: 现有 `navigation-menu` / `menubar` / `sidebar` / `menu` 的组合即等价写法(批次 A 不改码); 批次 B 给 `NavigationMenuItem` 补上当前项状态方法, 批次 C 给两个横向组件补上可用宽上限与省略号溢出菜单。

```go
// 顶部导航: navigation-menu
NewNavigationMenu(hParent, opts...) / AddMenu(title, build, opts...) / AddLink(title, onClick, opts...)
WithNavigationMenuMaxWidth(px) // 批次 C: 可用宽上限(0 = 自撑)
NavigationMenuContent.Link(title, desc, fn) / LinkIn(hParent, title, desc, fn) / Handle()
NavigationMenuLink.SetIcon(path) / SetActive(active) / Active()
NavigationMenuItem: SetActive(active) / Active() / SetDisabled(v) / Value() / Button() // SetActive / Active 为批次 B 新增
NavigationMenu: Value() / SetValue(value) / IsOpen() / Close() / OnValueChange(fn) / SetMaxWidth(px) / MaxWidth()
WithNavigationMenuValue(v) / WithNavigationMenuWidth(w)

// 顶部菜单栏 / 弹出命令菜单: menubar + menu(共用 menu_model.go)
NewMenubar(hParent, opts...) / AddMenu(text) *MenubarMenu / Close() / IsOpen() / SetDisabled(v) / OnOpenChange(fn)
WithMenubarMaxWidth(px) / SetMaxWidth(px) / MaxWidth() // 批次 C: 可用宽上限(0 = 自撑)
MenubarMenu: Item / Check / Radio / Label / Separator / Sub / RadioGroupValue / SetRadioGroupValue / OnRadioGroupChange
NewMenu() / Item / Check / Radio / Label / Separator / Sub / PopupAtElement / PopupAtElementRect / PopupAtCursor
Menu: Width / Side / Align / Offset / SetDisabled / RadioGroupValue / SetRadioGroupValue / OnRadioGroupChange
      OnOpenChange / OnOpenChangeVeto / OnItemHighlighted

// 内嵌侧栏: sidebar
NewSidebar(x, y, cx, cy, hParent, opts...) // WithSidebarVariant / WithSidebarCollapsible / WithSidebarOpen / WithSidebarRail / WithSidebarOnOpenChange
Sidebar: Header() / Content() / Footer() / Main() / AddGroup(label) / AddSeparator() / AddHeaderItem / AddFooterItem / AddTrigger(hParent) / Toggle() / SetOpen(bool) / Open()
SidebarGroup: AddItem(text, icon, opts...) / AddSkeleton(opts...) / SetLabel / SetAction
SidebarMenuButton: SetActive / Active / SetIcon / SetBadge / SetTooltip / SetAction / SetDisabled / Content() / AddSub()
  → SidebarMenuSub: AddItem(text, icon, opts...)
  → SubOpen() / SetSubOpen(bool) / ToggleSub()
SidebarItemOption: WithSidebarItemActive / Variant / Size / Badge / Tooltip / Disabled / OnClick / Action / ActionOnHover

// 批次 B 已落地(顶部导航当前项状态):
func (i *NavigationMenuItem) SetActive(active bool) *NavigationMenuItem // 顶级普通链接 / 菜单触发区当前页底色(同内容链接 bg-muted/50, 悬停回 bg-muted)
func (i *NavigationMenuItem) Active() bool
```

### 10.6 交互与键盘

- **顶部导航形态选择**: 导航链接 + 带说明面板用 `navigation-menu`: 悬停 50ms 打开 / 离开 50ms 收起, 关闭后 300ms 内切到其它触发区直接打开; 点击触发区开合; 内容链接点击后关闭; `←/→` 移动顶级焦点, `↓` / `Enter` / `Space` 打开并进入内容, 内容里 `↑↓←→` / `Home` / `End` / `Enter` / `ESC`; 命令式菜单栏用 `menubar`: 打开任一菜单后移到其它触发区即切换; 点击开合; `↑↓` / `Home` / `End` / `Enter` / `←→` 切换顶级 / `←` 回父层 / `ESC` / `Tab`; 子菜单悬停或点击 / `→` 展开, 子菜单是非激活面板不抢焦点。
- **内嵌展开 / 收起与手风琴**: `sidebar` 菜单项是原生 Button(Tab 逐项、Enter / Space 激活), 点父项切换子菜单(200ms 高度过渡, `SubOpen` / `SetSubOpen` / `ToggleSub`); 用户切换时先 `ToggleSub` 再调 `WithSidebarItemOnClick`, 在回调里可读 `SubOpen()` 并关其它父项 —— 只展开当前父级的样板:

```go
accordion := func(self *ui.SidebarMenuButton) {
    if self.SubOpen() {
        for _, p := range parents {
            if p != self {
                p.SetSubOpen(false)
            }
        }
    }
}
// 父项: g.AddItem("项目", icons.IconFolder, ui.WithSidebarItemOnClick(func() { accordion(projects) })).AddSub()
```

- **选中**: 状态由调用方持有: `SetActive` / `Active`; 单选在点击回调里清旧项, 多选独立置 true / false, 取消选中同回调; 程序化 `SetActive` 不触发点击回调(与其他组件一致); `navigation-menu` 内容链接与顶级项都支持 `SetActive` / `Active`(菜单触发区由调用方在子项激活时置 active, 不自动向上聚合)。
- **缩起 / 展开**: `WithSidebarCollapsible(SidebarCollapsibleIcon)`; `Toggle` / `SetOpen` / `AddTrigger` / Rail / Ctrl+B(默认开, `WithSidebarNoShortcut` 关); 折叠态菜单项悬停出右侧 `Tooltip`, 子菜单 / 徽章 / 动作隐藏, 父项不弹子菜单。
- **禁用**: `WithSidebarItemDisabled` / `SetDisabled` 整行不响应不进焦点; `menu` / `menubar` `MenuDisabled()` 条目与子菜单触发项禁用(禁用子菜单不可展开, 整菜单 `SetDisabled`); `navigation-menu` `SetDisabled(true)` 会收起已开菜单。
- **横向溢出省略号**: 设了 `MaxWidth` 且内容超宽时, 末尾出现省略号触发区(参与 ←→ 焦点切换与 Tab 链, 未溢出时完全隐藏且移出焦点): 菜单栏点击 / Enter / Space 打开省略号面板(每个被收起菜单一行, 悬停展开子菜单, 子菜单内 ↑↓ / Enter / ← 回来, Esc 关层), 面板与普通菜单共用切换逻辑; 导航菜单点击省略号开面板(↑↓ / Home / End 移动行高亮跳过禁用, Enter 激活, Esc 关层并还焦点, ←→ 关层切相邻顶级项), 面板行悬停由 30ms 轮询光标(非激活弹层元素收不到原生 hover), 点被收起链接直接回调, 点被收起菜单在省略号下方打开共享视口(离开后照常收起)。
- **主题**: 切主题时 `sidebar` / `menubar` / `navigation-menu` / `menu` 都以实时令牌重绘; 懒创建的面板下次重开取新令牌(弹层窗自行 `OnThemeChangeFor` 订阅, 见 DESIGN 8.58)。
- **边界**: `sidebar` 内嵌子菜单一层; 折叠态父项不弹子菜单; 横向溢出折叠需显式 `MaxWidth`(不自动量父级 `Fill` 宽; 省略号图标固定 `Ellipsis`); 导航菜单省略号面板里的隐藏菜单打开的是共享视口(贴省略号下方), 不是嵌套子菜单(菜单栏省略号面板则完整递归镜像子菜单); `sidebar` 无 danger 条目; 无 key / keyPath / 事件对象; 顶级菜单触发区 active 需调用方在子项激活时自行置 true(不自动聚合内容链接状态)。

### 10.7 落地批次

1. **批次 A（既有能力对照，无需改码）** — MN1 / MN2 / MN5 / MN6 / MN8–MN16 / MN19 已由现有 `navigation-menu` / `menubar` / `sidebar` / `menu` 组合覆盖, 不新增组件或 API; 本次只登记对照结论与写法(10.4 / 10.5 / 10.6)。
2. **批次 B（P1，已落地）** — MN7 顶部导航当前项选中态: `navigationmenu.go` 新增 `navItem.active` 与 `NavigationMenuItem.SetActive(bool)` / `Active()`; `paintItem` 的 `open` 分支扩为 `open || active` → `bg-muted/50`, 悬停回 `bg-muted`, `SetActive` 只对元件 `Redraw(false)`; 内容链接沿用已有 `SetActive`; 菜单触发区由调用方在子项激活时置 active(对应 antd 子菜单含选中项时标题高亮); demo 导航5「导航菜单」卡改为横向顶部导航对照示例; 单测 `TestNavigationMenuItemActive`.
3. **批次 C（P2，已落地）** — MN17 水平溢出折叠: `menubar` / `navigation-menu` 新增 `WithMenubarMaxWidth` / `WithNavigationMenuMaxWidth` 与 `SetMaxWidth` / `MaxWidth`; 超宽时末尾顶级项隐藏(`Show(false)` + 从焦点链跳过)并出现末尾省略号触发钮(固定 lucide `Ellipsis` 16); `menubar` 省略号面板按被收起菜单构建子菜单条目并递归镜像源视图(共享 `menuItem`, 勾选 / 单选 / 回调同步); `navigation-menu` 省略号面板列被收起项(链接点击回调并收起, 菜单项在省略号下方打开共享视口), 行高亮走 `watchTick` 光标轮询; 省略号槽参与 `←→` / 焦点切换; demo 导航5 加横向溢出折叠对照卡(限宽 240); 单测 `TestMenubarOverflowStep` / `TestMirrorMenubarViewSharesItems` / `TestNavOverflowMoveHover` / `TestNavItemsSame`.
4. 其余按 10.3 不搬。每批落地后: 更新本表状态 → `已落地`, 完成记录进 [CHANGELOG.md](../CHANGELOG.md); 不写日期。

### 10.8 实现前探针验证

- **批次 A 既有边界复核(验收时对照, 无代码改动)**:
  - `navigation-menu`: 顶级普通链接(空说明 `Link` 行高 36)、菜单触发区悬停 / 点击切换、内容链接 `SetActive` 当前页底色、键盘 `←→ / ↓ / Enter / ESC / Tab`、禁用项收起;
  - `menubar`: 横向悬停切换、子菜单悬停 / 点击 / `→`、`MenuDisabled` 子菜单不可展开、`MenuDestructive`、单选组值、整条 `SetDisabled` / `OnOpenChange`;
  - `sidebar`: 分组 / 子菜单展开收起(200ms) / `SubOpen` / `SetSubOpen` / `ToggleSub` 组合手风琴; 折叠 icon 栏 48 + tooltip + Ctrl+B; `SetActive` 单选 / 多选 / 取消选中; `WithSidebarItemDisabled`;
  - 主题切换后四个组件实时令牌重绘(含懒创建面板重开取新令牌)。
- **批次 B 实测(已落地)**: 单测 `TestNavigationMenuItemActive` 覆盖 nil 安全 / 返回自身 / 置位 / 重复置位 / 取消; 实机(demo 导航5, 150% DPI)验证: 初始「开始使用」带当前页浅底, 点「组件」触发区开层后点内容链接「按钮」, 状态变「组件 / 按钮」且「组件」接管当前页底色、「开始使用」退出; 点「文档」顶级链接后「文档」带当前页底色、「组件」退出; active 与展开态共用 `bg-muted/50`, 过渡仍走 `xui.Hover`(无定时器)。
- **批次 C 实测(已落地)**: 单测 `TestMenubarOverflowStep` / `TestMirrorMenubarViewSharesItems` / `TestNavOverflowMoveHover` / `TestNavItemsSame`; 实机(demo 导航5 第三张卡「横向溢出折叠(省略号)」, 限宽 240, 150% DPI):
  - 菜单栏显示 文件 / 编辑 / 视图 + 省略号; 点省略号弹出 帮助 / 窗口 / 工具; 悬停 帮助 展开 文档 / 关于, 悬停 关于 展开 检查更新; 点击后状态变「菜单栏 / 帮助 / 关于 / 检查更新」且面板全收.
  - 导航菜单显示 首页 / 开始使用 / 文档 + 省略号; 点省略号弹出 组件 / 定价; 点 定价 → 状态「导航 / 定价」并收起; 重开点 组件 → 共享视口贴省略号下方显示 按钮 / 表格, 点 按钮 → 状态「导航 / 组件 / 按钮」.
  - 顶部原「导航菜单」与「菜单栏」两张卡交互不受影响; `go test ./...` / `go vet ./...` / `go build ./...` 全绿; 临时项目逐组件安装 `menubar` / `navigation-menu` / `--all` 均编译通过.

### 10.9 验收要点

- 批次 A: 10.8 复核项全部通过且不回归现有 `menu` / `menubar` / `navigation-menu` / `sidebar` 行为; `go test ./...` / `go vet ./...` 全绿(无组件改动时也应保持全绿)。
- 批次 B(已落地): `NavigationMenuItem.SetActive(bool)` 让顶级普通链接 / 菜单触发区显示当前页底色(`bg-muted/50`, 悬停回 `bg-muted`), 与展开态叠加正常; 内容链接 `SetActive` 不回归; 键盘焦点环与 active 叠加清晰; demo 导航5 对照示例: 初始「开始使用」高亮, 点「组件」→「按钮」后「组件」接管并显示「组件 / 按钮」, 点「文档」后「文档」接管; 暗色主题 / 150% DPI 像素对照正常。
- 批次 C(已落地): 设 `MaxWidth` 后多余顶级项收进末尾省略号触发菜单, 菜单栏省略号里的子菜单与嵌套子菜单可展开并回调, 导航菜单省略号里的被收起链接直接回调、被收起菜单打开共享视口; 交互实测见 10.8; 未做自动量父级 `Fill` 宽与自定义省略号图标(10.3)。
- 边界口径: `mode="vertical"` 竖向弹出、运行时切 `mode`、折叠态悬停弹子菜单、内嵌多级子菜单、`sidebar` danger、组件级 / 子树 `theme`、`forceSubMenuRender`、`dashed`、`popupClassName` / `popupOffset` / `inlineIndent` / `expandIcon` / 延时配置均不做(10.3), 结论与 10.2 一致。
- 回归与分发: 本轮改动 `menubar.go` / `navigationmenu.go`(无新增下发文件, `registry.json` 的 `menubar` / `navigation-menu` 闭包不变)、`menubar_test.go` / `navigationmenu_test.go`(测试不下发)、`demo/nav5page.go`; `go test ./...` / `go vet ./...` / `go build ./...` 全绿; 临时项目逐组件 `add menubar` / `add navigation-menu` / `add --all` + `go build ./ui` 全通过; demo 以标准命令构建并实机点验; 纯装饰元素无原生焦点框(见 DESIGN 210)。

