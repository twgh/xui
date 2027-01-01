> 台账索引: [ANTD-AUDIT.md](../ANTD-AUDIT.md)

## 十七、Select

### 17.1 结论

antd Select 的价值是**可搜索/可多选的下拉选择器**：单选只是默认形态，核心增量在 `mode=multiple / tags`（多值 chips、点击切换、退格删末尾、最大可选数与折叠 `+N`）、`showSearch`（触发区可输入、`filterOption / optionFilterProp / filterSort / onSearch` 过滤排序、无匹配空态）、标签模式自由创建与 `tokenSeparators` 自动分词、`allowClear` 清除、`loading` 加载图标、`prefix / suffix` 前后缀、`placement` 定位、`focus / blur / scrollTo` 方法与 `onFocus / onBlur / onActive / onSelect / onDeselect / onClear` 回调。视觉全部不搬（antd 蓝框、`#e6f4ff` 选中底、600 字重、32 条目高、`large / small` 尺寸、`outlined / filled / borderless / underlined` 形态、warning 配色）。

本库已有 `select`（单选核心：条目/分组/图标/禁用/只读/校验/Field/item-aligned 定位/键入跳转/悬停高亮开关），本次在其上补齐多选、标签、搜索过滤、清除、加载、前后缀、焦点方法与标签分词；观感保持 shadcn Select / Combobox 口径（trigger 同 Input 壳体，弹层 `popoverPanel` + `ScrollArea`，条目 28 高 `ComboboxItem` 风格，chips 同 Cascader / Combobox 的 `bg-muted + rounded-sm + text-xs`），搜索输入由触发区上一枚透明原生 Edit 承载（输入法 / 选区 / 粘贴原生），弹层非激活不抢焦点。明确不做：`mode` 之外的形态变体 `variant`、`size` 的 large / small 两档、`status: warning`、`virtual` 虚拟滚动、`optionRender / popupRender / tagRender`（以及自定义 ReactNode label）、`classNames / styles` 与 Semantic DOM、`getPopupContainer` / `onPopupScroll` / `onInputKeyDown` / `defaultOpen` / `open` 受控等 React/DOM 专属属性、`fieldNames` 与 JSX `Option / OptGroup` 旧写法、`labelInValue`（Go 回调直接回传完整 `SelectItem`）。

### 17.2 特性汲取表

