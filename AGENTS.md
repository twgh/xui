# AGENTS.md — xui 项目会话规则

shadcn 风格的 xcgui 自绘组件库(copy-not-install 分发)。**本文件只放硬规则与"去哪查",不做内容副本**:

- **docs/HANDOFF.md** — 当前进度 / 待办 / 仓库结构 / 常用命令 / 视觉验证工作流;仓库内部的事只写这里
- **docs/CHANGELOG.md** — 按时间记录的完成 / 修复条目(现象、根因、验收);新条目加在最上面。**只在这两份里写日期与报障时间线**, DESIGN/README/源码注释都不写
- **docs/DESIGN.md** — 自定义指南:**会和 `docs/DESIGN-PITFALLS.md` 一起随 `xui init` 拷进用户项目的组件目录(默认 `ui/`, 目录名可改)**,所以按"给使用者读"写 —— 架构原理(一~四节) + 第八节踩坑**索引** + 本库依赖的 xcgui API 清单(第九节, **不是 xui 组件的 API 清单**);**交互语义权威汇总在第四节末**;**第五节不抄 CLI 帮助文本**(命令与开关清单只在 `xui --help`: 本文随数据源下发、用户的二进制可能是上个 tag 的, 抄一份就会跑到人前面;第五节只写清单之外的语义与边界)。不写日期/报障时间线/待办/发布流程/仓库结构(那些进 HANDOFF / CHANGELOG);**也不写内部验证过程与仓库流程**(探针/demo/验收清单/上游参考同步/pnpm/测试文件名/本地参考实现路径)——只写用户能用的结论与做法;章节与条目编号稳定,只增不改(源码注释与用户项目都靠编号引用)。**文件引用一律写同目录的裸文件名(`button.go`), 不写 `ui/button.go`** —— 用户目录不一定叫 ui
- **docs/DESIGN-PITFALLS.md** — **DESIGN.md 第八节的完整条目**(现象 / 根因 / 修法 / 实测), 编号与 DESIGN.md 的索引一一对应。DESIGN.md 为了体积只留编号 + 标题。**本文里的「见 DESIGN N」「见 DESIGN 8.N」按编号指这份文件的第八节**, 带小节号的引用(如 `DESIGN 3.2` / 第四节末)才指 DESIGN.md 本体
- **docs/ANTD-AUDIT.md** — Ant Design 组件特性借鉴台账索引(组件清单 + 新组件模板, 内部台账, **不随 `xui init` 下发**); 每个组件正文在 `docs/antd/<组件名>.md`(kebab-case, 一节一文件): 记「汲取哪些交互语义 / 不搬哪些 / 落地批次 / 探针验证点」; **后续 antd 组件特性分析一律加这里**, 不写进 DESIGN / README
- **README.md** — 面向用户的安装与用法;**用户项目的 README 会被改写, 所以生成的用法说明要随 `init` 下发一份 `AGENTS.md`**(`init -n` 到项目根, `init [目录]` 到组件目录), 不依赖 README 留存。**只写"怎么用", 不写"我们为什么改成这样"**:修复史/报障时间线/设计动机(`以前…`、`那是错的`、`是骗人`、`不该…`)一律进 CHANGELOG,机制与原理进 DESIGN —— 它们对用户没有操作价值, 只会把 README 拖长。**同一份约定只留一处权威**:CLI 开关清单与改动判定以 `xui --help` 为准, `-j` 的 JSON 字段表只在 README(别处不再抄一份),组件的完整选项/方法指向 pkg.go.dev 与源码注释(DESIGN 第九节是 **xcgui** 的 API 清单, 不要拿它当 xui 组件的 API 指针)
- 本地 shadcn 参考实现(`D:\GOProject\src\ui\shadcn\src\components\ui\*.tsx`,令牌在 `src/index.css`)是交互语义的**唯一权威**, 项目已切到 **base-nova** 风格: 新组件/新交互一律对照 base; DESIGN 参考列里的 `radix-nova` 只是旧批次组件的历史出处, 不是改回去的理由

## 硬规则

