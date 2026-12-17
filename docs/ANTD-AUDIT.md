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
