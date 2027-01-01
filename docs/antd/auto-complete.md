> 台账索引: [ANTD-AUDIT.md](../ANTD-AUDIT.md)

## 三、AutoComplete

### 3.1 结论

antd AutoComplete 是**带建议列表的自由文本输入框**：输入文字本身就是值，下拉只作辅助输入（不要求从候选中选择）；输入即过滤、选中建议回填输入框、默认高亮首项。antd 页头就点明与 Select 的区别 —— Select 关键词是"选择"，AutoComplete 关键词是"输入"。

本库现有 `combobox` 的两个形态恰好各覆盖一半：`WithComboboxInput` 输入即过滤，但要求从条目选中（关闭 / 失焦恢复已选标签，未提交的过滤词不保留）；`WithComboboxEditable` 接受任意文字，但不搜索、不过滤。两者都没有"自由输入 + 实时建议 + 选中回填"的组合语义。结论：**新增 `autocomplete` 组件**（不塞进 Combobox 的已有形态，避免三种值语义互相牵连），弹层 / 条目 / 滚动 / 过滤 / 裸输入框复用 `combobox` 闭包，视觉按 shadcn Input（输入框）+ Combobox（弹层 / 条目）。AC1–AC12 已落地（见 3.7）。

### 3.2 特性汲取表

| 编号 | 特性 | antd 语义 | 本库处理 | 优先级 | 状态 |
|---|---|---|---|---|---|
| AC1 | 自由文本 + 建议 | 输入框可自由输入，输入文本即值；下拉只是建议，可自由输入而不选任何候选 | 新增 `autocomplete`；值始终是输入框文本，失焦 / Esc 不回退输入；与 `combobox` 的"必须从候选选择"区分 | P0 | 已落地 |
| AC2 | 输入过滤 | `filterOption` 默认开启，可传 `(inputValue, option) => bool`；输入时触发 `onSearch`，选中建议不触发 | 默认大小写不敏感包含匹配 `Value` / `Text`；`WithAutoCompleteFilter(fn)` 自定义、`WithAutoCompleteFilterOff()` 关闭（配合 `OnSearch` 预筛）；`OnSearch` 只在键入时触发 | P0 | 已落地 |
| AC3 | 选项与回填 | `options: {label, value}[]`，支持分组与自定义 label（图标 / 双行）；选中后把值回填输入框并触发 `onSelect` / `onChange` | 复用 `SelectItem{Value, Text, Icon, Disabled}` / `SelectGroup`；`Text` 只作弹层显示（可带图标），`Value` 是回填输入框与 `Value()` / `OnChange` 的文本（`Text` 空回落 `Value`）；禁用项置灰不可选 | P0 | 已落地 |
| AC4 | 键盘与默认高亮 | ↑↓ 移动（跳过禁用）、Enter 选中高亮项、Esc 关闭；`defaultActiveFirstOption` 默认 true：打开 / 过滤后默认高亮首项，Enter 直接选首项 | 原样吸收；`WithAutoCompleteAutoHighlight(false)` 关闭预亮（打开 / 过滤后不自动高亮，↓ 才点亮）；输入框内 Home/End / 退格保留光标行为，不抢 | P0 | 已落地 |
| AC5 | 开合与空数据 | `open` / `defaultOpen` / `onOpenChange`；`options` 为空时即使 `open=true` 也不显示下拉（FAQ） | `Open` / `Close` / `IsOpen` + `WithAutoCompleteDefaultOpen()` + `OnOpenChange`；原始候选为空时点击 / 聚焦 / `Open()` 都不弹层；过滤到 0 条则显示空态而非关闭（区分"无候选"与"无匹配"） | P0 | 已落地 |
| AC6 | 清除 | `allowClear` 默认 false；有值时显示清除钮，点击清空输入并触发 `onClear`，不展开下拉 | `WithAutoCompleteClear()` + `OnClear`；有文字且悬停 / 聚焦时右侧显示 ×（同 Combobox 清除钮）；点击只清值不开层，焦点留在输入框 | P1 | 已落地 |
| AC7 | backfill | `backfill` 默认 false；键盘选择时把高亮项回填到输入框 | `WithAutoCompleteBackfill()`；↑↓ 只把高亮项的 `Value` 临时回填进输入框（不触发 `OnChange` / `OnSearch`，也不按回填文本重过滤）；Enter 才落值，Esc / 关闭恢复原输入 | P1 | 已落地 |
| AC8 | 空态 | `notFoundContent` 自定义下拉列表为空时的内容 | `WithAutoCompleteEmptyText`，默认 `没有找到结果。`（同 Combobox / Cascader）；居中、text-sm、muted、高 40 | P1 | 已落地 |
| AC9 | 查询模式 | 确定类目（分组 + 固定宽弹层，如邮箱补全）、不确定类目（`onSearch` 里按关键词生成 options） | 由 `OnSearch` + `SetItems` / `SetGroups` + 分组 + 弹层宽度选项组合支持；demo 表单2 覆盖分组固定宽与 `OnSearch` + `SetItems` 动态候选（`WithAutoCompleteFilterOff` 关闭内置过滤） | P1 | 已落地 |
| AC10 | 事件 | `onChange(value)`（输入或选中时）、`onSelect(value, option)`、`onSearch(value)`、`onClear`、`onFocus` / `onBlur`；FAQ：受控值要用 `onChange`，不要用 `onSearch` 控值 | 吸收为 `OnChange(string)` / `OnSelect(SelectItem)` / `OnSearch(string)` / `OnClear(func())` / `OnFocus(func())` / `OnBlur(func())`；`SetValue` 程序化写入不触发回调；`OnChange` 是值权威，`OnSearch` 只通知搜索词变化 | P1 | 已落地 |
| AC11 | 尺寸 / 校验 / 禁用 | `size` 三档、`status: error/warning`、`disabled` | 只取 default 32 / sm 28、`WithAutoCompleteInvalid()`（destructive 边框 + 红环）、`WithAutoCompleteDisabled()`、Field 集成（`SetFieldState` / `FieldValue`） | P1 | 已落地 |
| AC12 | 弹层宽度与定位 | `popupMatchSelectWidth` 默认 true（最小宽 = 输入框宽，可随内容加宽；示例也传固定像素宽 252 / 500） | 默认下限 = 触发区宽、内容更宽则加宽；`WithAutoCompletePopupWidth(px)` 固定宽；定位复用 `popoverPanel`（下方优先 / 放不下上翻 / 夹进工作区，同 Combobox） | P1 | 已落地 |

