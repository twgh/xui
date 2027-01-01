> 台账索引: [ANTD-AUDIT.md](../ANTD-AUDIT.md)

## 九、Dropdown

### 9.1 结论

antd Dropdown 的价值在**触发区 + 命令菜单的完整组合语义**: 任意可交互元素作触发区(默认 hover, 可配 click / contextMenu)、多级菜单与分组标题、图标 / 快捷键(`extra`) / 危险 / 禁用 / 分隔、受控开合与 `source`、可选菜单(`selectable` / `multiple`)、`Dropdown.Button` 分裂按钮(主操作 + 菜单, 含 loading / danger / size / type)。视觉不搬(蓝色选中底、箭头、尺寸档、弹出动画)。

本库已有 `menu`(Menu + ContextMenu, `components/menu.go` / `menu_model.go`), **不新增独立 Dropdown 组件**: 条目模型(普通 / 勾选 / 单选 / 标签 / 分隔 / 子菜单 / 快捷键 / 图标 / 禁用 / 破坏性 / inset)、一次性原生菜单 + 窗口级自绘皮肤、`Side / Align / Offset / Width` 定位(12 向 + 翻转夹紧)、`ContextMenu` 右键触发区、`OnOpenChange` / `OnOpenChangeVeto` / `OnItemHighlighted` / `SetDisabled` / `RadioGroupValue` 系列都已具备; 点击触发用 `Button` 样板组合(`WithButtonHasPopup` + `SetExpanded` + `Redraw` + `PopupAtElement`), `Dropdown.Button` 与 loading 用 `ButtonGroup + Button + Menu` 组合。antd 的悬停触发、箭头、受控保持打开(「菜单隐藏方式」)与 `popupRender` 归 9.3 不搬(悬停受原生菜单阻塞限制; 保持打开已由探针确认做不到: 原生菜单选择事件在 `Popup` 返回之后才异步派发, 无法拦截关闭)。结论: **不新增组件类型或菜单选项**, 可搬语义全部由现有 `menu` + `Button` 组合覆盖, 其余按 9.3 不搬。

### 9.2 特性汲取表

