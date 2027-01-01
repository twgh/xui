> 台账索引: [ANTD-AUDIT.md](../ANTD-AUDIT.md)

## 十九、TreeSelect

### 19.1 结论

antd TreeSelect 的价值是**树形结构的选择器**：弹层是一棵可展开 / 收起的树而不是平铺列表，核心增量在 `treeData` 数据驱动（value 全树唯一）、点击节点标题即选中（`treeExpandAction` 决定点标题是否展开）、`multiple` 节点互不关联的多选、`treeCheckable` 行首复选框 + 父子级联（父勾全选后代、子项回算父级三态）与 `showCheckedStrategy` 回填策略、`treeCheckStrictly` 父子不关联、`maxCount / maxTagCount / maxTagTextLength`、`showSearch`（过滤保留命中节点及其祖先并全部展开、`filterTreeNode / treeNodeFilterProp / onSearch / notFoundContent`、`autoClearSearchValue`）、展开控制（`treeDefaultExpandAll / treeDefaultExpandedKeys / treeExpandedKeys / onTreeExpand`）、`loadData` 节点级异步加载（过滤时不触发）、`allowClear`、`prefix / suffixIcon`、`placement / popupMatchSelectWidth`、`focus / blur` 与回调。视觉全部不搬（antd 蓝框、`#e6f4ff` 选中底、600 字重、24 条目高、`large / middle / small` 尺寸、`outlined / filled / borderless / underlined` 形态、`treeLine` 连接线、warning 配色）。

本库没有对应组件：`tree` 是原生 Tree 载体的树形**视图**（不是选择器），`select` 是平铺列表，`cascader` 是多列路径。本次新建 `tree-select`：触发区 / 搜索 Edit / chips / 清除 / 弹层底座沿用 Select 的壳体与口径，弹层内容改成按展开集拍平的自绘树行（缩进 16 + chevron 槽 + 可选复选框 + 标题 + 右侧 Check），勾选三态与级联按 Cascader 的"值 = 叶子集合"口径实现；不把原生 Tree 塞进弹层（项模板只在可见排版时实例化，弹层这种按需显示的窗口里会踩"首次只有底色没有文字"的坑，见 DESIGN 第八节 51，且弹层非激活窗口与原生 Tree 的焦点模型相冲）。观感保持 shadcn Select / Combobox 口径（触发区同 Input 壳体，弹层 `popoverPanel` + `ScrollArea`，行 28 高 `ComboboxItem` 风格，chips 同 Select / Cascader）。明确不做：形态变体 `variant`、`size` 的 large / small 两档、`treeLine` / `treeIcon` / `switcherIcon` 自定义、`treeTitleRender / tagRender / maxTagPlaceholder / dropdownRender`、`classNames / styles` 与 Semantic DOM、`getPopupContainer / onPopupScroll`、`virtual` 虚拟滚动、`fieldNames / treeDataSimpleMode / labelInValue`、受控 `open / searchValue / treeExpandedKeys / treeLoadedKeys`。

### 19.2 特性汲取表