| 编号 | 特性 | antd 语义 | 本库处理 | 优先级 | 状态 |
|---|---|---|---|---|---|
| SEL1 | 单选核心与数据选项 | `options: {label, value, disabled}[]` 或 JSX Option，支持 `OptGroup` 分组、`placeholder`、选中项展示与勾选 | 已实现: `SelectItem{Value,Text,Icon,Disabled}` + `SelectGroup{Label,Items}`, 弹层条目 28 高(图标/禁用/分组标签 24/分隔线)、选中右侧 Check、触发区 placeholder 与前置条目图标；条目 `Text` 为空回落 `Value` | P0 | 已落地 |
| SEL2 | 受控值与回调 | `value / defaultValue`、`onChange(value, option)`、`labelInValue`、`onSelect` | 已实现: `WithSelectValue` / `WithSelectValues`(初始值)、`Value() / Values() / SetValue / SetValues`(程序化不回调)；`OnChange(item)` 回传完整条目(天然覆盖 `labelInValue`), 新增 `OnChangeItems(items)` 回传当前全部选中快照、`OnSelect(item)` / `OnDeselect(item)`；`Selected() / SelectedItems()` 读取条目 | P0 | 已落地 |
| SEL3 | 多选 `mode="multiple"` | 多值数组；弹层点击切换选中并保持打开，选中项显示勾；`onDeselect`；`maxCount` 超限后未选项禁止选中；`maxTagCount` 折叠与 `+N`；退格删除最后一个 | 已实现: `WithSelectMultiple()`；`Values()` 按选择顺序；点击/Enter/Space 切换且弹层保持打开，点击已选项取消；行右侧 Check 标记全部选中项；触发区 chips(可点 × 单个移除, 宽度不够或超过 `WithSelectMaxTagCount(n)` 折叠 `+N`, 搜索框为空且无搜索词时 Backspace 移除末尾)；`WithSelectMaxCount(n)` 达到上限后未选项按禁用态展示且不可选(已选项仍可取消)；`OnSelect / OnDeselect / OnChangeItems` | P0 | 已落地 |
| SEL4 | 可搜索 `showSearch` | 单选框默认关、多选/标签默认开；`filterOption`(bool/函数)、`optionFilterProp`(单字段/多字段)、`filterSort`、`onSearch`、`searchValue`；无匹配显示 `notFoundContent`(默认"暂无数据") | 已实现: `WithSelectSearch(on ...bool)`(单选默认关、多选/标签默认开, 显式 `false` 可关)；触发区透明原生 Edit 输入即过滤(输入法/粘贴原生，弹层非激活焦点留在输入框)；默认大小写不敏感包含匹配 `Text` 与 `Value` 两字段，`WithSelectOptionFilterProp("label"/"value",...)` 限定字段、`WithSelectFilter(fn)` 自定义、`WithSelectFilterOff()` 关闭内置过滤；`WithSelectFilterSort(fn(a,b,search) int)` 过滤后排序；`OnSearch(query)` 键入变化回调；过滤到 0 条显示空态行(高 40 居中 muted, `WithSelectNotFound` 可配默认"没有找到结果。")；多选/标签选中后按 antd 默认清空搜索词；`↑↓` 移动跳过禁用与超限项、Enter 选中、Esc 关闭并还原 | P0 | 已落地 |
| SEL5 | 标签 `mode="tags"` | 多选 + 可自由输入创建新标签；输入未匹配文本时可在下拉中创建；`onChange` 回传新标签 | 已实现: `WithSelectTags()`(隐含多选)；输入非空搜索词且没有完全同值的现有项时，下拉末尾出现同文本的新建行，点击或回车即创建为标签并选中(持久保留在后续下拉与回显里)；触发区与普通多选共用 chips / 折叠 / 移除 / 退格；无下拉时需回车创建的路径由新建行承载 | P1 | 已落地 |
| SEL6 | 自动分词 `tokenSeparators` | `mode="multiple"` / `tags` 下按分隔符或自定义分词函数把输入拆成多个 token 自动选中 / 创建 | 已实现: `WithSelectTokenSeparators(seps ...string)` 与 `WithSelectTokenize(fn func(input string) []string)`; 输入或粘贴含分隔符时按 token 拆分(匹配现有条目按 Label/Value 不区分大小写选中, 标签模式未匹配的创建标签), 随后清空搜索词 | P1 | 已落地 |
| SEL7 | 清除 `allowClear` | 有值时悬停/聚焦显示清除图标，点击清空，触发 `onChange` 与 `onClear`；`AllowClearConfig`(disabled/label/tabIndex/clearIcon) | 已实现: `WithSelectClear(on ...bool)`(默认关，不传 = 开) + `OnClear(func())`; 有值且悬停触发区或键盘聚焦时右侧箭头切换为 ×(24×24 命中区)，点击清空(单选 `OnChange(SelectItem{})` → `OnChangeItems(nil)` → `OnClear()`, 多选 `OnChangeItems(nil)` → `OnClear()`), 关闭弹层、焦点留在触发区(搜索形态留在 Edit)；`OnClear` 清除钮配置对象 / 自定义 clearIcon 不做 | P1 | 已落地 |
| SEL8 | 加载中 `loading` | `loading` 在触发区显示加载图标 | 已实现: `WithSelectLoading(on ...bool)` / `SetLoading(bool)` / `Loading()`; 触发区右侧显示 14px `loader-circle` 图标按墙钟旋转(`xui.Spin`), 可替代清除钮以外的后缀/箭头；清空加载态 / 销毁时显式停表 | P1 | 已落地 |
| SEL9 | 前后缀 `prefix / suffix` | `prefix` / `suffix` 自定义前后缀内容，`suffixIcon`、`showArrow` 旧属性 | 已实现: `WithSelectPrefixIcon(icon)` / `WithSelectPrefixText(s)` 画在内容左侧(16px 图标或 muted 文本 + 6 间距)；`WithSelectSuffixIcon(icon)` / `WithSelectSuffixText(s)` 替代默认 chevron-down(不响应单独点击，整块触发区仍开合)；宽度量算 / 文字截断 / chips 可用宽 / 搜索 Edit 位置都扣除前后缀 | P1 | 已落地 |
| SEL10 | 弹出位置与宽度 | `placement: bottomLeft / bottomRight / topLeft / topRight`(默认 bottomLeft)；`popupMatchSelectWidth` 默认同宽(最小宽保护) | 已实现: 不可搜索的单选默认 item-aligned(盖住触发区、选中项对位)，多选 / 标签 / 可搜索单选默认改为常规锚定下方起始对齐(搜索时触发区输入不被弹层盖住)，`WithSelectAlignItem(false)` 显式改常规锚定并用 `WithSelectSide / WithSelectAlign / WithSelectSideOffset / WithSelectAlignOffset` 表达四向与偏移；宽默认 `max(触发区宽, 144)`, `WithSelectPopupWidth(px)` 可固定宽；过滤/行数变化时弹层 resize 并保持打开侧重定位 | P0 | 已落地 |
| SEL11 | 尺寸 `size` | `large 40 / medium 32 / small 24` | 部分落地: 只保留 shadcn 两档 `SelectSizeDefault`(32) / `SelectSizeSm`(28, 圆角 `min(--radius-md, 10)`)，不搬 antd large / small 数值 | P2 | 不做(部分) |
| SEL12 | 校验状态 `status` | `error \| warning`；`disabled`；`readOnly`；Form 集成 | 已实现: `WithSelectInvalid` / `SetInvalid` 走 destructive 边框 + 红环；`disabled` 整组 50% 预混且不可聚焦/开层；`readOnly` 可开层浏览但选中不落值不改回调；`FieldValue / SetFieldState / FieldDisabled` 与 Field 级联；`warning` 不搬(只取 error → invalid) | P0 | 已落地 |
| SEL13 | 键盘与焦点方法 | `focus() / blur()` 方法；`onFocus / onBlur / onActive`；`onInputKeyDown` 透传；键盘 ↑↓ / Enter / Esc / Home / End | 已实现: `Focus() / Blur()` 方法；`OnFocus / OnBlur`(逻辑焦点: 弹层打开期间不误报失焦, 搜索形态跟随 Edit)；`OnActive(item)` 高亮项变化回调；`WithSelectDefaultActiveFirst(on bool)` 关掉默认高亮首项；键盘 ↑↓(跳过禁用/超限)、Home/End、Enter/Space(切换/选中/创建标签)、Esc(关闭并清搜索词、焦点留在触发区)、Backspace(多选移除末尾 chip)；搜索形态键盘由触发区 Edit 接收, Home/End 保留文本光标语义；`onInputKeyDown` 事件对象透传不做 | P1 | 已落地 |
| SEL14 | 滚动方法 `scrollTo` | `scrollTo(index)` / `scrollTo({index, align})` 滚到指定选项；`onPopupScroll` | 已实现: `ScrollTo(index int32)` 把可见选项中第 index 个(从 0 起, 跳过非条目行)滚到视口顶部；`onPopupScroll` 事件对象不做(ScrollArea 自带滚轮滚动) | P2 | 已落地 |
| SEL15 | 视觉与样式钩子 | `variant: outlined / filled / borderless / underlined`、`bordered`、`classNames / styles` 与 Semantic DOM、`popupClassName / rootClassName`、`dropdownStyle` | 不做: 统一走 shadcn 触发区壳体(bg + border-input + focus-visible 环 + invalid/destructive)与 popoverPanel 卡片；不开放形态变体、尺寸档与 DOM 语义类/行内样式钩子 | P2 | 不做 |
| SEL16 | 自定义渲染 | `optionRender`、`popupRender`、`tagRender`、`labelRender`、`dropdownRender`、`maxTagPlaceholder` 自定义节点 | 不做: 条目由组件自绘(图标 + 文字 + 勾), 只接受数据驱动的 `SelectItem` 与字符串空态；触发区文字可用 `WithSelectValueText`(字符串口径, ≈ labelRender)；不支持任意节点渲染 / 扩展弹层内容 | P2 | 不做 |
| SEL17 | 虚拟滚动与大数据 | `virtual` 默认开、`listHeight / listItemHeight` 内部属性 | 不做: 用 `ScrollArea` 全量建可见行, 弹层高上限 320(约 11 项)超出滚动；不引入虚拟列表 | P2 | 不做 |
| SEL18 | React / DOM 专属属性 | `getPopupContainer`、`onPopupScroll`、`onInputKeyDown`、`autoComplete`、`suffix` 函数形态、`AllowClearConfig` 对象、`showSearch.searchIcon` | 不做: Go 侧无 DOM 容器 / 合成事件对象 / a11y 绑定；清除钮固定 ×、搜索无额外图标；`autoComplete` 文本输入属性不适用 | P2 | 不做 |
| SEL19 | 旧写法与数据字段映射 | JSX `<Select.Option>` / `<OptGroup>` 子元素、`fieldNames` 自定义字段、`labelInValue` | 不做: Go 侧一律 `[]SelectItem` / `[]SelectGroup` 数据驱动，字段名固定为 `Value / Text / Icon / Disabled`；回调直接给 `SelectItem` 不需要 `labelInValue` | P2 | 不做 |