| 编号 | 特性 | antd 语义 | 本库处理 | 优先级 | 状态 |
|---|---|---|---|---|---|
| DD1 | 基础下拉 / 触发区样板 | 包住可交互子元素, 点击或移入弹菜单; 子元素需接受 `onMouseEnter` / `onMouseLeave` / `onFocus` / `onClick` | 不新增 Dropdown 包装组件; `NewMenu()` 一次性构造 + `PopupAtElement(hEle)`; 按钮触发样板: `WithButtonHasPopup()`(弹层触发区, 按下不下沉) + 弹出前 `SetExpanded(true)` / `Redraw(true)` 画展开底, 阻塞返回后 `SetExpanded(false)`(demo 导航1 / 基础1 同款) | P0 | 已落地 |
| DD2 | 触发方式: click | `trigger: ['click']`, 点子元素开合 | 触发区点击回调里 `PopupAtElement(hEle)`; `Button` 用 `AddEvent_BnClick`; 同一元素可与右键触发区并存(各自 build 菜单); 不需要 `trigger` 数组选项 | P0 | 已落地 |
| DD3 | 触发方式: contextMenu | `trigger: ['contextMenu']`: 右键触发, 弹层跟随光标位置 | 已有 `NewContextMenu(hEle, build)`: 窗口级右键命中触发区矩形(含子元素), 按光标 `PopupAtCursor`, 每次右键现场重建菜单; 带 `SetEnabled` / `OnOpenChange` / `OnOpenChangeVeto`; 内含自吃右键消息的原生控件区域不触发(已知边界) | P0 | 已落地 |
| DD4 | 触发方式: hover(antd 默认) | 默认 `trigger: ['hover']`, 移入开 / 移出关, `mouseEnterDelay` / `mouseLeaveDelay` | 不做: 原生 `XMenu_Popup` 阻塞, 打开期间主窗口收不到鼠标移动, 无法做移出关闭与跨触发区切换(与 Menubar 改自绘弹层同一根因); 本库下拉菜单统一点击 / 右键触发(与 base-nova 一致); 悬停切换用 `menubar` / `navigation-menu`, 悬停展示非命令内容用 `hover-card` | P1 | 不做 |
| DD5 | 弹出位置 + 自动避让 | `placement` 6 个(文档) / 12 个(源码含 left / right 系列), 默认 `bottomLeft`; `autoAdjustOverflow` 默认开 | 已有 `Side(Bottom/Top/Left/Right)` + `Align(Start/Center/End)` + `Offset(side, align)` 覆盖 12 向, 默认 bottom + start + 4; 下方 / 右侧放不下翻到对侧, 再夹进弹窗所在显示器工作区(等价 autoAdjustOverflow); 右键按光标位置 | P0 | 已落地 |
| DD6 | 箭头 | `arrow` / `arrow: { pointAtCenter }` 可选箭头 | 不做: shadcn 菜单弹层无箭头, 且本库弹层是 `Window_Transparent_Shadow` 阴影异型窗, 叠箭头会破坏圆角与投影; 视觉不搬 | P2 | 不做 |
| DD7 | 条目内容 / 分组 / 多级 | `items`: `label` / `icon` / `extra`(右侧附加节点) / `danger` / `disabled` / `type: 'divider'` / `type: 'group'` 分组标题 / `children` 子菜单 / 禁用子菜单 | 已有 `Item` / `MenuIcon` / `MenuShortcut`(右对齐小字, 对应 `extra` 文本) / `MenuDestructive` / `MenuDisabled` / `Separator` / `Label`(分组标题) / `Sub`(可嵌套、可禁用、子菜单 min-w-96); 任意 ReactNode 的 label / extra / icon 不搬, 图标统一 lucide path | P0 | 已落地 |
| DD8 | 条目点击回调 / key | `menu.onClick({ item, key, keyPath, domEvent })`; `onSelect` / `onDeselect` | 已有 `MenuOnSelect(func())` / `MenuOnCheck(func(bool))` 闭包绑定条目(等价按 key 分发) + `RadioGroupValue` / `SetRadioGroupValue` / `OnRadioGroupChange`(条目文本即组值); React 事件对象 / keyPath 不搬 | P0 | 已落地 |
| DD9 | 可选菜单 selectable / multiple 选中 | `selectable` 开启选中态, `multiple` 多选, `selectedKeys` / `defaultSelectedKeys`; 源码对 `selectable && multiple` 点击条目**不关闭** | 选中语义由现有 `Check`(多选) / `Radio`(单选, `MenuGroup(n)` 互斥) 条目承担, 视觉沿用 shadcn CheckboxItem / RadioItem(右侧 Check, 不搬 antd 选中底色); 菜单一次性, 状态由调用方持有并在每次弹出传入; `multiple + selectable` 点击不关闭归 DD12 未做 | P1 | 已落地 |
| DD10 | 整菜单 / 触发区禁用 | `disabled` 禁用菜单(不响应触发与条目) | 已有 `Menu.SetDisabled(true)`(全部条目按禁用态构建); 右键触发区 `ContextMenu.SetEnabled(false)`, 按钮触发区 `Button.Enable(false)`; antd 的 disabled 同时禁触发, 本库需调用方两边都禁(等价组合) | P1 | 已落地 |
| DD11 | 开合通知 / 打开否决 / 条目高亮 | `open` / `onOpenChange`; 受控 open 演示「点击部分条目不关闭」 | 已有 `Menu.OnOpenChange(func(bool))`(true 弹出前 / false 关闭后, 阻塞式只覆盖本次弹出) + `OnOpenChangeVeto(func(bool) bool)`(只可否决打开, 在 build 前拦截) + `OnItemHighlighted(func(string))`(鼠标 / 键盘热条目, 离开补空串); `ContextMenu` 同口径; 无受控 open / 无 `source` | P1 | 已落地 |
| DD12 | 受控保持打开 / 菜单隐藏方式 | 「菜单隐藏方式」demo: 受控 `open` + 忽略 `source: 'menu'` 的关闭, 点指定条目才关; `onOpenChange` 带 `source: 'trigger' \| 'menu'` | 不做(探针已确认): 原生菜单先触发 `XWM_MENU_EXIT` 并让 `XMenu_Popup` 返回, 之后才异步派发 `XWM_MENU_SELECT`; `*pbHandled=true` / 返回 1 / -1 都发生在关闭之后, 拦不住关闭, 也没有 keep-open API; 无受控 open / 无 `source`; 需要常驻可交互命令面板用 `popover` 自建内容 | P2 | 不做 |
| DD13 | 键盘与焦点 / autoFocus | 触发区接受 `onFocus`; 菜单内方向键 / Enter / Esc; `autoFocus` 打开后聚焦弹层(默认 false) | 原生菜单弹出即接管键盘(方向键 / Enter / Esc / 子菜单左右键 / 边缘翻转全部原生); 触发区复用 `Button` 焦点环与原生 Enter / Space 激活(BnClick), 或 `WithAvatarInteractive` 等可交互元素; `↓` 开层未内建(需要时自行加 KeyDown, 口径同 TimePicker 触发区); `autoFocus` 无需开关 | P1 | 已落地 |
| DD14 | Dropdown.Button 分裂按钮 | 左主按钮 + 右菜单触发; `loading` / `danger` / `icon` / `size` / `type` / `onClick`; `buttonsRender` 自定义左右按钮 | 组合承担: `ButtonGroup`(相邻边收直角并边) + 左 `Button`(主操作) + 右图标 `Button`(MoreHorizontal / ChevronDown, `BnClick` 弹 `Menu`) + `Menu`; loading / danger / size / variant / icon 全走现有 Button 选项; 不新增专用组件, `buttonsRender` React 插槽不搬 | P1 | 已落地 |
| DD15 | 关闭即销毁 | `destroyOnHidden` 关闭后销毁(默认 false 保留 DOM) | 原生菜单 `SetAutoDestroy(true)` + 一次性 `Menu` 对象, 关闭即销毁, 无开关; 状态由调用方持有并在下次弹出重建 | P1 | 已落地 |
| DD16 | 自定义弹层 / DOM 扩展 | `popupRender(menus)` 扩展任意内容(官方提示不需要 Menu 时直接用 Popover); `getPopupContainer` / `overlayClassName` / `overlayStyle` | 不做: 菜单弹层只承载条目模型, 任意自定义内容用现有 `popover`; portal 容器 / class / style 是 DOM 概念不搬; 宽度用 `Width(w)` 或默认 `max(触发区宽, 128)`, 长文本硬裁剪同 shadcn(不搬 `width: max-content` 方案) | P2 | 不做 |
| DD17 | 加载中状态 | Demo 用 `Button loading` + 下拉按钮组合; `Dropdown.Button` 有 `loading` | 组合承担: `Button` 已有 `WithButtonLoading` / `SetLoading` / 加载图标选项, 与 `ButtonGroup` + 右触发钮并用即可; 不新增 Dropdown loading 属性 | P2 | 已落地 |