- **绘制坐标是逻辑像素**:`XEle_GetClientRect` 返回未缩放矩形,框架渲染时统一 DPI 变换;自绘**禁止**再按 DPI 预缩放(见 DESIGN 6/10)
- **组件禁止缓存颜色**:paint 回调里 `xui.Current()` 实时取令牌;需要同步原生 API 的颜色用 `xui.OnThemeChangeFor(元素句柄, fn)`(元素销毁时自动反注册;仅非元素的长生命周期订阅才用裸 `OnThemeChange`)(见 DESIGN 3.2/3.3)
- **事件一律 `AddEvent*` 系列**(有 2000 回调上限问题);不用背景管理器管理组件外观(见 DESIGN 2/3)
- **自绘组件的可聚焦根元素要 `xui.AttachWindow(h, true)` 登记为 Tab 站点**: xcgui 原生 Tab 只在同一父容器内循环, 运行时的跨层遍历只收原生交互控件与显式登记的普通 Element(纯布局/装饰元素不要登记, 见 DESIGN 218)
- **纯装饰 / 纯布局的普通 Element 必须关掉焦点三件套**:`EnableMouseThrough(true)` + `EnableFocus(false)` + `EnableDrawFocus(false)`。xcgui 的普通 Element 默认**可聚焦并画系统高亮焦点框**,1px 分隔线、占位块、容器空白被点到就会冒出一圈蓝框(禁用态最容易点到,见 DESIGN 210)
- **手写探针程序做视觉/像素验证时,UI 进程必须真正激活**:`SetForegroundWindow` 常被前台锁拒绝,先 `ShowWindow(SW_MINIMIZE)` → `SW_RESTORE` → `SetForegroundWindow`;带坐标的 `SendMessage(WM_LBUTTONDOWN)` / `WM_MOUSEWHEEL` 要先把光标 `SetCursorPos` 到目标点(xcgui 按光标位置命中)。抓窗口自身内容用 `PrintWindow(hwnd, hdc, 2)`,不受遮挡影响
- **渲染固定 Direct2D**:`app.New(true)`,demo 是标准样板(含无图标无三键标题栏样式,见 DESIGN 38)
- **改交互语义前**:先查 DESIGN 第四节末的语义汇总表,再读本地 shadcn 源码 —— 勿凭记忆改动
- **用户可见的文件禁止出现内部台账编号与更新记录**:`DESIGN.md` / `DESIGN-PITFALLS.md` / README / 组件源码注释 / demo 文案只写用户能查证或行动的内容。`(S6)` / `(TT1 / TT2)` / `(BA1)` 这类编号只在内部 `docs/COMPONENT-AUDIT.md` 定义、不随组件下发, 一律不写; 报障时间线、探针/demo/验收/`go test`、"以前/早期"修改史、发布/tag 流程、未来待办也不写(内部记录进 COMPONENT-AUDIT / CHANGELOG / HANDOFF)。**实现层面的 why 写进源码就地注释**; DESIGN-PITFALLS 只收**可复用**的行为坑, 源码注释已完整记录的实现细节不再单列。`_test.go` 注释可保留编号(测试文件不下发)
- **界面布局禁止绝对坐标**:窗口/页面/卡片全部走流式布局。三条会踩的语义 —— ① `Fill` 是"父级整尺寸(减自身边距)"**不是剩余空间**, 竖向堆叠用它必溢出;② 要"剩余"用 `Weight`, 但它只在**父级尺寸确定**(窗口直属 / Fixed / Weight 解析值)时生效, 父级是 `Fill`/`Auto` 时恒为 0(所以竖向主链从窗口开始一路 `Weight`, 中间别垫 `Fill` 容器);③ 卡片高度要随内容就用 `Auto` 自撑, 要长高的面板则整条链全 `Weight`(见 DESIGN 8.55/8.56, 样板 `demo/main.go`)
- **Auto 高的卡片, 外面那一层(行里的"列")高度也必须是 `Auto`**: 列高用 `Fill`/`Weight`/`Fixed` 时, 卡片内容区里的整宽控件(原生 `Edit`/`ComboBox`/分隔线)会按**卡片宽**排版, 右边缘压到卡片边框上;中间也**不要**再垫一层, 行高也别用 `Auto`(Auto 行里 `Weight` 宽的列会塌成 0 宽)。栅格一律"一行 + `Weight` 宽的 `Auto` 高列 + 卡片竖排", 见 DESIGN 8.59
- **容器的内边距禁止用子项外边距表达**: 左右内边距必须用元素 `SetPadding(l,0,r,0)`, 上下才用布局项外边距(计入 Auto 高)。四边都用外边距时, 容器被 Fill 宽排过后, 子项的 Fill 会按父级全宽解析、向右溢出(卡片 ContentStack / Alert / Empty / Command / Popover 内容区都踩过, 见 DESIGN 8.129)。改用元素 padding 后, **嵌套 Weight 列的 Fill 子项会变 0 宽**: 这些列要按 DESIGN 8.101/8.130 在尺寸事件里把 Fill 子项锁 Fixed(锁过的子项要记录, 后续 resize 继续更新)
- **页面/长内容一律用 `ui.ScrollArea` 滚动容器**(原生 `LayoutFrame` 载体), 不要再靠 `EnableOverflowHide` 把高出来的内容裁掉。两种形态 —— ①**自撑型**(默认): 内容区 `Auto` 高、比视口高就出滚动条, 页里的**行高也必须写 `Auto`**(行高写 `Weight`/`Fill` 在 Auto 内容里塌成 0, 整段消失);②**铺满型**(`SetContentFill()`): 内容区 = 视口高, 行/列/卡片整链 `Weight`, 表格/树这类面板才跟随窗口长高, 代价是页面不滚(见 DESIGN 8.66)
- **`registry.json` 的组件 key 一律 kebab-case**: 与 shadcn 文档路径同名(`navigation-menu` / `date-picker` / `scroll-area` / `button-group` / `radio-group`), 不写连写名(`navigationmenu`、`datepicker`);Go 文件名与类型名不能带连字符是另一回事(`navigationmenu.go` / `DatePicker`)。CLI 的大小写与连字符容错(`xui add datepicker` 也能装)只是给用户的容错, **不是命名许可** —— 新组件仍按 kebab-case 起 key
- **`registry.json` 的 `cliChange` 是升级提示的唯一依据, 只在真改了 CLI 时才抬**:它 = CLI 最后一次改动的 tag(改 `cmd/xui` 的命令行为 / 内嵌模板 / 资源才算;只改组件、只改设计文档、机械抬 `fallbackXuiVersion` 与 `runtime` 都不算, 留着不动)。设计文档(`docs/DESIGN*.md`)与组件**同源**, 由数据源下发(`docContent` 走 `src.read("docs/...")`, 拉不通才退回 CLI 自带并 warn), 所以发新 tag 不等于"用户的 CLI 该升级了" —— 以前那种"每条命令都按 @latest 提示有新版"是噪音。顺序仍与 `runtime` 一致(先打 tag, 同一批改它);忘抬只是少提示一次, 不影响装组件。**但没打的 tag 一律不许提前写**:提示是"装的版本 < `cliChange`"的状态比较而不是事件, 等发出来再抬一个用户都不会漏, 而写一个还不存在的版本号 = 用户 `self-update` 只装到 @latest、永远达不到依据、每条命令闭不了嘴。见 HANDOFF「发布流程」
- **`registry.json` 的 `runtime` 每次发布都要抬成刚发的 tag**(= 与 main 上组件**配套**的运行时版本, 不只是"最低要求"):组件跟 `main` 下发、运行时 `github.com/twgh/xui` 按 tag 取, 落后就等于让用户少拿运行时的修复;只改 CLI、没动组件也照样抬。顺序: 先打 tag, 同一批把 `runtime` 改成它(schema 有校验, CI 用这个 tag 逐组件编译, 写早了会红)。CLI 的 `add`/`update`/`init` 会据此把用户项目 `go.mod` 的依赖抬上去(`--dry-run` / `--no-install` / 本地 `replace` 时不动)。见 HANDOFF「发布流程」与「依赖回归」
- **有 computer-use-windows 技能就优先用它**(桌面截图 / 点击 / 输入 / 切前台 / 视觉验证等): 先加载该 skill 再按文档使用; 调它的 MCP 工具前必须先 `request_access` —— 任何截图/点击/输入/切前台之前, 按文档传入应用名与理由申请白名单;白名单为空时 `screenshot` 等工具会直接失败。**不要跳过技能文档直接调 MCP 工具**

