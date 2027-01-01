> 台账索引: [ANTD-AUDIT.md](../ANTD-AUDIT.md)

## 十五、Mentions

### 15.1 结论

antd Mentions 的价值在**输入中按前缀触发提及建议**: 多行文本框里输入 `@`(可配多个前缀)后按光标前的触发词过滤候选, 选中条目把触发词整段替换为 `前缀 + value + 分隔符`, 光标落在分隔符后; 支持异步搜索(`onSearch` + 更新 `options`)、自定义过滤 / 触发校验、上下键与回车选择、定位 top/bottom、清除、校验 / 禁用 / 只读与 Form 集成、以及 `Mentions.getMentions` 静态解析。视觉全部不搬(antd 蓝框、40/32 尺寸、下拉列表外观、`filled / borderless / underlined` 形态变体、warning 配色)。本库新建 `mentions`(嵌入 `input` 的多行原生 Edit 承载正文与输入法, 自建 `popoverPanel` 非激活弹层 + `ScrollArea` 条目列表, 视觉按 shadcn Textarea / Popover / ComboboxItem 口径), 内部只保留一个纯逻辑触发 / 替换 / 过滤引擎, 便于单测与多前缀复用。明确不做: 形态变体 `variant`、`classNames / styles` 与 Semantic DOM、JSX `Mentions.Option`(已废弃的旧写法)、`popupRender`、`getPopupContainer`、`onPopupScroll` / `onResize` 的 React 事件对象、`status: warning`、`ReactNode` 标签 / 空态内容、`size` 三档(统一 default, 不做 large / small 两档)。

### 15.2 特性汲取表