### 17.3 不搬

- **antd 视觉与 token**：`#1677ff` 聚焦边、`#e6f4ff` 选中底 / `600` 字重、32 条目高与 `optionPadding`、多选标签 `rgba(0,0,0,0.06)` 与三档高度、`filled / borderless / underlined` 形态、warning 配色 —— 全部换成 shadcn 令牌与既有自绘几何（触发区 = Input / NativeComboBox 壳体，弹层 = `popoverPanel` + `ScrollArea`，条目 = ComboboxItem 口径，chips = Cascader / Combobox 口径）。
- **形态变体 `variant`、尺寸 large / small、`bordered`、`showArrow`**：只保留 default 32 / sm 28 两档；suffix 替代箭头即可隐藏元素，不另设开关。
- **`status: warning`**：shadcn 只有 destructive（`aria-invalid`），只取 error → invalid。
- **虚拟滚动 `virtual` / `listHeight` / `listItemHeight`**：弹层用 ScrollArea 全量建行，上限高 320；大数据量请用 Combobox / 服务端搜索（`WithSelectFilterOff` + `OnSearch` + `SetItems`）。
- **自定义渲染 `optionRender / popupRender / tagRender / labelRender / maxTagPlaceholder`**：只接受 `SelectItem` 数据与字符串文案；触发区文字格式可走 `WithSelectValueText`（字符串口径）。
- **`classNames / styles` / Semantic DOM / `popupClassName` / `dropdownStyle`**：外观统一走主题令牌，无 DOM 语义类与行内样式钩子。
- **React / DOM 专属属性**：`getPopupContainer`、`onPopupScroll`、`onInputKeyDown` 透传、`autoComplete`、`searchIcon / clearIcon / removeIcon / menuItemSelectedIcon`、`suffix` 函数、`AllowClearConfig` 对象（disabled / label / tabIndex / clearIcon）、受控 `open / defaultOpen / onDropdownVisibleChange` 旧名（`OnOpenChange` 已有）。
- **JSX `Option / OptGroup`、`fieldNames`、`labelInValue`**：Go 侧固定 `SelectItem{Value,Text,Icon,Disabled}` / `SelectGroup{Label,Items}`；回调直接给完整 `SelectItem`。
- **`defaultActiveFirstOption`**：默认按选中项 / 首项高亮，可用 `WithSelectDefaultActiveFirst(false)` 关闭"无选中时预高亮首项"。