## 运行时基建(踩过坑, 照做)

- **hover 过渡**一律用运行时 `xui.Hover(hEle, 悬停中)` / `xui.HoverItem(hOwner, 索引, 悬停中)` 取值 + `xui.Fade(静止色, 悬停色, hv)` 取色(叠加层用 `ScaleAlpha(hv)`);**不要在组件里自己起定时器或缓存过渡值**(见 DESIGN 45)
- **过渡键分两种**: 元素/索引这类**稳定键**用 `xui.Hover` / `Presence`(同键复用, 反向过渡要接着跑); **每次交互都要开始一段新过渡**的(导航菜单换页 / 抽屉拖拽回弹 / 轮播滑动)必须用 `xui.PresenceOnce` —— 常规 `Presence` 的到位条目永驻表里, 新键一多内存与每帧遍历成本就随交互次数线性上涨, 且窗口销毁不会自己摘(见 DESIGN 183)。弹层/通知被直接销毁(没走退场)时用 `xui.DropPresence(hOwner, key)` 清掉自己那条
- **应用初始化 `a.SetPaintFrequency(10)`**:xcgui 默认有 30ms 重绘节流(hover 过渡只有约 5 帧的根因),设 10 后实测 30.9 → 59.0 fps。`XC_SetTextRenderingHint` 在 D2D 下是空操作,不要用(见 DESIGN 46)
- **非激活窗口光设 `WS_EX_NOACTIVATE` 不够**:显示时不抢焦点, 但用户点里面的元素时 xcgui 会自己把窗口顶到前台(正在输入的窗口丢焦点)。非激活弹层/自建窗要在 `AddEvent_WindProc` 里接 `WM_MOUSEACTIVATE` 返回 `MA_NOACTIVATE`(点击照常到元素, 见 DESIGN 181)
- **弹层/对话框进出场**用 `xui.Presence(...)` + `SetElementsAlpha / FadeWindowAlpha / SlideWindowAlpha`,**不要自己起定时器**;键一律 `xui.NextPresenceKey()` 取(**禁止各组件自起计数器**: 都从 1 开始会在同一宿主窗上撞车, 新弹层停在 alpha 下限 = 全透明但仍吞点击, 见 DESIGN 70);过渡挂**宿主窗口**、别挂弹层小窗;**异型透明窗(`Window_Transparent_Shaped`)上不要用整窗 alpha 做动画** —— 它只认第一次调用、之后永远冻结, 淡入淡出改成元素 alpha(见 DESIGN 8.57);**组件自建的弹层小窗不在主题管理器的重绘清单里, 要自己 `OnThemeChangeFor` 订阅并重绘**(否则切主题时挂在屏幕上的弹层还是旧配色, 见 DESIGN 8.58);窗口 alpha 永远不精确 = 0(0 会让 xcgui 停止合成);要 Win32 HWND 用窗口 wrapper 的 `GetHWND()`,别拿 xcgui 窗口句柄喂 `XWidget_GetHWND`(弹模态错误框,表现为"点了没反应")(见 DESIGN 47)