| 编号 | 特性 | antd 语义 | 本库处理 | 优先级 | 状态 |
|---|---|---|---|---|---|
| TS1 | 树数据与值 | `treeData: {value, title, children, disabled, disableCheckbox, selectable, checkable}`，value 全树唯一；`value / defaultValue` 为 `string \| string[]` | 已实现: `TreeNode{Value, Title, Icon, Children, Disabled, DisableCheckbox, Unselectable, IsLeaf}` + `WithTreeSelectNodes` + `WithTreeSelectValue / WithTreeSelectValues`；`SetNodes` 时按 `Value` 建全树索引（重复取后者）；`Disabled` = 不可选 / 不可勾 / 复选框置灰，`DisableCheckbox` = 只禁复选框（单选标题仍可选），`Unselectable` = 标题不可选只展开（≈ `selectable: false`）；`checkable: false` 不做（用 `DisableCheckbox` 表达）；程序化 `SetValue / SetValues / SetNodes` 不回调，数据里不存在的值丢弃 | P0 | 已落地 |
| TS2 | 单选 | 点击任意节点标题选中并关闭弹层，触发区显示该节点 `treeNodeLabelProp`（默认 `title`）；父节点也能选；`treeExpandAction: false \| click \| doubleClick` 决定点标题是否展开 | 已实现: 点标题选中关闭（叶子 / 父节点都可，`Unselectable` 除外），触发区显示 `Title`（`WithTreeSelectDisplayText(fn)` 可格式化），行右侧 Check 标出已选；`WithTreeSelectExpandAction(TreeSelectExpandNone 默认 / Click / DoubleClick)`: `Click` 下有子节点的标题点击 = 展开 / 收起（只有叶子能选），`DoubleClick` 下单击仍选中、双击展开 | P0 | 已落地 |
| TS3 | 多选 `multiple` | 节点互不关联，多值 chips，点击标题切换，弹层不关，`onSelect` 回传 select / deselect | 已实现: `WithTreeSelectMultiple()`: 无复选框，各节点独立切换，行右侧 Check 标出全部已选，触发区 chips（× 移除 / 超宽或 `MaxTagCount` 折叠 `+N` / 搜索词为空时 Backspace 删末尾），弹层保持打开，`OnSelect(node, selected)` | P0 | 已落地 |
| TS4 | 复选 `treeCheckable` + 级联 | 行首复选框；父子关联：父勾选级联全部后代，子项变化回算父级全选 / 半选 / 未选；`multiple` 自动为 true；`showCheckedStrategy`（`SHOW_CHILD` 默认 / `SHOW_PARENT` / `SHOW_ALL`）决定回填 | 已实现: `WithTreeSelectCheckable()`（隐含多选）: 16px 自绘复选框三态（全选 primary 底 + 勾 / 半选 primary 底 + 减号 / 未选空心），点复选框或标题都切换；父勾选级联**可选**后代（禁用 / 禁复选框节点不参与），祖先按子项聚合；**值 = 已选叶子集合（树序，SHOW_CHILD 口径，与 Cascader 一致）**；触发区 chips 回填策略 `WithTreeSelectShowParent`（默认，全选父级收敛为一个 chip）/ `WithTreeSelectShowChild` / `WithTreeSelectShowAll`，均树序；弹层不关 | P0 | 已落地 |
| TS5 | `treeCheckStrictly` | 复选框父子不关联，每个节点独立勾选，值可含父节点 | 已实现: `WithTreeSelectCheckStrictly()`: 复选框不级联、不聚合，值 = 已勾选节点集合（树序），chips 逐个 | P1 | 已落地 |
| TS6 | `maxCount` | 多选最多可选数；超限后未选项不可选（`SHOW_PARENT` / `SHOW_ALL` 且非 strictly 时无效） | 已实现: `WithTreeSelectMaxCount(n)` / `SetMaxCount`: 按**值**计数（复选级联 = 已选叶子数，strictly / 普通多选 = 节点数）；达到上限后不可再选的节点按禁用态展示且不可点、键盘跳过，已选项仍可取消；勾选父级会超过上限时整次不生效 | P1 | 已落地 |
| TS7 | `maxTagCount` / `maxTagTextLength` / `maxTagPlaceholder` | 最多显示 n 个 chip，其余折叠；chip 文字最大长度；自定义折叠占位 | 已实现: `WithTreeSelectMaxTagCount(n)` + 宽度放不下自动折叠 `+N`；`WithTreeSelectMaxTagTextLength(n)` 超出按 rune 截断加 `…`；自定义占位节点不做 | P1 | 已落地 |
| TS8 | 可搜索 `showSearch` | 单选默认关 / 多选默认开；触发区输入即过滤；`filterTreeNode` / `treeNodeFilterProp`（默认 `value`）/ `searchValue` / `onSearch`；`notFoundContent`（默认 Not Found） | 已实现: `WithTreeSelectSearch(on ...bool)`（默认同 antd）；触发区透明原生 Edit（输入法 / 粘贴原生，弹层非激活焦点留在 Edit）；过滤保留命中节点及其全部祖先并**全部展开**（命中项可见），禁用节点不命中，被过滤隐藏的已选值保留；默认同时匹配 `Title` 与 `Value`（与 Select 一致；**不照搬 antd 只匹配 value 的默认**），`WithTreeSelectFilterProp("title"/"value")` 限定字段、`WithTreeSelectFilter(fn)` 自定义、`WithTreeSelectFilterOff()` 关闭内置过滤；`OnSearch(query)`；无匹配显示空态行（`WithTreeSelectNotFound`，默认"没有找到结果。"） | P0 | 已落地 |
| TS9 | `autoClearSearchValue` | 多选模式下值被选择后自动清空搜索框（默认 true） | 已实现: 默认开：多选 / 复选切换后清空搜索词并回到完整树（展开集恢复到搜索前的状态并展开本次勾选节点）；`WithTreeSelectAutoClearSearch(false)` 关闭 | P1 | 已落地 |
| TS10 | 展开控制 | `treeDefaultExpandAll` / `treeDefaultExpandedKeys` / 受控 `treeExpandedKeys` / `onTreeExpand(expandedKeys)` | 已实现: `WithTreeSelectDefaultExpandAll()` / `WithTreeSelectDefaultExpandedKeys(...)`；运行时 `Expand(v) / Collapse(v) / IsExpanded(v) / ExpandedKeys() / ExpandAll() / CollapseAll()`（弹层开着时原地重排并保持锚定）；`OnExpand(keys)` 只在用户点 chevron / 双击 / 键盘展开时回调，程序化与搜索引起的展开不回调；打开弹层时自动展开已选节点的祖先（选中项可见），单选 item 对位不做 | P0 | 已落地 |
| TS11 | 动态加载 `loadData` / `treeLoadedKeys` | 点击展开未加载节点 → switcher 显示 loading → 回调写入 children 并展开；**过滤时不调用**；`treeLoadedKeys` 受控已加载集合 | 已实现: `TreeNode.IsLeaf` + `WithTreeSelectLoadData(fn(node, done))`：无 `Children` 且非 `IsLeaf` 的节点视为待加载，展开箭头处点击后换成旋转图标（`xui.Spin`），`done(children)` 可跨 goroutine（经 `xc.Auto` 回 UI 线程），空结果转叶子；已加载数据跨开合保留；复选级联下未加载分支不算"全选"（父级保持半选），勾选未加载节点先加载再完成勾选；搜索中不触发加载（未加载节点按叶子匹配）；受控 `treeLoadedKeys` 不做（加载结果直接写回 `TreeNode.Children`） | P2 | 已落地 |
| TS12 | 清除 `allowClear` | 有值时悬停 / 聚焦显示 ×，点击清空触发 `onChange` 与 `onClear` | 已实现: `WithTreeSelectClear()`（默认关，同 antd；不传参数 = 开）+ `OnClear`；有值且悬停触发区或键盘聚焦时右侧箭头切为 ×，点击清空不展开弹层，焦点留在触发区 | P1 | 已落地 |
| TS13 | 占位 / 前后缀 / 后缀图标 | `placeholder`、`prefix`、`suffixIcon`、`switcherIcon` | 已实现: `WithTreeSelectPlaceholder` / `WithTreeSelectPrefixIcon / PrefixText / SuffixIcon / SuffixText`（宽度量算 / 文字截断 / chips 可用宽 / Edit 位置都扣除前后缀）；`switcherIcon` 固定 lucide chevron（收起朝右 / 展开朝下），不开放 | P1 | 已落地 |
| TS14 | 定位与宽度 | `placement` 四角（默认 bottomLeft）；`popupMatchSelectWidth` 默认同宽；`listHeight` 256 | 已实现: `WithTreeSelectSide / Align / SideOffset / AlignOffset`（默认 bottom + start + 4，放不下翻转并夹进工作区）；宽 = max(触发区宽, 192) 或 `WithTreeSelectPopupWidth`；高上限 320 超出滚动；展开 / 收起 / 过滤后弹层变高变矮并保持锚定（上方翻出时贴回触发区）；不做 Select 的 item-aligned（弹层高度随展开变化，对位会漂） | P0 | 已落地 |
| TS15 | 尺寸 / 校验 / 禁用 / 只读 / Field | `size` 三档、`status: error \| warning`、`disabled`、Form 集成 | 已实现: 只取 default 32 / sm 28、`aria-invalid` → destructive 边框 + 红环、禁用（整组 50% 预混且不可聚焦 / 开层）、只读（可展开浏览，选中 / 勾选 / 移除 chip 不生效）、`FieldValue / SetFieldState / FieldDisabled`；warning 不搬 | P0 | 已落地 |
| TS16 | 回调 | `onChange(value, label, extra)`、`onSelect`、`onTreeExpand`、`onDropdownVisibleChange`、`onSearch`、`onPopupScroll` | 已实现: `OnChange(nodes, values)`（单选 0 / 1 个、清除为空，多选 / 复选回传全量快照）、`OnSelect(node, selected)`、`OnExpand(keys)`、`OnOpenChange(open)`、`OnSearch(query)`、`OnClear`、`OnFocus / OnBlur`（逻辑焦点）、`OnActive(node)`（高亮变化）；`onPopupScroll` 不做（ScrollArea 自带滚动） | P1 | 已落地 |
| TS17 | 键盘与焦点方法 | 树键盘 ↑↓ / ←→ / Enter / Space / Esc / Home·End；`focus()` / `blur()` | 已实现: 触发区 / 搜索 Edit 的键盘挂宿主窗口级 `AddEvent_KeyDown`（方向键不被框架拿去切焦点），弹层打开时非搜索形态走弹层 `OnKeyDown` 钩子、搜索形态走 Edit：↑↓ 移动高亮（跳过禁用 / 超限）、← 收起或回父级、→ 展开或进首个子级、Home/End 首末、Enter/Space 选中 / 切换勾选 / 展开不可选节点、Esc 关闭（搜索词非空先清词）、Backspace 删末尾 chip、Tab 离开关闭；非搜索形态可打印字符 typeahead（750ms 前缀）；`Focus / Blur`；高亮行滚进视口 | P1 | 已落地 |
| TS18 | 视觉与样式钩子 | `variant`、`size` 三档、`treeLine`、`treeIcon`、`classNames / styles`、`dropdownStyle`、`popupClassName` | 不做: 统一走 shadcn 触发区壳体与 `popoverPanel` 卡片，尺寸只保留两档，不画连接线，节点图标用 `TreeNode.Icon` 数据表达；不开放形态变体 / DOM 语义类 / 行内样式钩子 | P2 | 不做 |
| TS19 | 自定义渲染 | `treeTitleRender`、`tagRender`、`maxTagPlaceholder`、`dropdownRender`、函数形态 `switcherIcon` | 不做: 节点只接受数据（可选 `Icon`），触发区文字用 `WithTreeSelectDisplayText`（字符串口径），chip 文字用 `MaxTagTextLength` 截断；不支持任意节点渲染 / 扩展弹层内容 | P2 | 不做 |
| TS20 | 虚拟滚动 / React DOM 专属 / 旧写法 | `virtual`、`listHeight`、`getPopupContainer`、`onPopupScroll`、`fieldNames`、`treeDataSimpleMode`、`labelInValue`、`popupClassName`、受控 `open / searchValue / treeExpandedKeys / treeLoadedKeys` | 不做: 弹层用 ScrollArea 按展开集全量建行（高上限 320）；Go 结构体字段固定；回调直接回传 `*TreeNode`（天然覆盖 `labelInValue`）；受控值用 `ExpandedKeys / SearchValue / IsOpen` 读取 + 程序化方法写入替代 | P2 | 不做 |