### 9.3 不搬

- **antd 视觉与 token**: `#1677ff` 选中底 / 高亮、`paddingBlock: 5`、`zIndexPopup: 1050`、`40 / 32 / 24` 尺寸档、圆形选中指示 —— 全换成现有 `menu.go` 的 shadcn 皮肤(p-1 = 4、h-7 条目、accent 高亮、右侧 Check)与主题令牌; 弹出 fade / zoom 动画不做(原生菜单弹窗能力边界, 见 DESIGN 64/99)。
- **箭头 `arrow` / `pointAtCenter`**: 视觉装饰; shadcn 菜单无箭头, 且弹层是 `Window_Transparent_Shadow` 阴影异型窗, 叠箭头会破坏圆角与投影。
- **悬停触发(`trigger: ['hover']` 是 antd 默认值)与 `mouseEnterDelay` / `mouseLeaveDelay`**: 原生 `XMenu_Popup` 阻塞, 打开期间主窗口收不到鼠标移动, 无法做移出关闭 / 跨触发区切换(与 Menubar 改用自绘弹层同一根因); 本库下拉菜单统一点击 / 右键触发(与 base-nova 一致); 需要悬停切换用 `menubar` / `navigation-menu`, 悬停展示非命令内容用 `hover-card`。
- **受控 `open` / 「菜单隐藏方式」/ `onOpenChange` 的 `source`**: 原生菜单点条目即关、无拦截 / keep-open API, 阻塞期间也无法程序化关闭; 探针实测选择事件在菜单退出且 `Popup` 返回之后才异步派发(见 9.8), 回调里设 `pbHandled` 或返回 1 / -1 都发生在关闭之后, 拦不住关闭; 「点部分条目不关闭」与 `selectable && multiple` 点击不关层都依赖受控 open, 这两项不做; 需要常驻命令面板用 `popover` 自建内容。
- **`popupRender` 任意内容**: 菜单弹层只承载条目模型(原生菜单 + 窗口级皮肤); 菜单外扩展任意控件用现有 `popover`(官方文档同样提示不需要 Menu 内容时直接用 Popover)。
- **`getPopupContainer` / `overlayClassName` / `overlayStyle` / `classNames` / `styles`**: DOM / portal / React 样式钩子概念; 定位用 `Side` / `Align` / `Offset`, 宽度用 `Width` / 默认 `max(触发区宽, 128)`, 外观由主题令牌统一。
- **`label` / `extra` / `icon` / `buttonsRender` 的任意 ReactNode**: 本库是字符串 + lucide path 图标 + 闭包回调模型; 复杂行用 `Label` / 独立布局组合, 分裂按钮用 `ButtonGroup` 组合, 不设渲染插槽。
- **`key` / `keyPath` / `domEvent` 与 `onSelect` / `onDeselect`**: Go 条目用闭包绑定动作(`MenuOnSelect` / `MenuOnCheck`), 单选组以条目文本为组值(`RadioGroupValue` / `OnRadioGroupChange`), 不需要 React 事件对象与路径数组。
- **antd 式「仅高亮选中底」**: 可选态统一由 `Check` / `Radio` 条目的右侧 Check 指示(shadcn CheckboxItem / RadioItem 口径), 不再叠一套高亮选中样式。
- **`width: max-content` FAQ 方案**: shadcn 口径是触发区宽 + `min-w-32`, 超长文本硬裁剪; 保持现有, 不按内容撑宽溢出。
- **`autoFocus`**: 原生菜单弹出即接管键盘, 不存在 antd 默认 false 的「不要自动聚焦」需求, 不设开关。
- **RTL / 移动端 hover 限制 / `destroyPopupOnHide` 旧名**: DOM / 平台概念与 antd 兼容别名; 关闭即销毁已是原生菜单默认行为。

