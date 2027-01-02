> 台账索引: [ANTD-AUDIT.md](../ANTD-AUDIT.md)

## 二十四、Popover

### 24.1 结论

antd Popover 值得汲取的是**气泡卡片的触发 / 内容 / 生命周期语义**: `title + content` 卡片内容、12 向 `placement` 与贴边翻转、`trigger` 多选(`hover` / `focus` / `click` / `contextMenu`)与 `mouseEnterDelay / mouseLeaveDelay`、受控 `open / onOpenChange`、`defaultOpen`、`destroyOnHidden`; 与 Tooltip 的区别是卡片内容可交互。本库已有 `popover`(`Popover` + `PopoverHeader / Title / Description`, `popover.go` + `popup.go`), 面板外观、几何、点击触发、受控开合、默认打开、12 向定位与外部点击 / ESC 关闭都已具备; 本次不新增组件, 就地补齐触发方式与悬停延时、悬停 / 焦点 / 右键触发与关闭即销毁。视觉不搬 antd 的箭头、自定义底色与尺寸档; 样式钩子、Semantic DOM 与 React 受控写法不搬。

### 24.2 特性汲取表

| 编号 | 特性 | antd 语义 | 本库处理 | 优先级 | 状态 |
|---|---|---|---|---|---|
| POP1 | 基础用法 `title` / `content` | `title` 标题(下部有分隔线) + `content` 卡片内容, 默认宽度由内容撑开 | 已落地: `WithPopoverContent(func(content int))` 构建内容区, `PopoverHeader` + `PopoverTitle` / `PopoverDescription` 承担标题与说明(头部间距 4, 标题 font-medium, 说明 muted); 默认宽 288(w-72)、内边距 16, 可 `WithPopoverWidth / Height / Padding` 覆盖; 无独立字符串 `title` 选项, 标题与内容都走同一构建回调 | P0 | 已落地 |
| POP2 | 12 向 `placement` + 贴边偏移 | `top` / `topLeft` / `topRight` / `bottom` / `bottomLeft` / `bottomRight` / `left` / `leftTop` / `leftBottom` / `right` / `rightTop` / `rightBottom`; 空间不足翻到对侧, 贴边时自动位移并调整箭头; `autoAdjustOverflow` 默认开 | 已落地: 已有 `Side`(Bottom/Top/Left/Right)× `Align`(Start/Center/End) 正好覆盖 12 向, 默认 `Bottom + Center`(shadcn popover, 不改成 antd 的 `top`); 放不下自动翻到对侧, 再夹进显示器工作区(自动翻转/夹紧常开, 不设 `autoAdjustOverflow` 开关); `WithPopoverGap` 主轴间距(默认 4)、`WithPopoverAlignOffset` 交叉轴带符号偏移(正数向右 / 向下); 无箭头, 贴边偏移表现为卡片被夹回工作区(见 24.3) | P0 | 已落地 |
| POP3 | `trigger` 多选 | `hover \| focus \| click \| contextMenu`, 可传数组组合; antd 默认 `hover` | 已落地: `WithPopoverTrigger(triggers ...PopoverTrigger)` 支持 `PopoverTriggerClick`(默认, shadcn 口径) / `PopoverTriggerHover` / `PopoverTriggerFocus` / `PopoverTriggerContextMenu`, 去重保序, 空列表回落 Click; 可多选组合(如 Hover + Click、Hover + Focus); 默认仍为 Click, 不改成 antd 的 Hover 默认 | P0 | 已落地 |
| POP4 | 悬停触发 + 延时 | `mouseEnterDelay`(6.1+ 默认 0.1s) / `mouseLeaveDelay`(默认 0.1s); 指针移入弹层内容保持打开, 移出关闭 | 已落地: `PopoverTriggerHover` 在宿主窗口级 `MouseMove` 命中触发区矩形后延迟 `WithPopoverMouseEnterDelay`(默认 100ms)打开, 以**不激活方式**显示且不做初始聚焦(不抢焦点); 指针移进卡片保持打开(卡片窗口 `MouseMove` 取消关闭计时, 弹层窗口 `MouseLeave` 重新调度); 离开后按 `WithPopoverMouseLeaveDelay`(默认 100ms)确认, 指针仍在触发区/卡片上时每 120ms 续期一次, 真正移出才关闭; 窗口级命中测试保证 ScrollArea / 嵌套布局里的触发区也能悬停 | P0 | 已落地 |
| POP5 | 焦点触发 | `trigger="focus"`: 获得焦点显示, 失焦隐藏 | 已落地: `PopoverTriggerFocus` 在触发区 `SetFocus` 时打开(不激活弹层、不改初始焦点), 失焦后延迟 120ms 确认: 焦点仍在触发区子树或已进入卡片(弹层窗口成为前台)则保持, 焦点离开或前台不再是宿主 / 弹层(切到其它应用、点宿主其它控件)则关闭; 宿主窗口 `KillFocus` 时立即检查并收起(不等 120ms, 延后一帧确认前台不是弹层窗口才关), 同时记 `skipRestoreFocus` —— 切回窗口时 xcgui 恢复焦点再派发的 `SetFocus` 不重开弹层, 用户按 Tab 或点击宿主 / 触发区才清标记; 纯 Focus 触发下点击触发区本身不收起面板(点空白关闭后焦点仍留在按钮上时, 再点触发区经 `LButtonDown` 延迟确认旧面板已收尾后补开); 同时配置 Click 时鼠标点击产生的焦点交给点击开合(避免按下时先 Focus 打开、再到 BnClick 被当成第二次点击关掉), 键盘 Tab 仍按 Focus 打开 | P1 | 已落地 |
| POP6 | 右键触发 | `trigger="contextMenu"`: 在触发区右键弹出 | 已落地: `PopoverTriggerContextMenu` 在宿主窗口 `RButtonUp` 里用 `XEle_GetWndClientRect` 做触发区矩形命中(含子元素), 命中后打开并置 `pbHandled`; 右键别处收起已打开的卡片; 多个触发区重叠时由事件分发顺序决定; 内含自吃右键的原生控件区域不触发(同 `ContextMenu`) | P1 | 已落地 |
| POP7 | 受控 `open` / `defaultOpen` / `onOpenChange` / 从浮层内关闭 | `open` 受控显隐、`defaultOpen` 默认展开、`onOpenChange(open)`; demo 用受控 open 在点击卡片内按钮时关闭 | 已落地: `WithPopoverControlled(true)` 让所有触发方式只把意图经 `OnOpenChange` 发出去, 由调用方 `SetOpen` 决定状态; `Open / Close / SetOpen / IsOpen`; `WithPopoverDefaultOpen()` 构造后立即展开; 内容里的按钮可直接调用 `Close / SetOpen(false)` 从浮层内关闭(受控模式同样适用) | P0 | 已落地 |
| POP8 | 关闭即销毁 `destroyOnHidden` / `destroyTooltipOnHide` | 关闭后销毁卡片内容, 下次打开重新挂载 | 已落地: `WithPopoverDestroyOnHide()`; 关闭(点外部 / ESC / 主动 Close)后立即摘掉面板与内容引用, 旧弹层窗口下一轮消息销毁, 下次打开重新执行 `WithPopoverContent` 构建回调(内容状态重置); 默认不销毁, 面板懒建一次后复用, 内容变化用 `Refresh` | P1 | 已落地 |
| POP9 | 箭头 `arrow` / `arrow: { pointAtCenter }` | 卡片带指向触发区的三角箭头, 可隐藏或指向中心 | 不做: 视觉不搬; shadcn popover 无箭头, 且面板是 `Window_Transparent_Shadow` 阴影异型窗, 叠箭头会破坏圆角与投影(同菜单弹层口径) | P2 | 不做 |
| POP10 | 自定义底色 `color` | 改变卡片背景色 | 不做: 卡片底色走 `Popover` 主题令牌, 不提供组件级颜色覆盖(箭头已不做, 无需对齐箭头色); 需要强调色在内容里放色块 / Alert 等控件 | P2 | 不做 |
| POP11 | `fresh` / 内容缓存 | 默认关闭时缓存浮层内容, `fresh` 强制每次打开更新 | 不做(等价能力已覆盖): 内容由 Go 构建回调生成, 默认只构建一次, 需要更新调用 `Refresh()`, 需要每次重建用 `WithPopoverDestroyOnHide()`; `fresh` 的 React 渲染缓存语义无对应需求 | P2 | 不做 |
| POP12 | `align` / `autoAdjustOverflow` / `zIndex` / 定位配置 | 底层 rc-align 的 `points` / `offset` / `overflow` 对象、层级数字 | 不做: `Side × Align` + `Gap` + `AlignOffset` 已覆盖摆放; 翻转与工作区夹紧常开; 弹层统一 `HWND_TOPMOST` 无需 `zIndex` | P2 | 不做 |
| POP13 | 样式钩子与 DOM / React 写法 | `classNames` / `styles`(root / container / title / content / arrow, 支持对象或函数)、Semantic DOM、`getPopupContainer`、`overlayClassName` / `overlayStyle` / `overlayInnerStyle`、ReactNode / 函数式子节点、事件对象 | 不做: 外观走主题令牌与固定几何, 无组件级样式钩子; portal 容器 / class / style 是 DOM 概念; Go 侧内容由构建回调 + 真实控件组成, 不存在 ReactNode 渲染函数; `Set*` / 触发回调不暴露事件对象 | P2 | 不做 |
| POP14 | 键盘与可访问性 | 默认 hover 不含 focus(FAQ 提示用 `trigger="focus"` 或全局配置 `trigger: ['hover','focus']`); ESC 关闭 | 已落地: Click 触发下原生按钮走 `BnClick`(含空格 / 回车), 普通元素补 `LButtonUp` 与 Enter / 空格开合; `WithPopoverTrigger(PopoverTriggerHover, PopoverTriggerFocus)` 可组合出"悬停 + 键盘聚焦"体验; ESC 在面板聚焦时由面板窗口关闭并把焦点还给触发区(或 `FinalFocus`), 悬停 / 焦点打开面板不抢焦点时由宿主窗口 KeyDown 兜底关闭 | P1 | 已落地 |