| 编号 | 特性 | antd 语义 | 本库处理 | 优先级 | 状态 |
|---|---|---|---|---|---|
| MENT1 | 提及核心与选项 | `options: {value, label, disabled}[]`; 输入前缀后在弹层列出候选, 选中回填; `disabled` 条目可见不可选; 无匹配显示 `notFoundContent` | 已实现: `MentionsItem{Value, Label, Disabled}`; 触发后弹层按过滤结果建行(28 高, 悬停 / 键盘高亮 `Accent`, 禁用 50% 预混不可选); 无匹配显示空态文案(默认"没有找到结果。", 可 `WithMentionsNotFound` 覆盖) | P0 | 已落地 |
| MENT2 | 触发前缀 `prefix` | 默认 `@`, 支持字符串或字符串数组; 取**光标前**最后一个前缀, 前缀到光标之间为搜索词; 默认校验搜索词不能包含 `split`(默认空格), 可用 `validateSearch(text, split)` 覆盖; 连续 `@` 的邮箱场景保持前一个 `@` 的测量 | 已实现: `WithMentionsPrefix(prefixes ...string)`(默认 `@`), 多前缀取光标前最靠后的一个; 搜索词含 `split` 即失效并关闭弹层; `WithMentionsValidateSearch(func(search, split string) bool)` 可覆盖; 已有测量中再次出现同一前缀且中间无空白 / 无其它前缀 / 校验通过时仍沿用原测量(邮箱地址中的 `@` 作为搜索内容) | P0 | 已落地 |
| MENT3 | 过滤 `filterOption` | 默认 `(input, option) => option.value` 不区分大小写包含; 传 `false` 关闭过滤显示全部; 可传自定义函数 `(input, option) => bool` | 已实现: 默认按 `Value` 不区分大小写包含(同 antd, `Label` 只作显示); `WithMentionsFilterOff()` 显示全部; `WithMentionsFilter(func(input string, item MentionsItem) bool)` 自定义; 过滤只影响可见行, 不改变选中高亮(过滤后默认落到第一条可用项) | P0 | 已落地 |
| MENT4 | 选中回填与 `split` | 选中条目把 `[前缀, 光标)` 替换为 `prefix + value + split`, 光标落在分隔符后; `split` 默认 `" "`(rc-mentions 源码默认, 选中后带一个空格; 前面有文本时先补分隔符); 去掉光标后与已输入搜索词重复的片段及重复分隔符; `onSelect(option, prefix)` | 已实现: `WithMentionsSplit(sep string)`(默认 `" "`); 纯函数 `mentionsReplace` 按 rc `replaceWithMeasure` 口径实现: 前缀前文本若已以 `split` 结尾先去掉再补一个 `split`(非空时), 光标后文本先去掉与已输入搜索词重复的前缀片段再去掉一个前导 `split`, 拼接后把光标放到 `prefix+value+split` 之后; 光标落在已有提及词内部(前缀后、旧名字未走完)时 `mentionsReplaceMention` 改为整词替换到词尾, 避免旧名字残留在后面拼成两个名字(如 `@alice ` 光标移到 `@` 后选 bob → `@bob `); 触发 `OnChange(新文本)`(文本变化时) → `OnSelect(item, prefix)`, 不触发 `OnSearch`; 程序化 `SetValue` 不回调 | P0 | 已落地 |
| MENT5 | 搜索回调 `onSearch` | 触发有效且搜索词变化时回调 `(text, prefix)`, 常用于异步拉取候选后更新 `options`; 选中 / 关闭不回调 | 已实现: `OnSearch(func(text, prefix string))` 在有效触发且 `(搜索词, 前缀)` 变化时触发(含刚输入前缀的空搜索词); 回调里同步或异步调用 `SetItems` 都会原地重建行并保持弹层; 选中 / Esc / 关闭 / 程序化改值不触发 | P0 | 已落地 |
| MENT6 | 键盘与悬停 | ↑/↓ 在候选间循环移动(跳过禁用), Enter 选中当前高亮(无可用项时关闭弹层), Esc 关闭弹层; 弹层关闭后方向键 / Enter 交还原生文本域(移动光标 / 换行); 鼠标悬停高亮、点击选中 | 已实现: 弹层打开时由原生 Edit 的 KeyDown 接管 ↑/↓/Enter/Esc 并吞掉; 高亮在可见且未禁用行间循环, 过滤后默认落第一条可用项; 无高亮 / 无可用项时 Enter 关闭弹层不插入换行; Esc 关闭并标记本次测量已忽略, 直到文本再变化才重新触发; 弹层关闭后 ↑↓/Enter 全部原生; 行 MouseMove / MouseStay 高亮, LButtonUp 选中; 弹层非激活(WS_EX_NOACTIVATE + MA_NOACTIVATE), 焦点始终留在文本框 | P0 | 已落地 |
| MENT7 | 多行输入与自动大小 `autoSize` | 基于 TextArea 多行输入; `rows` 默认 1; `autoSize` 可为 bool 或 `{minRows, maxRows}`, 内容变高时自动长高, 超出 `maxRows` 后滚动; `autoFocus` | 已实现: 嵌入 `input` 多行原生 Edit(输入法 / 选区 / 右键全原生), 默认高度 `cy`(0 = 32, 上下内边距 5 + 行高 22 刚好装下一行, 单行不出滚动条; 内容溢出悬停才出细滚动条); `WithMentionsAutoSize(on ...bool)` 开启按内容显示行数自动长高(行数取 `GetRowCountEx` 含折行, 行高由 `GetPointEx(0,0).Y - padY` 反推), `WithMentionsRows(n)` 设最小行数、`WithMentionsMaxRows(n)` 设最大行数(超过封顶并恢复滚动); 长高后只重排最近的 ScrollArea 框架 / 窗口; `WithMentionsAutoFocus()` 首帧聚焦 | P1 | 已落地 |
| MENT8 | 定位 `placement` | `placement: top \| bottom`, 默认 bottom; 弹层贴着触发位置弹出 | 已实现: `WithMentionsPlacement(MentionsPlacementBottom / MentionsPlacementTop)`; 弹层锚定**前缀所在行**(用 `GetPointEx(前缀行列)` 取该行底边与字符 x), 左对齐前缀 x; 下方放不下自动翻到该行上方, 最后夹进显示器工作区; 过滤导致高度变化时保持打开方向并重新贴回锚点; 程序化 `SetItems` 同样重算 | P0 | 已落地 |
| MENT9 | 清除 `allowClear` | 5.13.0 起可点清除按钮删除内容; `onClear` | 已实现: `WithMentionsClear(on ...bool)`(默认关, 不传 = 开) + `OnClear(func())`; 复用 Input 的清除钮(多行形态画在文本域右上角首行位置, 24×24 幽灵 ×, 有文本且悬停 / 聚焦显示, 禁用 / 只读隐藏); 点击清空文本、关闭弹层、焦点留在文本框, 依次 `OnChange("")` → `OnClear()`; 程序化 `SetValue("")` 不回调 | P1 | 已落地 |
| MENT10 | 校验 / 禁用 / 只读 / Field | `status: error \| warning`; `disabled` / `readOnly`; 配合 Form 受控 | 已规划(只取 error): `WithMentionsInvalid` / `SetInvalid` 走 Input 的 destructive 边框 + 红环; `WithMentionsDisabled` / `SetDisabled` 整框禁用、不可聚焦、弹层关闭; `WithMentionsReadOnly` / `SetReadOnly` 可聚焦可选可复制, 但键入 / 触发 / 选择全部不生效, 外观不灰; Field 集成: `FieldValue()` 返回文本, `SetFieldState(invalid, disabled)` 级联, `FieldDisabled()` 返回禁用态; warning 不搬 | P0 | 已落地 |
| MENT11 | 受控值 / 回调 / 焦点 | `value` / `defaultValue`, `onChange(text)`, `onFocus`, `onBlur`, `onPressEnter`; Ref: `focus()` / `blur()` | 已实现: `WithMentionsValue(s)`(初始文本), `Value()` / `SetValue(s)`(程序化不回调, 关闭弹层并重算自动高度); `OnChange(func(string))`(键入 / 选中 / 清除导致文本变化时), `OnFocus(func())` / `OnBlur(func())`, `OnOpenChange(func(bool))`(弹层真实开合), `OnPressEnter(func())`(弹层未打开时按 Enter 回调, 原生换行照常); `Focus()` / `Blur()`(禁用时 Focus 不动作, Blur 只在焦点位于本控件时归还宿主窗口); 组件内部持有文本, 交互后先更新再回调 | P0 | 已落地 |
| MENT12 | 静态解析 `getMentions` | `Mentions.getMentions(value, {prefix, split})` 返回 `{prefix, value}[]`; `split` 为空格时按连续空白 / 换行切分, 否则按 `split` 切分; 只收前缀后值非空的片段, 多个前缀按给定顺序首个命中 | 已实现: `ParseMentions(text string, prefixes []string, split string) []MentionsEntity`(`MentionsEntity{Prefix, Value}`), 空 `prefixes` 默认 `@`, 空 `split` 默认 `" "`; 空格分隔按 `space / \r / \n` 连续切分; 每条只认第一个命中的前缀, 值空跳过 | P1 | 已落地 |
| MENT13 | 异步加载 `loading` | antd 内部 `loading` 为真时把候选替换为一条禁用的加载项(Spin), 文档「异步加载」示例配合 `onSearch` 使用 | 已实现: `WithMentionsLoading(on ...bool)` / `SetLoading(bool)`; 加载中弹层只显示一条禁用行(14px `loader-circle` 图标按墙钟旋转, `xui.Spin` 1s/圈 + "加载中..." muted), 不可选 / 不可高亮, Enter 被吞掉不换行, Esc 仍可关闭; 退出加载态 / 关层 / 销毁显式 `Spin(false)` 停表; 加载完成调用 `SetLoading(false)` 后按当前搜索词恢复过滤 | P1 | 已落地 |
| MENT14 | 形态变体 `variant` / 尺寸 `size` | `variant: outlined \| filled \| borderless \| underlined`; `size: large / middle / small` | 不做: 统一走 shadcn Textarea 壳体(bg-background + border-input + 焦点环 + destructive 校验环), 不提供形态变体与尺寸档 | P2 | 不做 |
| MENT15 | 样式钩子与语义 DOM | `classNames / styles`(root / textarea / popup / suffix 等)、Semantic DOM、`popupClassName`、`rootClassName` | 不做: 外观统一走主题令牌, 无 DOM 语义类 / 行内样式钩子; 弹层样式固定 | P2 | 不做 |
| MENT16 | JSX `Mentions.Option` 旧写法 / 自定义渲染 | 5.1 起推荐的 `options` 取代 `<Mentions.Option>` 子元素(旧写法废弃); `popupRender(menu)` 自定义菜单; `notFoundContent` / `label` 支持 ReactNode | 不做: 只取 `[]MentionsItem` 数据驱动与字符串文案; 不开放任意节点渲染 / 自定义菜单 | P2 | 不做 |
| MENT17 | React / DOM 专属属性 | `getPopupContainer`、`onPopupScroll(event)`、`onResize({width,height})`、`onKeyDown / onKeyUp` 透传、`id / style / direction`、`onClear` 仅清除钮触发等 | 不做: Go 侧无 DOM 容器 / 合成事件对象; 弹层定位固定锚定前缀行; 滚动用 ScrollArea 内置; 尺寸变化由自动高度自理 | P2 | 不做 |
| MENT18 | `status: "warning"` 与 `allowClear` 配置对象 | warning 校验态; `allowClear: {clearIcon}` 自定义清除图标 | 不做: shadcn 只有 destructive(`aria-invalid`), 只取 error → invalid; 清除钮固定 lucide X, 只取 bool 开关 | P2 | 不做 |

