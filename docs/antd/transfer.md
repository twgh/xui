> 台账索引: [ANTD-AUDIT.md](../ANTD-AUDIT.md)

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
4. 其余按 13.3 不搬(TR13 / TR15 / TR17 等)。每批落地后: 更新本表状态 → `已落地`, 完成记录进 [CHANGELOG.md](../CHANGELOG.md); 不写日期。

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
- 文档同步: [DESIGN.md](../DESIGN.md) 组件表 + 语义汇总 + 变体映射 + 已知差异、[README.md](../../README.md) 组件表、[CHANGELOG.md](../CHANGELOG.md) 完成记录、[HANDOFF.md](../HANDOFF.md) 组件覆盖计数。
- 回归与分发: 新增 `transfer.go` / `transfer_test.go`, 改 `demo/form2page.go` / `registry.json`(新增 `transfer` 闭包 `transfer.go` + `textopt.go` + `cursor.go`, deps 空), 临时项目 `add transfer` 与 `add --all` 后 `go build ./ui` 均通过; 150% DPI 亮 / 暗主题实机验证; 单元素自绘无装饰子元素; 新增踩坑记入 DESIGN 第八节 245 / 246 与索引。

