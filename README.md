# xui — shadcn 风格的 xcgui 自绘组件

<p>
    <a href="https://github.com/twgh/xcgui"><img src="https://img.shields.io/badge/xcgui≥1.4.3-blue" alt="release"></a>
   <a href="https://golang.org"> <img src="https://img.shields.io/badge/golang-≥1.18-blue" alt="golang"></a>
    <a href="https://pkg.go.dev/github.com/twgh/xui"><img src="https://img.shields.io/badge/go.dev-reference-brightgreen" alt="GoDoc"></a>
    <a href="https://github.com/twgh/xui/blob/main/LICENSE"><img src="https://img.shields.io/badge/License-MIT-brightgreen" alt="License"></a>
</p>

## 介绍

为 [github.com/twgh/xcgui](https://github.com/twgh/xcgui) (炫彩界面库)提供一套 [**shadcn-ui 风格**](https://www.shadcn.com.cn/) 的自绘组件: 主题令牌、变体系统、copy-not-install 分发。

```
┌─────────────────────────────────────────────┐
│  你的应用                                    │
│  ┌───────────────────────────────────────┐  │
│  │ ui/  ← 组件源码归你所有, 随意修改       │  │
│  │   button.go  checkbox.go  input.go …  │  │
│  │   theme.go   ← 你的主题, 改这里换肤    │  │
│  └───────────────────────────────────────┘  │
│              ↑ 依赖              ↑ 拷贝      │
│  github.com/twgh/xui (运行时)   xui CLI     │
│              ↑                              │
│  github.com/twgh/xcgui (行为层)             │
└─────────────────────────────────────────────┘
```

### 示例图

![xui](https://txc.gtimg.com/data/300444/2026/1116/2f6078f93372d0fbd481dc911478a174.webp)

## 快速开始

### 直接运行示例(想先看效果)

不想先建项目时, 可以直接运行仓库里的 demo(全部组件 + 主题切换):

```bash
go run github.com/twgh/xui/demo@latest
```

### 新建项目(推荐)

先装一次 CLI (之后直接敲 `xui`; 安装位置与 PATH 见下方 [CLI](#cli) 章节):

```bash
go install github.com/twgh/xui/cmd/xui@latest
xui init -n myapp
cd myapp
go run .
```

`-n` 会创建一个默认的项目, 目录已存在且非空时需加 `-f/--force`。

### 已有项目

在项目根目录执行。组件目录默认 ui/, 想换名字: xui init components (或 -p components)

```bash
xui init
```

### 示例源码

```go
package main

import (
    "github.com/twgh/xcgui/app"
    ui "yourmodule/ui" // 换成你的模块路径
)

func main() {
    app.InitOrExit()
    a := app.New(true)                    // Direct2D 渲染
    a.EnableAutoDPI(true).EnableDPI(true) // 跟随系统 DPI
    a.SetPaintFrequency(10)               // hover 过渡 ~60fps

    // 窗口: 圆角阴影 + 自绘标题栏(最小化/最大化/关闭) + 主题化底色, 全部默认配好
    w := ui.NewAppWindow("我的应用", 640, 480)
    content := w.Content()
    content.SetPadding(24, 20, 24, 24) // 内容区留白

    ui.NewButton(0, 0, 0, 0, "确定", content.Handle)
    ui.NewCheckbox(0, 0, 0, 0, "记住我", content.Handle)
    ui.NewInput(0, 0, 0, 0, content.Handle, ui.WithPlaceholder("用户名"))

    w.Show(true)
    a.Run()
    a.Exit()
}
```

标题栏要加自己的按钮(如切换主题)用 `w.AddCaptionButton(icons.IconMoon, func() { ... })`,
排在最小化按钮左边; 内容组件纵向排列, 间距由内容容器的 `SetSpace` 控制。

## 换肤

组件在**绘制时**实时读取主题令牌(等价于 CSS 变量), 切换主题零成本:

```go
xui.SetTheme(xui.Dark())          // 一行全局换肤
```

主题文件 `ui/theme.go` 默认是**内置主题的副本**(逐字段改即可换肤), 也可以照 shadcn 的
`:root` / `.dark` 自己写一份 —— 令牌与 CSS 变量一一对应(字段表见 DESIGN.md 3.1)。

想运行时换"主题色"时, 克隆当前主题并只替换主色组即可(不必重建窗口, 下一帧全窗口自动用新色):

```go
t := *xui.Light()                 // 暗色用 *xui.Dark()
t.Primary = xui.Hex("#2563eb")
t.PrimaryForeground = xui.Hex("#fafafa")
t.Ring = t.Primary                // 焦点环
t.SidebarPrimary = t.Primary      // 侧边栏主色(如用 Sidebar)
t.SidebarPrimaryForeground = t.PrimaryForeground
xui.SetTheme(&t)
```

demo 的标题栏调色板与「基础1 → 主题色」卡片演示了这套做法(`go run github.com/twgh/xui/demo@latest` 可直接跑)。

## 组件

| 组件 | 说明 |
|---|---|
| Button | 7 变体(default/secondary/outline/ghost/destructive/link/dashed)× 8 尺寸档;`dashed` 是桌面扩展(借鉴 Ant Design 的虚线类型): 透明底 + 1px 虚线边框, 悬停边框与文字转主色;图标按钮 / 图标+文字 / 内容对齐 / 胶囊;加载态可在 inline-start/end,图标与颜色可换;运行时 `SetSize` 切高度档;As Link = `NewLinkButton`(Link 样式 + 手型 + 点击用系统默认程序打开 URL);`cx` 传 0 按文字自动量宽;禁用指针 not-allowed,普通控件默认箭头(`UsePointerCursor(true)` 全局改手型);**元素高 = 视觉高 + 1px 按压预留,视觉高用 `ButtonSizeXxx.Height()` 取;固定高行按 `Height()+1` 给足(Default 33 / Sm 29 / Xs 25 / Lg 37),否则按下时下边框被裁平** |
| ButtonGroup | 按钮组:横向/纵向、首尾外角 + 相邻边直角、宽高按内容自撑;可混放 Button / Input / NativeComboBox |
| FloatButton | 悬浮按钮(桌面扩展, 借鉴 Ant Design): 带投影的圆形/方形动作钮, default / primary 两类型, 图标 + 方形文字内容、右上数字徽标或圆点、悬停提示、禁用;`PinTo(父级, 角落, dx, dy)` 钉在窗口或自绘容器角上并在父级尺寸变化时保持贴角;`NewFloatButtonGroup` 把动作钮组成一组, 点击或悬停触发钮向上/下/左/右展开, 触发图标旋转 45°(→ ×)、条目滑入淡入; 收起语义同 Ant Design: 点组内条目只执行动作、不收起, 点击模式点触发钮或组外收起, 悬停模式指针离开整组收起 |
| Alert | 提示条:图标 + 标题 + 描述 + 右上动作槽;两变体(default/destructive),高度按内容自撑、文字自动折行 |
| Empty | 空状态容器:图标底板 + 标题 + 描述 + 动作区;三个槽位 `Header()` / `Content()` / `Body()`,不画边框 |
| Field | 表单字段布局:Label / Title / Description / Content / 校验错误区,垂直或水平取向;`Attach(控件)` 后 `SetInvalid` / `SetDisabled` 级联(内置控件与实现 `FieldControl` 的自定义控件都可接入,字段禁用保留控件原本的单独禁用状态);`WithFieldFocusProxy` 让外层卡片代理键盘焦点环;必填与校验器 `WithFieldRequired` / `WithFieldValidator` + `Validate()`(`FieldValueProvider` 提供控件值),`FieldGroup.Validate/Submit` 做组级提交;横向时内容默认 240 宽(嵌套布局只认 Fixed 宽) |
| Item | 列表项:媒体 + 内容 + 动作区 + 头/尾槽位,三变体两尺寸;配 ItemGroup / ItemSeparator / ItemTitle / ItemDescription |
| Breadcrumb | 面包屑:链接(hover 过渡 + `OnClick`)/ 当前页 / 图标或文字分隔符 / 省略号(可点击并进键盘焦点) |
| Kbd | 键帽:宽度按文字自适应;`NewKbdGroup` 排组合键 |
| Skeleton | 骨架屏:主题圆角 + 2s 脉冲;`WithSkeletonCircle` 做头像占位 |
| Spinner | 加载指示器:图标 1s/圈旋转,尺寸/配色可调 |
| Toggle / ToggleGroup | 双状态按钮与按钮组:default / outline 两变体、三档尺寸;鼠标/空格/回车切换;悬停与按下同为浅底;自身 / 组级禁用互不覆盖;单选组默认互斥且可全部取消,可纵向、可否决,`spacing=0` 做成分段控件 |
| NativeSelect | 原生下拉框:`<option value>` 字符串语义,最省事的选择框;富条目(图标/禁用/分组)用 Select |
| Select | 自绘下拉(radix item-aligned 弹层 + antd 语义):条目可带图标/禁用/分组;不可搜索单选默认盖住触发区、选中项对位,多选/标签/可搜索默认下方锚定;多选 `WithSelectMultiple`(chips / maxCount / maxTagCount / 退格移除)、标签 `WithSelectTags`(自由输入创建 / `WithSelectTokenSeparators` 分词)、搜索 `WithSelectSearch`(触发区透明 Edit 过滤 / 字段 / 自定义 / 关闭 / 排序 / 空态 / `OnSearch`)、清除 `WithSelectClear`、加载 `WithSelectLoading`、前后缀、`Focus/Blur/ScrollTo` 与 `OnChangeItems/OnSelect/OnDeselect/OnClear/OnFocus/OnBlur/OnActive`;键盘 ↑↓/Home/End/Enter/ESC/Backspace |
| Cascader | 级联选择(桌面扩展, 借鉴 Ant Design):单浮层多列级联、路径值(`[]string`)、自定义分隔符 / 显示文字、悬停预览、弹层搜索(完整路径平铺)、键盘 ↑↓/←→/Home·End/Enter/ESC、禁用 / invalid / 只读 / sm;`WithCascaderChangeOnSelect` 单击父级显示淡色临时值(双击或点外部确认、Esc 取消);多选 `WithCascaderMultiple` + `WithCascaderCheckedStrategy`(`CascaderShowParent` 默认 / `CascaderShowChild`)/ `WithCascaderMaxTagCount`(复选框级联 + 半选、chips 回填、搜索联动);动态加载 `WithCascaderLoadData` + `CascaderNode.IsLeaf`(行尾旋转图标、与搜索互斥);内嵌面板 `NewCascaderPanel` / `CascaderPanel` |
| TreeSelect | 树选择(桌面扩展, 借鉴 Ant Design): 弹层是可展开 / 收起的树 —— 单选点标题选中关闭(父节点也能选, `TreeNode.Unselectable` 可把分组节点设成只能展开), `WithTreeSelectExpandAction` 让有子节点的标题点击只展开; 多选 `WithTreeSelectMultiple`(节点互不关联, chips)、复选 `WithTreeSelectCheckable`(父子级联三态, 值 = 已选叶子集合, chips 按 `WithTreeSelectShowParent` 默认 / `ShowChild` / `ShowAll` 回填, `WithTreeSelectCheckStrictly` 父子不关联)、`WithTreeSelectMaxCount` / `WithTreeSelectMaxTagCount` / `WithTreeSelectMaxTagTextLength`; 搜索 `WithTreeSelectSearch`(单选默认关, 多选默认开; 触发区透明 Edit 过滤, 保留命中节点及其祖先并全部展开, `WithTreeSelectFilter` / `WithTreeSelectFilterProp` / `WithTreeSelectFilterOff` / `OnSearch`, 切换值后默认清词, `WithTreeSelectAutoClearSearch(false)` 关闭); 展开控制 `WithTreeSelectDefaultExpandAll` / `WithTreeSelectDefaultExpandedKeys` / `Expand` / `Collapse` / `ExpandedKeys` / `OnExpand`, 打开时自动展开已选节点的祖先; 动态加载 `WithTreeSelectLoadData` + `TreeNode.IsLeaf`(空回调转叶子, 过滤时不触发); 清除 `WithTreeSelectClear`、前后缀、`WithTreeSelectSize` / `Invalid` / `Disabled` / `ReadOnly`、`WithTreeSelectSide` / `Align` / `SideOffset` / `AlignOffset` / `PopupWidth`; `Focus/Blur/ScrollTo` 与 `OnChange/OnSelect/OnClear/OnSearch/OnExpand/OnOpenChange/OnFocus/OnBlur/OnActive`; 键盘 ↑↓/←→/Home/End/Enter/Space/Esc/Backspace; `xui add tree-select` |
| Transfer | 穿梭框(桌面扩展, 借鉴 Ant Design): 双栏穿梭选择 —— 左栏源列表 + 中间移动图标钮 + 右栏目标列表; 行点击勾选、Shift+点击区间选择、表头三态全选(只统计过滤后可见且未禁用项)、`OnChange(targetKeys, direction, moveKeys)` 与 `OnSelectChange(source, target)`、程序化 `SetTargetKeys` / `SetSelectedKeys` 不回调; `WithTransferSearch` 双栏独立搜索(`WithTransferFilter` 自定义 / Esc 清空 / `OnSearch`)、`WithTransferOneWay` 单向模式(右栏行尾移除钮、只留右移钮)、`WithTransferPagination(pageSize)` 每栏页脚分页、`WithTransferDisabled` / `WithTransferInvalid` 与 Field 集成(`FieldValue` / `SetFieldState`)、标题 / 计数 / 单位 / 空态文案; 键盘 Tab 聚焦后 ↑↓ 移行、←→ 切栏、Space 勾选、Enter 移动、Ctrl+A 全选当前栏、PageUp/PageDown 翻页; 列表滚动条可拖拽 / 点击轨道、滚轮滚动(到边界带动外层滚动容器); 搜索框左右与复选框 / 计数对齐后再各外扩 2px; `xui add transfer` |
| Indicator | 徽标数 / 状态点 / 缎带(桌面扩展, 借鉴 Ant Design Badge; 另 `badge` 是 shadcn 标签式徽章): 包裹形态把子元素建在 `Content().Handle` 里, 右上角挂计数(`WithIndicatorCount` / `WithIndicatorOverflowCount` 默认 99 封顶 / `WithIndicatorShowZero` / `WithIndicatorCountText`)、小红点(`WithIndicatorDot`)、状态点(`WithIndicatorStatus` success / processing 带扩散环 / default / error / warning + `WithIndicatorText`)或包裹状态点文字; 独立形态不调 `Content()` 直接作为流式项(计数胶囊 / 圆点 / 状态点 + 文字); `WithIndicatorColor(xui.Color)` / `WithIndicatorColorFunc` + `IndicatorPresetColor(name)`(13 个 antd 预设色, 自定义底色自动挑对比字色)、`WithIndicatorOffset(dx,dy)`、`WithIndicatorSize(Medium/Small)`、原生提示 `WithIndicatorTitle` / `WithIndicatorNoTitle`; 运行时 `SetCount/SetCountText/SetOverflowCount/SetShowZero/SetDot/SetStatus/SetText/SetColor/SetColorFunc/SetOffset/SetSize/SetTitle/SetNoTitle`(自动重排绘制带); `Ribbon`(`NewRibbon(..., text, parent, WithRibbonPlacement(End/Start)/WithRibbonColor/WithRibbonColorFunc)` + `Content()`) 在卡片右上/左上角画带折角的缎带; 包裹层与缎带层占绘制带(非绝对定位溢出); `xui add indicator` |
| Descriptions | 描述列表(桌面扩展, 借鉴 Ant Design Descriptions): 只读字段组合(标签 + 纯文本内容, 支持 `\n` 与按列宽自动折行)排成 N 列(N 默认 3, `WithDescriptionsColumn`, `WithDescriptionsResponsive(DescriptionsBreakpoint{MinWidth, Column}...)` 按容器宽度切列数); 标题 + 右上额外槽(`Extra()` 可放任意控件如编辑按钮)/`WithDescriptionsTitle`; `DescriptionsItem{Key,Label,Content,Span}` 跨列(`Span>1`)与铺满剩余列(`DescriptionsSpanFilled`, 负数)并自动换行, 每行末项自动补满; 水平 / 垂直(`WithDescriptionsLayout`), 冒号 `WithDescriptionsColon`(默认开, 带边框不画), 带边框 `WithDescriptionsBordered`(标签格 muted 底 + 1px 网格 + 圆角外框, 水平 2N 子列 / 垂直标签行 + 内容行), 三档尺寸 `WithDescriptionsSize(Large/Medium/Small)`(只改留白, small 标题 14); 运行时 `SetTitle/SetItems/AddItem/SetItem/RemoveItem/SetBordered/SetLayout/SetColumn/SetSize/SetColon/SetResponsive/Refresh` 实时重排; 宽度铺满、高度自撑; `xui add descriptions` |
| Image | 图片(桌面扩展, 借鉴 Ant Design Image): 缩略图支持本地文件 / `image.Image` / 编码字节(`WithImageSrc` / `WithImageData` / `WithImageBytes`), 尺寸 `cx/cy` 传 0 按比例自动推导(只给宽时高度随宽度等比, 无图默认 160×100), `WithImageFit(Contain/Cover/Fill)`、`WithImageRadius`、`WithImageBackdrop`、`WithImageAlt`; 加载占位 `WithImagePlaceholder(None/Skeleton/Spinner/Progress)` + `SetLoading / SetProgress`; 失败兜底 `WithImageFallback` + `OnError` / `OnLoad`; 点击打开全窗口预览(遮罩可配 / ESC / 右上关闭 / 点击遮罩关闭 / 150ms 淡入淡出, 底部工具栏翻转·旋转·缩放·复位, 滚轮缩放, 双击放大/复位, 放大后可拖拽, +/-/0/←→ 键盘, `OnTransform` 动作回调); 多图组 `NewImageGroup` + `WithImageGroup` / `SetGroup`(左右箭头与 ←→ 切换、计数、`Preview/Close/Next/Prev`、`OnChange/OnOpenChange/OnTransform`); 自定义预览图 `WithImagePreviewSrc/Data/Bytes`; 运行时 `SetSrc/SetImageData/SetBytes/Clear/SetFit/SetAlt/SetPlaceholder/SetFallback/SetLoading/SetProgress/SetRadius/SetBackdrop/SetPreviewEnabled/SetPreviewSrc/SetPreviewImageData/SetPreviewBytes/SetGroup/OpenPreview/ClosePreview`; `xui add image` |
| InputOTP | 验证码输入:逐格输入、打进已填格替换并前进,Ctrl+V 分发粘贴;可限字符模式与分隔位,全满触发 `OnComplete` |
| TagInput | 标签输入:回车成标签 / 逗号(含中文逗号、换行)分隔、空输入退格删末个、点 × 删除;胶囊排满自动换行并撑高;`WithTagInputMax` 限数量、`WithTagInputValidator` 校验、`WithTagInputAllowDuplicates` 允许重复, `OnChange` 只在交互时触发(程序化改值不广播) |
| Questionnaire | 多步问卷:每步一道题(单选 / 多选 / 自由输入),可选题显式 Skip、必答题校验、进度文案、字母或数字快捷键;↑/↓ 在选项间移动(单选顺带选中)、←/→ 切题、Enter 继续、Ctrl+Enter 校验并继续/提交;`SetItemDisabled` 动态启用条件题(不参与进度/校验/提交),`Answers` / `Status` 取作答结果 |
| Accordion | 手风琴:single 单开互斥(可全收)或多开;200ms 高度过渡。**注意**内容里的子项要 `xui.ItemFill` 声明宽度 |
| Collapsible | 可折叠面板:任意控件绑作触发区,内容放进 `ContentStack()`;收起后不占布局 |
| Popover | 弹出卡片:点击触发、点外部/ESC 关闭;内容里嵌了会自己弹窗的控件(如 ColorPicker)时要 `WithPopoverKeepOnBlur(true)`,否则本卡片会先失焦关掉 |
| HoverCard | 悬停卡片:悬停 600ms 打开、移出 300ms 关闭,键盘聚焦触发区也能打开;可交互且不抢焦点;适合用户资料预览 |
| Avatar / AvatarGroup | 圆形头像:图片居中裁圆、无图回落首字母、右下徽标;组做负间距叠放 |
| Message / MessageGroup | 会话消息:页眉 → [头像 + 内容列] → 页脚,`align=end` 整行镜像(头像在右);头像/页眉/页脚都是按需使用的槽位,不用不占布局;内容列里放 Bubble / Attachment |
| Bubble / BubbleGroup | 文本气泡:7 变体(default/secondary/muted/tinted/outline/ghost/destructive)、宽度上限父级 80%(ghost 全宽);反应条 = 叠在底/顶边的可点文字胶囊;`WithBubbleOnClick` 整块可点;富内容放 `Message.Content()` |
| Marker | 会话标记行:状态提示 / 系统备注;default 透明、border 底边 1px、separator 两侧横线居中分隔;行首可放图标 |
| Trace | 轨迹列表(推理过程 / 工具调用):图标 + 标题 + 描述 + 尾图标,状态 running 微光 / error 红 / pending 60%;`NewTraceCollapsible` 折叠更多内容(chevron 旋转) |
| Attachment / AttachmentGroup | 文件附件:媒体 + 标题/描述 + 动作钮;5 状态(done / idle 虚线 / uploading·processing 微光 / error 红)、3 尺寸、横/竖两朝向;`AttachmentGroup` 自动换行,图片媒体自己放进 `MediaSlot()` |
| MessageScroller | 会话滚动容器:轮次锚定(`AddItem(id, scrollAnchor)`)、只在贴底时跟随新内容(`WithMessageScrollerAutoScroll`)、前置历史保持视口不跳、`ScrollToMessage` 跳任意消息;浮动按钮只在对应方向还能滚时出现,点击平滑滚动;`OnScrollStateChange` / `OnVisibilityChange` 暴露可达状态与当前轮次;项与内容用 Message / Bubble 组合 |
| Sheet | 侧边面板:标题/描述/内容/页脚与 Dialog 同一套;ESC / 点遮罩 / X 关闭,Tab 焦点陷阱,从贴边侧滑入,四边可选 |
| Drawer | 底部抽屉:顶部抓手按住下拖过面板高 1/3 关闭、否则回弹;方向可改 top/left/right |
| Dialog | 模态对话框:全窗遮罩 + 居中面板,标题/描述折行 + 任意内容 + 页脚按钮;`WithDialogScroll` 内容区滚动而头部/页脚固定,`BindClose` 把任意控件变成关闭钮 |
| AlertDialog | 警示对话框:必须明确选择(无 X、点遮罩不关,ESC 关,焦点落在 Cancel);可与 Dialog 共用遮罩/模糊/焦点陷阱,支持再叠一层 |
| Menu | 下拉菜单 / 右键菜单(原生菜单承载行为 + 自绘皮肤):条目/勾选/单选/子菜单/快捷键/禁用/破坏性/前置图标;`NewContextMenu(元素, build)` 右键触发,每次重建 |
| Menubar | 菜单栏:条目 API 与 Menu 共用;打开任一菜单后鼠标移到其它触发区即切换,全套键盘导航,子菜单悬停展开;整条可禁用、可监听开合,单选组按组读写 |
| NavigationMenu | 导航菜单:所有菜单共用一个视口,悬停开、切换时视口随内容收放、新页面从切换方向滑入;链接可带图标与当前页底色;内容里可 `LinkIn` 进 `xui.HStack` 做多列网格 |
| Sidebar | 侧边栏:返回"面板 + 主内容区",分组/子菜单/徽章/动作钮/加载骨架行/折叠(offcanvas/icon/none, Ctrl+B)/左右贴边;三种外观 sidebar/floating/inset |
| Command | 命令面板:输入即过滤(可用 `WithCommandFilter` 换匹配规则)、↑↓ 循环跳过禁用、Enter/ESC;可放进 `ui.NewDialog` 组合成 ⌘K 弹窗 |
| Combobox | "输入即过滤"的建议列表(= Popover + Command):默认按钮触发 + 弹层搜索框(`WithComboboxMultiple` 多选保持打开、`WithComboboxChips` 换成 chips 展示、`WithComboboxClear` 有值且悬停 / 聚焦 / 弹层打开时显示清除钮(选中条目后先收起, 再次悬停 / 点击 / 输入出现)、`WithComboboxAutoHighlight` 控制过滤后是否自动高亮首条),`WithComboboxInput` 改成输入框即触发层(上游 Basic,打字即过滤);`WithComboboxEditable` 换成可编辑组合框:输入任意文字(不搜索、不过滤),点箭头或 ↓ 展开固定选项,文字在 Enter / 失焦时提交(命中条目取条目值,否则整段文字就是值);条目模型与 Select 共用;`xui add combobox` |
| AutoComplete | 自动完成输入框(桌面扩展, 借鉴 Ant Design): 带建议列表的自由文本输入框 —— 输入文字本身就是值, 下拉只作辅助输入; 输入即过滤(默认大小写不敏感包含, `WithAutoCompleteFilter` 自定义 / `WithAutoCompleteFilterOff` 关闭), 选中建议回填 `Value` 并触发 `OnSelect`, 默认高亮首项(`WithAutoCompleteAutoHighlight(false)` 关), 空输入显示全部、原始候选为空不弹层; `WithAutoCompleteClear` 有文字且悬停 / 聚焦显示清除钮(选中建议后先收起直到再次悬停 / 点击 / 输入); `WithAutoCompleteBackfill` 键盘高亮临时回填输入框(Enter 落值, Esc 还原); 分组 / 图标 / 禁用条目 / `WithAutoCompletePopupWidth` 固定弹层宽; 事件 `OnChange` / `OnSearch`(仅键入) / `OnSelect` / `OnClear` / `OnOpenChange` / `OnFocus` / `OnBlur`; `OnSearch` + `SetItems` 可做动态候选; `xui add autocomplete` |
| NativeComboBox | **注意**: 这是原生 ComboBox 载体(对应 shadcn 的 `select`),不是上面那个 Combobox;要"输入即过滤"用 Combobox;`xui add native-combobox` |
| Input | 输入框:原生 Edit(光标/输入法/选择)+ 自绘壳体与焦点环;校验态、占位符、前缀/后缀/清除(悬停 / 聚焦显示)/密码切换/计数,以及步进器 `WithStepper`(−/+ 与 ↑/↓,失焦自动夹取吸附) |
| InputNumber | 数字输入框(桌面扩展, 借鉴 Ant Design): 值域 `min/max`、步进 `step`(只作用于步进, 不吸附手输值)、精度 `precision`、高精度 `stringMode`(`ValueString` / `OnChangeString` / `WithInputNumberStepString` 1e-14 不丢位)、`formatter` / `parser` / `decimalSeparator`; 键入即时回调(不取整不夹取)、失焦 / 回车提交(夹取 + 按精度四舍五入 + 必要时回调, `WithInputNumberChangeOnBlur(false)` 关掉)、`OnPressEnter`; 右侧上下箭头列(默认)或拨轮形态(左 − 右 +, `WithInputNumberMode`)、到边界置灰不响应; ↑/↓ 步进(Shift 10×)、`OnStep(v, {Offset, Type, Emitter})`; 滚轮 `WithInputNumberChangeOnWheel`(聚焦才生效)、清除钮 `WithInputNumberClear`(值为 0 也可清, `OnClear`)、前后缀 / 前置图标; 受控超范围 / 动态 `SetMin`·`SetMax` 不夹取不回调、`OutOfRange()` + 错误样式; 禁用 / 只读 / invalid / Field 集成(`FieldValue` / `SetFieldState`)、`Focus(cursor)` / `Blur()`、default 32 / sm 28; `xui add input-number` |
| Mentions | 提及输入框(桌面扩展, 借鉴 Ant Design): 多行输入中按前缀(默认 `@`, 支持多个)触发候选 —— 弹层锚定前缀所在行(下方默认, 放不下翻转上方)且不抢输入焦点; 过滤(默认按 Value 不区分大小写包含, 可自定义 / 关闭)、`OnSearch(search, prefix)` + `SetItems` / `SetLoading` 异步候选、↑↓ 跳过禁用 / Enter 选中 / Esc 关闭(弹层关闭后按键交还原生)、选中把触发词替换为 `prefix+value+split`(默认 `" "`)、自动大小 `WithMentionsAutoSize` / `WithMentionsRows` / `WithMentionsMaxRows`、清除钮、校验(invalid) / 禁用 / 只读 / Field 集成、`ParseMentions` 静态解析; `xui add mentions` |
| Textarea | 文本域:Input 的多行预设 + **随内容自动长高**;要固定高度/滚动条用 `Input` + `WithMultiline` |
| InputGroup | 输入组:输入框与附加件共用一层边框/焦点环,内层是"裸输入"(不画壳体);四向 addon 可放文本/图标/按钮/Kbd/下拉触发,一个 addon 放多个控件只整体外扩一次;`block-*` addon 存在时自动切成三段式 |
| Checkbox / Radio | 自绘指示器 + 原生状态管理:Checkbox 三态(不确定态画减号、点击落到选中);只读 `WithCheckboxReadOnly`(仍可聚焦/键盘可达,用户不能改选)、可否决的 `OnCheckedChange(返回 false 取消切换)`;纯指示器默认 40×32 点击热区,有文字时自动量宽;两者都有校验态、空格切换与键盘焦点环;Checkbox / Radio 都有 `OnFocus` / `OnBlur` 焦点回调与 `Blur()`(焦点归还宿主窗口), Radio 另有 `Focus()`;Radio 可用 `WithRadioButton()` 绘成按钮样式(描边/实心、三档尺寸)或 `WithRadioDisabled()` 初始禁用;"整块区域可点"时用 `Checkbox.Toggle()` / `Radio.Select()`(走与点击指示器相同的路径,`SetSelected` 是不触发回调的静默版),放进非 Card 底色容器时用 `SetBackdrop` 跟随宿主底色;`SetFocusRingProxy` 把焦点环交给外层卡片 |
| CheckboxGroup | 复选组:`Add(value, text)` / `Attach(c, value)` + `SetParent(parentCheckbox)`;父项三态(全选 / 部分选中 / 未选)与子项双向联动,且只统计可切换条目(禁用子项不参与);批量条目 `WithCheckboxGroupItems(CheckboxItem...)` / `AddItems(...)`(Text 空回落 Value、Disabled 等价单条禁用)、横向排列 `WithCheckboxGroupHorizontal()` / `SetHorizontal(bool)` / `Horizontal()`;组值 `Values` / `SetValues` / `OnChange` 只在集合变化时通知;组级禁用 / 校验 / 间距 / 焦点环代理级联到条目 |
| RadioGroup | 单选组:`AddItem(value, text)` / `AddItems(RadioItem...)`(Text 空回落 Value、Disabled 单条禁用) / `WithRadioGroupItems` 批量条目,或 `Attach(radio, value)` 收编放在 Field 等子容器里的条目(跨父级互斥);↑↓←→ 循环移动并选中、Home/End 首末;组值 `Value` / `SetValue` / `OnChange`、只读 / 否决 / 禁用 / 校验 / 间距 / 横向排列 / Field 集成;`WithRadioGroupBlock` 横向等分居中;`WithRadioGroupOptionType(RadioOptionTypeButton)` 按钮样式单选组(相邻无缝, `RadioButtonStyleOutline` 描边 / `RadioButtonStyleSolid` 实心, `RadioButtonSizeSmall/Medium/Large` 三档尺寸, 支持 `SetOptionType` / `SetButtonStyle` / `SetSize` / `SetBlock` 运行时切换) |
| Switch / Progress / Slider | 开关 / 进度条 / 滑块:都有禁用与校验态;Switch 支持选中 / 未选状态文案 `WithSwitchCheckedChildren` / `WithSwitchUnCheckedChildren`(轨道按较宽文案加宽、切换时滑入滑出)、加载态 `WithSwitchLoading` / `SetLoading`(滑块内旋转 loader 并暂时禁用交互)、点击回调 `OnClick` 与焦点 `Focus` / `Blur` / `OnFocus` / `OnBlur`;Progress 可 indeterminate 短条往返与 `ui.NewProgressField`(标题 + 百分比 + 条);Slider 支持值域/步进、范围与多滑块、垂直、反向,以及刻度 `WithSliderMarks` / 步进点 `WithSliderDots` / `WithSliderIncluded` / `WithSliderStartPoint` / 仅刻度吸附 `WithSliderSnapMarks`、数值气泡 `WithSliderTooltipFormatter` / `Hide` / `Open` / `Side`、逐滑块禁用 `WithSliderDisabledThumbs`、范围整体拖拽 `WithSliderDraggableTrack`、动态增减节点 `WithSliderEditable`、`WithSliderKeyboard` / `OnFocus` / `OnBlur` / `Focus` / `Blur` |
| Rating | 星级评分(纯自绘):整星 / 半星、悬停预览、只读与禁用;点击提交(再点当前星清零)、聚焦后 ←/↓ 减一档、→/↑ 加一档、Home/End 两端;`WithRatingSize` 三档尺寸、`WithRatingLabels` 文案展现、`WithRatingIcons` 自定义图标、`OnHoverChange` 预览回调、`WithRatingKeyboard(false)` 关闭键盘;`OnFocus`/`OnBlur`/`OnKeyDown` 焦点与按键回调、`Blur()` 移除焦点 |
| Calendar | 月历(全自绘):6×7 网格、范围选择(两次点击落区间)、多月并排、ISO 周数列、禁用与预订划线、年月可下拉或纯文字标题、可隐藏越界日期、页脚/预设;键盘方向键移动(自动翻月)、PageUp/Down 换月、Enter 选中;格子大小 `WithCalendarCellSize`,尺寸有 helper 算宽 |
| DatePicker | 日期框:outline 触发区 + 弹层内放 Calendar,下方放不下自动翻到上方;粒度支持日 / 周 / 月 / 季 / 年(`WithDatePickerType`),范围模式日 / 周并排两个月、月 / 季 / 年单网格两次点击;预设(相对今天 / 具体日期 `CalendarPreset{At,AtTo}` / 函数式 `Fn`)与 `WithDatePickerFooter` 页脚透传;禁用日期 `WithDatePickerDisabledDate`、整控件禁用 `WithDatePickerDisabled` / `SetDisabled`、`WithDatePickerMinDate` / `MaxDate` 限制选日与翻页;`WithDatePickerFormat` / `FormatFunc` / `Separator` 自定义显示与解析;`WithDatePickerClear`(默认开, 有值且悬停 / 可见焦点 / 弹层打开显示)+ `OnClear` 清除钮;`WithDatePickerTodayHighlight` 控制今天 / 当前单元高亮(月 / 季 / 年网格默认关闭, 日 / 周默认开启);可输入形态(键入日期 / `今天` / `3天后` 等,输入即解析)、`WithDatePickerDefaultMonth` / `SetPickerValue` / `OnPanelChange` 面板控制、`WithDatePickerDefaultOpen` / `Side` / `Align` 定位、`OnFocus` / `OnBlur` / `Focus` / `Blur`;触发区 Enter / 空格 / ↓ 开层 + 日历键盘网格;`WithDatePickerSize(sm)` 28 高;弹层月历大小用 `WithDatePickerCellSize(px)` 放大(默认 28);范围空端 `WithDatePickerRangeEmpty(from,to)`(悬停 / 聚焦 / 弹层打开时单端 × 只清该端)、端点锁定 `WithDatePickerRangeDisabled(from,to)`(只改另一端)、端点回调 `OnCalendarChange(from,to,end)`;悬停预览 `WithDatePickerPreview(true)`;周数列 `WithDatePickerShowWeek(on bool)`(周粒度默认开) |
| TimePicker | 时间框:触发区(outline + 时钟图标)+ 弹层滚动列(默认"时/分"两列;`WithTimePickerFormat` 按 Go 布局决定时/分/秒列与显隐,`WithTimePicker12Hours` 切 12 小时制 + 上午/下午列);选择即生效、弹层保持打开,双击同一项 / Enter 关闭并归还焦点,`WithTimePickerCloseButton` 可选页脚「关闭」项(默认关, 只关层不提交);步长 `WithTimePickerHourStep` / `MinuteStep` / `SecondStep`、禁用时间 `WithTimePickerDisabledTime` + `WithTimePickerHideDisabledOptions`、清除钮 `WithTimePickerClear`(默认开,点 × 清空不弹层)+ `OnClear`、旧 `WithTimePickerClearable` 页脚"清空"、`WithTimePickerFooter` 页脚透传 + `WithTimePickerShowNow` 此刻、`WithTimePickerSize`(default 32 / sm 28)、`WithTimePickerDisabled` / `SetDisabled` / `Disabled`、悬停预览 `WithTimePickerPreview`、默认打开值 `WithTimePickerOpenValue`、滚动即改变 `WithTimePickerChangeOnScroll`(滚动落稳取视口首项写值)、`WithTimePickerWheelOneRow`(可选: 滚轮每格一行, 默认原生 3 行)、开合与定位 `OnOpenChange` / `WithTimePickerDefaultOpen` / `WithTimePickerSide` / `WithTimePickerAlign`、焦点 `OnFocus` / `OnBlur` / `Focus` / `Blur`;键盘 Enter / Space / ↓ 开层,弹层内 ↑↓ 换项(跳过禁用)、←→ / Tab 切列、Enter 关闭、Esc / 最后一列 Tab 关闭并归还焦点;`Second()` / `SetHMS`、空态 `SetEmpty` / `Empty` / `Clear`、invalid 与 Field |
| ColorPicker | 颜色选择器:触发区(色块 + `#rrggbb` + chevron)+ 弹层(SV 方块 / 色相条 / 预设色 / Hex 输入);颜色以 `#rrggbb` 进出 |
| FileDialog | 系统原生文件对话框:打开 / 多选 / 保存 / 选择文件夹;过滤器 = 名称 + 通配符,取消返回空串 / nil;不套 xui 主题 |
| Table | 数据表格(原生 `List` 载体 + 自绘皮肤):表头/行边框/悬浮/选中/主题化细滚动条;列宽可"占满剩余宽度" |
| DataTable | 在 Table 之上加排序 / 筛选 / 分页 / 勾选 / 列显隐 / 双击原地编辑;表头菜单排序(Shift+点多列排序)、表头可拖拽换列顺序、分面筛选、跨页全选(Shift+点表头复选框);列的行为由 `DataColumn` 的字段描述(排序/对齐/富渲染/隐藏/筛选项/只读);`WithDataTableVirtualScroll` 可改为虚拟滚动(不分页, 一次展示全部筛选结果);枚举列用 `DataColumn.EditOptions` 单击弹固定选项菜单,金额 / 数量列用 `DataColumn.EditNumeric` 只允许数值输入;单元格还能按值上色(`DataColumn.TextColor`),徽章 / 图标文字这类纯展示内容用 `PaintBadgeCell` / `PaintIconTextCell` 在 `Render` 里画;需要真实控件(焦点 / 键盘 / 弹层)时用 `DataColumn.Cell` + `SwitchCell` / `SelectCell` / `CheckboxCell` / `ComboboxCell` / `DatePickerCell` / `RatingCell` / `InputCell` / `TimePickerCell` / `ColorPickerCell` / `ButtonCell` / `ButtonGroupCell`(开关 / 下拉 / 复选 / 可搜索下拉 / 日期 / 评分 / 常显输入框 / 时间 / 颜色 / 单按钮 / 多按钮), 每个可见行一个实例、滚动复用, 控件列自动只读 |
| Tree | 树形视图(原生 `Tree` 载体 + 自绘皮肤):缩进参考线 / 旋转 chevron / 行悬浮选中;叶节点留空槽位使文字全树对齐;`WithTreeCheckable` 勾选模式:父节点半选 + 级联,勾选与原生单选解耦 |
| Chart | 图表(纯自绘):柱/折/面积/饼/圆环/径向/雷达,堆叠、平滑、数据点、图例临时隐藏、悬停指示线与提示卡、Y 轴刻度按数据自动取整齐值、点击数据点回调 |
| Pagination | 分页:上/下一页 + 页码 + 省略号折叠(>7 页),当前页描边态 |
| Steps | 步骤条:横向(圆点在上)/ 竖向(圆点在左)两形态;已完成 / 进行中 / 未达 / 出错四态(`StepItem.Status` 可单步覆盖,错误步连接线变红);`StepItem.Icon` 给每步指定自定义图标(`icons.IconXxx` / path / 整段 SVG),代替序号与对勾、状态仍用颜色区分;默认点已完成步回退,`WithStepsClickable` 放开任意非禁用步、`StepItem.Disabled` 单步禁用;`StepItem.Percent` 在当前步圆点上画进度弧;`WithStepsSize(StepsSmall)` 小号、`WithStepsInitial` 偏移起始编号;Tab 聚焦后 ←/→ 移动焦点、Enter/空格激活;放进非 Card 底色的容器时用 `SetBackdrop` 跟随宿主底色 |
| Timeline | 时间轴:竖向 / 水平两取向;`WithTimelineMode` 控制内容在 start / end / alternate(竖向左右交替、水平上下交替)哪一侧;节点支持语义色(`WithTimelineItemColor`)/ 自定义色函数 / 自定义图标 / 加载态,`WithTimelineVariant(ui.TimelineOutlined)` 切空心节点;条目内置时间/标题/说明,也可直接组合 Label / Item / Card;首条不画上游线、末条不画下游线 |
| Carousel | 轮播:整页滑动(300ms、循环首尾相接)、←/→ 键盘翻页、鼠标拖拽松手吸附;上/下张是内容外侧 48px 的圆形描边按钮,到边界禁用;幻灯片是纵向流容器,内容超出由视口裁剪;可自动播放与指定初始页 |
| Resizable | 可调整分栏:面板按百分比分主轴空间、窗口缩放保持比例,拖动分隔条伸缩两侧(相邻到下限后挤压更远的);方向键每次 5%、Home/End 到边界、双击分隔条复位,分隔条可 Tab 聚焦 |
| StatusBar | 窗口底部状态栏(自定扩展, 上游无 tsx):左/中/右三槽(可放任意控件) + 顶边 1px + 自绘条目(图标 / hover 过渡 / 点击 / 上方提示气泡 / 禁用 / 激活)+ 右下角尺寸抓手(按住拖动改宿主窗口大小)与可选实时 `W × H` 尺寸读数;`WithStatusBarGrip/SizeReadout/Height/MinWindowSize/Tooltip`、`SetGrip/SetSizeReadout`、`NewStatusBarSeparator`;中槽按整条居中、右槽条目靠尾, 抓手在最大化态不动作 |
| ScrollArea | 滚动容器(原生 `LayoutFrame` 载体):内容比容器高时滚动、内容大小按子项自动撑开、滚动条自动显隐;`SetContentFill()` 切"铺满视口 + 面板吃剩余高度"形态 |
| AspectRatio | 固定宽高比容器:高度 = 宽度 / ratio,宽度变化时自动重算并逐级重排 |
| Tabs | 标签页(default / line 两变体):行内图标、单标签禁用、value 语义、`BindPanel` 绑面板;支持纵向堆叠与自动换行;`WithTabsFitContent()` 让横向标签按内容宽排列(簇贴左、间距 24, line 指示条 = 文字宽, 适合卡片头页签);键盘 = 整块一个 Tab 站点,←/→/↑/↓ 移动、Home/End 首末、Enter/空格切换 |
| Tooltip | 提示气泡(独立透明弹出窗口,不抢焦点):四方向 + 对齐/间距、显示延迟与跳过延迟、键盘焦点也触发、内容可带快捷键块 |
| Toast | 通知(窗口内覆盖元素):默认右下角堆叠(两条以上折叠层叠,悬停整组展开),四角与上下居中可选;4 种语义类型 + 动作按钮 + 可选关闭钮,自动关闭、悬停暂停、滑入淡入;`ToastOptions.ID` 相同即原地更新,`Toaster.Update/Close/Get` 按 ID 寻址 |
| ScreenToast | 屏幕通知:独立置顶小窗,固定在**屏幕**右下角,应用最小化/隐藏也能看到、不抢焦点;卡片绘制与自动关闭与 Toast 同款 |
| ScreenPopup | 屏幕弹窗:固定在屏幕工作区右下角的**常驻**面板 —— 不是通知(默认不自动关闭、不堆叠),内容任意 xui 控件、高度自撑;默认不抢焦点,`WithScreenPopupFocusable(true)` 改为点击后键盘可用 |
| Tray | 系统托盘:左键还原/前台化绑定窗口(可覆盖),右键弹 themed Menu,资源图标可直接用 `.syso` 里的 HICON;监听 `TaskbarCreated`,Explorer 重启后自动恢复图标。⚠️ 同一进程只应创建一个托盘图标(xcgui 的托盘 API 是全局状态) |
| AppWindow | 主窗口封装:圆角阴影 + 自绘标题栏(最小化/最大化/关闭、双击最大化/还原、最大化图标自动切换)+ 主题化底色;`NewAppWindow("标题", 640, 480)` 后往 `Content()` 放内容,`AddCaptionButton` 加标题栏按钮 |
| Label / Card / Badge / Separator | 静态展示组件:Label 的 `SetWrap` 只换行、`SetAutoWrap` 按宽度自动折行并让高度自撑(窗口缩放 / `SetText` 后重排);Badge 6 变体(含 ghost/link)、行内图标、加载指示器、自定义配色与点击回调,`cx` 传 0 按内容量宽、`SetText` 后自动重量;Card 有 `sm` 尺寸与卡片头(标题 + 说明 + 右上动作区)/ 说明 / 页脚,`card.Image(path)` / `card.ImageData(img)` 放通栏图片槽(高度按图片比例随卡宽自适应、贴卡片外缘一侧圆角跟随卡片, 在 `ContentStack` 之前创建即在内容上方),借鉴 Ant Design Card 补了形态变体(`WithCardVariant(CardVariantOutlined / CardVariantBorderless / CardVariantInner)`)、悬停浮起(`WithCardHoverable`)、加载骨架占位(`WithCardLoading` / `SetLoading`)、底部等宽操作组(`card.Actions(ui.CardAction{Icon,Text,OnClick,Disabled}...)` + `CardActionBar`)、`ui.NewCardMeta(..., title, description)`(头像槽 + 标题/描述)与通栏网格 `card.Grid()` + `.Cell()`(默认 3 列、格子悬停 Accent 高亮、`SetCols` / `SetHoverable`);页签卡片用 `Card` + `Tabs` 组合;Separator 支持垂直 |

交互类组件默认带齐 4 态: 正常 / hover / 按下 / 禁用, 外加键盘焦点环(静态展示与容器类组件没有按下态)。

hover 带过渡动画(默认 **150ms + cubic-bezier(0.4,0,0.2,1)**, 与 tailwind / shadcn 的 `transition-*`
默认值一致; 表格行/树行/菜单条目同样有), 过渡由运行时管理(静止时零开销)。两件事你自己要做:

```go
a := app.New(true)
a.EnableAutoDPI(true).EnableDPI(true)
a.SetPaintFrequency(10)                  // 放开 xcgui 默认的 30ms 重绘节流: 实测 30.9 → 59.0 fps
xui.SetHoverDuration(200 * time.Millisecond) // 改过渡时长;传 0 = 立即到位(关掉过渡)
```

对话框与提示气泡自带进出场动画(dialog 淡入淡出 100ms、tooltip 淡入 + 8px 滑入 150ms)。自己的弹层
要用同款动画就交给运行时的 `xui.Presence`(不要自己起定时器), 用法见 DESIGN.md、坑见 DESIGN-PITFALLS.md。

## 图标

运行时自带一份预处理好的 lucide 图标资源(2130 个, 当前版本见 `icons.Version`),
描边用直通 D2D 几何填充出图(自带抗锯齿)。**每个图标一个常量**, 名字是 lucide 名的驼峰形式:

```go
import "github.com/twgh/xui/icons"

p.Icon(icons.IconEye, &rc, xui.Current().Foreground, 2)   // 常量: 编译期内联, 零体积成本
p.Icon(icons.IconChartScatter, &rc, color, 2)             // 含"填充点"的图标也照渲染

// 名字来自用户输入/配置时按名字取 —— 会把整张资源表链进二进制(实测 +426KB):
p.Icon(icons.Path("eye"), &rc, color, 2)
icons.Has("star"); icons.Names(); icons.Count()           // 查询
```

也可以直接把 path 数据贴进 `Painter.Icon`(24 网格,`strokeWidth` 用 24 网格单位,lucide 默认 2);
**手里是整段 SVG**(从 heroicons / feather / iconfont 复制来的 `<svg viewBox="…"><path d="…"/></svg>`)
也交给**同一个 `Painter.Icon`** —— 它会自动识别(看首字符是不是 `<`), 提取 path、按 viewBox 归一到
24 网格、按 fill/stroke 判定填充:

```go
p.Icon(svgText, &rc, color, 0)                // 整段 SVG: 0 = 用 SVG 自己的 stroke-width(heroicons 1.5)
paths, sw, err := xui.ParseIconSVG(svgText)   // 想先校验 / 自己缓存归一化结果
```

组件内部用到的图标同样取 `icons.IconXxx`: 实测"只用常量"的程序体积增量 **0 字节**(2130 条数据里
只进用到的那条), 所以组件、业务代码都推荐用常量。

[Lucide 官网](https://lucide.nodejs.cn/) 可以搜索/浏览整份资源。

## CLI

开关清单与改动判定以 `xui --help` 为准(它随 CLI 版本走); 下面只列影响用法的几个, `-j` 的字段表只在本文档里。

### 安装 / 升级

```bash
go install github.com/twgh/xui/cmd/xui@latest
```

二进制在 `$(go env GOPATH)/bin` (Windows 默认 `%USERPROFILE%\go\bin\xui.exe`), 该目录不在 `PATH` 时把它加进去。

升级重跑同一条命令, 或者用 CLI 自己: `xui self-update` (加 `--check` 报"当前版本 / 最新 tag / CLI 最后改动的 tag", 不安装)。`@latest` 偶尔被
模块代理缓存拖旧, 想立刻用某个版本就直接写 tag (`xui self-update v0.18.0`, 也支持 `main` / commit 短哈希)。

**什么时候真的需要升级 CLI**: 组件与设计文档(`DESIGN.md` / `DESIGN-PITFALLS.md`)都随数据源下发, 发了新 tag 不等于 CLI 有变化 —— 提示与 `--check` 的依据是 `registry.json` 里 `cliChange`(CLI 最后一次改动在哪个 tag), 只有它高于你装的版本才会提示你升级。落后于最新 tag 但 `cliChange` 没变时, 不升级照样拿到最新组件与说明。

### 命令

```bash
xui init -n myapp       # 新建完整项目(自动 go mod tidy; go.mod + main.go + README + AGENTS.md + 组件目录(默认 ui/) + winres/)
xui init -n myapp -p components # 同上, 但组件目录叫 components/(import 路径与下发文档都跟着这个名字)
xui init -n myapp --dry-run # 预览整个生成过程: 不建目录、不写文件、不联网
xui init -n myapp --force # 目录已存在且非空时放开这道闸门(你的改动仍然保留; 要丢弃再加 -o)
xui init -n .           # 在当前空目录直接生成项目(项目名取目录名)
xui init [组件目录]     # 已有项目: 只写组件目录(theme.go + 基础组件 + DESIGN.md + DESIGN-PITFALLS.md + AGENTS.md)
                        # 空目录(且不在别的 Go 模块里)则等同于 xui init -n . —— 在这里生成完整项目
xui add button card     # 追加拷贝指定组件(自动带上依赖)
xui add --all           # 拷贝全部组件
xui add card --dry-run  # 只显示将创建/覆盖/跳过的文件, 不写本地
xui add card --view     # 打印组件源码(可加 =card.go 或 =card 只看某个文件/某个组件), 不写本地
xui add card --diff     # 与本地文件做逐行 diff(过滤值同上), 不写本地
xui update              # 升级已装组件(省略组件名 = 组件目录里已装的全部, 外加已在的文档; 不接 --all)
xui update button       # 只升级指定组件(含依赖; 已装组件新增的依赖会一并补装, 没装过的组件只提示, 不会替你装 —— 那是 add)
xui update -o           # 连本地改过的文件一起覆盖(改动会丢, 先备份)
xui list                # 列出可用组件
xui search button       # 搜索: 位置参数就是搜索词(等价于 -q button)
xui view button         # 打印组件源码
xui info                # 显示 CLI / 项目环境信息(组件目录不是 ui 时: xui info -p <目录>)
xui version             # 只打印版本(同 -v / --version; 离线可用, 不拉数据源)
xui self-update [版本]  # 升级 CLI 自己(默认 @latest; 也可 tag / main / commit 短哈希)
xui self-update --check # 报当前版本 / 最新 tag / CLI 最后改动的 tag, 不安装(不接受版本参数)
```

组件名统一是 shadcn 文档的 kebab-case(`navigation-menu` / `date-picker` / `scroll-area`), 但不区分大小写、也可省略连字符与下划线: `xui add navigationmenu`、`xui add datepicker` 与 `xui add navigation-menu`、`xui add date-picker` 等价(只有唯一的归一化结果才接受, 不会按前缀猜; 输错时会提示最接近的组件名)。

选项:

| 选项 | 用于 | 作用 |
|---|---|---|
| `-n, --name <项目名>` | init | 新建完整项目(`-n .` = 铺在当前空目录) |
| `-f, --force` | init -n | 放开"目标目录已存在且非空"这道闸门; **不**隐含丢弃你的改动 |
| `-o, --overwrite` | init / add / update | 丢弃本地改动(默认保留, 见下方判定); 管模板文件与组件文件 |
| `-p, --path <目录>` | init / add / update / info | 组件目录, 默认 `ui`。`init -n` 用它在新项目里定名字(import 路径与下发文档跟着走); 只许项目内的相对目录(绝对路径或 `..` 跳出会被拒) |
| `--no-install` | init / add / update | 组件文件照写, 但不联网动依赖(`init -n` 还跳过 `go mod tidy` 与 `xc` 安装) |
| `--dry-run` | init / add / update | 只预览, **没有任何副作用**: 不建目录、不写文件、不写清单、不联网、不生成 `.syso` |
| `-a, --all` | add | 全部组件(`update` 不接: 省略组件名就已经是"已装的全部", 要连没装的一起装用 `add --all`) |
| `--view[=组件或文件]` / `--diff[=组件或文件]` | add / update | 打印源码 / 与本地对比, 不写本地; 过滤值给组件名(`card`)或文件基名(`card.go`)都行, **谁都没命中就按失败退出(码 1)** —— 别把它当成"没有差异" |
| `[词]` / `-q, --query` / `-l, --limit` / `-o, --offset` | list / search | 搜索词(位置参数与 `-q` 等价)、限制数量、跳过前 n 个 |
| `-j, --json` | list / search / info / view / `--view` / `--diff` / `self-update --check` | 结果出结构化 JSON(字段表见下) |
| `--strict` | add / update | 有文件被跳过时用退出码 2 失败(默认只汇总一句就正常退出) |
| `-c, --cwd <目录>` | 全部 | 先切到该目录, 后续相对路径都以它为准 |
| `-s, --silent` | 全部 | **只压进度输出**: 命令结果(`list` 的表、`view`/`--diff` 的正文、`info`、`version`、`--check` 的对比)照常, 警告与错误照常;`xui list -s` 就是一份没有表头、可直接接管道的清单 |
| `-v, --version` / `-h, --help` | 全部 | 版本 / 帮助(`-h` 任何位置都生效) |

三条约束:

- **带值的选项不给空值** —— `-p ""` 与 `-p=` 一样当场报错(空目录会把组件拷进当前目录根, 空的 `--view=` 会从"只看一个文件"变成"全部打印")。
- **`--view` / `--diff` 不与 `--dry-run` / `-o` / `--no-install` / `--strict` 同用** —— 它们本来就不写文件, 一起给会直接报错; `-v` 是版本号, 看源码写 `--view`; `self-update --check` 不接受版本参数。
- 短选项也接受 `-x=值`, 与长选项一致: `-p=src`、`-l=5`、`-o=2`。

**退出码**: `0` = 跑通(有跳过时 stderr 给一句"共 N 个文件被跳过"的汇总); `1` = 命令失败(源拉不到、权限、参数错、`--view`/`--diff` 的过滤值没命中); `2` = 加了 `--strict` 且有文件被跳过。CI 想"没更新干净就失败"就跑 `xui update --strict`(配 `--dry-run` 可先空跑一遍)。

**结构化输出(`-j`)的字段**:

| 命令 | JSON 形状(字段) |
|---|---|
| `list` / `search` | `source` `cli` `runtime`(数据源声明的配套运行时) `cliChange`(CLI 最后改动的 tag;老数据源没这个字段就不出现) `query` `offset` `limit` `total`(匹配数) `shown`(本次显示数) `components[]{name files[] deps[]}` |
| `info` | `cli` `cwd` `go` `componentsDir` `componentsInitialized` `goFiles` `source` `noticeDisabled`(升级提示被 `XUI_NO_UPDATE_CHECK` 关掉;依据 `cliChange` 要联网才拿得到, `info` 保持离线所以这里不报) |
| `view` / `--view` | `source` `filter` `matched` `files[]{name component content}` |
| `--diff` | `dir` `filter` `matched` `files[]{path file state diff}`, `state` = `missing` / `upgrade` / `edited` / `unknown` |
| `self-update --check` | `current` `latest` `cliChange`(判断依据;数据源没声明时等于 `latest`) `localBuild` `upgradable`(= 有 CLI 改动可升, 不只是"tag 更新") `command`(下一步该跑什么, 无需升级时为空串) |

空的 `files` / `components` / `deps` 一律是 `[]` 而不是 `null`; 过滤值没命中时靠 `matched=false` 区分(这时 `files` 也是空, 但不是"没有差异")。

组件源码拷进项目后归你所有; `add` / `update` / `init` 都不会覆盖你本地改过的文件, 确认要丢弃本地改动时加 `-o/--overwrite`。

**更新时的判定**: CLI 在组件目录写一份 `.xui-manifest.json`, 记下每个文件安装那一刻的 sha256(`init -n` 生成的 `go.mod` / `main.go` / `README.md` / `AGENTS.md` / `.gitignore` 也一起记)。之后逐文件比对 —— 组件文件与模板文件**共用这一套判定**:

| 本地文件 | `xui update` 的动作 |
|---|---|
| 不存在 | 创建 |
| 与新版完全一致 | 跳过(“已一致”) |
| 内容不同,但该文件的清单哈希与本地一致(装完之后没动过) | **直接替换**(“更新: 版本升级”;加 `-o` 也是这句) |
| 内容不同,且清单哈希对不上(你改过) | 警告并跳过,要 `-o` 才覆盖(“本地修改已丢弃”) |
| 内容不同,但清单里没有这个文件(老项目 / 手动删了清单) | 警告并跳过,要 `-o` 才覆盖(只说“无安装清单基线, 无法判断是否改过”, 不断言你改过) |

也就是说: 自己没动过的文件会跟着版本正常升级, 只有你手改过的那些才需要 `-o`; `--diff` 的每个文件头也标的是同一个来源判定。清单缺失(老项目 / 手动删了它)时退回保守模式 —— 一律"无法判断来源"并跳过, 加 `-o` 之后清单会重新生成。

**裸 `xui update` 怎么知道该刷哪些组件**: 清单里的 `components` 记着装过的组件(含依赖闭包), `add` / `update` 每次把本次处理过的并进去。老清单没有这个字段时按文件反推: 至少一个文件在场, 且文件齐全、有一个专属文件(只被这一个组件引用)在场、或只缺高共享助手文件, 三者之一算装过。反推同样不会把只靠 `popup.go` / `textopt.go` 蹭中的未装组件(date-picker / toggle 等)整套拷进 `ui/`。已装组件跨版本新增的依赖(例如 `data-table` 新增 `rating` 等)会随本次 `update` 一并补装, 不需要手动 `xui add`; 只有显式点名、且没被任何已装组件依赖的未装组件才只提示不安装。

**运行时版本**: 组件源码跟 `main`(永远最新), 而运行时 `github.com/twgh/xui` 是 Go 模块依赖、**只能按 tag 取**; `registry.json` 的 `runtime` 字段声明与这批组件**配套**的运行时版本(每次发布都抬成刚发的 tag)。`add` / `update` / `init` 装完组件会顺手把项目 `go.mod` 的该依赖抬到它(等价 `go get github.com/twgh/xui@<tag>` 再 `go mod tidy` —— `go get` 只往 `go.sum` **追加**新版本, 上个版本的条目要靠 `tidy` 才清得掉), 升级完直接 `go build` 就行, 不用你再 `go get -u`。

这五种情况不动你的依赖: `--dry-run` 与 `--no-install` 只打印命令; `go.mod` 里把该模块 `replace` 到本地工作副本时以你的 `replace` 为准; 项目里找不到 `go.mod` 时只提示; 找到的那份 `go.mod` 既在当前目录之外、又没要求 `github.com/twgh/xui` 时也只提示。想自己锁版本: 先 `go get github.com/twgh/xui@<你选的 tag>` 再跑 `xui update`。

**数据源**: 默认从仓库 `main` 分支现拉组件(组件永远最新); CLI 本体的版本由 `go install` / `go run` 时的 `@latest` 或 tag 决定, 组件版本用下面的 `XUI_REGISTRY` 锁。默认源**自动选路**, 第一个通的用它跑完本次命令, 全都不通才降级到 CLI 内嵌源码; 拷到一半某个文件拉不到(镜像限速、临时挂起)会自动换下一个源接着拷, 不会留下半套组件目录。选路过程逐行打在 stderr 上。

```
直连 https://raw.githubusercontent.com/twgh/xui/main
  → Gitee 镜像 https://gitee.com/twgh/xui/raw/main        (国内稳定)
  → GitCode 镜像 https://api.gitcode.com/api/v5/repos/twgh/xui/contents (国内备用)
  → 加速代理 ghfast / gh-proxy                             (兜底)
```

环境变量 `XUI_REGISTRY` 覆盖数据源(**写什么就用什么,不再套代理**):

```bash
XUI_REGISTRY=D:\path\to\xui xui add dialog                    # 本地目录(离线)
XUI_REGISTRY=https://raw.githubusercontent.com/twgh/xui/v0.18.0 xui add dialog  # 锁组件版本(换成实际 tag)
XUI_REGISTRY=https://raw.githubusercontent.com/twgh/xui/main xui add dialog     # 只走直连(跳过镜像与代理)
XUI_REGISTRY=https://gitee.com/twgh/xui/raw/main xui add dialog                # 只走 Gitee 镜像
XUI_REGISTRY=https://api.gitcode.com/api/v5/repos/twgh/xui/contents xui add dialog  # 只走 GitCode 镜像
```

显式指定 `XUI_REGISTRY` 时拉取失败会直接报错(便于排查), 不静默降级。

## 已知约束

- 渲染固定按 Direct2D 设计(`app.New(true)`)。
- 组件坐标使用逻辑像素(`XEle_GetClientRect` 返回未缩放矩形), 框架渲染时统一按窗口 DPI 变换;
  自绘**不要**再乘 DPI(开 `EnableAutoDPI` + `EnableDPI` 即可)。
- **本模块的 `go` 指令是 1.18**: 即使你用 Go 1.22+ 的工具链, `for range` 的循环变量也按**旧语义共享** ——
  在循环里给控件注册回调(或起 goroutine)时, 循环变量必须先拷一份, 否则所有回调都取到最后一次的值:

  ```go
  for _, item := range items {
      item := item // ← 必须有(本模块 go 指令 < 1.22)
      btn.AddEvent_MouseStay(func(hEle int, pbHandled *bool) int { use(item); return 0 })
  }
  ```

详见 [DESIGN.md](docs/DESIGN.md)。

## 项目文档

交互语义与视觉逐条对照 [shadcn-ui](https://github.com/shadcn-ui/ui) 官方源码实现; 汇总在 DESIGN.md 第四节末。

| 文档 | 内容 |
|---|---|
| README.md | 本文: 安装 / 用法 / 组件一览 |
| [docs/DESIGN.md](docs/DESIGN.md) | **自定义指南(随 `xui init` 安装到组件目录, 默认 `ui/DESIGN.md`)**: 架构原理、主题系统、组件解剖、与 shadcn 的语义对照、本库依赖的 xcgui API 清单(第九节); xcgui 踩坑只有第八节的编号索引 |
| [docs/DESIGN-PITFALLS.md](docs/DESIGN-PITFALLS.md) | **DESIGN.md 第八节的完整内容(随 `xui init` 一起安装)**: xcgui 踩坑的现象 / 根因 / 修法, 按编号一一对应 |
| [docs/HANDOFF.md](docs/HANDOFF.md) | 仓库维护者用: 当前进度 / 待办 / 仓库结构 / 常用命令 / 视觉验证工作流 |
| [docs/CHANGELOG.md](docs/CHANGELOG.md) | 仓库维护者用: 按时间记录的完成 / 修复条目(现象、根因、修法、验收) |
| [AGENTS.md](AGENTS.md) | 仓库维护者用: AI 会话入口硬规则与文档导航 |

组件自己的完整选项与方法清单在 [pkg.go.dev](https://pkg.go.dev/github.com/twgh/xui) 和拷进你项目的源码注释里(源码就在组件目录, 每个 `With*` 都带说明)。

## License

[MIT](LICENSE)