### 3.3 不搬

- **antd 视觉**：`#e6f4ff` 选中底、600 字重、32 条目高、`filled / borderless / underlined` 变体、`size=large`、自定义 `clearIcon` 底色 —— 全部换成 shadcn 令牌（Input + Combobox 弹层）。
- **React / DOM 专属 API**：`children` 嵌入任意输入控件（`Input.TextArea` / `Input.Search` 等）、`popupRender`、`classNames / styles` 语义 DOM、`getPopupContainer`、`prefix / suffix` ReactNode、`onInputKeyDown` / `onPopupScroll` 原生事件透传、已废弃的 `dataSource` —— Go 侧无对应物；多行建议输入形态暂不做（后续要可另开 TextArea 变体）。
- **虚拟滚动 `virtual`**：建议列表用 ScrollArea，全量建行、列表上限 300（同 Combobox / Cascader）；不做虚拟滚动。
- **`status: warning`**：shadcn 只有 `aria-invalid`（destructive），不做 warning。
- **多选 / 强制选择**：antd AutoComplete 本身不支持多选；需要多选 chips 用 `combobox`，需要"必须从候选中选"用 `combobox` 输入形态，不在 AutoComplete 上加约束。

### 3.4 shadcn 映射

```
┌────────────────────────────────┬───┐
│ 输入框文字（自由输入，即值）      │ × │ ← Input 同款；有文字且悬停 / 聚焦才显清除钮
├────────────────────────────────┴───┤
│ 建议 A                             │ ← ComboboxItem: h-7 / rounded-md / px-1.5 / text-sm
│ 分组标题                           │ ← ComboboxLabel: 24 高 / text-xs / muted
│ 建议 B（禁用，置灰）                │
├────────────────────────────────────┤
│ 没有找到结果。                      │ ← 空态 40 高；原始候选为空时整层不弹
└────────────────────────────────────┘
```

| 部位 | 规格 |
|---|---|
| 输入框 | 同 Input / Combobox 输入形态：h-8 / sm h-7、rounded-lg、border-input、bg-transparent、px-2.5、text-sm、占位符 muted；focus-visible 边框 Ring + ring-3 ring-ring/50；invalid destructive 边框 + 红环；disabled opacity-50；无下拉箭头，右端只留清除钮 |
| 弹层 | 复用 `popoverPanel`：bg-popover、rounded-lg、foreground/10 ring、shadow-md、四周 p-1；无搜索行（输入框就是触发区）；列表上限 300；默认与触发区同宽或更宽 |
| 条目 | 同 ComboboxItem：h-7、rounded-md、px-1.5、text-sm；高亮行 Accent 浅底；图标 16；当前文本等于条目 `Value` 时右侧 Check；禁用 opacity-50 且不高亮 |
| 分组标签 | 同 ComboboxLabel：h-6、px-2、text-xs、muted |
| 清除钮 | 同 Combobox 清除钮：X 图标 16、右侧 8、24 命中块；有文字且悬停 / 聚焦才显示 |
| 空态 | 同 Combobox 空态：高 40、居中、text-sm、muted |
| 分隔 / 图标 / 空白 | 纯装饰元素必须 `EnableMouseThrough(true)` + `EnableFocus(false)` + `EnableDrawFocus(false)`（见 DESIGN 210） |