### 15.3 不搬

- **antd 视觉与 token**: `#1677ff` 聚焦边、`activeBg / hoverBg / activeShadow`、`dropdownHeight 250` 的 antd 列表外观、`controlItemWidth 100` 的条目几何、40/32 尺寸与 `filled / borderless / underlined` 变体、warning 配色 —— 全部换成 shadcn 令牌与现有自绘几何(文本框 = Input 多行壳体, 弹层 = `popoverPanel`, 条目 = ComboboxItem 口径)。
- **形态变体 `variant` / 尺寸 `size`**: 统一 default 外观, 不提供 large / small 与四种变体。
- **`classNames / styles / popupClassName / rootClassName` 与 Semantic DOM**: 外观统一走主题令牌, 不引入 DOM 语义类 / 行内样式钩子。
- **JSX `Mentions.Option` 旧写法 / `popupRender` / `ReactNode` 内容**: 只取 `[]MentionsItem` 数据驱动与字符串标签 / 空态文案; 复杂条目展示自行在数据层决定(或后续单开绘制钩子)。
- **`getPopupContainer` / `onPopupScroll` / `onResize` / `onKeyDown` / `onKeyUp` 透传 / `id / style / direction`**: React / DOM 形态与事件对象无对应物; 弹层固定锚定前缀行并夹进工作区; 滚动交给 `ScrollArea`。
- **`status: "warning"`**: shadcn 只有 destructive(`aria-invalid`), 只取 error → `invalid`。
- **清除钮配置对象 `allowClear: {clearIcon}`**: 只取 bool 开关; 清除钮固定 lucide X。
- **`split` 缺省值的文档差异**: antd 文档表格默认列留空, 但 rc-mentions 源码默认 `' '`; 本库以源码为准默认 `" "`(选中后带一个空格; 前面有文本时补一个分隔符), 可用 `WithMentionsSplit("")` 关闭分隔符。