### 9.4 shadcn 映射

```
[按钮 ▾]  ← Button(WithButtonHasPopup + WithButtonTrailingIcon(ChevronDown)), 弹出时 SetExpanded(true)
   │ sideOffset 4
   ▼
┌──────────────────────────────┐  ← 原生 Menu + Window_Transparent_Shadow 皮肤
│ 复制                  Ctrl+C │     bg-popover / rounded-lg / p-1 / ring-foreground/10 / shadow-md
│ 粘贴                         │     条目 h-7 rounded-md px-1.5; hover/focus bg-accent + accent-foreground
│ ──────────────────────────── │     分隔栏 1px bg-border
│ 外观                         │     Label: text-xs muted
│ ✓ 显示行号                   │     Check / Radio: 右侧 Check 16
│ 浅色主题                   ✓ │
│ 更多操作                   › │     Sub: 右侧 ChevronRight, 子菜单 min-w-96 / shadow-lg
│ 删除项目                     │     Destructive: 红字, hover bg-destructive/10(dark /20)
│ 灰掉的选项(50%)              │     Disabled: opacity-50 不响应
└──────────────────────────────┘
```

参考 `dropdown-menu.tsx`(base-nova); 本轮无代码改动, 下表全部是现有 `menu.go` / `button.go` / `buttongroup.go` 已落地规格。