### 17.4 shadcn 映射

```
┌──────────────────────────────────────────────┐
│ [前缀] 标签A ×  标签B ×  搜索词…        ×  ⌄ │  ← 触发区: Input 壳体 + chips + 清除/加载/箭头
└──────────────────────────────────────────────┘
              ┌──────────────────────────────┐
              │ 外观                          │  ← 分组标签 24 高 / text-xs / muted
              │ ✓ 浅色                        │  ← 条目 28 高 / rounded-md / px-1.5 / text-sm
              │   深色                        │     选中右侧 Check / 禁用或超限 50% 预混
              │ ──────────────────────────── │  ← 分隔线 1px + 上下 8 外边距
              │   新建: 搜索词                 │  ← tags 模式新建行(点击 / 回车创建标签)
              │   没有找到结果。               │  ← 空态 40 高居中 muted
              └──────────────────────────────┘
```

| 部位 | 规格 |
|---|---|
| 触发区 | 同 NativeComboBox / Select 现有壳体：rounded-lg（sm = `min(--radius-md,10)`）、border-input、bg Card、焦点环 `FocusFrameCorners` / 搜索形态聚焦即显示、invalid = destructive 边框 + 红环、disabled 整组 50% 预混；暗色悬停加深；右侧默认 chevron-down 16px muted（可被 suffix / loading / 清除 × / 替换）；左侧默认 pl-10，支持前缀图标 16 或前缀文字；文字 / chips 右侧扣除尾部保留宽 |
| chips | 同 Combobox / Cascader：高 21、`rounded-sm`（RadiusSm）、`text-xs`（12px）、`bg-muted`（暗色抬亮 8% 前景）、左右 px-6、× 12px 半透明悬停到全色、命中块 16px、间距 4、容器左内距 4；放不下或超过 maxTagCount 折叠为 `+N`；只在多选 / 标签模式出现，触发区为定高单行，不换行 |
| 搜索输入 | 触发区上一层透明原生 Edit（无边框/背景/焦点框），左起内容区（有前缀在后），多选有 chips 时排在末枚 chip 后并至少保留约 56px 输入区；灰色占位符走 Edit default text；单选框文本为空时用 Edit 画搜索词、空搜索词时由触发区画选中标签 / 占位符；焦点环由 Edit 焦点驱动 |
| 多选条目勾选 | 复用单选右侧 Check 位置（Right-24..Right-8, 16px `PopoverForeground`），所有已选条目都显示；禁用 / 达到 maxCount 的未选项文字与底色 50% 预混且不可选 / 不高亮 |
| 弹层 | 复用 `popoverPanel`：bg-popover、rounded-lg、foreground/10 ring、shadow-md、四周 p-1；搜索形态弹层非激活（`newPopoverPanelEx(..., false)`，不抢 Edit 焦点），非搜索形态保持现有激活态；行高 28 / 标签 24 / 分隔 17 / 空态 40；高上限 320，超出 ScrollArea 滚动；宽默认 `max(触发区宽, 144)` 或 `WithSelectPopupWidth` |
| 清除 / 加载 | 清除钮：右侧 24×24 命中区，× 图标 16px muted，有值且触发区悬停或键盘聚焦显示，替代后缀/箭头；加载：`loader-circle` 14px 绕中心按墙钟旋转（`xui.Spin`，1s/圈），优先于后缀/箭头、低于清除钮 |
| 焦点 / 装饰 | 标签行 / 分隔线 / 空态行 / 新建行都是普通 Element 并关闭焦点三件套（`EnableMouseThrough(true)` + `EnableFocus(false)` + `EnableDrawFocus(false)` + `EnableSwitchFocus(false)`）；搜索形态行也用 Element + LButtonUp，不抢 Edit 焦点 |