### 24.3 不搬

- **antd 视觉与尺寸档**: 箭头(`arrow` / `pointAtCenter`)、`color` 背景色、`padding: 16` 之外的尺寸档与蓝色系配色 —— 卡片外观统一为 `bg-popover` + `ring-1 ring-foreground/10` + `rounded-lg` + `shadow-md`, 宽 288 / 内边距 16 / 间距 4 对齐 shadcn `popover.tsx`; 阴影异型窗无法安全叠三角箭头。
- **`getPopupContainer` / `overlayClassName / Style / InnerStyle` / `classNames` / `styles` / Semantic DOM**: DOM / portal / CSS 概念, 不做组件级样式钩子; 定位用 `Side` / `Align` / `Gap` / `AlignOffset`, 外观由主题令牌统一。
- **`align` 对象 / `zIndex` / `autoAdjustOverflow` 开关**: `Side × Align` + 偏移已覆盖 12 向摆放; 自动翻转与工作区夹紧常开(去掉反而不符合弹层使用习惯); 弹层恒 `HWND_TOPMOST`。
- **`fresh` 与 React 内容缓存**: Go 侧内容由构建回调一次性生成, 更新调 `Refresh`, 每次重建用 `WithPopoverDestroyOnHide()`; 不另设 `fresh` 开关。
- **函数式 / 任意 ReactNode 的 `title` 与 `content`**: 标题与内容统一由 `WithPopoverContent` 构建回调 + `PopoverHeader / Title / Description` + 任意 xui 控件组成, 不提供字符串 `title` 快捷选项, 也不接受任意节点渲染钩子。
- **React 受控写法、`visible` 旧名与事件对象**: 受控开合用 `WithPopoverControlled(true)` + `OnOpenChange` + `SetOpen`, `defaultOpen` 用 `WithPopoverDefaultOpen()`, 回调不传 React 事件对象。
- **默认触发改为 `hover`**: antd 默认悬停, 本库保留 shadcn 的点击默认; 需要悬停显式传 `WithPopoverTrigger(PopoverTriggerHover, ...)`(或组合 Focus / Click)。
- **`destroyTooltipOnHide` 旧名 / `destroyOnHidden` 函数式判断**: 只收无参开关 `WithPopoverDestroyOnHide()`, 不搬旧别名与按关闭原因决定是否销毁的函数形式。