| 部位 | 规格 |
|---|---|
| 触发区 | 复用 `Button`(h-8 / sm h-7、outline / ghost 按场景): 弹层触发区加 `WithButtonHasPopup()`(按下不下沉), 弹出期间 `SetExpanded(true)`(outline / ghost 换 `bg-muted` 展开底, secondary 保持原底), 阻塞式弹层前先 `Redraw(true)`, 返回后 `SetExpanded(false)`; 常用尾随图标 `ChevronDown`(下拉) / `MoreHorizontal`(更多); 任意可交互元素也可作触发区(如 `WithAvatarInteractive` 的头像), 在点击回调里 `PopupAtElement(hEle)`; 右键触发区用 `NewContextMenu`。 |
| 弹层 | 复用 `menu.go` 窗口级皮肤: `bg-popover`、`rounded-lg`、`p-1`(原生 BorderSize 4)、`ring-1 ring-foreground/10`、`shadow-md`(阴影窗); 无箭头、无进出场动画(原生菜单即时全内容出现, 见 DESIGN 64/99); 宽默认 `max(触发区宽, 128)` 或 `Width(w)`; 子菜单 `min-w-96`、`shadow-lg`; 右键菜单内容自适应 + 128 下限。 |
| 条目 | `h-7`(28)、`rounded-md`、`px-1.5`、`text-sm`、`text-popover-foreground`; hover / focus `bg-accent` + `text-accent-foreground`; 禁用 `opacity-50` 不响应; 破坏性 `text-destructive` + hover `bg-destructive/10`(dark `/20`); 前置图标 16px 贴左(left-1.5)、文字从 28 起; `MenuInset` 文字左缘 28; 右侧 Check / 子菜单箭头 16px 贴右(right-2), Check / Radio / Sub 恒留 24 位防跳宽。 |
| 分组 / 分隔 | `Label`: text-xs muted, 不可点不可聚焦; `Separator`: 1px `bg-border` 全宽(过 p-1 边距); antd 的 group 容器语义由 `Label` + 后续条目承担, 不另设分组元素。 |
| 快捷键 / extra | `MenuShortcut`: 右对齐 text-xs muted, hover 跟随 accent-foreground; 对应 antd `extra` 文本(非任意节点)。 |
| 定位 | `Side(Bottom/Top/Left/Right)` + `Align(Start/Center/End)` + `Offset(side, align)`; 默认 bottom + start + 4; 放不下翻对侧再夹进工作区; 右键按光标 `PopupAtCursor`。 |
| 状态 | 整菜单禁用 `SetDisabled(true)`(全条目禁用态); 触发区禁用 `Button.Enable(false)` / `ContextMenu.SetEnabled(false)`; 开合 `OnOpenChange` / `OnOpenChangeVeto`; 热条目 `OnItemHighlighted`; 单选组 `RadioGroupValue` / `SetRadioGroupValue` / `OnRadioGroupChange`。 |
| 装饰 / 焦点 | 分隔栏 / Label 为原生禁用项不可聚焦; 若另加纯装饰元素须 `EnableMouseThrough(true)` + `EnableFocus(false)` + `EnableDrawFocus(false)`(见 DESIGN 210)。 |

### 9.5 建议 API

无需新增组件类型或菜单选项: 现有 `menu` + `button` / `button-group` 的组合即等价写法; 批次 B 若探针证明可以拦截关闭, 再单列保留打开选项, 不提前加 API。

