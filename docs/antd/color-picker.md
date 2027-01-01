> 台账索引: [ANTD-AUDIT.md](../ANTD-AUDIT.md)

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
4. 其余按 12.3 不搬(CP8 / CP17 / CP18 / CP19 等)。每批落地后: 更新本表状态 → `已落地`, 完成记录进 [CHANGELOG.md](../CHANGELOG.md); 不写日期。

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