### 24.4 shadcn 映射

```
[触发区 Button]
   │ gap 4 (sideOffset)
   ▼  side=Bottom(默认) / align=Center
┌──────────────────────────────┐  ← popoverPanel(Window_Transparent_Shadow + LayoutEle)
│ 标题                         │     bg-popover / ring-1 foreground/10 / rounded-lg / shadow-md
│ 说明文字 muted               │     默认宽 288(w-72) / 内边距 16(p-4)
│ [保存] [取消]                │     内容区宽铺满、高自撑(空内容保留上下 p-4)
└──────────────────────────────┘
```

| 部位 | 规格 |
|---|---|
| 触发区 | 任意元素(`Button` 走 `BnClick`, 普通元素走 `LButtonUp` + Enter / 空格); 默认 Click; 可组合 `Hover` / `Focus` / `ContextMenu`; 悬停与焦点打开时不抢焦点、不做初始聚焦 |
| 弹层 | 复用 `popup.go` 的 `popoverPanel`: `bg-popover`、`rounded-lg`、1px `foreground/10` 描边、`shadow-md` 阴影带 5; 进场 100ms 淡入(元素 alpha), 无 zoom/slide; 显示在 `HWND_TOPMOST` |
| 内容 | `WithPopoverContent(build)` 首次(`destroyOnHide` 时每次)执行, 内容区纵向流式容器, 宽铺满、高自撑; `PopoverHeader`(gap 4) / `PopoverTitle`(14px medium) / `PopoverDescription`(14px muted); 控件变化后 `Refresh()` 重量高, 或 `SetContentHeight(h)` 直接指定 |
| 定位 | `Side(Bottom/Top/Left/Right)` × `Align(Start/Center/End)` = antd 12 向(如 `topLeft` = Top + Start, `rightBottom` = Right + End); `Gap` 默认 4; `AlignOffset` 交叉轴带符号偏移; 放不下翻到对侧再夹进工作区 |
| 触发与延时 | Click 默认开合; Hover 移入 100ms 打开 / 移出 100ms 关闭(可用 `WithPopoverMouseEnterDelay / MouseLeaveDelay` 调); Focus 聚焦打开 / 失焦 120ms 确认关闭(焦点进入卡片不关); ContextMenu 触发区右键打开 / 右键别处关闭; 组合可同时生效 |
| 关闭 | 点宿主其它位置(宿主 `WM_LBUTTONDOWN`)、面板失焦、ESC 关闭; 仅悬停/焦点/右键触发时点击触发区本身不收起; ESC 后焦点回触发区(显式 `FinalFocus` 则回指定元素) |
| 生命周期 | 默认面板懒建一次复用; `WithPopoverDestroyOnHide()` 关闭即摘掉面板与内容, 下次打开重跑构建回调; 触发区销毁时连带销毁弹层 |
| 焦点 | 点击 / 右键 / 程序化 `Open` 激活面板并聚焦内容区第一个可聚焦控件(或 `InitialFocus`); 悬停 / 焦点触发以不激活方式显示, 用户点进卡片内容后才激活面板 |