### 19.3 不搬

- **antd 视觉与 token**：`#1677ff` 聚焦边、`#e6f4ff` 选中底 / 600 字重、24 条目高、`large / middle / small` 三档、`filled / borderless / underlined` 形态、`treeLine` 连接线、warning 配色 —— 全部换成 shadcn 令牌与既有自绘几何（触发区 = Input / Select 壳体，弹层 = `popoverPanel` + `ScrollArea`，行 = Select / ComboboxItem 口径 + 缩进 + chevron，复选框 = Cascader 口径，chips = Select / Cascader 口径）。
- **形态变体 `variant`、尺寸 large / small、`treeLine`、`treeIcon`、`switcherIcon`**：只保留 default 32 / sm 28；弹层不画缩进参考线（行高 28 且带复选框，参考线会与复选框打架；参考线在 `tree` 组件里）；chevron 固定 lucide，节点图标走数据字段。
- **`status: warning`**：shadcn 只有 destructive（`aria-invalid`），只取 error → invalid。
- **虚拟滚动 `virtual` / `listHeight`**：弹层按当前展开集全量建行，高上限 320；超大树请展开后再选或做服务端过滤（`WithTreeSelectFilterOff` + `OnSearch` + `SetNodes`）。
- **自定义渲染 `treeTitleRender / tagRender / maxTagPlaceholder / dropdownRender`**：只接受 `TreeNode` 数据与字符串文案。
- **`classNames / styles` / Semantic DOM / `dropdownStyle` / `popupClassName` / `getPopupContainer` / `onPopupScroll`**：外观统一走主题令牌，无 DOM 容器 / 合成事件对象。
- **`fieldNames` / `treeDataSimpleMode` / `labelInValue` / JSX `TreeNode` 子元素**：Go 侧一律 `[]*TreeNode` 数据驱动，字段名固定为 `Value / Title / Icon / Children / Disabled / DisableCheckbox / Unselectable / IsLeaf`；回调直接给 `*TreeNode`。
- **受控 `open / searchValue / treeExpandedKeys / treeLoadedKeys` / `defaultOpen`**：用 `IsOpen / SearchValue / ExpandedKeys` 读取 + `Open / Close / Expand / Collapse` 写入替代（同其它弹层组件口径）。
- **`checkable: false`（单节点不出复选框）**：聚合口径要跨层穿透，复杂度不值；用 `DisableCheckbox`（复选框置灰、不参与聚合）表达。
- **节点级 `loading` / `icon` ReactNode**：加载态固定旋转 `loader-circle`，图标只接受 lucide path / 常量。

