# ANTD-AUDIT — Ant Design 组件特性借鉴台账

> **用途**: 记录从 Ant Design 各组件中**要汲取的交互语义**(不搬视觉), 以及优先级、状态、落地批次与实现前验证点。**后续 Ant Design 组件的特性分析一律加在这里**, 不再散落到会话或临时笔记。
>
> **边界**: 本文只收 Ant Design 借鉴项; shadcn 上游组件的特性缺口在 [COMPONENT-AUDIT.md](COMPONENT-AUDIT.md); 设计原理在 [DESIGN.md](DESIGN.md); 完成记录在 [CHANGELOG.md](CHANGELOG.md)。本文是仓库内部台账, **不随 `xui init` 下发**。
>
> **口径**: **特性照搬、视觉不照搬** —— 触发区 / 弹层 / 条目 / 状态一律按 shadcn 令牌与本地参考实现 (`D:\GOProject\src\ui\shadcn`); antd 的选中底色、字重、尺寸档、变体命名只作语义参考。
>
> **状态**: `待评估`(已分析, 未定是否做) / `待实现`(已定要做, 未排期) / `部分落地`(拆了批次, 部分语义已实现) / `已落地`(实现并验收) / `不做`(明确放弃, 写理由)。
>
> **编号**: 组件前缀 + 序号(如 `CASC1`), 只在本台账内部引用; **不得写进 DESIGN / README / 组件源码注释 / demo 文案**(用户可见文件禁止内部台账编号)。

## 一、组件清单

| # | Ant Design 组件 | 文档 | 本库对应 | 状态 | 备注 |
|---:|---|---|---|---|---|
| 1 | Cascader 级联选择 | [cascader-cn](https://ant.design/components/cascader-cn) | `cascader` | 已落地 | 见第二节; P0 单选核心 + P1 搜索 + P2 多选 + 动态加载 / 内嵌面板全部落地 |
| 2 | AutoComplete 自动完成 | [auto-complete-cn](https://ant.design/components/auto-complete-cn) | `autocomplete`(新建，复用 `combobox` 弹层 / 过滤) | 已落地 | 见第三节; 自由文本 + 实时建议 + 选中回填; AC1–AC12 全部落地 |
| 3 | Checkbox 多选框 | [checkbox-cn](https://ant.design/components/checkbox-cn) | `checkbox`(已有 Checkbox / CheckboxGroup) | 已落地 | 见第四节; 核心三态 + 组联动已有，补齐批量选项 / 横向布局 / 禁用计数 / 焦点回调 |
| 4 | DatePicker 日期选择框 | [date-picker-cn](https://ant.design/components/date-picker-cn) | `date-picker`(已有 DatePicker / Calendar / TimePicker) | 已落地 | 见第五节; 批次 A/B/C 全部落地(粒度 / 格式 / 清除 / 边界 / 尺寸 / 页脚 / 面板控制 / 焦点 / 键盘 / 空端与端点锁定 / 悬停预览 / 周数列) |
| 5 | Slider 滑动输入条 | [slider-cn](https://ant.design/components/slider-cn) | `slider`(已有 Slider) | 已落地 | 见第六节; 批次 A–D 全部落地(刻度 marks·dots·included / startPoint / 数值 Tooltip / keyboard 开关 / 逐 handle 禁用 / 整段拖拽 / 动态增减节点 / 焦点回调) |
| 6 | TimePicker 时间选择框 | [time-picker-cn](https://ant.design/components/time-picker-cn) | `time-picker`(已有 TimePicker) | 已落地 | 见第七节; 批次 A(P1 核心补齐) / B(P2 面板增强) / C(P2 结构扩展: 可输入形态 / 范围时间) 全部落地(格式与秒列 / 步长 / 禁用时间 / 清除钮 / 尺寸 / 禁用 / 键盘 / 12 小时制 / 开合定位 / 焦点 / 预览 / 页脚此刻 / 默认打开值 / 滚动即改 / 可输入 / 范围) |
| 7 | Pagination 分页 | [pagination-cn](https://ant.design/components/pagination-cn) | `pagination`(已有独立组件，另 `datatable` 页脚承担表格分页) | 已落地 | 见第八节; 基础 / 折叠 / 四种形态 / 键盘已有，每页条数切换与总数由 `DataTable` 页脚承担; 批次 A(PAG5 / PAG6 / PAG8 / PAG9)与批次 B(PAG4 / PAG10 / PAG11 / PAG12)全部落地 |
| 8 | Dropdown 下拉菜单 | [dropdown-cn](https://ant.design/components/dropdown-cn) | `menu`(已有 Menu / ContextMenu, 不新增组件; 触发区与分裂按钮用 `button` / `button-group` 组合) | 已落地 | 见第九节; 条目 / 多级 / 12 向定位 / 右键触发 / 可选(Check·Radio) / 禁用 / 开合回调已由现有 `menu` 承担; 分裂按钮与 loading 用 `ButtonGroup + Button + Menu` 组合; 悬停触发 / 箭头 / 自定义内容不搬; 探针确认原生菜单选择事件在关闭后异步派发、受控保持打开不做(见 9.8); demo 对照示例已补 |
| 9 | Menu 导航菜单 | [menu-cn](https://ant.design/components/menu-cn) | `navigation-menu` / `menubar` / `sidebar` / `menu`(已有，不新增组件) | 已落地 | 见第十节; 顶部导航 / 菜单栏 / 内嵌侧栏 / 缩起图标栏由现有组件分担; 批次 A 既有能力对照、批次 B 顶部当前项选中态、批次 C 水平溢出折叠（固定省略号 + MaxWidth）均已落地 |
| 10 | Tabs 标签页 | [tabs-cn](https://ant.design/components/tabs-cn) | `tabs`(已有 Tabs / TabsItem, 不新增组件) | 已落地 | 见第十一节; 受控值 / 禁用 / 行内图标 / 键盘 / 值语义 / 面板显隐 / 指示条滑动 / 点击回调 / 可关闭与可新增页签(批次 A–C)均已落地; 卡片外观 / 尺寸档 / 滑动与折叠菜单 / 自定义页签头不搬 |
| 11 | ColorPicker 颜色选择器 | [color-picker-cn](https://ant.design/components/color-picker-cn) | `color-picker`(已有 ColorPicker) | 已落地 | 见第十二节; 触发区 + SV 方块 / 色相条 / 预设色 / Hex 输入已有; 批次 B(完成事件 / 清除 / 开合回调 / 尺寸与禁用 API / Field)与批次 C(编码格式 / 透明度 / 分组预设 / 定位 / 焦点 / 键盘 / 紧凑触发区)全部落地; 渐变色 / Color 对象 / panelRender / hover 触发不搬 |
| 12 | Transfer 穿梭框 | [transfer-cn](https://ant.design/components/transfer-cn) | `transfer`(新建) | 已落地 | 见第十三节; 双栏穿梭 / 全选三态 / 搜索 / 单向 / 分页 / 校验与 Field / 键盘全部落地; 自定义渲染 / 自定义操作文案 / 样式钩子不搬 |
| 13 | InputNumber 数字输入框 | [input-number-cn](https://ant.design/components/input-number-cn) | `input-number`(新建，基于 `input` 的壳体 / 原生 Edit / 附加件钩子) | 已落地 | 见第十四节; 值域·步进·精度 / 高精度 stringMode / formatter·parser·decimalSeparator / 清除 / 滚轮 / 失焦提交 / 拨轮 / 前缀后缀 / 尺寸 / 校验与 Field / 键盘与焦点全部落地; 形态变体 / 样式钩子 / addon / warning 不搬 |
| 14 | Mentions 提及 | [mentions-cn](https://ant.design/components/mentions-cn) | `mentions`(新建，复用 `input` 多行壳体 + `popoverPanel` 弹层 + `ScrollArea`) | 已落地 | 见第十五节; 前缀触发 / 多前缀 / 过滤 / 选中回填与 split / OnSearch 异步 / 键盘 / 自动大小 / 定位 / 清除 / 校验·禁用·只读与 Field / ParseMentions 全部落地; 形态变体 / 样式钩子 / JSX Option / warning 不搬 |
| 15 | Radio 单选框 | [radio-cn](https://ant.design/components/radio-cn) | `radio` / `radio-group`(已有 Radio / RadioGroup) | 已落地 | 见第十六节; 组值 / 禁用 / 只读 / 校验 / Field / 键盘已有; 补齐批量 options / block / 按钮样式(描边·实心·尺寸) / 焦点回调; 样式钩子与 DOM 属性不搬 |

> 新组件: 在上表末尾追加一行, 并在下文新增同名小节(格式见文末模板)。

## 二、Cascader

### 2.1 结论

antd Cascader 的价值在**单浮层内多列级联 + 路径值 + 平铺路径搜索 + 多选级联勾选 + 动态加载 + 内嵌面板**; 视觉全部换成 shadcn: 触发区同 Select, 弹层同 Popover / Combobox, 条目同 ComboboxItem, 多选 chips 同 Combobox chip; 内嵌面板(无浮层)复用同一套列 / 搜索 / 键盘逻辑, 卡片外观同 Popover。不做 TreeSelect 式的树形浏览 —— 级联选择保持"列"的形态。

### 2.2 特性汲取表

| 编号 | 特性 | antd 语义 | 本库处理 | 优先级 | 状态 |
|---|---|---|---|---|---|
| CASC1 | 多列级联 | 点父项在右侧展开下一列, 叶子即完成; 只显示当前路径经过的列 | 原样吸收, 弹层内横向排列多列 | P0 | 已落地 |
| CASC2 | 路径值 | `value` 是路径数组, 触发区默认 `浙江 / 杭州 / 西湖`, `displayRender` 可自定义 | `[]string` 路径 + 可配置分隔符 / 格式化 | P0 | 已落地 |
| CASC3 | 叶子提交 | 单选默认只有叶子能完成选择并关闭弹层 | 原样吸收 | P0 | 已落地 |
| CASC4 | 展开方式 | `expandTrigger: click`(默认) / `hover` | 吸收为选项; 默认 click, hover 只换预览列、不提交 | P0 | 已落地 |
| CASC5 | 清除 | `allowClear` 默认开, 有值悬停显示 ×, 点击清空且不打开 | 吸收, 与 Combobox 清除钮同规格 | P0 | 已落地 |
| CASC6 | 节点禁用 | 节点 `disabled`, 可高亮浏览但不能展开 / 提交 | 吸收; 禁用节点置灰、不参与悬停高亮、不可展开 / 提交; 其整棵子树在搜索中也不可选。多选的 `disableCheckbox` 归入 CASC13 | P0 | 已落地 |
| CASC7 | 键盘 | 方向键在列间移动、Enter 选中、Esc 关闭 | 吸收并补全: `↑↓` 列内, `→` 进子列, `←` 回父列, `Home/End`, `Enter` 提交 / 展开, `Tab` 离开 | P0 | 已落地 |
| CASC8 | 定位与开合 | 四角 placement、`open` / `defaultOpen` / `onOpenChange` | 取 `side(top/bottom) + align + sideOffset`, 放不下翻转并夹进工作区; 打开时恢复上次路径 | P0 | 已落地 |
| CASC9 | 搜索 | 输入后列视图切成完整路径平铺结果; 默认匹配路径任一层; `limit` 50; 与 `loadData` 互斥 | 吸收; 搜索行放**弹层顶部**(Command 形态), 结果行显示完整路径, 空态"没有找到结果。"; 禁用节点及其子树不进入结果 | P1 | 已落地 |
| CASC10 | changeOnSelect | 单选时可只选父级, 点哪层提交到哪层 | 吸收并改成"临时值"模型: 单击父级触发区显示该路径(淡色)并展开下一列, 双击同一父项或点外部才确认; Esc 取消; 叶子仍单击提交; 确认前不触发 `OnChange`, 不写入 `Value` | P1 | 已落地 |
| CASC11 | 空态 | `notFoundContent`, 中文"暂无数据" | 吸收 | P1 | 已落地 |
| CASC12 | 尺寸 / 校验 / 禁用 / 只读 | `size` 三档、`status: error/warning`、整体 `disabled` | 只取 default 32 / sm 28、`aria-invalid`、整体禁用、只读(可浏览不可选); 不做 warning | P1 | 已落地 |
| CASC13 | 多选 | 每级复选框, 父勾选级联后代、半选态; 值始终是**叶子集合**; `showCheckedStrategy` 只影响触发区回填 | 吸收; `SHOW_PARENT` / `SHOW_CHILD`, 默认 `SHOW_PARENT`; 禁用节点与其子树不参与聚合; 多选忽略 `changeOnSelect`; chips 可单个移除、溢出 "+N" | P2 | 已落地 |
| CASC14 | 搜索联动多选 | 搜索结果行带复选框, 切换勾选但弹层不关 | 吸收, 随 CASC13 一起落地; 结果只列叶子, 勾选后搜索词 / 焦点 / 弹层保持 | P2 | 已落地 |
| CASC15 | 动态加载 | `loadData(selectedOptions)` + `isLeaf`; 加载中显示 loading 图标; 与搜索互斥 | 吸收: `WithCascaderLoadData` + `CascaderNode.IsLeaf`; 未加载节点显示展开箭头, 点击 / 悬停展开 / 键盘展开时异步加载, 加载中行尾旋转图标, 回调返回 children 写入并展开, 空回调转叶子; 与搜索互斥 | P2 | 已落地 |
| CASC16 | 内嵌面板 | `Cascader.Panel`, 无浮层, 放表单 / Dialog 里 | 吸收: `NewCascaderPanel` / `CascaderPanel`, 无浮层, 复用同一套列 / 搜索 / 键盘 / 多选逻辑, 尺寸传 0 的轴自适应列与搜索态 | P2 | 已落地 |

### 2.3 不搬

- **antd 视觉**: `#e6f4ff` 选中底、600 字重、111px 列宽、40/32/24 尺寸、四角 placement、`filled / underlined / borderless` 变体 —— 全部换成 shadcn 令牌。
- **React / DOM 专属 API**: `fieldNames`、`classNames / styles`、`popupRender`、`optionRender(ReactNode)`、`getPopupContainer`、`maxTagCount="responsive"`、服务端搜索 —— Go 侧不需要; 真要每项自定义绘制, 后续单开绘制钩子。
- **warning 状态**: shadcn 只有 `aria-invalid`(destructive), 不做 warning。
- **自定义 prefix / suffix / expand / loading 图标**: 先用固定 lucide(`chevron-right` / `check` / `x` / `search` / `minus` / `loader-circle`), 确有需求再开图标名参数。
- **TreeSelect 化**: 不做树形展开 / 折叠 / 连接线; 需要树形浏览用 `tree`。

### 2.4 shadcn 映射

```
┌──────────────────────────────────┐
│ 🔍 搜索...                        │ ← P1, 有搜索时
├──────────┬──────────┬────────────┤
│ 浙江   › │ 杭州   › │ 西湖    ✓  │
│ 江苏   › │ 宁波     │ 萧山       │
│ 安徽     │ 温州     │ …          │
└──────────┴──────────┴────────────┘
```

| 部位 | 规格 |
|---|---|
| 触发区 | 与 Select 同款: h-8 / sm h-7、rounded-lg、border-input、px-2.5、text-sm、占位符 muted、ChevronDown 16; focus-visible ring-3 ring-ring/50; invalid destructive |
| 弹层 | 复用 `popoverPanel`: bg-popover、rounded-lg、foreground/10 ring、shadow-md、p-1; 列间 1px border, 每列独立 `ScrollArea`, 列宽按最长文字量夹在 160–240, 列高上限 320 |
| 条目 | ComboboxItem 同款: h-7、rounded-md、px-1.5、text-sm; 当前操作路径实底(accent 混前景色), 悬停另一项标准 accent 浅底; 父项右侧 ChevronRight, 已提交叶子右侧 Check; 禁用 opacity-50 |
| 搜索行 | h-9、底部分隔线、Search 图标 16、无边框输入(Command 风格) |
| 多选 chips | h-21、rounded-sm、bg-muted、text-xs、px-1.5、X 移除; 溢出 "+N" |
| 空态 | 居中、text-sm、muted |
| 分隔线 / 空白 | 纯装饰元素必须 `EnableMouseThrough(true)` + `EnableFocus(false)` + `EnableDrawFocus(false)`(见 DESIGN 210) |

### 2.5 建议 API

```go
type CascaderNode struct {
	Value    string
	Text     string
	Children []*CascaderNode
	Disabled bool
	IsLeaf   bool // 动态加载: true=叶子; 无 Children 且 false 的节点待加载(空回调 done 后转叶子)
}

func NewCascader(x, y, cx, cy int32, hParent int, opts ...CascaderOption) *Cascader

// 数据 / 值 / 显示
WithCascaderNodes(nodes []*CascaderNode)
WithCascaderValue(path []string)
WithCascaderPlaceholder(s string)
WithCascaderSeparator(s string) // 默认 " / "
WithCascaderDisplayText(fn func(path []*CascaderNode) string)

// 行为
WithCascaderChangeOnSelect()
WithCascaderExpandOnHover()
WithCascaderClear(on bool) // 默认 true
WithCascaderSearch()
WithCascaderSearchLimit(n int)
WithCascaderLoadData(fn func(path []*CascaderNode, done func([]*CascaderNode))) // 与 Search 互斥(done 可跨 goroutine)

// 多选(批次 C 已实现)
WithCascaderMultiple()
WithCascaderCheckedStrategy(s CascaderCheckedStrategy) // 默认 CascaderShowParent / CascaderShowChild
WithCascaderMaxTagCount(n int)
WithCascaderValues(paths [][]string)

// 外观 / 状态 / 定位
WithCascaderSize(SelectSize)
WithCascaderInvalid()
WithCascaderDisabled()
WithCascaderSide(PopoverSide)
WithCascaderAlign(PopoverAlign)
WithCascaderSideOffset(px int32)

// 方法
Value() []string
Values() [][]string            // 多选: 全部已选叶子路径(树序)
SetValue(path []string) *Cascader
SetValues(paths [][]string) *Cascader
SelectedPath() []*CascaderNode
SetNodes(nodes []*CascaderNode) *Cascader
Nodes() []*CascaderNode
Open() / Close() / IsOpen()
OnChange(fn func(path []*CascaderNode, values []string)) *Cascader
OnValuesChange(fn func(paths [][]*CascaderNode, values [][]string)) *Cascader // 多选变化
OnOpenChange(fn func(open bool)) *Cascader
SetInvalid(bool) / SetDisabled(bool) / SetReadOnly(bool)
SetPlaceholder(string) / FitWidth()
SetFieldState(invalid, disabled bool) // Field 集成
FieldValue() string                   // Field 必填校验: 单选路径拼字符串, 多选叶子路径以 "," 连接

// 内嵌面板(批次 D 已实现): 无浮层, 值 / 回调 API 同 Cascader, 排版方法转发到卡片宿主
type CascaderPanel struct { *Cascader }
func NewCascaderPanel(x, y, cx, cy int32, hParent int, opts ...CascaderOption) *CascaderPanel // cx/cy 传 0 的轴自适应
```

### 2.6 交互与键盘

- **打开**: 点触发区 / `↓` / `Enter`; 有值时沿已选路径恢复列, 无值时只显示第一列; 每列自动滚到高亮项。
- **关闭**: `Esc`、`Tab`、点外部失焦、叶子提交(单选)。搜索中 `Esc` 先清搜索, 再按一次才关弹层。
- **展开**: click 模式下点父项展开子列; hover 模式悬停只切换预览列, 点叶子才提交。被展开的父项属于当前操作路径(实底, 见下一条)。
- **悬停与选中底色**: 当前操作路径(点击 / 键盘 / 打开时按已选路径恢复)用 `Accent` 混 6% `PopoverForeground` 的实底; 鼠标悬停另一项用标准 `Accent` 浅底, 两种颜色区分。强高亮只跟当前操作路径 —— 点另一个父项或方向键移开后旧行立刻恢复; 勾只属于"选中路径"(通常是已确认值, `changeOnSelect` 有临时值时是临时值), 移开高亮后旧值只留勾, 不会出现"上面那一行还亮着 / 还打着勾"。鼠标移出列表后浅底留在最后停留项(Select 同), 键盘接管时清掉, 禁用行不写入悬停态。
- **changeOnSelect**: 单击父级先生成临时值 —— 触发区用淡色显示该路径并展开下一列, 但不算选中、不触发 `OnChange`; 双击同一父项(500ms 内)或单击弹层外部空白才确认; Esc 取消。叶子仍单击直接提交; 键盘 `Enter` 视为明确确认, 父项也直接提交。`HasPending` / `PendingValue` 可读临时值。
- **单选**: 叶子右侧 Check; 触发区路径的分隔符用 muted, 段名用 foreground。
- **多选**: 每行左侧自绘 16px 复选框(勾 / 半选 Dash), 不叠真实 Checkbox 控件; 点复选框或叶子行切换勾选、点父项文字只展开子列; 父勾选级联全部可选后代(禁用子树不参与聚合), 子项变化回算父级三态(全选 / 半选 / 未选, 无可选叶子的节点视为禁用); 值始终是叶子路径集合, `SHOW_PARENT`(默认) / `SHOW_CHILD` 只改触发区 chips 的回填; chips 可单个移除, 溢出 "+N"; `WithCascaderMaxTagCount` 限制显示枚数; 弹层在勾选后不关闭; 多选忽略 `changeOnSelect`, 变化走 `OnValuesChange`(不触发 `OnChange`); 搜索框为空时 `Backspace` 删末尾 chip。
- **搜索**: 默认匹配路径任一层文字(不区分大小写), 上限 50 条; 结果行显示完整路径; 禁用节点及其整棵子树不进入结果; 多选时结果行带复选框, 切换后弹层不关、搜索词与焦点保持; 有 `LoadData` 时按 antd 语义与搜索互斥(同时配置时搜索关闭)。
- **动态加载**: 未加载的非叶子节点显示展开箭头; 点击(或悬停展开 / 键盘 `→` / `Enter`)时行尾换成旋转图标并调用 `LoadData(path, done)`; `done(children)` 可在任意 goroutine 调用, 返回后写入 `Children` 并按发起意图展开子列; `done(nil)` / 空切片表示没有下级, 节点转为叶子, `changeOnSelect` 之外的下一次点击可直接提交; 多选里点复选框触发加载并在返回后完成勾选(未加载分支不算"全选", 父级保持半选), 点文字只加载并展开; 已加载的数据跨开合保留。
- **内嵌面板**: `NewCascaderPanel` 无浮层、没有开合动作, 列 / 搜索 / 键盘 / 多选与触发区模式一致; 点击条目或卡片空白获得键盘焦点(已登记 Tab 站点), `Esc` 在搜索中先清词; `cx / cy` 传 0 的轴随可见列与搜索态自动调整尺寸并通知祖先流式容器重排, 缩小后用整窗重绘避免旧边框 / 分隔线残影。
- **键盘**: `↑↓` 列内移动(跳过禁用), `→` 进子列, `←` 回父列, `Home/End` 首末, `Enter` 提交 / 展开, `Tab` 关闭。
- **宽度**: 弹层宽度随列增长; 总宽超出工作区时夹取, 必要时减少同时显示的祖先列(实现时确认交互)。

### 2.7 落地批次

1. **批次 A(P0 单选核心)** — 已落地: 多列 + 展开 + 键盘 + 清除 + 禁用 + invalid + 空态; changeOnSelect 与同批完成。
2. **批次 B(P1 搜索)** — 已落地: 弹层搜索行 + 平铺路径 + 空态 + 键盘联动; Esc 先清词再关弹层。
3. **批次 C(P2 多选)** — 已落地: 复选框级联 / 半选 + chips + 回填策略 + 搜索联动 + MaxTagCount / Backspace 移除末尾 chip。
4. **批次 D(P2 动态加载 / 内嵌面板)** — 已落地: `WithCascaderLoadData` + `IsLeaf` + 行尾旋转图标 + 空回调转叶子 + 与搜索互斥; `NewCascaderPanel` 内嵌面板复用列 / 搜索 / 键盘 / 多选逻辑, 自动尺寸随列更新并通知祖先重排。

每批落地后: 更新本表状态 → `已落地`, 完成记录进 [CHANGELOG.md](CHANGELOG.md); 不写日期。

### 2.8 实现前探针验证

- 一个 `popoverPanel` 里放多个 `ScrollArea`(每列一个)时, 滚轮是否按光标所在列滚动、滚动条显隐是否互不干扰。
- 弹层宽度随列增长: `popoverPanel` 创建时固定尺寸, 需要 `resize` + `Relocate` + 重新量宽, 验证不闪、不跳。
- 弹层内搜索 `Edit` 的键盘事件: 方向键 / Esc 先经 Edit, 再转给弹层; 参考 `combobox_search.go` 的现有做法。
- 自绘复选框的半选态与行高亮叠加效果; 列间分隔线关掉焦点三件套(见 DESIGN 210)。
- 150% DPI 下触发区、列宽、条目高度与 Select / Combobox 的像素对照。
- 弹层开着时切主题: 弹层窗口要自己订阅主题重绘(见 DESIGN 58)。

**实测(P0+P1)**: 已用 demo 表单7 页真实点击验证 —— 多列展开 / 叶子提交 / changeOnSelect(单击父级淡色临时值并展开、双击确认关闭、点外部确认、Esc 取消) / 悬停预览 / 清除 / 搜索(含无结果空态与 Esc 清词) / 键盘跨列 / 禁用·invalid·只读·sm; 18 项的列出现滚动条且滚轮按光标所在列滚动; 弹层随列与搜索态缩放并重定位, 无闪烁; 搜索 Edit 的方向键 / Enter / Esc 正常转给列表; 当前操作路径与悬停项用两种深浅的底色区分, 点另一父项后旧路径底色消失、已提交叶子保留勾; 禁用项悬停不高亮; sm 路径单行裁剪。仍待验收: 150% DPI 像素对照、工作区边缘翻转、超长路径裁切。

**实测(批次 C 多选)**: 已用 demo 表单7 页「多选」卡片与亮 / 暗主题真实操作验证 —— 父级复选框全选级联(浙江下全部可选叶子)、叶子取消后父级与中间层转为半选(减号)、禁用节点复选框与文字置灰且不可点; 弹层勾选后保持打开, 多选搜索(杭州)结果行带复选框且切换后弹层 / 搜索词 / 焦点保持, Esc 清词回到列视图, 搜索框为空时 Backspace 移除末枚 chip; `SHOW_PARENT` 全选父级收敛为父级路径 chip、`SHOW_CHILD` 逐叶子列出、`MaxTagCount(2)` 折叠成 "+N"、chip × 单个移除; 键盘 ↓ 移光标 + 空格切换勾选; 只读多选可展开浏览但勾选与移除 chip 不生效; 禁用多选点击不弹层; 暗色下未选复选框 / 选中 primary 底 / chip 令牌正常; `go test ./...` / `go vet ./...` 全绿, `add cascader` 闭包编译通过。仍待验收: 超长 chips 窄容器溢出、150% DPI 像素对照。

**实测(批次 D 动态加载 / 内嵌面板)**: 已用 demo 表单7 页新卡片真实操作验证 —— 动态加载: 未加载省份显示展开箭头, 点击后行尾出现旋转图标, 约 700ms 后加载出城市并展开下一列; 城市本身可继续加载(杭州 → 西湖 / 上城), 叶子提交后触发区与当前值更新; 广东 `done(nil)` 空结果后箭头消失且不再保留旧子列, 再次点击可提交; 键盘 `↓` + `Enter` 也能触发加载并收列; 内嵌面板: 初始按已选路径展开 3 列 + 搜索行, 点击 / 收起列时卡片宽度与高度自动收缩且无旧边框残影(卡内后续文字自动上移), 点击条目或空白后 `←` 可跨列返回, 搜索"杭州"切平铺结果并自动加宽, 点结果提交后勾更新、再次 `Esc` 清词回到列视图; 暗色主题下面板卡片底色 / 边框 / 搜索行 / 勾选正常; `go test ./...` / `go vet ./...` 全绿, `add cascader` 闭包编译通过。仍待验收: 150% DPI 像素对照、多选 + 动态加载组合的视觉验收。

### 2.9 验收要点

- 触发区与 Select 同尺寸档像素一致; 条目与 ComboboxItem 同高、同圆角、同悬停底色。
- 多列展开 / 收起、路径高亮、键盘跨列、搜索平铺、清除、禁用、invalid 全部可用。
- 多选: 父勾选级联、半选、策略回填、chips 移除 / 溢出。
- 动态加载: 未加载箭头、加载中旋转图标、回调展开 / 空回调转叶子、与搜索互斥。
- 内嵌面板: 无浮层、自动尺寸随列 / 搜索态更新、键盘与搜索可用、暗色正常。
- 窗口缩放与工作区夹取; 暗色主题; 150% DPI。
- 分隔线 / 空白 / 列容器点击不出现原生焦点框。
- `Field` 必填与校验联动(`FieldValue` / `SetFieldState`)。
- `registry.json` 登记为 `cascader`(kebab-case), 逐组件单独安装 + `go build ./ui` 通过; demo 新增页面。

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
3. 其余按 3.3 不搬。每批落地后: 更新本表状态 → `已落地`, 完成记录进 [CHANGELOG.md](CHANGELOG.md); 不写日期。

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

## 四、Checkbox

### 4.1 结论

antd Checkbox 值得汲取的是**组批量 options、组级禁用、全选三态联动与焦点回调**；视觉与三态交互本库已有 shadcn / Base UI 权威实现。现有 `Checkbox`（三态、disabled、readOnly、可否决 `OnCheckedChange`、invalid、纯指示器 40×32 热区、选择卡片 / Field 适配）与 `CheckboxGroup`（组值、父项三态联动、`Attach` 跨层条目、组级禁用 / 校验、间距）已覆盖大部分语义；本次缺口集中在 CheckboxGroup 的批量条目（CB4）、父项三态计数排除禁用子项（CB7）、横向布局（CB10），以及 Checkbox 的焦点回调（CB11）。结论：**不新增组件**，就地补在 `checkbox.go` / `checkboxgroup.go`。

### 4.2 特性汲取表

| 编号 | 特性 | antd 语义 | 本库处理 | 优先级 | 状态 |
|---|---|---|---|---|---|
| CB1 | 受控 / 非受控 checked | `checked` / `defaultChecked` / `onChange(e.target.checked)`；受控值由外部状态回写 | 已落地：`WithCheckboxChecked`(初始直接落位不播过渡) / `SetChecked` / `Checked` / `OnChange(func(bool))`；另有可否决 `OnCheckedChange(func(bool) bool)`，程序化 `SetChecked` 不经过否决 | P0 | 已落地 |
| CB2 | 单条禁用 | `disabled` 失效状态 | 已落地：`WithCheckboxDisabled` / `SetDisabled` / `Disabled`；50% 透明、不可点击 / 聚焦、not-allowed 指针 | P0 | 已落地 |
| CB3 | 不确定态 | `indeterminate` 只负责样式控制，用于全选半选；可与 `checked` 同时给 | 已落地：`WithCheckboxIndeterminate` / `SetIndeterminate` / `Indeterminate`，减号同选中配色；按 Radix / Base UI 互斥三态处理（设 indeterminate 清 checked，用户点击 / 空格后落到选中）；不搬"与 checked 同时为 true 的独立样式位" | P0 | 已落地 |
| CB4 | 组 options 批量 | `options: string[] \| Option[]{label, value, disabled?}`，从数组生成组内条目 | 已落地：`CheckboxItem{Value, Text, Disabled}` + `WithCheckboxGroupItems(...)` / `AddItems(...)`；`Text` 空回落 `Value`，`Disabled` 等价 `WithCheckboxDisabled()`，组级禁用 / 校验 / 初始值照常级联 | P1 | 已落地 |
| CB5 | 组值 | `value` / `defaultValue` / `onChange(checkedValue[])` | 已落地：`WithCheckboxGroupValues` / `Values` / `SetValues` / `OnChange(func([]string))` / `FieldValue`（逗号连接）；值顺序按条目加入顺序；`SetValues` 程序化写入不触发回调 | P0 | 已落地 |
| CB6 | 全选 / 半选联动 | 官方"全选"示例用 `indeterminate` + 受控数组手动算父项 | 已落地：`CheckboxGroup.SetParent(parent)` 自动同步父项（全选 / 半选 / 未选），点父项把所有可切换子项切成同一状态 | P0 | 已落地 |
| CB7 | 禁用子项与父项三态 | 官方示例未给内置语义 | 已落地：`syncParent` 只统计可切换条目（禁用子项不参与，没有可切换条目时父项保持未选），`onParentChange` 仍只切可用子项 | P1 | 已落地 |
| CB8 | 组级禁用 | `Checkbox.Group disabled` 整组失效 | 已落地：`WithCheckboxGroupDisabled` / `SetDisabled` → 条目与父项一起禁用；重新启用按禁用前各条目自己的状态恢复（单独禁用的条目不会被误开）；禁用期间新增条目自动禁用 | P0 | 已落地 |
| CB9 | 嵌套 Checkbox + 外部布局 | 官方"布局"示例把 `Checkbox` 嵌在 `Checkbox.Group` 内，再配 Row/Col 栅格 | 已落地：`Attach(c, value)` 允许条目放在任意容器（Field / 行 / 列 / 选择卡片）并按组值参与联动；`Add` 仍用于直接子项 | P1 | 已落地 |
| CB10 | 组横向排列 | antd 用 Grid/Col 做多列布局 | 已落地：`WithCheckboxGroupHorizontal()` / `SetHorizontal(bool)` / `Horizontal()`，横向条目按文字自然宽、竖向铺满，主题切换重新量宽；多列网格由外层流式布局行 + 多个组组合，不内置 Grid/Col | P1 | 已落地 |
| CB11 | onFocus / onBlur 与 focus() / blur() | `onFocus` / `onBlur` 回调与方法 `focus()` / `blur()` | 已落地：`OnFocus(func())` / `OnBlur(func())`（挂 `AddEvent_SetFocus` / `AddEvent_KillFocus`，参考 Rating）与 `Blur()`（宿主窗口 `XWnd_SetFocusEle(hWnd, 0)` 归还焦点）；禁用时不触发 | P2 | 已落地 |
| CB12 | 表单绑定 | `Form.Item` 需 `valuePropName="checked"`（默认绑 `value`，对 Checkbox 不适用） | 已落地：`Field.Attach(Checkbox / CheckboxGroup)` 自动级联禁用 / 校验 / 焦点环代理；`FieldValue()` 单选框选为 `"1"`、组返回逗号连接值，必填校验直接可用，无需 valuePropName 这类映射配置 | P1 | 已落地 |

### 4.3 不搬

- **antd 视觉**：蓝色 `#1677ff` 勾选、antd 字号 / hover 描边、主题 token —— 已按 `checkbox.tsx` 落地 shadcn 令牌，不换 antd 皮肤。
- **`classNames` / `styles` 语义 DOM**：`root / icon / label` 的对象 / 函数式样式是 React / DOM 概念，不做组件级样式钩子。
- **任意 ReactNode 标签**：本库 `text` 为纯文本内嵌绘制；复杂行用独立 `Label` / `FieldChoiceCard` / 布局容器组合（已有 `BindToggle` / `BindFor` / 选择卡片）。
- **`CheckboxChangeEvent` 事件对象**：`e.target.checked` 在 Go 侧直接是 `OnChange(func(checked bool))`；可否决语义用 `OnCheckedChange`。
- **`name` / 原生表单提交 / ConfigProvider 级联**：桌面无 DOM 表单，绑定与校验由 Field 系列承担。
- **`indeterminate` 纯样式独立位**：不与 `checked` 同时成立；按 Base UI / Radix 互斥三态处理（设 `indeterminate` 清 `checked`）。
- **Grid / Col 栅格**：布局归外层流式布局容器，不在 CheckboxGroup 内建栅格系统；组只补横向排列（CB10）。
- **number / boolean 组值**：组值统一 `string`（与 `FieldValue` / `SelectItem` 一致），数值由调用方格式化。

### 4.4 shadcn 映射

```
□ 未选（border-input）        ☑ 选中（bg-primary + 白勾）
⊟ 半选 / 不确定（bg-primary + 减号）
全选 ── CheckboxGroup.SetParent ──> 子项全选 = 选中 / 部分 = 半选 / 全不选 = 未选
```

| 部位 | 规格 |
|---|---|
| 指示器 | size-4（16）rounded-[4px]；未选 border-input（暗色 bg-input/30）；选中 / 半选 bg-primary + border-primary，勾 / 减号 primary-foreground；focus-visible border-ring + ring-3 ring-ring/50；invalid 常驻 ring-destructive/20（暗色 /40）且红边优先；disabled 各图层 50% |
| 文字 / 标签 | 8px 间距、text-sm foreground；禁用 muted；元素左 4px 起；点击文字与指示器等价切换 |
| 纯指示器 | 16 方框居中在 40×32 热区；外部标签用 `BindToggle` / `BindFor` 关联 |
| 组 | 竖向 gap-2（8）、条目铺满；横向同 gap 8、条目按文字自然宽（对齐 RadioGroup）；组是纯布局容器，不画底、不聚焦 |
| 状态 / 过渡 | 勾选过渡走运行时 `HoverItem`（无定时器）；组级 disabled / invalid 级联到条目与父项，重新启用恢复条目自身禁用状态 |

### 4.5 现有与建议 API

```go
// 已有: Checkbox（checkbox.go）
func NewCheckbox(x, y, cx, cy int32, text string, hParent int, opts ...CheckboxOption) *Checkbox
WithCheckboxChecked(v bool) / WithCheckboxIndeterminate() / WithCheckboxDisabled()
WithCheckboxReadOnly() / WithCheckboxInvalid()
Checked() / SetChecked(v bool) / Indeterminate() / SetIndeterminate(v bool)
SetDisabled(v bool) / Disabled() / SetInvalid(v bool) / Invalid()
SetFocusRingProxy(v bool) / FocusRingProxy() / Toggle() / FitWidth()
SetBackdrop(fn func(*xui.Theme) xui.Color)
OnChange(fn func(checked bool)) / OnCheckedChange(fn func(checked bool) bool)
FieldValue() / SetFieldState(invalid, disabled bool)

// 新增: Checkbox 焦点（CB11）
OnFocus(fn func()) *Checkbox
OnBlur(fn func()) *Checkbox
Blur() *Checkbox // 把焦点归还宿主窗口，不改变勾选态

// 已有: CheckboxGroup（checkboxgroup.go）
func NewCheckboxGroup(hParent int, opts ...CheckboxGroupOption) *CheckboxGroup
WithCheckboxGroupValues(values ...string) / WithCheckboxGroupDisabled()
WithCheckboxGroupInvalid() / WithCheckboxGroupSpacing(px int32)
Add(value, text string, opts ...CheckboxOption) *Checkbox
Attach(c *Checkbox, value string) *Checkbox // 跨层条目（Field / 布局容器 / 选择卡片）
SetParent(parent *Checkbox) *CheckboxGroup  // 全选 / 半选联动
Values() []string / SetValues(values ...string) / OnChange(fn func(values []string))
SetDisabled(v bool) / Disabled() / SetInvalid(v bool) / Invalid() / SetSpacing(px int32)
SetFocusRingProxy(v bool) / FieldValue() / SetFieldState(invalid, disabled bool)

// 新增: 批量条目（CB4）与横向布局（CB10）
type CheckboxItem struct {
	Value    string
	Text     string // 空回落 Value（对应 antd string[] options）
	Disabled bool
}
func WithCheckboxGroupItems(items ...CheckboxItem) CheckboxGroupOption
func (g *CheckboxGroup) AddItems(items ...CheckboxItem) *CheckboxGroup
func WithCheckboxGroupHorizontal() CheckboxGroupOption
func (g *CheckboxGroup) SetHorizontal(v bool) *CheckboxGroup
func (g *CheckboxGroup) Horizontal() bool
```

### 4.6 交互与键盘

- **切换**：鼠标点击控件任意位置（指示器 / 文字）与空格切换；`Enter` 不切换（与原生 checkbox / Radix 一致）；`Toggle()` 供选择卡片 / 外部标签调用；不确定态用户切换落到选中；只读保留焦点但点击 / 空格不改状态；禁用不可聚焦、不可点。
- **否决与回滚**：`OnCheckedChange` 任一回调返回 false 即取消本次切换，回滚原生 Button 已写下的勾选位并保留进入前的不确定态（见 DESIGN 8.198）；程序化 `SetChecked` / `SetIndeterminate` 不经否决、不触发 `OnChange`。
- **焦点与反馈**：Tab 站点已登记（`xui.AttachWindow`）；focus-visible 灰环只在键盘焦点时画，invalid 红环常驻且优先；外层选择卡片 / FieldLabel 用 `SetFocusRingProxy(true)` 代理环；勾选过渡走运行时过渡（无定时器）；`SetBackdrop` 跟随宿主底色（表格行 / 卡片选中态）。
- **组联动**：父项三态按可切换子项统计（CB7 修复后：全选 = 选中、部分 = 半选、全不选 = 未选；无可用子项保持未选）；点父项只切换可用子项，且只在组值实际变化时通知一次；`CheckboxGroup.OnChange` 按条目加入顺序回传值；组级禁用 / 校验 / 间距 / 焦点环代理透传条目与父项；批量条目（CB4）与逐条 `Add` 等价（顺序、初始值、禁用 / 校验级联一致）。
- **横向布局（CB10）**：与 `RadioGroup` 同款 —— 横向条目按文字量出的自然宽设固定宽、竖向 `ItemFill`；`Attach` 到外层容器的条目宽度交给宿主；主题切换重算宽度；运行时 `SetHorizontal` 立即 relayout；组高始终自撑，组容器不聚焦。
- **焦点回调（CB11）**：`OnFocus` / `OnBlur` 只在真实焦点进入 / 离开时各触发一次（点击聚焦、Tab、`SetFocus` / `Blur`），禁用不触发；`Blur()` 把焦点交还宿主窗口（参考 Rating），不改变勾选态。
- **标签 / Field**：内嵌文字点击即切换；外部标签 `Label.BindFor` 只聚焦、`Label.BindToggle` 聚焦并切换；`Field.Attach` 自动 `SetFieldState` 级联 invalid / disabled，`FieldValue` 单个返回 `"1"` / `""`、组返回逗号连接值；`FieldChoiceCard` 整卡点击等价 `Toggle` 且指示器底色跟随卡片。

### 4.7 落地批次

1. **批次 A(P1 组能力)** — 已落地: CB4 批量条目（`CheckboxItem` / `WithCheckboxGroupItems` / `AddItems`）、CB7 父项三态排除禁用子项、CB10 横向布局（`WithCheckboxGroupHorizontal` / `SetHorizontal` / `Horizontal`，量宽逻辑对齐 RadioGroup）。
2. **批次 B(P2 焦点补齐)** — 已落地: CB11 `OnFocus` / `OnBlur` / `Blur()`（参考 Rating 的焦点消息接线与宿主窗口归还焦点）。
3. 已有能力均为已落地，本次无 P0 项；其余按 4.3 不搬。每批落地后: 更新本表状态 → `已落地`, 完成记录进 [CHANGELOG.md](CHANGELOG.md); 不写日期。

### 4.8 实现前探针验证

- 横向 `LayoutEle`：`EnableHorizon(true)` 后组内直接子项按 `checkboxNaturalWidth` 设固定宽、竖向 `ItemFill`；运行时 `SetHorizontal` 与主题切换（字体变化）重新量宽；`Attach` 到外层容器的条目宽度不被改；组高自撑，卡内铺满不裁切。
- CB7 三态：禁用子项勾选 / 未勾选四种组合下父项状态正确；点父项跳过禁用子项；`OnChange` 只在组值变化时触发一次、无递归；组级禁用再启用后各条目自身禁用状态保留且父项重新同步。
- CB4 批量条目：`Text` 空回落 `Value`；初始值 / 禁用 / 校验与逐条 `Add` 一致；创建后再 `AddItems` 同样继承组级禁用 / 校验并触发一次父项同步。
- CB11 焦点：`AddEvent_SetFocus` / `AddEvent_KillFocus` 在 Tab / 点击 / `SetFocus()` / `Blur()` 下各触发一次，焦点环重绘状态同步；禁用不触发；选择卡片的焦点环代理不受影响。
- 150% DPI 下指示器居中、横向行高与间距；暗色令牌；组容器不出现原生焦点框（纯布局元素关焦点三件套 / 不登记 Tab）。

### 4.9 验收要点

- CB4 批量选项与逐条 `Add` 的值 / 顺序 / `OnChange` / `FieldValue` 一致；`Text` 回落、禁用项设置正确。
- CB7 可切换子项全选时父项为选中（不受未勾选禁用子项影响）、部分为半选、全不选为未选；点父项只改可用子项；组级禁用行为不回归。
- CB10 横向 / 竖向切换即时重排、条目宽随文字自然宽、主题切换重量宽、`Attach` 条目宽度不受影响。
- CB11 `OnFocus` / `OnBlur` 成对触发、`Blur()` 真正移走焦点且不改勾选态；只读 / 否决 / 禁用不回归。
- 既有能力回归：不确定态点击落到选中、空格切换、focus-visible 环与 invalid 红环、纯指示器 40×32 热区、选择卡片、Field 必填与禁用级联、暗色主题、150% DPI、纯布局元素无原生焦点框。
- `registry.json` 的 `checkbox` 闭包不变（只改现有文件），逐组件单独安装 + `go build ./ui` 通过；demo 表单5 页补示例卡；`go test ./...` / `go vet ./...` 全绿。

## 五、DatePicker

### 5.1 结论

antd DatePicker 在本库对应已有的 `date-picker`（自绘触发区 + `popoverPanel` + `calendar`）以及独立的 `calendar` / `time-picker`，不另起新组件。antd 页面里值得借鉴的是**粒度与边界语义**：`picker` 五种粒度（月 / 年 / 季 / 周）、`format`（自定义显示 + 多格式解析）、`allowClear` 清除钮与 `onClear`、`minDate` / `maxDate`（同时限制选日与面板切换）、`defaultPickerValue` / `pickerValue` + `onPanelChange`（面板日期控制）、任意日期 / 函数式预设、范围 `allowEmpty` 与 `previewValue` 悬停预览；触发区 / 弹层 / 面板的视觉与骨架继续按 shadcn（outline 触发区 + Popover + Calendar 格）。`showTime` / `disabledTime` / `onOk` / `showNow` 与 `multiple` 明确不做：时间由独立 TimePicker 承担，多选会把值模型与触发区形态一起推翻（理由见 5.3）。结论：**不新增组件**，把批次 A（P1）、批次 B（P2）与批次 C（P2）全部补在现有 `date-picker`（面板逻辑落在 `calendar.go`）上：`DatePickerType` 五种粒度、格式 / 分隔符、清除钮、`minDate` / `maxDate` 夹取、尺寸与整控件禁用、触发区键盘 / 焦点、面板受控与事件、页脚 / 预设扩展均已落地；批次 C 按单触发区形态落地范围 `allowEmpty`（逐端小 × 清空）/ 端点锁定 / `OnCalendarChange`、`WithDatePickerPreview` 悬停预览与 `WithDatePickerShowWeek` 周数列（核实 antd / rc-picker 源码：`showWeek` 是日期面板左侧 ISO 周数列，周粒度默认开）。

### 5.2 特性汲取表

| 编号 | 特性 | antd 语义 | 本库处理 | 优先级 | 状态 |
|---|---|---|---|---|---|
| DTP1 | 值与单选 | `value` / `defaultValue`（dayjs）、`onChange(date, dateString)`、清空回传 `null`；默认格式 `YYYY-MM-DD` | 已落地：`WithDatePickerValue` / `Value()` / `SetValue` / `Clear` / `OnChange(time.Time)`；`Text()` 给中文日期串、零值为未选；程序化 `SetValue` 不回调 | P0 | 已落地 |
| DTP2 | 年 / 月粒度（`picker=month/year`） | 12 个月 / 十年段 + 前后各 1 年的年份网格，选中即提交并关闭；默认显示 `YYYY-MM` / `YYYY`；RangePicker 同样支持 | 已落地：`WithDatePickerType(DatePickerMonth / DatePickerYear)`，月 3×4、年 3×4（当前十年段 + 前后各 1 年）网格复用格子悬停 / 选中令牌，回填归零到月首 / 1 月 1 日，默认中文显示 `2026年10月` / `2026年`；范围模式共用同一网格面板（起点 → 终点两次点击） | P1 | 已落地 |
| DTP3 | 周 / 季度粒度（`picker=week/quarter`） | 周视图整周可选（默认 `YYYY-wo`，周视图 `showWeek` 默认 true）；季度 4 格网格（`YYYY-\QQ`） | 已落地：同一套 `WithDatePickerType` 枚举；周按整行命中 / 悬停 / 选中并自动带 ISO 周数列，回填该周周一，显示 `2026年第43周`；季度 2×2 网格回填季首日，显示 `2026年第4季度`；键盘按网格 / 整周移动 | P2 | 已落地 |
| DTP4 | 格式与范围分隔符 | `format` 支持字符串 / 函数 / 格式数组（展示取第一个、解析支持多格式）；RangePicker `separator` 可换（默认箭头，6.3） | 已落地：默认按粒度中文格式（日期 / 周 / 月 / 季 / 年）；`WithDatePickerFormat(layouts ...string)`（Go 时间布局：第一个显示、其余供解析）、`WithDatePickerFormatFunc(fn)` 自定义显示、`WithDatePickerSeparator(s)`（默认 `" - "`）；可输入形态按多布局解析；范围单触发区仍用单一 placeholder | P1 | 已落地 |
| DTP5 | 清除（`allowClear` / `onClear`） | 默认显示清除钮，有值时悬停 / 聚焦出现 ×；点击清空且不展开面板，触发 `onChange(null)` 与 `onClear`（6.5） | 已落地：`WithDatePickerClear(on bool)`（默认开，对齐 `allowClear`；`false` 关）与 `OnClear`：有值且悬停 / 聚焦 / 弹层打开时在右侧显示 ×（同 Input 清除钮，可输入形态放日历钮左侧），点击清空不弹层、焦点留在触发区，`OnChange(零值)` 与 `OnClear` 各触发一次（范围另回调 `OnRangeChange(零值, 零值)`）；程序化 `Clear()` 只回调 `OnClear` | P1 | 已落地 |
| DTP6 | 范围选择（RangePicker） | 两月并排、两次点击成区间、`order` 默认 true 自动排序；首次点击为待选范围，补齐 / 清空触发 `onChange`；`onCalendarChange` 给待选与端别 | 已落地：`WithDatePickerRange` / `WithDatePickerRangeValue` / `Range()` / `SetRange` / `OnRangeChange`；首点落起点弹层保持打开、次点补终点自动关闭，终点早于起点自动交换（等价 `order`）；首点即以 `to=零值` 回调（可当 pending，端别由 `to.IsZero` 区分）；已选完整区间后再点重新开始 | P0 | 已落地 |
| DTP7 | 范围开区间 / 端点约束 | `allowEmpty: [from, to]` 允许起始或结束留空（`onChange` 可回 `[dayjs, null]`）；RangePicker `disabled: [from, to]` 分别禁用两端；`onCalendarChange` 带 `info.range` | 已落地，单触发区不拆双输入框：`WithDatePickerRangeEmpty(from, to)` 允许逐端留空 —— 被允许留空且当前有值的端在悬停 / 聚焦 / 弹层打开时于该端文字后显示小 ×，点击只清这一端不开弹层（回调 `OnRangeChange` + `OnCalendarChange`；两端都清空按整范围清除走 `OnChange(零值)` + `OnRangeChange` + `OnClear`）；面板点选只有起点→补终点、只有终点→补起点并归一到 `(所点日期, 终点)`、完整区间→重新开始；`WithDatePickerRangeDisabled(from, to)` 锁定端点 —— 面板只改另一端，锁定起点时早于起点的点选忽略、锁定终点时晚于终点的点选忽略、两端都锁定点选不生效（不交换，锁定端保持原值；预设 / 今天页脚仍一次给完整区间）；开启后触发区按「起点 分隔符 终点」分段绘制，空端显示淡色占位词「开始日期 / 结束日期」；`OnCalendarChange(fn(from, to, end))` 在面板点选 / 键盘选中 / 单端清除时触发（`end`: 0 起点 / 1 终点；预设 / 今天页脚与程序化 `SetRange` 不触发） | P2 | 已落地 |
| DTP8 | 禁选日期（`disabledDate`） | `disabledDate(current, info{from, type})`：单格禁用，范围起点与面板粒度可参与判定 | 已落地：`WithDatePickerDisabledDate(fn func(time.Time) bool)`（旧名 `WithDatePickerDisabled(fn)` 已改名，空参 `WithDatePickerDisabled()` 为整控件禁用）+ `CalendarDisableBefore/After/Weekend/Dates/Any`（禁用格灰显、不可点 / 悬停 / 选中；周 / 月 / 季 / 年整段首尾都被禁才算禁用）；`info.from` / `info.type` 未传（范围起点用闭包 + `OnRangeChange` 自行维护；粒度内部按自身粒度判定） | P0 | 已落地 |
| DTP9 | 最小 / 最大日期（`minDate` / `maxDate`） | 限制可选日期，并同时约束面板切换范围（翻页、年月下拉不能越界） | 已落地：`WithDatePickerMinDate(t)` / `WithDatePickerMaxDate(t)`：越界日期禁选（与 disabledDate 取并集）、翻页按钮到界禁用、年 / 月下拉只列范围内项、键盘翻页夹取，范围模式两端一致；`WithDatePickerYearRange` 仍只限年份下拉 | P1 | 已落地 |
| DTP10 | 面板日期控制 | `defaultPickerValue` 每次展开重置面板日期；`pickerValue` 受控面板日期；`onPanelChange(value, mode)` 面板翻页 / 换粒度的回调 | 已落地：`WithDatePickerDefaultMonth(t)`（每次 Open 重置）、`PickerValue()` / `SetPickerValue(t)`（受控面板日期，打开不被覆盖）、`OnPanelChange(fn func(month time.Time, t DatePickerType))`（翻页 / 下拉切月 / 键盘跨页 / 今天各回调一次，程序化 `SetValue` / `SetPickerValue` / `SetViewDate` 不回调） | P2 | 已落地 |
| DTP11 | 预设（`presets`） | `{label, value: Dayjs / (() => Dayjs)}[]`，RangePicker 给 `[start, end]`，支持函数式延迟取值；antd 放面板左侧竖栏 | 已落地：`WithDatePickerPresets` 支持相对今天的 `Days/To`（`CalPreset`）、具体日期 `CalendarPreset{At, AtTo}`、函数式取值 `Fn func() (from, to time.Time)`；单选取 from、范围取起止并归一到当前粒度，页脚幽灵钮自动换行；不搬左侧竖栏视觉 | P2 | 已落地 |
| DTP12 | 额外页脚 / 今天 / 此刻 | `renderExtraFooter(mode)` 面板底部任意页脚内容；默认"今天"快捷选择；`showNow` 在时间面板给"此刻" | 已落地：`WithDatePickerFooter(items ...CalendarFooterItem)` 透传文本 / 按钮 / 禁用项，与预设共用页脚（自动换行并计入弹层高度）；今天可用 `CalPreset("今天", 0, 0)` 或页脚项；Calendar 底层 `WithCalendarFooter` / `WithCalendarFooterToday` 保持；"此刻"随 showTime 不做 | P2 | 已落地 |
| DTP13 | 开合与定位 | `open` / `defaultOpen` / `onOpenChange`；`placement` 四角（默认 bottomLeft），空间不足翻转 | 已落地：`Open()` / `Close()` / `IsOpen()` / `WithDatePickerOnOpenChange` / `OnOpenChange`；`WithDatePickerDefaultOpen()`；`WithDatePickerSide(PopoverSide)` / `WithDatePickerAlign(PopoverAlign)`（透传 popoverPanel，自动翻转并夹进工作区）；默认普通形态左对齐间距 4、可输入形态右对齐间距 10 / alignOffset -8 | P2 | 已落地 |
| DTP14 | 尺寸 / 状态 / 整控件禁用 | `size` 三档（40 / 32 / 24）、`status: error/warning`、整控件 `disabled` | 已落地：invalid 红边红环（`WithDatePickerInvalid` / `SetInvalid`、Field 级联）；`WithDatePickerSize(SelectSize)`（default 32 / sm 28，可输入形态 Edit 内边距同步，不做 large）；整控件 `WithDatePickerDisabled()` / `SetDisabled(bool)` / `Disabled()`（原 `WithDatePickerDisabled(fn)` 更名为 `WithDatePickerDisabledDate(fn)`）；warning 不搬 | P1 | 已落地 |
| DTP15 | 焦点事件与方法 | 共同方法 `focus()` / `blur()`；RangePicker `onFocus` / `onBlur` 带 `info.range` | 已落地：`OnFocus(func())` / `OnBlur(func())`（普通形态挂触发区 SetFocus / KillFocus，可输入形态挂原生 Edit，禁用不触发）、`Focus()` / `Blur()`（按形态转交触发区或 Edit，Blur 只在焦点位于本控件时归还宿主窗口）；RangePicker 的 `range` 端别信息无对应 UI，不搬 | P2 | 已落地 |
| DTP16 | 键盘 | 日期面板可键盘操作；`inputReadOnly` 让输入框只读（避免移动端虚拟键盘） | 已落地：Calendar 键盘网格（日粒度方向键 7 列 + 自动翻月、PageUp/Down 换月、Shift+PageUp/Down 换年、Home/End 行首尾；周粒度按整周；月 / 季 / 年按网格移动与翻页；Enter/Space 选中、focus ring/50%）；普通触发区是 Tab 站点，Enter / Space / ↓ 开层、键盘焦点画 focus-visible 环，弹层打开后焦点交给内嵌月历、ESC 关闭并归还焦点；可输入形态 ↓ 开层、Enter 提交、失焦收尾；`inputReadOnly` 由"普通触发区 / 可输入形态"二选一自然表达 | P1 | 已落地 |
| DTP17 | 悬停预览（`previewValue`） | 6.0 起默认 `hover`：鼠标悬停面板选项时输入字段的值临时变为该值，移出恢复，不提交 | 已落地：`WithDatePickerPreview(true)`（默认关）—— 悬停日期格 / 粒度单元 / 预设页脚时触发区用淡色临时显示候选值：单选显示悬停日期；范围已选起点未选终点显示 `起点 - 悬停格`（自动归一起止先后），完整区间 / 空范围显示悬停的单个日期，悬停预设显示预设区间；移出面板 / 关闭弹层恢复；不写 `Value()` / `Text()`、不触发回调、不写可输入形态的原生 Edit（可输入形态不预览）；锁定端约束拒绝的点选不预览；实现为 Calendar `WithCalendarOnPreview(fn(from, to, ok))` 只读通知 | P2 | 已落地 |
| DTP18 | 周数列展示（`showWeek`） | 5.14 起 DatePicker 面板左侧显示 ISO 周数列（rc-picker DatePanel：`showWeek` = 周数前缀列，周视图默认开、其它默认关） | 已落地：`WithDatePickerShowWeek(on bool)` 透传 Calendar 周数列（ISO、周一开头；不设置时周粒度默认开、其它粒度默认关，`false` 可关掉周粒度的周数列）；弹层宽度 / 页脚换行按带周数列重算；Calendar `WithCalendarWeekNumbers(on ...bool)` 可显式开关（周粒度不再强制）；周数格仅展示（周粒度整行可点选），不做额外"当前周"高亮（选中 / 今天已由格子着色表达） | P2 | 已落地 |

### 5.3 不搬

- **antd 视觉**：`#1677ff` 选中底、`#e6f4ff` 范围底、cell 36×24、6px 圆角、三档里的 `large` 40、`filled / borderless / underlined` 变体、左侧 presets 竖栏、蓝色 hover / active shadow、RangePicker 虚线 / 箭头分隔样式、`variant` / `bordered` —— 全部换成 shadcn 令牌（outline 触发区 + `popoverPanel` + Calendar 格：cell 28 / rounded-md / `primary` 选中 / `accent` 悬停 / `muted` 范围中段）；尺寸只取 default 32 / sm 28（按本库输入类组件口径，不做 large）。
- **`showTime` / `disabledTime` / `onOk` / `showNow` / `defaultOpenValue` / `needConfirm`**：时间选择由独立 `time-picker`（时 / 分两列、选即生效、可清空）承担，DatePicker 保持纯日期与"选择即生效、无确认按钮"（antd 纯日期默认也是选后即提交）；不把日期 + 时间 + 确认钮塞进同一弹层。TimePicker 目前没有秒列与确认钮，若需要时间约束 / 秒，后续在 TimePicker 上扩。
- **`multiple` 多选及 `tagRender`**：会把值模型拆成单选 / 范围 / 多选三套，触发区还要改成 chips 容器；桌面日期表单极少多选，需要多日期集合用 `calendar` 或调用方自行收集，不做。
- **双输入框范围形态**：antd RangePicker 有起止两个输入框（各自 placeholder / id / `onFocus` 的 `range` 端别、`allowEmpty` 逐端清空）；本库范围是单一触发区显示 `起 - 止`，可编辑形态也只支持单选，不拆双框；开区间 / 端点锁定 / `OnCalendarChange` 已按单触发区形态落地（见 DTP7）。
- **React / DOM 专属 API 与自定义渲染**：`classNames` / `styles` / 语义化 DOM、`cellRender` / `dateRender`、`panelRender`、`components`（自定义面板、输入框、`nowButton` / `okButton`）、`prefix` / `suffix` / `suffixIcon` / `prevIcon` / `nextIcon` / `superPrevIcon` / `superNextIcon` / `clearIcon`、`getPopupContainer`、`id` / `name` / `required`、`onSelect`（已废弃）、`locale` 对象（界面中文固定；周起始保留 Calendar 层 `WithCalendarWeekStart`，DatePicker 不另开 locale）、`mode`（面板内部状态，粒度由 `picker` 表达）、`allowClear` 配置对象（`clearIcon` / `tabIndex` / `label` 无障碍字段）、`format` 的掩码对齐 / `LT`·`LTS` 等 dayjs token 体系与自定义日期库、`buddhist-era` 佛历 —— Go 侧不引入等价物或由既有形态自然表达；`preserveInvalidOnBlur` 维持现状（失焦恢复当前值、清掉无效输入 = antd 默认 false），`inputReadOnly` 由"普通触发区 / 可输入形态"区分，`order` 已在范围模式自动交换。
- **`status: warning`**：shadcn 只有 `aria-invalid`（destructive），不做 warning。

### 5.4 shadcn 映射

```
┌──────────────────────────────┐
│ 📅 2026年10月22日          × │ ← 普通形态: outline 按钮; 有值且悬停/聚焦显清除钮
└──────────────────────────────┘
   ┌────────────────────────────┐
   │ ‹     2026年 ⌄  10月 ⌄   › │ ← 标题行; 粒度面板换成 12 月 / 10 年 / 4 季网格
   │ 一 二 三 四 五 六 日   周数 │ ← 可选周数列(WithCalendarWeekNumbers)
   │ 28 29 30  1  2  3  4    44 │ ← 格 28 / rounded-md; 选中 primary; 今天 accent
   │ …                          │
   ├────────────────────────────┤
   │ 今天   未来 30 天           │ ← 页脚: 预设 / 额外页脚(幽灵钮, 自动换行)
   └────────────────────────────┘
```

| 部位 | 规格 |
|---|---|
| 触发区 | 普通形态 = outline Button：h-8（sm h-7）、rounded-lg、border-input、bg-background、px-2.5、左侧 Calendar 图标 16、text-sm、未选占位符 muted；悬停 bg-accent / text-accent-foreground；invalid destructive 边框 + ring-3 ring-destructive/20（暗色 /40）；disabled 50%；键盘 focus-visible ring-3 ring-ring/50；可输入形态 = InputGroup（原生 Edit 文字区 + 右侧 24×24 幽灵日历图标钮） |
| 清除钮 | 同 Input / Combobox 清除钮：X 图标 16、24×24 幽灵钮、右侧 8；有值且悬停 / 聚焦才显示（含弹层打开 / 可输入形态聚焦）；普通形态位于文字右侧，可输入形态放在日历图标钮左侧；disabled 不显示 |
| 弹层 | 复用 `popoverPanel`：bg-popover、rounded-lg、ring-foreground/10、shadow-md、p-1；下方优先 / 放不下上翻 / 夹进工作区；普通形态左对齐间距 4，可输入形态右对齐间距 10 / alignOffset -8；粒度面板与页脚变化时 resize 后重定位，不闪不跳 |
| 日历面板 | 单月基准 212×256（cell 28、p-2、固定 6 行不跳高）；多月并排 1–4 个月；选中 bg-primary + primary-foreground，今天 bg-accent，悬停 bg-accent（150ms），非本月 muted，范围中段 bg-muted、两端 primary，禁用 opacity-50；focus-visible ring-3 ring-ring/50；月 / 年 / 季网格与周视图复用同一套格圆角、悬停、选中令牌 |
| 页脚 | 顶部分隔线 1px；项为幽灵按钮（h-6 24、px-2、rounded-md、悬停 accent），一行放不下自动换行，高度变化通知弹层重算；预设 / 今天 / 额外页脚共用 |
| 图标 / 装饰 | 固定 lucide（calendar / chevron-left / chevron-right / x）；分隔线、空白、越界格、网格容器等纯装饰元素关焦点三件套（`EnableMouseThrough(true)` + `EnableFocus(false)` + `EnableDrawFocus(false)`，见 DESIGN 210） |

### 5.5 建议 API

```go
// 选择器粒度（对应 antd picker）: 日(默认) / 周 / 月 / 季 / 年
type DatePickerType int

const (
	DatePickerDate DatePickerType = iota
	DatePickerWeek
	DatePickerMonth
	DatePickerQuarter
	DatePickerYear
)

func NewDatePicker(x, y, cx, cy int32, hParent int, opts ...DatePickerOption) *DatePicker
// cy 传 0 用尺寸档高度（default 32 / sm 28）；cx 传 0 用默认宽度 200

// ---- 已有（保持不变）----
WithDatePickerValue(t time.Time)
WithDatePickerRange() / WithDatePickerRangeValue(from, to time.Time)
WithDatePickerPlaceholder(s string)
WithDatePickerEditable()                  // 仅单选；范围自动退回普通触发区
WithDatePickerInvalid()
WithDatePickerPresets(presets ...CalendarPreset)
WithDatePickerYearRange(from, to int)
WithDatePickerCellSize(px int32)
WithDatePickerOnOpenChange(fn func(open bool))
Value() / Range() / Text() / SetValue(t) / SetRange(from, to) / Clear()
Open() / Close() / IsOpen()
OnChange(fn func(time.Time)) / OnRangeChange(fn func(from, to time.Time)) / OnOpenChange(fn func(open bool))
SetInvalid(v bool) / SetFieldState(invalid, disabled bool)
FieldValue() string / FieldDisabled() bool

// ---- 新增（已落地）----
WithDatePickerType(t DatePickerType)       // 粒度: 默认 DatePickerDate
WithDatePickerFormat(layouts ...string)    // Go 布局: 第一个显示, 其余供可输入解析; 空 = 按粒度中文格式
WithDatePickerFormatFunc(fn func(time.Time) string) // 可选: 自定义显示(仅显示, 解析仍按 layouts / 默认)
WithDatePickerSeparator(s string)          // 范围分隔符, 默认 " - "
WithDatePickerClear(on bool)               // allowClear: 默认 true, false 关闭
WithDatePickerMinDate(t time.Time)         // 限制选日 + 面板切换
WithDatePickerMaxDate(t time.Time)
WithDatePickerSize(s SelectSize)           // 只取 default 32 / sm 28
WithDatePickerDisabled()                   // 整控件禁用
WithDatePickerDisabledDate(fn func(time.Time) bool) // 禁选日期（旧名 WithDatePickerDisabled(fn) 已更名）
WithDatePickerDefaultMonth(t time.Time)    // defaultPickerValue: 每次打开重置面板日期
WithDatePickerFooter(items ...CalendarFooterItem) // renderExtraFooter 的文本 / 按钮形态
WithDatePickerDefaultOpen()
WithDatePickerSide(s PopoverSide) / WithDatePickerAlign(a PopoverAlign) // placement
WithDatePickerShowWeek(on bool)            // showWeek: 面板周数列(未设置时周粒度默认开, 其它默认关)
WithDatePickerRangeEmpty(from, to bool)    // allowEmpty: 逐端可留空, 触发区单端 × 清空
WithDatePickerRangeDisabled(from, to bool) // disabled: [from, to] 锁定端点(只改另一端)
WithDatePickerPreview(on bool)             // previewValue: 悬停面板时触发区淡色预览

// ---- 新增方法（已落地）----
OnClear(fn func()) *DatePicker
OnFocus(fn func()) / OnBlur(fn func()) *DatePicker
Focus() / Blur() *DatePicker
SetDisabled(v bool) / Disabled() bool
PickerValue() time.Time / SetPickerValue(t time.Time) *DatePicker
OnPanelChange(fn func(month time.Time, t DatePickerType)) *DatePicker
OnCalendarChange(fn func(from, to time.Time, end int)) *DatePicker // 范围端点变化(end: 0=起点 1=终点; 面板点选 / 键盘选中 / 单端清除时触发, 预设与程序化不触发)

// ---- 预设扩展（已落地）----
type CalendarPreset struct {
	Label string
	Days  int          // 既有: 相对今天的天数(单选) / 范围起点
	To    int          // 既有: 范围终点相对今天的天数
	At    time.Time    // 新增: 具体日期(范围起点)
	AtTo  time.Time    // 新增: 具体日期(范围终点)
	Fn    func() (from, to time.Time) // 新增: 点击时求值(函数式取值)
}
func WithDatePickerPresets(presets ...CalendarPreset) DatePickerOption // 已有, 预设类型扩展
```

### 5.6 交互与键盘

- **打开 / 关闭**：普通触发区点击、Enter / Space / ↓ 打开（触发区是 Tab 站点，键盘焦点画 focus-visible 环）；可输入形态点右侧日历图标或按 `↓` 打开；打开后焦点交给内嵌月历（方向键 / Enter 直接可用）；单选选中即回填、关闭并回调（antd 纯日期默认也是无确认的提交模式）；范围首点起点弹层保持打开、次点终点后关闭；`Esc` / 点外部 / `Close()` 关闭并在状态真正变化时回调一次 `OnOpenChange(false)`，ESC 关闭后焦点归还触发区 / Edit；清除钮点击不打开弹层；`defaultOpen` 仅初始展开一次。
- **粒度**：`date` 粒度下标题行的年 / 月下拉只切视图、不发选中值（保持现有 react-day-picker 语义）；`month / year / quarter` 网格点击即选中并关闭（范围模式共用同一网格面板，两次点击落两端）；`week` 整行可选、回填周一并关闭；`month` 回填月首日、`quarter` 回填季首日、`year` 回填 1 月 1 日；`Text()` / `FieldValue()` 按粒度中文格式输出（或 `format` 覆盖）；选中后再次打开时面板定位到选中值所在页。
- **范围**：两次点击落端点，第二次早于第一次自动交换（`order` 语义）；完整区间后再点重新开始；首点即以 `to=零值` 回调 `OnRangeChange`（pending）；`allowEmpty` 开启时单端值可保留并在触发区只显示已填端（分段绘制给空端显示淡色占位词「开始日期 / 结束日期」），单端 × 只清该端、两端都清空才走整范围清除回调；端点锁定（`disabled: [from, to]`）时面板只改另一端，点选被锁定端约束拒绝时忽略（不交换），预设 / 今天页脚仍一次给完整区间；`OnCalendarChange(from, to, end)` 在面板点选 / 键盘选中 / 单端清除时按本次改动的端别回调。
- **清除**：有值且悬停 / 聚焦 / 弹层打开显示 ×；用户点击清空值（`OnChange(零值)` + `OnClear` 各一次，范围另回调 `OnRangeChange(零值, 零值)`），不展开面板，焦点留在触发区；可输入形态同时清空 Edit 文本；程序化 `Clear()` 只触发 `OnClear`（与 TimePicker 一致），`SetValue(零值)` 静默；禁用不显示清除钮；开启范围空端后，允许留空的已填端另带小 ×，只清该端不关弹层。
- **悬停预览**：`WithDatePickerPreview(true)` 时鼠标悬停日期格 / 粒度单元 / 预设页脚，触发区用淡色临时显示候选值（单选显示悬停日期；范围在已选起点未选终点时显示 `起点 - 悬停格` 并归一先后；完整区间 / 空范围显示悬停的单个日期；悬停预设显示预设区间）；移出面板或关闭弹层恢复；不写 `Value()` / `Text()`、不触发回调、不写可输入形态的原生 Edit；锁定端约束拒绝的点选不预览。
- **周数列**：`WithDatePickerShowWeek(true)` 在弹层月历左侧显示 ISO 周数列（周一开头），未设置时周粒度默认开、其它粒度默认关，`false` 可关掉周粒度的周数列；弹层宽度与页脚换行按带周数列重算。
- **禁选 / 边界**：禁用格灰显不可点 / 不可悬停；`minDate` / `maxDate` 与 `disabledDate` 取并集，越界格禁选，翻页按钮到界禁用，年 / 月下拉只展示范围内项，键盘翻页到头夹取；范围两端都按同一规则校验；预设 / 今天落到禁用或越界日期不提交（保持原值）。
- **预设 / 页脚**：预设点击一次给出值（单选即选中关闭，范围补齐两端并关闭）；函数式预设每次点击时求值；`CalendarFooterItem` 文本 / 按钮项与预设共用页脚，按钮禁用态不可点；页脚自动换行后弹层高度重算并保持在上 / 下方不越工作区。
- **面板控制**：`WithDatePickerDefaultMonth` 每次打开重置面板日期（不设置时保持现状：打开定位到已选日期）；`SetPickerValue` 程序化切换面板日期且不被打开动作覆盖，用户翻页仍会通过 `OnPanelChange` 通知外部；`OnPanelChange` 在翻页 / 年下拉 / 月下拉 / 键盘跨页 / 今天时按（面板当前日期, 粒度）回调；程序化 `SetValue` / `SetPickerValue` / `SetViewDate` 不触发它。
- **可输入形态**：解析布局跟随 `format`（多布局）与既有中文日期 / 相对日期（今天 / 明天 / N 天后…）；输入过程中一旦构成合法日期即回写并回调（保持现状）；Enter / 失焦收尾；解析失败恢复当前值（= antd `preserveInvalidOnBlur=false` 默认）；清空文字得到未选值；只读输入用普通触发区形态，不另开 `inputReadOnly`；未实现双端范围输入。
- **键盘**：面板打开后方向键按 7 列移动并跨月、`PageUp` / `PageDown` 换月、`Shift+PageUp` / `PageDown` 换年、`Home` / `End` 到行首尾、`Enter` / `Space` 选中；周粒度按整周移动、月 / 季 / 年按网格移动与翻页；触发区 `Enter` / `Space` / `↓` 开层、`Esc` 关层并归还焦点、`Tab` 离开并关层；可输入形态下 Home / End / 退格 / 光标保持原生，不被面板抢键。
- **焦点 / 悬停预览 / 当前周**：`OnFocus` / `OnBlur` 只在焦点进入 / 离开各触发一次，禁用不触发；`Focus()` / `Blur()` 按形态作用于触发区或 Edit；`previewValue` 悬停格 / 预设时触发区临时淡色显示候选值，移出 / 关闭恢复且不写 `Value()` / 不回调、不写可输入形态的 Edit 文本；`showWeek` 在月历左侧显示 ISO 周数列，周粒度默认开、其它粒度可经选项打开。

### 5.7 落地批次

1. **批次 A（P1 常用补齐）** — 已落地：DTP2 年 / 月粒度、DTP4 格式 / 分隔符、DTP5 清除钮 + `OnClear`、DTP9 `minDate` / `maxDate`、DTP14 尺寸档 + 整控件禁用（`WithDatePickerDisabled` 零参 + `SetDisabled`/`Disabled`，禁选日期更名为 `WithDatePickerDisabledDate`）、DTP16 普通触发区键盘开层 / 焦点环 + 打开后聚焦内嵌月历。
2. **批次 B（P2 面板与事件增强）** — 已落地：DTP3 周 / 季度粒度、DTP10 面板日期控制 + `OnPanelChange`、DTP11 预设具体日期 / 函数值、DTP12 页脚透传（`WithDatePickerFooter`）、DTP13 `defaultOpen` / `placement`、DTP15 `OnFocus` / `OnBlur` + `Focus()` / `Blur()`。
3. **批次 C（P2 增强）** — 已落地：DTP7 范围 `allowEmpty`（`WithDatePickerRangeEmpty`，单端 × 逐端清空 + 面板补端状态机）、端点锁定（`WithDatePickerRangeDisabled`，`calRangeAfterClickEx` 端点约束）、独立 `OnCalendarChange`；DTP17 `WithDatePickerPreview` 悬停预览（Calendar `WithCalendarOnPreview` 只读通知，日期格 / 粒度单元 / 预设均可预览，不写值不回调）；DTP18 `WithDatePickerShowWeek` 透传 ISO 周数列（核实 rc-picker 语义，周粒度默认开、`WithCalendarWeekNumbers(on ...bool)` 可显式关闭）。
4. 其余按 5.3 不搬。每批落地后：更新本表状态 → `已落地`，完成记录进 [CHANGELOG.md](CHANGELOG.md)；不写日期。

### 5.8 实现前探针验证

- 新粒度面板：月 3×4 / 年 3×4 / 季 2×2 / 周整行的几何、命中、悬停、键盘与焦点环；弹层随粒度与状态 resize + `Relocate` 不闪、不跳位（参考弹层 resize 的 DPI / 尺寸踩坑）；切换粒度时选中值高亮落在正确网格；范围模式两月的标题 / 翻页 / 年下拉互不串块；`date` 粒度年 / 月下拉仍只切视图不发值。
- `minDate` / `maxDate`：翻页按钮到界禁用与重绘；年 / 月下拉只列范围内项且当前值能滚到；键盘 `PageUp` / `PageDown` / `Home` / `End` 不出界；范围两端（结束不得早于开始）与 `disabledDate` 取并集；预设 / 今天 / 可输入键入落到越界或禁用日期时不提交。
- 清除钮：有值且悬停 / 聚焦才显示（弹层打开 / 可输入聚焦也属于显示条件）；点击命中优先于触发区开层，清完不弹层、焦点留在触发区；普通形态（文字右侧）与可输入形态（日历图标钮左侧）的命中 / 重绘；清空后单选 / 范围 / Edit 文本同步，用户点击、`Clear()`、`SetValue(零值)` 的回调口径按 5.6 各一次且不重复；禁用不显示。
- `format` / `separator`：普通形态 `Text()` / `FieldValue()` 与显示一致、`NoWrap` 不折行；可输入形态回填与解析往返（多布局）；无效输入失焦恢复当前值；中文与自定义 Go 布局混排；范围分隔符与长文本窄容器裁剪。
- 面板控制：`defaultMonth` 每次打开重置（仅设了才生效）；`pickerValue` 受控不被打开动作覆盖也不触发值回调；`OnPanelChange` 在翻页 / 年下拉 / 月下拉 / 换粒度时各触发一次、程序化 `SetValue` / `SetMonth` 不触发；避免在 reflow / 尺寸事件里递归回调。
- 页脚透传：`CalendarFooterItem` 文本 / 按钮 / 禁用项 + 自动换行 + `autoH` 撑高与 `popupPanel` 高度 / 重定位联动，无旧边框 / 空白残影（参考现有预设页脚高度计算）；范围模式与两月面板高度一致。
- 触发区键盘与焦点：普通触发区 `Enter` / `Space` / `↓` 开层、`Esc` 关层并归还焦点、`Tab` 站点顺序；可输入形态 `↓` / `Enter` / 失焦与原生光标、中文 IME 不冲突；`OnFocus` / `OnBlur` 只各触发一次；`Focus()` / `Blur()` 按形态作用到触发区或 Edit；焦点环按 Button focus-visible 令牌绘制。
- 预设扩展：具体日期 / 函数式预设点击时求值一次，范围预设补齐两端；函数返回值先过 `minDate` / `maxDate` / `disabledDate`；页脚下拉后弹层高度不越工作区（翻转 / 夹取）。
- 主题与 DPI：粒度面板 / 周数列 / 清除钮 / sm 触发区（28 高，可输入形态 Edit 内边距同步）在 150% DPI 与亮 / 暗主题下像素对照；弹层开着切主题时重绘（自建弹层窗须自己订阅，见 DESIGN 8.58）；纯装饰元素无原生焦点框。
- `previewValue` / `showWeek`（若进批次 C）：悬停格 / 预设只改触发区显示、不写值不回调、移出 / 关闭恢复、可输入形态不写原生 Edit；`showWeek` 在多个月 / 范围 / 周粒度下的当前周行高亮与周数列对齐。
- 逐组件安装回归：`add date-picker` 闭包后 `go build ./ui`（如新增文件 / 依赖同步 `registry.json`）；`add --all` 通过；`go test ./...` / `go vet ./...` 全绿；demo 表单4 补示例卡验证。

**实测(批次 A+B)**: 已在 demo 表单4 的真实操作中验证 —— 月份 / 年份 / 季度 / 周粒度面板与选中（周整行选周一、回填 `2026年第52周(2026-12-21)`）、月份范围单网格两月端点与中间色带、自定义格式 `2006/01/02` 与分隔符 ` ~ `、预设具体日期与函数式动态一周、页脚文本 / 按钮透传与换行撑高弹层、min/max 越界置灰与次月到界禁用、清除钮（普通 / 可输入形态）、sm 28 高与整控件禁用、可输入形态自定义解析布局 `02/01/2006`、上翻居中弹层、defaultMonth 重置 2025 年 6 月、`OnPanelChange` 翻年回调（`面板: 2027年`）、触发区 Tab 焦点环与 Enter 开层；暗色主题下年 / 月网格、范围面板与页头正常。另用临时探针验证 `defaultOpen` 初始展开、`OnOpenChange` true/false、`OnFocus` / `OnBlur` 各一次、禁用不聚焦、`Clear()` 与范围 `Clear()` 只回调 `OnClear`、`SetPickerValue` 跨重开保持且程序化面板变化不触发 `OnPanelChange`、`minDate` 夹取面板页；`go test ./components -run "TestCal|TestDatePicker|TestParse"` 全绿, 临时探针已删除；`registry.json` 给 `date-picker` 闭包补登 `select_model.go`（提供 `SelectSize` 枚举），临时项目 `add date-picker` / `add calendar` / `add --all` 后 `go build` 均通过。仍待验收: 150% DPI 像素对照、Space / Esc 关闭与焦点归还、范围模式在月 / 季 / 年粒度下的实机点选。

**实测(批次 C)**: 已用 demo 表单4 新卡片亮 / 暗主题真实操作验证 —— 空端范围（`WithDatePickerRangeEmpty(true, true)`）悬停触发区两端文字后各出现小 ×、点击起点 × 只清起点（触发区切成「开始日期 - 终点」、标签 `上次改动: 0`、进入面板点选只有终点时补起点并归一）, 再清终点后整范围清空走 `OnClear`；面板空范围首点落起点保持打开并立即显示「起点 × - 结束日期」分段占位, 次点补终点关闭；锁定起点（`WithDatePickerRangeDisabled(true, false)`）面板只改终点, 早于起点的点选被忽略且面板保持、晚于起点的点选落值关闭；悬停预览（`WithDatePickerPreview(true)`）单选悬停 12/10 触发区淡色显示 `2026年12月10日`、下方当前值仍 `2026年12月19日`, 移出恢复；范围已选起点悬停 1/19 显示淡色 `2026年1月19日 - 2026年1月20日`（先后自动归一）, 悬停页脚「未来 7 天」显示淡色 `2026年12月19日 - 2026年12月26日`, 点选后落值关闭；`WithDatePickerShowWeek(true)` 单月面板左侧出现 49..53/1 周数列且宽度相应加宽, 周粒度 `WithDatePickerShowWeek(false)` 面板无周数列；暗色主题下分段 × / 占位词 / 淡色预览 / 周数列 / 悬停格令牌正常；`go test ./...` / `go vet ./...` 全绿（新增 `TestCalRangeAfterClickEx` / `TestDatePickerRangeOpenText` / `TestDatePickerPreviewDisplay` / `TestDatePickerShowWeekNumbers` / `TestCalendarPreviewInfo` / `TestDatePickerClearRangeEnd` / `TestDatePickerRangeDone`）；`add date-picker` / `add calendar` / `add --all` 闭包编译通过。仍待验收: 150% DPI 像素对照、月 / 季 / 年粒度下的空端与预览。

### 5.9 验收要点

- 粒度：`date / week / month / quarter / year` 单选与范围面板可点、可键盘、命中与悬停正确；回填归零规则（周=周一 / 月=月首 / 季=季首 / 年=1 月 1 日）与默认中文显示、`FieldValue()` 一致；`date` 粒度年 / 月下拉仍只切视图。
- 格式：自定义 Go 布局 / 多布局解析、范围分隔符、可输入形态回填与失效恢复；与 `Text()` / `FieldValue()` 一致，窄容器不折行。
- 清除：× 显隐、点击不弹层且焦点留在触发区、`OnChange(零值)` 与 `OnClear` 触发次数、可输入形态同步清空、禁用不显示。
- 边界：`disabledDate` 既有行为不回归；`minDate` / `maxDate` 禁选 + 翻页 / 下拉 / 键盘夹取 + 预设 / 今天不越界；范围两端校验。
- 开合 / 面板控制：`Open` / `Close` / `IsOpen` / `OnOpenChange` 状态变化才回调；`defaultOpen` 生效一次；`defaultMonth` 每次打开重置；`pickerValue` 受控；`OnPanelChange` 时机正确且程序化改值不触发；`placement` 翻转到界不越工作区。
- 关键交互：预设（相对 / 具体 / 函数值）、页脚文本与按钮（含今天）、自动换行与弹层高度联动、暗色 / 亮色令牌、150% DPI。
- 键盘与焦点：日历网格全部按键、新粒度键盘、触发区 Enter / Space / ↓ / Esc / Tab、可输入形态原生光标与 IME、`OnFocus` / `OnBlur` 成对触发、`Focus()` / `Blur()` 实际移动焦点。
- 状态与表单：invalid 红边红环、disabled 50% 且不可交互、sm 28 高与 Edit 内边距、Field 必填与禁用级联、`SetFieldState` 不回归。
- 批次 C 项（已落地回归）：`allowEmpty` 单端值显示与单端 × 清空、两端都清空走整范围清除回调、空端范围内点选补端与先后归一；`disabled: [from, to]` 锁定端点只改另一端、锁定端约束外的点选被忽略且不交换、两端都锁定点选不生效；`OnCalendarChange` 只在面板点选 / 键盘选中 / 单端清除时触发且 `end` 端别正确；`previewValue` 不改值与不回调、不写可输入形态的 Edit、移出 / 关闭恢复、预设悬停显示区间、锁定端拒绝的点选不预览；`showWeek` 周数列在单月 / 多月 / 范围 / 周粒度下宽度与对齐正确，`false` 可关闭周粒度周数列。
- 回归与分发：既有单选 / 范围 / 预设 / 可输入 / 禁用日期 / 月历键盘全不回归；纯装饰元素无原生焦点框；弹层开着切主题重绘；`registry.json` 的 `date-picker` 闭包（如新增文件 / 依赖同步更新）逐组件单独安装 + `go build ./ui` 通过；demo 表单4 补示例卡；`go test ./...` / `go vet ./...` 全绿。

## 六、Slider

### 6.1 结论

antd Slider 的价值在**刻度体系与范围交互的完整语义**: `marks` 分段刻度(含 `step=null` 只落刻度、点击刻度标签把最近滑块移到该刻度)、`dots` 步进点、`included` 包含 / 并列关系、`startPoint` 单值高亮起点、数值 Tooltip(`formatter` 自定义 / `null` 隐藏、`open` 常显常隐、`placement`)、`disabled` 数组按 handle 禁用(禁用 handle 作为其他 handle 的移动边界)、`range.draggableTrack` 已选区间整体平移、`range.editable` + `minCount` / `maxCount` 动态增减节点, 以及 `keyboard` 开关与 `focus()` / `blur()` 方法。视觉全部换成 shadcn: 轨道 / 已选区间 / 滑块沿用现有 `slider.tsx` 的几何与令牌, 刻度文字 / 圆点 / 气泡用 shadcn 令牌自绘或复用运行时 Tooltip; antd 的蓝色轨迹 / 10px 手柄 / 圆点配色不搬。现有 `slider`(`components/slider.go`)已覆盖单值 / 范围 / 多滑块、`min` / `max` / `step` 吸附、垂直 / 反向、整体禁用、`minStepsBetweenThumbs`、`largeStep`、`thumbAlignment=edge`、点击跳转 / 拖动 / 键盘、`OnChange` / `OnValuesChange` / `OnValuesCommit` 与 Field 集成; antd 的 `range` 布尔开关与 number / 数组双形态, 在本库由 `values` 数组长度自然表达(1 单值 / 2 范围 / 3+ 多点)。结论: **不新增组件**, 缺口按 6.7 批次补在现有 `slider` 上。

### 6.2 特性汲取表

| 编号 | 特性 | antd 语义 | 本库处理 | 优先级 | 状态 |
|---|---|---|---|---|---|
| SL1 | 单值 / 范围 / 多滑块 | `value` / `defaultValue` 支持 number 与 number[]; `range` 开双滑块; 多点组合用多元素数组 | 已落地: `WithSliderValues` / `WithSliderRangeValue`, 数组长度 = 滑块数(1 单值 / 2 范围 / 3+ 多点); 自动升序、夹取值域、按最小间距拉开; `Value` / `Values` / `ValueAt` / `SetValue` / `SetValues` / `SetValueAt` | P0 | 已落地 |
| SL2 | 值域与步进 | `min` / `max` / `step`(默认 1); 取值吸附到 `min + n×step` 并夹取值域 | 已落地: `WithSliderRange` / `WithSliderStep`(step=0 为连续, 对齐 Base UI / shadcn); `step=null`(仅 marks / min / max 可选)归 SL7 | P0 | 已落地 |
| SL3 | 垂直 / 反向坐标轴 | `vertical`、`orientation`(同时给时 orientation 优先)、`reverse` | 已落地: `WithSliderVertical` / `WithSliderInverted`; 反向同时翻转视觉与方向键走向; 不另开 orientation 同义项 | P0 | 已落地 |
| SL4 | 整体禁用 | `disabled=true` 整体失效 | 已落地: `WithSliderDisabled` / `SetDisabled`, 不可点 / 不可聚焦 / 50% 组级透明预混(滑块不透出下层区间) | P0 | 已落地 |
| SL5 | 禁用指定 handle | `disabled` 可传 `boolean[]`, 按索引禁用对应 handle; 禁用 handle 作为移动边界, 其他 handle 无法越过; 禁用 handle 不可拖 / 不可键盘; 任一 handle 禁用时 `editable` 自动关闭; 全部禁用等价整体禁用 | 缺口: 现有仅整体禁用; 需新增与 `values` 对齐的逐 thumb 禁用标志, 接入拖动 / 键盘 / 点击跳转(相邻可用 thumb 被夹在禁用 thumb 之间), 组级禁用解除后保留各 thumb 自身状态 | P1 | 已落地 |
| SL6 | 键盘与 keyboard 开关 | `keyboard` 默认 true; `←↓` / `→↑` 一个步进、`Home` / `End` 到 min / max、`PageUp` / `PageDown` 两次单步(±2 步); `keyup` 触发 `onChangeComplete` | 部分落地: 方向键(step, 连续时 ±5%)、`Shift+方向` 与 `PageUp` / `PageDown` 走 `largeStep`(默认 step×10, 可 `WithSliderLargeStep` 覆盖)、`Home` / `End`、inverted 反向、focus-visible 环已有; 缺口: 无 `keyboard` 关闭开关(只能整体禁用); 保留现有 `largeStep` 步幅与每次按键触发 `OnValuesCommit` 的口径, 不改成 antd 的 ±2 步 / keyup | P1 | 已落地 |
| SL7 | marks 刻度标记 | `marks` 以数值为键标注刻度(可为 `{label, style}`), 位置在轨道旁; 可点击标签把最近 handle 移到该刻度; `step=null` 时可选值仅有 marks、`min`、`max` | 缺口: 需 `SliderMark{Value, Label}` + `WithSliderMarks`; 越界刻度忽略; 水平在轨道下方 / 垂直在左侧排布, 相邻标签重叠时避让; 点击标签移动最近可用 thumb; 新增 marks 吸附模式(拖动 / 点击 / 键盘都在 marks、min、max 中取最近值) | P1 | 已落地 |
| SL8 | dots 步进点 | `dots` 在每个有效步进位置画圆点, 落在已选区间内为激活态 | 已落地: `WithSliderDots`, 按 step 在轨道上画等距圆点(同 antd dot 几何: 直径 8px、2px 描边在圆内, 内芯取 Card, 激活描边 Ring / 未激活描边 Border); 点过密时按最小 12px 间距抽稀; 纯展示, 不参与命中 | P2 | 已落地 |
| SL9 | included 包含关系 | `included` 默认 true: marks 场景下已选区间连续高亮; false 表示并列, 不画连续已选轨道(marks / dots 也不着激活色) | 缺口: `WithSliderIncluded(false)` 不画已选区间、marks / dots 不着激活色; 不影响取值与交互 | P1 | 已落地 |
| SL10 | startPoint 单值高亮起点 | 单滑块模式高亮轨道的起始值, 默认 `min`; 用于以中点 / 任意值为原点的双向填充 | 缺口: `WithSliderStartPoint`, 只改单值模式下已选区间与 marks / dots 激活区间的几何起点(水平 / 垂直 / inverted 统一走 `geoFrac`); 多滑块忽略 | P2 | 已落地 |
| SL11 | 数值 Tooltip | 悬停 / 聚焦 / 拖动 handle 时显示当前值; `formatter` 自定义内容、`null` 隐藏; `open=true` 常显 / `false` 常隐; `placement` 默认水平 `top`、垂直 `right`; 自动避让工作区; 自动模式多滑块只显示活动 handle 一个气泡; 拖整段轨道不显示 | 缺口: `WithSliderTooltipFormatter` / `WithSliderTooltipHide` / `WithSliderTooltipOpen` / `WithSliderTooltipSide`; 气泡复用运行时 Tooltip 的 shadcn 视觉(手动锚点模式), 跟随 thumb 中心并夹进工作区, 非激活窗不抢焦点; 默认数值文本四舍五入到两位小数 | P1 | 已落地 |
| SL12 | 范围整体拖拽 | `range.draggableTrack`: 拖已选区间整体平移, 保持跨度、按 step 吸附、两端夹进 `[min, max]`; `step=null` 时不支持; 有禁用 handle 时不生效; 拖动整段不显示 Tooltip | 缺口: `WithSliderDraggableTrack`; 按下点落在首尾已选区间内部且不是 thumb 时进入整体平移, 以按下快照为基准偏移, 松手 commit; 与 editable 互斥 | P2 | 已落地 |
| SL13 | 动态增减节点 | `range.editable` + `minCount` / `maxCount`: 点击轨道空白新增节点(达 `maxCount` 后改为移动最近 handle), 新节点立即聚焦可拖; 拖 handle 垂直离开轨道 >130px 松手删除; `Delete` / `Backspace` 删除当前节点; 数量受 `minCount` / `maxCount` 限制; 与 `draggableTrack` 互斥; 任一 handle 禁用时整体关闭 | 缺口: `WithSliderEditable(minCount, maxCount)`; 点击轨道空白在命中值处插入 thumb(按 step / marks 吸附、不与已有值重合), `Delete` / `Backspace` 删除活动 thumb, 拖出阈值用逻辑像素; 删除后焦点前移; 值顺序与索引联动(禁用标志 / 回调值) | P2 | 已落地 |
| SL14 | 变更 / 完成事件 | `onChange` 值变化时连续触发; `onChangeComplete` 在 `mouseup` / `keyup` 触发(`onAfterChange` 已废弃) | 已落地: `OnChange(func(float64))`(单值兼容) / `OnValuesChange(func([]float64))` / `OnValuesCommit(func([]float64))`(拖动松手与键盘调整时) | P0 | 已落地 |
| SL15 | focus() / blur() 与焦点回调 | 方法 `focus()` / `blur()`; `onFocus` / `onBlur` | 缺口: 现有只在点击时内部 `SetFocus`, 未导出 Focus / Blur / OnFocus / OnBlur; 参考 Checkbox / DatePicker 口径: `OnFocus` / `OnBlur` 挂 SetFocus / KillFocus 成对触发、禁用不触发, `Blur()` 归还宿主窗口焦点 | P2 | 已落地 |
| SL16 | Form / Field 集成 | `Form.Item` 直接受控 number / number[] | 已落地: `FieldValue`(值文本) / `SetFieldState`(级联禁用) / `FieldDisabled`; Slider 没有 invalid 红态(antd 也无 status), 不做 | P1 | 已落地 |

### 6.3 不搬

- **antd 视觉与 Design Token**: `#91caff` / `#1677ff` 蓝、10 / 12px 手柄、2 / 2.5 边框、`dotBorderColor` / `railBg` / `trackBgDisabled` 等 token, 以及 `handleActiveOutlineColor` 外框 —— 全部按 shadcn 令牌与现有 `slider.tsx` 几何(轨道 h-1 muted、已选 primary、滑块 size-3 白底 + ring 描边、hover / 拖动 / focus-visible 环)出图。
- **`classNames` / `styles` 语义化插槽与 rc 级渲染钩子**: `root / track / tracks / rail / handle / mark` 的 class / style 对象与函数形态、废弃的 `railStyle` / `trackStyle` / `handleStyle`、`dotStyle` / `activeDotStyle`、`handleRender` / `activeHandleRender` 都是 React / DOM 概念, 不引入; 刻度标签只取纯文本, 复杂标签 / 自定义外观用外部元素或后续绘制钩子解决。
- **React / DOM 专属属性**: `id` / `className` / `style` / `tabIndex` / `autoFocus` / `aria*` / `onFocus` 的 DOM 事件对象、`getPopupContainer`、`autoAdjustOverflow`(弹层定位与工作区夹取由本库自行处理)、`onBeforeChange` / `count` / `allowCross` / `pushable`(rc 级, antd 未暴露; 本库 values 始终升序不交叉, 最小间距已由 `WithSliderMinStepsBetweenThumbs` 表达)。
- **`range` 布尔 / 对象双形态与受控 / 非受控命名**: 本库由 `values` 数组长度决定单值 / 范围 / 多点, `value` / `defaultValue` 的受控与非受控统一为构造选项 + `SetValue(s)` 程序化写入(不触发回调), 不另加 `range` 开关或 `defaultValue` 别名; 废弃的 `onAfterChange` 由 `OnValuesCommit` 承担。
- **`vertical` 与 `orientation` 双开关**: 只保留 `WithSliderVertical`, 不另加同义字段。
- **带输入框同步 / 带 icon 的滑块**: antd 页面是组合示例(InputNumber 双向同步、轨道两端放图标), 不是 Slider 内置能力; 本库由调用方用 `Input`(步进器) / `Label` / 图标元素在流式布局里组合, 后续可在 demo 补示例卡, 不新增 Slider 联动 API。
- **多点组合 demo 的渐变轨道、RTL 镜像**: 自定义轨道配色与 RTL 方向不在本库范围; marks / dots 的激活色一律用主题令牌。

### 6.4 shadcn 映射

```
              ┌───────┐
              │  50   │ ← 数值 Tooltip: shadcn 气泡(水平在滑轨上方, 垂直在右侧)
              └───┬───┘
    ○━━━━━━━━━━━━━●━━━━━━━━━━━━○      ← 轨道 h-1 muted / 已选 primary; thumb size-3 白底 + ring
    0        25        50       100  ← marks: text-xs, 区间外 muted-foreground, 区间内 foreground
    ○        ○         ○        ○    ← dots: 步进点 8px 描边圆点(内芯 Card; 区间外 border 描边, 区间内 ring 描边)
```

| 部位 | 规格 |
|---|---|
| 轨道 / 已选区间 / 滑块 | 沿用现有 shadcn `slider.tsx` 几何与令牌; `included=false` 只画轨道、不画已选区间; `startPoint` 改单值模式已选区间的几何起点; 全部在 Slider 自身 `onPaint` 里绘制, 不建额外子元素 |
| marks | 刻度标签 12px: 未激活 muted-foreground、落在已选区间内 foreground; 水平在轨道下方 8px 居中, 垂直在轨道左侧右对齐 / 居中; 相邻标签重叠时按量宽避让(跳过或省略号); 轨道上的刻度短线 2px 宽(以刻度值为中心, 与步进点 / 滑块同心)、伸出轨道 6px, 先于轨道画并伸到轨道中线(轨道盖住轨道内部分, 端点刻度顶进圆角不留缝), 轨道两端在有端点刻度时外扩到刻度线外缘; 未激活 muted-foreground/50、激活 foreground/60; 点击标签的命中由 Slider 的 `LButtonDown` 按标签矩形判定, 纯装饰不建元素、不登记焦点 |
| dots | 直径 8px 描边圆点(同 antd dot): 2px 描边在圆内、内芯取宿主表面色 Card, 未激活描边 Border、激活描边 Ring(primary 的中间色, 与滑块描边同色); 按 step 等距排布, 与轨道中线对齐; 先画刻度短线再画圆点(圆点盖住短线靠近轨道的一段); 点过密时按最小 12px 间距抽稀; 不参与命中 |
| 数值气泡 | 复用运行时 `Tooltip` 的气泡视觉(shadcn 令牌), 跟随 thumb 中心定位(水平默认上方, 垂直默认右侧, 可配), 超出工作区翻转 / 夹取; 拖整段轨道时不显示; 非激活窗不抢焦点 |
| 禁用 handle | 该 thumb 按组级 50% 与宿主底色预混(同整体禁用口径, 不透明), 无 hover / drag / focus-visible 环; 其他 handle 到它为止被夹住; 点击 / 键盘跳过它 |
| editable | 新增 thumb 出现即获焦点并可直接拖; 垂直拖出 >130 逻辑像素进入删除态(该 thumb 淡化 / 半透明), 松手移除; 达到 `maxCount` 后点击轨道改为移动最近可用 thumb |
| 装饰 / 焦点 | marks / dots / 标签 / 气泡都不进 Tab 顺序; 若后续把标签或气泡做成元素, 纯装饰部分必须 `EnableMouseThrough(true)` + `EnableFocus(false)` + `EnableDrawFocus(false)`(见 DESIGN 210) |

### 6.5 建议 API

```go
// 已有(保持不变)
func NewSlider(x, y, cx, cy int32, hParent int, opts ...SliderOption) *Slider
WithSliderRange(min, max float64) / WithSliderStep(step float64)
WithSliderValues(vals ...float64) / WithSliderRangeValue(from, to float64)
WithSliderVertical() / WithSliderInverted() / WithSliderDisabled()
WithSliderMinStepsBetweenThumbs(n int) / WithSliderLargeStep(step float64)
WithSliderThumbAlignment(a SliderThumbAlignment)
Value() / Values() / ValueAt(i) / SetValue(v) / SetValues(vals...) / SetValueAt(i, v)
SetDisabled(v) / Disabled() / OnChange / OnValuesChange / OnValuesCommit
FieldValue() / SetFieldState / FieldDisabled

// 新增: 刻度与高亮关系(SL7–SL10)
type SliderMark struct {
	Value float64
	Label string // 空 = 只画刻度短线 / 点, 不写文字
}
func WithSliderMarks(marks ...SliderMark) SliderOption
func (s *Slider) SetMarks(marks ...SliderMark) *Slider
func (s *Slider) Marks() []SliderMark
func WithSliderDots(on ...bool) SliderOption        // dots: 每个有效步进位置一个点
func WithSliderIncluded(on bool) SliderOption       // included: 默认 true; false = 并列不填充轨道
func WithSliderStartPoint(v float64) SliderOption   // 单值高亮起点, 默认 min
func WithSliderSnapMarks(on ...bool) SliderOption   // antd step=null: 只能落在 marks / min / max

// 新增: 数值 Tooltip(SL11)
func WithSliderTooltipFormatter(fn func(v float64) string) SliderOption // 返回空串 = 该气泡不显示
func WithSliderTooltipHide() SliderOption                               // formatter=null
func WithSliderTooltipOpen(open bool) SliderOption                      // true 常显 / false 常隐
func WithSliderTooltipSide(side TipSide) SliderOption                   // 水平默认上, 垂直默认右

// 新增: 逐 thumb 禁用 / 键盘开关 / 焦点(SL5 / SL6 / SL15)
func WithSliderDisabledThumbs(disabled ...bool) SliderOption // 与 values 一一对应
func (s *Slider) SetThumbDisabled(index int, disabled bool) *Slider
func (s *Slider) ThumbDisabled(index int) bool
func WithSliderKeyboard(on bool) SliderOption // 默认 true; false 仍可聚焦但不响应键盘调值
func (s *Slider) OnFocus(fn func()) *Slider
func (s *Slider) OnBlur(fn func()) *Slider
func (s *Slider) Focus() *Slider
func (s *Slider) Blur() *Slider

// 新增: 范围交互(SL12 / SL13)
func WithSliderDraggableTrack(on ...bool) SliderOption // 拖已选区间整体平移
func WithSliderEditable(minCount, maxCount int) SliderOption // 动态增减节点(0 = 不限); 与 DraggableTrack 互斥
```

### 6.6 交互与键盘

- **现有行为(不回归)**: 点击轨道把最近的滑块跳到点击位置并开始拖; 按住滑块拖拽(捕获鼠标, 拖出元素也继续); 多滑块始终升序、不相交, 相邻间距受 `minStepsBetweenThumbs` 约束; 点击后显式 `SetFocus`; 滑块 hover / 拖动 / 键盘焦点显示 ring-3 光环; 整体禁用不可点、不可聚焦; 垂直方向值从下往上增长, inverted 同时翻转视觉与方向键。
- **键盘(SL6)**: `←→` / `↑↓` 一个步进(step=0 连续时 ±5% 值域), `Shift+方向` 与 `PageUp` / `PageDown` 走 `largeStep`(默认 step×10, 可显式覆盖), `Home` / `End` 到两端, inverted 反向; `WithSliderKeyboard(false)` 时焦点仍可落在 Slider(焦点环照常)但不响应键盘调值; 键盘调整仍每次按键触发 `OnValuesCommit`(保持现有口径)。
- **marks / dots / included(SL7–SL9)**: `marks` 的 `Value` 必须在 `[min, max]` 内, 越界忽略、按值升序; 点击标签把最近的可用 thumb 移动到该刻度(不新增节点, 受相邻 thumb 间距 / 禁用边界约束); 刻度吸附模式(`WithSliderSnapMarks`)下可选值只有 `{marks, min, max}`, 拖动 / 点击 / 方向键都取最近的对齐值(Home / End 仍到 min / max); `dots` 只负责展示每个有效步进位置; `included=false` 时不画已选区间, marks / dots 也不着激活色, 取值与交互不变。
- **startPoint(SL10)**: 只影响单值模式的高亮轨道与 marks / dots 激活范围的几何起点(默认 `min`, 值域外夹取), 不改变值域 / 取值 / 键盘; 多滑块始终在首尾 thumb 之间高亮, 忽略 `startPoint`; 与 edge 对齐的滑块活动区间互不干扰。
- **数值 Tooltip(SL11)**: 悬停 / 聚焦 / 拖动 thumb 时显示当前值; 松手后光标仍在 thumb 上则保持, 否则收起; `WithSliderTooltipHide()` 完全隐藏; `WithSliderTooltipFormatter` 返回空串表示该 thumb 不显示气泡; `WithSliderTooltipOpen(true)` 所有 thumb 常显各自气泡, `false` 永远不显示(即使拖动 / 悬停); 自动模式多滑块只保留活动 thumb 一个气泡; 垂直默认右侧、水平默认上方, 超出工作区翻转并夹取; 拖整段轨道时不显示。
- **逐 thumb 禁用(SL5)**: 禁用的 thumb 不可拖、不可键盘、不参与点击命中与 hover 环; 作为固定边界: 左侧可用 thumb 上限为它的值, 右侧可用 thumb 下限为它的值(拖动与键盘都夹住, 保持现有排序与最小间距); 点击轨道只在未禁用 thumb 的可活动区间内找最近项, 被禁用边界隔开或全部禁用时点击无效果; 任一 thumb 禁用时 `editable` 自动关闭; 整体禁用解除后各 thumb 自身禁用状态保留。
- **范围整体拖拽(SL12)**: 按下点落在首尾已选区间内部且不是任何 thumb 热区时进入整段平移(否则仍走 thumb 拖动 / 点击跳转); 以按下时快照为基准把拖动位移换算成值偏移, 按 step / marks 吸附后整体平移, 两端夹进 `[min, max]` 保持跨度; 有禁用 thumb 时整段拖拽关闭; 刻度吸附模式(`WithSliderSnapMarks`)下不支持; 松手触发 `OnValuesCommit`; 拖动中不显示数值 Tooltip。
- **动态增减节点(SL13)**: 点击轨道空白在命中值处插入新 thumb(按 step / marks 吸附, 不与已有 thumb 重合; 已有 thumb 下方仍走点击跳转), 新 thumb 立即获焦点并进入可拖状态; 达到 `maxCount` 后点击改为移动最近可用 thumb; 拖动 thumb 沿垂直于轨道的方向移出超过 130 逻辑像素进入删除态, 松手删除该 thumb, 未超过阈值则恢复为正常拖动; `Delete` / `Backspace` 删除当前活动 thumb; 当前数量等于 `minCount` 时删除不生效; 删除后焦点落到前一个 thumb(没有则落到后一个); 与 `WithSliderDraggableTrack` 互斥(同时开启时忽略整段拖拽); 每次增减都把新值数组交给 `OnValuesChange` / `OnValuesCommit`, 索引与 `WithSliderDisabledThumbs` 对齐。
- **焦点(SL15)**: `Focus()` 把焦点给当前活动 thumb(默认第一个可用 thumb), `Blur()` 归还宿主窗口焦点; `OnFocus` / `OnBlur` 只在焦点进入 / 离开 Slider 时各触发一次, 禁用不触发; 参考 Checkbox / DatePicker 的同一接线口径。

### 6.7 落地批次

1. **批次 A(P1 刻度与提示)** — 已落地: SL7 `marks`(含点标签跳值与 marks 吸附模式)、SL8 `dots`、SL9 `included`、SL10 `startPoint`、SL11 数值 Tooltip(复用运行时 Tooltip 视觉与定位, `withTipManual` 手动锚点)、SL6 `WithSliderKeyboard(false)` 开关。
2. **批次 B(P1 逐 handle 禁用)** — 已落地: SL5 禁用边界(拖动 / 键盘 / 点击跳转 / 整体禁用恢复 / 与 editable 联动)。
3. **批次 C(P2 范围高级交互)** — 已落地: SL12 `draggableTrack` 整段拖拽、SL13 `editable` 动态增减节点(`minCount` / `maxCount`、`Delete` / `Backspace`、拖出 130px 阈值、与 draggableTrack 互斥)。
4. **批次 D(P2 焦点补齐)** — 已落地: SL15 `Focus()` / `Blur()` / `OnFocus` / `OnBlur`。
5. 其余按 6.3 不搬。每批落地后: 更新本表状态 → `已落地`, 完成记录进 [CHANGELOG.md](CHANGELOG.md); 不写日期。

### 6.8 实现前探针验证

- marks / dots 占位: 现有元素只沿轨道方向留 `sliderHalo×2` 余量, 水平滑块的上下、垂直滑块的左右没有标签空间 —— 需要新增刻度留白(扩元素尺寸并在布局里体现), 量宽 12px 文字, 相邻标签重叠时避让 / 省略; 暗色 / 150% DPI 下标签位置与像素对齐。
- dots: 大值域小步进(如 0~100 step 1 = 101 个点)时的抽稀阈值与性能; 激活点颜色与已选区间端点对齐。
- `included=false` / `startPoint`: 透明元素重绘不擦底(见 DESIGN 28), 不画已选区间 / 改起点后旧区间像素不残留; 水平 / 垂直 / inverted 三向的 `startPoint` 几何与 edge 对齐互不影响; 单值 vs 多值分支。
- 数值 Tooltip: 气泡跟随 thumb 中心(水平上方 / 垂直右侧)、拖到工作区边缘翻转与夹取、拖动中每帧更新不抖; 弹层是非激活窗不抢焦点也不吞点击(xcgui 窗口激活与 `WM_MOUSEACTIVATE` 行为同现有浮层); 弹层开着切主题要自己订阅重绘(见 DESIGN 8.58); 多滑块只留活动 thumb 气泡、松手后正确收起并清理过渡条目。
- 逐 thumb 禁用: 边界夹取在拖动 / 键盘 / 点击跳转 / 整段平移下一致; 与 `minStepsBetweenThumbs` 叠加; 全部 thumb 禁用与整体禁用观感 / 行为一致; 组级禁用再启用后各 thumb 状态保留(参考 Checkbox 组级禁用)。
- 整段拖拽: 按下命中优先级(thumb 热区 > 已选区间 > 轨道空白); 偏移换算按 step / marks 吸附后两端夹取、跨度不变; 拖动中与点击跳转不打架; 松手 `OnValuesCommit` 只触发一次; 与 `editable` 互斥。
- 动态增减节点: 点击新增 thumb 的插入位置与索引(禁用标志 / 回调值 / `active` 焦点索引跟着重排); `maxCount` 满后的退化行为; 垂直拖出 130px 阈值的手感(逻辑像素, 不随 DPI 缩放)、松手删除与超过阈值但拖回; `Delete` / `Backspace` 删除与 `minCount` 保护; 删除后旧 thumb 像素无残影、容器 reflow 正常。
- 焦点 / 键盘开关: `keyboard=false` 时仍可 Tab 聚焦并显示焦点环但按键不改值; `Focus()` / `Blur()` 真正移动焦点(参考 Checkbox / DatePicker 的单测与探针); `OnFocus` / `OnBlur` 成对且禁用不触发。
- 纯数值逻辑补单测: marks 吸附取最近值、禁用边界夹取、整段偏移夹取、新增 thumb 插入位置、`minCount` / `maxCount` 判定。
- 分发: 若 SL11 复用运行时 Tooltip 组件, `registry.json` 的 `slider` 闭包要补 `tooltip` 依赖; 逐组件安装 `add slider` 后 `go build ./ui` 通过; demo 表单1 滑动条卡片补刻度 / 提示 / 禁用指定滑块 / 可增减示例卡。

**实测**: 已用 demo 表单1 新卡片(亮 / 暗主题)真实操作验证 —— 刻度 marks + dots: 标签在轨道下方按刻度居中、激活刻度文字提亮、步进点等距且激活点为反色, 点击 `75°C` 标签把滑块跳到 75; 仅刻度吸附: 点击滑块后 → 方向键从 50 连跳两格到 100(标签 `极快`), 中间不落非刻度值; `startPoint=50` 的单值滑块高亮 50→80, `included=false` 只画轨道不填充; 数值气泡: 悬停 / 拖动显示自定义 `30°C` 与默认数值(连续值 55.85), 松手指针离开后收起, 垂直滑块默认显示在右侧, 暗色下气泡随主题反色; 逐滑块禁用: 中间滑块淡化, 点击 60 位置移动的是右侧 80 而非锁定的 50(显示 `20/50/56`), 被禁用边界隔开的段不会被越过; 整段拖拽: 按住 20-70 区间中部右拖 → `35 - 85` 跨度不变且按 step 5 对齐; 动态增减节点: 点击轨道空白新增 45(新滑块带 focus 环与气泡并可直接拖), 向下垂直拖出超过 130px(逻辑像素)松手删除回到 `25/75`; 垂直刻度标签 `高/中/低` 在轨道左侧对齐、数值气泡在右侧; `go test ./...` / `go vet ./...` / `GOARCH=386 go build ./...` 全绿(新增 marks 归一 / 刻度吸附 / 单值起点区间 / 禁用边界 / 可编辑插入 / 整段拖拽门槛与位移夹取 / 气泡目标判定 单测); `registry.json` 的 `slider` 闭包补 `tooltip` 依赖并逐组件 `add slider`、`add --all` 编译通过。仍待验收: 150% DPI 像素对照、超长刻度标签在窄容器下的避让省略、常显气泡(`WithSliderTooltipOpen(true)`)多滑块同屏定位。

### 6.9 验收要点

- 现有能力不回归: 单值 / 范围 / 多滑块、连续 / 步进、edge / center、垂直 / inverted、整体禁用、`minStepsBetweenThumbs`、`largeStep`、点击跳转 / 拖动 / 键盘、`OnChange` / `OnValuesChange` / `OnValuesCommit`、Field 集成、亮 / 暗主题、150% DPI。
- 刻度: `marks` 标签位置正确(水平下方 / 垂直左侧)、激活区间着色、点击标签跳值、越界刻度忽略、吸附模式只能落在 marks / min / max; `dots` 等距与抽稀、`included=false` 不画已选区间且不着激活色; `startPoint` 在水平 / 垂直 / inverted 下起点正确、多滑块忽略。
- 数值 Tooltip: 悬停 / 聚焦 / 拖动显示、松手收起、`open` 常显 / 常隐、formatter 与隐藏、多滑块只显示活动 thumb、垂直默认右侧、边缘翻转与夹取、不抢焦点、切主题重绘。
- 逐 thumb 禁用: 禁用 thumb 不可拖 / 不可键盘 / 无环, 其他 thumb 在边界处被夹住, 被边界隔开的点击不生效, 与 editable 联动关闭, 组级禁用恢复后状态保留。
- 范围交互: `draggableTrack` 整体平移保持跨度、按 step 吸附、两端夹取、与 editable 互斥; `editable` 点击新增 / 上限退化移动 / 垂直拖出删除 / `Delete`·`Backspace` 删除 / `minCount` 与 `maxCount`、新 thumb 聚焦可拖、松手 commit 一次。
- 焦点与开关: `WithSliderKeyboard(false)` 可聚焦不调值; `Focus()` / `Blur()` 真正移动焦点; `OnFocus` / `OnBlur` 成对触发、禁用不触发。
- 回归与分发: 纯装饰元素无原生焦点框(见 DESIGN 210); `registry.json` 的 `slider` 闭包(如新增 Tooltip 依赖)逐组件安装 `add slider` 后 `go build ./ui` 通过, `add --all` 通过; demo 表单1 补示例卡; `go test ./...` / `go vet ./...` 全绿。

## 七、TimePicker

### 7.1 结论

antd TimePicker 的价值在**完整的时间选择语义**: 输入或从浮层选择(`format` 决定时 / 分 / 秒 / 上午下午列)、`hourStep` / `minuteStep` / `secondStep` 步长、`disabledTime` 动态禁用与 `hideDisabledOptions`、`allowClear` / `onClear`、`showNow` 此刻与 `renderExtraFooter` 页脚、`previewValue` 悬停预览、`defaultOpenValue`、`changeOnScroll`、`needConfirm` 确认按钮、12 小时制, 以及 `size` / `status` / `placement` / `open` 与 `focus()` / `blur()`, 还有 `TimePicker.RangePicker` 范围时间(`order` 自动排序、分端 `disabledTime`)。

本库已有独立 `time-picker`(与 `date-picker` 配对; DatePicker 的 `showTime` 明确不做、时间由 TimePicker 承担, 见 5.3): 触发区是 outline 按钮(时钟图标 + `HH:mm`), 弹层是 `popoverPanel` 里的两列原生 ListBox(时 / 分, 28×8 可见、选择即生效、弹层保持打开), 已覆盖基本选择 / 空态(`SetEmpty` / `Empty` / `Clear` / `OnClear` / `WithTimePickerClearable`) / invalid / Field; 视觉沿用 shadcn 令牌(触发区同 DatePicker, 条目自绘: 选中 `bg-primary` + `primary-foreground`、悬停 `bg-accent` 150ms)。

结论: **不新增组件**, 缺口按 7.7 补在现有 `time-picker`(`components/timepicker.go`)上: 批次 A 为核心补齐(格式与秒列、步长、禁用时间、触发区清除钮、尺寸档、整控件禁用、键盘开层与弹层列间导航), 批次 B 为面板增强(12 小时制、开合与定位、焦点回调、悬停预览、页脚 / 此刻、默认打开值、滚动即改变、关闭动作), 批次 C 为结构扩展(可输入形态 TP17、范围选择 TP18)。**确认按钮 `needConfirm` 不搬**: 保持"选择即生效、弹层保持打开"的现有口径(见 7.3)。**补充关闭动作**: 双击同一项 / Enter 关闭并归还焦点; 可选页脚「关闭」项(`WithTimePickerCloseButton`, 默认关, 选值点选时已生效, 只关层不提交, 见 TP19 / 7.6)。

### 7.2 特性汲取表

| 编号 | 特性 | antd 语义 | 本库处理 | 优先级 | 状态 |
|---|---|---|---|---|---|
| TP1 | 值与单选(基本 / 受控) | `value` / `defaultValue`(dayjs)、`onChange(time, timeString)`; 未选回 `null`; 默认格式 `HH:mm:ss` | 已落地(时分整数模型): `WithTimePickerValue(hour, minute)` / `Hour()` / `Minute()` / `SetTime(h, m)`(程序化不回调) / `Text()` "HH:mm" / `OnChange(func(hour, minute int))` / `Empty()`; 读写夹取 0–23 / 0–59; 未选 / 清空语义由 `Empty()` 与 `Text()==""` 表达; 秒随 TP2 补 `Second()` / `SetHMS`; 不引入 dayjs, 无 timeString 第二参数(取 `Text()`) | P0 | 已落地 |
| TP2 | 格式与列(选择时分 / 秒) | `format` 默认 `HH:mm:ss`; 浮层中的列随 `format` 变化, 略去某部分对应列就消失(时 / 分 / 秒) | 新增 `WithTimePickerFormat(layouts ...string)`(Go 布局, 口径同 DatePicker DTP4: 第一个显示、其余供可输入解析), 由布局推导列集与顺序(时 / 分 / 秒, 省略则不出列); 默认保持 `15:04` 两列(不破坏现有 `Text()` / 表格单元格 / demo); 含秒时增第三列, 值补 `Second()` / `SetHMS(h, m, s)`; `Text()` / `FieldValue()` 按布局输出 | P1 | 已落地 |
| TP3 | 步长选项 | `hourStep` / `minuteStep` / `secondStep`(默认 1): 列只展示步长的倍数 | 新增 `WithTimePickerHourStep(n)` / `MinuteStep(n)` / `SecondStep(n)`(默认 1); 列内容按 `0, n, 2n…` 生成, 滚动定位按"值→索引"映射; 当前值不在网格上时保留原值显示、列表无选中项, 点选后落到网格并回调 | P1 | 已落地 |
| TP4 | 禁用时间 | `disabledTime(now)` 返回 `disabledHours` / `disabledMinutes(selectedHour)` / `disabledSeconds(selectedHour, selectedMinute)`(可随已选时分动态变化); `hideDisabledOptions` 默认 false(禁用项显示但不可选) | 新增 `WithTimePickerDisabledTime(fn func(hour, minute, second int) (hours, minutes, seconds []int))`(按当前值返回各列禁用项, nil = 不禁用)与 `WithTimePickerHideDisabledOptions(on ...bool)`: 禁用项默认置灰、不可选、不高亮、键盘跳过; 隐藏模式从列中移除, 并随已选小时 / 分重建下属列(选中项重定位) | P1 | 已落地 |
| TP5 | 清除(`allowClear` / `onClear`) | `allowClear` 默认 true: 有值时悬停 / 聚焦出现 ×; 点击清空而不展开面板, `onChange(null)` 且 `onClear`(6.5); `AllowClearConfig` 可配图标 / 禁用 / 无障碍字段 | 已有: `SetEmpty` / `Empty` / `Clear()`(只回调 `OnClear`) / `OnClear` / `WithTimePickerClearable`(弹层底部"清空"按钮, 默认关); 已补: 触发区右侧 ×(与 DatePicker DTP5 同款: 24×24 幽灵钮, 有值且悬停 / 聚焦 / 弹层打开显示, 禁用不显示); `WithTimePickerClear(on bool)` 默认 true(`false` 关); 用户点击 × 清空且不打开弹层、焦点留触发区、回调 `OnClear`(`hour/minute` 回调无法表达空值, 清空语义由 `OnClear` + `Empty()` 承担, 不强行触发 `OnChange`); 保留旧 `WithTimePickerClearable` 的页脚清空钮(点了清空并关闭弹层); `AllowClearConfig` 的无障碍 / DOM 字段不搬 | P1 | 已落地 |
| TP6 | 尺寸档(`size`) | `size`: `large` 40 / 默认 32 / `small` 24 | 只取 default 32 / sm 28(输入类组件口径, 复用 `SelectSize`), 新增 `WithTimePickerSize(SelectSize)`; `cy=0` 按尺寸档高度, sm 的圆角 / 字号 / 图标 / 内边距与 DatePicker 同口径; 弹层与列保持 28 项高不随尺寸变 | P1 | 已落地 |
| TP7 | 整控件禁用(`disabled`) | `disabled` 禁用全部操作 | 已有: 禁用观感(50% 预混)与 `SetFieldState(invalid, disabled)` 级联; 已补: 构造期 `WithTimePickerDisabled()`、运行时 `SetDisabled(bool)` / `Disabled()`(口径同 DatePicker DTP14); 禁用不可点、不可聚焦、不可开层、不显示清除钮、不触发焦点回调 | P1 | 已落地 |
| TP8 | 校验状态与表单 | `status: error / warning / success / validating`; `Form.Item` 受控 | 已落地: `WithTimePickerInvalid()` / `SetInvalid(bool)`(destructive 边框 + 红环, 暗色不同浓度) + Field 集成(`SetFieldState` 级联校验 / 禁用、`FieldValue()` "HH:mm"、`FieldDisabled()`); warning / success / validating 不搬(7.3) | P1 | 已落地 |
| TP9 | 键盘(触发区 + 弹层列) | 输入框 / 面板可键盘操作(上下换项、确认 / 关闭) | 已有: 触发区是 Tab 站点(`xui.AttachWindow`)、弹层两列是原生 ListBox(点击 / 原生方向键选中); 已补: 触发区 `Enter` / `Space` / `↓` 开层与 focus-visible 环(同 DatePicker DTP16)、`Esc` 关层归还焦点; 打开后焦点交给第一列, `↑↓` 换项(跳过禁用)、`←→` / `Tab` 在时 / 分 / 秒 / 上午下午列间切换、`Enter` 关闭并归还焦点、最后一列 `Tab` 或 `Esc` 关闭; 程序化 `Open()` 不显示键盘环 | P1 | 已落地 |
| TP10 | 12 小时制(`use12Hours`) | `use12Hours` 默认 false; 开启后默认 format `h:mm:ss a`, 浮层增上午 / 下午列 | `WithTimePicker12Hours()`; 内部仍存 0–23, 小时列展示 `12, 01..11` + `上午 / 下午` 列(选 12 上午 = 00、12 下午 = 12); 默认显示 `下午 03:04` 口径(配 `WithTimePickerFormat` 时按布局的 `03` / `PM` 输出); `Text()` 与解析往返一致 | P2 | 已落地 |
| TP11 | 开合与定位(`open` / `placement`) | `open` / `onOpenChange(open)`; `placement` 四角(默认 `bottomLeft`), 空间不足翻转 | 已有: `Open()` / `Close()` / `IsOpen()`、弹层默认下方左对齐间距 4 并翻转 / 夹进工作区; 已补: `OnOpenChange(func(bool))`(ESC / 失焦 / 主动关都走, 状态真变化才回调一次)、`WithTimePickerDefaultOpen()`、`WithTimePickerSide(PopoverSide)` / `WithTimePickerAlign(PopoverAlign)`(口径同 DatePicker DTP13) | P2 | 已落地 |
| TP12 | 焦点方法与回调 | 方法 `focus()` / `blur()`(通用属性含 `onFocus` / `onBlur`) | `OnFocus(func())` / `OnBlur(func())`(挂 `SetFocus` / `KillFocus`, 成对一次, 禁用不触发)、`Focus()` / `Blur()`(作用于触发区; `Blur()` 归还宿主窗口焦点); 可输入形态由原生 Edit 焦点转入(TP17) | P2 | 已落地 |
| TP13 | 悬停预览(`previewValue`) | 6.0 起默认 `hover`: 悬停面板选项时输入框值临时变为该时间, 移出恢复、不提交 | `WithTimePickerPreview(on bool)`(默认关, 对齐 DatePicker DTP17) —— 悬停某列条目时触发区淡色显示候选时间(其余列取当前值), 移出 / 关闭恢复; 不写 `Hour()` / `Minute()` / `Text()`、不回调; 禁用条目不预览 | P2 | 已落地 |
| TP14 | 附加内容 / 此刻(`renderExtraFooter` / `showNow`) | `renderExtraFooter` 面板底部任意内容; `showNow` 面板显示"此刻"按钮(4.4); `addon` 已废弃 | 已有: `WithTimePickerClearable` 在弹层底部放"清空"按钮(占页脚位); 已补: 泛化页脚 `WithTimePickerFooter(items ...CalendarFooterItem)`(文本 / 按钮 / 禁用项, 与 DatePicker DTP12 同款, 自动换行并通知弹层重算高度)与 `WithTimePickerShowNow()`(页脚"此刻"幽灵钮: 把值设为当前系统时间并回调 `OnChange`, 弹层保持打开); "清空" / "此刻" / 自定义页脚项共用一行; `addon` 不搬 | P2 | 已落地 |
| TP15 | 默认打开值(`defaultOpenValue`) | 未选值时打开面板的初始时间(demo 用 `defaultOpenValue` 把空值面板定位到 `00:00:00`) | 已有: 未选值打开固定定位 00:00; 已补: `WithTimePickerOpenValue(hour, minute, second int)` 只改无值打开时各列的定位 / 高亮, 不写值、不触发回调; 有值时始终以当前值为准; 空态基准落进 `disabledTime` 禁用集合时顺延到最近可选的时 / 分 / 秒(如禁用 00-07 点则空态打开定位 08:00), 不把禁用项画成选中, 点其他列也不会把这个禁用值当基准写进结果 | P2 | 已落地 |
| TP16 | 滚动即改变(`changeOnScroll`) | `changeOnScroll` 默认 false: 滚动列时改变值(官方与 `needConfirm` 搭配) | `WithTimePickerChangeOnScroll()`(默认关) —— 滚动停止后把列首项(视口顶部第一行)写为值并回调 `OnChange`、弹层保持打开(本库无确认钮, 直接生效); 选中项对齐列首行, 列尾空占位行 + 底内边距让首尾项都能滚到首行; 滚轮步进可选 `WithTimePickerWheelOneRow()`(默认关: 原生每格 3 行; 开启后拦原生滚动, 每 120 增量走一行); 程序化 `scrollTo`(打开定位 / `SetTime` / 重建列)不触发 | P2 | 已落地 |
| TP17 | 可输入形态(输入或选择 / `inputReadOnly`) | 基本 demo 可直接在输入框键入时间; `inputReadOnly` 让输入框只读(避免移动端虚拟键盘); `needConfirm=false` 时失焦即提交 | 已落地: 新增 `WithTimePickerEditable()`(复用 DatePicker 可输入形态骨架: 原生 Edit 承载文字 / 光标 / IME + 右侧时钟图标钮开弹层; 按 `format` 多布局解析, 构成合法时间即回写并回调、Enter / 失焦收尾、解析失败恢复当前值、清空文字 → `SetEmpty` + `OnClear`; 范围模式退回普通触发区); `inputReadOnly` 由普通 / 可输入形态二选一自然表达, 不另开选项 | P2 | 已落地 |
| TP18 | 范围时间(`RangePicker`) | `TimePicker.RangePicker`: 属性同 DatePicker RangePicker + 分端 `disabledTime`(`type: start / end`) + `order` 默认 true 自动排序; `onCalendarChange` 给待选区间与端别 | 已落地(按本库范围口径, 单触发区 `起点 - 终点`, 不拆双输入框): `WithTimePickerRange()` / `WithTimePickerRangeValue(...)` / `Range()` / `SetRange(...)` / `OnRangeChange(...)`, 弹层左右两组列(起点 时 / 分 [/ 秒 / 上午下午] ｜ 终点 同构, 中间 1px 竖分隔线)点选即时生效; `WithTimePickerRangeOrder(on bool)` 默认 true(结束早于起点自动交换, false 不交换并把改动的端夹到另一端); `WithTimePickerRangeDisabledTime(fn(end int, hour, minute, second int) (hours, minutes, seconds []int))` 分端禁用; `OnCalendarChange` 给本次改动的端别(0 起点 / 1 终点); 空态两组以打开基准(`WithTimePickerOpenValue`)铺满后应用改动, 触发区空态显示「开始时间 - 结束时间」淡色占位词; 逐端留空不做(整范围清除沿用 TP5, 范围模式清除另回调 `OnRangeChange(零值)`); 页脚「此刻」把起止都设为当前时间且只回调 `OnRangeChange` | P2 | 已落地 |
| TP19 | 关闭动作(双击 / Enter / 页脚关闭按钮) | 非 antd 特性(本库补充): 选值即时生效, 补齐关闭弹层的操作 | 保持"选值即时生效"不变(不改 `OnChange` 时机): 500ms 内再次点到同一列的同一项(双击)或 `Enter` 关闭弹层、焦点归还触发区; 新增 `WithTimePickerCloseButton(on ...bool)` 在页脚显示「关闭」项(默认关; 选值点选时已生效, 只关层不提交 / 不暂存), 页脚"此刻 / 清空 / 自定义项"与默认弹层高度不受影响 | P2 | 已落地 |

### 7.3 不搬

- **antd 视觉与 token**: `#1677ff` 选中底、32px 条目高、6px 圆角、蓝色 hover / 清除钮、三档尺寸里的 40 / 24、`filled / borderless / underlined` 形态变体、`status` 的 warning / success 配色、页脚按钮样式 —— 全部换成 shadcn 令牌(触发区同 DatePicker / outline Button, 弹层 `popoverPanel`, 条目沿用现有 ListBox 自绘: 选中 `bg-primary` + `text-primary-foreground`、悬停 `bg-accent` 150ms; 尺寸只取 default 32 / sm 28)。
- **确认按钮 `needConfirm`**: 与现有"选择即生效、弹层保持打开(继续改另一列)"的口径冲突; 不做"确认前暂存、点确定才提交"的弹层形态, 也不加确定 / 取消页脚; 提交时机由 `OnChange` 承接, `changeOnScroll` 在本库直接即时生效(TP16)。
- **`status: warning / success / validating`**: shadcn 只有 `aria-invalid`(destructive), 不做 warning 等其余状态; 校验只留 invalid(TP8)。
- **形态变体 `variant`(outlined / filled / borderless / underlined)**: 本库输入类组件只有 outline 形态(+ sm 尺寸), 不做其余三种变体。
- **自定义 `prefix` / `suffix` / 废弃的 `suffixIcon` / `clearIcon`**: 固定 lucide(`clock` / `x`), 不开放 ReactNode 插槽或自定义图标名参数(同 DatePicker / Cascader 口径)。
- **`AllowClearConfig` 的无障碍 / DOM 字段**: `label` / `tabIndex` / `clearIcon` 是 DOM a11y 概念, Go 侧不引入; 清除只保留开关(TP5)。
- **React / DOM 专属 API 与自定义渲染**: `classNames` / `styles` 语义 DOM、`cellRender(current, info{subType})`、`components`(自定义面板 / 输入框 / `nowButton` / `okButton`)、`getPopupContainer`、`id` / `name` / `aria*`、原生键盘 / 焦点事件对象、已废弃的 `addon` / `popupClassName` / `popupStyle`、dayjs / Moment.js 自定义日期库与 `locale` 对象(界面中文固定; 格式用 Go 布局)—— Go 侧不作等价物; 复杂单元格外观后续如确有需求再开绘制钩子。
- **双输入框范围形态 / 逐端留空**: 本库范围统一单触发区(与 DatePicker 的 5.3 / DTP7 同一决定); TimePicker 范围(TP18)也只用 `起点 - 终点` 单触发区, 不拆双框、不逐端留空。
- **`disabledTime` 的 `disabledMilliseconds`**: 本库时间精度到秒, 不做毫秒列与毫秒禁用。

### 7.4 shadcn 映射

```
┌────────────────────────────┐
│ 🕐 09:30                 × │ ← 触发区: outline 按钮(同 DatePicker); 有值且悬停/聚焦显清除钮
└────────────────────────────┘
   ┌────────┬────────┬────────┬────────┐
   │   08   │   29   │   00   │  下午  │ ← 列随 format: 时 / 分 / 秒 / 上午下午
   │   09 ✓ │   30 ✓ │   01   │  上午  │   每列 64 宽、8 项可见(28×8)、列间 8
   │   10   │   31   │   02   │        │   选中 bg-primary + primary-foreground; 悬停 bg-accent
   ├────────┴────────┴────────┴────────┤
   │ 此刻   清空                        │ ← 页脚(可选): 幽灵按钮, 放不下自动换行
   └────────────────────────────────────┘
```

| 部位 | 规格 |
|---|---|
| 触发区 | 同 DatePicker 普通形态 / outline Button: h-8(sm h-7)、rounded-lg、border-input、bg-background、px-2.5、左侧 Clock 图标 16、text-sm、未选占位符 muted(默认"选择时间"); 悬停 / 弹层打开 bg-accent + accent-foreground; invalid destructive 边框 + ring-3 ring-destructive/20(暗色 /40); disabled 50%; 键盘 focus-visible ring-3 ring-ring/50(TP9); 窄容器 NoWrap + 裁剪 |
| 清除钮 | 同 DatePicker / Input 清除钮: X 图标 16、24×24 幽灵钮、右侧 8; 有值且悬停 / 聚焦 / 弹层打开显示, 禁用不显示; 点击命中优先于开层 |
| 弹层 | 复用 `popoverPanel`: bg-popover、rounded-lg、ring-foreground/10、shadow-md、p-3 内边距; 默认下方左对齐间距 4, 放不下翻转并夹进工作区; 列数 / 页脚变化时 `resize` + 重定位, 不闪不跳 |
| 列 / 条目 | 沿用现有原生 ListBox + `DrawItem` 自绘: 每列 64 宽、8 项可见(28×8)、滚动单位为行步进(项高+1, 保证多列选中项同高, 见 DESIGN 第八节 72)、容器 p-1; 条目 h-7(28) rounded-md、text-sm; 选中 bg-primary + primary-foreground、悬停 bg-accent 150ms(`HoverItem`)、禁用 opacity-50 且不高亮; 秒列 / 上午下午列同规格 |
| 页脚 | 顶部 1px 分隔线; 项为幽灵按钮(h-6 / 24、px-2、rounded-md、悬停 accent), 一行放不下自动换行并通知弹层重算高度; "此刻" / "清空"(`WithTimePickerClearable`) / 自定义页脚项共用 |
| 图标 / 装饰 | 固定 lucide(clock / x); 分隔线、空白、列容器等纯装饰元素关焦点三件套(`EnableMouseThrough(true)` + `EnableFocus(false)` + `EnableDrawFocus(false)`, 见 DESIGN 210) |

### 7.5 建议 API

```go
// 已有(保持不变)
func NewTimePicker(x, y, cx, cy int32, hParent int, opts ...TimePickerOption) *TimePicker
WithTimePickerPlaceholder(s string)     // 默认 "选择时间"
WithTimePickerValue(hour, minute int)   // 初始值; 秒默认 0
WithTimePickerInvalid()
WithTimePickerClearable()               // 弹层底部"清空"按钮(保留)
Hour() / Minute() int
SetTime(hour, minute int) *TimePicker   // 程序化写入不回调; 秒保持不变(TP2 的 SetHMS)
SetEmpty() / Empty() / Clear() / Text() / FieldValue()
OnChange(func(hour, minute int)) / OnClear(func())
SetInvalid(v bool) / SetFieldState(invalid, disabled bool) / FieldDisabled() bool
Open() / Close() / IsOpen()

// 新增(批次 A, 已落地): 格式 / 步长 / 禁用时间 / 清除 / 尺寸 / 禁用 / 键盘(TP2–TP7, TP9)
WithTimePickerFormat(layouts ...string)       // Go 布局: 第一个显示、其余供可输入解析; 空 = "15:04"; 决定列
WithTimePickerHourStep(n int) / WithTimePickerMinuteStep(n int) / WithTimePickerSecondStep(n int)
WithTimePickerDisabledTime(fn func(hour, minute, second int) (hours, minutes, seconds []int)) // nil = 不禁用
WithTimePickerHideDisabledOptions(on ...bool) // 默认 false: 禁用项置灰可见; true: 从列中移除
WithTimePickerClear(on bool)                  // allowClear: 默认 true
WithTimePickerSize(SelectSize)                // default 32 / sm 28
WithTimePickerDisabled()
Second() int
SetHMS(hour, minute, second int) *TimePicker
SetDisabled(v bool) *TimePicker / Disabled() bool

// 新增(批次 B, 已落地): 12 小时制 / 开合定位 / 焦点 / 预览 / 页脚 / 默认打开值 / 滚动即改(TP10–TP16)
WithTimePicker12Hours()
WithTimePickerDefaultOpen()
WithTimePickerSide(s PopoverSide) / WithTimePickerAlign(a PopoverAlign)
WithTimePickerPreview(on bool)                     // previewValue: 默认 false(对齐 DatePicker)
WithTimePickerFooter(items ...CalendarFooterItem) // renderExtraFooter; 自动换行
WithTimePickerShowNow()                            // showNow: 页脚"此刻"幽灵钮
WithTimePickerOpenValue(hour, minute, second int)  // defaultOpenValue: 无值打开时列定位
WithTimePickerChangeOnScroll()                     // changeOnScroll: 滚动落稳即回调
WithTimePickerCloseButton(on ...bool)              // 可选页脚"关闭"项(默认 false): 选值已即时生效, 点击只关闭弹层, 不提交 / 不暂存值
OnOpenChange(fn func(open bool)) *TimePicker
OnFocus(fn func()) / OnBlur(fn func()) *TimePicker
Focus() / Blur() *TimePicker

// 新增(批次 C, 已落地)
WithTimePickerEditable()                      // 可输入形态: 原生 Edit + 时钟图标钮; inputReadOnly 由形态表达
WithTimePickerRange()                         // 范围时间: 单触发区"起点 - 终点"
WithTimePickerRangeValue(fromHour, fromMinute, toHour, toMinute int)
WithTimePickerRangeOrder(on bool)             // order: 默认 true 自动排序; false 不交换并夹取
WithTimePickerRangeDisabledTime(fn func(end int, hour, minute, second int) (hours, minutes, seconds []int)) // end: 0=起点 1=终点
Range() (fromHour, fromMinute, toHour, toMinute int)
RangeSeconds() (fromSecond, toSecond int)     // 格式含秒列时取起止秒
RangeMode() bool
SetRange(fromHour, fromMinute, toHour, toMinute int) *TimePicker // 程序化写入不回调; order 开启时自动交换
OnRangeChange(fn func(fromHour, fromMinute, toHour, toMinute int)) *TimePicker
OnCalendarChange(fn func(fromHour, fromMinute, toHour, toMinute int, end int)) *TimePicker
```

> 范围模式下 `Hour()` / `Minute()` / `Second()` 返回起点值, `SetTime` / `SetHMS` 把起止都设为该值; 无值打开时默认宽度: 普通 160 / 可输入 200 / 范围 220。

### 7.6 交互与键盘

- **值模型与提交**: 内部存 `hour 0–23 / minute 0–59 / second 0–59`(秒未显式设置恒 0); 触发区未设置时画 muted 占位符; 点列条目立即写值、重绘触发区并回调 `OnChange`, 弹层保持打开(继续改另一列); `SetTime` / `SetHMS` / `SetEmpty` 程序化写入不回调, `SetTime` 的夹取保持现状; `Text()` / `FieldValue()` 按 `format` 输出(默认 `HH:mm`), 未设置返回空串。
- **格式与列(TP2 / TP10)**: 列由 `format` 决定(时 / 分 / 秒 / 上午下午, 省略的列不出现); 默认 `"15:04"` 两列; `WithTimePicker12Hours()` 后小时列 `12, 01..11` + `上午 / 下午` 列, 内部仍存 0–23(12 上午 = 00、12 下午 = 12), `Text()` 默认 `下午 03:04` 口径; 列数变化时弹层宽度重算并重定位。
- **步长(TP3)**: 时 / 分 / 秒列只列步长倍数(`0, n, 2n…`); 选中项按值映射到索引定位; 值不在网格上时触发区仍显示原值、列里无选中项, 用户点选后落到网格; 步长与 12 小时制 / 秒列可叠加。
- **禁用时间(TP4)**: `disabledTime` 回调按当前已选时 / 分 / 秒返回三列禁用项; 禁用项默认置灰、不可选、不高亮(被 `disabledTime` 禁用的当前值也不画选中态)、键盘跳过; `hideDisabledOptions` 为 true 时直接从列中移除, 已选小时 / 分变化后重建下属列并恢复选中项定位; 当前值本身落进禁用集合时不强改值(只影响可选项); 空态(清空后)基准 `openValue` / 缺省 00:00 落进禁用集合时顺延到最近可选时 / 分 / 秒, 选其他列也以顺延后的基准为准(不会把禁用的 0 点带进结果)。
- **清除(TP5)**: 有值且悬停 / 聚焦 / 弹层打开时触发区显示 ×; 点击 × 清空不打开弹层、焦点留触发区, `Empty()` 变 true、`Text()` 空串, 回调 `OnClear` 一次(不触发 `OnChange`, hour/minute 回调无法表达空值); 程序化 `Clear()` 只回调 `OnClear`、`SetEmpty()` 静默; 禁用不显示 ×; `WithTimePickerClearable` 的页脚"清空"点了 `Clear()` 并关闭弹层。
- **开合(TP11)**: 点触发区 / `Enter` / `Space` / `↓` 打开, `Open()` 程序化打开不画键盘焦点环; 打开时各列滚到当前值居中(无值滚到 `WithTimePickerOpenValue`, 默认 00:00); 点外部 / `Esc` / `Close()` / 关闭动作(双击同一项 / `Enter` / 页脚「关闭」)关闭, 关闭时焦点在弹层内则归还触发区; `OnOpenChange` 只在状态真变化时回调一次(ESC / 失焦 / 主动关都走); `defaultOpen` 只初始展开一次; `side` / `align` 放不下翻转并夹进工作区。
- **键盘与焦点(TP9 / TP12)**: 触发区是 Tab 站点, `Enter` / `Space` / `↓` 开层并画 focus-visible 环, `Esc` 关层归还焦点, `Tab` 离开关层; 弹层打开后焦点交给第一列, `↑↓` 换项(跳过禁用)、`←→` / `Tab` 在列间移动、`Enter` 关闭并归还焦点、最后一列 `Tab` 或 `Esc` 关闭并归还焦点; `OnFocus` / `OnBlur` 只在焦点进入 / 离开各触发一次(禁用不触发), `Focus()` / `Blur()` 移动 / 归还焦点。
- **悬停预览(TP13)**: `WithTimePickerPreview(true)` 时悬停某列条目, 触发区淡色临时显示候选时间(其余列取当前值); 移出列 / 关闭弹层恢复; 不写值、不回调、不写可输入形态 Edit; 禁用条目悬停不预览。
- **页脚 / 此刻(TP14)**: `WithTimePickerFooter` 文本 / 按钮项与"此刻" / "清空"共用页脚, 放不下自动换行并通知弹层重算高度; "此刻"把时 / 分 / 秒换成当前系统时间并回调 `OnChange`(弹层保持打开, 与点选列条目一致); 按钮禁用项不可点。
- **滚动即改变(TP16)**: 开启后列滚动落稳时取该列首项(视口顶部第一行)写值并回调 `OnChange`, 弹层保持打开; 选中项对齐列首行, 列尾 6 行空占位 + 底内边距 15 让首 / 尾项都能滚到首行(不被滚动上限钳掉); 滚轮步进可选 `WithTimePickerWheelOneRow()`(默认关: xcgui 原生滚轮 3 倍滚动单位 = 3 行; 开启后组件拦截, 按增量每 120 走一行); 程序化 `scrollTo`(打开定位 / `SetTime` / 重建列)不触发; 与点到某条目的冲突时以最后落稳状态为准、同一次滚动只回调一次。
- **关闭动作(TP19)**: 选值仍即时生效; 500ms 内再次点到同一列的同一项(双击)关闭弹层(切换项 / 列不算双击、跨关闭重开不继承计时); `Enter` 关闭并归还焦点; `WithTimePickerCloseButton()` 在页脚末位追加「关闭」项(默认不显示, 与此刻 / 清空同样式), 选值点选时已生效, 点击只关闭弹层、不改值不额外回调, 页脚自动换行与弹层高度照常重算。
- **可输入形态(TP17)**: 触发区变成 InputGroup(默认宽 200): 文字区是原生 Edit(左 12 / 上 7 / 右 4 / 下 5 内边距, sm 收窄), 右侧幽灵时钟图标钮开弹层、清除钮在其左侧; 按 `format` 多布局解析(第一个用于显示, 其余也参与; 输入可写 AM/PM 或 上午 / 下午, 全角冒号按半角处理, 12 小时制零填充小时 `03` 也接受一位输入), 构成合法时间即回写并回调 `OnChange`(不回写输入框以免打断输入; 不完整的单个数字如 `1` 不回写, 等 Enter / 失焦再收尾), Enter / 失焦收尾: 空文字走 `SetEmpty` + `OnClear`, 解析失败恢复当前值; 点击文字区归 Edit, 只有右侧图标钮与清除钮归触发区; 范围模式退回普通触发区; `inputReadOnly` 不另开选项(普通触发区就是只读形态)。
- **范围模式(TP18)**: 单触发区分段绘制 `起点 - 终点`(空态显示 `开始时间` / `结束时间` 淡色占位词, `Text()` / `FieldValue()` 返回空串, 默认宽 220); 弹层左右两组列(起点 时 / 分 [/ 秒 / 上午下午] ｜ 终点 同构, 中间 1px 竖分隔线, 两组间距 24), 点选 / 键盘 / 滚动即时更新对应端; 空态首次改动先以打开基准(`WithTimePickerOpenValue` 或 00:00:00, 逐端顺延禁用项)铺满两端再应用; `order` 默认 true(结束早于起点自动交换), false 不交换并把改动的端夹到另一端; 分端禁用 `WithTimePickerRangeDisabledTime(end, h, m, s)`(未设时回落到通用 `disabledTime`); 值变化回调 `OnRangeChange` 与 `OnCalendarChange`(带本次改动端别 0 起点 / 1 终点), 同值不重复回调; 整范围清除走 `OnClear`(+ `OnRangeChange(零值)`); 页脚「此刻」把起止都设为当前时间且只回调 `OnRangeChange`; `SetRange` 按 order 归一(程序化不触发 `OnCalendarChange`); 悬停预览按对应端候选值 + 同一 order 规则显示候选区间。

### 7.7 落地批次

1. **批次 A(P1 核心补齐)** — 已落地: TP2 格式与列(秒列 + 列显隐)、TP3 步长、TP4 禁用时间 / `hideDisabledOptions`、TP5 触发区清除钮(`allowClear` 默认开 + `OnClear`)、TP6 尺寸档、TP7 整控件禁用、TP9 触发区键盘开层 + 弹层列间导航 + focus-visible 环。
2. **批次 B(P2 面板增强)** — 已落地: TP10 12 小时制、TP11 开合回调与定位、TP12 焦点方法与回调、TP13 悬停预览、TP14 页脚 / 此刻、TP15 默认打开值、TP16 滚动即改变、TP19 关闭动作(双击 / Enter / 可选页脚「关闭」)。
3. **批次 C(P2 结构扩展)** — 已落地: TP17 可输入形态、TP18 范围选择。
4. 其余按 7.3 不搬。每批落地后: 更新本表状态 → `已落地`, 完成记录进 [CHANGELOG.md](CHANGELOG.md); 不写日期。

### 7.8 实现前探针验证

- 多列与列数变化: 秒列 / 上午下午列加入后弹层宽度增加; `ensurePopup` 现为一次性尺寸, 需改成按列数与页脚重算并 `resize` + `Relocate` 重定位 —— 验证切换格式 / 12 小时制 / 页脚显隐时不闪、不跳位、旧边框与条目无残影; 两列 / 三列 / 四列的选中项同高与滚动落点(行步进 = 项高 + 1, 见 DESIGN 第八节 72)。
- 步长 / 动态列: 列项重建(变长 / 变短)后的滚动条、居中定位与值→索引映射; 值不在网格上时无选中项的表现; `hideDisabledOptions` 下选小时重建分钟列后选中项不丢、定位正确; 12 小时制 0 / 12 / 13 / 23 点的下午 / 上午映射与 12 上午 = 00 / 12 下午 = 12 边界。
- 禁用项: 核实原生 ListBox 是否有项级禁用; 没有则在 `ListBox_Select` 事件里拒绝并把原生当前项回退(组件选中态由 `DrawItem` 按自身值画, 注意两者偏差), 禁用项置灰不高亮、键盘上下跳过。
- 清除钮: 触发区 × 的显隐条件(悬停 / 键盘焦点 / 弹层打开 / 禁用)与命中优先于开层; 点击清空后焦点留触发区、弹层不弹; 与页脚"清空"按钮、`WithTimePickerClearable` 并存不冲突; `TimePickerCell`(DataTable)复用不受影响。
- 键盘 / 焦点: 触发区 `AddEvent_KeyDown`(`VK_Enter / VK_Space / VK_Down` 开层、`Esc` 关层)与 DatePicker 同款接线; 弹层窗口打开后聚焦第一列 ListBox 不能触发弹层窗口 `KillFocus` 自关(参考 DatePicker 打开后聚焦内嵌月历); ListBox 原生方向键与弹层窗口 `OnKeyDown` 的分工(Tab / 左右键切列、Enter 选中、Esc 关层、焦点归还触发区), 避免列表吞键或焦点掉出弹层导致关闭。
- 页脚 / 此刻 / 预览: 页脚幽灵按钮自动换行撑高后弹层 `resize` + 重定位, 列表高度固定 8 项不随页脚变、不越工作区; 悬停条目驱动触发区淡色预览时不抖、移出 / 关闭恢复、不写值不回调; 悬停靠 ListBox 条目 `NState` / MouseMove 取, 禁用项不预览。
- 滚动即改变: ListBox 滚动事件与程序化 `ScrollPosYV` 的区分(打开定位 / `SetTime` / 重建列不能触发 `OnChange`); 用户滚轮停止后取首项的判定与去抖; 首 / 尾项也能滚到首行(尾部占位行 + 底内边距对齐上限); 两列同时滚动时回调合并。
- 可输入形态: 原生 Edit 叠在自绘触发区上(同 DatePicker `createEdit`), 右侧图标钮与清除钮命中互不重叠; 解析往返(含 12 小时制 上午 / 下午 与全角冒号)、中文输入、失焦恢复当前值; `syncEditRect` 跟随元素尺寸事件, 布局拉伸后 Edit 宽度正确。
- 范围: 四列 / 六列并排的弹层宽度(2 列 320 / 3 列 392)与工作区夹取、近底部自动向上翻转; 两组列点选即时更新对应端、`order` 自动交换不跳; 分端 `disabledTime` 只影响对应端; 分段绘制、空态占位词与整范围清除回调口径。
- 150% DPI / 暗色主题 / 切主题: sm 28 高触发区、图标 / 清除钮 / 条目对齐; 弹层开着切主题自建弹层窗要自己订阅重绘(见 DESIGN 8.58); 纯装饰元素关焦点三件套(见 DESIGN 210)。
- 逻辑单测: 格式→列集合推导、步长→索引映射、12 小时↔24 小时换算、`disabledTime` 合并、范围 `order` 交换与夹取、`Text()` / `FieldValue()` 格式化。
- 分发: `WithTimePickerSize` 需要 `SelectSize`(`select_model.go`)进入 `time-picker` 闭包(参考 `date-picker` 闭包); `WithTimePickerFooter` 若复用 `CalendarFooterItem`(定义在 `calendar.go`)需把 `calendar.go` 加入 `time-picker` 闭包或把类型抽到公共文件并同步各闭包; 逐组件 `add time-picker` 后 `go build ./ui` 通过, `add --all` 通过; demo 表单4 时间框卡片补示例(秒 / 步长 / 禁用 / 清除 / sm / 亮暗)。

**实测(批次 A+B)**: 已在 demo 表单4 两张新卡片上真实点击 / 键盘操作验证 —— 3 列(`15:04:05` + 分步长 15 + 秒步长 20)选择即时回写且弹层保持打开; 12 小时制小时列 `12, 01..11` + `上午 / 下午` 列, 切上午 / 下午 `Hour()` 在 15 / 3 间正确映射, 文本 `下午 03:04`; 触发区 × 清空不弹层、焦点留触发区、只回调 `OnClear`; 禁用小时置灰不可点 (09:15 → 点 05 无效), 键盘 ↑↓ 只走可选值 (连按 3 次 ↓ 09→12); `hideDisabledOptions` 小时只留 08..18、分钟只留 00 / 15 / 30; 悬停预览悬停分钟 26 触发区淡色显示 `09:26` 而当前值仍 `09:30`; `changeOnScroll` 滚轮把分钟滚到 35 后触发区变 `09:35` 且程序化定位不误触发; 页脚「重置 / 此刻 / 清空」在 160 宽弹层自动换行撑高, 点「此刻」两列滚到当前系统时间并回调、点「重置」回 09:30; `WithTimePickerOpenValue(8,0,0)` 空态打开定位 / 高亮 08:00 且占位符不变, `Side(top)` 向上展开; 键盘 Tab 焦点环 / Enter 开层 / Esc 关闭归还焦点; sm 28 高与整控件禁用 (18:45 点击不开层); 暗色主题下弹层、选中反色、页脚与禁用态正常。实测发现并修正两处问题: 页脚命中用触发区宽度算布局 (绘制用弹层宽度) 导致点「此刻」无效, 改用页脚元素宽度; 滚动位置取 `GetViewPosV()` 而非 `ScrollView_Scroll_V` 的 pos 参数 (后者会算出错误项), 并记录程序化落点屏蔽打开定位 / `SetTime` / 重建列的滚动。`components/timepicker_test.go` 覆盖格式→列、步长、12 小时换算、禁用映射、首项索引、应用选项与回调去重; `go test ./...` / `go vet ./...` / `GOARCH=386 go build ./...` 全绿; `registry.json` 的 `time-picker` 闭包补 `select_model.go` / `calendar.go`、去掉不再需要的 `button` 依赖, 临时项目 `add time-picker` 与 `add --all` 均 `go build ./ui` 通过。关闭交互实测: `WithTimePickerCloseButton()` 实例页脚显示「关闭」, 点击关闭并回调 `OnOpenChange(false)`; 双击小时 10 更新为 10:30 并关闭; Enter 关闭; 普通实例默认无「关闭」页脚, 弹层高度不变。禁用空态实测: 禁用 00-07 / 19-23 点 + 分钟 30 / 45 的实例点 × 清空后重开弹层, 小时高亮 08、禁用行置灰无高亮, 点分钟得到 08:04 而非 00:xx。

**实测(批次 C)**: 在 demo「时间框」页两张新卡片上真实操作验证 —— 可输入形态键入 `10:45` 后标签即时更新为 `输入值: 10:45`, 聚焦时清除钮出现在时钟图标左侧; 在默认布局实例键入不合法文字 `上午 09:15` 不回写, 失焦后文字恢复为 `10:45`; 12 小时制 + 多布局实例键入 `上午 09:15` 即时解析为 `Hour=9` 且 `Text()` 为 `上午 09:15`; 清空文字按 Enter 走 `SetEmpty` + `OnClear`, 触发区回到占位词 `09:30`、标签显示已清空; sm 28 高 + `15:04:05` 实例 Edit 与图标居中正常。范围模式: `09:00 - 18:00` 弹层左右两组列(`09 / 00 ｜ 18 / 00`)带 1px 竖分隔线, 点起点小时 10 得到 `10:00 - 18:00`(标签 `上次改动端: 0`), 点终点小时 19 得到 `10:00 - 19:00`(标签 `上次改动端: 1`); 空态 + 秒列 + `WithTimePickerOpenValue(9,30,0)` 实例触发区显示淡色 `开始时间 - 结束时间`, 打开时两组都高亮 `09 / 30 / 00` 且靠近窗口底部自动向上展开, 点终点分钟 31 得到 `09:30:00 - 09:31:00`(`秒 0 / 0`)且弹层保持打开。空态顺延、order 交换与夹取、分端禁用、同值去重、预览、整范围清除由 `components/timepicker_test.go` 覆盖(`TestTPParseTimeText` / `TestTPNormalizeRange` / `TestTPApplyRangeOption*` / `TestTPRangeDisabledByEnd` / `TestTPRangeValueText` / `TestTPClearRange` / `TestTPRangePreview`); `go test ./...` / `go vet ./...` / `GOARCH=386 go build ./...` 全绿; `registry.json` 的 `time-picker` 闭包未新增文件或依赖(改动全部在 `timepicker.go` 内)。

### 7.9 验收要点

- 既有能力不回归: 时 / 分两列选择、选择即生效且弹层保持打开、`SetEmpty` / `Empty` / `Clear` / `OnClear` / `WithTimePickerClearable`、invalid 红边红环、Field 必填与禁用级联、占位符、`Text()` / `FieldValue()`、点外部 / ESC 关闭、暗色主题、150% DPI。
- 格式与列: `format` 决定列集(秒列 / 列显隐)且 `Text()` / `FieldValue()` 一致; 默认仍为 `HH:mm` 两列; 12 小时制小时列与上午 / 下午列、0 / 12 边界、文本往返一致。
- 步长与禁用时间: 步长列只出倍数、值不在网格的表现; `disabledTime` 动态禁用置灰不可选 / 不高亮 / 键盘跳过; `hideDisabledOptions` 移除后重建列选中项正确。
- 触发区: 清除钮显隐 / 命中 / 回调次数; sm 28 高; 整控件禁用不可点、不可聚焦、不可开层且 50%; focus-visible 环; `Enter` / `Space` / `↓` 开层、`Esc` / 最后一列 `Tab` 关层并归还焦点; 弹层内方向键 / 列间切换 / Enter 关闭。
- 增强: `OnOpenChange` 只在状态变化时一次、`defaultOpen` 生效一次、`side` / `align` 翻转与工作区夹取; `OnFocus` / `OnBlur` 成对、`Focus()` / `Blur()` 真实移动焦点; 悬停预览改显示不改值不回调; 页脚项 / 此刻 / 自动换行与弹层高度重算; 默认打开值只影响未选值定位; 滚动即改变不因程序化滚动误触发; 关闭动作: 双击同一项 / Enter 关闭并归还焦点, 默认无「关闭」页脚, `WithTimePickerCloseButton()` 才显示「关闭」且只关层不提交。
- 可输入 / 范围: 解析往返(含 12 小时制 上午 / 下午 / 全角冒号)与失败恢复; 实时回写、Enter / 失焦收尾、空文字 `SetEmpty` + `OnClear`; 单触发区分段与空态占位、`order` 自动排序与不交换夹取、分端禁用、整范围清除与 `OnCalendarChange` 端别。
- 回归与分发: `TimePickerCell` 与 demo 表单4 不回归; `registry.json` 的 `time-picker` 闭包(新增 `select_model.go` / 可能的 `calendar.go`、`button` 依赖)逐组件单独安装 + `go build ./ui` 通过; demo 补示例卡; `go test ./...` / `go vet ./...` 全绿; 纯装饰元素无原生焦点框、弹层开着切主题重绘。

## 八、Pagination

### 8.1 结论

antd Pagination 的价值在**完整分页语义**: 受控 / 非受控页码、总页数折叠与省略号、上一页 / 下一页(含文字链接口径)、每页条数切换与 `pageSizeOptions`、快速跳转 `showQuickJumper`、`showTotal` 总数与当前区间、简洁形态、尺寸档、整控件禁用、单页隐藏、对齐方式, 以及改 `pageSize` 时的 `recommendPage` 位置保持。视觉全部换成 shadcn(`pagination.tsx` + Button 的 ghost / outline), 不搬 antd 蓝色选中底与 24 / 40 尺寸档。

本库有两个承担分页的形态: ① 独立 `pagination`(`components/pagination.go`, 单元素自绘: 完整 / 简洁 / 仅导航 / 仅图标、固定 7 槽折叠、上一页 / 下一页、键盘方向键逐条移动、focus-visible 环); ② `DataTable` 内置页脚(总行数 + 每页行数 Select + 第 x / y 页 + 首页 / 上一页 / 下一页 / 末页, 服务端分页走 `OnQueryChange`)。antd Table 的 `pagination` 是内嵌的 Pagination 实例; 本库表格页脚不走 `pagination` 组件, 两套形态按载体分工。结论: **不新增组件**, 缺口按 8.7 批次补在现有 `pagination` 与 `DataTable` 页脚上; `itemRender` / `classNames` 等 React 插槽与 DOM 属性归 8.3 不搬。

### 8.2 特性汲取表

| 编号 | 特性 | antd 语义 | 本库处理 | 优先级 | 状态 |
|---|---|---|---|---|---|
| PAG1 | 基础分页 / 受控页码与总数 | `total`(默认 0)、`current` / `defaultCurrent`(1)、`pageSize` / `defaultPageSize`(10)、`onChange(page, pageSize, info?)`; 页码越界夹取 | 已落地: `SetTotal` / `SetPageSize` / `SetPage` / `Page` / `PageCount` + `OnChange(func(page int))`; 页码 1 起、默认每页 10、总页数至少 1、越界夹紧; 受控由调用方在 `OnChange` 里 `SetPage`(程序化 `SetPage` 不回调); 不设 `defaultCurrent`(构造后 `SetPage` 即初始值); `OnChange` 只给页码, 每页条数变化在 `DataTable` 走 `OnQueryChange` | P0 | 已落地 |
| PAG2 | 页码折叠 / 省略号 / 上一页下一页 | 页数多时首末页 + 省略号折叠; 「上一步和下一步」示例可改文字链接; 到端点禁用 | 已落地: 超过 7 页固定 7 槽三段折叠(首段 / 中段 / 末段), 槽位恒定防整行宽度跳位; 省略号为 MoreHorizontal 图标不可点不可聚焦; 上一页 / 下一页 = chevron + 文案(`WithPrevText` / `WithNextText`, 文字链接口径已覆盖), 到边界 50% 透明不可点; 四种形态: 完整 / 简洁(`WithPaginationSimple`) / 仅导航(`WithPaginationNavOnly`) / 仅图标(`WithPaginationHideText`) | P0 | 已落地 |
| PAG3 | 每页条数切换 | `showSizeChanger`(boolean 或 SelectProps)、`pageSizeOptions` 默认 `10/20/50/100`、`total > totalBoundaryShowSizeChanger(50)` 时默认开、`onShowSizeChange(current, size)` | 部分落地: 由 `DataTable` 页脚承担 —— 「每页」标签 + 原生 Select(默认 `10/20/30/40/50`, `WithDataTablePageSizes` 可配), 页脚始终显示(不对齐 antd 的 total>50 阈值); 改每页条数回第一页(`recommendPage` 见 PAG4); 独立 `Pagination` 不含切换器, 需要时用 `WithPaginationNavOnly` + 外部 `Select` 组合; `onShowSizeChange` 不另设, DataTable 统一走 `OnQueryChange` | P1 | 部分落地 |
| PAG4 | 改每页条数保留位置 | 6.7 起 `onChange(page, pageSize, info.recommendPage)`: `pageSize` 变化时给出保留当前数据位置的推荐页码 | 已落地: `DataTable` 页脚 `WithDataTableKeepPageOnResize(on ...bool)`(默认关; 不传参开启 / 传 false 关闭): 改每页行数时按旧页首行序号换算新页码 `(page*oldSize)/newSize` 并夹取(`dataKeepPage`), `OnPageChange` / `OnQueryChange` 给出换算后的页码; 未开启时保持回第一页; 排序 / 筛选仍回首页, 独立 `Pagination` 无该概念 | P2 | 已落地 |
| PAG5 | 快速跳转 | `showQuickJumper`(boolean 或 `{goButton}`): 「跳至 [ ] 页」输入框, 回车或 goButton 跳转(越界夹取) | 已落地: `DataTable` 页脚 `WithDataTableQuickJumper(on ...bool)`(默认关)加「跳至 [ ] 页」输入框(复用 `Input` 前缀 / 后缀弱化文字 + 聚焦全选, 不增 Tab 站点); 回车 **或失焦** 提交, 越界夹取到 `[1, PageCount]`, 非数字 / 空串回填当前页, 合法跳页后同步回填新页码; 非法 / 原页不触发 `OnPageChange` / `OnQueryChange`; 独立 `Pagination` 仍保持纯链接块(不内嵌 Edit, 形态待评估) | P1 | 已落地 |
| PAG6 | 显示总数与区间 | `showTotal(total, range)` 自定义文本; 常见「Total 85 items」与「1-20 of 85 items」(`range` 为当前起止序号) | 已落地: `DataTable` 页脚 `WithDataTableTotalFormatter(func(total, from, to int) string)`: 回调拿当前数据集总数(本地筛选后 / 远程 `remoteTotal` / 虚拟单页全量)与当前页起止序号(1 起, 空数据 0/0, 末页夹到 total), 返回空串清空文本; 未设置时保持「共 N 行」/「筛选出 x / y 行」; 勾选统计仍优先显示; 独立 `Pagination` 不画总数, 由外部 `Label` 组合 | P1 | 已落地 |
| PAG7 | 简洁形态 | `simple` 显示「当前页/总页数」+ 前后箭头, 中段页码区是输入框(可键入跳页); `{readOnly: true}` 关闭输入 | 已落地(shadcn 口径): `WithPaginationSimple` 只显示页码、不显示上一页 / 下一页, 对齐 shadcn 文档的 Simple 示例; 与 antd `simple` 的「1/5 + 输入框」形态不同 —— 可输入跳页归 PAG5, `readOnly` 不另做 | P1 | 已落地 |
| PAG8 | 整控件禁用 | `disabled`: 整块分页失效置灰, 页码 / 箭头 / 跳转 / 大小切换均不可操作 | 已落地: `WithPaginationDisabled()` / `SetDisabled(bool)` / `Disabled()`: 整条按 `disabled:opacity-50` 把前景 / 边框 / 省略号颜色与宿主底色 `Card` 对半预混, 无悬停 / 按压位移 / 焦点环, 不可点 / 不可键盘 / 退出 Tab(`Enable` + `EnableFocus` + `EnableSwitchFocus` 关闭, 指针 not-allowed); 程序化 `SetTotal` / `SetPageSize` / `SetPage` 仍生效, 解除后恢复 | P1 | 已落地 |
| PAG9 | 隐藏单页 | `hideOnSinglePage`: 只有一页时隐藏分页器(默认 false) | 已落地: `WithPaginationHideOnSinglePage()` / `SetHideOnSinglePage(bool)`: 页数 ≤ 1 时不绘制条目、不响应命中 / 键盘且退出 Tab, 元素高与布局项高度声明一起收为 0(父级流式布局随之收缩); 恢复时原样写回并逐级重排祖先, 不用 `Show(false)`(避免布局项声明被重置为 Disable, 见 DESIGN 第八节 197); 页数回到 ≥ 2 自动展开 | P1 | 已落地 |
| PAG10 | 尺寸档 | `size`: `large` 40 / `medium` 32 / `small` 24 三档 | 已落地: `WithPaginationSize(SelectSize)`: 只取 default 32 / sm 28 两档(不做 24 / 40); sm 链接方形 28、文字 13、图标间距 4、上一页 / 下一页内边距收窄(5 / 8)、圆角按按钮 sm 同口径 `min(--radius-md, 12)`; `cy <= 0` 按尺寸档默认高; 隐藏文字仍是同尺寸方形 | P2 | 已落地 |
| PAG11 | 对齐方式 | `align: start \| center \| end`(5.19): 分页条在容器内左 / 中 / 右 | 已落地: `WithPaginationAlign(PaginationAlign)`(`PaginationAlignCenter` 默认 / `PaginationAlignStart` / `PaginationAlignEnd`): 只改链接条内容起点(`pagContentX`), 窄容器放不下仍夹到左缘; 不涉及 `DataTable` 页脚 | P2 | 已落地 |
| PAG12 | 收起部分页码 | `showLessItems`: 减少显示的页码槽位(如 5 页码减到 3 个), 适合窄容器 | 已落地: `WithPaginationCompact()`: 页数 > 5 时折叠从 7 槽缩到恒定 5 槽(靠前 `[1][2][3][…][n]` / 靠后 `[1][…][n-2][n-1][n]` / 中段 `[1][…][p][…][n]`, 页数 ≤ 5 全列); 槽位数恒定防宽度跳, 键盘 / 命中 / 焦点环沿用同一套条目序列 | P2 | 已落地 |

### 8.3 不搬

- **antd 视觉与 token**: `#1677ff` 激活字色 / 蓝色悬停、`itemActiveBg`、`itemSize` 32 / `itemSizeSM` 24 / `itemSizeLG` 40、`borderRadius` 6 / 8、大小切换器与简化形态的样式 —— 全部换成 shadcn 令牌与现有 `pagination.tsx` 几何(链接 32 方形、rounded-lg、ghost / outline、gap-2、省略号 MoreHorizontal; `sm` 若做只走 28 档)。
- **`itemRender(page, type, originalElement)` 与自定义条目渲染**: `Pagination` 为单元素自绘, 无逐条目元素 / ReactNode 渲染钩子; 桌面无 SEO `<a href>` / Router Link 需求(翻页走 `OnChange`), 自定义前后页文案已由 `WithPrevText` / `WithNextText` 覆盖。
- **`components` 插槽(6.6 替换 sizeChanger)与 `SelectProps` 透传**: React 组件级替换概念; 本库用独立 `Select` 或 `DataTable` 页脚内置选择器。
- **`classNames` / `styles` 语义化结构(6.0)**: DOM 概念, 不做组件级样式钩子。
- **`showTitle` 原生 tooltip 页码提示**: 浏览器 `title` 属性; 桌面需要提示可另配 `Tooltip`, 不在分页内建。
- **`responsive` 屏幕断点自动尺寸**: 尺寸档本身暂缓(PAG10), 桌面热区保持固定 32, 不按窗口宽度自动切档; 窄容器由流式布局与 `WithPaginationHideText` 处理。
- **`simple` 的「1/5 + 输入框」形态与 `{readOnly}`**: 本库简洁形态对齐 shadcn(只有页码), 可输入跳页归 PAG5, 不再叠第二套简单形态。
- **尺寸档 `large` 40 / `small` 24**: 本库输入类组件口径只取 default 32 / sm 28, 不搬 24 / 40。
- **`totalBoundaryShowSizeChanger` 自动阈值**: `DataTable` 页脚始终显示每页选择器(页脚本来就有), 不按 `total` 阈值隐藏。
- **DOM / 无障碍 / 路由属性**: `href` / Next.js `<Link>`、`aria-current` / `aria-label`、`onChange` 第三参 `info` 对象、`onShowSizeChange` 独立回调(`DataTable` 统一 `OnQueryChange`)、RTL 镜像 —— 桌面无对应物。

### 8.4 shadcn 映射

```
[上一页] [1] [2] … [n] [下一页]                   ← 独立 Pagination: 单元素自绘, 内容居中
   └─ 当前页 outline; 其余 ghost; 省略号 MoreHorizontal; gap-2
[共 120 行]  每页 [10 ▾]  第 3 / 12 页  [⏮][◀][▶][⏭]  跳至 [ 3 ] 页   ← DataTable 页脚(总行数 / 每页 / 翻页 / 跳转)
```

| 部位 | 规格 |
|---|---|
| 链接条(现有) | 沿用 `pagination.tsx` + Button: 页码 / 省略号 32×32(`size-8`)、rounded-lg、条目间距 2(`gap-0.5`); 当前页 outline(`bg-background` + `border-border`, 悬停 `bg-muted`)、其余 ghost(悬停 `bg-muted`); 上一页 / 下一页 = 图标 16 + 文案, 靠图标侧 6 / 靠文字侧 10、图标与文字间距 6; 内容水平居中, 窄容器左对齐兜底; `focus-visible` 环画在条目上(ring-3 ring-ring/50), 按下位移 1px |
| 整体禁用(PAG8, 已落地) | 整条按 50% 预混(与 Button / Checkbox / Slider 禁用口径一致, 前景 / 边框 / 省略号颜色与宿主底色 `Card` 对半混); 不响应悬停 / 点击 / 键盘, 不画焦点环; 退出 Tab |
| 单页隐藏(PAG9, 已落地) | 不绘制条目、命中与键盘全部失效、退出 Tab; 元素高与布局项高度一起收为 0(父级流式布局收缩), 恢复时写回原声明; 不用 `Show(false)` |
| 快速跳转(PAG5, 已落地) | `DataTable` 页脚 `Input`(h-28 sm 档宽 104, `Input` 自带前缀「跳至」/ 后缀「页」弱化文字, 聚焦全选): 回车提交并夹取到 `[1, PageCount]`, 非数字 / 空串回填当前页; 与其他页脚控件同高 32 基线 |
| 总数区间(PAG6, 已落地) | `DataTable` 页脚左侧 `totalLabel` 沿用 muted text-sm; 默认「共 n 行」/「筛选出 x / y 行」; `WithDataTableTotalFormatter` 可改成「第 a-b 条 / 共 n 条」等自定义格式(空串清空); 独立形态由外部 `Label` 组合 |
| 对齐(PAG11, 已落地) | `WithPaginationAlign(PaginationAlignStart/Center/End)` 只改链接条内容起点, 窄容器夹到左缘; 不涉及 DataTable 页脚(页脚是左右两端布局) |
| 尺寸档(PAG10, 已落地) | `WithPaginationSize(SelectSize)`: default 32 / sm 28 两档(不做 24 / 40); sm 文字 13、图标-文字间距 4、上一页 / 下一页内边距 5 / 8、圆角 `min(--radius-md, 12)`; 文字与图标居中、隐藏文字仍是同尺寸方形 |
| 紧凑槽位(PAG12, 已落地) | `WithPaginationCompact()`: 页数 > 5 时 7 槽折叠 → 5 槽(靠前 / 靠后带相邻页, 中段首末 + 当前页), 槽位数恒定; 省略号仍不可点 / 不可聚焦 |
| 装饰 / 焦点 | 省略号、提示文字与空白不建可聚焦元素; 若新增独立文字 / 分隔元素必须 `EnableMouseThrough(true)` + `EnableFocus(false)` + `EnableDrawFocus(false)`(见 DESIGN 210) |

### 8.5 建议 API

```go
// 已有(保持不变)
func NewPagination(x, y, cx, cy int32, hParent int, opts ...PaginationOption) *Pagination
WithPrevText(s string) / WithNextText(s string)
WithPaginationSimple() / WithPaginationNavOnly() / WithPaginationHideText()
SetTotal(total int) *Pagination
SetPageSize(size int) *Pagination
SetPage(page int) *Pagination   // 程序化写入不触发 OnChange
Page() int / PageCount() int
OnChange(fn func(page int)) *Pagination

// 批次 A 已落地(2026-12-25): 整体禁用 / 单页隐藏(PAG8 / PAG9)
WithPaginationDisabled() PaginationOption
func (g *Pagination) SetDisabled(v bool) *Pagination
func (g *Pagination) Disabled() bool
WithPaginationHideOnSinglePage() PaginationOption
func (g *Pagination) SetHideOnSinglePage(v bool) *Pagination

// 批次 B 已落地(2026-12-27): 尺寸档 / 对齐 / 紧凑槽位(PAG10 / PAG11 / PAG12)
type PaginationAlign int // PaginationAlignCenter(默认) / PaginationAlignStart / PaginationAlignEnd
WithPaginationAlign(a PaginationAlign) PaginationOption
WithPaginationSize(s SelectSize) PaginationOption // 仅 default 32 / sm 28
WithPaginationCompact() PaginationOption          // 紧凑槽位(5 槽恒定)

// DataTable 页脚扩展: PAG5 / PAG6 已落地(批次 A), PAG4 已落地(批次 B)
WithDataTableQuickJumper(on ...bool) DataTableOption                            // 已落地: 页脚「跳至 [ ] 页」, 默认关
WithDataTableTotalFormatter(fn func(total, from, to int) string) DataTableOption // 已落地: 总数 / 区间文本
WithDataTableKeepPageOnResize(on ...bool) DataTableOption                        // 已落地: 改每页行数保留位置(默认关, 保持现有回首页)
```

### 8.6 交互与键盘

- **值模型(现有)**: 页码 1 起; `SetTotal` / `SetPageSize` / `SetPage` 都会夹到 `[1, PageCount]`(`PageCount` 至少 1, `total=0` 仍是一页); 程序化修改不触发 `OnChange`, 只有鼠标点击(按下与抬起落在同一可点条目)触发; 到首 / 末页时上一页 / 下一页禁用且不可命中。
- **折叠(现有)**: ≤7 页全部列出; 超过 7 页固定 7 槽三段(首段 / 中段 / 末段); 省略号不可点也不可聚焦。
- **鼠标与焦点(现有)**: 悬停走 `HoverItem`(150ms + 缓动, 下标为键); 当前页 outline、其余 ghost; 按下位移 1px; 键盘焦点 `focus-visible` 环画在当前条目上(鼠标点击不画); 点击后焦点落在被点条目。
- **键盘(现有)**: 整块是单个 Tab 站点(与 antd 每个链接一个 Tab 站点的浏览器口径不同, 省 Tab 次数); 进入后 ← / → / ↑ / ↓ 在可点条目间移动(跳过省略号与边界禁用项)、Home / End 到首末、Enter / Space 激活, 到端点不循环; 键盘处理挂窗口级 `KeyDown`(元素开 `EnableSwitchFocus` 后框架会先吃掉方向键, 故不能在元素回调里拦, 见源码注释)。
- **DataTable 页脚(现有)**: 左侧总行数(筛选中「筛选出 x / y 行」, 勾选时显示已选统计); 右侧「每页」Select + 「第 x / y 页」+ 首页 / 上一页 / 下一页 / 末页(到端点禁用); 排序 / 筛选 / 改每页行数回第一页; 服务端分页下翻页 / 改行数 / 排序 / 筛选统一回调 `OnQueryChange(DataTableQuery{Page(0 起), PageSize, Filter, Sorts})`。
- **批次 A 新增(已落地)**: `disabled` 整条 50% 预混且不可点 / 不可键盘 / 退出 Tab / 无焦点环, 程序化 `SetTotal` / `SetPageSize` / `SetPage` 仍生效(PAG8); `hideOnSinglePage` 在页数 ≤ 1 时整块无条目无命中、元素高与布局项高度收为 0, 页数回到 ≥ 2 恢复原高并重排祖先(PAG9); `DataTable` 页脚快速跳转聚焦全选当前页码, 回车或失焦提交并夹取到 `[1, PageCount]`, 非数字 / 空串回填当前页, 合法跳页 / 非法输入都同步回填当前页码, 原页不重复触发回调(PAG5); 总数格式化回调拿数据集总数与当前页起止序号(空数据 0/0, 末页 to 夹到 total), 返回空串清空, 勾选统计仍优先(PAG6); 独立 `Pagination` 翻页(鼠标点击 / 键盘激活)在 `OnChange` 回调之后对元件立即重绘(不整窗重绘), 连点下一页即时响应。
- **批次 B 新增(已落地)**: 尺寸档 default 32 / sm 28(`WithPaginationSize`): sm 链接方形 28、文字 13、图标间距 4、上一页 / 下一页内边距同步收窄(5 / 8), 上一页 / 下一页宽度按新字体重新量, 焦点环 / 按下位移 / 禁用预混几何随之(PAG10); 对齐 `WithPaginationAlign`: start / center / end 只改内容起点, 窄容器夹到左缘(PAG11); 紧凑槽位 `WithPaginationCompact`: 页数 > 5 时恒定 5 槽(靠前 / 靠后带相邻页, 中段首末 + 当前页), 键盘移动 / Home/End / 焦点环沿用同一序列(PAG12); `DataTable` 开启 `WithDataTableKeepPageOnResize` 后改每页行数按旧页首行换算新页码并夹取(`OnPageChange` / `OnQueryChange` 给出换算后的页码), 排序 / 筛选仍回首页(PAG4)。

### 8.7 落地批次

1. **批次 A(P1 交互补齐)** — 已落地: PAG8 整体禁用(`WithPaginationDisabled` / `SetDisabled` / `Disabled`)、PAG9 单页隐藏(`WithPaginationHideOnSinglePage` / `SetHideOnSinglePage`)、PAG6 总数区间与自定义格式化(`WithDataTableTotalFormatter`)、PAG5 快速跳转(`WithDataTableQuickJumper`, `DataTable` 页脚「跳至」输入; 独立 `Pagination` 形态待评估)。
2. **批次 B(P2 形态与扩展)** — 已落地: PAG10 尺寸档(`WithPaginationSize`, default 32 / sm 28)、PAG11 对齐(`WithPaginationAlign`)、PAG12 紧凑页码槽位(`WithPaginationCompact`, 恒定 5 槽)、PAG4 改每页条数保留位置(`DataTable` 的 `WithDataTableKeepPageOnResize`)。
3. 其余按 8.3 不搬。每批落地后: 更新本表状态 → `已落地`, 完成记录进 [CHANGELOG.md](CHANGELOG.md); 不写日期。

### 8.8 实现前探针验证

- 整体禁用(PAG8): 透明元素重绘不擦底(见 DESIGN 28) —— 禁用后旧悬停 / 焦点环像素不能残留; 禁用时不进 Tab(或进了不响应)与 `EnableFocus` / `AttachWindow` 登记口径; 解除禁用后悬停 / 焦点恢复; 程序化 `SetPage` 仍更新页码。
- 单页隐藏(PAG9): 隐藏时元素占位还是 0 高? 已改为元素高与布局项高度一起收为 0 并逐级重排祖先(不用 `Show(false)`, 规避 DESIGN 197); 隐藏后旧条目像素清干净; 键盘 / 命中全部失效; 页数从 1 变 2(或反向)时立即重绘与可操作。
- 快速跳转(PAG5): `DataTable` 页脚窄容器下「跳至 [ ] 页」是否被挤出 / 换行; 原生 Edit 与筛选框 / 每页 Select 的 Tab 顺序; 回车提交后的夹取与首页 / 末页按钮禁用状态同步; 空串 / 非数字 / 0 / 超页数输入的口径; 中文 IME 组合输入不误跳; 远程分页只触发一次 `OnQueryChange`。
- 总数区间(PAG6): 筛选后分母取筛选结果、区间按当前页 × 每页行数计算、末页 `to` 夹到 total; 0 行、远程分页(`remoteTotal`)与虚拟滚动页脚(无翻页)的文本; 自定义格式化返回空串时的占位。
- 改每页行数保位(PAG4): 旧 `(page, oldSize)` 到新页码的换算与夹取; 远程 query `Page` 同步; 与排序 / 筛选回首页互不干扰。
- 尺寸档 / 对齐(PAG10 / PAG11): sm 28 档文字 / 图标居中与上一页 / 下一页宽度重算; 对齐在窄容器仍夹取; 与 `DataTable` 页脚 32 高控件基线对齐; 150% DPI 下像素对照。
- 主题 / 暗色: 禁用预混、悬停、outline 当前页、focus-visible 环在亮 / 暗主题的令牌; 切主题重绘 (paint 实时取令牌, 不缓存颜色)。
- 分发: 改动在 `pagination.go` / `datatable.go` 内, 若新增 helper 同步 `registry.json` 的 `pagination` / `data-table` 闭包; 临时项目 `add pagination` / `add data-table` / `add --all` 后 `go build ./ui` 通过; `go test ./...` / `go vet ./...` 全绿。

**实测(批次 A)**: 单测已验证 —— `TestPaginationDisabledAndHidden` / `TestPaginationShouldHide`(禁用 / 隐藏后条目不可点、键盘寻址为空、单页条件)、`TestDataQuickJumpPage`(合法 / 前后空白 / 0 与负数夹到 1 / 超页数夹到末页 / 空格与小数非法)、`TestDataTablePageRange`(本地中页 / 末页不满 / 空数据 0-0 / 远程 remoteTotal / 虚拟单页全量)、`TestDataTableQuickJumpAndFormatterOptions`; 另修了两处实现细节: `hideOnSinglePage` 折叠走"记住元素高与布局项高度声明 → 收为 0 → 恢复写回 + 逐级重排祖先"而非 `Show(false)`(规避 DESIGN 197), `Pagination` 闭包补 `cursor.go`(controlCursor 指针); demo 导航2 页已补「整体禁用」「单页隐藏(条数 5↔50)」「数据表页脚：跳至 + 总数区间」示例; `go test ./...` / `go vet ./...` / `go build ./...` 全绿, 临时项目 `add pagination` / `add data-table` / `add --all` 后 `go build ./ui` 均通过。仍待验收: demo 实机点击(禁用不可点 / 单页隐藏折叠展开后卡片无空白与残影 / 页脚「跳至」回车跳页与越界夹取)、暗色主题、150% DPI 像素对照。

**实测(批次 B)**: 单测已验证 —— `TestPaginationCompactLinks`(20 页逐页恒定 5 槽 + 三种排布 + ≤5 页全列 + 非紧凑仍 7 槽)、`TestPaginationSizeAndAlign`(default 32 / sm 28、sm 字体 13 / 圆角 cap 12 / 内边距收窄、start / center / end 与窄容器夹取)、`TestDataKeepPage`(旧页首行换算与非法值)、`TestDataTableKeepPageOption`(默认关 / 无参开 / false 关); demo 导航2 页补「尺寸档 sm 28」「紧凑槽位」「对齐: 靠左 / 靠右」「数据表: 改每页行数保留位置」示例; `go test ./...` / `go vet ./...` / `go build ./...` 全绿, `registry.json` 的 `pagination` 闭包补 `select_model.go`(SelectSize), 临时项目 `add pagination` / `add data-table` / `add --all` 后 `go build ./ui` 均通过. 实机验收(demo 导航2, 150% DPI): 默认与 sm 的当前页方形实测 48 / 42 物理像素(= 32 / 28 逻辑像素), sm 行文字与间距同步收窄; 紧凑槽位显示 `1 … 10 … 20` 恒定 5 槽; 对齐靠左 / 靠右分别贴内容区左右缘且不被裁切; 「改每页行数保留位置」表从第 3 / 9 页(5 行, K-11..K-15)切到每页 10 行后停在第 2 / 5 页且首行仍为 K-11; 暗色主题下当前页 outline、悬停态与整体禁用 50% 预混正常。

### 8.9 验收要点

- 既有能力不回归: 四种形态、固定 7 槽折叠与等宽稳定、上一页 / 下一页内距与图标间距、边界禁用 50%、鼠标命中与按下位移、单 Tab 站点 + 方向键 / Home / End / Enter / Space、focus-visible 环、程序化 `SetPage` 不回调; `DataTable` 页脚总行数 / 每页 Select / 第 x/y 页 / 四向翻页按钮与服务端 `OnQueryChange`。
- PAG8: 整体禁用不可点 / 不可键盘 / 无悬停 / 无焦点环 / 50% 预混, 程序化 `SetTotal` / `SetPage` 仍生效, 解除后恢复。
- PAG9: 页数 ≤ 1 时整块无条目无命中, 元素高度收为 0 且父级流式布局随之收缩; 从 1 页变多页立即恢复原高与可操作。
- PAG5: 快速跳转输入合法页码回车跳到该页(越界夹取), 非法输入不崩; 远程分页触发一次 `OnQueryChange`; 页脚窄容器不溢出。
- PAG6: 总数 / 区间随筛选、页码、每页行数更新, 末页与 0 行口径正确, 自定义格式化可用。
- PAG4: 开启 `WithDataTableKeepPageOnResize` 后改每页行数首条数据位置保持, 换算页码夹取正确, 排序 / 筛选仍回首页; 默认关闭时行为不变。
- PAG10 / PAG11 / PAG12: default / sm 两档像素与宽度重算(含隐藏文字方形); 对齐左右夹取; 紧凑槽位 5 槽恒定不跳。
- 暗色主题、150% DPI、纯装饰元素无原生焦点框、`registry.json` 的 `pagination` / `data-table` 闭包逐组件单独安装 + `go build ./ui` 通过; demo 分页示例卡(nav2page)补禁用 / 跳转 / 单页隐藏示例; `go test ./...` / `go vet ./...` 全绿。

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
4. 其余按 9.3 不搬。每批落地后: 更新本表状态 → `已落地`, 完成记录进 [CHANGELOG.md](CHANGELOG.md); 不写日期。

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
4. 其余按 10.3 不搬。每批落地后: 更新本表状态 → `已落地`, 完成记录进 [CHANGELOG.md](CHANGELOG.md); 不写日期。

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

## 十一、Tabs

### 11.1 结论

antd Tabs 的价值在**平级内容分区的标签栏语义**: 受控 `activeKey` / `defaultActiveKey` / `onChange`、单项禁用、标签图标、标签栏左右附加内容、纵向位置、可关闭 / 可新增的编辑式页签(`editable-card` + `onEdit`)、溢出容纳与滚动回调、面板显隐 / 销毁语义, 以及 roving focus 键盘导航。视觉全部不搬(蓝色 `#1677ff` 指示条、选中蓝字、卡片式页签、48/40/32 三档高度、32px 标签间距、40 高卡片头), 换成 shadcn `tabs` 的 default / line 两变体与现有几何。

本库已有 `tabs`(`tabs.go`, 列表 Element + 每标签一个 Button, 全部自绘)已覆盖大部分核心语义: default / line 两变体、横向与纵向堆叠、`WithTabsWrap` 换行、行内前置图标、单标签禁用与选中项禁用自动回退、index 与字符串值双模型(`Active` / `ActiveValue`)、可否决切换(`OnValueChangeVeto`)、无选中态 `-1`(对应 `value=null`)、`BindPanel` 面板显隐、整块列表一个 Tab 站点 + `←/→/↑/↓` / `Home/End` / `Enter·Space`(automatic / manual)、focus-visible 环、line 变体指示条 150ms 滑动。

缺口与待办: ① **点击回调**已补齐(批次 B) —— `OnTabClick(func(index))` 每次点击可用标签都回调(含重复点击当前项), 禁用项 / 程序化 `SetActive` 不触发, 点击同时切换时先回调它再触发 `OnChange` / `OnValueChange`; ② **可关闭 / 可新增页签**已补齐(批次 C) —— `WithTabsClosable` + `TabsItem.Closable *bool`(nil 跟随组级), 标签内末端 20×20 命中区画固定 lucide `x`, `OnTabClose(func(index) bool)` 可否决, `RemoveTab(index)` 程序化移除; `WithTabsAddable` 在列表末尾放 24×24 幽灵 `+` 钮(固定 lucide `plus`, 独立原生 Button 作 Tab 站点, 点击 / Enter / 空格触发 `OnTabAdd`), `AddTab(item, value...)` / `SetItems(items)` 动态增删; 关当前项回退右邻(末尾回退左), 允许关空(`Active()=-1`, `+` 钮仍在); 增删后等宽重算、纵向 / 换行高度同步、`values` 与 `BindPanel` 绑定前移; ③ 附加内容由外层流式布局行组合承担; 溢出容纳已用 `WithTabsWrap` 换行覆盖(不做滑动条与折叠菜单); ④ 卡片式外观、尺寸档、`indicator` 自定义宽度 / 对齐、`bottom` / `right` 位置、`renderTabBar` / 吸顶、自定义节点图标 / 标签、拖拽排序归 11.3 不做。结论: **不新增组件**, 补在现有 `tabs.go`; 批次 A / B / C 全部落地。

### 11.2 特性汲取表

| 编号 | 特性 | antd 语义 | 本库处理 | 优先级 | 状态 |
|---|---|---|---|---|---|
| TAB1 | 受控 / 默认激活值 `activeKey` / `defaultActiveKey` / `onChange` | `activeKey` 受控当前项 key, `defaultActiveKey` 初始化(默认第一项), `onChange(activeKey)` 切换回调 | 已落地: 索引模型 `WithTabsActive(i)`(默认 0, `-1` = 无选中) / `SetActive` / `Active` / `OnChange(func(index))`; 字符串值模型 `WithTabsValues(...)` + `ActiveValue` / `SetActiveValue` / `OnValueChange(func(value))`(key 即 value); 用户路径经 `OnValueChangeVeto` 可否决(antd 无), 程序化 `SetActive` 不走否决但同步通知回调(设同值早退不通知) | P0 | 已落地 |
| TAB2 | 单标签禁用 `disabled` | `TabItemType.disabled` 禁用某一项, 点击 / 键盘都不响应 | 已落地: `TabsItem.Disabled` / `WithTabsDisabledAt(indexes...)` / `SetDisabled(i, bool)` / `Disabled(i)`; 禁用项不响应点击、方向键跳过、文字与图标按宿主 50% 预混; 选中项被禁用自动回退最近可用标签(全禁用则清空选中 `-1`), 程序化 `SetActive` 仍可选中禁用项 | P0 | 已落地 |
| TAB3 | 标签图标 `icon` | `TabItemType.icon`(5.12) 与 `label` 并列显示在标签头 | 已落地: `TabsItem.Icon`(lucide path 或整段 SVG, 行内前置 16px + gap 6, 有图标时左内边距 4) + `SetIcon(i, path)`; 任意 ReactNode 图标不搬 | P1 | 已落地 |
| TAB4 | 标签居中 `centered` | 标签簇在标签栏内居中展示(默认左对齐成簇) | 不单开选项: 标签始终等宽铺满列表、文字在各自标签内居中(shadcn `flex-1 justify-center`), 没有"左对齐标签簇"形态; 想要标签簇整体居中, 给列表定宽后由外层布局居中即可 | P2 | 不做 |
| TAB5 | 指示条自定义 `indicator` | `{ size?: number \| (origin: number) => number; align: 'start' \| 'center' \| 'end' }`(5.13) 自定义指示条宽度与对齐 | 不搬: line 变体指示条已有(横向 2px 下划线贴当前行底边 / 纵向 2px 竖条贴标签右侧, 整标签宽, 切换 150ms 滑动), 宽度与对齐按 shadcn `inset-x-0` 固定几何, 不开放 `size` / `align` 旋钮 | P2 | 不做 |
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
| TAB17 | 切换动画 `animated` | `boolean \| { inkBar, tabPane }`, 默认 `{ inkBar: true, tabPane: false }` | 部分落地: inkBar = line 变体指示条 150ms `PresenceOnce` 滑动(常开无开关); tabPane = `BindPanel` 即时 `Show` / 隐藏, 不做面板切换动画(shadcn 无此动画) | P2 | 部分落地 |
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
| 指示条 | line 变体: 横向 2px `foreground` 下划线贴当前行底边(换行时贴当前行), 纵向 2px 竖条贴标签右侧; 切换 150ms `PresenceOnce` 四边插值滑动, 过渡中不让标签矩形覆盖位置; 增删条目 / 关当前项后停掉旧过渡, 按当前选中标签矩形重新落位 |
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
- **指示条**: line 变体切换时从旧标签矩形滑到新标签(150ms, 每次切换新 `PresenceOnce` 过渡, 旧过渡按序号停写), 非过渡中每帧跟住当前标签矩形, 换行 / resize 不落后。
- **主题**: paint 实时取 `xui.Current()` 令牌; 暗色 default 选中用 `bg-input/30 + border-input` 而非 `bg-background`; 禁用按宿主 50% 预混; 悬停颜色走 `xui.Hover` + `xui.Fade` 无定时器。
- **边界**: 标签只有文字 + 行内图标(不折行, 超宽省略号), 不支持任意节点内容; 横向标签等分构造时的 `cx`(未开换行时不随元素缩放重排); 关闭钮仅鼠标可点, 不设键盘删除快捷键; 无滚动 / 折叠 / 面板动画 / 反向位置 / 拖拽排序(11.3 不做)。

### 11.7 落地批次

1. **批次 A（既有能力对照，无需改码）** — TAB1–TAB3 / TAB6 / TAB8 / TAB10 / TAB16 / TAB17(inkBar) / TAB21 已由现有 `tabs` 覆盖, 不新增组件或 API; 本次只登记对照结论与写法(11.4 / 11.5 / 11.6)。
2. **批次 B（P1，已落地）** — TAB15 点击回调: `tabs.go` 新增 `OnTabClick(func(index int32))`; 点击先经 `handleTabClick`(越界 / 禁用拦下, 可用标签回调 `OnTabClick`) 再聚焦与 `setActive`, 点击同时切换时 `OnTabClick` 先于 `OnChange` / `OnValueChange`、被否决时点击回调仍已发生; 程序化 `SetActive` / `SetActiveValue` 不触发 `OnTabClick`; `tabs_test.go` 新增 `TestTabsOnTabClick`; demo 导航2 标签页卡片新增「点击回调」对照示例与状态 Label。
3. **批次 C（P2，已落地）** — TAB13 / TAB14 可关闭 / 可新增页签: `tabs.go` 新增 `WithTabsClosable` / `WithTabsAddable`、`TabsItem.Closable *bool`、`AddTab(item, value...)` / `RemoveTab` / `SetItems`、`OnTabClose` 可否决、`OnTabAdd`; 标签内 20×20 命中区画 14px 固定 lucide `x`(悬停 `bg-accent` 底, 光标坐标换算复用 Sidebar 的口径), 列表末尾 24×24 幽灵 `+` 钮(独立原生 Button: 点击 / Enter / Space 触发, Tab 可聚焦); 按钮槽位复用式重建(删条目隐藏尾部冗槽, 不在点击回调里销毁自身), 增删后重算等宽 / 纵向 / 换行高度并通知祖先重排, 同步 `values` 与 `BindPanel` 绑定(前移 / 隐藏解绑), 关闭当前项回退右邻 / 末尾左邻、允许关空 `-1`; 标签文字加 `nowrap` + 省略号(对齐 shadcn `whitespace-nowrap`, 变窄不折行); `tabs_test.go` 新增 `TestTabsLayoutAddable` / `TestTabsCloseGeometryAndOverride` / `TestTabsDynamicItems` / `TestTabsCloseCallback` / `TestTabsPanelShift`; demo 导航2 标签页卡片新增「可关闭 / 可新增」对照示例(概览固定不可关, 详情 / 日志带 ×, 末尾 +, 状态 Label)。
4. 其余按 11.3 不搬。每批落地后: 更新本表状态 → `已落地`, 完成记录进 [CHANGELOG.md](CHANGELOG.md); 不写日期。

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

## 十二、ColorPicker

### 12.1 结论

antd ColorPicker 的价值在**完整取色控件语义**: 受控值与连续 / 完成双回调、HEX / RGB / HSB 编码切换、透明度、分组预设色、清除、开合受控、自定义触发方式与触发器、尺寸档、表单集成; 视觉全部不搬(蓝框、面板几何、箭头、阴影、zoom 动画)。本库已有 `color-picker`(`colorpicker.go`; 桌面扩展, shadcn 无官方 color-picker, 视觉按生态 color-picker 约定 + shadcn Slider 的 thumb 观感), 已落地核心: 触发区(色块 + `#rrggbb` + chevron) + 弹层(SV 方块 / 色相条 / 预设色 / Hex 输入)、拖动捕获、主题令牌、禁用、定位翻转与复用弹层。

**表单控件周边语义**(批次 B)已落地: `OnChangeComplete`、`WithColorPickerClear(on ...bool)` + `OnClear`、`OnOpenChange` + `WithColorPickerDefaultOpen`、`WithColorPickerSize(SelectSize)` + `WithColorPickerDisabled()` / `SetDisabled` / `Disabled`、`FieldValue` / `SetFieldState` / `FieldDisabled`。**面板能力扩展**(批次 C)已落地: 编码格式切换(`ColorFormatHex` / `ColorFormatRGB` / `ColorFormatHSB` + 格式下拉 + `WithColorPickerDisabledFormat` 锁定)、透明度(`WithColorPickerAlpha(on bool)` 默认关; 开启后值恒为 8 位 `#rrggbbaa`, 色相条下加棋盘格底透明度条 + 百分比输入, 另提供 `Alpha()` 0~255 读取)、分组预设(`ColorPickerPresetGroup` + 可折叠组头 + 动态弹层高)、定位配置(`WithColorPickerSide` / `WithColorPickerAlign` / `WithColorPickerSideOffset`)、焦点(`Focus` / `Blur` / `OnFocus` / `OnBlur` + 构造选项)、面板键盘(SV 方向键 1% / 色相条 1°·Home·End / 透明度条 1%·Home·End / 预设 ←→ + Enter, 窗口级分派防框架抢方向键)、仅色块紧凑触发区(`WithColorPickerHideText`); 明确不做: 渐变色、Color 对象、`panelRender` / `classNames` / `styles`、hover 触发、箭头。

### 12.2 特性汲取表

| 编号 | 特性 | antd 语义 | 本库处理 | 优先级 | 状态 |
|---|---|---|---|---|---|
| CP1 | 基础值与受控模式 | `defaultValue` 非受控初值; `value` 受控(字符串或 `Color` 对象); `onChange(value, css)` 拖动中连续回调, 第二参为 CSS 字符串 | 已落地: `WithColorPickerValue(hex)` / `Value()` / `SetValue(hex)` / `OnChange(func(hex))` / `WithColorPickerOnChange`; 值恒为小写 `#rrggbb` 字符串(3 / 6 位 hex 输入自动规整, 空串 = 未选); 拖动 / 预设 / Hex 输入每次有效变化回调一次; 程序化 `SetValue` 不回调; 无 Color 对象与 css 第二参(Go 侧用 `xui.Hex` / `xui.Color` 自行格式化) | P0 | 已落地 |
| CP2 | 变更 / 完成双事件(`onChange` / `onChangeComplete`) | `onChange` 拖动中连续触发; `onChangeComplete` 在松手 / 选完触发一次; 文档: 用 `onChangeComplete` 受控会锁定展示颜色(拖动中触发区不跟变) | 已落地(批次 B): `OnChangeComplete(func(hex))` / `WithColorPickerOnChangeComplete`; 拖动中只走 `OnChange`, 松手(`endDrag`, 本次拖动改过色才回调)、预设点击、Hex 输入有效变化时各回调一次; 不搬"onChangeComplete 受控锁定展示颜色" —— 本库拖动中触发区始终实时显示当前色, 完成事件只决定通知时机 | P1 | 已落地 |
| CP3 | 清除(`allowClear` / `onClear`) | 默认 false; 开启且有值时触发区出现清除钮, 点击清空不展开弹层; `onChange` 回传 `{ cleared: true }` 并触发 `onClear` | 已落地(批次 B): `WithColorPickerClear(on ...bool)`(默认关, 不传默认开, 对齐 antd 默认 false) + `OnClear(func())`; 有值且悬停 / 键盘聚焦 / 弹层打开 / 按在清除钮上时右侧 chevron 位显示幽灵 × 钮(替代箭头, 口径同 Combobox / DatePicker; 24×24, sm 20×20, 悬停 `Muted` 底), 点击清空不展开弹层、焦点留触发区, 依次 `OnChange("")` 与 `OnClear` 各一次; 程序化 `SetValue("")` 不回调 | P1 | 已落地 |
| CP4 | 面板取色核心(SV 方块 + 色相条) | SV 调色板(饱和度 / 亮度) + 色相滑块, 拖动实时取色; 透明度滑块归 CP7 | 已落地: SV 方块 208×132(面板 232 宽减左右内边距 12) = 纯色相底 + 横向白(255)→透明 + 纵向透明→黑(255) 两层 alpha 渐变; 色相条 22 高元素(条 14 居中) = 六段 60° 渐变 + 每段右边界 +1 盖缝; 按下即取色并 `SetCapture` 拖出元素继续调; 色相位置先夹进 `[0, w-1]` 防 `math.Mod` 折返; 内部保留 HSV 浮点精度(`lastSynced` 只在外部值真的变化时反推, 纯黑不丢色相); 触发区 / 面板色值实时取自当前色 | P0 | 已落地 |
| CP5 | 输入区 Hex 编辑 | 输入行 = 格式下拉(HEX / RGB / HSB) + 对应编码输入框 + 透明度百分比输入; 输入即校验应用 | 已落地: 弹层底部输入区由格式下拉(HEX / RGB / HSB, 可锁定隐藏)+ 当前格式输入框组成(见 CP6); Hex 模式为 `Input`(`#` 前缀, 占位符 `rrggbb`, 高 32), 输入有效 3 / 6 位 hex 即规整应用并回调, 非法 / 未到有效位不应用; 回写带 `syncing` 防 `Edit_Changed` 把半成品再解析; 开启透明度后 Hex 输入只改 RGB 并保留当前 alpha(见 CP7) | P0 | 已落地 |
| CP6 | 颜色编码格式(`format` / `defaultFormat` / `onFormatChange` / `disabledFormat`) | `hex` / `rgb` / `hsb` 三格式; `defaultFormat` 默认 `hex`; `onFormatChange` 通知格式变化; `disabledFormat` 禁用格式选择; 面板输入行按当前格式切换输入框与解析 | 已落地(批次 C): `ColorFormat`(`ColorFormatHex` 默认 / `ColorFormatRGB` / `ColorFormatHSB`, `String()` 返回 HEX/RGB/HSB); `WithColorPickerFormat(ColorFormat)` 设初始格式; `OnFormatChange(func(ColorFormat))` / `WithColorPickerOnFormatChange` 只在用户经下拉切换时回调, 程序化 `SetFormat` 不回调; `WithColorPickerDisabledFormat(on ...bool)`(不传默认锁定, 等价 `disabledFormat`) 隐藏格式下拉, 输入区占满整行; 面板输入行左侧为无边框格式下拉钮(当前格式名 + chevron, `MutedForeground`, 悬停 / 展开时 `Muted` 圆角底, 对齐 antd 的 "HEX ⌄" 文字样式), 点击弹出非激活下拉小窗(HEX/RGB/HSB 条目 + 悬停 `Accent` 底 + 当前项对勾), 点面板内其它区域 / Esc / 面板关闭时收起; HEX 渲染 1 个 `#` 前缀输入框, RGB 渲染 R/G/B 三个 0~255 数值框, HSB 渲染 H(0~359)/S(0~100)/B(0~100) 三个数值框(占位符提示顺序), 三个框都合法才应用, 非法 / 空值不应用; 值进出恒为 hex(触发区文本不变), 格式只影响输入区显示与解析; 输入框等宽 `Weight 1`, 切换格式就地重建输入框并重排 | P2 | 已落地 |
| CP7 | 透明度(`disabledAlpha` + 透明度条 / 输入) | 默认支持 alpha(滑块 + 百分比输入); `disabledAlpha` 禁用透明度; 值含 alpha(rgba / 8 位 hex) | 已落地(批次 C, 拍板: 值格式随开关变化): `WithColorPickerAlpha(on bool)` 默认关(等价 `disabledAlpha`); 关闭时值恒为 6 位 `#rrggbb`, 开启后 `Value()` / `OnChange` / `OnChangeComplete` / 触发区文本恒为 8 位 `#rrggbbaa`(6 位输入补 `ff`, 预设色选中复位 `ff`), 另提供 `Alpha() int`(0~255, 关闭恒 255)读取; 开启后色相条下增加与色相条同宽的透明度条(8px 窄胶囊轨道, 棋盘格底 `Background`/`Muted` + 透明→当前色渐变 + 1px `Border` + 小一号白圆滑块), 百分比输入框(0~100, `%` 后缀, 宽 68)放底部输入行末尾(与格式下拉 + 主输入同一行, 对齐 antd); 滑块列右侧预览块显示当前色(只有色相条时 28×28 圆角 6, 开启透明度两条轨道时 44×44 圆角 8, 半透明棋盘格底, 见 12.4); 条点 / 拖与百分比输入都走 `setAlpha` 并回调 `OnChange`, 松手 / 输入有效变化回调 `OnChangeComplete`; Hex / RGB / HSB 输入只改 RGB 保留当前 alpha, 透明度条 / 输入只改 alpha 保留 HSV; 触发区色块在 alpha < 255 时画棋盘格底 + 带 alpha 色芯(棋盘格内缩 2px 不露圆角), 文本显示 8 位; 解析接受 3 / 4 / 6 / 8 位 hex(4 位按 CSS 规则展开为 8 位) | P2 | 已落地 |
| CP8 | 渐变色(`mode`: single / gradient / 两者数组) | `mode` 切换单色 / 渐变; 渐变值为 `{color, percent}[]` stops, 面板支持多色标与百分比编辑; 可同时允许两种模式切换 | 不做: 值模型是单个 `#rrggbb` 字符串, 渐变要引入 stops 数组、多色标滑块、百分比编辑与渐变序列化, 桌面表单场景少见; 需要渐变背景由调用方用 `xui.Painter` 的 `GradientFill2` / SVG 自行绘制 | P2 | 不做 |
| CP9 | 触发器文本与自定义触发器(`showText` / `children`) | 默认只显示色块, `showText` 才显示文本(bool 或 `(color)=>ReactNode` 自定义); `children` 任意节点替换触发器(官方 demo 用 Button) | 已落地(批次 C): 触发区固定自绘 Button = 16×16 色块 + `#rrggbb`(开启透明度后 8 位)文本(空值用 `WithColorPickerPlaceholder`, 默认"选择颜色", NoWrap) + 右端 ChevronDown 16; `WithColorPickerHideText()`(对应 `showText=false`) 不画文本与占位符, 只留色块 + chevron, 默认宽度收窄到 64(显式 `WithColorPickerWidth` 仍以它为准; 弹层固定 296 宽), 清除钮仍在右侧 chevron 位替代箭头; focus-visible 环、禁用 50% 预混、暗色叠 `input/30` 悬停底不变; 不搬函数式自定义文本与 children 任意节点(自定义文案用外层 Label, 自定义触发区不开放) | P2 | 已落地 |
| CP10 | 预设色(`presets`) | `presets: {label, colors, defaultOpen?, key?}[]` 分组预设(如 primary / red / green / cyan 色阶), 可折叠 / 默认展开, 组标题可为任意节点 | 已落地(批次 C): 扁平预设 `WithColorPickerPresets([]string)`(默认 10 色按每行 5 个 20px 圆点排)保留; 新增 `ColorPickerPresetGroup{Label string; Colors []string; DefaultOpen bool}` + `WithColorPickerPresetGroups(...)`, 与扁平预设二选一(后调用者生效, 空组过滤); 组头高 24 = 左侧 14px chevron(折叠 `IconChevronRight` / 展开 `IconChevronDown`)+ 标题, 悬停 `Muted` 底, 点击整行折叠 / 展开; 默认折叠, `DefaultOpen` 初始展开; 展开的圆点与扁平同样式(当前色 RGB 比对画 `Ring` 选中环 + 1px 缝), 折叠 / 展开时重算预设区高度、写回布局项高度、`panel.resize` 重排并 `Relocate` 重新贴回触发区(SideTop/Bottom 均保持锚定边); 键盘可见列表只含展开组的圆点; 不搬 ReactNode 组标题与 key | P2 | 已落地 |
| CP11 | 开合与受控(`open` / `defaultOpen` / `onOpenChange` / `destroyOnHidden`) | `open` 受控 / `defaultOpen` 初始展开 / `onOpenChange(open)`; `destroyOnHidden` 关闭后销毁弹窗(默认 false 保留) | 已落地(批次 B): `Open()` / `Close()` / `Toggle()` / `IsOpen()`; 触发区点击 / Enter / Space 开合; 失焦 / Esc / 宿主滚轮 / 主动 Close 关闭; 弹层懒创建复用(默认不销毁 = destroyOnHidden false), 随触发区销毁; `OnOpenChange(func(open bool))`(打开时 true, 关闭路径统一由 `OnHide` 发 false) + `WithColorPickerDefaultOpen()`(`AfterFunc` 首帧展开一次); 受控 `open` 不另设否决(同 Select / DatePicker 口径: `Open` / `Close` + 回调, 需受控在回调里 Close); `destroyOnHidden` 开关不搬(常驻复用, 同 DatePicker / TimePicker) | P1 | 已落地 |
| CP12 | 定位与箭头(`placement` / `arrow`) | `placement` 同 Tooltip(默认 `bottomLeft`, 空间不足自动翻转); `arrow` 默认显示箭头, 可 `false` 或 `{ pointAtCenter }` | 已落地(批次 C): `WithColorPickerSide(PopoverSide)`(默认 `PopoverSideBottom`)、`WithColorPickerAlign(PopoverAlign)`(默认 `PopoverAlignStart`, 同 Select / DatePicker / TimePicker 口径)、`WithColorPickerSideOffset(px int32)`(默认 6); 统一走 `popupPosition` 按 side / align 摆放, 空间不足自动翻到对侧并夹进显示器工作区; 箭头不做(shadcn 弹层无箭头, 阴影异型窗叠箭头破坏圆角与投影) | P2 | 已落地 |
| CP13 | 尺寸档与禁用(`size` / `disabled`) | `size` large / medium / small 三档触发区尺寸; `disabled` 禁用触发器与弹层 | 已落地(批次 B): 高度走构造 `cy`(默认 32, sm 28)、宽度 `WithColorPickerWidth`(默认 232, 触发区与弹层同宽); `WithColorPickerSize(SelectSize)`(只取 default 32 / sm 28, 同 Select / DatePicker / TimePicker 口径, 不做 large; sm 圆角 `min(--radius-md, 10)`、清除钮 20×20, 色块 / 字号 / 内边距不变, 弹层几何不随尺寸变); `WithColorPickerDisabled()` / `SetDisabled(bool)`(一并关弹层、关焦点) / `Disabled()`(含外部 `Enable(false)`) | P1 | 已落地 |
| CP14 | 表单集成(`Form.Item`) | `Form.Item` 直接受控 `value` / `onChange`, 无需 `valuePropName` 映射 | 已落地(批次 B): `FieldValue()`(当前 `#rrggbb`, 空值空串)、`SetFieldState(invalid, disabled)`(只级联禁用, invalid 不画校验红态, 同 Slider 口径; antd ColorPicker 无 status)、`FieldDisabled()`; demo 表单5 有 Field 必填校验对照 | P1 | 已落地 |
| CP15 | 焦点事件与方法(`focus()` / `blur()` / `onFocus` / `onBlur`) | 通用属性: `focus()` / `blur()` 方法与 `onFocus` / `onBlur` 回调 | 已落地(批次 C): `Focus()` / `Blur()` / `OnFocus(func())` / `OnBlur(func())` 方法与 `WithColorPickerOnFocus` / `WithColorPickerOnBlur` 构造选项; 触发区 Button 挂 `SetFocus` / `KillFocus` 成对回调(口径同 Checkbox / Slider / DatePicker / TimePicker: 禁用不触发; 打开弹层焦点移入弹层窗时触发区失焦同样回调 `OnBlur`, 与既有弹层控件一致); `Focus()` 仅在启用且未禁用时聚焦触发区, `Blur()` 仅在焦点位于触发区时归还宿主窗口焦点(宿主窗口失活或焦点在面板里不动作); nil 接收者安全 | P2 | 已落地 |
| CP16 | 键盘操作 | 触发区 Enter / Space / 点击开合; 面板内色相条 / 透明度条是 `role=slider` 可 Tab 聚焦、方向键调值; 输入框可键入; Esc 关闭 | 已落地(批次 C): 触发区 Enter / Space / 点击开合、Esc 关层还焦点、输入框可键入; 面板内 SV 方块 / 色相条 / 透明度条 / 预设色注册为 Tab 站点(`EnableFocus(true)` + `EnableSwitchFocus(true)` + `EnableDrawFocus(false)` + `AttachWindow(h, true)`), Tab 顺序 SV → 色相 → 透明度(开启时) → 预设 → 格式钮(不可聚焦) → 输入框; 点击 SV / 色相条 / 透明度条同时聚焦以便直接按方向键微调; 键盘统一挂**面板窗口级** `popupPanel.OnKeyDown`, 按 `XWnd_GetFocusEle` 分派(元素开 `EnableSwitchFocus` 后框架会先吃掉方向键切焦点, 见 DESIGN 第八节 152); SV 方向键按 1% 调饱和度(←→)/亮度(↑↓, ↑ 变亮); 色相条 ←→ 步进 1°、Home/End 到 0°/359°; 透明度条 ←→ 步进 1%、Home/End 到 0%/100%; 预设 ←→ 在可见圆点间循环移动、Home/End 首尾、Enter/Space 选中, 不做 Tab 逐色点遍历; 每次键盘调整都走 `OnChange` + 松手 / 完成事件一次; 键盘焦点环: SV / 色相条 / 透明度条内缩 2px `Ring` 描边, 预设当前圆点外 1px `Ring` 圆环(与选中环隔 1px 缝), 仅 `FocusedByKeyboard` 时画 | P2 | 已落地 |
| CP17 | 颜色对象与格式转换(`Color`: toHexString / toRgb / toHsb / toCssString 等) | `value` 可传字符串或 `Color` 对象; `Color` 提供 hex / rgb / hsb / css 字符串互转; FAQ 建议受控用 `Color` 对象避免格式转换精度损失 | 不做: 值就是 `#rrggbb` 字符串(与 `xui.Hex` / `xui.Color.String()` 同口径); 需要 RGB / HSB / CSS 字符串由调用方用 `xui.Color` 的 `RGBA()` 或自行格式化; 面板内部保留 HSV 浮点精度 + `lastSynced`, 不存在反复转换磨精度问题 | P2 | 不做 |
| CP18 | 自定义面板与样式钩子(`panelRender` / `classNames` / `styles` / 语义 DOM) | `panelRender(panel, {components:{Picker, Presets}})` 替换 / 包裹面板; `classNames` / `styles` 按语义结构定制类与行内样式; Semantic DOM 六部位(root / body / content / description / popup.root / popup.container) | 不做: 面板结构固定(SV 方块 / 色相条 / 预设色 / Hex 输入), 不开放 render prop / 自定义面板组件 / DOM 类名样式钩子; 外观统一走主题令牌, 自定义内容由调用方在弹层外布局; 无 DOM 语义类概念 | P2 | 不做 |
| CP19 | 触发方式(`trigger`: hover / click) | 默认 `click`; `hover` 移入开 / 移出关 | 不做 hover: 表单控件统一点击触发(同 Select / DatePicker / TimePicker), 悬停开层易误触且与失焦关闭 / 面板内拖动冲突; 需要悬停展示用 `hover-card` | P2 | 不做 |

### 12.3 不搬

- **antd 视觉与 token**: `#1677ff` 触发区描边 / 选中环、面板圆角与阴影、箭头、`zoom-big` 进出场动画、触发器三档尺寸像素、预设色组样式 —— 全换成 shadcn 令牌与现有自绘几何(触发区同 Select 口径; 弹层复用 `popoverPanel`: bg-popover / rounded-lg / ring foreground/10 / shadow-md; 面板 232 宽 / 内边距 12 / 间距 10)。
- **React / DOM 专属 API 与自定义渲染**: `classNames` / `styles` / 语义 DOM、`panelRender` 与 `components.Picker` / `components.Presets`、`children` 任意节点触发器、`showText` 函数式文本、`presets` 的 ReactNode `label` / `key`、`getPopupContainer`、`id` / `name` —— Go 侧不引入等价物。
- **渐变色 `mode`**: 值模型从单一 `#rrggbb` 变 stops 数组, 需多色标滑块 / 百分比编辑 / 渐变序列化; 不搬, 渐变背景由调用方自绘。
- **颜色对象 `Color` 与多格式字符串 API**(`toHex` / `toRgb` / `toHsb` / `toCssString`): 值恒 `#rrggbb` 字符串; 格式转换用 `xui.Color` 或调用方自行格式化。
- **箭头 `arrow`**: shadcn 弹层无箭头, 阴影异型窗叠箭头破坏圆角与投影。
- **hover 触发 `trigger="hover"`**: 表单控件统一点击触发(同 Select / DatePicker / TimePicker); 悬停展示用 `hover-card`。
- **`onChange` 第二参 `css` 字符串与 `{ cleared: true }` 对象**: 不搬; 回调只给 `#rrggbb` 字符串, 清空 = 空串 + `OnClear`。
- **`destroyOnHidden` 开关**: 弹层懒创建常驻复用(默认不销毁), 随触发区销毁; 不单设开关。
- **`disabledAlpha` / `disabledFormat` 开关**: 语义等价保留但不照搬受控布尔 —— 透明度默认关(等价 `disabledAlpha`), 用 `WithColorPickerAlpha(true)` 开启; 格式锁用 `WithColorPickerDisabledFormat()` 隐藏下拉(不传参锁定, 配合 `WithColorPickerFormat` 指定唯一格式)。
- **预设分组的 ReactNode 组标题与 `key`**: 组标题只支持字符串 `Label`, 不开放任意节点与 key 管理。
- **antd FAQ「受控赋值用 `Color` 对象避免精度误差」**: 本库值就是字符串, 面板内部保留 HSV 浮点 + `lastSynced`, 不靠对象避精度。

### 12.4 shadcn 映射

```
        ┌────────────────────────────────────┐
        │ ░░░░░░░░ SV 色卡 272×156 圆角 6 ░░░ │ ← 纯色相底 + 白→透明 / 透明→黑 两层 alpha 渐变
        │                                    │
        ├────────────────────────────────────┤
        │ ━━━━━━━ 色相条(8px 圆角胶囊) ━━━━━━ │  ┌──────┐
        │                                    │  │ 预览 │ ← 28×28(单条) / 44×44(两条) 当前颜色块
        │ ▒▒▒▒▒▒▒ 透明度条(8px 圆角胶囊) ▒▒▒ │  └──────┘
        ├────────────────────────────────────┤
        │ ⌄ 主色                             │ ← 分组预设(可折叠); 扁平时直接画圆点
        │ ● ● ● ● ●                          │ ← 20px 圆点, 每行 5 个, 当前色带 ring
        ├────────────────────────────────────┤
        │ HEX⌄ [ # 8b5cf6 ] [ 100 % ]        │ ← 无边框格式下拉 + 输入 + 透明度百分比(RGB/HSB 为 3 数值框)
        └────────────────────────────────────┘
```

| 部位 | 规格 |
|---|---|
| 触发区 | Button 全自绘: 默认宽 232(`WithColorPickerWidth`, 弹层同宽; `WithColorPickerHideText` 只收窄触发区到 64, 弹层仍 232)/ 高 32(`cy`, sm 28, sm 圆角 `min(--radius-md, 10)`); 底 `Card` + 1px `Input` 边(暗色叠 `input/30` 且悬停加深); 左 10px 内边距 16×16 圆角色块(空值 `Muted`, 有值当前色; 开启透明度且 alpha < 255 时内缩 2px 棋盘格底 + 带 alpha 色芯; 边框三步: `FillRound` 边框色圆角底(半径 4) → `FillRound` 色芯(半径 6, 比边框更圆退进描边内侧) → `StrokeRound` 1px 边框(半径 4); 边框色 = `colorPickerOver` 合成色, 150% DPI 下四边各 1 物理像素对称, 见 DESIGN 241) + 8px 间距 `#rrggbb`(开启透明度后 8 位; 空值 `MutedForeground` 占位符, `NoWrap`; `HideText` 时整段不画) + 右端 ChevronDown 16 `MutedForeground`(清除钮显示时该位被幽灵 × 替代, 24×24 / sm 20×20); focus-visible 环 = 3px `Ring` 环带; 禁用 50% 预混(暗色不发亮灰, 见 DESIGN 第八节 61); 点击 / Enter / Space 开合 |
| 弹层 | 复用 `popoverPanel`(阴影异型窗): bg-popover、rounded-lg、1px `foreground/10` ring、shadow-md; 默认 296 宽(比触发区 232 宽, 对齐 antd 面板比例); 内容区布局内边距 12 / 间距 10; 默认下方起始边对齐 + 6(`WithColorPickerSide` / `Align` / `SideOffset` 可配), 放不下翻对侧并夹进工作区; 懒创建复用, 弹层自己订阅主题切换重绘(见 DESIGN 8.58); 默认高 328(开启透明度 354) |
| SV 方块 | 272×156(面板 296 宽减左右内边距 12), 圆角 6; 底色 = 纯色相 `hsvToColor(h,1,1)`, 叠横向白(255)→透明 + 纵向透明→黑(255) 两层 alpha 渐变(不要用"白→纯色""纯色→黑"两组实色渐变, 中段灰调偏移); 四角用 `fillPolygonsSmooth` 以面板底色盖掉四角外区域裁成圆角, 再 `strokeRoundRectSmooth` 画 1px `Border` 圆角描边(与蒙版共用 D2D 圆角几何同一边界, 见 DESIGN 第八节 243/244); 指示圈 = 半径 7 白圈 + 外侧 1px 暗圈; 按下即取色 + `SetCapture` 拖出元素继续调; 键盘焦点时内缩 2px `Ring` 圆角描边 |
| 色相条 | 元素高 22, 轨道为 8px 窄圆角胶囊(半径 4, 垂直居中); 轨道用 `fillRoundRectSmooth` 纯红圆角底 + 内缩 radius 的六段 60° `GradientFill2`(每段右边界 +1 盖抗锯齿缝, 两端圆帽由底承担, 见 DESIGN 第八节 243) + `strokeRoundRectSmooth` 1px `Border`(见第八节 244); 滑块 = 半径 7 白圆 + 半径 8 `Ring` 外圆(两层实心 `FillEllipse`); 点 / 拖改色相, 指针位置按 `sliderFraction(x, w)` 以 `w-1` 为分母映射到 0..359(最右端到 359°, 避免 `x/w` 只能到 99% 与 360 被 `Mod` 折回 0), 松手在释放点补应用最后一点; 键盘焦点时胶囊外扩 3px 画 2px `Ring` 环; 与透明度条竖排在滑块列(Weight 1), 右侧预览块(单条 28×28 / 两条 44×44) |
| 透明度条 / 输入 | 仅 `WithColorPickerAlpha(true)` 时出现, 位于色相条下, 与色相条同宽同高的 8px 窄圆角胶囊轨道: 圆角浅底(`fillRoundRectSmooth`) + 中间直段棋盘格(`Background`/`Muted` 4px 格)与透明→当前色 `GradientFill2` + 右圆帽补不透明当前色(`fillRoundRectSmooth`, 左圆帽保留浅底近似透明) + `strokeRoundRectSmooth` 1px `Border`; 滑块比色相滑块小一圈(外 6 白芯 5); 百分比 `Input`(0~100 夹取, `%` 后缀, 宽 68, 高 32, 留够 `100 %` 三位数 + 后缀 + 内边距)移到**底部输入行末尾**(与格式下拉 + 主输入同行, 对齐 antd); 条点 / 拖与百分比输入都调 `setAlpha`, 指针同样按 `sliderFraction` 以 `w-1` 为分母映射到 0..255(拖到最右端 / 点最右边缘即 100%), 松手在释放点补应用最后一点; 松手 / 有效变化回调完成事件 |
| 当前颜色预览块 | 滑块列右侧方块(与滑块列间距 10, 垂直居中): 只有色相条时 28×28 圆角 6, 开启透明度两条轨道时 44×44 圆角 8; 边框色圆角底 + 色芯(半透明时内缩 3px 棋盘格底 + 带 alpha 色芯, 空值 `Muted`, 与触发区色块同口径), 圆角填充与描边走 `fillRoundRectSmooth` / `strokeRoundRectSmooth`(见 DESIGN 第八节 244); 纯展示不参与焦点 / 点击(`EnableMouseThrough` + 关焦点三件套) |
| 预设色 | 默认 10 色(#000 / #fff + 六主色 + 两辅助色), 每行 5 个 20px 圆点(间距 8, 上下留 5 给选中环); 当前色外圈 `Ring` 环 + `Popover` 挖洞 + 1px 缝; 圆点两层实心 `FillEllipse`(`Border` 外 + 色芯内); 命中按圆内判定, 空白不响应; 分组模式(`WithColorPickerPresetGroups`): 每组组头高 24(14px chevron 右/下 + 标题, 悬停 `Muted` 底, 点击折叠 / 展开), 展开后圆点排布与扁平一致, 折叠 / 展开重算高度并 `resize` + `Relocate` 贴回触发区; 键盘焦点时当前圆点外 1px `Ring` 圆环 |
| 输入区 | 横向行(高 32, 间距 4): 未锁定时左侧无边框格式下拉钮(宽 60, `MutedForeground` 格式名 + 12px chevron, 悬停 / 展开时 `Muted` 圆角底, 对齐 antd 的 "HEX ⌄"; 点击弹出 80 宽非激活下拉小窗, 条目高 28: HEX / RGB / HSB + 当前项对勾, 点面板内其它区域 / Esc / 面板关闭收起) + 当前格式输入框(`Weight 1`, 高 32) + 开启透明度时末尾百分比 `Input`(宽 68); 锁定格式时无下拉钮, 输入框 + 透明度输入占满整行; HEX = `Input`(`#` 前缀, 占位符 `rrggbb`), RGB = R/G/B 三个数值框(占位符 R/G/B), HSB = H/S/B 三个数值框(RGB / HSB 数值框左右文字内边距 5, 窄框里三位数字才完整显示); 输入有效值才规整应用并回调; 回写带 `syncing` 防 `Edit_Changed` 回环; 非法输入不应用 |
| 焦点 / 键盘 | 触发区原生 Button 作 Tab 站点(`AttachWindow`); focus-visible 环只键盘焦点画, 鼠标按下退出; Esc 关弹层并把焦点还触发区; `Focus()` / `Blur()` / `OnFocus` / `OnBlur` 齐全; 面板内 SV / 色相条 / 透明度条 / 预设注册 Tab 站点, 键盘挂面板窗口级 `OnKeyDown` 按焦点元素分派(见 DESIGN 152); SV 方向键 1%、色相条 ←→ 1° + Home/End、透明度条 ←→ 1% + Home/End、预设 ←→ 移动 + Enter/Space 选中; 输入框可键入 |
| 状态 / 边界 | 空值 = 占位符 + muted 色块(面板以主题主色为起点, 不改 value); 禁用 = `SetDisabled(true)` / `Enable(false)` 50% 预混 + 不可点 / 不可开层; 清除钮 = `WithColorPickerClear` 开启且有值且(悬停 / 键盘聚焦 / 弹层打开)时显示, 点 × 清空不展开弹层; 面板内操作(拖动 / 预设 / 输入 / 折叠 / 切格式)不关层, 点外部 / Esc / 宿主滚轮 / 主动 `Close` 关闭; 值: 未开启透明度恒 `#rrggbb`, 开启后恒 `#rrggbbaa`; 格式只影响输入区显示与解析; 分组预设与扁平预设二选一 |

### 12.5 现有与建议 API

```go
// colorpicker.go(含批次 B / C)
func NewColorPicker(x, y, cx, cy int32, hParent int, opts ...ColorPickerOption) *ColorPicker
WithColorPickerValue(hex string) / WithColorPickerOnChange(fn func(hex string))
WithColorPickerWidth(w int32) / WithColorPickerPlaceholder(s string)
WithColorPickerPresets(list []string)
// 批次 B:
WithColorPickerOnChangeComplete(fn func(hex string)) / WithColorPickerClear(on ...bool)
WithColorPickerOnOpenChange(fn func(open bool)) / WithColorPickerDefaultOpen()
WithColorPickerSize(s SelectSize) / WithColorPickerDisabled()
// 批次 C:
type ColorFormat int // ColorFormatHex(默认) / ColorFormatRGB / ColorFormatHSB; String() -> HEX/RGB/HSB
type ColorPickerPresetGroup struct { Label string; Colors []string; DefaultOpen bool }
WithColorPickerFormat(f ColorFormat) / WithColorPickerDisabledFormat(on ...bool)
WithColorPickerOnFormatChange(fn func(ColorFormat))
WithColorPickerAlpha(on bool) // 默认关; 开启后值恒为 8 位 #rrggbbaa
WithColorPickerHideText()     // 紧凑触发区: 只画色块 + chevron, 默认宽 64
WithColorPickerPresetGroups(groups []ColorPickerPresetGroup) // 与 WithColorPickerPresets 二选一
WithColorPickerSide(s PopoverSide) / WithColorPickerAlign(a PopoverAlign) / WithColorPickerSideOffset(px int32)
WithColorPickerOnFocus(fn func()) / WithColorPickerOnBlur(fn func())

ColorPicker: Value() string / SetValue(hex string) *ColorPicker
              OnChange(fn func(string)) *ColorPicker / OnChangeComplete(fn func(string)) *ColorPicker
              OnClear(fn func()) *ColorPicker / OnOpenChange(fn func(open bool)) *ColorPicker
              Open() / Close() / Toggle() / IsOpen() bool
              SetDisabled(v bool) *ColorPicker / Disabled() bool
              Format() ColorFormat / SetFormat(f ColorFormat) *ColorPicker // 程序化切换不回调
              OnFormatChange(fn func(ColorFormat)) *ColorPicker
              Alpha() int                          // 0~255; 未开启透明度恒 255
              Focus() *ColorPicker / Blur() *ColorPicker
              OnFocus(fn func()) *ColorPicker / OnBlur(fn func()) *ColorPicker
              FieldValue() string                   // FieldValueProvider: 当前 hex / 空串
              SetFieldState(invalid, disabled bool) // FieldControl: 只级联禁用(无校验红态)
              FieldDisabled() bool
              // 继承 widget.Button: Enable(bool) / SetFocus() 等
```

### 12.6 交互与键盘

- **打开 / 关闭**: 触发区是原生 Button, 鼠标点击 / Enter / Space 走 `BnClick` → `Open()`; 弹层 `ShowAt` 下方起始对齐 + 6, 放不下翻上方并夹进工作区, 显示即激活窗口接管键盘。关闭路径: 点外部 / 失焦(`KillFocus`)、Esc(先 `Hide` 再 `OnEsc` 把焦点 `SetFocus` 还给触发区)、宿主窗口滚轮、主动 `Close()` / `Toggle()`; 弹层开着时点触发区 = 先失焦关闭、`RecentlyClosed` 挡住立刻重开(再点一下关掉)。面板内拖动 / 点预设 / Hex 输入都不关层。开合回调: `Open()` 成功显示后发 `OnOpenChange(true)`; 关闭路径统一由弹层 `OnHide` 发 `OnOpenChange(false)` 并重绘触发区; `WithColorPickerDefaultOpen()` 在 `app.AfterFunc(0, ...)` 里首帧 `Open()` 一次(先查 `XC_IsHXCGUI` 防已销毁)。
- **取值路径**: SV 按下即取色 + `SetCapture` 拖出元素继续调; 色相条 / 透明度条同, 指针位置统一按 `sliderFraction(x, w) = clamp(x, 0, w-1)/(w-1)` 映射满量程(色相最右端 359°、透明度最右端 100%), 松手在释放点补应用最后一点(值没变不重复回调); 预设圆点按圆内命中跳色; Hex 输入有效 3 / 6 位才应用, RGB / HSB 三个数值框都合法才应用, 透明度百分比 0~100 夹取; 统一落到 `setHSV` / `setAlpha` / `applyRGB`: 同步 HSV / alpha、`Value()`、输入区(带 `syncing` 保护)、重绘触发区与面板自绘区, 再回调 `OnChange`。完成事件 `OnChangeComplete`: 拖动中只记 `dragChanged`(本次拖动改过色), 松手 `endDrag()` 回调一次; 预设点击、输入区有效变化、键盘方向键每次调整在 `OnChange` 后各跟一次完成事件; 同色拖动 / 程序化 `SetValue` 不回调完成事件。清除钮: 鼠标点击右侧 chevron 位的 ×(以 `LButtonDown` 标记区分键盘 Enter / Space, 再按光标换算的元素逻辑坐标命中清除钮矩形)清空值、`OnChange("")` → `OnClear`、不展开弹层、焦点留触发区; 程序化 `SetValue("")` 只清值不回调。
- **透明度**: `WithColorPickerAlpha(true)` 开启后值恒为 8 位 `#rrggbbaa`(6 位输入补 `ff`, 预设选中复位 `ff`), 关闭时恒 6 位 `#rrggbb`; Hex / RGB / HSB 输入只改 RGB 保留当前 alpha, 透明度条 / 百分比输入只改 alpha 保留 HSV; 透明度 0~100% 与 0~255 互相四舍五入; `Alpha()` 返回 0~255(关闭恒 255).
- **编码格式**: 输入区按当前格式重建(HEX 1 框 / RGB·HSB 3 框), 格式只影响输入区显示与解析, 值进出恒为 hex; 格式下拉是独立非激活小窗(不抢面板焦点), 点面板内其它区域 / Esc / 面板关闭时收起; 用户经下拉切换回调 `OnFormatChange`, 程序化 `SetFormat` 不回调; `WithColorPickerDisabledFormat` 锁定时无下拉钮、输入区占满整行.
- **精度与受控**: 值恒为小写 hex(6 位或开启透明度后的 8 位); 面板内部保留 HSV 浮点, `lastSynced` 只在外部值真的变化时反推 HSV(拖动到纯黑后色相不丢、反复打开不磨精度); 对应 antd FAQ 的精度问题不靠 `Color` 对象解决.
- **焦点**: 触发区登记 Tab 站点(`AttachWindow`), Tab 可达、Enter / Space 开合、focus-visible 环仅键盘焦点显示、鼠标按下退出; `Focus()` / `Blur()` / `OnFocus` / `OnBlur` 挂在触发区 SetFocus / KillFocus(禁用不触发; 弹层打开焦点移入弹层窗时触发区同样回调 `OnBlur`, 与既有弹层控件一致); 弹层打开后焦点在弹层窗口, Esc 归还触发区; 面板内 SV / 色相条 / 透明度条 / 预设注册 Tab 站点(顺序 SV → 色相 → 透明度 → 预设 → 输入框), 点击 SV / 色相 / 透明度同时聚焦; 面板键盘挂窗口级 `popupPanel.OnKeyDown` 按 `XWnd_GetFocusEle` 分派(见 DESIGN 152), SV 方向键 1%、色相条 ←→ 1° + Home/End、透明度条 ←→ 1% + Home/End、预设 ←→ 移动 + Enter/Space 选中; 输入框是原生 Edit 可键入; 键盘焦点环只在 `FocusedByKeyboard` 时画.
- **禁用**: `SetDisabled(true)`(内部 `Enable(false)` + 关焦点, 并关掉正开着的弹层) 或 `Enable(false)` 后点击不响应、`Open()` 早退、触发区 50% 预混(暗色不发亮灰, DESIGN 第八节 61); `Disabled()` 同时认内部禁用位与外部 `Enable(false)`; `Field.SetDisabled` 经 `SetFieldState` 级联.
- **主题**: 触发区与面板全部实时取 `xui.Current()` 令牌(不缓存颜色); 弹层是独立窗口, 由 `popoverPanel` 自己 `OnThemeChangeFor` 订阅重绘, 切主题时正挂着的取色面板同步换色(含格式下拉小窗与透明度棋盘格).
- **边界**: 值进出: 未开启透明度恒 `#rrggbb`, 开启后恒 `#rrggbbaa`; 触发区默认 232 宽(`WithColorPickerWidth` / 构造 `cx` 只改触发区; `WithColorPickerHideText` 收窄到 64), 弹层固定 296 宽; sm 28 只缩触发区(圆角 / 清除钮 20×20 / 高 28), 弹层几何不变; 分组预设与扁平预设二选一(后调用者生效); 无箭头 / hover 触发 / 自定义触发器 / 自定义面板(12.3 不做).

### 12.7 落地批次

1. **批次 A（既有能力对照，无需改码）** — CP1 / CP4 / CP5 / CP11(Open / Close / Toggle / IsOpen 与懒创建复用) / CP12(默认定位与翻转) / CP13(宽高与 `Enable(false)` 禁用) 已由现有 `color-picker` 覆盖, 不新增组件或 API; 本次只登记对照结论与写法(12.4 / 12.5 / 12.6)。
2. **批次 B（P1，已落地）** — CP2 / CP3 / CP11 / CP13 / CP14: `colorpicker.go` 落地 `OnChangeComplete`(松手 / 预设点击 / Hex 有效变化各一次, `dragChanged` 判改色)、`WithColorPickerClear(on ...bool)` + `OnClear`(幽灵 × 钮替代右侧 chevron, `LButtonDown` 标记区分鼠标 / 键盘, 光标换算元素逻辑坐标命中, 点击不展开弹层, `OnChange("")` → `OnClear`)、`OnOpenChange` + `WithColorPickerDefaultOpen`(关闭统一由弹层 `OnHide` 发 false)、`WithColorPickerSize(SelectSize)`(default 32 / sm 28) + `WithColorPickerDisabled()` / `SetDisabled` / `Disabled`、`FieldValue()` / `SetFieldState(invalid, disabled)` / `FieldDisabled()`(只级联禁用); `registry.json` 的 `color-picker` 闭包补 `select_model.go`(取 `SelectSize`); 补 `colorpicker_test.go` 与 demo 表单5 对照示例。
3. **批次 C（P2，已落地）** — CP6 编码格式切换 / CP7 透明度 / CP9 仅色块紧凑触发区 / CP10 预设色分组折叠 / CP12 `Side`·`Align`·`SideOffset` / CP15 焦点方法与回调 / CP16 面板键盘: `colorpicker.go` 新增 `ColorFormat` + 格式下拉(独立非激活小窗) + `WithColorPickerDisabledFormat`、`WithColorPickerAlpha(on bool)`(拍板: 开启后值恒 8 位 `#rrggbbaa`, 关闭恒 6 位; 另提供 `Alpha() int` 0~255) + 棋盘格底透明度条 + 百分比输入、`ColorPickerPresetGroup` + `WithColorPickerPresetGroups`(组头折叠, 动态高度 `resize` + `Relocate`)、`WithColorPickerHideText`(紧凑触发区默认宽 64, 弹层仍 232)、`WithColorPickerSide` / `Align` / `SideOffset`、`Focus` / `Blur` / `OnFocus` / `OnBlur` + 构造选项、SV / 色相条 / 透明度条 / 预设 Tab 站点与窗口级键盘分派; 补 `colorpicker_test.go` 与 demo 表单5「颜色选择器 · 扩展」卡。
4. 其余按 12.3 不搬(CP8 / CP17 / CP18 / CP19 等)。每批落地后: 更新本表状态 → `已落地`, 完成记录进 [CHANGELOG.md](CHANGELOG.md); 不写日期。

### 12.8 实现前探针验证

- **批次 A 既有边界复核(验收时对照, 无代码改动)**:
  - 值: `WithColorPickerValue` 接受 `#rgb` / `#rrggbb` 并规整为小写; `SetValue` 同值早退、异值重绘、空串清空到占位符; 程序化 `SetValue` 不触发 `OnChange`。
  - 拖动: SV 按下拖出元素仍连续取色(`SetCapture`), 松手释放; 色相条拖出两端不折返(夹 `[0, w-1]`); 拖到纯黑后再开面板色相不丢(`lastSynced`)。
  - 预设 / Hex: 点预设当前环切换、面板不关; Hex 输入有效 3 / 6 位应用并回调, 回写不触发二次回调(`syncing`), 非法输入不应用。
  - 弹层: 下方起始 + 6、底部空间不足翻上方、夹进工作区; 点外部 / Esc(焦点回触发区)/ 宿主滚轮关闭; 开着时点触发区先关且不立刻重开; 面板内点击 / 拖动不关层。
  - 禁用: `Enable(false)` 后点击不开层、`Open()` 无效、触发区 50% 预混(暗色不发亮灰)。
  - 主题 / 焦点: 切主题触发区与正挂着的面板实时换色; Tab 可达触发区、Enter / Space 开合、focus-visible 环仅键盘焦点显示。
- **批次 B 实测(已落地)**: 单测 `TestColorPickerChangeComplete`(拖动多次 `OnChange` + 松手一次完成、同色拖动不回调完成事件、重复 `endDrag` 不再回调、`SetValue` 不触发)、`TestColorPickerClear`(回调顺序 `OnChange("")` → `OnClear`、清空后 `Value()` / `lastSynced` 归位、空值重复清不回调、`WithColorPickerClear()` / `(false)` / `(true)`、`SetValue("")` 不回调)、`TestColorPickerClearGeometry`(32→24 / 28→20 / 24→16 按钮边长、清除钮矩形 `{202,4,226,28}` 与 `{206,4,226,24}`, 靠右贴边距 6)、`TestColorPickerDisabledAndField`(禁用 / 级联禁用 / invalid 不级联、`FieldValue`、nil 接收者安全)、`TestColorPickerOptions`(Size / Disabled / DefaultOpen / OnOpenChange 装配, 禁用时 `Open` 早退不回调); 实机 demo 表单5 对照示例(150% DPI): 悬停有值触发区右侧箭头变 ×、悬停 × 出现 `Muted` 幽灵底、点 × 清空到占位符且不展开弹层、状态变「(未选)」、预设点击后「完成回调: #3b82f6」、弹层打开时触发区也显示 ×、sm 28 触发区明显矮一档且 × 缩到 20×20、`WithColorPickerDisabled()` 初始 50% 预混且不可开层、点「切换禁用」`SetDisabled(false)` 恢复后可开层、Field 必填空值校验报「请选择颜色」且未通过、选色后校验通过并显示「校验: 通过(#ef4444)」、靠窗口底部的 Field 取色器弹层自动翻到触发区上方; 色块边框 150% DPI `PrintWindow` 取色(亮 / 暗主题)确认左右 944 / 967、上下 480 / 503 各 1 物理像素边框, 色芯 22×22 居中, 四角只剩灰/白与蓝/灰抗锯齿, 无填充色外溢(DESIGN 241)。
- **批次 C 实测(已落地)**: 单测 `TestColorPickerSliderFraction`(滑条端点映射 0→0、w-1→1、越界夹取、w≤1 安全)、`TestColorPickerPopupGeometry` 更新为默认 296×344 / 开启透明度 354; 实机补充验证: 面板布局对齐 antd(272×156 圆角 6 的 SV 色卡、8px 窄圆角胶囊色相 / 透明度条、44×44 圆角预览块、无边框格式下拉、底部输入行 "HEX⌄ + 输入框 + 100 %"); 透明度条拖到最右与点击最右边缘值变 `#8b5cf6ff`、百分比输入框(宽 68)显示完整 `100 %` 不再截断、输入 `100` 值变 `ff`; 47% / 80% 时预览块与触发区色块显示棋盘格 + 半透明当前色, 非透明度分组预设面板色相条右侧同样显示当前红色预览块; 单测 `TestColorPickerHexNormalize`(3 / 4 / 6 / 8 位规整与解析、非法返回空)、`TestColorPickerAlpha`(开关两种值格式、`SetValue` 8 位 / `Alpha()`、`setAlpha` 回调与松手完成事件)、`TestColorPickerFormat`(默认 HEX / 格式名 / 切换回调只真变化触发 / 非法回落 / `SetFormat` 不回调 / 锁定选项)、`TestColorPickerPresetGroups`(规整 / `DefaultOpen` / 折叠重算高度 / 可见圆点 / 与扁平预设二选一 / 圆点命中)、`TestColorPickerPopupGeometry`(默认 232×298、开启透明度 +42、显式宽、定位 / 紧凑 / 焦点选项与 nil 安全); 实机 demo 表单5「颜色选择器 · 扩展」卡(150% DPI): 透明度触发区显示 8 位 `#8b5cf6cc`、面板棋盘格底透明度条 + `80 %` 输入, 点条到 53% 值变 `#8b5cf687`、输入 `25` 值变 `#8b5cf640`, 格式下拉切换 HEX/RGB/HSB(菜单悬停 / 对勾 / 当前项, 点面板其它区域收起), RGB 三框 `139/92/246`、HSB 三框 `258/63/96`、HSB 改 H=120 值变 `#5bf55bff`, 分组预设 `SideTop + AlignEnd + SideOffset 8` 面板贴触发区右缘上方、点「中性色」组头展开并向上长高、点圆点选中 `#404040`, 键盘 Tab 依次聚焦 SV / 色相 / 预设 / 输入框(焦点环可见), 预设 ←→ + Enter 选中 `#eab308`, 点击 SV 后方向键微调生效且焦点不被方向键抢走, 紧凑触发区仅色块宽 64、弹层仍 232、悬停右侧 chevron 位出现幽灵 × 且点击清空、`Focus()` / `Blur()` 与 `OnFocus` / `OnBlur` 状态 Label 同步、Esc 关闭并把焦点还给触发区。

### 12.9 验收要点

- 批次 A: 12.8 复核项全部通过且不回归现有 `ColorPicker` 行为; `go test ./...` / `go vet ./...` 全绿(无组件改动时也应保持全绿)。
- 批次 B(已落地): `OnChangeComplete` / 清除 / `OnOpenChange` / `DefaultOpen` / `Size` / `Disabled` / `FieldValue` / `SetFieldState` 语义符合 12.2 与 12.8; demo 表单5 颜色选择器卡已补对照示例(完成事件状态、清除钮、sm 尺寸、禁用 API、Field 必填); 单测 `colorpicker_test.go` 已补齐; `registry.json` 的 `color-picker` 闭包补 `select_model.go` 后逐组件安装编译通过。
- 批次 C(已落地): 已拍板值格式 —— 开启透明度后值恒 8 位 `#rrggbbaa`, 关闭恒 6 位 `#rrggbb`, 另提供 `Alpha() int`(0~255); 按 12.8 全部验证通过; 不回归批次 A / B 行为; 单测与 demo 对照示例补齐; 面板键盘方向键不被框架当焦点切换抢走(窗口级分派, DESIGN 152).
- 边界口径: 渐变色 / Color 对象 / `panelRender` / `classNames` / `styles` / 语义 DOM / `children` 任意触发器 / `showText` 函数式文本 / 预设 ReactNode 组标题与 key / hover 触发 / 箭头均不做(12.3), 结论与 12.2 一致.
- 回归与分发: 改动 `colorpicker.go` / `colorpicker_test.go` / `demo/form5page.go` / `registry.json`(`color-picker` 闭包新增共用助手 `d2dfill.go`, 用于 SV 圆角四角盖底色), 临时项目 `add color-picker` 与 `add --all` 后 `go build ./ui` 均通过; 150% DPI 实机验证; 纯装饰元素无原生焦点框(见 DESIGN 210).

## 十三、Transfer

### 13.1 结论

antd Transfer 的价值在**双栏穿梭的选择语义**: 受控目标键 + 左右拆分、行点击/全选三态/半选、单向模式、双栏独立搜索过滤、跨栏移动回调(方向 + 移动键)、分页、禁用与校验; 视觉全部不搬(antd 蓝框、40/32 行高、列表容器样式、删除图标样式、分页样式)。本库新建 `transfer`(自绘单元素 + 两个原生 Edit 承载搜索框, 视觉按 shadcn 的 Card/Checkbox/Input/Button 口径), 已落地核心: 双栏列表 + 行点击选中 + 全选三态 + 移动按钮 + 禁用 + 标题/计数/空态 + `OnChange` / `OnSelectChange` + 程序化 `SetTargetKeys` / `SetSelectedKeys`; 扩展已落地: 双栏独立搜索(`WithTransferSearch` + `WithTransferFilter` + `OnSearch`)、单向模式(`WithTransferOneWay`: 右栏行尾移除钮、只留右移按钮)、分页(`WithTransferPagination`, 每栏页脚简单分页器)、校验态(`WithTransferInvalid` / `SetInvalid`)与 Field 集成、键盘(Tab 站点 + 方向键/空格/Enter/Ctrl+A + Shift 区间点击)、滚轮滚动与自绘滚动条。明确不做: 自定义渲染(`render` / `children` 自定义列表 / `footer`)、自定义操作按钮文案(`operations` / `actions`)、`selectAllLabels` / `selectionsIcon`、`classNames` / `styles` / 语义 DOM、`rowKey` 函数、`onScroll` 的 React 事件对象、warning 状态。

### 13.2 特性汲取表

| 编号 | 特性 | antd 语义 | 本库处理 | 优先级 | 状态 |
|---|---|---|---|---|---|
| TR1 | 双栏穿梭核心 | `dataSource` 按 `targetKeys` 拆成左(source)与右(target)两栏; 左栏按 dataSource 顺序, 右栏按 targetKeys 顺序(不在 dataSource 里的 targetKeys 忽略); 行点击切换勾选; 空态显示"暂无数据" | 已落地: `TransferItem{Key, Label, Disabled}`; `NewTransfer` 自绘单元素; 左栏 = items 中不在 targetKeys 的项(保持 items 顺序), 右栏 = targetKeys 顺序映射到 items(缺失键跳过); 行任意位置点击切换勾选(禁用行不响应); 每栏空列表在列表区居中画"暂无数据"(`WithTransferNotFound` 可改) | P0 | 已落地 |
| TR2 | 目标键与 `onChange` | 右移 `newTargetKeys = moveKeys.concat(targetKeys)`(新移入前置); 左移 `targetKeys.filter(k => !moveKeys.has(k))`; 回调 `onChange(targetKeys, direction, moveKeys)`, 禁用项不参与移动 | 已落地: `WithTransferTargetKeys(keys)` / `TargetKeys()` / `SetTargetKeys(keys)`(程序化不回调); 移动过滤禁用项, 无可移动项时按钮禁用且不回调; 右移前置、左移剔除, 方向用 `TransferDirection`(`TransferLeft` / `TransferRight`, `String()` 返回 "left"/"right"); `OnChange(func(targetKeys []string, dir TransferDirection, moveKeys []string))` 在选中清空与 `OnSelectChange` 之后触发 | P0 | 已落地 |
| TR3 | 选中态与 `onSelectChange` | `selectedKeys` 按左右栏自动拆成 `sourceSelectedKeys` / `targetSelectedKeys`; 选中项变化回调 `onSelectChange(source, target)`; 选中不因搜索过滤而丢失 | 已落地: 内部维护左右选中集合(只保留当前栏存在且未禁用的键); `SourceSelectedKeys()` / `TargetSelectedKeys()` / `SetSelectedKeys(source, target)`(程序化不回调, 禁用键忽略); `OnSelectChange(func(sourceSelected, targetSelected []string))` 只在用户交互(行点击 / 全选 / 移动清空选中 / 移除清空选中)且集合变化时回调, 顺序恒为源在前、目标在后; 过滤只影响可见行, 选中保留; 程序化 `SetTargetKeys` / `SetItems` 后按新栏成员收敛选中集合 | P0 | 已落地 |
| TR4 | 全选与半选 | `showSelectAll` 默认开; 表头复选框三态(全选 / 半选 / 未选)只统计**当前过滤后可见且未禁用**的项; 点全选勾选全部可用可见项、再点取消它们(不动隐藏/过滤掉的选中项); 没有可用可见项时复选框禁用 | 已落地: `WithTransferShowSelectAll(on)` 默认 true(单向模式右栏无全选); 三态 = 可见可用项全选中 → 全选、部分选中 → 半选减号、否则未选; 点击全选合并/剔除可见可用项(保留被过滤隐藏项的选中); 无可用可见项或整体禁用时复选框置灰不响应; 状态变化回调 `OnSelectChange` | P0 | 已落地 |
| TR5 | 双栏搜索 | `showSearch`(bool 或 `{placeholder, defaultValue}`)启用两侧独立搜索框; `filterOption(inputValue, option, direction)` 自定义匹配; `onSearch(direction, value)` 在输入 / 清空时通知; 过滤只影响显示, 不清选中; 空输入显示全部 | 已落地: `WithTransferSearch(on ...bool)`(不传默认开启)、`WithTransferSearchPlaceholder(s)`(默认"请输入搜索内容")、`WithTransferFilter(fn func(input string, item TransferItem, dir TransferDirection) bool)`、`OnSearch(func(dir TransferDirection, value string))`; 默认匹配为 Label 不区分大小写包含(去首尾空白; 空输入不过滤、不调用自定义 filter); 每侧独立搜索词与原生 Edit(透明底, 画在自绘搜索框里), 输入即过滤并把该侧页码/滚动归位、重置 Shift 锚点; 搜索框内 Esc 清空并触发 `OnSearch(dir, "")`; `SearchValue(dir)` / `SetSearchValue(dir, s)` 程序化读写不触发 `OnSearch`; 过滤到 0 条显示空态 | P1 | 已落地 |
| TR6 | 操作按钮 | 中间操作栏两个按钮(默认 `>` 上、`<` 下, `operations` / `actions` 可改文案或自定义元素); 左侧有可用选中项才可右移, 右侧有可用选中项才可左移 | 已落地: 操作列垂直居中两个 32×32 图标按钮(上 ChevronRight 右移、下 ChevronLeft 左移, 间距 8, outline 口径: 底 Background + 1px Input 边框 + 悬停 bg-muted); 仅在对应侧存在**选中且未禁用**项且整体未禁用时可点, 否则 50% 预混置灰不响应; 点击移动后清空该侧选中(回调顺序: 清选中 → `OnSelectChange` → `OnChange`); 自定义文案/自定义元素不搬(见 13.3) | P0 | 已落地 |
| TR7 | 单向模式 `oneWay` | 右侧列表改为"移除"形态: 行尾移除按钮、无复选框/无全选; 操作栏只保留右移按钮; 点移除把该项移回源栏, `onChange(targetKeys, 'left', [key])` | 已落地: `WithTransferOneWay()`; 右栏行无复选框、行点击不选中, 行尾 24×24 幽灵移除钮(14px X, 悬停 Muted 圆角底; 单项禁用或整体禁用时不响应), 标签右缘让出移除钮位置; 右栏表头无全选框; 操作列只画右移按钮且垂直居中; 点移除清空右栏选中(有选中时回调 `OnSelectChange`), 再回调 `OnChange(newTargetKeys, TransferLeft, []string{key})` | P1 | 已落地 |
| TR8 | 分页 | `pagination`(bool 或 `{pageSize, simple, ...}`)给两栏加简单分页(默认 10 条/页); 过滤后页码夹取; 自定义渲染列表时无效 | 已落地: `WithTransferPagination(pageSize ...int)`(不传 = 10; 传 ≤0 关闭; 1 起夹取); 每栏独立页码, 列表只渲染当前页切片; 搜索/数据变化把页码夹回 `[1, 页数]`, 搜索变化归到第 1 页; 页脚高 28: 居中 24×24 ghost 前后翻页钮(边界禁用 50% 预混, 悬停 Muted)+ "当前/总页" 12px muted 文本; 翻页重置滚动与 Shift 锚点; 表头全选仍作用于**全部过滤结果**(不搬 antd 分页时的"全选当页 / 反选当页"下拉菜单, 见 13.3) | P2 | 已落地 |
| TR9 | 禁用 | 整体 `disabled` 禁用全部交互; `item.disabled` 单项禁用(不可选、不可移动、不参与全选, 仍显示) | 已落地: `WithTransferDisabled()` / `SetDisabled(bool)` / `Disabled()`; 整体禁用时所有绘制图层按 50% 与宿主底预混、清除悬停/按下/键盘焦点、两个搜索 Edit 一并 `Enable(false)` 并改禁用字色; 单项禁用行文字/复选框/移除钮 50% 预混, 不可点击/不可选/不可移动/不参与全选统计; 程序化 `SetTargetKeys` / `SetSelectedKeys` 仍生效(选中集合会剔除禁用键) | P0 | 已落地 |
| TR10 | 校验态与 Field 集成 | `status`: `error` / `warning` 给组件加校验边框; `Form.Item` 不直接受控(需要包装), 文档未把它当标准表单控件 | 已落地(只取 error): `WithTransferInvalid()` / `SetInvalid(bool)` / `Invalid()` 把两栏边框换成 `Destructive`(暗色 alpha 128); warning 不做(shadcn 只有 destructive); Field 集成: `FieldValue()` 返回 targetKeys 用 "," 连接, `SetFieldState(invalid, disabled)` 级联校验/禁用, `FieldDisabled()` 返回 `Disabled()` | P1 | 已落地 |
| TR11 | 键盘与焦点 | antd 走原生控件 Tab 顺序(复选框 / 搜索框 / 按钮), 空格勾选, Shift+点击区间选择 | 已落地(单元素自绘的等价键盘模型): 根元素登记 Tab 站点(`EnableFocus` + `EnableSwitchFocus` + `AttachWindow(h, true)`), 键盘挂**窗口级** KeyDown 按 `XWnd_GetFocusEle == 根句柄` 分派(同 DESIGN 第八节 152); ↑↓ 在当前栏可见行间移动聚焦行(跳过禁用), Home/End 首尾, ←→ 切换聚焦栏(左/右), Space 切换聚焦行勾选, Enter 把当前栏选中项移到对侧(单向模式右栏无效), Ctrl+A 全选当前栏可见可用项, PageUp/PageDown 翻页滚动; 键盘焦点环只画在当前聚焦行(内缩 1px Ring 描边, `FocusedByKeyboard` 才画); 鼠标点击行同时把焦点给根元素; 搜索框是原生 Edit, Tab 可达、可输入、Esc 清空; Shift+点击行在过滤后的可见列表内做区间选择(以该次点击的新勾选态勾选/取消区间内全部可用项), 搜索 / 全选 / 移动 / 程序化改值后重置锚点 | P1 | 已落地 |
| TR12 | 滚动与列表高度 | 列表高 `listHeight`(默认 200), 内容超出滚动; `onScroll(direction, event)` 回调 | 已落地: `WithTransferHeight(h)` / 构造 `cy` 默认 320 高(宽铺满父级, cx=0 = Fill); 每栏列表视口 = 栏内扣除标题/搜索/分页后的剩余高度, 行高 32; 鼠标滚轮按光标所在栏滚动 3 行(先把 `XE_MOUSEWHEEL` 的屏幕物理 `pPt` 换算成元素内逻辑坐标, 见 DESIGN 第八节 247; 滚到边界 / 内容不足时沿父链手动转发给外层 `XC_LAYOUT_FRAME` / `XC_SCROLLVIEW` 滚动一档, 否则指针停在组件上整个页面滚不动, 见第八节 246), 键盘移动自动把聚焦行滚入视口; 内容超出时列表右侧画 6px 圆角滑块(可拖拽: 命中区贴列表右缘 10px, 悬停 / 拖动加深, 点轨道把滑块中心跳到点击处并 `SetCapture` 拖出元素继续); `onScroll` 的 React 事件对象不搬 | P1 | 已落地 |
| TR13 | 自定义渲染 | `render(record)` 自定义行; `children` render props 完全接管列表; `footer(props, {direction})` 自定义底部 | 不做: Go 侧行固定为"复选框 + 文本 + 单向移除钮", 不开放任意节点渲染与 render prop; 复杂行内容(多列/图标/状态)用 `data-table` / `tree` 组合, 或自行用现有控件拼双栏; `footer` 自定义内容不搬(分页页脚固定) | P2 | 不做 |
| TR14 | 标题 / 计数 / 文案本地化 | `titles` 左右标题; `locale`: `itemUnit` / `itemsUnit` / `searchPlaceholder` / `notFoundContent`; 计数格式 `selected/total unit` 或 `total unit` | 已落地: `WithTransferTitles(left, right)`(默认 "源列表" / "目标列表"); `WithTransferItemUnit(itemUnit, itemsUnit)`(默认 "项" / "项", total ≤ 1 用 itemUnit, 否则 itemsUnit); `WithTransferSearchPlaceholder`(默认 "请输入搜索内容"); `WithTransferNotFound`(默认 "暂无数据"); 表头右侧计数 12px muted 右对齐: 该栏可见可用选中数 > 0 时 `选中/总数 单位`, 否则 `总数 单位`; 只认字符串文案, 不搬 ReactNode | P0 | 已落地 |
| TR15 | 自定义操作按钮 / 全选标签 / 选择图标 | `operations` / `actions`(文案或 ReactNode 数组), `selectAllLabels`(每栏全选标题), `selectionsIcon`(分页时全选下拉图标) | 不做: 操作按钮固定为图标钮(避免文案长短改变中栏几何); 表头固定"复选框 + 标题 + 计数"; 分页时表头仍用全选复选框, 不搬下拉菜单与自定义图标 | P2 | 不做 |
| TR16 | 受控语义 | 文档注明 Transfer **只支持受控使用**: 外部持有 `targetKeys` / `selectedKeys`, `onChange` 后由外部回写; `selectedKeys` 为单数组按所在栏拆分 | 已落地(本库控件统一口径): 组件内部持有 targetKeys / 选中集合, 用户交互后先更新内部状态再回调; 外部同步用 `SetTargetKeys` / `SetSelectedKeys`(程序化不回调); `SetItems` 后 targetKeys 保持原样(右栏只显示 items 里存在的键), 选中集合按左右栏存在且未禁用收敛; 回调只给 `[]string` 副本(调用方修改不影响内部) | P0 | 已落地 |
| TR17 | 样式钩子与语义 DOM | `classNames` / `styles` 按语义结构定制, Semantic DOM 18 个部位, `rowKey` 函数, `listStyle` / `operationStyle`, `id` / `name` | 不做: 外观统一走主题令牌, 无 DOM 语义类/行内样式钩子; 数据模型自带 `Key` 字段, 不需要 `rowKey` 函数; 列表容器样式/操作栏样式由组件固定几何决定 | P2 | 不做 |

### 13.3 不搬

- **antd 视觉与 token**: `#e6f4ff` 选中底、蓝色表头/复选框/操作钮、40/32 行高与 180/250 列表宽、antd 简单分页样式、antd 删除图标样式 —— 全换成 shadcn 令牌与现有自绘几何(两栏 = Card 底 + 1px Border + RadiusLg; 行 = 32 高 + RadiusSm; 复选框同 Checkbox 组件; 搜索框同 Input; 操作钮同 outline icon Button; 分页同 ghost icon Button)。
- **自定义渲染 `render` / `children` / `footer`**: Go 侧不开放任意节点行渲染、render props 自定义列表与自定义页脚; 复杂行内容用 `data-table` / `tree` 或自行组合。
- **自定义操作按钮 `operations` / `actions`**: 操作列固定 32 宽图标钮(ChevronRight / ChevronLeft), 不接受文字或自定义元素; 需要自定义动作在组件外自己放按钮。
- **`selectAllLabels` / `selectionsIcon` 与分页时的全选下拉**: 表头固定"复选框 + 标题 + 计数"; 分页时仍用三态全选复选框(作用于全部过滤结果), 不搬"全选当页 / 反选当页"下拉菜单。
- **`classNames` / `styles` / Semantic DOM / `listStyle` / `operationStyle` / `id` / `name`**: React/DOM 形态与样式钩子, Go 侧不引入等价物。
- **`rowKey` 函数**: 数据模型 `TransferItem.Key` 必填, 不需要从记录取键的函数。
- **`onScroll(direction, event)`**: React 合成事件对象无对应物; 滚动本身已内置(滚轮 / 键盘滚入 / 自绘滑块)。
- **`status: "warning"`**: shadcn 只有 destructive(`aria-invalid`), 只取 error → `invalid`。
- **antd `render` 对象形态返回值 `{label, value}`**: 不开放自定义渲染, 无此语义。
- **`destroyOnHidden` 一类开关**: 组件常驻单元素, 无弹层可销毁。

### 13.4 shadcn 映射

```
┌─ 源列表 ─────────────────┐  ┌──┐  ┌─ 目标列表 ─────────────────┐
│ ☑ 源列表          2/11 项 │  │ › │  │ ☐ 目标列表          9 项   │
│ ┌──────────────────────┐ │  │ ‹ │  │ ┌──────────────────────┐ │
│ │ 🔍 请输入搜索内容      │ │  └──┘  │ │ 🔍 请输入搜索内容      │ │
│ └──────────────────────┘ │        │ └──────────────────────┘ │
│ ☑ content1               │        │ ☐ content2               │
│ ☐ content2               │        │ ☐ content3               │
│ …                        │        │ …                        │
│          ‹ 1/3 ›         │        │          ‹ 1/2 ›         │
└──────────────────────────┘        └──────────────────────────┘
```

| 部位 | 规格 |
|---|---|
| 根 / 布局 | 自绘单元素 + 两个原生 Edit(搜索框); 默认高 320(`WithTransferHeight` / 构造 `cy`), 宽铺满(构造 `cx=0` 用 Fill); 两栏等宽, 中栏 32 宽操作列, 栏与操作列间距 12; 所有颜色实时取 `xui.Current()` |
| 栏容器 | 圆角 `RadiusLg`、底 `Card`、1px `Border` 描边(绘制矩形内缩 1px 防贴边被裁); 校验失败换 `Destructive`(暗色 alpha 128); 内边距 8 |
| 标题行 | 高 32; 左侧 16×16 三态复选框(对齐行复选框 x = 栏内左+8; 未选/半选减号/选中勾, 禁用 50% 预混; 暗色未选叠 `input/30`), 间距 8, 标题 14px `Foreground`; 右侧计数 12px `MutedForeground` 右对齐(`选中/总数 单位` 或 `总数 单位`, 单位按 itemUnit/itemsUnit) |
| 搜索框 | 高 28, 圆角 `RadiusMd`, 底 `Background` + 1px `Input` 边框; 左右在表头复选框 / 计数对齐(内缩 8px)基础上再各外扩 2px; 左 8px 处 Search 图标 14 `MutedForeground` + 6 间距 + 透明原生 Edit(14px, 文本 `Foreground`, 占位符 `MutedForeground`, 插入符 `Primary`); 聚焦时 3px `Ring`/50 环带 + 边框 `Ring`; 每栏独立搜索词, Esc 清空 |
| 列表行 | 高 32, 圆角 `RadiusSm`; 悬停 `Accent`(150ms `xui.HoverItem` 过渡), 选中 `Muted`; 行内左右 8: 16×16 复选框(圆角 4, 未选亮色透明 / 暗色叠 `input/30` + `Input` 边框, 选中 `Primary` 底 + `PrimaryForeground` 勾/减号, 禁用各层 50% 预混) + 8 间距 + 14px 文本(NoWrap + 超宽省略号, CJK 用 `textVDy` 光学对齐); 单项禁用文字 `MutedForeground`/50% 预混; 键盘聚焦行内缩 1px `Ring` 描边(仅 `FocusedByKeyboard`) |
| 单向目标行 | 无复选框, 行尾 24×24 幽灵移除钮(14px X, 悬停 `Muted` 圆角底, 单项/整体禁用不响应); 标签右缘让出 28; 行点击不选中 |
| 空态 | 列表区垂直水平居中 14px `MutedForeground` 文本(默认"暂无数据") |
| 滚动条 | 内容超出列表视口时, 列表右缘 6px 宽圆角滑块(`Foreground` 淡色, 亮 45% / 暗 22%, 悬停 / 拖动加深到 61% / 35%); 可拖拽(命中区贴右缘 10px, 点轨道把滑块中心跳到点击处并开始拖, `SetCapture` 拖出元素继续); 滚轮每格 3 行, 键盘移动自动滚入 |
| 操作列 | 垂直居中两个 32×32 图标钮(上 ChevronRight 右移、下 ChevronLeft 左移, 间距 8): 圆角 `RadiusMd`、底 `Background`、1px `Input` 边框、图标 16 `Foreground`、悬停 `Muted`; 不可用 / 整体禁用时各层 50% 与 `Background` 预混; 单向模式只留右移钮 |
| 分页页脚 | 开启分页时列表下方留 4 间距 + 28 高页脚: 居中 24×24 ghost 前后钮(ChevronLeft/Right 14, 边界禁用 50% 预混, 悬停 `Muted`)+ "当前/总页" 12px `MutedForeground` |
| 焦点 / 禁用 | 整体禁用: 所有图层与宿主底预混 50%, 清空悬停/按下/焦点, 两个 Edit 一并禁用; 根元素一个 Tab 站点, 键盘焦点环画在聚焦行(1px `Ring` 内缩); 搜索框原生 Edit 保留自身焦点与输入; 无纯装饰子元素需要关焦点三件套(单元素自绘) |

### 13.5 建议 API

```go
// transfer.go(新建)
type TransferItem struct {
    Key      string // 唯一键(对应 antd key / rowKey)
    Label    string // 显示文字
    Disabled bool   // 单项禁用(不可选 / 不可移动 / 不参与全选)
}

type TransferDirection int

const (
    TransferLeft  TransferDirection = iota // 源列表(左)
    TransferRight                          // 目标列表(右)
)

func (d TransferDirection) String() string // "left" / "right"

type TransferOption func(*Transfer)

// 数据 / 值
WithTransferItems(items []TransferItem)
WithTransferTargetKeys(keys []string)

// 文案
WithTransferTitles(left, right string)            // 默认 源列表 / 目标列表
WithTransferItemUnit(itemUnit, itemsUnit string)  // 默认 项 / 项
WithTransferNotFound(text string)                 // 默认 暂无数据
WithTransferSearchPlaceholder(s string)           // 默认 请输入搜索内容

// 行为
WithTransferSearch(on ...bool)                    // 启用双栏搜索(不传默认开)
WithTransferFilter(fn func(input string, item TransferItem, dir TransferDirection) bool)
WithTransferOneWay()                              // 单向模式
WithTransferPagination(pageSize ...int)           // 不传 = 10; 传 0 关闭
WithTransferShowSelectAll(on bool)                // 默认 true
WithTransferHeight(h int32)                       // 默认 320
WithTransferDisabled()
WithTransferInvalid()

// 回调
WithTransferOnChange(fn func(targetKeys []string, dir TransferDirection, moveKeys []string))
WithTransferOnSelectChange(fn func(sourceSelected, targetSelected []string))
WithTransferOnSearch(fn func(dir TransferDirection, value string))

func NewTransfer(x, y, cx, cy int32, hParent int, opts ...TransferOption) *Transfer

Transfer:
  Items() []TransferItem / SetItems(items []TransferItem) *Transfer
  TargetKeys() []string / SetTargetKeys(keys []string) *Transfer // 程序化不回调
  SourceSelectedKeys() []string / TargetSelectedKeys() []string
  SetSelectedKeys(source, target []string) *Transfer // 程序化不回调
  SearchValue(dir TransferDirection) string
  SetSearchValue(dir TransferDirection, s string) *Transfer // 程序化不回调 OnSearch
  SetDisabled(v bool) *Transfer / Disabled() bool
  SetInvalid(v bool) *Transfer / Invalid() bool
  OnChange(fn func(targetKeys []string, dir TransferDirection, moveKeys []string)) *Transfer
  OnSelectChange(fn func(sourceSelected, targetSelected []string)) *Transfer
  OnSearch(fn func(dir TransferDirection, value string)) *Transfer
  FieldValue() string                   // FieldValueProvider: targetKeys 用 "," 连接
  SetFieldState(invalid, disabled bool) // FieldControl: 级联校验 / 禁用
  FieldDisabled() bool
  // 继承 widget.Element: Enable(bool) / SetFocus() 等
```

### 13.6 交互与键盘

- **拆分与移动**: 左栏 = items 中不在 targetKeys 的项(按 items 顺序), 右栏 = targetKeys 顺序映射到 items(缺失键跳过); 右移 `newTargetKeys = moveKeys + targetKeys`(前置), 左移 `newTargetKeys = targetKeys` 剔除 moveKeys; `moveKeys` 过滤掉禁用项, 无可移动项时操作钮禁用且不回调; 移动后清空该侧选中, 回调顺序固定为 **清选中 → `OnSelectChange(source, target)` → `OnChange(newTargetKeys, dir, moveKeys)`**; 回调参数都是副本。
- **行点击 / 选中**: 普通两栏点击行任意位置切换该行勾选(禁用行不响应, 单选? 不是单选: 每行独立勾选, 不互斥); 点击同时把焦点交给根元素(不画键盘焦点环, `NotePointerPress`); Shift+点击在过滤后的可见列表内做区间选择: 以点击行的新勾选态, 把锚点与当前行之间(含两端)的可用项全部勾选或取消, 锚点随普通点击更新, 搜索/全选/移动/程序化改值后失效; 单向模式右栏行点击不选中, 只响应行尾移除钮; 选中集合只保留当前栏存在且未禁用的键; `OnSelectChange` 只在用户交互导致集合变化时触发(源在前、目标在后)。
- **全选三态**: 按当前过滤后的可见项计算: 可见可用项全部已选 → 全选(勾), 部分已选 → 半选(减号), 否则未选; 无可用可见项(空/全禁用)或整体禁用时复选框禁用; 点击时全选态 → 取消全部可见可用项, 否则 → 勾选全部可见可用项, 不动被过滤隐藏的选中项; 变化后触发 `OnSelectChange`。
- **搜索**: 每栏独立 Edit(原生输入法/选区), 输入即过滤并回调 `OnSearch(dir, value)`; 默认匹配 Label 不区分大小写包含(去首尾空白, 空输入显示全部且不调用自定义 filter); 过滤只改可见行, 选中保留, 页码夹取并回到第 1 页, 滚动归顶, Shift 锚点重置; Esc 清空并回调 `OnSearch(dir, "")`; 程序化 `SetSearchValue` 只更新显示不回调; 搜索框聚焦时自绘 3px Ring/50 环带。
- **单向**: 右栏无复选框/无全选, 行尾移除钮点击: 清空右栏选中(有选中时先回调 `OnSelectChange`) → `OnChange(newTargetKeys, TransferLeft, []string{key})`; 操作列只画右移钮; 右栏行点击不选中。
- **分页**: 每栏独立页码(1 起), 列表只渲染当前页切片; 可见总数变化时把页码夹回有效范围, 搜索变化归第 1 页; 页脚前后钮在边界禁用, 翻页重置滚动与 Shift 锚点; 表头全选仍作用于全部过滤结果(不搬分页下拉); 无自定义页脚。
- **禁用 / 校验 / Field**: 整体禁用(`WithTransferDisabled` / `SetDisabled`)时所有图层 50% 预混、不可点击/不可滚动列表交互(滚轮仍可滚)、不进 Tab(根元素 `EnableFocus(false)` + Edit 禁用), 清空悬停/按下/键盘焦点; `Disabled()` 返回内部禁用位; `WithTransferInvalid` / `SetInvalid` 把两栏边框换 `Destructive`(暗色 alpha 128), 只取 error 状态, 不做 warning; `SetFieldState(invalid, disabled)` 直接级联两项, `FieldValue()` 返回 targetKeys 用 "," 连接, `FieldDisabled()` 返回 `Disabled()`。
- **键盘 / 焦点**: 根元素是唯一 Tab 站点(`EnableFocus` + `EnableSwitchFocus` + `AttachWindow(h, true)`), 键盘挂**窗口级** KeyDown 按 `XWnd_GetFocusEle == 根句柄` 分派(开了 `EnableSwitchFocus` 后框架会先抢方向键, 同 DESIGN 第八节 152); `↑↓` 在当前聚焦栏的可见行间移动(跳过禁用), `Home/End` 首尾, `←→` 切换聚焦栏(左/右, 各栏记忆聚焦下标), `Space` 切换聚焦行勾选(禁用行/单向右栏无效), `Enter` 把当前栏选中项移到对侧(单向模式右栏无效), `Ctrl+A` 全选当前栏可见可用项, `PageUp/PageDown` 上下翻一屏并同步滚动; 聚焦行超出视口时自动滚入; 焦点环只在 `FocusedByKeyboard()` 时画在当前聚焦行(内缩 1px `Ring`); 搜索框是原生 Edit, Tab 可达、输入法正常、Esc 清空; 鼠标点击行/全选/操作钮同时把焦点给根元素。
- **滚动**: 列表视口 = 栏内扣除标题/搜索/页脚后的剩余高度; 鼠标滚轮按光标所在栏滚动 3 行(`AddEvent_MouseWheel` 的 `pPt` 是屏幕物理坐标, 先换算成元素内逻辑坐标再命中, 见 DESIGN 第八节 247; 滚到边界 / 内容不足时转发外层滚动容器); 内容超出时右侧画 6px 圆角滑块, 可拖拽滑块 / 点击轨道(命中区 10px, `SetCapture` 拖出元素继续, 悬停 / 拖动加深); 键盘移动聚焦行自动滚入; 过滤 / 翻页 / 程序化数据变化后滚动夹回范围。
- **主题**: 所有颜色在 paint 回调里实时取 `xui.Current()`; 两个搜索 Edit 的原生字色/占位色/插入符色经 `OnThemeChangeFor(根句柄)` 同步(见 DESIGN 3.3), 切主题时搜索框文字与自绘部分一起更新。
- **边界**: `cx=0` 宽铺满父级, `cy=0` 用默认高 320; 宽不足时两栏按 `(宽-2*12-32)/2` 收缩并夹最小宽; items 空 / 过滤无结果 → 两栏各自空态; targetKeys 含不存在于 items 的键 → 右栏忽略该键(内部 targetKeys 保留); 回调参数均为副本; 程序化 SetItems / SetTargetKeys / SetSelectedKeys / SetSearchValue 不触发任何回调。

### 13.7 落地批次

1. **批次 A(P0, 已落地)** — TR1 / TR2 / TR3 / TR4 / TR6 / TR9 / TR14 / TR16: `transfer.go` 自绘单元素(两栏 Card + 标题行三态全选 + 行点击选中 + 中间图标操作钮 + 禁用 + 空态 + 计数), `TransferItem` / `TransferDirection` / 构造选项 / 运行时方法 / `OnChange` / `OnSelectChange`; 行绘制复用 Checkbox 组件口径(本地 `transferPaintCheckbox` / 勾 / 减号几何)。
2. **批次 B(P1, 已落地)** — TR5 / TR7 / TR10 / TR11 / TR12: 双栏原生 Edit 搜索框(透明底 + 自绘壳体, Esc 清空, `WithTransferFilter` / `OnSearch`)、单向模式(`WithTransferOneWay`: 右栏行尾移除钮 + 只留右移钮)、校验态(`WithTransferInvalid` / `SetInvalid`)与 Field 集成、窗口级键盘分派(Tab 站点 + ↑↓/Home/End/←→/Space/Enter/Ctrl+A/PageUp·Down + Shift 区间点击)、滚轮滚动与自绘滑块、`WithTransferHeight`。
3. **批次 C(P2, 已落地)** — TR8 分页: `WithTransferPagination(pageSize ...int)` + 每栏独立页码 + 页脚简单分页器(前后 ghost 钮 + "当前/总页"), 搜索/数据变化夹取页码, 表头全选仍作用于全部过滤结果(13.3 说明不搬分页下拉)。
4. 其余按 13.3 不搬(TR13 / TR15 / TR17 等)。每批落地后: 更新本表状态 → `已落地`, 完成记录进 [CHANGELOG.md](CHANGELOG.md); 不写日期。

### 13.8 实现前探针验证

- **受控口径**: 内部持有 targetKeys / 选中集合; 用户交互更新内部后回调; `SetTargetKeys` / `SetSelectedKeys` / `SetItems` / `SetSearchValue` 程序化调用不回调; 回调参数为副本(修改不影响内部)。
- **拆分 / 移动**: 左栏保持 items 顺序, 右栏保持 targetKeys 顺序; 右移前置 concat、左移剔除; 禁用项不可选/不可移动/不参与全选; 无可移动项时操作钮禁用不回调; 回调顺序清选中 → `OnSelectChange` → `OnChange`。
- **全选三态**: 只统计过滤后可见且未禁用项; 全选态点击取消可见可用项、半选/未选点击勾选可见可用项, 被过滤隐藏的选中保留; 无可用项时复选框禁用。
- **搜索**: 两侧独立过滤; 默认大小写不敏感包含; 自定义 filter 只在非空输入时调用; 过滤不清选中; 页码夹取、滚动归顶、Shift 锚点重置; Esc 清空回调 `OnSearch(dir, "")`; 程序化 SetSearchValue 不回调。
- **单向**: 右栏无复选框/无全选/行点击不选中; 行尾移除钮回调 `OnChange(newKeys, TransferLeft, []string{key})` 并清右栏选中; 操作列只留右移钮。
- **分页**: 每栏独立页码; 页码越界夹取; 搜索归第 1 页; 边界翻页钮禁用; 翻页不改选中; 全选作用于全部过滤结果。
- **校验 / 禁用 / Field**: invalid 换两栏边框为 Destructive(暗色 alpha 128); 整体禁用 50% 预混 + 不可交互 + Edit 禁用; `FieldValue` 为 "," 连接的 targetKeys; `SetFieldState` 级联 invalid/disabled。
- **键盘 / 焦点**: 根元素 Tab 站点 + 窗口级 KeyDown 分派; ↑↓ 跳过禁用、Home/End、←→ 切栏、Space 切勾选、Enter 移动、Ctrl+A 全选当前栏可见可用项、PageUp/PageDown 滚动; 聚焦行自动滚入; 焦点环仅 `FocusedByKeyboard` 画; 搜索 Edit Tab 可达且 Esc 清空。
- **自绘 / 原生混合**: 子 Edit `SetRect` 定位在自绘搜索框内(透明底无边框, 主题切换同步字色/占位色/插入符色); 150% DPI 下两栏边框 1 物理像素完整可见(绘制矩形内缩 1px); 子 Edit 不遮挡父级 paint, 聚焦环由父级画; 根元素 `LButtonDown` 命中搜索框区域时不 `SetFocus()` 抢子 Edit 焦点(见 DESIGN 第八节 245).
- **实测(已落地)**: 单测 `components/transfer_test.go`: `TestTransferSplitAndOrder`(左右栏顺序 / 不存在 targetKeys 忽略 / 搜索过滤不回调)、`TestTransferMoveAndCallbacks`(右移前置 concat / 左移剔除 / 禁用项不移动 / 回调顺序 select → change 与参数副本)、`TestTransferSelectAllTriState`(三态只统计可见可用项 / 过滤下取消全选保留隐藏选中 / 半选点击全选 / 全禁用不选中)、`TestTransferShiftRangeSelection`(区间选择跳过禁用 / 锚点重置)、`TestTransferOneWay`(右栏不可选 / 只可移除 / 仍可右移 / 回调 direction=left)、`TestTransferSearchFilterAndCallbacks`(默认大小写不敏感包含 / OnSearch / Esc 清空 / 过滤保留选中 / 自定义 filter 仅非空调用与方向参数)、`TestTransferPagination`(12 条每页 5 = 3 页 / 末页不越界 / 搜索夹回第 1 页 / 不传默认 10 / 传 0 关闭)、`TestTransferOptionsAndField`(文案选项 / 计数单位 / FieldValue / SetFieldState / 程序化 SetTargetKeys 去重保序不回调 / nil 接收者安全)、`TestTransferLayoutAndHit`(两栏 172 宽 / 操作钮垂直居中 / 搜索框与 Edit 在列表上方 / 行·操作钮·分页钮·搜索框命中 / 首页上一页不命中 / 单向移除钮命中); 实机 demo 表单2 亮 / 暗主题 150% DPI: 点行选中并出现半选减号与 `1/8 项`、点 `>` 右移后目标栏 content1 前置且状态 Label 更新 `目标: k1,k2,k5,k8 · 方向: right · 移动: k1`、搜索框点击聚焦出现 3px 环带并键入 `5` 过滤为 content5 + `搜索 left: "5"`、Esc 清空恢复列表并回调空串、单向右栏点 × 移除 content2 后源栏回到 5 项、分页点下一页切到 `2/3` 显示 content6..content10、键盘点行后 ↓ 移行 + Space 勾选 + Enter 同时移动 content6/content7 到目标栏前置、整体禁用 / 校验失败两张卡与 Field 必填、亮 / 暗主题下聚焦行 2px Ring 与棋盘格/边框正常; 内容不足的穿梭框上滚轮可带动外层页面滚动.
- **实测(修复)**: 单测新增 `TestTransferScrollbarMetricsAndHit`(20 项溢出滚动条度量 / 初始滑块贴顶与滚到底贴底 / 右缘 10px 命中滚动条而左侧仍命中行 / 内容不足无滚动条不命中) 与 `TestTransferLayoutAndHit` 补搜索框左缘 == 表头复选框左缘 − 2px 断言; 探针(30 项 / 高 240, 屏幕 150% DPI)实测: 鼠标移到列表后滚轮每格 3 行(content1..8 → content6..11), 拖动滑块可到 content19..24, 内容不足时滚轮转发外层页面滚动; demo 表单2 实测搜索框左右与复选框 / 计数对齐, 滚轮在内容不足的穿梭框上带动外层表单页下滚; 根因与修法记入 DESIGN 第八节 247(另更新 246 步长说明)。

### 13.9 验收要点

- 批次 A / B / C 全部落地: 13.2 各 TR 状态与 13.8 验证项一致; `go test ./...` / `go vet ./...` / `go build ./...` 全绿; `registry.json` 登记 `transfer`(kebab-case, files 含 `transfer.go` + `textopt.go` + `cursor.go`, deps 空), 临时项目 `add transfer` 与 `add --all` 后 `go build ./ui` 通过。
- 单测 `components/transfer_test.go` 覆盖: 拆分顺序、移动与回调顺序/参数/禁用过滤、选中收敛与 `OnSelectChange`、全选三态与过滤保留、搜索过滤与回调/页码夹取、单向移除、分页切片与夹取、选项默认值与 Field 集成、Shift 区间选择(纯逻辑)、布局与命中(含搜索框左对齐)、滚动条度量与命中。
- demo 表单2 页新增「穿梭框(Transfer)」对照卡: 基本用法(含禁用项、行点击选中、全选半选、移动回调状态)、带搜索框、单向模式、分页、整体禁用/校验态/Field 必填示例; 150% DPI 实机点验亮/暗主题。
- 边界口径: 自定义渲染 / 自定义操作文案 / 自定义全选标签 / 样式钩子 / `rowKey` 函数 / `onScroll` 事件对象 / warning 均不做(13.3), 结论与 13.2 一致。
- 文档同步: [DESIGN.md](DESIGN.md) 组件表 + 语义汇总 + 变体映射 + 已知差异、[README.md](../README.md) 组件表、[CHANGELOG.md](CHANGELOG.md) 完成记录、[HANDOFF.md](HANDOFF.md) 组件覆盖计数。
- 回归与分发: 新增 `transfer.go` / `transfer_test.go`, 改 `demo/form2page.go` / `registry.json`(新增 `transfer` 闭包 `transfer.go` + `textopt.go` + `cursor.go`, deps 空), 临时项目 `add transfer` 与 `add --all` 后 `go build ./ui` 均通过; 150% DPI 亮 / 暗主题实机验证; 单元素自绘无装饰子元素; 新增踩坑记入 DESIGN 第八节 245 / 246 与索引。

## 十四、InputNumber

### 14.1 结论

antd InputNumber 的价值在**数值输入语义**: 值域 / 步进 / 精度、高精度 `stringMode`、`formatter` / `parser` / `decimalSeparator`、清除、失焦提交、滚轮、拨轮形态、步进回调的 `offset / type / emitter` 与超范围错误态; 视觉全部不搬(antd 的 40/32/24 尺寸、上下实心箭头、拨轮外观、`filled / borderless / underlined` 变体、warning 配色)。本库新建 `input-number`(嵌入 `input` 的壳体 / 原生 Edit / 前后缀 / 清除钮, 通过 Input 的附加件钩子接管右侧上下箭头列 / 拨轮 −+ 按钮), 内部用**定点十进制**(`math/big.Int` + 小数位)做解析 / 加减 / 夹取 / 四舍五入, 普通模式与 `stringMode` 共用同一套数值引擎。与既有 `Input.WithStepper` 的分工: `WithStepper` 是轻量步进器(提交时吸附到 `min + n×step` 刻度), `input-number` 对齐 antd(**step 只作用于步进, 不吸附手输值**; 另有精度 / 格式化 / 清除 / 滚轮 / 拨轮 / onStep 信息等)。明确不做: 形态变体 `variant`、`classNames / styles` / Semantic DOM、`addonBefore / addonAfter`、`status: warning`、`clearIcon / label / tabIndex` 清除钮配置、大号 `size="large"`。

### 14.2 特性汲取表

| 编号 | 特性 | antd 语义 | 本库处理 | 优先级 | 状态 |
|---|---|---|---|---|---|
| IN1 | 值域 / 步进 / 精度 | `min` / `max` / `step`(number 或 string), 默认 ±MAX_SAFE_INTEGER / 1; `precision` 固定小数位, 未配时取「值的小数位与 step 的小数位」较大者; 失焦 / 回车 / 步进时夹取值域并按精度取整; **step 只决定每次步进量, 不把任意手输值吸附到刻度** | 已落地: `WithInputNumberMin/Max/Step`(及 `...String` 高精度形态)、`WithInputNumberPrecision(n)`(-1 = 自动); 默认不设上下界(Go 侧定点十进制不需要 JS 安全整数上限)、step 默认 1; 输入过程不夹取不取整, 失焦 / 回车 / 步进才夹取并按精度四舍五入(半数远离零); 与 `Input.WithStepper` 的「吸附刻度」语义不同, 见 14.3 | P0 | 已落地 |
| IN2 | 值 / 受控 / onChange | `value` / `defaultValue` / `onChange(number\|string\|null)`; 空值 = null; 程序化受控值可以超出 min/max(不夹取), 以错误样式展示; 动态改 min/max 不触发 onChange, 只标超范围 | 已落地: `WithInputNumberValue(float64)` / `WithInputNumberValueString(string)`; `Value() (float64, bool)` / `ValueString() string` / `HasValue() bool`; `SetValue(float64)` / `SetValueString(string)` / `Clear()` 程序化写入**不回调**且不夹取(超范围保持原值并标错误态); `OnChange(func(v float64, hasValue bool))` + `OnChangeString(func(v string, hasValue bool))`(空值 `hasValue=false`, 字符串为 ""); `SetMin/SetMax` 只重算 `OutOfRange()` 与错误态、不回调 | P0 | 已落地 |
| IN3 | 高精度 `stringMode` | 值以字符串进出, 支持 `step="0.00000000000001"` 这类高精度小数 | 已落地: `WithInputNumberStringMode(on ...bool)` + 内部定点十进制(`decNum`, `big.Int` 未缩放值 + 小数位), 手输 / 步进 / 夹取 / 取整全程不经过 float64; `ValueString / SetValueString / OnChangeString / OnStepString` 恒为规范十进制字符串(去尾零); `WithInputNumberMinString / MaxString / StepString` 接受高精度字符串; 普通模式同样走该引擎, `Value()` / `OnChange` 只是转成 float64 | P1 | 已落地 |
| IN4 | 格式化 `formatter` / `parser` / `decimalSeparator` | `formatter(value, {userTyping, input})` 定制展示, `parser(str)` 还原数值, `decimalSeparator` 换小数点; 输入中也可格式化 | 已落地: `WithInputNumberFormatter(func(value string, info InputNumberFormatInfo) string)`(入参是规范十进制字符串, 保精度)、`WithInputNumberParser(func(text string) string)`(返回十进制字符串, "" = 非法)、`WithInputNumberDecimalSeparator(sep)`; 默认解析剥掉货币符号 / 千分位逗号 / 空白, 保留数字 / 字母 / 正负号 / 小数点(字母会让解析失败, 不会静默吞掉); **键入过程中不重写文本**(避免光标与输入法跳动), 提交 / 步进 / 失焦 / 程序化写入时应用 formatter | P1 | 已落地 |
| IN5 | 步进按钮与拨轮 | `controls`(bool 或 `{upIcon, downIcon}`)默认显示上下按钮; 到边界对应按钮禁用; `mode="input"` 右侧上下按钮列, `mode="spinner"` 拨轮(左 − 右 +, 默认 plus/minus 图标) | 已落地: `WithInputNumberControls(on ...bool)`(不传 = 开)、`WithInputNumberControlIcons(up, down)`(lucide path / icons 常量)、`WithInputNumberMode(InputNumberModeInput / InputNumberModeSpinner)`; 默认 `input` 形态右侧 20 宽上下箭头列(lucide chevron-up/down), `spinner` 形态左侧 −(24×24) + 右侧 +(24×24); 到边界图标置灰、按下被吞但不响应; 禁用 / 只读时不响应; 悬停 accent 底 + 按下图标下沉 1px | P0 | 已落地 |
| IN6 | 键盘 | `keyboard` 默认 true: ↑/↓ 步进(Shift 10× step), Enter 提交并触发 `onPressEnter`; `keyboard=false` 只关方向键, Enter 仍提交 | 已落地: `WithInputNumberKeyboard(on ...bool)`; ↑/↓ 一步(Shift 时 10× step, 用 `GetAsyncKeyState` 读 Shift), 到边界忽略; Enter 走提交(夹取 + 精度格式化 + 必要时 OnChange)并回调 `OnPressEnter`; 禁用 / 只读时不响应方向键 | P0 | 已落地 |
| IN7 | 滚轮改值 | `changeOnWheel` 允许鼠标滚轮改数值; 仅在输入框聚焦时生效, 触发 `onStep` 的 `emitter="wheel"` | 已落地: `WithInputNumberChangeOnWheel(on ...bool)`; 聚焦时开启滚轮事件、失焦立即关闭(未聚焦时滚轮照常滚外层页面, 不劫持); 累加 `WM_MOUSEWHEEL` 增量满 120 走一步(反向先清零累计), 步进回调 emitter = wheel | P1 | 已落地 |
| IN8 | 失焦提交 `changeOnBlur` | 默认 true: 失焦时把超范围值夹回范围并按精度格式化, 值变化 / 被夹取时触发 `onChange`; false 时不提交 | 已落地: `WithInputNumberChangeOnBlur(on ...bool)`; 失焦提交 = 解析文本 → 夹取 → 按精度取整 → 与当前值不同则 OnChange → 重写展示文本; 非法文本回退到最近有效值(无值则清空); 空文本清空值并回调; `changeOnBlur=false` 时失焦不解析不改写; 禁用 / 只读不提交 | P1 | 已落地 |
| IN9 | 清除 `allowClear` | 有值(含 0)且悬停 / 聚焦时显示清除钮, 点击清空为 null 并触发 `onChange(null)` 与 `onClear` | 已落地: `WithInputNumberClear(on ...bool)`(默认关, 不传 = 开) + `OnClear(func())`; 复用 Input 的清除钮(24×24 幽灵 ×, 有文本且悬停 / 聚焦显示, 只读 / 禁用隐藏); 点击后清空文本 → `OnChange(false)` / `OnChangeString("", false)` → `OnClear()` → 焦点回输入框; 值为 0 时文本 "0" 非空同样可清; 清除钮配置对象(`clearIcon / disabled / label / tabIndex`)不搬 | P1 | 已落地 |
| IN10 | 前后缀 | `prefix` / `suffix` 任意节点 | 已落地(文本形态): `WithInputNumberPrefix(s)` / `WithInputNumberSuffix(s)`(muted 与输入同字号) + `WithInputNumberLeadingIcon(icon)`(前置 16px 图标); 不开放任意节点, 复杂前后缀用 `input-group` 组合 | P1 | 已落地 |
| IN11 | 尺寸 | `large` 40 / `medium` 32 / `small` 24 | 已落地(只取 default 32 / sm 28, 同本库 Select / DatePicker / TimePicker 口径): `WithInputNumberSize(SelectSizeDefault / SelectSizeSm)`; sm 高 28、圆角 `min(--radius-md, 10)`、上下文字内边距收为 5/3; `large` 不搬 | P1 | 已落地 |
| IN12 | 禁用 / 只读 / 校验 / Field | `disabled` / `readOnly` / `status: error \| warning`; `Form.Item` 受控 | 已落地(只取 error): `WithInputNumberDisabled / ReadOnly / Invalid` + 运行时 `SetDisabled / SetReadOnly / SetInvalid`; `status` 的 warning 不搬; 超范围用错误样式(与 antd FAQ「以错误样式展示超出范围的数值」一致, 复用 Input 的 destructive 边框 + 红环); Field 集成: `FieldValue()`(规范十进制字符串, 空值 ""), `SetFieldState(invalid, disabled)`, `FieldDisabled()` | P0 | 已落地 |
| IN13 | `onStep` 信息 | `onStep(value, {offset, type: 'up' \| 'down', emitter: 'handler' \| 'keyboard' \| 'wheel'})` | 已落地: `InputNumberStepInfo{Offset, Type, Emitter}` + `InputNumberStepType`(`InputNumberStepUp / Down`, `String()` 返回 "up"/"down") + `InputNumberEmitter`(`InputNumberEmitterHandler / Keyboard / Wheel`, `String()` 返回 "handler"/"keyboard"/"wheel"); `OnStep(func(v float64, info InputNumberStepInfo))` / `OnStepString(func(v string, info))`; Offset 恒为正的本次步进量(Shift 时 10× step) | P1 | 已落地 |
| IN14 | 焦点与光标 | Ref: `focus({cursor: 'start' \| 'end' \| 'all'})` / `blur()`; `onFocus` / `onBlur` | 已落地: `InputNumberCursor`(`InputNumberCursorStart / End / All`) + `Focus(cursor ...InputNumberCursor)`(默认 End)、`Blur()`、`OnFocus / OnBlur`; 禁用时 Focus 不动作, Blur 只在焦点位于本控件时归还宿主窗口 | P1 | 已落地 |
| IN15 | 形态变体 `variant` | `outlined / filled / borderless / underlined` | 不做: 统一走 shadcn Input 壳体(bg-background + border-input + 焦点环), 不提供形态变体 | P2 | 不做 |
| IN16 | 样式钩子与语义 DOM | `classNames / styles`、Semantic DOM(root / prefix / suffix / input / actions / action / clear) | 不做: 外观走主题令牌, 无 DOM 语义类 / 行内样式钩子 | P2 | 不做 |
| IN17 | `addonBefore / addonAfter` | 已废弃, 建议改用 Space.Compact | 不做: 需要前后附加内容用本库 `input-group`(四向 addon)组合 | P2 | 不做 |
| IN18 | 清除钮配置对象 | `allowClear: {clearIcon, disabled, label, tabIndex}` | 不做: 只取 bool 开关; 清除钮固定 lucide X, 不进 Tab 序列(点击不抢输入框焦点), 无障碍标签由桌面控件自绘决定 | P2 | 不做 |

### 14.3 不搬

- **antd 视觉与 token**: `#1677ff` 聚焦边、上下实心三角按钮、22px 操作列、`handleBg / handleBorderColor`、`filled / borderless / underlined` 变体、warning 配色 —— 全部换成 shadcn Input 壳体令牌与 lucide 图标; 上下箭头列 / 拨轮按钮按本库输入框内嵌幽灵钮口径(悬停 `bg-accent`、按下下沉 1px、到边界置灰)。
- **`step` 吸附刻度**: antd InputNumber 的 step 只用于步进, 手输 33(min 0 step 10)不会变成 30; 本组件照搬 antd。既有 `Input.WithStepper` 仍保留吸附刻度语义(轻量步进器), 两者互不影响。
- **输入中即时 formatter 重写**: antd 在 `userTyping` 时也会调用 formatter 并恢复光标; 本库输入框是原生 Edit, 每次键入重写文本会打断光标与输入法, 所以键入过程只解析不重写, 提交 / 步进 / 失焦 / 程序化写入时才格式化展示。
- **`variant` 形态变体 / `classNames` / `styles` / Semantic DOM**: 统一主题令牌与固定几何。
- **`addonBefore / addonAfter`**: 已废弃; 需要前后附加内容用 `input-group`。
- **`status: "warning"`**: shadcn 只有 destructive(`aria-invalid`), 只取 error → `invalid`; 超范围(受控值越界 / 动态改界)复用错误样式。
- **清除钮配置对象(`clearIcon / disabled / label / tabIndex`)**: 只取 bool 开关; 清除钮固定 X 图标、不参与 Tab 导航。
- **`size="large"`**: 本库尺寸档统一 default 32 / sm 28。
- **`ReactNode` 前后缀**: 只取文本 + 可选前置图标; 复杂内容用 `input-group` 组合。
- **`decimalSeparator` 多字符 / 本地化货币符号**: 只按给定分隔符替换展示与解析, 不做 locale 千分位自动分组。

### 14.4 shadcn 映射

```
┌────────────────────────────────────────────┐
│ ￥  1,234.50  RMB  ×  ▲                     │  ← 默认 input 形态(右侧上下箭头列)
│                       ▼                     │
└────────────────────────────────────────────┘
┌────────────────────────────────────────────┐
│  −  1,234.50  ×  +                         │  ← spinner 拨轮形态(左 − 右 +)
└────────────────────────────────────────────┘
```

| 部位 | 规格 |
|---|---|
| 根 / 壳体 | 复用 `Input`(原生 Edit 载体): h-8(32) / sm h-7(28, 圆角 `min(--radius-md,10)`, 上下文字内边距 5/3), rounded-lg, border-input, bg-background, 焦点环 `FocusFrameCorners`(3px ring/50 + 1px ring 边), 校验 / 超范围 = destructive 边框 + 红环(暗色 /40 环、/50 边), 禁用 `bg-input/50` + 文字 50% 预混 |
| 文字区 | 原生 Edit(光标 / 输入法 / 选区 / 右键全原生), 字色 `Foreground`(禁用预混), 占位符 `MutedForeground`, 插入符 `Primary`; 左右内边距由 Input 按前置图标 / 前缀 / 后缀 / 清除钮 / 数字附加件自动让位 |
| 前缀 / 后缀 | 前缀: 16px 图标(leadingIcon, `MutedForeground`) + 前缀文字(与输入同字号 muted); 后缀文字画在清除钮左侧、控件列左侧; 均随禁用 50% |
| 上下箭头列(默认形态) | 右侧 20×24 列(距右内缘 6), 上下各半 20×12: 图标 12px lucide `chevron-up` / `chevron-down`(`MutedForeground`, 悬停 `AccentForeground`), 悬停半块 `bg-accent` 圆角 3, 按下图标下沉 1px; 到边界图标 `ScaleAlpha(0.4)` 置灰且不响应(点击仍被吞, 不穿透到 Edit 选字) |
| 拨轮(spinner 形态) | 左侧 − / 右侧 + 各 24×24(距左 / 右内缘 6), 圆角 5, 图标 16px lucide `plus` / `minus`(可 `WithInputNumberControlIcons` 覆盖); 悬停 / 按下 / 置灰同箭头列 |
| 清除钮 | 复用 Input 清除钮: 24×24 幽灵 ×(sm 仍 24, 壳 28 够放), 有文本且悬停 / 聚焦显示, 禁用 / 只读隐藏; 位于控件列左侧、后缀文字右侧 |
| 输入框宽度 | 由调用方决定(通常 `xui.ItemFill` 或固定宽如 150 / 200); 组件不设默认宽度 |
| 纯装饰 / 焦点 | 附加件全部自绘在 Input 壳体内部(不建子元素), 无额外焦点站点; 输入框本身是原生 Edit 的 Tab 站点 |

### 14.5 建议 API

```go
// inputnumber.go(新建, 嵌入 Input)
type InputNumberMode int

const (
    InputNumberModeInput   InputNumberMode = iota // 默认: 右侧上下箭头列
    InputNumberModeSpinner                        // 拨轮: 左 − 右 +
)

type InputNumberStepType int

const (
    InputNumberStepUp InputNumberStepType = iota
    InputNumberStepDown
)

func (t InputNumberStepType) String() string // "up" / "down"

type InputNumberEmitter int

const (
    InputNumberEmitterHandler InputNumberEmitter = iota // 点箭头 / 拨轮按钮
    InputNumberEmitterKeyboard                          // ↑/↓ 键
    InputNumberEmitterWheel                             // 鼠标滚轮
)

func (e InputNumberEmitter) String() string // "handler" / "keyboard" / "wheel"

type InputNumberStepInfo struct {
    Offset  float64            // 本次步进量(正数; Shift 时 10×step)
    Type    InputNumberStepType
    Emitter InputNumberEmitter
}

type InputNumberFormatInfo struct {
    UserTyping bool
    Input      string // 当前输入框原始文本
}

type InputNumberCursor int

const (
    InputNumberCursorEnd   InputNumberCursor = iota // 默认: 光标到末尾
    InputNumberCursorStart                          // 光标到开头
    InputNumberCursorAll                            // 全选
)

type InputNumberOption func(*InputNumber)

// 值 / 值域 / 步进 / 精度
WithInputNumberValue(v float64)
WithInputNumberValueString(s string)
WithInputNumberMin(v float64)
WithInputNumberMax(v float64)
WithInputNumberStep(v float64)          // 默认 1; <=0 忽略
WithInputNumberMinString(s string)      // 高精度字符串(可配 stringMode)
WithInputNumberMaxString(s string)
WithInputNumberStepString(s string)
WithInputNumberPrecision(n int)         // >=0 固定小数位; -1 = 自动(值与 step 小数位取大)
WithInputNumberStringMode(on ...bool)   // 不传默认开

// 格式化 / 解析
WithInputNumberFormatter(fn func(value string, info InputNumberFormatInfo) string)
WithInputNumberParser(fn func(text string) string)
WithInputNumberDecimalSeparator(sep string)

// 外观 / 行为
WithInputNumberControls(on ...bool)             // 默认 true
WithInputNumberControlIcons(up, down string)    // lucide path / icons 常量
WithInputNumberMode(m InputNumberMode)
WithInputNumberKeyboard(on ...bool)             // 默认 true
WithInputNumberChangeOnWheel(on ...bool)        // 默认 false
WithInputNumberChangeOnBlur(on ...bool)         // 默认 true
WithInputNumberClear(on ...bool)                // allowClear, 默认 false
WithInputNumberPlaceholder(s string)
WithInputNumberPrefix(s string)
WithInputNumberSuffix(s string)
WithInputNumberLeadingIcon(icon string)
WithInputNumberSize(SelectSize)                 // SelectSizeDefault 32 / SelectSizeSm 28
WithInputNumberInvalid()
WithInputNumberDisabled()
WithInputNumberReadOnly()

// 回调
WithInputNumberOnChange(fn func(v float64, hasValue bool))
WithInputNumberOnChangeString(fn func(v string, hasValue bool))
WithInputNumberOnStep(fn func(v float64, info InputNumberStepInfo))
WithInputNumberOnStepString(fn func(v string, info InputNumberStepInfo))
WithInputNumberOnClear(fn func())
WithInputNumberOnPressEnter(fn func())
WithInputNumberOnFocus(fn func())
WithInputNumberOnBlur(fn func())

func NewInputNumber(x, y, cx, cy int32, hParent int, opts ...InputNumberOption) *InputNumber

InputNumber:
  Value() (float64, bool) / ValueString() string / HasValue() bool
  SetValue(v float64) *InputNumber / SetValueString(s string) *InputNumber / Clear() *InputNumber
  Min() (float64, bool) / Max() (float64, bool) / Step() float64 / Precision() int
  SetMin(v float64) / SetMax(v float64) / SetStep(v float64) // 不回调, 只重算超范围 / 展示
  StringMode() bool / OutOfRange() bool
  OnChange(func(float64, bool)) / OnChangeString(func(string, bool))
  OnStep(func(float64, InputNumberStepInfo)) / OnStepString(func(string, InputNumberStepInfo))
  OnClear(func()) / OnPressEnter(func()) / OnFocus(func()) / OnBlur(func())
  Focus(cursor ...InputNumberCursor) *InputNumber / Blur() *InputNumber
  SetInvalid(bool) *InputNumber / Invalid() bool
  SetDisabled(bool) *InputNumber / Disabled() bool
  SetReadOnly(bool) *InputNumber / ReadOnly() bool
  FieldValue() string / SetFieldState(invalid, disabled bool) / FieldDisabled() bool
  // 继承 Input 的 Enable / SetFocus / GetText 等元素方法
```

### 14.6 交互与键盘

- **输入中**: 原生 Edit 键入任意文本(负号 / 小数点 / 非法文本都允许留在框里); 能解析且在值域内 → 立即更新内部值并回调 `OnChange` / `OnChangeString`(键入过程中不按精度取整、不夹取); 解析失败或超范围 → 不更新值不回调, 文本原样保留; 文本清空 → 清空值并回调 `OnChange(false)`。
- **提交(失焦 / 回车)**: 解析文本 → 夹取值域 → 按精度四舍五入 → 若与当前值不同则更新并回调 `OnChange`; 无论是否变化都按 formatter / 精度重写展示文本; 非法文本回退到最近有效值(无有效值则清空); 空文本清空值。`WithInputNumberChangeOnBlur(false)` 时失焦不提交不改写(回车仍提交)。
- **步进**: 上下箭头 / 拨轮按钮、↑/↓ 键、滚轮都走同一条 `stepBy`: 禁用 / 只读忽略; 到上界忽略上步、到下界忽略下步; `base = 当前值(无值按 0)` ± `offset`(Shift 时 10× step), 夹取 → 按精度取整 → 与当前值不同则回调 `OnChange`, 并回调 `OnStep(value, {offset, type, emitter})`; 点击按钮后焦点留在输入框且光标到末尾。
- **滚轮**: 只有 `WithInputNumberChangeOnWheel` 且输入框聚焦时接收(聚焦开启元素滚轮事件、失焦关闭), 未聚焦时滚轮交回外层滚动容器; 增量累加满 120 走一步, 反向先清零累计; 消费本次滚轮消息。
- **清除**: 开启 `allowClear` 后, 有文本(含 "0")且悬停 / 聚焦时显示 ×; 点击清空 → `OnChange(false)` / `OnChangeString("", false)` → `OnClear()` → 焦点回输入框; 禁用 / 只读不显示不可点; 程序化 `Clear()` 不回调。
- **超范围**: 程序化 `SetValue(99)` 配 `max=10` 或动态 `SetMax(10)` 让当前值越界时, 不夹取不改值不回调, `OutOfRange()` 为 true 并以 destructive 错误样式描边(对应用户受控值与动态值域); 用户下一次提交 / 步进 / 键入合法值时自动恢复正常。
- **键盘 / 焦点**: ↑/↓ 步进(Shift 10×, 到边界忽略), Enter 提交并回调 `OnPressEnter`; `WithInputNumberKeyboard(false)` 只关 ↑/↓, Enter 仍提交; `Focus(InputNumberCursorStart / End / All)` 把光标放到开头 / 末尾或全选, 禁用时不动作; `Blur()` 只在焦点位于本控件时归还宿主窗口; 原生 Edit 的 Tab 站点 / 选区 / 输入法 / 复制粘贴全部保留。
- **禁用 / 只读 / 校验 / Field**: 禁用 = Input 禁用态(壳体 50% 预混、文字预混变淡、清除钮隐藏、箭头列置灰不响应、不可聚焦); 只读 = 可聚焦、可选可复制, 但键入 / 步进 / 滚轮 / 清除全部不生效(外观不灰); `SetFieldState(invalid, disabled)` 级联用户校验与禁用, 超范围错误态独立于 `Invalid()`(用户显式校验)但共用错误样式; `FieldValue()` 返回规范十进制字符串(空值 "")。
- **主题**: 壳体 / 焦点环 / 校验环 / 文字色 / 占位符 / 插入符由 Input 的 `OnThemeChangeFor` 同步; 箭头 / 拨轮图标每次 paint 实时取 `xui.Current()`, 切主题即时更新。

### 14.7 落地批次

1. **批次 A(P0, 已落地)** — IN1 / IN2 / IN5 / IN6 / IN12: `inputnumber.go`(嵌入 `Input` + `decNum` 定点十进制引擎), 值域 / 步进 / 精度、`Value / SetValue / OnChange / OnChangeString`、右侧上下箭头列与拨轮形态、↑↓/Enter 键盘、禁用 / 只读 / 校验与 Field 集成; `input.go` 增加 `number` 附加件钩子(head / tail 宽度与绘制、步进部件激活、清除回调、sm 圆角 / 内边距覆盖)。
2. **批次 B(P1, 已落地)** — IN3 / IN4 / IN7 / IN8 / IN9 / IN10 / IN11 / IN13 / IN14: 高精度 `stringMode` 与字符串 min/max/step、formatter / parser / decimalSeparator、滚轮改值(聚焦才启用)、失焦提交 `changeOnBlur`、`allowClear` 清除钮 + `OnClear`、前后缀与前置图标、sm 尺寸档、`OnStep` 的 `offset / type / emitter` 信息、`Focus(cursor)` / `Blur()` / `OnFocus` / `OnBlur`。
3. 其余按 14.3 不搬(IN15 / IN16 / IN17 / IN18 等)。每批落地后: 更新本表状态 → `已落地`, 完成记录进 [CHANGELOG.md](CHANGELOG.md); 不写日期。

### 14.8 实现前探针验证

- **数值引擎**: 定点十进制解析 / 加减 / 比较 / 四舍五入(半数远离零)不经过 float64; `step=0.1` 不出现 `1.2000000000000002`; `precision` 固定小数位, 未配时取「值小数位与 step 小数位」较大者; 字符串模式 `step="0.00000000000001"` 连步 100 次仍精确。
- **步进语义**: step 只作用于步进, 手输 33(min 0 step 10)提交后仍是 33(不吸附 30); 到边界按钮置灰、点击被吞不穿透 Edit、不回调; Shift 10× step; `OnStep` 的 offset / type / emitter 三种来源正确。
- **输入 / 提交**: 键入合法且范围内即时 OnChange(不取整); 超范围 / 非法文本不回调不夹取; 失焦 / 回车夹取 + 按精度取整 + 必要时 OnChange + 重写展示; `changeOnBlur=false` 不提交; 非法文本回退最近有效值。
- **受控超范围 / 动态值域**: `SetValue(99)` max 10 → 值保持 99、`OutOfRange()` true、错误样式、无回调; `SetMin/SetMax` 不触发 OnChange, 只更新超范围状态; 下一步进夹回范围并 OnChange。
- **清除 / 滚轮 / 格式化**: 值为 0 可清; 清除顺序 `OnChange(false)` → `OnClear`; 滚轮未聚焦不拦截页面滚动、聚焦且开启才步进; formatter 展示(如 `$ 1,000`)、parser 还原、decimalSeparator="," 展示 `1,5` 与解析 `1,5`; 键入过程不重写文本。
- **实测(已落地)**: 单测 `components/inputnumber_test.go`: `TestInputNumberDecParseFormat`(定点解析 / 四舍五入 / 格式化 / 浮点转十进制)、`TestInputNumberRangeStepPrecision`(夹取 / 不吸附 / 精度 / 边界 / Shift / OnStep 信息 / 三种 emitter)、`TestInputNumberTypingBlur`(键入合法 / 非法 / 超范围 / 空、失焦提交与 changeOnBlur=false、非法回退)、`TestInputNumberStringMode`(1e-14 步长连步精确、字符串 min/max/step、ValueString / OnChangeString / OnStepString)、`TestInputNumberFormatParser`(formatter / parser / decimalSeparator / 键入不重写)、`TestInputNumberClearWheel`(0 可清 / 回调顺序 / 程序化 Clear 不回调 / 滚轮聚焦门控与累加)、`TestInputNumberOptionsField`(默认值 / 程序化 SetValue 不回调 / SetMin·SetMax 超范围不回调 / OutOfRange / FieldValue·SetFieldState)、`TestInputNumberControlGeom`(默认上下箭头列 / 拨轮左右按钮 / controls=false / 宽度占位); `go test ./...` / `go vet ./...` / `go build ./...` 全绿; 临时项目 `add input` / `add input-number` / `add --all` 后 `go build ./ui` 均通过; 运行时探针实测上下箭头点击 3→4→3、键盘 ↑↓ emitter=keyboard、清除回调顺序、拨轮 +/−、stringMode 1e-14 步进、聚焦后滚轮步进 + formatter 展示、SetValue(99) OutOfRange; 探针窗口 150% DPI 亮 / 暗主题实机截图核对基本 / 清除悬停 × / 拨轮 / 高精度 / 格式化 / 前后缀 / 前置图标 / sm / 禁用 / 只读 / invalid / 超范围错误样式; demo 表单1 新增「数字输入框(InputNumber)」对照卡覆盖基本 / 尺寸 / 清除 / 高精度 / 格式化 / 滚轮键盘 / 前缀后缀 / 超范围 / 禁用只读 / 校验与 Field 示例并编译通过.

### 14.9 验收要点

- 批次 A / B 全部落地: 14.2 各 IN 状态与 14.8 验证项一致; `go test ./...` / `go vet ./...` / `go build ./...` 全绿; `registry.json` 登记 `input-number`(kebab-case, files 含 `inputnumber.go` + `input.go` + `scrollbar.go` + `group.go` + `filedialog.go` + `select_model.go`, deps 空), 临时项目 `add input-number` 与 `add --all` 后 `go build ./ui` 通过。
- 单测 `components/inputnumber_test.go` 覆盖: 定点十进制解析 / 格式化 / 取整、值域与精度、步进(边界 / Shift / OnStep 信息 / emitter)、键入与失焦提交 / changeOnBlur / 非法回退、stringMode 高精度、formatter / parser / decimalSeparator、清除与 OnClear、滚轮门控与累加、选项默认值 / 程序化不回调 / 动态值域 / OutOfRange / Field 集成、控件几何。
- demo 表单1 页新增「数字输入框(InputNumber)」对照卡: 基本(min 1 max 10 默认 3 + OnChange 状态)、尺寸(default / sm)、带清除(allowClear / 值为 0 / 拨轮 + allowClear)、高精度(stringMode 1e-14 步长)、格式化($ 千分位 / 百分比)、键盘与滚轮(keyboard / changeOnWheel + OnStep 状态)、前缀后缀(￥ / RMB)、超出边界(SetValue(99) 错误样式 + 恢复按钮)、禁用 / 只读 / 校验态 / Field 必填示例; 探针窗口 150% DPI 亮 / 暗主题实机截图核对, demo 编译通过。
- 边界口径: 形态变体 / 样式钩子 / addon / 清除钮配置对象 / warning / large / ReactNode 前后缀 / 输入中重写 formatter 均不做(14.3), 结论与 14.2 一致。
- 文档同步: [DESIGN.md](DESIGN.md) 组件表 + 语义汇总 + 变体映射 + 已知差异、[README.md](../README.md) 组件表、[CHANGELOG.md](CHANGELOG.md) 完成记录、[HANDOFF.md](HANDOFF.md) 组件覆盖计数。
- 回归与分发: 新增 `inputnumber.go` / `inputnumber_test.go`, 改 `components/input.go`(附加件钩子 / sm 圆角与内边距覆盖) / `demo/form1page.go` / `registry.json`(新增 `input-number` 闭包), 临时项目 `add input` / `add input-number` 与 `add --all` 后 `go build ./ui` 均通过; 探针窗口 150% DPI 亮 / 暗主题实机截图验证; 无新增纯装饰子元素(附加件全部自绘在 Input 壳内)。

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
3. 其余按 15.3 不搬(MENT14–MENT18)。每批落地后: 更新本表状态 → `已落地`, 完成记录进 [CHANGELOG.md](CHANGELOG.md); 不写日期。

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
- 文档同步: [DESIGN.md](DESIGN.md) 组件表 + 语义汇总 + 变体映射 + 已知差异、[README.md](../README.md) 组件表、[CHANGELOG.md](CHANGELOG.md) 完成记录、[HANDOFF.md](HANDOFF.md) 组件覆盖计数。
- 回归与分发: 新增 `mentions.go` / `mentions_test.go`, 改 `components/input.go`(多行清除钮支持) / `demo/form2page.go` / `registry.json`(新增 `mentions` 闭包), 临时项目 `add mentions` 与 `add --all` 后 `go build ./ui` 均通过; 探针窗口 150% DPI 亮 / 暗主题实机截图验证。

## 十六、Radio

### 16.1 结论

antd Radio 值得汲取的是**配置式 options 批量条目、组级 block 等分、按钮样式(Radio.Button 的描边/实心/尺寸档)、条目级禁用与焦点回调/方法**；圆形单选的核心状态、组值、方向键组内导航、禁用/只读/校验与 Field 集成，现有 `Radio` / `RadioGroup` 已覆盖。结论：**不新增组件**，就地补在 `radio.go` / `radiogroup.go`；按钮样式不搬 antd 的蓝色皮肤与尺寸 token，按 shadcn toggle 令牌(描边用 bg-muted 选中、实心用 bg-primary 选中)绘制。

### 16.2 特性汲取表

| 编号 | 特性 | antd 语义 | 本库处理 | 优先级 | 状态 |
|---|---|---|---|---|---|
| RD1 | 受控 / 非受控单选 | `checked` / `defaultChecked` / `value` / `onChange(e.target.value)` | 已落地：`Radio` 用 `WithRadio...` 初始态 + `Selected` / `SetSelected` / `Select` / `OnChange(func(bool))`；组用 `WithRadioGroupValue` / `Value` / `SetValue` / `OnChange(func(string))`；程序化写入不触发回调 | P0 | 已落地 |
| RD2 | 条目级禁用 | `Radio disabled` / `options[].disabled` | 已落地：`SetDisabled` / `Disabled` 已有，补齐构造期 `WithRadioDisabled()` 与 `RadioItem.Disabled`；组级禁用再启用时按条目自身禁用状态恢复 | P0 | 已落地 |
| RD3 | 组 options 批量 | `options: string[] \| Option[]{label, value, disabled?}` | 已落地：`RadioItem{Value, Text, Disabled}` + `WithRadioGroupItems(...)` / `AddItems(...)`；`Text` 空回落 `Value`，`Disabled` 等价 `WithRadioDisabled()`，组级禁用 / 校验 / 初始值照常级联 | P1 | 已落地 |
| RD4 | 组值与回调 | `value` / `defaultValue` / `onChange(e.target.value)` | 已落地：`WithRadioGroupValue` / `Value` / `SetValue` / `OnChange` / `FieldValue`；组值统一 `string`；`SetValue` 不触发回调、传空清空全部；同父兄弟交给原生单选互斥，跨层条目由组取消 | P0 | 已落地 |
| RD5 | 排列方向 | `orientation: horizontal \| vertical` / `vertical`(已弃用) | 已落地：竖向为默认(shadcn `grid gap-2`，对应 antd vertical)；横向用 `WithRadioGroupHorizontal()` / `SetHorizontal(true)` / `Horizontal()`；不另设方向枚举与弃用别名 | P0 | 已落地 |
| RD6 | 组级禁用 | `Radio.Group disabled` 整组失效 | 已落地：`WithRadioGroupDisabled()` / `SetDisabled(v)`；条目自身禁用状态独立记录，重新启用后恢复；禁用期间新 `Attach` 的条目同样禁用 | P0 | 已落地 |
| RD7 | block 撑满 | `block` 使 RadioGroup 宽度撑满父容器、条目 `flex:1` 居中 | 已落地：`WithRadioGroupBlock()` / `SetBlock(v)` / `Block()`；横向条目按 `Weight=1` 等分且内容居中(圆形与按钮样式一致)，竖向保持铺满；运行时切换立即重排重绘 | P1 | 已落地 |
| RD8 | 按钮样式条目 | `Radio.Button` / `optionType="button"` | 已落地：`RadioOptionType`(`Default` / `Button`) + `WithRadioGroupOptionType` / `SetOptionType` / `OptionType`；单独条目可用 `WithRadioButton()`；相邻间距归零成无缝分段组，首尾保留外圆角、中间直角；值语义 / 键盘 / 只读 / 否决 / 禁用 / 校验 / Field 与圆形完全一致 | P1 | 已落地 |
| RD9 | 按钮选中风格 | `buttonStyle: outline \| solid` | 已落地：`RadioButtonStyleOutline`(选中 bg-muted) / `RadioButtonStyleSolid`(选中 bg-primary + primary-foreground)；`WithRadioGroupButtonStyle` / `SetButtonStyle` / `ButtonStyle`，独立条目用 `WithRadioButtonStyle` | P1 | 已落地 |
| RD10 | 按钮尺寸档 | `size: large \| middle \| small`(只对按钮样式生效) | 已落地：`RadioButtonSizeSmall`(28) / `Medium`(32) / `Large`(36) + `WithRadioGroupSize` / `SetSize` / `Size`，独立条目用 `WithRadioButtonSize`；按钮高 / 字号 / 内距与外侧圆角随档位变化，组直下条目高度由组统一更新 | P2 | 已落地 |
| RD11 | focus() / blur() 与焦点回调 | `Radio` 方法 `focus()` / `blur()`；焦点进出事件 | 已落地：`Focus()`(禁用不动作) / `Blur()`(仅在焦点位于本控件时归还宿主窗口，不改选中态)；`OnFocus(func())` / `OnBlur(func())` 在真实焦点进入 / 离开时各触发一次(点击 / 键盘 / 方法调用)，焦点环重绘同步 | P2 | 已落地 |
| RD12 | 表单绑定 | `Form.Item` 绑定单选框 | 已落地：`Field.Attach(Radio / RadioGroup)` 自动级联 invalid / disabled 与焦点环代理；`FieldValue()` 单个选中返回 `"1"`、组返回选中值，必填 = 组内无选中；无需 `valuePropName` 这类映射配置 | P1 | 已落地 |

### 16.3 不搬

- **antd 视觉**：蓝色选中、按钮背景/描边 token、antd 字号与圆角档 —— 按 shadcn 令牌与现有 Toggle / Radio 绘制，不换 antd 皮肤。
- **`classNames` / `styles` 语义 DOM**：`root / icon / label` 与组 `root / item / itemIcon / itemLabel` 的对象 / 函数式样式是 React 概念，不做组件级样式钩子。
- **`name` 与原生表单提交**：桌面无 DOM `input[type=radio]` 分组，组内关系由 `RadioGroup` 结构承担，表单状态由 Field 系列承担。
- **`title` / `id` / `required` / `onChange` 的逐 option 字段**：标题等纯 DOM 属性不做；必填走 Field；单选项回调可用 `AddItem` 返回的 `Radio.OnChange` 或组回调。
- **任意 ReactNode 标签**：`text` 为纯文本自绘；复杂行用 `Radio` + 独立 `Label` / `FieldChoiceCard` 组合。
- **非字符串选项值**：`number` / `boolean` 值统一转 `string`(与 `CheckboxGroup` / `FieldValue` 口径一致)，由调用方格式化。
- **Grid / Col 栅格**：布局归外层流式容器；组只提供 `block` 等分与 `Horizontal` 横向排列。
- **弃用的 `vertical` 别名与独立 `Radio.Button` 类型**：方向由默认竖向 + `SetHorizontal` 表达，按钮样式是 `Radio` 的选项/形态而非第二个类型。

### 16.4 shadcn 映射

```
圆形: ○ 未选(border-input)          ◉ 选中(bg-primary + 白点)   [现有 Radio]
按钮描边: 未选 bg-card/border-input  悬停/选中 bg-muted/foreground
按钮实心: 未选 bg-card/border-input  悬停 bg-muted → 选中 bg-primary + primary-foreground
```

| 部位 | 规格 |
|---|---|
| 按钮壳体 | 高度 28/32/36(Small/Medium/Large)，圆角 RadiusMd / RadiusLg；相连组间距 0，首项外侧角 / 末项外侧角保留，中间项直角；1px 边框；正文文字居中 |
| 按钮状态 | outline 未选 bg-card + border-input、悬停 bg-muted，选中 bg-muted + foreground；solid 未选同上，选中 bg-primary + border-primary + primary-foreground；禁用逐层 50% 且文字与宿主底色预混；invalid 红边 + 常驻红环；focus-visible 灰环与 invalid 同用内缩 3px 的环带画法 |
| 组布局 | 竖向条目铺满整行；横向非 block 按文字自然宽(主题切换重算)；block 横向等分并内容居中；按钮样式相邻无缝且间距恒 0 |
| 条目数据 | `RadioItem{Value, Text, Disabled}` 与逐个 `AddItem` 等价；`Text` 空回落 `Value` |

### 16.5 建议 API

```go
// 已有: Radio / RadioGroup（radio.go / radiogroup.go）
WithRadioInvalid() / WithRadioReadOnly() / SetInvalid / Invalid
SetSelected / Selected / Select / SetReadOnly / ReadOnly / SetDisabled / Disabled
SetFocusRingProxy / SetBackdrop / OnChange / FieldValue / SetFieldState / FieldDisabled

// 新增: Radio 条目选项与焦点（RD2 / RD8–RD11）
func WithRadioDisabled() RadioOption
func WithRadioButton() RadioOption
func WithRadioButtonStyle(s RadioButtonStyle) RadioOption
func WithRadioButtonSize(s RadioButtonSize) RadioOption
func (r *Radio) Focus() *Radio
func (r *Radio) Blur() *Radio
func (r *Radio) OnFocus(fn func()) *Radio
func (r *Radio) OnBlur(fn func()) *Radio

// 新增: Radio 按钮类型（RD8–RD10）
type RadioOptionType int
const (
	RadioOptionTypeDefault RadioOptionType = iota
	RadioOptionTypeButton
)
type RadioButtonStyle int
const (
	RadioButtonStyleOutline RadioButtonStyle = iota
	RadioButtonStyleSolid
)
type RadioButtonSize int
const (
	RadioButtonSizeMedium RadioButtonSize = iota // 32
	RadioButtonSizeSmall                         // 28
	RadioButtonSizeLarge                         // 36
)

// 现有: RadioGroup（已有组值 / 只读 / 否决 / 禁用 / 校验 / 横向 / Field）
AddItem(value, text string, opts ...RadioOption) *Radio
Attach(r *Radio, value string) *Radio
Value() string / SetValue(value string) / OnChange(func(string)) / OnValueChangeVeto(func(string) bool)
SetDisabled(bool) / SetInvalid(bool) / SetSpacing(int32) / SetHorizontal(bool) / SetFocusRingProxy(bool)

// 新增: 批量条目 / block / 按钮样式 / 尺寸 / 焦点环代理
type RadioItem struct {
	Value    string
	Text     string // 空回落 Value
	Disabled bool
}
func WithRadioGroupItems(items ...RadioItem) RadioGroupOption
func (g *RadioGroup) AddItems(items ...RadioItem) *RadioGroup
func WithRadioGroupBlock() RadioGroupOption
func (g *RadioGroup) SetBlock(v bool) *RadioGroup / Block() bool
func WithRadioGroupOptionType(t RadioOptionType) RadioGroupOption
func (g *RadioGroup) SetOptionType(t RadioOptionType) *RadioGroup / OptionType() RadioOptionType
func WithRadioGroupButtonStyle(s RadioButtonStyle) RadioGroupOption
func (g *RadioGroup) SetButtonStyle(s RadioButtonStyle) *RadioGroup / ButtonStyle() RadioButtonStyle
func WithRadioGroupSize(s RadioButtonSize) RadioGroupOption
func (g *RadioGroup) SetSize(s RadioButtonSize) *RadioGroup / Size() RadioButtonSize
```

### 16.6 交互与键盘

- **选择**：鼠标点击任意位置(圆形/文字/按钮)与空格选中；`Enter` 不选中；组内 ↑↓←→ 在可用项间循环移动并选中、Home/End 到首末，跳过禁用项；只读时方向键只搬焦点、换选被否决时还原到上一个被接受的值；程序化 `SetValue` 不触发否决与回调。
- **按钮样式**：同为 `Button_Type_Radio` 载体，共用原生单选互斥 / 空格 / 组内方向键 / 只读回滚 / 否决 / 禁用与校验；按钮组相邻无缝，`Btn` 高度随尺寸档变化，block 横向等分居中；条目文字始终居中。
- **block**：横向等分时每项 `Weight=1` 且内容居中；竖向仍铺满整行；切换 block / 选项形态 / 尺寸会同步重排、更新条目尺寸并重绘；换主题重新量宽。
- **禁用与级联**：`WithRadioDisabled()` / `RadioItem.Disabled` 只影响该条；组级禁用记录各条自身状态，重新启用后恢复；Field 级联走 `SetFieldState`；禁用不触发焦点回调。
- **焦点**：`Focus()` 把键盘焦点搬到条目(禁用时不动作)；`Blur()` 只在焦点在本控件时通过宿主窗口 `SetFocusEle(0)` 归还焦点，不改选中态；`OnFocus` / `OnBlur` 在真实焦点进出时各一次；焦点环仍只由键盘焦点显示，按钮样式与圆形同款。
- **Field**：`Radio` 的 `FieldValue` 选中返回 `"1"`，`RadioGroup` 返回当前组值；`Field.Attach` 自动级联 invalid / disabled，必填校验在组无选中时报错。

### 16.7 落地批次

1. **已有能力** — RD1 / RD2(SetDisabled) / RD4 / RD5 / RD6 / RD12 由现有 `Radio` / `RadioGroup` 承担，已在组件与 demo 中验收。
2. **批次 A(P1)** — 已落地：RD3 批量条目(`RadioItem` / `WithRadioGroupItems` / `AddItems`)、RD7 block 等分(`WithRadioGroupBlock` / `SetBlock` / `Block`)、RD8 按钮样式(`WithRadioGroupOptionType` / `SetOptionType` / `OptionType`、`WithRadioButton`)、RD9 描边/实心(`WithRadioGroupButtonStyle` / `SetButtonStyle` / `ButtonStyle`、`WithRadioButtonStyle`)、RD12 Field 回归。
3. **批次 B(P2)** — 已落地：RD10 尺寸档(`RadioButtonSize` / `WithRadioGroupSize` / `SetSize` / `Size`、`WithRadioButtonSize`)、RD11 焦点(`Focus` / `Blur` / `OnFocus` / `OnBlur`、`WithRadioDisabled`)。
4. 其余按 16.3 不搬；每批落地后更新本表状态 → `已落地`, 完成记录进 [CHANGELOG.md](CHANGELOG.md)，不写日期。

### 16.8 实现前探针验证

- 按钮样式：横向/竖向无缝组的首尾外圆角与中间直角、相邻边单线不叠成 2px；描边选中 bg-muted、实心选中 bg-primary 且文字反色；禁用项 50% 预混、invalid 红边常驻且不压文字；150% DPI 下高度 28/32/36 与文字居中正确。
- block：横向圆形与按钮组按 `Weight=1` 等分、内容居中、右侧不溢出；组宽铺满卡片；竖向保持铺满。
- 批量条目：`Text` 空回落 `Value`、`Disabled` 仅禁用该项；初始值与组回调一致；构造期 `WithRadioGroupItems` 与逐个 `AddItem` 等价。
- 焦点：`OnFocus` / `OnBlur` 在鼠标、Tab、`Focus()` / `Blur()` 下各触发一次；禁用不触发；`Blur()` 后焦点归还宿主窗口且选中态不变。
- 亮 / 暗主题、150% DPI 下按钮组边框 / 圆角 / 环带无漏底色；组容器不出现原生焦点框，按钮与圆形均无布局裁剪。

### 16.9 验收要点

- 批量 options 值 / 顺序 / 禁用 / 初始值 / `OnChange` 与逐个 `AddItem` 一致；`Text` 回落 `Value`。
- 按钮样式组值 / 键盘(空格 + 方向键) / 只读与否决回滚 / 禁用与校验 / Field 必填与圆形单选项一致；描边与实心选中色符合 shadcn 令牌；尺寸档与 block 运行时切换即时重排重绘。
- `Focus` / `Blur` / `OnFocus` / `OnBlur` 行为成对且不改选中态；`SetHorizontal` / `SetBlock` / `SetOptionType` / `SetButtonStyle` / `SetSize` 运行时不丢失选中项与禁用态。
- 既有能力回归：圆形选中/未选/禁用/只读/否决/校验、横向自然宽、Attach 跨层条目、选择卡片指示器、Field 校验与禁用级联、暗色主题与 150% DPI、纯布局元素无原生焦点框。
- `registry.json` 的 `radio` / `radio-group` 闭包不变(只改现有文件)，逐组件单独安装 + `go build ./ui` 通过；demo 表单5 页补按钮样式 / 批量条目 / block 示例卡；`go test ./...` / `go vet ./...` / `go build ./...` 全绿。

## 附录、新组件记录模板

```markdown
## <N>、<组件名>

### <N>.1 结论
一句话: 这个 antd 组件值得借鉴的是什么, 哪些不借鉴。

### <N>.2 特性汲取表
| 编号 | 特性 | antd 语义 | 本库处理 | 优先级 | 状态 |

### <N>.3 不搬
- ...

### <N>.4 shadcn 映射
- 触发区 / 弹层 / 条目 / 状态分别对应哪些现有组件与令牌。

### <N>.5 建议 API
- Go 侧数据模型、配置项、方法。

### <N>.6 交互与键盘
- 打开 / 关闭 / 提交 / 键盘 / 边界。

### <N>.7 落地批次
- 批次 A / B / C ...

### <N>.8 实现前探针验证
- ...

### <N>.9 验收要点
- ...
```