### 3.5 建议 API

```go
type AutoComplete struct { ... }

func NewAutoComplete(x, y, cx, cy int32, hParent int, opts ...AutoCompleteOption) *AutoComplete
// cy 传 0 用尺寸档高度（32 / 28）；cx 传 0 按最小宽 200 起

// 数据 / 值
WithAutoCompleteItems(items []SelectItem)
WithAutoCompleteGroups(groups []SelectGroup)
WithAutoCompleteValue(s string)      // 初始文本（对应 defaultValue / value）
WithAutoCompletePlaceholder(s string)
WithAutoCompleteEmptyText(s string)  // notFoundContent，默认 "没有找到结果。"

// 行为
WithAutoCompleteFilter(fn func(input string, item SelectItem) bool) // 默认大小写不敏感包含 Value / Text
WithAutoCompleteFilterOff()                                          // 关闭内置过滤，候选由 OnSearch / SetItems 决定
WithAutoCompleteAutoHighlight(on bool)                               // defaultActiveFirstOption，默认 true
WithAutoCompleteBackfill()                                           // backfill，默认 false
WithAutoCompleteClear()                                              // allowClear，默认 false
WithAutoCompleteDefaultOpen()                                        // defaultOpen
WithAutoCompletePopupWidth(px int32)                                 // popupMatchSelectWidth：0 跟随触发区，>0 固定宽
WithAutoCompleteSize(SelectSize)                                     // default 32 / sm 28
WithAutoCompleteInvalid()
WithAutoCompleteDisabled()

// 方法
Value() string
SetValue(s string) *AutoComplete // 程序化回写输入框，不触发 OnChange / OnSearch
SetItems(items []SelectItem) *AutoComplete
SetGroups(groups []SelectGroup) *AutoComplete
Open() / Close() / IsOpen()
OnChange(fn func(value string)) *AutoComplete    // 输入变化、选中回填或清空导致文本实际变化时
OnSearch(fn func(value string)) *AutoComplete    // 仅用户键入触发（选中建议 / 清空不触发）
OnSelect(fn func(item SelectItem)) *AutoComplete // 点击 / Enter 选中建议
OnClear(fn func()) *AutoComplete
OnOpenChange(fn func(open bool)) *AutoComplete
OnFocus(fn func()) / OnBlur(fn func()) *AutoComplete
SetInvalid(bool) / SetDisabled(bool)
SetFieldState(invalid, disabled bool) // Field 集成
FieldValue() string                   // 当前输入文本，供 Field 必填校验
FitWidth()
```

### 3.6 交互与键盘

- **值模型**：输入框文字即值。键入触发 `OnChange(value)`（文本变化时）与 `OnSearch(value)`；选中建议回填 `item.Value` 触发 `OnSelect(item)`，文本变化时再触发 `OnChange(value)`，**不触发 `OnSearch`**；清空触发 `OnChange("")` 与 `OnClear`，不触发 `OnSearch`；程序化 `SetValue` 不触发任何回调。
- **打开**：点击 / 聚焦输入框或按 `↓` 展开全部建议并默认高亮首项（`AutoHighlight` 默认开）；输入即过滤并保持 / 展开弹层；原始候选为空时点击 / 聚焦 / `Open()` 都不弹（对应 antd FAQ）。
- **过滤**：默认大小写不敏感包含匹配 `Value` 与 `Text`；可换自定义函数或关闭内置过滤。禁用项保留在列表里但置灰，键盘移动 / 默认高亮都跳过；过滤到 0 条但原始候选非空时显示空态行，弹层不关；输入清空回到全部候选（除非 `OnSearch` 回调已 `SetItems(nil)`）。
- **选中**：鼠标悬停高亮（同上，跳过禁用），点击或 `Enter` 选中高亮项 → 输入框回填 `item.Value`、弹层关闭、焦点留在输入框；无高亮时 `Enter` 不选任何项（保留已输入文本）。选中后不强制输入文本继续过滤。
- **关闭与失焦**：点外部 / `Tab` 失焦 / `Esc` / `Close()` 只关闭弹层，已输入文本保留并已是值；`Esc` 不回退文本（区别于 Combobox 输入形态的 Esc 清值 / 恢复语义）。`OnOpenChange` 只在状态真正变化时通知。
- **backfill**：开启时键盘 `↑↓` 把高亮项的 `Value` 临时写入输入框（不触发 `OnChange` / `OnSearch`，也不按回填后的文本重新过滤，候选保持回填前的结果）；`Enter` 落值；`Esc` / 失焦 / 关闭恢复回填前的输入文本并关闭弹层。
- **清除**：`allowClear` 开启且文本非空时，悬停 / 聚焦显示 ×；点击只清空文本并收起弹层，不重新展开建议，焦点留在输入框。清除钮命中优先于"点输入框展开"。
- **空态与查询模式**：空态文案可配；确定类目用分组 + 固定弹层宽（如邮箱补全），不确定类目在 `OnSearch` 里同步 `SetItems` / `SetGroups`（新数据按当前输入重新过滤；返回与输入无关的精确候选时配 `WithAutoCompleteFilterOff`）。
- **键盘**：`↑↓` 循环移动（跳过禁用）、`Home / End` 保留输入框光标行为、`Enter` 选中高亮项或保留文本、`Esc` 关弹层、`Tab` 离开输入框并关弹层；输入框内退格 / 光标移动不被抢。
- **受控与 IME**：`OnChange` 是值权威，`OnSearch` 只作搜索词通知；不要用 `OnSearch` 反向控值（对应 antd FAQ 的受控 onSearch 问题）。文字由原生 Edit 承载，中文 IME 组合同样以提交后的文本走 `OnChange` / 过滤。