### 19.4 shadcn 映射

shadcn 没有官方 tree / tree-select；以下按本库 `select`（触发区 / 搜索 / chips）+ `cascader`（复选框三态 / chips 回填）+ `tree`（缩进 / chevron 语义）的既有口径组合。

```
┌──────────────────────────────────────────────────┐
│ [前缀] [芯片A ×] [芯片B ×]  搜索词…          ×  ⌄ │  ← 触发区: Input 壳体 + chips + 清除 / 箭头
└──────────────────────────────────────────────────┘
              ┌────────────────────────────────────┐
              │ ˅ ☐ 浙江                           │  ← 行 28 高: chevron 槽 16 + 复选框 16 + 标题
              │     › ☐ 杭州                       │     缩进 16/级; 叶子留空槽位, 标题全树对齐
              │       ● 西湖                     ✓ │  ← 单选已选右侧 Check(复选模式不画)
              │ ˅ ☒ 江苏                           │  ← 全选 primary 底 + 勾
              │     › ▣ 南京                       │  ← 半选 primary 底 + 减号
              │       ◌ 苏州                       │  ← 未选空心(暗色 input/30 底)
              │     …                              │
              │             没有找到结果。           │  ← 空态 40 高居中 muted
              └────────────────────────────────────┘
```

| 部位 | 规格 |
|---|---|
| 触发区 | 同 Select：rounded-lg（sm = `min(--radius-md,10)`）、border-input、bg Card、焦点环 `FocusFrameCorners` / 搜索形态聚焦即显示、invalid = destructive 边框 + 红环、disabled 整组 50% 预混、暗色悬停加深；左侧 pl-10 + 可选前缀图标 16 / 前缀文字；右侧默认 chevron-down 16px muted（可被 suffix / 清除 × 替换）；单选显示已选节点 Title（+ 可选节点图标 16），未选显示占位符 |
| chips | 同 Select / Cascader：高 21、`rounded-sm`、`text-xs`、`bg-muted`（暗色抬亮 8% 前景）、左右 px-6、× 12px 半透明悬停到全色、命中块 16px、间距 4、容器左内距 4；超出 `MaxTagCount` 或放不下折叠 `+N`；`MaxTagTextLength` 截断加 `…`；搜索形态给 Edit 预留约 56px |
| 搜索输入 | 触发区上一层透明原生 Edit（无边框 / 背景 / 焦点框），同 Select：单选空搜索词时画已选节点、Edit 左缘排在图标与文字后；多选有 chips 时排在末枚 chip 后；弹层非激活（`newPopoverPanelEx(..., false)`）不抢 Edit 焦点 |
| 弹层 | 复用 `popoverPanel`：bg-popover、rounded-lg、foreground/10 ring、shadow-md、四周 p-1；宽 `max(触发区宽, 192)` 或固定；高上限 320，超出 ScrollArea 滚动；展开 / 收起 / 过滤后 `resize` + `Relocate` 保持锚定 |
| 树行 | 行 28 高（同 Select 条目）；左侧 `6 + depth×16` 起：chevron 槽 16（有子节点画 lucide chevron，收起朝右 / 展开朝下，muted；待加载且加载中画旋转 loader；叶子留空槽位）；复选模式下 chevron 后 4 间距 + 16px 复选框（Cascader 三态口径）；再 4 间距 + 可选节点图标 16 + 6 + 标题 text-sm `PopoverForeground`；单选 / 普通多选已选右侧 `Check`（Right-24..Right-8，同 Select）；禁用文字与图标 50% 预混 |
| 行高亮 | 高亮（键盘 / 悬停搬运）`bg-accent`（`Accent.ScaleAlpha` 随 `xui.Hover` 过渡，圆角 `RadiusSm`），同 Select 条目；禁用 / 超限行不高亮；悬停 chevron / 复选框不改变行高亮 |
| 空态 / 装饰 | 空态行 40 高居中 muted；所有行都是普通 Element 并关闭焦点三件套（`EnableFocus(false)` + `EnableDrawFocus(false)` + `EnableSwitchFocus(false)`，行本身要收点击所以不开 MouseThrough），高亮由组件状态驱动 |