### 17.5 建议 API

```go
// select.go(扩展; 兼容既有单选 API)
type SelectItem struct {
    Value    string
    Text     string
    Icon     string // 前置图标, 可空
    Disabled bool
}
type SelectGroup struct {
    Label string
    Items []SelectItem
}

type SelectOption func(*Select)

// 单选 / 数据(既有)
WithSelectItems(items []SelectItem)
WithSelectGroups(groups []SelectGroup)
WithSelectValue(v string)
WithSelectPlaceholder(s string)
WithSelectSize(s SelectSize)                      // 32 / sm 28
WithSelectInvalid()
WithSelectDisabled()
WithSelectReadOnly()
WithSelectValueText(fn func(SelectItem) string)   // 触发区文字格式(≈ labelRender)
WithSelectHighlightOnHover(on bool)
WithSelectAlignItem(on bool)
WithSelectSide(PopoverSide) / WithSelectAlign(PopoverAlign)
WithSelectSideOffset(px) / WithSelectAlignOffset(px)

// 多选 / 标签 / 搜索
WithSelectMultiple()
WithSelectTags()
WithSelectValues(vs ...string)
WithSelectMaxCount(n int)
WithSelectMaxTagCount(n int)
WithSelectSearch(on ...bool)                      // 默认: 单选关、多选/标签开; 显式 false 关闭
WithSelectFilter(fn func(input string, item SelectItem) bool)
WithSelectFilterOff()
WithSelectOptionFilterProp(props ...string)       // "label"/"text"/"value", 默认两字段都匹配
WithSelectFilterSort(fn func(a, b SelectItem, search string) int)
WithSelectTokenSeparators(seps ...string)
WithSelectTokenize(fn func(input string) []string)
WithSelectDefaultActiveFirst(on bool)             // 默认 true
WithSelectNotFound(s string)                      // 空态文案, 默认 "没有找到结果。"
WithSelectPopupWidth(px int32)                    // >0 固定弹层宽

// 清除 / 加载 / 前后缀
WithSelectClear(on ...bool)                       // 默认关, 不传 = 开
WithSelectLoading(on ...bool)
WithSelectPrefixIcon(icon string) / WithSelectPrefixText(s string)
WithSelectSuffixIcon(icon string) / WithSelectSuffixText(s string)

// 回调
WithSelectOnChange(fn func(item SelectItem))
WithSelectOnChangeItems(fn func(items []SelectItem))
WithSelectOnSelect(fn func(item SelectItem))
WithSelectOnDeselect(fn func(item SelectItem))
WithSelectOnClear(fn func())
WithSelectOnSearch(fn func(query string))
WithSelectOnOpenChange(fn func(open bool))
WithSelectOnFocus(fn func()) / WithSelectOnBlur(fn func())
WithSelectOnActive(fn func(item SelectItem))

func NewSelect(x, y, cx, cy int32, hParent int, opts ...SelectOption) *Select

Select:
  // 值
  Value() string
  Values() []string
  Selected() (SelectItem, bool)
  SelectedItems() []SelectItem
  SetValue(v string) *Select
  SetValues(vs ...string) *Select
  // 数据 / 状态
  SetItems(items []SelectItem) *Select
  SetGroups(groups []SelectGroup) *Select
  SetPlaceholder(s string)
  SetInvalid(bool) *Select / Invalid() bool
  SetDisabled(bool) *Select / Disabled() bool
  SetReadOnly(bool) *Select / ReadOnly() bool
  SetLoading(bool) *Select / Loading() bool
  SetMaxCount(n int) *Select
  SetValueText(fn func(SelectItem) string) *Select
  SetHighlightOnHover(on bool) *Select / HighlightOnHover() bool
  FitWidth() *Select
  // 开合 / 焦点 / 滚动
  Open() *Select / Close() *Select / IsOpen() bool
  Focus() *Select / Blur() *Select
  ScrollTo(index int32) *Select
  // 回调注册(运行时可追加)
  OnChange(fn func(SelectItem)) *Select
  OnChangeItems(fn func([]SelectItem)) *Select
  OnSelect(fn func(SelectItem)) *Select
  OnDeselect(fn func(SelectItem)) *Select
  OnClear(fn func()) *Select
  OnSearch(fn func(string)) *Select
  OnOpenChange(fn func(bool)) *Select
  OnFocus(fn func()) *Select / OnBlur(fn func()) *Select
  OnActive(fn func(SelectItem)) *Select
  // Field
  FieldValue() string / SetFieldState(invalid, disabled bool) / FieldDisabled() bool
  // 继承 widget.Button 的 Handle / SetFocus 等
```