### 3.7 落地批次

1. **批次 A(P0 核心)** — 已落地: 新建 `autocomplete.go` 并在 `registry.json` 登记；输入框外壳（复用 Combobox 输入形态裸 Edit）、建议弹层、自由文本值模型、默认 / 自定义 / 关闭过滤、默认高亮与键盘、开合与空数据规则、`OnChange` / `OnSearch` / `OnSelect`、禁用 / invalid / Field、默认同宽与定位。
2. **批次 B(P1 增强)** — 已落地: `allowClear` / `OnClear`、`backfill`、`EmptyText`、`DefaultOpen` / `OnOpenChange`、弹层固定宽、分组 / 图标 / 禁用条目、`OnFocus` / `OnBlur`、查询模式 demo（分组固定宽 + `OnSearch` + `SetItems` 动态候选）。
3. 其余按 3.3 不搬。每批落地后: 更新本表状态 → `已落地`, 完成记录进 [CHANGELOG.md](../CHANGELOG.md); 不写日期。

### 3.8 实现前探针验证

- 裸 Edit 叠在自绘输入框外壳（同 Combobox 输入形态）时点击 / 聚焦 / 光标 / 选区正常；弹层用 `newPopoverPanelEx(..., activate=false, ...)` 不激活窗口，打字时焦点不被抢、弹层不闪关。
- 实时过滤导致行数变化时弹层 resize / relayout 不闪、不跳位，保持触发区下方或上方同侧，上限 300；工作区边缘翻转与夹取。
- 程序化回填（选中建议 / `SetValue` / backfill）走屏蔽标记吞掉 `Edit_Changed`，不回环触发 `OnChange` / `OnSearch` / 重新过滤。
- `backfill`：↑↓ 只改输入框显示不重过滤塌缩；`Esc` / 失焦恢复回填前文本；`Enter` 落值且不重复回调。
- 清除钮命中优先于点击开层；清除后焦点留在输入框、弹层不弹；悬停 / 聚焦显隐切换无残影。
- 原始候选为空时点击 / 聚焦 / `Open()` 都不弹层；过滤到 0 条显示空态并正确收缩高度，不留下旧行残影。
- 中文 IME 组合输入期间 `Edit_Changed` 的触发时机：确认拼音中间态不会把空结果 / 错误过滤写进 `Value` 或反复开关弹层；确需区分组合态再决定如何处理。
- 150% DPI 下输入框高度、弹层宽度 / 行高 / 条目对齐；暗色主题；弹层开着切主题时自建弹层窗要订阅主题重绘（见 DESIGN 8.58）。

### 3.9 验收要点

- 自由输入（无匹配也保留文本）、输入实时过滤（大小写不敏感 + 自定义 filter + 关闭过滤）、选中建议回填并关闭、失焦 / Esc 保留文本。
- 事件契约：键入触发 `OnChange` + `OnSearch`；选中触发 `OnSelect` +（文本变化时）`OnChange`、不触发 `OnSearch`；清除触发 `OnChange("")` + `OnClear`；`SetValue` 不触发回调。
- 键盘：↑↓ 跳过禁用、Enter 选中高亮项（无高亮保留文本）、Esc 仅关弹层、默认首项高亮可关、backfill 临时回填与恢复。
- `allowClear`、空态文案、原始候选为空不弹层、分组 / 图标 / 禁用条目、固定弹层宽、查询模式两种 demo。
- `size` / invalid / disabled / Field 必填（`FieldValue` 空串判空）。
- 暗色主题、150% DPI、工作区翻转、装饰元素无原生焦点框、弹层切主题重绘。
- `registry.json` 登记 `autocomplete`(kebab-case)，逐组件单独安装 + `go build ./ui` 通过；demo 新增示例卡；文档同步。