## 常用命令

```bash
go build -ldflags="-s -w -H windowsgui" -trimpath -o demo/demo.exe ./demo && demo\demo.exe   # demo = 全组件视觉验证目标
cd D:\GOProject\src\ui\shadcn && pnpm dev    # shadcn 参考实现, localhost:5173
go run ./cmd/xui list                        # CLI 本地测试
go test ./...                                # 图标解析器 + 资源完整性 + 缓动曲线
```

## 工作流惯例

- 视觉改动必须截图放大验证:主模型有视觉就直接看 + crop 放大;像素级数值用脚本(PIL)测量,不靠目测;无视觉的模型用 vision CLI(`C:\Users\twgh\AppData\Local\agent-vision-toolkit\bin`)(完整流程见 HANDOFF)
- **每加组件/跨文件助手就跑「逐组件单独安装 + 编译」**(改 `registry.json` 同理):在临时项目里 `add` 闭包(改 registry 再 `add --all`)后 `go build ./ui`。临时项目必须先有 go.mod;步骤见 `docs/HANDOFF.md` 的「依赖回归」——这是固定流程,不是发布前检查
- 疑难渲染问题写探针程序二分定位,完事删除;探针必须 `xc.InstallErrorHook()` + 退出前销毁窗口,且要 `a.Run()` 泵消息(否则 xcgui 弹"窗口没有销毁"模态框、`AfterFunc`/reflow 不执行)
- 每次发现 xcgui 未文档化的行为,补进 `docs/DESIGN-PITFALLS.md` 第八节(新条目编号往后排;交互语义类补进 `docs/DESIGN.md` 第四节末的表) —— 按用户可读写:现象 / 根因 / 修法,不写日期与报障时间线;**同一批把编号 + 标题加进 `docs/DESIGN.md` 的第八节索引**(两处编号必须一一对应,少了索引这条就查不到)。**子条目缩进 = 编号位数 + 2 空格**(两位编号 4 空格、三位编号 5 空格):Markdown 有序列表的内容缩进随编号位数增长,`100.` 之后仍用 4 空格会把子条目渲染成缩进代码块
- **源码注释只写经验/踩坑,不写工作记录**:说明"为什么这样做、踩过什么坑、怎么绕"可以,但**不要出现日期**("2026-10-19")与"用户报障/用户录屏/第 N 次报障"这类时间线措辞 —— 这是开源仓库,代码里是知识,时间线只留在 `docs/CHANGELOG.md`(DESIGN 会随 `xui init` 拷给用户,同样不写)