```go
// 现有 API 已覆盖 antd Dropdown 的可搬语义(全部保持不变):
// 条目: Item / Check / Radio / Label / Separator / Sub
// 条目选项: MenuShortcut / MenuIcon / MenuDisabled / MenuDestructive / MenuGroup / MenuInset / MenuOnSelect / MenuOnCheck
// 定位: Width / Side(MenuSideBottom|Top|Left|Right) / Align(MenuAlignStart|Center|End) / Offset(side, align)
// 弹出: PopupAtElement(hEle) / PopupAtElementRect(hEle, r) / PopupAtCursor(hWindow)
// 状态: SetDisabled / Disabled / OnOpenChange / OnOpenChangeVeto / OnItemHighlighted
// 单选组值: RadioGroupValue / SetRadioGroupValue / OnRadioGroupChange
// 右键触发区: NewContextMenu(hEle, build) / SetEnabled / OnOpenChange / OnOpenChangeVeto

// 典型组合(点击触发, 对应 trigger: ['click']):
menuBtn := ui.NewButton(0, 0, 0, 0, "打开菜单", parent,
    ui.WithVariant(ui.ButtonOutline), ui.WithButtonHasPopup(),
    ui.WithButtonTrailingIcon(icons.IconChevronDown))
menuBtn.AddEvent_BnClick(func(hEle int, _ *bool) int {
    menuBtn.SetExpanded(true)
    menuBtn.Redraw(true) // 原生菜单阻塞, 先画出展开底色
    m := ui.NewMenu()
    m.Width(176) // 可选; 默认 max(触发区宽, 128)
    m.Item("复制", ui.MenuShortcut("Ctrl+C"), ui.MenuIcon(icons.IconArrowLeft), ui.MenuOnSelect(func() { ... }))
    m.Separator()
    m.Label("外观")
    m.Check("显示行号", checked, ui.MenuOnCheck(func(on bool) { checked = on }))
    m.Radio("浅色", theme == 1, ui.MenuGroup(1), ui.MenuOnCheck(func(on bool) { ... }))
    m.Sub("更多操作", func(s *ui.Menu) { s.Item("刷新", ui.MenuShortcut("F5")) })
    m.Item("删除项目", ui.MenuDestructive())
    m.PopupAtElement(hEle)
    menuBtn.SetExpanded(false)
    return 0
})

// 右键触发(对应 trigger: ['contextMenu']):
ui.NewContextMenu(area.Handle, func(m *ui.Menu) {
    m.Item("复制", ui.MenuIcon(icons.IconArrowLeft))
}).OnOpenChange(func(open bool) { ... })

// 分裂按钮(Dropdown.Button): ButtonGroup + 左主 Button + 右图标 Button(BnClick 弹上面同款 Menu)
// 可选菜单(selectable): Check(多选) / Radio + MenuGroup + OnRadioGroupChange(单选), 状态由调用方持有
```

### 9.6 交互与键盘

- **打开**: 点击触发 = `Button` 的 `BnClick` 里 `PopupAtElement(hEle)`(按钮先 `SetExpanded(true)` + `Redraw(true)` 画展开底, 阻塞返回后 `SetExpanded(false)`; `WithButtonHasPopup()` 让按钮是弹层触发区、按下不下沉); 任意元素触发在其点击回调里调 `PopupAtElement` / `PopupAtElementRect`; 右键触发 = `NewContextMenu`(窗口级右键命中整个触发区矩形含子元素, 按光标 `PopupAtCursor`, 每次右键重建)。同一触发区可同时绑左键菜单与右键触发区(两套 `Menu` 各自 build)。`OnOpenChange(true)` 在弹出前触发; `OnOpenChangeVeto` 返回 false 在 build 前取消, 不留游离菜单, 也不触发开合回调。
- **关闭**: 原生菜单负责: 点条目 / 点外部 / Esc 即关; `PopupAtElement` 阻塞到关闭后返回, 随后 `OnOpenChange(false)`; 条目选择回调(`MenuOnSelect` / `MenuOnCheck` / `OnRadioGroupChange`) 在 `Popup` 返回**之后**才异步派发(先退出 / `OnOpenChange(false)`, 再收到 `XWM_MENU_SELECT`; 见 9.8 实测), 别在弹出同一栈帧里关闭宿主窗口或销毁菜单依赖的状态; 菜单是一次性对象, 每次弹出重新构建并传入调用方持有的状态(勾选 / 单选组); 关闭不可拦截、无受控 open。
- **键盘**: 原生菜单弹出即接管键盘(方向键移动、Enter 选中、Esc 关闭、子菜单左右进入 / 退出、边缘翻转全部原生); 触发区复用 `Button` 的焦点环与原生 Enter / Space 激活(`BnClick`); `↓` 开层未内建(antd 文档也未要求子元素处理 keydown, 需要时按 TimePicker 触发区口径自行加 `AddEvent_KeyDown`); `OnItemHighlighted(text)` 同时覆盖鼠标悬停与键盘导航, 离开全部条目补发空串。
- **勾选 / 单选**: `Check` 点击翻转(`MenuOnCheck(bool)`), 多项互不干扰(对应 `multiple`); `Radio` + `MenuGroup(n)` 同组互斥并回调 `OnRadioGroupChange(group, value)`(value = 条目文本, 与 `SetRadioGroupValue` / `RadioGroupValue` 同口径); 点选后原生菜单关闭, 状态由调用方持有并在下次弹出传入(等价 antd 受控 `selectedKeys`)。
- **禁用**: `Menu.SetDisabled(true)` 把全部条目建为禁用态(灰显、不高亮、不响应), 调用方同时 `Button.Enable(false)` 或 `ContextMenu.SetEnabled(false)` 阻止展开(antd 的 `disabled` 是菜单与触发一起禁用); 单项 / 子菜单用 `MenuDisabled()`; 禁用条目 / Label / 分隔栏不触发 `OnItemHighlighted`。
- **定位与宽度**: `Side` 4 向 × `Align` 3 档 = 12 个 placement(antd 文档列 6 个, 源码还支持 left / right 系列); 默认 bottom + start + `sideOffset 4`; 下方 / 右侧放不下翻到对侧, 再夹进弹窗所在显示器工作区; `Width(w)` 显式覆盖, 否则 `max(触发区宽, 128)`; 右键无触发区 = 内容自适应 + 128 下限; 子菜单内容自适应 + `min-w-96`、阴影 `shadow-lg`、悬停展开延迟原生约 330ms。
- **Dropdown.Button 组合**: `ButtonGroup`(相邻边收角并边) + 左 `Button`(主操作, variant / size / loading / icon / `AddEvent_BnClick` 口径) + 右图标 `Button`(`WithIcon(icons.IconMoreHorizontal)` 或 `IconChevronDown`, `BnClick` 弹同一份 `Menu`); loading 用 `WithButtonLoading()` / `SetLoading`(纯视觉, 是否禁用交互由调用方决定, 同 antd demo 的 `Button loading` + 下拉钮组合); 单按钮形态用带尾随 ChevronDown 的 `Button` 直接作触发区。
- **上下文边界**: 右键触发区里放了自吃右键消息的原生控件(如 Edit / List)时, 那块区域不会弹菜单(已记录); 原生菜单阻塞, 在 `BnClick` 内 `PopupAtElement` 之后的代码要等菜单关闭才继续, 不要在弹出后碰已销毁的句柄。