### 19.5 建议 API

```go
// treeselect_model.go(随 tree-select 下发)
type TreeNode struct {
    Value           string
    Title           string
    Icon            string // 可选 16px 前置图标(icons 常量 / path)
    Children        []*TreeNode
    Disabled        bool // 整节点禁用: 不可选 / 不可勾 / 复选框置灰
    DisableCheckbox bool // 只禁复选框(单选标题仍可选) ≈ disableCheckbox
    Unselectable    bool // 标题不可选, 只能展开 ≈ selectable: false
    IsLeaf          bool // 动态加载: 显式叶子; 无 Children 且非 IsLeaf = 待加载
}

type TreeSelectShowStrategy int32   // TreeSelectShowParent(默认) / TreeSelectShowChild / TreeSelectShowAll
type TreeSelectExpandAction int32   // TreeSelectExpandNone(默认) / TreeSelectExpandClick / TreeSelectExpandDoubleClick

type TreeSelectOption func(*TreeSelect)

// 数据 / 值 / 显示
WithTreeSelectNodes(nodes []*TreeNode)
WithTreeSelectValue(v string)
WithTreeSelectValues(vs ...string)
WithTreeSelectPlaceholder(s string)
WithTreeSelectDisplayText(fn func(node *TreeNode) string) // 触发区文字(≈ treeNodeLabelProp / labelRender)

// 多选 / 复选
WithTreeSelectMultiple()            // 节点互不关联的多选(无复选框)
WithTreeSelectCheckable()           // 复选框 + 父子级联(隐含多选)
WithTreeSelectCheckStrictly()       // 复选框 + 父子不关联
WithTreeSelectShowParent() / WithTreeSelectShowChild() / WithTreeSelectShowAll() // chips 回填策略
WithTreeSelectMaxCount(n int)
WithTreeSelectMaxTagCount(n int)
WithTreeSelectMaxTagTextLength(n int)

// 搜索
WithTreeSelectSearch(on ...bool)    // 默认: 单选关、多选 / 复选开; 显式 false 关闭
WithTreeSelectFilter(fn func(input string, node *TreeNode) bool)
WithTreeSelectFilterOff()
WithTreeSelectFilterProp(props ...string) // "title" / "value", 默认两字段都匹配
WithTreeSelectNotFound(s string)    // 空态文案, 默认 "没有找到结果。"
WithTreeSelectAutoClearSearch(on bool) // 默认 true

// 展开 / 加载
WithTreeSelectDefaultExpandAll()
WithTreeSelectDefaultExpandedKeys(keys ...string)
WithTreeSelectExpandAction(a TreeSelectExpandAction)
WithTreeSelectLoadData(fn func(node *TreeNode, done func([]*TreeNode))) // done 可跨 goroutine

// 外观 / 状态 / 定位
WithTreeSelectSize(s SelectSize)    // 32 / sm 28
WithTreeSelectInvalid()
WithTreeSelectDisabled()
WithTreeSelectReadOnly()
WithTreeSelectClear(on ...bool)     // 默认关, 不传 = 开
WithTreeSelectPrefixIcon(icon string) / WithTreeSelectPrefixText(s string)
WithTreeSelectSuffixIcon(icon string) / WithTreeSelectSuffixText(s string)
WithTreeSelectSide(PopoverSide) / WithTreeSelectAlign(PopoverAlign)
WithTreeSelectSideOffset(px int32) / WithTreeSelectAlignOffset(px int32)
WithTreeSelectPopupWidth(px int32)

// 回调
WithTreeSelectOnChange(fn func(nodes []*TreeNode, values []string))
WithTreeSelectOnSelect(fn func(node *TreeNode, selected bool))
WithTreeSelectOnClear(fn func())
WithTreeSelectOnSearch(fn func(query string))
WithTreeSelectOnExpand(fn func(keys []string))
WithTreeSelectOnOpenChange(fn func(open bool))
WithTreeSelectOnFocus(fn func()) / WithTreeSelectOnBlur(fn func())
WithTreeSelectOnActive(fn func(node *TreeNode))

func NewTreeSelect(x, y, cx, cy int32, hParent int, opts ...TreeSelectOption) *TreeSelect

TreeSelect:
  // 值
  Value() string                      // 单选值; 多选返回首个
  Values() []string                   // 单选 0/1 个; 普通多选按选择顺序; 复选按树序
  Selected() (*TreeNode, bool)
  SelectedNodes() []*TreeNode
  SetValue(v string) *TreeSelect
  SetValues(vs ...string) *TreeSelect
  SearchValue() string
  // 数据 / 状态
  Nodes() []*TreeNode
  SetNodes(nodes []*TreeNode) *TreeSelect
  SetPlaceholder(s string)
  SetDisplayText(fn func(node *TreeNode) string) *TreeSelect
  SetInvalid(bool) *TreeSelect / Invalid() bool
  SetDisabled(bool) *TreeSelect / Disabled() bool
  SetReadOnly(bool) *TreeSelect / ReadOnly() bool
  SetMaxCount(n int) *TreeSelect
  FitWidth() *TreeSelect
  // 展开
  Expand(v string) *TreeSelect / Collapse(v string) *TreeSelect / IsExpanded(v string) bool
  ExpandedKeys() []string / ExpandAll() *TreeSelect / CollapseAll() *TreeSelect
  // 开合 / 焦点 / 滚动
  Open() *TreeSelect / Close() *TreeSelect / IsOpen() bool
  Focus() *TreeSelect / Blur() *TreeSelect
  ScrollTo(v string) *TreeSelect      // 把节点滚进视口(未展开会先展开祖先)
  // 回调注册(运行时可追加)
  OnChange(fn func(nodes []*TreeNode, values []string)) *TreeSelect
  OnSelect(fn func(node *TreeNode, selected bool)) *TreeSelect
  OnClear(fn func()) *TreeSelect
  OnSearch(fn func(string)) *TreeSelect
  OnExpand(fn func(keys []string)) *TreeSelect
  OnOpenChange(fn func(bool)) *TreeSelect
  OnFocus(fn func()) *TreeSelect / OnBlur(fn func()) *TreeSelect
  OnActive(fn func(node *TreeNode)) *TreeSelect
  // Field
  FieldValue() string / SetFieldState(invalid, disabled bool) / FieldDisabled() bool
  // 继承 widget.Button 的 Handle / SetFocus 等
```