### 15.4 shadcn 映射

```
┌────────────────────────────────────────────┐
│ 你好 @al                                    │  ← 多行文本框(Input 多行壳体 + 原生 Edit)
│                                            │
└────────────────────────────────────────────┘
              ┌──────────────────────┐
              │ Alice                │  ← 锚定前缀所在行下方(或上方), 左对齐 @ 的 x
              │ Alan(禁用)           │     条目 h-7 / rounded-md / 悬停 bg-accent
              └──────────────────────┘
```

| 部位 | 规格 |
|---|---|
| 根 / 壳体 | 复用 `Input` 多行形态(原生 Edit 载体): rounded-lg、border-input、bg-background, 焦点环 `FocusFrameCorners`(3px ring/50 + 1px ring 边), 校验 = destructive 边框 + 红环, 禁用 `bg-input/50` + 文字 50% 预混; 默认高 32(rows=1), `WithMentionsAutoSize` 时按内容显示行数长高(minRows / maxRows 夹取) |
| 文字区 | 原生 Edit(光标 / 输入法 / 选区 / 右键全原生), 字色 `Foreground`(禁用预混), 占位符 `MutedForeground`, 插入符 `Primary`; 左右内边距 10、上下 6; 开启清除钮时右侧预留 6+24+6 = 36 |
| 弹层 | 复用 `popoverPanel`(阴影窗 + 卡片 body + 失焦 / 工作区夹取); **非激活**(`WS_EX_NOACTIVATE` + `WM_MOUSEACTIVATE` 返回 `MA_NOACTIVATE`), 不抢文本框焦点; 卡片 bg-popover、rounded-lg、foreground/10 ring、shadow-md、内边距 4; 宽 = max(180, 最长条目文字 + 24); 列表高上限 250(antd `dropdownHeight`), 超出滚动(ScrollArea) |
| 条目 | ComboboxItem 同款: h-7(28)、rounded-md、px-2、text-sm; 键盘高亮 / 悬停 `Accent` 底 + `AccentForeground` 字; 禁用 `PopoverForeground` 与 `Popover` 50% 预混、不可选 / 不可高亮; 无选中勾(提及是插入动作而非持久选中) |
| 空态 | 高 40、居中 text-sm `MutedForeground` 文本(默认"没有找到结果。") |
| 加载行 | 高 28、左侧 14px `loader-circle` 图标 + "加载中..." `MutedForeground`, 禁用态(不可选 / 不可高亮) |
| 清除钮 | 复用 Input 清除钮口径: 24×24 幽灵 ×, 多行形态画在右上角首行位置(距右内缘 6、距顶 4); 有文本且悬停 / 聚焦显示, 禁用 / 只读隐藏; 悬停 `Accent` 圆角底 |
| 纯装饰 / 焦点 | 弹层行是普通 Element 且已关焦点三件套(`EnableFocus(false)` + `EnableSwitchFocus(false)` + 透明底 / 无边框); 文本框是唯一原生 Edit 焦点站点, 弹层窗口不激活 |

