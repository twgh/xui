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
>
> **文件结构**: 本文件是索引(用途 + 组件清单 + 新组件模板); 第二节起每个组件一节一个文件, 放在 [antd/](antd/) 下(文件名同组件 kebab-case, 如 `antd/radio.md`)。跨节引用仍按节号在组件清单里定位。

## 一、组件清单

| # | Ant Design 组件 | 文档 | 本库对应 | 状态 | 备注 |
|---:|---|---|---|---|---|
| 1 | [Cascader 级联选择](antd/cascader.md) | [cascader-cn](https://ant.design/components/cascader-cn) | `cascader` | 已落地 | 见第二节; P0 单选核心 + P1 搜索 + P2 多选 + 动态加载 / 内嵌面板全部落地 |
| 2 | [AutoComplete 自动完成](antd/auto-complete.md) | [auto-complete-cn](https://ant.design/components/auto-complete-cn) | `autocomplete`(新建，复用 `combobox` 弹层 / 过滤) | 已落地 | 见第三节; 自由文本 + 实时建议 + 选中回填; AC1–AC12 全部落地 |
| 3 | [Checkbox 多选框](antd/checkbox.md) | [checkbox-cn](https://ant.design/components/checkbox-cn) | `checkbox`(已有 Checkbox / CheckboxGroup) | 已落地 | 见第四节; 核心三态 + 组联动已有，补齐批量选项 / 横向布局 / 禁用计数 / 焦点回调 |
| 4 | [DatePicker 日期选择框](antd/date-picker.md) | [date-picker-cn](https://ant.design/components/date-picker-cn) | `date-picker`(已有 DatePicker / Calendar / TimePicker) | 已落地 | 见第五节; 批次 A/B/C 全部落地(粒度 / 格式 / 清除 / 边界 / 尺寸 / 页脚 / 面板控制 / 焦点 / 键盘 / 空端与端点锁定 / 悬停预览 / 周数列) |
| 5 | [Slider 滑动输入条](antd/slider.md) | [slider-cn](https://ant.design/components/slider-cn) | `slider`(已有 Slider) | 已落地 | 见第六节; 批次 A–D 全部落地(刻度 marks·dots·included / startPoint / 数值 Tooltip / keyboard 开关 / 逐 handle 禁用 / 整段拖拽 / 动态增减节点 / 焦点回调) |
| 6 | [TimePicker 时间选择框](antd/time-picker.md) | [time-picker-cn](https://ant.design/components/time-picker-cn) | `time-picker`(已有 TimePicker) | 已落地 | 见第七节; 批次 A(P1 核心补齐) / B(P2 面板增强) / C(P2 结构扩展: 可输入形态 / 范围时间) 全部落地(格式与秒列 / 步长 / 禁用时间 / 清除钮 / 尺寸 / 禁用 / 键盘 / 12 小时制 / 开合定位 / 焦点 / 预览 / 页脚此刻 / 默认打开值 / 滚动即改 / 可输入 / 范围) |
| 7 | [Pagination 分页](antd/pagination.md) | [pagination-cn](https://ant.design/components/pagination-cn) | `pagination`(已有独立组件，另 `datatable` 页脚承担表格分页) | 已落地 | 见第八节; 基础 / 折叠 / 四种形态 / 键盘已有，每页条数切换与总数由 `DataTable` 页脚承担; 批次 A(PAG5 / PAG6 / PAG8 / PAG9)与批次 B(PAG4 / PAG10 / PAG11 / PAG12)全部落地 |
| 8 | [Dropdown 下拉菜单](antd/dropdown.md) | [dropdown-cn](https://ant.design/components/dropdown-cn) | `menu`(已有 Menu / ContextMenu, 不新增组件; 触发区与分裂按钮用 `button` / `button-group` 组合) | 已落地 | 见第九节; 条目 / 多级 / 12 向定位 / 右键触发 / 可选(Check·Radio) / 禁用 / 开合回调已由现有 `menu` 承担; 分裂按钮与 loading 用 `ButtonGroup + Button + Menu` 组合; 悬停触发 / 箭头 / 自定义内容不搬; 探针确认原生菜单选择事件在关闭后异步派发、受控保持打开不做(见 9.8); demo 对照示例已补 |
| 9 | [Menu 导航菜单](antd/menu.md) | [menu-cn](https://ant.design/components/menu-cn) | `navigation-menu` / `menubar` / `sidebar` / `menu`(已有，不新增组件) | 已落地 | 见第十节; 顶部导航 / 菜单栏 / 内嵌侧栏 / 缩起图标栏由现有组件分担; 批次 A 既有能力对照、批次 B 顶部当前项选中态、批次 C 水平溢出折叠（固定省略号 + MaxWidth）均已落地 |
| 10 | [Tabs 标签页](antd/tabs.md) | [tabs-cn](https://ant.design/components/tabs-cn) | `tabs`(已有 Tabs / TabsItem, 不新增组件) | 已落地 | 见第十一节; 受控值 / 禁用 / 行内图标 / 键盘 / 值语义 / 面板显隐 / 指示条滑动 / 点击回调 / 可关闭与可新增页签(批次 A–C)均已落地; 卡片外观 / 尺寸档 / 滑动与折叠菜单 / 自定义页签头不搬 |
| 11 | [ColorPicker 颜色选择器](antd/color-picker.md) | [color-picker-cn](https://ant.design/components/color-picker-cn) | `color-picker`(已有 ColorPicker) | 已落地 | 见第十二节; 触发区 + SV 方块 / 色相条 / 预设色 / Hex 输入已有; 批次 B(完成事件 / 清除 / 开合回调 / 尺寸与禁用 API / Field)与批次 C(编码格式 / 透明度 / 分组预设 / 定位 / 焦点 / 键盘 / 紧凑触发区)全部落地; 渐变色 / Color 对象 / panelRender / hover 触发不搬 |
| 12 | [Transfer 穿梭框](antd/transfer.md) | [transfer-cn](https://ant.design/components/transfer-cn) | `transfer`(新建) | 已落地 | 见第十三节; 双栏穿梭 / 全选三态 / 搜索 / 单向 / 分页 / 校验与 Field / 键盘全部落地; 自定义渲染 / 自定义操作文案 / 样式钩子不搬 |
| 13 | [InputNumber 数字输入框](antd/input-number.md) | [input-number-cn](https://ant.design/components/input-number-cn) | `input-number`(新建，基于 `input` 的壳体 / 原生 Edit / 附加件钩子) | 已落地 | 见第十四节; 值域·步进·精度 / 高精度 stringMode / formatter·parser·decimalSeparator / 清除 / 滚轮 / 失焦提交 / 拨轮 / 前缀后缀 / 尺寸 / 校验与 Field / 键盘与焦点全部落地; 形态变体 / 样式钩子 / addon / warning 不搬 |
| 14 | [Mentions 提及](antd/mentions.md) | [mentions-cn](https://ant.design/components/mentions-cn) | `mentions`(新建，复用 `input` 多行壳体 + `popoverPanel` 弹层 + `ScrollArea`) | 已落地 | 见第十五节; 前缀触发 / 多前缀 / 过滤 / 选中回填与 split / OnSearch 异步 / 键盘 / 自动大小 / 定位 / 清除 / 校验·禁用·只读与 Field / ParseMentions 全部落地; 形态变体 / 样式钩子 / JSX Option / warning 不搬 |
| 15 | [Radio 单选框](antd/radio.md) | [radio-cn](https://ant.design/components/radio-cn) | `radio` / `radio-group`(已有 Radio / RadioGroup) | 已落地 | 见第十六节; 组值 / 禁用 / 只读 / 校验 / Field / 键盘已有; 补齐批量 options / block / 按钮样式(描边·实心·尺寸) / 焦点回调; 样式钩子与 DOM 属性不搬 |
| 16 | [Select 选择器](antd/select.md) | [select-cn](https://ant.design/components/select-cn) | `select`(已有 Select，另 `combobox` / `autocomplete` 分担可搜索 / 自由输入) | 已落地 | 见第十七节; 单选核心已有; 补齐多选(点击切换 / chips / maxCount / maxTagCount / 退格) / 标签与分词 / 搜索过滤排序与空态 / 清除 / 加载 / 前后缀 / focus·blur·scrollTo / 焦点与高亮回调; 形态变体 / 自定义渲染 / 虚拟滚动 / React DOM 属性不搬 |
| 17 | [Switch 开关](antd/switch.md) | [switch-cn](https://ant.design/components/switch-cn) | `switch`(已有 Switch) | 已落地 | 见第十八节; 受控 / 禁用 / 尺寸 / 校验与 Field 已有; 补齐轨道文案 / 加载态 / 点击回调 / 焦点方法与回调; 任意 ReactNode / 样式钩子不搬 |
| 18 | [TreeSelect 树选择](antd/tree-select.md) | [tree-select-cn](https://ant.design/components/tree-select-cn) | `tree-select`(新建，复用 Select 触发区壳体 / popoverPanel / ScrollArea; 勾选三态与 Cascader 同口径) | 已落地 | 见第十九节; 树数据与单选 / 普通多选 / 复选级联 + 回填策略 / strictly / 搜索保留祖先全展开 / 展开控制 / 动态加载 / 清除 / 前后缀 / 键盘与焦点方法; 形态变体 / treeLine / 自定义渲染 / 虚拟滚动 / React DOM 属性不搬 |
| 19 | [Badge 徽标数](antd/badge.md) | [badge-cn](https://ant.design/components/badge-cn) | `indicator`(新建，含 `Indicator` + `Ribbon`; 另 `badge` 是 shadcn 标签式徽章) | 已落地 | 见第二十节; 包裹定位 / 计数·showZero·overflowCount / 小红点 / 状态点 + processing 扩散环 / 独立形态 / 颜色(13 预设 + 任意色) / offset / size / 原生 title / Ribbon 缎带(start·end + color)全部落地; 滚动数字动效 / 样式钩子 / ReactNode / 独立形态 offset 不搬 |
| 20 | [Card 卡片](antd/card.md) | [card-cn](https://ant.design/components/card-cn) | `card`(已有 Card，含 CardHeader / Footer / Image / FullBleed) | 已落地 | 见第二十一节; 组合结构 / 尺寸与 spacing 已有; 补齐底部操作组 actions / 形态变体 outlined·borderless·inner / hoverable 悬停 / loading 骨架占位 / Card.Meta / Card.Grid; 页签卡片由 Card + Tabs 组合承担; 样式钩子 / 任意 ReactNode / 旧别名不搬 |
| 21 | [Descriptions 描述列表](antd/descriptions.md) | [descriptions-cn](https://ant.design/components/descriptions-cn) | `descriptions`(新建) | 已落地 | 见第二十二节; 标题/额外槽位、items 条目、column 与响应式断点、跨列 span 与 filled、水平·垂直、带边框(标签底+网格+圆角)、冒号、三档尺寸与运行时 Set* 全部落地; 任意 ReactNode 内容 / 样式钩子 / 响应式 span / JSX 写法不搬 |
| 22 | [Image 图片](antd/image.md) | [image-cn](https://ant.design/components/image-cn) | `image`(新建) | 已落地 | 见第二十三节; 缩略图(本地文件/已解码图/字节) + 占位/失败兜底 + 点击预览(遮罩/缩放/旋转/翻转/拖拽/重置) + 多图组 + 运行时 Set* 全部落地; 自定义 ReactNode 渲染 / 样式钩子 / 远程 URL / 遮罩模糊 / 触摸手势不搬 |
| 23 | [Popover 气泡卡片](antd/popover.md) | [popover-cn](https://ant.design/components/popover-cn) | `popover`(已有 Popover / PopoverHeader / Title / Description) | 已落地 | 见第二十四节; 基础卡片 / 12 向定位与翻转 / 点击与受控 / ESC 已有; 补齐多触发(`hover` / `focus` / `click` / `contextMenu` 可组合)、悬停延时、悬停与焦点不抢焦点、关闭即销毁 `destroyOnHide`; 箭头 / 自定义底色 / 样式钩子 / ReactNode / fresh 不搬 |

> 新组件: 在上表末尾追加一行, 在 `docs/antd/` 新建同名文件(文件名与组件 kebab-case 对应, 格式见文末模板), 并在文件开头加一行返回本索引的链接。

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