### 19.6 交互与键盘

- **值模型**：单选 `value`（节点 `Value`）；普通多选有序 `values`（按选择顺序）；复选级联内部维护全树勾选表（父节点在全部可选子节点勾选时也为勾选），对外值 = 已选**叶子**集合（树序）；`ShowParent / ShowChild / ShowAll` 只改触发区 chips 回填（默认 `ShowParent`，同 Cascader）；strictly 维护独立勾选表，值 = 已勾选节点集合（树序）。程序化 `SetValue / SetValues / SetNodes / Expand* / Set*` 不触发任何回调；`SetNodes` 替换数据时丢弃数据里不存在的值并重算展开集 / 勾选表。
- **回调顺序**：单选选中 → `OnSelect(node, true) → OnChange([node], [value])`；清除 → `OnChange(nil, nil) → OnClear()`；普通多选选中 → `OnSelect(node, true) → OnChange(全部)`，取消 / 移除 chip / 退格 → `OnSelect(node, false) → OnChange(全部)`；复选切换 → `OnSelect(node, bool) → OnChange(全部)`（级联导致的后代变化不逐条回调）；展开 → `OnExpand(keys)`（仅用户操作）。
- **打开 / 定位**：点触发区 / ↓ / Enter / 空格打开（弹层最近 250ms 内关闭时点击不重开）；打开时展开已选节点的祖先，高亮落在已选节点（单选 / 首个已选）否则首行，并滚进视口；弹层按 side/align/offset 常规锚定（默认 bottom + start + 4），放不下翻转、夹进工作区；展开 / 收起 / 过滤后弹层变高变矮并保持锚定。
- **单选**：点标题（非 chevron 区）选中并关闭，焦点留在触发区；`ExpandActionClick` 下有子节点的标题点击只展开 / 收起，叶子才选中；`ExpandActionDoubleClick` 下单击选中、双击（500ms 内同一节点）展开 / 收起（单选会在首次点击关闭，实际只对多选有意义，同 antd）；`Unselectable` 节点标题点击只展开。点 chevron 展开 / 收起（待加载节点触发 `LoadData`）。
- **普通多选**：点标题切换选中、弹层保持打开；行右侧 Check 标出全部已选；`maxCount` 达上限后未选项按禁用态渲染、不可点、键盘跳过。
- **复选**：点复选框或标题切换；父勾选级联全部可选后代（`Disabled / DisableCheckbox` 不参与），子项变化回算祖先三态；无可选叶子的父级复选框置灰不可点；`strictly` 下每个节点独立；`maxCount` 按叶子计数（strictly 按节点数），达到上限后不可再勾的节点置灰、勾选父级会超限时整次不生效；未加载节点勾选先加载再按结果勾选；弹层保持打开。
- **搜索**：触发区透明原生 Edit，键入触发 `OnSearch` 并过滤：保留命中节点及其祖先、全部展开；禁用节点不命中；被过滤隐藏的已选值保留；无匹配显示空态行且弹层不关；清词后恢复搜索前的展开集。默认匹配 `Title` 与 `Value`（不区分大小写包含），可限定字段 / 自定义 / 关闭；搜索中不触发 `LoadData`。`autoClearSearchValue`（默认开）下多选 / 复选切换后清空搜索词并回到完整树（展开集包含本次勾选节点）。关闭弹层时清空搜索词并还原触发区显示。
- **清除 / 前后缀**：`allowClear` 下有值且触发区悬停或键盘聚焦时右侧箭头切成 ×，点击清空（不展开弹层，焦点留在触发区 / 搜索 Edit）；prefix / suffix 同 Select（整块触发区仍可点击开合）。
- **键盘与焦点**：弹层关闭时触发区 / Edit 聚焦：↑↓ / Enter / Space 打开，Esc 无操作，Backspace 删末尾 chip；弹层打开时：↑↓ 移动高亮（跳过禁用 / 超限）、Home/End 首末、← 收起当前节点（已收起或叶子则移到父节点）、→ 展开当前节点（已展开则移到首个子节点）、Enter/Space 选中 / 切换勾选 / 展开不可选节点、Esc 关闭（搜索词非空先清词）、Backspace 删末尾 chip、Tab 离开关闭；非搜索形态可打印字符 typeahead（750ms 前缀，跳过禁用）；高亮行滚进视口。`OnFocus / OnBlur` 按逻辑焦点通知（弹层打开不算失焦）。
- **禁用 / 只读 / 校验 / Field**：禁用整组灰且不可聚焦 / 开层（搜索 Edit 同步禁用）；只读可展开浏览、可搜索过滤，不落值不回调；invalid 红边红环；`FieldValue()` 单选返回值、多选返回逗号连接的非空值串。