### 15.5 建议 API

```go
// mentions.go(新建, 嵌入 Input)
type MentionsItem struct {
    Value    string // 选中后插入 prefix 后面的值(默认过滤匹配它)
    Label    string // 下拉显示文字, 空则回落 Value
    Disabled bool
}

type MentionsPlacement int

const (
    MentionsPlacementBottom MentionsPlacement = iota // 默认: 锚定前缀行下方
    MentionsPlacementTop                             // 锚定前缀行上方
)

type MentionsEntity struct {
    Prefix string
    Value  string
}

type MentionsOption func(*Mentions)

// 数据 / 值 / 文案
WithMentionsItems(items []MentionsItem)
WithMentionsValue(s string)                 // 初始文本
WithMentionsPlaceholder(s string)
WithMentionsNotFound(s string)              // 默认 "没有找到结果。"
WithMentionsPrefix(prefixes ...string)      // 默认 "@"; 可传多个
WithMentionsSplit(sep string)               // 默认 " "
WithMentionsFilter(fn func(input string, item MentionsItem) bool)
WithMentionsFilterOff()                     // filterOption=false: 显示全部
WithMentionsValidateSearch(fn func(search, split string) bool)

// 行为 / 外观 / 状态
WithMentionsPlacement(p MentionsPlacement)
WithMentionsAutoSize(on ...bool)            // 默认 false; 不传 = 开
WithMentionsRows(n int32)                   // 最小显示行数(autoSize 时生效)
WithMentionsMaxRows(n int32)                // 最大显示行数(超出封顶并滚动)
WithMentionsAutoFocus()
WithMentionsClear(on ...bool)               // allowClear, 默认 false
WithMentionsLoading(on ...bool)
WithMentionsInvalid()
WithMentionsDisabled()
WithMentionsReadOnly()

// 回调
WithMentionsOnChange(fn func(text string))
WithMentionsOnSearch(fn func(text, prefix string))
WithMentionsOnSelect(fn func(item MentionsItem, prefix string))
WithMentionsOnClear(fn func())
WithMentionsOnFocus(fn func())
WithMentionsOnBlur(fn func())
WithMentionsOnOpenChange(fn func(open bool))
WithMentionsOnPressEnter(fn func())

func NewMentions(x, y, cx, cy int32, hParent int, opts ...MentionsOption) *Mentions

Mentions:
  Value() string
  SetValue(s string) *Mentions                 // 程序化写入不回调, 关闭弹层并重算高度
  Items() []MentionsItem
  SetItems(items []MentionsItem) *Mentions     // 弹层开着时原地重建行并重算位置
  SetLoading(v bool) *Mentions
  Open() *Mentions / Close() *Mentions / IsOpen() bool
  SetPlaceholder(s string)
  SetInvalid(v bool) *Mentions / Invalid() bool
  SetDisabled(v bool) *Mentions / Disabled() bool
  SetReadOnly(v bool) *Mentions / ReadOnly() bool
  OnChange(func(string)) *Mentions
  OnSearch(func(text, prefix string)) *Mentions
  OnSelect(func(item MentionsItem, prefix string)) *Mentions
  OnClear(func()) *Mentions
  OnFocus(func()) *Mentions / OnBlur(func()) *Mentions
  OnOpenChange(func(open bool)) *Mentions
  OnPressEnter(func()) *Mentions
  Focus() *Mentions / Blur() *Mentions
  FieldValue() string / SetFieldState(invalid, disabled bool) / FieldDisabled() bool
  // 继承 Input / widget.Edit: GetText / SetFocus / Enable 等

// 静态解析(对应 Mentions.getMentions)
func ParseMentions(text string, prefixes []string, split string) []MentionsEntity
```