### 9.7 落地批次

1. **批次 A（既有能力对照, 无需改码）** — DD1–DD3 / DD5 / DD7–DD11 / DD13–DD15 / DD17 已由现有 `menu` + `Button` / `ButtonGroup` 覆盖, 不新增组件或 API; 本次只登记对照结论。
2. **批次 B（P2, 已探针验证 → 不做）** — 9.8 探针确认原生菜单选择事件在 `XWM_MENU_EXIT` 与 `XMenu_Popup` 返回之后才异步派发, `pbHandled` / 返回 1 / -1 都拦不住关闭, 也没有 keep-open 标志; 受控保持打开 / `selectable && multiple` 点击不关层 / `source` 记为 9.3 能力边界, 常驻面板用 `popover`; 不新增 API。
3. **批次 C（demo 对照示例, 已落地）** — demo 导航1 新增「下拉菜单 · 对照示例」卡: 12 向定位按钮(`Side × Align`)、分裂按钮(`ButtonGroup` + 主按钮 + 图标触发钮 + primary loading 态)、可选菜单(Check / Radio / 禁用子菜单)与「最近菜单操作」状态 Label; `showDemoMenu` 补禁用的子菜单条目; 不改组件行为。
4. 其余按 9.3 不搬。每批落地后: 更新本表状态 → `已落地`, 完成记录进 [CHANGELOG.md](../CHANGELOG.md); 不写日期。

### 9.8 实现前探针验证