### 19.7 落地批次

1. **批次 A(P0 核心, 已落地)** — TS1 / TS2 / TS3 / TS4 / TS8 / TS10 / TS14 / TS15: 树数据与值模型、单选、普通多选、复选级联与三态、chips 回填策略、搜索过滤（保留祖先 + 全展开）、展开控制、定位与变高、尺寸 / 校验 / 禁用 / 只读 / Field。
2. **批次 B(P1 增强, 已落地)** — TS5 / TS6 / TS7 / TS9 / TS12 / TS13 / TS16 / TS17: strictly、maxCount、maxTagCount / maxTagTextLength、autoClearSearchValue、allowClear、前后缀、全部回调、键盘补齐与焦点方法。
3. **批次 C(P2 动态加载, 已落地)** — TS11: `LoadData` + `IsLeaf` + 行尾旋转图标 + 空回调转叶子 + 复选联动 + 搜索互斥。
4. 其余按 19.3 不搬（TS18–TS20）。每批落地后: 更新本表状态 → `已落地`, 完成记录进 [CHANGELOG.md](../CHANGELOG.md); 不写日期。

### 19.8 实现前探针验证

- **弹层行用普通 Element + 组件状态高亮（不用可聚焦 Button）**：非搜索形态弹层激活但没有可聚焦元素时，`panel.OnKeyDown` 是否仍收到方向键 / Enter / Esc（窗口级 KeyDown 在无焦点元素时的派发）；焦点回到宿主后触发区仍是 xcgui 焦点元素（Esc / 选中后 `Focus()` 不乱跳）。
- **展开 / 收起重建行**：销毁旧行元素重建 + `AdjustLayout` + `panel.resize` + `Relocate`，弹层在下方 / 上方（翻出）两种摆放下都不闪、不跳位；高亮按 `*TreeNode` 身份恢复；滚动位在展开时保持。
- **复选三态与 Cascader 像素一致**：16px 圆角 4、primary 底 + 勾 / 减号、空心 input 描边（暗色 input/30 底）；禁用 / 禁复选框置灰；与 chevron 槽、标题不重叠（缩进 `6 + depth×16`）。
- **搜索过滤树**：命中节点的祖先保留且全部展开；清词恢复搜索前展开集；过滤后弹层变矮 / 变高并保持锚定；空态 40 高；Edit 光标不压图标 / 文字（同 Select 的矩形推导）。
- **chips 回填策略**：`ShowParent` 全选父级收敛、`ShowChild` 逐叶子、`ShowAll` 父子都列；`MaxTagTextLength` 截断；`+N` 折叠；× 移除触发级联取消。
- **150% DPI 亮 / 暗主题**：触发区、行缩进、chevron / 复选框 / 图标 / Check 位置、chips、空态、清除 ×、前后缀无重叠 / 截断；弹层开着切主题重绘正常。