### 15.6 交互与键盘

- **触发测量**: 每次文本变化 / 光标移动(键入、粘贴、点击、方向键、选区变化)从**光标前**文本找最后一个前缀; 前缀到光标之间是搜索词; 无前缀、搜索词含 `split`(默认空格)、自定义 `validateSearch` 返回 false → 关闭弹层并清空测量; 有效则过滤候选、弹层打开(即使过滤到 0 条也打开并显示空态); 默认高亮第一条可用项; 搜索词或前缀变化时回调 `OnSearch(search, prefix)`(含刚输入前缀的空搜索词)。已有测量中再次出现同一前缀且中间无空白 / 无其它前缀 / 校验通过时仍沿用原测量(邮箱中的第二个 `@` 属于搜索内容)。
- **键盘**: 弹层打开时 `↑` / `↓` 在**可见且未禁用**条目间循环移动(跳过禁用与隐藏), `Enter` 选中当前高亮(高亮缺失或禁用时落到第一条可用项; 没有任何可用项 / 加载中时只关闭弹层不插入换行), `Esc` 关闭弹层并吞掉本次按键(文本再变化后重新测量); 弹层关闭后所有按键交还原生文本域(Enter 换行、方向键移动光标); `OnPressEnter` 只在弹层未打开时回调。弹层行悬停即高亮, 点击选中(弹层不抢焦点, 焦点始终留在文本框)。
- **选中回填**: 用 `mentionsReplace` 把 `[前缀, 光标)` 替换为 `prefix + value + split`: 前缀前文本以 `split` 结尾时先去掉再补一个(非空时), 光标后文本去掉与已输入搜索词重复的片段并去掉一个前导 `split`, 拼接后光标放到插入段之后; 光标落在已有提及词内部(前缀后、旧名字未走完)时改用整词替换到词尾, 避免选新名字后旧名字残留成两个名字(如 `@alice ` 光标移到 `@` 后选 bob → `@bob `); 随后关闭弹层、`OnChange(新文本)`(文本变化时) → `OnSelect(item, prefix)`, 不触发 `OnSearch`; 其它位置的提及与文本保持不变; 支持同一文本内多次提及与多前缀混用。
- **多行 / 自动大小**: 默认固定高 32(cy 传 0)多行原生 Edit(上下内边距 5 + 行高 22 刚好装下一行, 单行不出滚动条; 内容溢出悬停才出细滚动条); `WithMentionsAutoSize()` 按显示行数(`GetRowCountEx` 含折行)自动长高, `WithMentionsRows` / `WithMentionsMaxRows` 夹取最小 / 最大行数(到上限后停止长高并恢复滚动); 长高只重排最近 ScrollArea 框架 / 窗口; `SetValue` 与换主题同样重算; 自动高度无上限时关闭原生滚动条(内容永远装得下)。
- **定位**: 弹层锚定前缀所在行: 用前缀行列调 `GetPointEx(row, col)` 取该行底边 y 与字符 x, 左对齐前缀 x; `MentionsPlacementBottom`(默认)贴该行下方, 放不下翻到该行上方; `MentionsPlacementTop` 贴该行上方, 放不下翻到下方; 最后夹进显示器工作区; 过滤 / 加载 / 条目变化导致高度变化时保持打开方向并 `Relocate` 回锚点。
- **清除 / 校验 / 禁用 / 只读 / Field**: 开启清除钮后有文本且悬停 / 聚焦时显示, 点击清空文本、关闭弹层、焦点留在文本框, 依次 `OnChange("")` → `OnClear()`; 禁用时整框置灰、关闭弹层、不可聚焦; 只读可聚焦 / 选中复制但不触发测量、不可选条目、不改文本; `SetFieldState(invalid, disabled)` 级联校验与禁用, `FieldValue()` 返回当前文本, `FieldDisabled()` 返回禁用态。
- **受控口径**: 组件内部持有文本; 用户交互(键入 / 选中 / 清除)先更新内部文本再回调; `SetValue` / `SetItems` / `SetLoading` 程序化调用不触发任何回调; `SetItems` 在弹层打开时原地重建行、保留当前搜索词并重算位置(异步搜索路径); 回调参数均为值副本。
- **边界**: 无前缀 / 搜索词非法 / 禁用 / 只读 → 不弹层; 过滤到 0 条显示空态而非关闭; 加载中显示禁用加载行且 Enter 不换行; `prefix` 传空串忽略(全部为空时默认回退 `@`); `split` 传空串关闭分隔符; `cy<=0` 默认高 32; `OnSearch` 只在有效测量且搜索词 / 前缀变化时触发一次。