### 17.6 交互与键盘

- **值模型**：单选用 `value`，多选用有序 `values`（按选择顺序）；标签模式新建的标签保存在内部自定义项里，参与候选 / 回显 / 再次选择。程序化 `SetValue / SetValues / SetItems / SetGroups / Set*` 不触发任何回调。`SetGroups / SetItems` 替换数据时清空自定义标签，丢弃数据里不存在的值（与原有单选口径一致）。
- **回调顺序**：单选选中 → `OnSelect(item) → OnChange(item) → OnChangeItems([item])`；多选选中 → `OnSelect(item) → OnChangeItems(items)`；取消 / 移除 chip / 退格 → `OnDeselect(item) → OnChangeItems(items)`；清除 → 单选 `OnChange(SelectItem{}) → OnChangeItems(nil) → OnClear()`，多选 `OnChangeItems(nil) → OnClear()`。回调参数均为值副本。
- **打开 / 定位**：不可搜索的单选默认 item-aligned（弹层盖住触发区、选中项对位）；多选 / 标签 / 可搜索单选默认常规锚定底部起始对齐（搜索词画在触发区上，弹层不遮挡输入）；点击触发区 / 搜索 Edit / ↓ / Enter / 空格打开（弹层最近 250ms 内关闭时点击触发区不重开，防"点两次才关"）。过滤或行数变化时弹层 resize 并保持打开侧重定位。
- **搜索**：搜索形态触发区叠一枚透明原生 Edit；键入触发 `OnSearch(query)` 并过滤（输入法 / 粘贴走原生）。默认按 `Text` 与 `Value` 不区分大小写包含匹配，`WithSelectOptionFilterProp` 限定字段、`WithSelectFilter` 自定义、`WithSelectFilterOff` 关闭；`filterSort` 在过滤后按稳定排序重排每组条目；分组标签 / 分隔线随可见组自动显隐；无匹配显示空态行且弹层不关。单选框空搜索词且已选中时触发区画选中项图标 / 标签，Edit 左缘排在图标与文字之后（光标跟在标签后，不压图标）；有查询词后触发区不画文字、Edit 回到内容起点显示搜索词；无选中值时空查询由 Edit 画灰色 placeholder。多选 chips 始终显示，Edit 排在末枚 chip 后。选中条目后焦点留在 Edit（继续键入直接按新查询重建过滤，不沿用旧行），关闭弹层时清空搜索词并还原显示。
- **多选 / 标签**：点击条目或 Enter / Space 切换选中并保持弹层打开；已选条目右上勾选；达到 `maxCount` 后未选项按禁用态渲染且跳过键盘与悬停高亮（已选项仍可取消）。触发区 chips 每枚带 ×，宽度不足或超过 `maxTagCount` 折叠 `+N`；搜索词为空时 Backspace 移除最后一枚（非搜索多选由弹层键盘处理 Backspace）。标签模式下输入非空且没有同值现有项时，下拉末尾有同文本新建行，点击或回车创建标签并选中。`tokenSeparators / tokenize` 在输入或粘贴含分隔符时把文本拆成若干 token 批量选中 / 创建并清空搜索词。多选 / 标签选中后按 antd 默认清空搜索词。
- **清除 / 加载 / 前后缀**：`allowClear` 下有值且触发区悬停或键盘聚焦时右侧箭头切成 ×，点击清空（不展开弹层，焦点留在触发区 / 搜索 Edit）；loading 显示旋转 `loader-circle` 且不挡开合；prefix 图标/文字在内容左，suffix 图标/文字替代默认箭头（整块触发区仍可点击开合）。
- **键盘与焦点**：弹层打开时非搜索形态由弹层窗口 `OnKeyDown` 处理、搜索形态由触发区 Edit 处理（弹层非激活不抢焦点）；弹层关闭时触发区 / Edit 的键盘挂**宿主窗口级** `AddEvent_KeyDown` 按焦点归属分发（元素级收不到框架抢走的方向键，见 DESIGN 第八节 252），↑/↓ 打开弹层且焦点不跳到其它控件；↑↓ 移动高亮（跳过禁用 / 超限 / 非条目行，到边界停止），Home/End 跳首末（搜索形态保留 Home/End 文本光标行为），Enter 选中高亮（搜索无高亮且标签有搜索词时直接创建），Space 切换/选中，Esc 关闭并清搜索词、焦点留在触发区，Backspace 多选移除末尾 chip，Tab 离开关闭弹层。可打印字符在非搜索弹层里仍走 typeahead（750ms 前缀，同原有）。触发区与条目按钮关闭原生焦点框（自绘 focus-visible 环）；弹层打开前在隐藏态先清旧行焦点/设初始高亮再 `ShowAt`，首帧不闪旧高亮。
- **焦点回调**：`OnFocus / OnBlur` 按逻辑焦点通知（弹层打开不算失焦；Esc / 选中后焦点留在控件不触发失焦；点外部 / 切走触发失焦）；搜索形态由 Edit 的 SetFocus / KillFocus 驱动；另有 `OnActive(item)` 在高亮项变化时回调。
- **禁用 / 只读 / 校验 / Field**：禁用整组灰且不可聚焦/开层（搜索 Edit 同步禁用）；只读可开层浏览、可搜索过滤、不落值也不回调（单选选中只关层，多选点击不改变选中）；invalid 红边红环；`FieldValue()` 单选返回值、多选返回逗号连接的非空值串（空选为空串）。