- **受控保持打开（批次 B · 实测结论: 做不到 → 不做）**: 探针用真实按钮点击弹出菜单、真实鼠标点条目, 在 `AddEvent_Menu_Select` 里分别试了 `*pbHandled = true` / `return 1` / `*pbHandled = true + return 1` / `return -1` 与不做任何事, 宿主窗口消息与回调顺序恒为 `XWM_MENU_EXIT(0x700e) → XMenu_Popup 返回 → host 收到 0x700d(XWM_MENU_SELECT) → 条目回调`; 即回调执行时菜单已关闭销毁, 任何写法都拦不住关闭, 也没有 keep-open 标志; 另在 `Popup` 返回后立刻 `CloseWindow()` 会把选择回调整个丢掉(异步 post 的消息随窗口销毁而丢失), 业务代码不要在弹出同一栈帧里关宿主窗口。结论: DD12 不做, 常驻面板用 `popover`; 该行为记入 DESIGN-PITFALLS 第八节 239。
- **既有边界复核（验收时对照, 无代码改动）**:
  - `Side × Align` 12 向 + `Offset` 在主屏 / 副屏 / 150% DPI 下的翻转与夹紧; `Width` 默认 `max(触发区宽, 128)`、超长文本裁剪、子菜单 `min-w-96`;
  - `MenuDisabled()` 的子菜单不可展开、`Label` / `Separator` 不高亮不聚焦; `SetDisabled(true)` 整菜单灰显不响应;
  - `ContextMenu` 命中含子元素、坐标随光标、`SetEnabled(false)` 不弹、内含自吃右键的原生控件不触发;
  - `OnOpenChangeVeto(false)` 不创建原生菜单(无游离菜单), `OnOpenChange(true / false)` 各一次; 点条目 / Esc / 点外部关闭后 `OnItemHighlighted("")` 补齐;
  - 点击触发样板: `WithButtonHasPopup` 按下不下沉, `SetExpanded(true) + Redraw(true)` 在阻塞前可见展开底, 返回后恢复; 同一按钮同时绑左键菜单与右键触发区;
  - 主题: 自绘皮肤每次弹出实时取令牌, 暗色 / 切主题后重开为新配色。

### 9.9 验收要点

- 既有能力不回归: 条目 / 图标 / 快捷键 / 分组标签 / 分隔 / 勾选 / 单选组 / 多级子菜单 / 破坏性 / 禁用 / inset 的绘制与 hover 过渡; 12 向定位翻转夹紧、默认宽度与显式宽度、子菜单与右键菜单宽度; `ContextMenu` 命中 / `SetEnabled` / 开合回调; `SetDisabled` / `OnOpenChange` / `OnOpenChangeVeto` / `OnItemHighlighted` / `RadioGroupValue` 系列。
- 点击触发样板: `Button` + `WithButtonHasPopup` + `SetExpanded` + `Redraw` + `PopupAtElement` + 返回后恢复展开态; 右键触发区与左键菜单共存不冲突。
- 分裂按钮: `ButtonGroup` + 主 `Button` + 右图标 `Button` + `Menu`; loading 主按钮显示加载态且交互禁用由调用方决定; danger / size / variant / icon 与 Button 同口径; 单按钮 `ChevronDown` 尾随图标形态可用。
- 可选菜单: `Check` 多选独立翻转、`Radio` 同组互斥、`OnRadioGroupChange` 值变化时一次; 下次弹出按调用方状态回填; 点选关闭后 `OnOpenChange(false)` 正常。
- 禁用: `SetDisabled(true)` 全部条目灰显不可点, 配合触发区禁用(`Button.Enable(false)` / `ContextMenu.SetEnabled(false)`) 后完全不可开; 解除后恢复。
- 边界: 悬停触发不支持(用 menubar / navigation-menu / hover-card)、无箭头、无 `popupRender`、受控保持打开不做(已探针确认: 选择事件在关闭后异步派发, 拦不住关闭); 结论与 9.3 / 9.7 一致。
- demo 对照示例: 导航1 新卡 12 个定位按钮两行排布不溢出, 点 `bottomLeft` 在按钮下左弹出, 点「菜单项 A」后状态 Label 更新为「最近菜单操作: 定位 bottomLeft / A」; 分裂按钮 normal + primary loading 并排, 图标触发钮可开菜单; 可选菜单点选后重开状态保留, 禁用子菜单不可展开。
- 回归与分发: 无组件文件改动时 `go test ./...` / `go vet ./...` 全绿; 改 demo 时 `go build -ldflags="-s -w -H windowsgui" -trimpath -o demo/demo.exe ./demo` 并实机点验; `registry.json` 的 `menu` 闭包无新增文件(若后续加文件再补登); 纯装饰不加原生焦点, 150% DPI 像素对照与暗色主题正常。