### 15.7 落地批次

1. **批次 A(P0, 已落地)** — MENT1 / MENT2 / MENT3 / MENT4 / MENT5 / MENT6 / MENT8 / MENT10 / MENT11: `mentions.go`(嵌入 Input 多行 + 纯逻辑引擎 `mentionsFindMeasure` / `mentionsResolveMeasure` / `mentionsReplace` / `matchItem` / `moveActive` / `mentionsRowCol`), `popoverPanel` 非激活弹层 + ScrollArea 条目 + 空态, 前缀触发 / 多前缀 / 过滤 / 选中回填与 split / OnSearch / 键盘与悬停 / 前缀行锚定与翻转 / 禁用只读校验与 Field / 值回调焦点; `input.go` 扩展多行形态支持清除钮(右上角绘制 / 右侧内边距 / 悬停跟踪)。
2. **批次 B(P1, 已落地)** — MENT7 / MENT9 / MENT12 / MENT13: `WithMentionsAutoSize / Rows / MaxRows` 自动高度, `WithMentionsClear` 清除钮 + `OnClear`, `ParseMentions` 静态解析, `WithMentionsLoading` 加载行。
3. 其余按 15.3 不搬(MENT14–MENT18)。每批落地后: 更新本表状态 → `已落地`, 完成记录进 [CHANGELOG.md](../CHANGELOG.md); 不写日期。

### 15.8 实现前探针验证