### 17.7 落地批次

1. **批次 A(P0 核心, 已落地)** — SEL1–SEL4 / SEL10 / SEL12: 单选核心保持兼容；多选（chips / 勾选 / 切换 / maxCount / maxTagCount / 退格 / Backspace / OnDeselect / OnChangeItems）；搜索（触发区透明 Edit、过滤 / 自定义 / 关闭 / 字段 / 排序、空态、OnSearch、多选自动清搜索词）与弹层按可见行动态重建 / 重定位；清除 / 加载 / 前后缀；焦点方法、OnFocus/OnBlur/OnActive、ScrollTo。
2. **批次 B(P1 增强, 已落地)** — SEL5 / SEL6 / SEL7 / SEL8 / SEL9 / SEL13: 标签模式自由创建与新建行、`tokenSeparators / tokenize` 自动分词、allowClear + OnClear、loading 旋转图标、prefix/suffix、defaultActiveFirst 开关与键盘补齐。
3. 其余按 17.3 不搬（SEL11 部分 / SEL15–SEL19）。每批落地后: 更新本表状态 → `已落地`, 完成记录进 [CHANGELOG.md](../CHANGELOG.md); 不写日期。

### 17.8 实现前探针验证

- **触发区 Edit 叠在自绘 Button 上（复用 Combobox 输入形态经验）**：Button 取消可聚焦（Tab 落在 Edit 上），Edit 透明无边框无绘制焦点框；焦点环按 Edit 状态画；点击 Edit / 触发区开合；弹层必须是 `newPopoverPanelEx(..., activate=false)`（非激活不抢 Edit 焦点），并靠宿主窗口 `LButtonDown` 兜底"点宿主非聚焦空白区关闭"，Edit KillFocus 关闭并还原。点弹层条目（Element + LButtonUp）不抢 Edit 焦点。
- **弹层行重建**：过滤 / 排序 / 标签新建行变化时销毁旧行元素重建，`ScrollArea.ContentStack` 的 `AdjustLayout` 后弹层 `resize` + `Relocate` 不闪、不跳位、无残影；保持搜索时打开方向；空态行 40 高居中；隐藏分组标签 / 分隔线正确消失。
- **chips 布局与命中**：`XEle_GetClientRect` 与 paint 同坐标系（同 Cascader）；chips 保留搜索输入区约 56px（搜索形态），`+N` 折叠宽度放不下时截断；覆盖层不遮住 chips；悬停 chip × 高亮、点击移除不触发弹层开合；触发区宽度变化（布局拉伸 / sm）时重新量算 Edit 矩形与命中块。
- **键盘隔离**：搜索形态 Edit KeyDown 拦截 ↑↓/Enter/Esc/Backspace，Home/End/左右/退格(有字符时)交给原生 Edit；焦点始终留在 Edit 时弹层高亮由 active 状态驱动（行元素无焦点）；非搜索形态保持原来的行 Button 焦点高亮与 typeahead；Esc 关闭时焦点不被误报失焦。
- **视觉**：150% DPI 亮 / 暗主题下 chips、选中 Check、空态、新建行、清除 ×、加载旋转图标、前后缀、chips + 搜索 Edit 的叠放无重叠 / 截断；触发区宽度自动量算（cx=0）包含 chips / 前后缀。
- **实测(已落地)**: 单测 `components/select_test.go` 覆盖默认值解析（多选/标签默认开搜索、默认锚定）、过滤字段 / 自定义 / 关闭 / 排序 / 空态 / 标签新建行、多选值与标签自定义项同步、分词、`selectTypeahead*` 既有用例全部保留；demo 表单2 实机点验（亮色主题，150% DPI 截图裁剪核对）: 多选 maxTagCount 折叠为 `+N`、maxCount 达到上限后未选项禁用变灰、点击取消选中后已选项恢复可选 / chips 与 Edit 位置随 chip 数更新、清除钮悬停出现且点击清空不弹层、标签模式输入 `grape` 出现同文本新建行且 Enter 创建为 chip、搜索单选改为下方锚定后触发区可见搜索词、过滤 Svelte/Solid、无匹配显示空态、Esc 关闭还原显示、focus/OnFocus/OnBlur/OnActive 状态、loading 旋转图标与关闭后显示 suffix 文字、Field 多选空值必填失败与选中后通过。临时裁剪截图已删除。