### 24.5 建议 API

```go
// 已有: Popover（popover.go）
WithPopoverContent(func(content int)) / Width / Height / Padding / Gap / Side / Align / AlignOffset
WithPopoverInitialFocus / FinalFocus / DefaultOpen / Controlled / KeepOnBlur / OnOpenChange
Open() / Close() / SetOpen(bool) / IsOpen() / Content() / Refresh()

// 新增: 触发方式 / 悬停延时 / 关闭即销毁
type PopoverTrigger int
const (
    PopoverTriggerClick       PopoverTrigger = iota // 左键点击开合(默认)
    PopoverTriggerHover                             // 指针移入打开 / 移出关闭
    PopoverTriggerFocus                             // 焦点进入打开 / 失焦关闭
    PopoverTriggerContextMenu                       // 右键触发区打开
)

func WithPopoverTrigger(triggers ...PopoverTrigger) PopoverOption
func WithPopoverMouseEnterDelay(d time.Duration) PopoverOption // 默认 100ms
func WithPopoverMouseLeaveDelay(d time.Duration) PopoverOption // 默认 100ms
func WithPopoverDestroyOnHide() PopoverOption
```

### 24.6 交互与键盘

- **触发判定**: 每种触发独立绑定, 可组合。Click: 原生按钮 `BnClick`(含 Enter / 空格), 普通元素 `LButtonUp` + KeyDown Enter / 空格; Hover: 宿主窗口级 `MouseMove` 用 `XEle_GetWndClientRect` 命中触发区(ScrollArea / 嵌套布局里的触发区也能响应), 延迟打开; 打开后由弹层窗口 `MouseMove` 取消待关闭计时、`MouseLeave` 重新调度, 关闭前确认指针不再落在触发区或卡片窗口矩形内, 仍在则每 120ms 续期; Focus: 触发区 `SetFocus` 打开, `KillFocus` 后 120ms 确认焦点是否仍在触发区子树或弹层窗口为前台; ContextMenu: 宿主窗口 `RButtonUp` 命中触发区矩形。
- **焦点与激活**: Click / ContextMenu / 程序化 `Open` 激活面板并执行 `InitialFocus`(默认内容区第一个可聚焦控件), 面板失焦即关闭, ESC 归还焦点到 `FinalFocus` 或触发区; Hover / Focus 以 `SW_SHOWNOACTIVATE` 显示且跳过初始聚焦, 触发区 / 宿主焦点不被抢走, 用户点击卡片内容时面板窗口才被激活(此后可输入, 失焦同样关闭); 焦点由鼠标点击进入且同时配置 Click 时, Focus 不抢先打开(交给点击开合), 键盘 Tab 进入才按 Focus 打开。 宿主窗口 `KillFocus`(切到其它应用 / 桌面)时: 置 `skipRestoreFocus`, 延后一帧确认前台不是弹层窗口就关闭(否则保持 —— 用户点进了卡片); 切回窗口时 xcgui 会把焦点还给触发区并再派发一次 `SetFocus`, 这一下被 `skipRestoreFocus` 消费、不重开弹层, 按 Tab / 点击宿主(含 `WM_LBUTTONDOWN`) / 触发区 `LButtonDown` 才清标记。纯 Focus 触发额外绑触发区 `LButtonDown`: 点空白关闭后焦点仍留在按钮上, 再点触发区不会再收到 `SetFocus`, 这里清标记并延后一帧在旧面板落稳后若仍未打开就补开(点击关闭 → 再点击打开每次一致)。
- **受控与回调**: `WithPopoverControlled(true)` 下任意触发方式都只通过 `OnOpenChange(true/false)` 广播意图, 实际开合由调用方 `Open / Close / SetOpen` 决定; 非受控下打开后 `OnOpenChange(true)`、经 `OnHide` 关闭后 `OnOpenChange(false)`; `RecentlyClosed` 250ms 防抖保留(点触发区关闭后不会立刻重开)。
- **关闭路径**: 点宿主其它位置(宿主窗口 `WM_LBUTTONDOWN`; 未配置 Click 触发时点在触发区自身不关)、点击面板外部使面板失焦、ESC(面板聚焦走面板 KeyDown, 宿主聚焦走宿主 KeyDown 兜底)、宿主页面滚轮(面板激活模式挂的宿主滚轮监听)、程序化 `Close`; `WithPopoverDestroyOnHide()` 在 `OnHide` 里立即摘掉面板/内容引用并延迟一轮销毁旧窗口。
- **键盘**: 访问键 / 方向键由内容里的真实控件自理; ESC 关闭; 通过 `WithPopoverTrigger(PopoverTriggerHover, PopoverTriggerFocus)` 或单独 `PopoverTriggerFocus` 可获得 Tab 聚焦打开。