- **原生多行 Edit 行为(探针实测)**: `GetText()` 换行是 `\n`(非 `\r\n`); `GetLength()` / `GetCurPos()` / `RowColToPos` / `PosToRowCol` 都是 **rune 下标**(中文按 1 计, 换行符占 1); `SetSelect(row,col,row,col)` 空选区返回 false 且不移动光标, 定位光标用 `SetCurPosEx(row,col)`; `SetSelect` 非空范围 + `AddText` 是在选区末尾插入而非替换(替换整段用 `SetText` + `SetCurPosEx`); `GetPointEx(row,col)` 的 y 是该行**底边**(`padTop + (row+1)*lineH`, 行高 = 相邻行 y 差, 与 `GetPointEx(0,0).Y - padTop` 一致), x 是该字符起点; `SetText` / `AddText` 程序化写入不派发 `Edit_Changed`; `Edit_Pos_Changed` 在选区 / 删除等变化时派发, 带 `iPos`(rune 下标)。
- **纯逻辑口径**: 前缀查找取光标前最后一个匹配(多前缀按位置最大, 同位置按配置顺序先到先得); 默认校验 = 搜索词不含 `split`; 默认过滤按 `Value` 不区分大小写包含; `mentionsReplace` 的前后分隔符去重 / 重复搜索词裁剪 / 光标落点与 rc `replaceWithMeasure` 一致(含 `@` 开头、前有空格、前无空格、后接已有文本、多行文本); `ParseMentions` 空格分隔按连续空白 / 换行切分, 只收值非空前缀片段。
- **弹层 / 定位 / 事件**: 弹层非激活不抢文本框焦点(同 Combobox 输入形态); 锚定前缀行, 下方放不下翻上方、上方放不下翻下方并夹进工作区; 过滤高度变化 `Relocate` 回锚点; 宿主窗口点击外部 / 滚轮滚动 / Edit 失焦 / Esc 均关闭弹层; 加载行禁用不可选; 空态不关闭弹层。
- **清除钮 / 自动高度**: 多行清除钮在右上角首行位置, 有文本且悬停 / 聚焦显示, 点 × 清空并依次 `OnChange("")` → `OnClear`; 自动高度按 `GetRowCountEx` 与行高夹在 minRows / maxRows, 到上限后恢复滚动; 长高后只重排最近 ScrollArea 框架 / 窗口。
- **实测(已落地)**: 单测 `components/mentions_test.go` 覆盖上述纯逻辑(前缀查找 / 校验 / 过滤 / 替换 / 活动项移动 / 行列换算 / ParseMentions / 选项默认值 / nil 安全); demo 表单2「提及(Mentions)」卡实机点验: 输入 `hi @al` 弹层锚定 `@` 所在行下方、高亮 Alice, 回车回填为 `hi @alice `(无换行; 多行 Enter 需同时吞 WM_CHAR, 见 DESIGN 第八节 248)、搜索 3 次 / 选中 1 次 / `ParseMentions` 解析 `@alice`; 单行空 / 单行文本时原生滚动条 `range=0` 不显示(探针), 输入换行溢出后 `range=1` 悬停出滚动条; 无匹配 `@zzz` 显示空态"没有找到结果。"且弹层不关; 多前缀 `hi #bo` 点击行回填 `#bob`、自动大小 2→4 行后点清除钮回到 2 行; 异步 `@a` 在 `SetLoading(true)` 期间显示旋转的 `loader-circle` + "加载中..." 禁用行, 完成后过滤 4 条(Charlie 禁用置灰, 两次 ↓ 跳过禁用到 Frank, 回车回填 `@frank`); `placement top` 弹层贴前缀行上方、Esc 关闭且文本保留; `@alice ` 光标 Home+→ 移到 `@` 后弹层打开, 选 bob 整词替换为 `@bob `(不残留 alice); 禁用 / 只读键入不生效; Field 必填空值报错、输入 `@al` 选中 Alice 后校验通过; 亮 / 暗主题下壳体、弹层、高亮 / 禁用 / 空态 / 加载行配色均按令牌渲染。

### 15.9 验收要点

- 批次 A / B 全部落地: 15.2 各 MENT 状态与 15.8 验证项一致; `go test ./...` / `go vet ./...` / `go build ./...` 全绿; `registry.json` 登记 `mentions`(kebab-case, files 含 `mentions.go` + `input.go` + `scrollbar.go` + `group.go` + `filedialog.go` + `popup.go` + `scrollarea.go`, deps 空), 临时项目 `add mentions` 与 `add --all` 后 `go build ./ui` 通过。
- 单测 `components/mentions_test.go` 覆盖: 前缀查找(多前缀 / 取最后 / 同位置顺序)、默认与自定义校验、默认 / 自定义 / 关闭过滤、选中替换(前后分隔符去重 / 重复搜索词裁剪 / 光标落点 / 多行 / 无前缀前文本)、活动项循环跳过禁用、行列换算、`ParseMentions`、选项默认值、nil 安全。
- demo 表单2 页新增「提及(Mentions)」对照卡: 基本用法(成员列表 + OnChange / OnSearch / OnSelect 状态)、多前缀(`@` 与 `#`)、自定义触发校验 / 过滤、异步加载(OnSearch + SetLoading + SetItems)、自动大小 + 清除钮、placement top、禁用 / 只读 / 校验态 / Field 必填; 150% DPI 实机点验亮 / 暗主题。
- 边界口径: 形态变体 / 样式钩子 / JSX Option / ReactNode 内容 / warning / 清除钮配置对象均不做(15.3), 结论与 15.2 一致。
- 文档同步: [DESIGN.md](../DESIGN.md) 组件表 + 语义汇总 + 变体映射 + 已知差异、[README.md](../../README.md) 组件表、[CHANGELOG.md](../CHANGELOG.md) 完成记录、[HANDOFF.md](../HANDOFF.md) 组件覆盖计数。
- 回归与分发: 新增 `mentions.go` / `mentions_test.go`, 改 `components/input.go`(多行清除钮支持) / `demo/form2page.go` / `registry.json`(新增 `mentions` 闭包), 临时项目 `add mentions` 与 `add --all` 后 `go build ./ui` 均通过; 探针窗口 150% DPI 亮 / 暗主题实机截图验证。