### 17.9 验收要点

- 批次 A / B 全部落地: 17.2 各 SEL 状态与 17.8 验证项一致；`go test ./...` / `go vet ./...` / `go build ./...` 全绿；`registry.json` 的 `select` 闭包文件列表无需新增文件（改动集中在 `select.go` / `select_model.go` 注释与 `select_test.go`），临时项目 `add select` 与 `add --all` 后 `go build ./ui` 通过。
- 单测 `components/select_test.go` 覆盖: 默认值解析（多选/标签隐含多选、搜索默认值、锚定与对齐默认）、查询过滤（默认双字段 / 字段限定 / 自定义 / 关闭 / filterSort / 分组标签与分隔线 / 空态 / 标签新建行 / 已有同值不重复新建）、多选值与标签自定义项（SetValues 去重 / 丢弃未知 / 标签未知转自定义 / SelectedItems 顺序）、分词（分隔符与自定义函数）、既有 typeahead 行为不回归。
- demo 表单2「独立 Select」卡新增对照示例: 多选 + maxCount / maxTagCount / chips 移除与退格、标签模式自由输入新建、搜索（默认 / 字段过滤 / 排序 / 空态）、清除 / 加载 / 前后缀、焦点 / OnSearch/OnActive 状态、Field 必填；150% DPI 实机点验（亮色主题，颜色均走令牌）。
- 边界口径: 形态变体 / large·small / 自定义渲染 / 虚拟滚动 / React DOM 属性 / 旧写法均不做（17.3），结论与 17.2 一致。
- 文档同步: [DESIGN.md](../DESIGN.md) 组件表 + 语义汇总 + 变体映射 + 已知差异、[README.md](../../README.md) 组件表、[CHANGELOG.md](../CHANGELOG.md) 完成记录、[ANTD-AUDIT.md](../ANTD-AUDIT.md) 组件清单第 16 项。
- 回归与分发: `components/select.go` / `components/select_test.go` / `demo/form2page.go` / `docs/antd/select.md`; 临时项目 `add select` 与 `add --all` 后 `go build ./ui` 均通过。