### 24.7 落地批次

1. **已有能力** — POP1 / POP2 / POP7 / POP14(点击触发与 ESC)由现有 `Popover` 承担。
2. **批次 A(P0/P1)** — POP3 多触发 `WithPopoverTrigger`; POP4 悬停触发 + `WithPopoverMouseEnterDelay / MouseLeaveDelay`; POP5 焦点触发; POP6 右键触发; POP8 `WithPopoverDestroyOnHide`。
3. **其余按 24.3 不搬**; 落地后本表状态 → `已落地`, 完成记录进 [CHANGELOG.md](../CHANGELOG.md), 不写日期。

### 24.8 实现前探针验证

- **悬停命中路径**: 元素级 `MouseMove` 在 ScrollArea 的嵌套行容器(如 `xui.HStack`)里的按钮上不触发, 必须走**宿主窗口级 `MouseMove` + `XEle_GetWndClientRect` 矩形命中**(与 Tooltip 的窗口级兜底同口径); 弹层窗口自己的 `MouseMove` / `MouseLeave` 负责"指针进入卡片保持打开 / 离开卡片重新调度"。
- **宿主窗口句柄**: `XWidget_GetHWINDOW` 对 ScrollArea 内的触发区会给出子窗口小值, 挂上去的窗口消息回调收不到; 统一走 `xui.HostWindowOf`(沿 HWND 父链定位真正的 xcgui 窗口, 见 DESIGN 第八节 188 附近的同款坑), 悬停 / 右键 / 宿主 ESC 才都生效。
- **实测(demo 基础3 卡片, 150% DPI)**: 移入「悬停打开」约 100ms 弹出; 指针移入卡片保持, 移出宿主后约 100ms 收起; 「悬停 / 点击」悬停可开; 右键「右键打开」弹出「右键触发」, 点空白关闭; 点击「聚焦打开」弹「焦点触发」, 点空白关闭; 打开「焦点触发」后点开 Notepad 窗口, 弹层随切窗立即消失, 切回 demo 不再自动弹出, 再点「聚焦打开」正常弹出; 点空白关闭后连续多轮「点触发区打开 → 点空白关闭 → 再点触发区打开」每次都能弹出; 打开后点卡片内容保持打开; 「关闭即销毁」连续打开两次, 卡片内容依次显示第 1 / 2 份、状态 Label 依次「已构建 1 次 / 2 次」; 悬停打开后按 ESC 收起; 原有点击弹出、受控开合、align 偏移与 HoverCard 行为不变。