**实测(已落地)**: 弹层行全部用普通 Element(关焦点三件套), 非搜索形态弹层激活后 `panel.OnKeyDown` 直接收到 ↓↓→↓ / Enter / Esc(与 TimePicker 列表同一机制), 选中后焦点回到触发区; 展开 / 收起走"销毁旧行重建 + `resize` + `Relocate`", 弹层在下方锚定时顶边不动、只向下长高, 高亮按 `*TreeNode` 身份恢复; 搜索态过滤树全部展开且 chevron 不响应, 清词后恢复搜索前的展开集(含搜索中勾选的节点祖先); 复选三态与 Cascader 同口径。单测揪出并修掉两处真 bug: ① 禁用父节点下的子节点只看自身 `Disabled` 标志, 禁用子树照常可选 / 可勾 → 改为沿祖先链判定"有效禁用"; ② 半选 / 未选父级补齐勾选时绕过 `maxCount` → 在级联分支里按新增叶子数夹取(取消总是允许); 另修掉复选模式 `WithTreeSelectValues` 初始值只存进普通多选的 `values`、没进勾选表(触发区显示占位符而不是 chips)的问题, 三者都补了回归用例。demo 表单8 实机(亮 / 暗双主题, 150% DPI): 单选展开 / 选中关闭 / 触发区图标 + 文字、打开时自动展开已选祖先并右侧 Check、复选级联(勾 `src/hooks` → `src` 全选、chips 收敛为 `src`; 取消叶子 → 父级半选、ShowParent 逐到叶子)、ShowChild 折叠 `+3` / ShowAll / strictly / maxCount 初始 chips、搜索 `tsx` 保留祖先并全部展开(禁用子树不出现、被过滤隐藏的已选 chips 保留)、Enter 切换后 autoClearSearch 回到完整树、非搜索键盘 ↓↓→↓ Enter 选中 `docs/guide`、ExpandActionClick 点文件夹标题只展开不选中、动态加载两级(模块 A → a-sub → a-sub-1.ts, 跨开合保留; 模块 C 空回调转叶子后 chevron 消失)、`OnExpand` / `OnChange` / `OnSearch` 状态行、Field 必填空值失败(标签变红 + 控件红环 + 错误文案)→ 勾选后通过。像素测量(暗色, 物理像素 / 150%): 行高 42 = 28.0 逻辑、行距 42、复选框 24×24 = 16.0 逻辑、每级缩进 24 = 16 逻辑、高亮底 `Accent(38,38,38)` 压 `Popover(22,22,22)`。清除钮用探针以真实鼠标事件验证(先悬停再点 ×, 含"跳到 × 立刻点击"的节奏): Select 与 TreeSelect 并排都清空且不开层 —— MCP 点击工具在 demo 里点 × 会落到开层路径, 是工具的落点 / 事件序列问题, 不是组件问题。落地后补修两处: ① 暗色禁用态画成浅灰饼 —— 禁用底色写成 `Input.WithAlpha(128)`, 覆盖了暗色 input 令牌自身的"白 15%"(DESIGN 8.61 的老坑), 改成底色保持 Card、边框 `ScaleAlpha(0.5)` 后像素为底 (23,23,23) / 边框 (40,40,40) / 文字 (136,136,136), 亮色与 Select 同口径; ② 展开 / 收起时弹层整体闪一帧、透出背后页面文字 —— 连拍探针(约 4ms/帧)抓到"窗口已改成新高度、只有个别行画出、其余透明"的帧, 根因是逐行 `Redraw(true)` 在刚 resize 的窗口缓冲上提交局部帧(DESIGN 8.253), 行重绘改延迟、重建后对整个弹层窗口 `Redraw(true)` 一次后 20 + 20 次零露底(指标只比对背后页面的文字像素: 暗色下弹层底色与页面底色同色, 拿"像素相等"判会把完整帧也算成露底); ③ 重建后项高亮闪烁 —— 行高亮用 `xui.Hover(hEle, lit)` 按元素句柄登记过渡, 行每次重建都是新句柄, 第一次以"亮"出现就从 0 淡入(150ms), 且重建清掉 `hoverIdx` 后光标压着的那行悬停回不来(DESIGN 8.254); 改按行下标 `HoverItem` 登记, 重建完成、整窗重绘前 `SnapHoverItem` 钉到当前状态, 悬停行与 active 一样按节点身份跨重建保留(不按光标位置重算 —— 弯路版多除了一次 DPI 缩放, 光标在 src 却把 README 点亮), `Open` 显示前也钉一遍; 连拍量 src 行高亮亮度: 修复前展开 6/6、收起 6/6 掉到 23 再淡回, 修复后 8 + 8 次全程 38.0, 逐帧统计任何帧都只有 src 一行亮, 悬停行间切换仍是约 160ms 交叉淡变, 露底复测 0/12。

### 19.9 验收要点

- 批次 A / B / C 全部落地: 19.2 各 TS 状态与 19.8 验证项一致；`go test ./...` / `go vet ./...` / `go build ./...` 全绿；`registry.json` 登记 `tree-select`（kebab-case）闭包含 `treeselect.go / treeselect_model.go / select_model.go / popup.go / scrollarea.go / scrollbar.go / textopt.go`，临时项目 `add tree-select` 与 `add --all` 后 `go build ./ui` 通过。
- 单测 `components/treeselect_test.go` 覆盖: 全树索引与重复值、展开集拍平（祖先未展开不可见）、过滤保留祖先 / 禁用不命中 / 字段限定 / 自定义 / 关闭、复选级联（父勾 → 后代、子取消 → 父半选、禁用不参与聚合、无可选叶子的父置灰）、值 = 叶子集合与 `SetValues` 传父级展开为叶子、strictly 独立、回填策略三档、maxCount 计数、`MaxTagTextLength` 截断、`IsLeaf` / 待加载判定。
- demo 新增「表单8 树选择」页: 单选（基本 / 默认展开 / ExpandActionClick / 只选叶子）、普通多选、复选级联（三态 / ShowParent·ShowChild·ShowAll / maxCount / chips 移除退格）、搜索（默认 / 字段 / 自定义 / 空态）、strictly、动态加载、尺寸与状态（sm / 禁用 / invalid / 只读）、清除 / 前后缀、Field 必填；150% DPI 实机点验（亮 / 暗主题，颜色均走令牌）。
- 边界口径: 形态变体 / large·small / treeLine / 自定义渲染 / 虚拟滚动 / React DOM 属性 / 旧写法均不做（19.3），结论与 19.2 一致。
- 文档同步: [DESIGN.md](../DESIGN.md) 组件表 + 语义汇总 + 组件 API + 已知差异、[README.md](../../README.md) 组件表、[CHANGELOG.md](../CHANGELOG.md) 完成记录、[ANTD-AUDIT.md](../ANTD-AUDIT.md) 组件清单第 19 项、[HANDOFF.md](../HANDOFF.md) 组件覆盖与页面序号。
- 回归与分发: `components/treeselect.go` / `components/treeselect_model.go` / `components/treeselect_test.go` / `demo/form8page.go` / `demo/main.go`; 临时项目 `add tree-select` 与 `add --all` 后 `go build ./ui` 均通过。