### 24.9 验收要点

- 触发方式: `WithPopoverTrigger` 去重 / 空列表回落 Click; Hover 延时开合且指针移入卡片不关; Hover+Click 悬停与点击都可用; Focus 聚焦打开、失焦关闭、焦点进卡片不关; ContextMenu 右键命中触发区打开、右键别处关闭; 默认仍为 Click。
- 焦点: 悬停 / 焦点打开不抢焦点; 点击 / 右键 / `Open` 仍激活面板并执行 `InitialFocus`; ESC 后焦点归还触发区; `WithPopoverKeepOnBlur(true)` 与 `destroyOnHide` 组合下正常。
- 生命周期: `WithPopoverDestroyOnHide()` 每次打开重建内容, 关闭后触发区销毁不残留旧窗; 默认模式复用面板, `Refresh / SetContentHeight` 行为不变; `OnOpenChange` 各路径各发一次。
- 回归: 点击触发弹出 / 外部点击 / 受控模式 / 默认打开 / `Side × Align` / `AlignOffset` / 内容自撑高度 / 主题切换重绘; `registry.json` 的 `popover` 闭包仍为 `popover.go + popup.go`(helper 共用 `popup.go`), 单独安装 `add popover` 与 `add --all` 后 `go build ./ui` 通过; `go test ./...` / `go vet ./...` / `go build ./...` 全绿。
