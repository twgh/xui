# CHANGELOG — 已完成记录

> 按时间记录的完成 / 修复条目, 保留现象、根因、修法与验收证据(新条目加在最上面)。
> 当前状态 / 待办 / 命令 / 仓库结构 / 验证与发布流程在 [HANDOFF.md](HANDOFF.md); 设计原理与踩坑索引在 [DESIGN.md](DESIGN.md), 踩坑完整条目在 [DESIGN-PITFALLS.md](DESIGN-PITFALLS.md)。

**已完成(括号里是根因/踩坑所在的 DESIGN 第八节条目号)**:

- ✅ **Popover 焦点触发: 切其它应用弹层立即收起、切回不重开、点触发区不再时开时不开(2027-01-02, DESIGN 第八节 258)**:
  - **现象**: 焦点触发的 Popover 打开后点击其它软件窗口, 弹层拖到最后一个才消失; 切回本窗口后弹层又自己弹出来; 左键点触发区有时能打开、有时点了没反应(尤其点空白关闭后再点触发区)。
  - **根因**: ① 宿主窗口失焦后 xcgui 不清 `XWnd_GetFocusEle`, `focusStays()` 误以为焦点还在触发区; 而悬停 / 焦点打开的弹层不抢焦点, 宿主失焦时弹层窗口也不会收到自己的 `KillFocus`, 没人关它; ② 窗口重新激活时 xcgui 把焦点还给触发区并再派发一次 `SetFocus`, 被当成新的聚焦重开弹层; ③ 点空白关层只关弹层、焦点仍留在触发区按钮上, 再点它不会再发 `SetFocus`, 纯 Focus 触发就没有入口; 旧面板正被失焦关闭时点击打开也会随消息顺序时有时无。
  - **修法**: 宿主窗口 `KillFocus` 置 `skipRestoreFocus` 并 `AfterFunc(0)` 延后确认前台不是弹层窗口就立即 `requestClose`; `focusStays()` 要求前台是宿主或弹层窗口; 触发区 `SetFocus` 消费 `skipRestoreFocus` 不重开, 按 Tab / 点击宿主或触发区时清标记; 纯 Focus 触发补触发区 `LButtonDown`: 清标记并延后一帧在旧面板收尾后若仍未打开则补开(同配 Click 时不绑, 鼠标点击交给点击开合)。
  - **验收**: demo 基础3 实机(150% DPI): 打开「焦点触发」后点开 Notepad, 弹层随切窗立即消失; 切回 demo 不再重开, 再点「聚焦打开」正常弹出; 点空白关闭后多轮「点触发区 → 点空白 → 再点触发区」每次都能打开; 打开后点卡片内容保持打开; 悬停 / 右键 / 点击触发与 HoverCard 无回归; `go test ./...` / `go vet ./...` / `go build ./...` 全绿.

- ✅ **antd Popover 台账与组件补全: 多触发(hover / focus / click / contextMenu 可组合) + 悬停延时 + 关闭即销毁 + demo 基础3 对照示例(2027-01-02)**:
  - **台账**: 新增 [docs/antd/popover.md](antd/popover.md) 第二十四节(24.1–24.9)与 [ANTD-AUDIT.md](ANTD-AUDIT.md) 组件清单第 23 项: POP1 基础 `title/content` / POP2 12 向 placement 与贴边翻转 / POP3 trigger 多选 / POP4 hover 延时 / POP5 focus / POP6 contextMenu / POP7 受控与 `defaultOpen` / POP8 `destroyOnHidden` / POP14 键盘可访问性已落地; POP9–POP13 不搬(箭头 / 自定义底色 / `fresh` / align·zIndex / 样式钩子与 React 写法).
  - **组件**(`components/popover.go`, 不新增文件与 registry 条目): `PopoverTrigger`(Click 默认 / Hover / Focus / ContextMenu) + `WithPopoverTrigger(...)`(去重保序, 空列表回落 Click), `WithPopoverMouseEnterDelay / WithPopoverMouseLeaveDelay`(默认 100ms), `WithPopoverDestroyOnHide()`; Hover 用宿主窗口级 `MouseMove` 命中触发区矩形(ScrollArea / 嵌套行里的触发区也生效), 指针移进卡片由卡片窗口 `MouseMove` 取消关闭计时、`MouseLeave` 重新调度, 关闭前每 120ms 轮询确认指针不在触发区与卡片窗口内; Focus 在触发区 `SetFocus` 打开、`KillFocus` 延迟 120ms 确认焦点仍在触发区子树或弹层窗口为前台(同配 Click 时鼠标焦点交给点击开合, 键盘 Tab 仍走 Focus); ContextMenu 在宿主窗口 `RButtonUp` 命中触发区矩形, 右键别处收起; Hover / Focus 以 `SW_SHOWNOACTIVATE` 显示且跳过初始聚焦(不抢焦点, 点进内容才激活面板), Click / ContextMenu / `Open` 保持激活 + `InitialFocus`; ESC 在宿主聚焦时由宿主窗口 KeyDown 兜底关闭; `destroyOnHide` 关闭即摘掉面板/内容引用并下一轮消息销毁旧窗, 下次打开重跑 `WithPopoverContent` 构建回调。
  - **实现要点**: `hostWindowOf` 改用 `xui.HostWindowOf`(原 `XWidget_GetHWINDOW` 对 ScrollArea 内触发区返回子窗口小值, 挂在它上面的宿主 MouseMove / RButtonUp / KeyDown 全部收不到, 见 DESIGN 第八节 188 附近同款坑); `pointInElement` 从 `hovercard.go` 挪到 `popup.go` 共用(两组件闭包都带 `popup.go`, 不增登记); 未配 Click 触发时点击触发区本身不收起面板(宿主 `WM_LBUTTONDOWN` 命中触发区时放行)。
  - **demo / 文档**: demo 基础3「弹出层」卡补第二行示例(悬停打开 / 悬停 + 点击 / 聚焦打开 / 右键打开 / 关闭即销毁 + 构建次数状态 Label); DESIGN 组件技术路线 / 语义汇总 / 组件 API / 已知差异同步, README 无新组件不变。
  - **验收**: 新增 `TestNormalizePopoverTriggers` / `TestPopoverTriggerOptions`; `go test ./...` / `go vet ./...` / `go build ./...` 全绿; 临时项目单独 `add popover`(popover.go + popup.go + label.go + group.go)与 `add --all` 后 `go build ./ui` 通过; demo 基础3 实机(150% DPI): 悬停约 100ms 弹出、指针移进卡片保持、移出约 100ms 收起、ESC 收起, 悬停+点击可开, 右键弹出「右键触发」且空白处点击关闭, 点击「聚焦打开」弹出「焦点触发」, 「关闭即销毁」连续两次显示第 1 / 2 份内容与「已构建 2 次」, 原有点击 / 受控 / align 偏移与 HoverCard 无回归。

- ✅ **Image 预览: 补齐任意倍率拖拽图片移动(2027-01-02)**:
  - **现象**: 打开预览后按住图片拖动没有反应(默认倍率下完全不动); 只有连续放大到显示尺寸超过窗口时才偶然能动, 像少了一个"拖拽图片移动"功能.
  - **根因**: `canPan()` 要求"显示尺寸 > 视口"才允许起拖, `imagePreviewClampPan()` 也把"装得下"时的平移范围直接压成 0; 小图即使放大 1~2 倍仍小于视口, 所以一直拖不动.
  - **修法**: 拖拽只看 `movable` 与位图有效, 不再要求先放大到超出视口; 平移夹紧改为每轴 `|显示尺寸 − 视口|/2`: 图片更大时是溢出量(边缘不露白), 图片更小时是视口留白量(`scale=1` 小图也能在视口内拖动并停留); 悬停可拖拽图片改为手型光标, 拖拽仍走捕获 + 2px 阈值.
  - **验收**: `TestImagePreviewDisplayRectAndPan` 更新留白内可拖 / 越界夹紧断言, `TestImagePreviewHitGeometry` 增加"scale=1 可拖 / movable=false 禁用"断言; `go test ./...` / `go vet ./...` / `go build ./...` 全绿; 临时项目单装 `image` 后 `go build ./ui` 通过.

- ✅ **Image 预览工具栏: 复位钮常驻 + 连点不再丢第二次点击(2027-01-02)**:
  - **现象**: ① 翻转 / 旋转后复位钮才出现, 工具栏变宽并把整排按钮挤走, 鼠标没动时点不到原来的翻转 / 旋转钮; ② 工具栏按钮快速连点时只有隔一次生效, 中间像被吞掉一拍, 不丝滑.
  - **根因**: ① 动作列表按"变换是否非默认"动态追加 Reset, 工具栏宽度与按钮矩形随变换跳变; ② xcgui 对双击的第二次按下只发 `LButtonDBClick`(不再单独发 `LButtonDown`, 其后仍有 `LButtonUp`), 而 `onDoubleClick` 原本只处理图片区域的双击缩放 / 复位, 命中工具栏 / 箭头时直接返回, 导致第二次点击没有触发任何动作.
  - **修法**: `imagePreviewActions` 固定返回 flipY / flipX / rotateLeft / rotateRight / zoomOut / zoomIn / reset 七个动作, 复位钮常驻且位置不随变换变化; `hitEnabled` 对 Reset 按"是否存在非默认变换"判定启用, 默认态禁用变暗、不可点, `applyReset` 在默认态直接返回; `onDoubleClick` 先判控制钮命中, 命中可用控制钮时执行一次 `triggerHit`(当作第二次点击)并清掉按压 / 遮罩状态, 落在图片区域才走双击缩放 / 复位.
  - **验收**: `TestImagePreviewTransformActions` 预期固定 7 个动作, `TestImagePreviewHitGeometry` 增加"复位默认禁用 / 变换后可用"断言, 新增 `TestImagePreviewDoubleClickOnToolbar`(工具钮连点每次生效 / 图片双击复位 / 禁用复位钮无操作); `go test ./...` / `go vet ./...` / `go build ./...` 全绿; 临时项目单装 `image` 后 `go build ./ui` 通过; demo 基础2 预览实测: 翻转 / 旋转 / 缩放后工具栏按钮位置不动, 快速连点放大 / 旋转每一步都生效.

- ✅ **antd Image 台账与组件落地: 可预览图片(缩略图 / 占位 / 兜底 / 预览层缩放·旋转·翻转·拖拽 / 多图组) + demo 基础2 对照示例(2027-01-02)**:
  - **台账**: 新增 [docs/antd/image.md](antd/image.md) 第二十三节(23.1–23.9)与 [ANTD-AUDIT.md](ANTD-AUDIT.md) 组件清单第 22 项: IMG1 来源与尺寸/alt / IMG2 适配与圆角 / IMG3 加载占位 / IMG4 失败兜底与回调 / IMG5 点击预览与悬停罩 / IMG6 遮罩开合与模态 / IMG7 缩放 / IMG8 拖拽平移 / IMG9 旋转与翻转 / IMG10 工具栏与动作回调 / IMG11 多图预览组 / IMG12 运行时更新, IMG13–IMG15 不搬项(样式钩子与 Semantic DOM / ReactNode 自定义渲染 / 远程 URL·模糊·触摸·旧属性).
  - **新组件**(`components/image.go` / `components/imagepreview.go`, registry key `image`, `files: ["image.go", "imagepreview.go", "group.go", "cursor.go"]`, `deps: []`): 缩略图纯自绘 `widget.Element`, 来源本地文件 / `image.Image` / 编码字节(png/jpeg/gif), 尺寸 `cx/cy` 为 0 时按图比例推导且只给宽时高度随宽度回写, Fit 三态(Contain/Cover/Fill)、CPU 侧物理像素圆角位图、占位 4 形态(Skeleton 脉冲 / Spinner 旋转 / Progress 百分比 + 条)、失败兜底与 alt 空/失败面板; 悬停眼睛罩走 `xui.Hover`, 点击打开覆盖宿主窗口 Body 的预览层(每窗口懒创建单实例, 150ms `Presence` 淡入淡出, 打开注册窗口键盘钩子吞键 / 关闭按 id 注销并还原焦点, 窗口缩放重排与最小化挂起恢复); 预览支持 1~50 缩放(步长 0.5, 按钮 / 键盘 / 滚轮光标锚点 / 双击)、90° 旋转与屏幕轴翻转(源 NRGBA 重生成位图)、拖拽夹紧平移、底部胶囊工具栏 6+1 动作与按需复位钮、左侧计数 / 两侧箭头; `ImageGroup` 显式登记多图共享预览(`OnChange/OnOpenChange/OnTransform` + `Preview/Close/Next/Prev`); 全部 `Set*` 运行时方法与加载 / 预览 / 变换回调.
  - **demo / 文档**: demo 基础2 新增「图片(Image)」卡(尺寸自动推导与圆角、适配三态、Spinner/Progress/Skeleton/失败面板、预览组 + 自定义预览图 + 程序化打开关闭、单图选项、运行时换图与开关预览); `registry.json` 新增 `image`; DESIGN 组件技术路线 / 语义汇总 / 组件 API / 已知差异、README 组件表、HANDOFF 组件覆盖(87 个 = 63 + 24)与仓库结构同步.
  - **验收**: 新增 `TestImagePreviewFitSize / DisplayRectAndPan / ScaleAbout / TransformActions / ConfigOptions / OptionsAndGroup / RoundCoverage / RenderBitmapFit / RotateFlipPixels / ToolbarLayout / HitGeometry / OrientationKey`; `go test ./...` / `go vet ./...` / `go build ./...` 全绿; 临时项目单独安装 `image` 与 `add --all` 后 `go build ./ui` 通过; demo 基础2 亮色 150% DPI 实机核验(缩略图/占位/失败面板、组预览计数与箭头、放大出现复位钮、旋转+翻转方向正确、放大后拖拽跟手无残影、ESC 关闭与程序化开合回调).

- ✅ **antd Descriptions 台账与组件落地: 描述列表(标题/额外槽、跨列与 filled、列数断点、水平·垂直、带边框、冒号、三档尺寸、运行时 Set*) + demo 基础2 对照示例(2027-01-02)**:
  - **台账**: 新增 [docs/antd/descriptions.md](antd/descriptions.md) 第二十二节(22.1–22.9)与 [ANTD-AUDIT.md](ANTD-AUDIT.md) 组件清单第 21 项: DESC1 标题/额外区 / DESC2 items 条目 / DESC3 column 与响应式 / DESC4 span 与 filled / DESC5 layout / DESC6 bordered / DESC7 colon / DESC8 size / DESC9 运行时更新, DESC10–DESC12 不搬项(任意 ReactNode / 样式钩子 / 响应式 span 与 JSX 写法).
  - **新组件**(`components/descriptions.go`, registry key `descriptions`, `files: ["descriptions.go"]`, `deps: ["label"]`): 根是竖排 `LayoutEle`(标题 `Label` Weight 1 + `Extra()` 真实控件槽位 + 自绘列表体), 列表体按容器宽度同步量出折行 / 跨列 / 行高并把总高度写回 Fixed、重排最近的 `LayoutFrame` 或窗口, 纯展示不接焦点且鼠标穿透; `DescriptionsItem{Key, Label, Content, Span}`(纯文本可含 `\n`, 按词折行), 行分配与 antd `getCalcRows` 同口径(跨列超出夹到本行剩余列、`DescriptionsSpanFilled`/负数铺满并换行、每行末项自动补满); `WithDescriptionsTitle/Bordered/Column/Layout/Size/Colon/Items/Responsive` + `NewDescriptions`; 运行时 `Extra/Title/SetTitle/Items/SetItems/AddItem/SetItem/RemoveItem/Bordered/SetBordered/Column/SetColumn/Layout/SetLayout/Size/SetSize/Colon/SetColon/Responsive/SetResponsive/Refresh`; 无边框水平(标签列宽按文字量测、上限 60% 后折行+冒号)与垂直(标签行在上、内容对齐到本行最高标签之后), 带边框自绘网格(水平 2N 子列 = 标签 1 + 内容 2×span−1, 垂直每行标签行 + 内容行; 标签格 `Muted` 底、单元格 `Border` 分隔线、`RadiusLg` 外框与标签外缘角); 冒号只在无边框形态画; 三档留白(Large 12×16 / Medium 8×16 / Small 6×12, 无边框行距 16/12/8、列距 16/16/12, small 标题 14); 标题/额外区都空时整行隐藏并清外边距, 重显时写回布局项宽高.
  - **demo / 文档**: demo 基础2 新增「描述列表(Descriptions)」卡(基本 + 标题/额外区编辑钮、带边框水平含 6 行 Config Info、垂直无边框、垂直带边框 small、响应式列数 + medium + 冒号关闭、动态更新 4 个按钮切换边框/布局/列数/改文案); `registry.json` 新增 `descriptions`; DESIGN 组件技术路线 / 语义汇总 / 组件 API / 已知差异、README 组件表、HANDOFF 组件覆盖(86 个 = 63 + 23)与仓库结构同步.
  - **验收**: 新增 `TestDescriptionsRowsBasic / RowsSpanOverflowClamp / RowsFilled / RowsFilledAtRowStart / RowsEmptyAndColumn / ResolvedColumn / OptionsAndAccessors / Metrics`; `go test ./...` / `go vet ./...` / `go build ./...` 全绿; 临时项目单独安装 `descriptions` 与 `add --all` 后 `go build ./ui` 通过; demo 基础2 亮 / 暗双主题实机核验(150% DPI): 标题与编辑钮同行贴右、带边框网格/圆角/标签底清晰、亮暗配色正常, 依次点「切换边框 / 切换布局 / 切换列数 / 改文案」每次高度与祖先位置同步更新, 窗口窄化至 ~936 宽时响应式卡从 3 列切到 2 列、带边框水平与垂直标签折行后行高正确撑开.

- ✅ **移除 `xui update` 的版本提示与清单 `version` 字段(2027-01-02)**:
  - **现象**: 旧 CLI(v0.16.1)创建的项目在用新 CLI(v0.18.0)执行 `xui update` 后打印 `组件版本 v0.16.1 → v0.18.0`, 看上去像组件被按 tag 升级了, 容易与 `registry.json` 的 `runtime`(配套运行时版本)混淆; 改成"CLI 版本"同样费解 —— 用户明明刚升级过 CLI, 提示却像这次 update 顺带升了什么。
  - **根因**: 该提示打印 `.xui-manifest.json` 的 `version` 字段(上次写清单的 CLI 版本, 取自构建信息的模块 tag)与当前 CLI 版本之差。这个字段只喂这一句提示, 不参与任何更新判定(判定看的是每个文件的 sha256 基线); 而组件源码始终跟数据源 `main` 走、从不按 tag 锁, 在项目里记"哪个 CLI 写过清单"没有用途。
  - **修法**: 删掉提示与清单的 `version` 字段(`installation.Version` / `prevVersion` 一并移除); 老清单里的 `version` 键读取时忽略, 下次写清单自然消失。
  - **验收**: `go test ./...` / `go vet ./...` / `go build ./...` 全绿; 旧清单(带 `version`)上跑 `xui update` 不再打印版本行, 重写后的 `.xui-manifest.json` 不含 `version`。

- ✅ **v0.18.0 发布(2027-01-02)**: 自 v0.17.0 以来新增 5 个组件(Indicator 徽标数·状态点·缎带 / TreeSelect 树选择 / Mentions 提及输入 / InputNumber 数字输入框 / Transfer 穿梭框), Card / ColorPicker / TimePicker / Select / Tabs / Pagination·DataTable / Menu·Dropdown / Switch / Radio 按 antd 台账补齐特性; 既有问题修复: `xui update --diff` 缺失文件提示误判、Select 触发区 ↑ 焦点跳走 / 清除重开高亮残留、Pagination 快速连点丢点击 / 翻页发顿、Menu 禁用子菜单可悬停展开、Card 通栏封面盖住圆角。组件 / API 变更走 minor, 无破坏性变更; 本周期 CLI 改了一处(`updateCovers`), `cliChange` 与 `runtime` 同步抬到 v0.18.0。
  - **顺序**: 组件与文档提交(`92c4339` 等)→ CLI 修复记录(`a0eea0b`)→ 版本示例 + `fallbackXuiVersion` 提交(`e3a8413`)→ 发布流程口径(`71f02b9`)→ 轻量 tag `v0.18.0`(指向 `71f02b9`)→ `runtime` / `cliChange` 同批抬到 v0.18.0(`c067843`, tag 之后)。
  - **推送**: main 与 tag 推到四个远端(GitHub / Gitee / GitCode / cnb.cool)全部一次成功。
  - **Release**: https://github.com/twgh/xui/releases/tag/v0.18.0 , 名称 `v0.18.0 — 新增 Indicator / TreeSelect / Mentions / InputNumber / Transfer + antd 组件特性批量补全`; name/body 从 `.verify/v0.18.0.name.txt` / `.verify/v0.18.0.md` 以 UTF-8 读入后 POST, 线上逐字校验一致(3850 字符), `draft=false / prerelease=false`。
  - **下限回归**: 临时项目 `go mod edit "-require=github.com/twgh/xui@v0.18.0"` → 本地 registry `add --all --no-install` → `go mod tidy && go build -mod=mod ./ui` 通过(goproxy.cn 首次拉新 tag 报 502, 重试后拉到 v0.18.0 并编译通过)。
  - **CI**: `c067843` 的 CI 两个 job 全 success(`71f02b9` 的 run 被后续推送取消)。

- ✅ **`xui update --diff` 缺失文件提示误判未装组件(2027-01-02)**:
  - **现象**: 只装了少量组件(如 `button`)的项目里, 对从未装过的组件(如 `card`)跑 `xui update --diff`, 提示"update 会补上"它的缺失文件; 实际 update 不会替未装组件创建文件, 按提示操作后文件仍缺。
  - **根因**: `updateCovers` 用 `anyFileLocal` 判定"update 会不会补上"(组件任意一个文件在本地就算已装) —— 组件间共享助手文件(`textopt.go` / `group.go` / `cursor.go`), `ui/textopt.go` 已存在就把 `card` 误判成已装。
  - **修法**: `updateCovers` 改为先用 `installedComponents`(安装清单 / 文件齐全推断)得出已装集合, 与 update 的真实行为一致; 未装组件仍按"要装它请用 xui add"提示。

- ✅ **Tabs 动画补齐: line 指示条滑动 150ms→300ms、default 变体选中态底色与文字色 150ms 淡入淡出(2027-01-02)**:
  - **现象**: 卡片页签的 line 指示条切换看起来像瞬移; 界面顶部页签(基础1/基础2…, `TabsDefault` 胶囊)切换时选中白底与文字色直接跳变, 完全没有过渡。
  - **根因**: ① 指示条滑动时长 150ms, 而 xcgui 过渡定时器实际约 30ms/帧, 150ms 只有约 5 帧, 短距离(40px 左右)位移观感接近瞬移; ② `TabsDefault` 选中态底色 / 文字色用固定分支直接绘制, 没有像 shadcn 触发器 `transition-all` 那样做过渡。
  - **修法**: `tabsIndicatorDur` 改为 300ms(对齐 antd ink bar 0.3s, 约 10 帧); `onPaintTab` 用按钮级 `xui.HoverItem(hEle, 0, active)` 驱动选中态过渡: default 变体选中底色与列表底色 `th.Muted` 做不透明混合(`tabsComposite`, 暗色 `bg-input/30`)后淡入, 文字色与悬停共用同一进度淡入淡出; `rebuildTabs` 里对每个标签 `xui.SnapHoverItem` 钉到当前选中态, 初始 / 重建 / 增删标签不播淡入动画。
  - **验收**: `XUI_ANIM_SCALE=1000` 实机放慢确认: 卡片 line 指示条切换中途停在两标签之间继续滑动; 顶部 `TabsDefault` 点击相邻页签后内容已切换、旧选中白底与新选中底色处于淡入淡出中间帧; `go test ./...` / `go vet ./...` / `go build ./...` 全绿; DESIGN / `docs/antd/tabs.md` 时长与过渡说明同步。

- ✅ **Card 卡片视觉修复: 操作组/页脚无边框、页脚与操作组圆角错位、封面顶部直角、demo 页签卡片改为通栏线型页签头 + Tabs `WithTabsFitContent`(2027-01-02, DESIGN 第八节 257)**:
  - **现象**: 卡片底部操作组区域只有顶边一条线, 左右 / 底边框缺失, 像游离在卡片外; 「预加载的卡片」恢复后底部边框与填充圆角形状对不上(页脚提前圆角); `Card.Image` 通栏封面顶部是直角, 盖住卡片圆角与描边; demo 的页签卡片用 `TabsDefault` 胶囊放在内容区, 与 antd 卡片头线型页签视觉差得远; 改为线型页签后下划线又按等分标签宽绘制, 比两字文字长近三倍。
  - **根因**: 卡片描边画在 `Paint` 里, 先于子元素执行, 被页脚/操作组/封面这些满宽填充盖掉; 页脚与操作组各自固定按下两角圆角绘制, 不管自己是不是卡片最下子项; 封面图用 `XDraw_ImageEx` 直绘无圆角裁剪; Tabs line 指示条宽度固定等于标签按钮宽, 而默认标签按容器等分铺满。
  - **修法**: 卡片描边挪到 `Paint_End`(子元素之后)绘制; 新增 `cardEdgeChild(父, 子, bottom)` 判定最上/最下可见直接子项, 页脚 / 操作组只在贴外缘的一侧按 `RadiusXl` 收角(中间边界保持直角, 操作组悬停格子四角同样按此规则); `CardImage` 在外缘时用 `XDraw_ImageMaskRect` 裁圆角(探针确认圆角 RECT 顺序 `Left=TL, Top=TR, Right=BR, Bottom=BL`); Tabs 新增 `WithTabsFitContent()`(纯函数 `tabsFitLayout`: 标签宽 = 文字/图标/关闭钮内容宽、簇贴左、间距 24、列表总宽随内容收缩并写回 Fixed 宽, line 指示条自然等于文字宽; 增删标签后重算并通知祖先重排); demo 页签卡片改为通栏页签头(高 44 + 底边 Border + `TabsLine` + `WithTabsFitContent()` + 右侧「更多」链接钮 + 下方内容区 `BindPanel`), 并在台账 CARD10 / DESIGN 补充该组合口径。
  - **验收**: demo 基础3 亮 / 暗主题实机核验: 操作组卡片与「预加载的卡片」四边边框完整、页脚与操作组交界为直线、操作组底部圆角与卡片吻合; `Function Card` 封面顶部两角随卡片圆角且描边压在图上; 页签卡片呈现通栏头 + 下划线宽=文字宽 + 右侧额外操作; 新增 `TestTabsFitLayout`; `go test ./...` / `go vet ./...` / `go build ./...` 全绿。

- ✅ **antd Card 台账与 card 组件补全: 形态变体(outlined / borderless / inner) / hoverable / loading 骨架占位 / 底部操作组 actions / Card.Meta / Card.Grid + demo 基础3 对照示例(2027-01-02)**:
  - **台账**: 新增 [docs/antd/card.md](antd/card.md) 第二十一节(21.1–21.9)与 [ANTD-AUDIT.md](ANTD-AUDIT.md) 组件清单第 20 项: CARD1 组合结构 / CARD2 底部操作组 / CARD3 尺寸 / CARD4 形态变体 / CARD5 内部卡 inner / CARD6 hoverable / CARD7 loading / CARD8 Card.Meta / CARD9 Card.Grid / CARD10 页签卡片(组合承担)、CARD11–CARD12 不搬项(样式钩子 / Semantic DOM / React 与 DOM 属性 / 旧别名).
  - **组件**(`components/card.go`; `registry.json` card 闭包更新为 `files: ["card.go", "textopt.go"]`、`deps: ["label", "skeleton"]`): `CardVariant`(Outlined / Borderless / Inner; inner 底色 = `Card.Mix(Muted, 0.5)` 实色)+ `WithCardVariant` / `SetVariant` / `Variant`; `WithCardHoverable` / `SetHoverable` / `Hoverable`(窗口级 MouseMove 跟踪, 悬停描边 `foreground/10→/20` + 底部 3px 内阴影带, 走 `xui.Hover`); `WithCardLoading` / `SetLoading` / `Loading`(内置骨架块: 标题条 40% + 三行 12 高、末行 60%, 随内容宽重算, 脉冲走 `Skeleton` 的 `xui.Pulse` 且退出停表; 隐藏内容子项时保存布局项宽高 / 外边距 / 元素矩形并置 0, 恢复写回 + `reflowAfterResize`; 加载态后加的子项在 Paint 里排队补隐藏; 操作组保留); `Card.Actions(CardAction{Icon, Text, OnClick, Disabled}...)` → 单元素自绘 `CardActionBar`(等宽分格、顶边 border-t + 项间竖线、悬停 Accent 底 + 文字图标过渡、`OnClick` 先于 `OnAction`、禁用项不响应、底部圆角随卡); `NewCardMeta(x,y,cx,parent,title,description)` + `AvatarSlot` / `TitleLabel` / `DescriptionLabel` / `SetTitle` / `SetDescription` / `Title` / `Description`(头像槽按需启用右距 12, 文本列 Weight 1 并把子标签锁成实测宽); `Card.Grid()` → `CardGrid.SetCols/Cols/Cell(hoverable...)` + `CardGridCell.SetHoverable/Hoverable`(通栏横向自动换行、格宽 = 容器宽 / 列数默认 3、格子内距 = 卡片 spacing 随 `SetSpacing` 同步、悬停 Accent 底内缩 2, 宽度变化排队重算 + `reflowAfterResize`); 页签卡片由 `Card` + `Tabs` 组合承担, 不内建 `tabList`.
  - **demo / 文档**: demo 基础3 新增「卡片 · antd Card 语义」段(三种形态 + borderless 灰底盒、`WithCardLoading()` 初始加载态 + 「切换加载态」操作钮、actions 三项含禁用与状态标签、两列 Meta 含封面、Grid 3 列 6 格含 `hoverable=false`、Card + Tabs 组合), `demo/assets.go` 新增本地生成 480×180 渐变封面 `demoCover`; DESIGN 组件技术路线 / 语义汇总 / 组件 API / 卡头 API / 已知差异、DESIGN-PITFALLS 第八节 256(`Show(false)` 隐藏项仍按自身尺寸占位: 布局项宽高与外边距置 0 + reflowAfterResize + Paint 补隐藏)、README 组件表、HANDOFF 仓库结构同步.
  - **验收**: 新增 `TestCardVariantAndFlags` / `TestCardActionCellBoundsAndHit`; `go test ./...` / `go vet ./...` / `go build ./...` 全绿; 临时项目单独 `add card`(输出 card.go / textopt.go / label.go / group.go / skeleton.go)与 `add --all` 后 `go build ./ui` 通过; demo 基础3 实机点验(亮 / 暗双主题 + 最大化重排): 三形态与 inner/borderless 区分清楚、hoverable 悬停描边加深、初始 `WithCardLoading()` 仅显示骨架 + 操作组(修复 `Show(false)` 仍占原内容高度留白后卡片缩到骨架高度)、点「切换加载态」往返恢复标题/内容/页脚且高度一致、点「评分」`OnClick 评分 → OnAction(1)` 且禁用项点击无反应、Grid 3 列换行随窗口最大化重排且悬停格 Accent 底、`hoverable=false` 格不亮、Meta 封面按卡宽自适应、Card + Tabs 页签切换正常.

- ✅ **antd Badge 台账与组件落地: 徽标数 Indicator(包裹 / 独立 / 计数·封顶·showZero / 小红点 / 状态点 + processing 扩散环 / 颜色 / 偏移 / 尺寸 / 原生提示) + 缎带 Ribbon + demo 基础2 对照示例(2027-01-02)**:
  - **台账**: 新增 [docs/antd/badge.md](antd/badge.md) 第二十节(20.1–20.9)与 [ANTD-AUDIT.md](ANTD-AUDIT.md) 组件清单第 19 项: BAD1 包裹定位 / BAD2 计数·showZero·文本计数 / BAD3 封顶 overflowCount / BAD4 小红点 / BAD5 状态点与 processing 扩散环 / BAD6 独立使用 / BAD7 颜色(13 预设 + 任意色 + 主题函数) / BAD8 offset / BAD9 尺寸 / BAD10 原生 title / BAD11 Ribbon 缎带、BAD12–BAD13 不搬项(滚动数字动效 / 样式钩子 / ReactNode / 独立形态 offset / DOM 属性).
  - **新组件**(`components/indicator.go` + `components/ribbon.go`, registry key `indicator`, 闭包另带 `group.go / textopt.go`, 不依赖 `separator.go` 的标签式 Badge): `Indicator` 以 LayoutEle 为载体, 包裹形态把子元素建在 `Content().Handle` 里并走 `Paint_End` 在内容之上画右上角指示器, 绘制带记在 padding 上(右侧留半宽 + 1px 环, 上下对称留带让内容在居中行里与未包裹兄弟对齐); 独立形态不调 `Content()`, 用右 / 下 padding 让空 Auto 外框等于徽标自身尺寸; 计数胶囊(默认高 20 / 小号 14, 单字符圆形 / 多字符文字宽 + 左右 8, 默认 `Destructive` 底 + 1px `Background` 环, 自定义底色自动挑对比字色)、`overflowCount` 默认 99 封顶、`showZero`、文本计数 `WithIndicatorCountText`、6px 小红点、`IndicatorStatus` 五值(状态色同 toast 为语义色亮暗两套; `processing` 用 `xui.Spin` 1s 相位画 0.8→2.4 倍扩散淡出环并显式停表)、`status + text`、`IndicatorPresetColor` 13 预设色、`WithIndicatorColor` / `WithIndicatorColorFunc`、`WithIndicatorOffset(dx,dy)`、`WithIndicatorSize`、原生 `SetToolTip`(默认回落 raw count, `WithIndicatorTitle` / `WithIndicatorNoTitle`); 内容优先级与 antd 源码一致(计数被忽略且设了 status 或 color → 状态点; dot 非 0 → 圆点; 有计数且非隐藏 → 计数; 其余隐藏)。`Ribbon`: `NewRibbon(..., text, parent, WithRibbonPlacement(End/Start)/WithRibbonColor/WithRibbonColorFunc)` + `Content/SetText/SetPlacement/SetColor/SetColorFunc` 等; 高 22 / 距顶 8 / 左右内距 8 / 圆角 `RadiusSm`(折角侧外下角收直角)、外伸 8px + 8×6 折角(`Darken(0.25)` ≈ brightness 75%)、自定义底色自动挑字色、Start 位置给包裹项 `-8` 左边距抵消内容偏移。
  - **demo / 文档**: demo 基础2 新增「徽标数 · 状态点 · 缎带(Indicator / Ribbon)」卡(包裹图标 / 头像 / 状态点文字、独立计数 / 圆点 / 状态点、动态 +1 / -1 / 清零 / 显示 0 / 圆点切换、三张缎带卡片); `registry.json` 新增 `indicator` 条目; DESIGN 组件技术路线 / 语义汇总 / 组件 API / 已知差异、DESIGN-PITFALLS 第八节 255(元素自身与子元素绘制裁剪在自身矩形内 / 空 Auto LayoutEle 尺寸 = padding 之和 / Paint_End 在子元素之后绘制 / 居中行用对称绘制带)、README 组件表、HANDOFF 组件覆盖(85 个 = 63 + 22)与仓库结构同步.
  - **验收**: 新增 `TestIndicatorEvaluate` / `TestIndicatorDisplayText` / `TestIndicatorPillWidth` / `TestIndicatorWrappedBands` / `TestIndicatorBandsOffset` / `TestIndicatorStandaloneSize` / `TestIndicatorPresetColor` / `TestIndicatorContrastText`; `go test ./...` / `go vet ./...` / `go build ./...` 全绿; 临时项目 `add indicator`(输出 indicator.go / ribbon.go / group.go / textopt.go)与 `add --all` 后 `go build ./ui` 均通过; 探针(DPI 150%)亮 / 暗双主题抓图核验包裹 / 独立 / 状态点 / 三张缎带卡片, demo 基础2 实机点验: 计数 5→7、清零隐藏且兄弟按钮左移 11px、显示 0 显示 "0"、圆点切换为小红点并重排、`GetToolTip` 归属(5 / 100 / dot 空 / 隐藏空 / 12 / NoTitle 空)全部符合; 缎带示例卡标题加 12px 顶外边距让开顶部缎带.

- ✅ **TreeSelect 三处修复: 暗色禁用态发亮 / 展开·收起时弹层闪烁露底 / 重建后项高亮闪烁(2027-01-01)**:
  - **暗色禁用态(DESIGN 8.61 的老坑)**: 现象 —— 暗色主题下禁用的触发区画成一块浅灰饼, 文字图标反而发暗。根因 —— 禁用底色写成 `t.Input.WithAlpha(128)`, 而暗色 input 令牌本身是"白 15% 半透明", `WithAlpha` 是覆盖不是相乘, 覆盖成 50% 就发亮。修法 —— 同 Select / NativeComboBox: 底色保持 Card, 边框 `ScaleAlpha(0.5)`, 文字 / 图标与 Card 预混 50%。验收 —— 暗色像素(150%): 底 (23,23,23) = Card, 边框 (40,40,40) = 白 7.5%, 文字 (136,136,136); 亮色下淡边框 + 灰字, 与 Select 同口径。
  - **展开 / 收起闪烁(DESIGN 8.253)**: 现象 —— 弹层开着时点 chevron, 整个列表闪一下、透出背后页面的文字。定位 —— GDI `BitBlt` 直抓 DIB 的连拍探针(约 4ms/帧)抓到闪烁帧: 弹层窗口已改成新高度, 但只有个别行画出来了, 卡片底色和其余行是透明的。根因 —— 行重建后对每行 `Redraw(true)`: 弹层窗口刚 resize, 元素级立即重绘只把这一行的矩形画进新建的窗口缓冲就提交, 其余区域空着, 要等下一次延迟重绘才完整(实测 15~40ms)。排除项 —— resize 后先做一次窗口级同步重绘无效(局部帧来自其后的逐行重绘); "挪到屏幕外改尺寸再挪回"更糟(位置变化同样被 DWM 合成, 多露一帧); 独立 xcgui 探针证明 DWM 本身不会因为改尺寸合成透明帧, 窗口级 `Redraw(true)` 画出来的是完整帧。修法 —— `redrawRow` 改延迟重绘(同 Select), `rebuildRowsOnly` 在布局全部排完后对**整个弹层窗口** `Redraw(true)` 一次提交完整帧; `Open` 里显示前的两次逐行重绘删掉(高亮是绘制时读的状态, `ShowAt` 自带整窗立即重绘)。验收 —— 同一探针只比对背后页面的文字像素(暗色下弹层底色与页面同色, 不能拿"像素相等"当露底): 修复前展开 1/8、收起 3/8 次检出(指标偏保守, 目测每次都闪), 修复后 20 + 20 次为 0; 展开两级到上限出滚动条、滚进视口、悬停高亮正常; `go vet` / `go test ./...` 全绿。
  - **重建后项高亮闪烁(DESIGN 8.254)**: 现象 —— 光标压着某行点 chevron 展开 / 收起, 该行高亮先灭一下再淡回来; 搜索每敲一个字、动态加载完成、快速关开也都这样。根因 —— 行高亮用 `xui.Hover(hEle, lit)` 做淡入淡出, 过渡状态按元素句柄登记; 行每次重建都是新句柄, 新句柄第一次以"亮"出现被当成一次过渡从 0 起跑(150ms 淡入); 另外重建把 `hoverIdx` 清成 -1, 鼠标不动就不再有 MouseMove, 压着的那行悬停高亮也回不来。修法 —— 改按行下标登记 `HoverItem(hEle, idx, lit)`, 重建完成、整窗重绘之前用 `SnapHoverItem` 把各行高亮直接钉到当前状态(该亮的钉 1, 其余钉 0); 悬停行与 `active` 一样按**节点身份**跨重建保留(重建前压的是哪个节点, 重建后还是它, 被收起 / 过滤隐藏就清空); `Open` 显示前也钉一遍, 清掉关闭时来不及淡出的悬停残留。普通悬停切换 / 键盘移动仍走正常过渡。中间走过一次弯路: 先改成"按光标位置重算压着哪一行", 坐标换算多除了一次 DPI 缩放, 光标明明在 src 却把最后一行 README 当成悬停行点亮(用户实测"展开 src 时 README 也获得焦点"); 连拍探针当时只量了 src 行的亮度没抓到, 改成按节点保留并补上"任何帧只能有一行亮"的断言。验收 —— 连拍探针逐帧量 src 行高亮区亮度(暗色 Accent 38 / Popover 22): 修复前展开 6/6、收起 6/6 次掉到 23 再 60~80ms 淡回, 修复后 8 + 8 次全程 38.0; 逐帧统计亮着的行: 弯路版展开后 src 与 README 同时亮, 按节点保留后 6 + 6 次任何帧都只有 src 一行亮; 悬停从 docs 移到 src 仍是 23→28→32→36→38 的约 160ms 交叉淡变; 露底复测 0/12; 搜索 `tsx` 首行高亮即时到位, ↓↓ 后 Esc 再开无残留高亮。
- ✅ **antd TreeSelect 台账与组件落地: 树形弹层单选 / 普通多选 / 复选级联三态 + 回填策略 / strictly / 搜索保留祖先 / 展开控制 / 动态加载 / 清除·前后缀 / 键盘与焦点 + demo 表单8 对照示例(2027-01-01)**:
  - **台账**: 新增 [docs/antd/tree-select.md](antd/tree-select.md) 第十九节(19.1–19.9)与 [ANTD-AUDIT.md](ANTD-AUDIT.md) 组件清单第 18 项: TS1 树数据与值 / TS2 单选与 ExpandAction / TS3 普通多选 / TS4 复选级联 + 回填策略 / TS5 CheckStrictly / TS6 maxCount / TS7 maxTagCount·maxTagTextLength / TS8 可搜索 / TS9 autoClearSearchValue / TS10 展开控制 / TS11 动态加载 / TS12 清除 / TS13 前后缀 / TS14 定位与宽度 / TS15 尺寸·校验·禁用·只读·Field / TS16 回调 / TS17 键盘与焦点方法、TS18–TS20 不搬项(视觉钩子 / 自定义渲染 / 虚拟滚动 / React DOM 属性 / 受控属性)。
  - **新组件**(`components/treeselect.go` + `components/treeselect_model.go`, registry key `tree-select`, 闭包另带 `select_model.go / popup.go / scrollarea.go / scrollbar.go / textopt.go`, 不依赖 `tree.go` / `select.go`): 节点 `TreeNode{Value, Title, Icon, Children, Disabled, DisableCheckbox, Unselectable, IsLeaf}`; 选项 `WithTreeSelectNodes/Value/Values/Placeholder/DisplayText/Multiple/Checkable/CheckStrictly/ShowParent/ShowChild/ShowAll/MaxCount/MaxTagCount/MaxTagTextLength/Search/Filter/FilterOff/FilterProp/NotFound/AutoClearSearch/DefaultExpandAll/DefaultExpandedKeys/ExpandAction/LoadData/Size/Invalid/Disabled/ReadOnly/Clear/PrefixIcon/PrefixText/SuffixIcon/SuffixText/Side/Align/SideOffset/AlignOffset/PopupWidth` + 全部 `WithTreeSelectOn*`; 运行时 `Value/Values/Selected/SelectedNodes/SetValue/SetValues/SearchValue/Nodes/SetNodes/SetPlaceholder/SetDisplayText/SetInvalid/Invalid/SetDisabled/Disabled/SetReadOnly/ReadOnly/SetMaxCount/FitWidth/Expand/Collapse/IsExpanded/ExpandedKeys/ExpandAll/CollapseAll/Open/Close/IsOpen/Focus/Blur/ScrollTo` + `OnChange/OnSelect/OnClear/OnSearch/OnExpand/OnOpenChange/OnFocus/OnBlur/OnActive` + `FieldValue/SetFieldState/FieldDisabled`。
  - **实现**: 触发区 / 透明搜索 Edit / chips / 清除钮 / 前后缀 / 焦点沿用 Select 的壳体与口径(闭包内自带一份助手, 逐组件单独安装自包含); 弹层 = `popoverPanel` + `ScrollArea`, 行按**展开集拍平**成普通 Element(关焦点三件套, 高亮由组件状态驱动), 每行缩进 `6+depth×16` + chevron 槽 + 可选三态复选框 + 可选图标 + 标题, 右侧 Check 标出单选 / 普通多选已选; 单选点标题选中关闭(父节点也可选, `Unselectable` 只展开, `ExpandActionClick` 下有子节点的标题只展开), 普通多选节点互不关联(值按选择顺序), 复选级联父勾选级联全部可选叶子、祖先按子项聚合三态、**值 = 已选叶子集合(树序)**, chips 按 ShowParent(默认)/ ShowChild / ShowAll 回填, strictly 独立; `maxCount` 按值计数, 超限节点按禁用态渲染且键盘跳过, 勾选父级会超限时整次不生效; 搜索默认匹配 Title + Value, 过滤保留命中节点及其祖先并全部展开(禁用子树不命中、隐藏的已选 chips 保留), 切换值后按 autoClearSearchValue 清词并恢复搜索前展开集; 打开时自动展开已选节点的祖先并高亮滚进视口; 展开收起后弹层 resize + Relocate 保持锚定; `LoadData` + `IsLeaf` 待加载节点(chevron 处旋转图标, `done` 跨 goroutine 经 `xc.Auto`, 空回调转叶子, 未加载分支不算全选, 过滤时不触发); 键盘挂宿主窗口级 KeyDown + 弹层 `OnKeyDown` / Edit, ↑↓/←→/Home·End/Enter/Space/Esc/Backspace, 非搜索 typeahead; 键盘选中后 `NoteKeyboard` 让触发区按 focus-visible 画环与清除钮。
  - **踩坑/修正(单测与实机揪出)**: ① 禁用父节点下的子节点只看自身 `Disabled` 标志, 禁用子树照常可选 / 可勾 → 新增"有效禁用"沿祖先链判定; ② 半选 / 未选父级补齐勾选绕过 `maxCount` → 级联分支按新增叶子数夹取(取消总是允许); ③ 复选模式 `WithTreeSelectValues` 初始值只存进普通多选的 `values` 没进勾选表, 触发区显示占位符 → 构造阶段就经 `applyCheckedKeys` 转进勾选表; 三者都有回归用例。清除钮在 demo 里用 MCP 点击工具点 × 会落到开层路径, 探针以真实鼠标事件(含跳到 × 立刻点击)验证 Select / TreeSelect 都清空且不开层, 是工具的落点 / 事件序列问题。
  - **demo / 文档**: 新增 demo「表单8 树选择」页(单选基本 / 默认展开 + 自定义文字 / ExpandActionClick、普通多选、复选级联 + 搜索、ShowChild·ShowAll·strictly·maxCount、单选搜索 + 前缀图标 / 只匹配 Value / 动态加载两级、sm·禁用·invalid·只读、前后缀 + 固定宽、Field 必填); `demo/main.go` 注册页签(`XUI_HOME_PAGE` 0..28); DESIGN 组件表 / 语义汇总 / 组件 API / 已知差异、README 组件表、HANDOFF 组件覆盖与页面序号同步。
  - **验收**: 新增 `TestTreeSelectModelDefaults` / `IndexAndAncestors` / `VisibleRowsByExpanded` / `FilterKeepsAncestors` / `InitialCheckedValues` / `CheckCascade` / `CheckStrict` / `CallbacksAndMultipleOrder` / `MaxCount` / `Navigation` / `Truncate` / `PendingLoad`; `go test ./...` / `go vet ./...` / `go build ./...` 全绿; 临时项目 `add tree-select`(输出 treeselect.go / treeselect_model.go / select_model.go / popup.go / scrollarea.go / scrollbar.go / textopt.go)与 `add --all` 后 `go build ./ui` 均通过; demo 亮 / 暗双主题实机点验(150% DPI): 展开收起变高不跳位、打开时展开已选祖先并右侧 Check、复选级联三态与 ShowParent 收敛 / ShowChild 折叠 `+N`、搜索 `tsx` 保留祖先全展开且隐藏的已选 chips 保留、Enter 切换后清词回完整树、非搜索键盘 ↓↓→↓ Enter 选中文件夹、ExpandActionClick 点标题只展开、动态加载两级与空回调转叶子、Field 必填失败 → 通过; 像素测量行高 42 物理 = 28 逻辑、复选框 24 = 16、缩进 24 = 16、高亮底为暗色 Accent。

- ✅ **antd Switch 台账与组件扩展: 状态文案 / 加载态 / OnClick 点击回调 / Focus·Blur 焦点方法与回调(2027-01-01)**:
  - **台账**: 新增 [docs/antd/switch.md](antd/switch.md) 第十八节(18.1–18.9)与 [ANTD-AUDIT.md](ANTD-AUDIT.md) 组件清单第 17 项: SWT1 受控 / 非受控、SWT2 禁用、SWT3 尺寸、SWT4 开关文案(checkedChildren / unCheckedChildren)、SWT5 加载中、SWT6 点击回调 onClick、SWT7 焦点方法与回调、SWT8 表单绑定、SWT9 样式钩子与 DOM 属性(不做).
  - **Switch 扩展**(`components/switch.go`): `WithSwitchCheckedChildren` / `WithSwitchUnCheckedChildren` / `SetCheckedChildren` / `SetUnCheckedChildren` / `CheckedChildren` / `UnCheckedChildren` / `FitWidth`; `WithSwitchLoading` / `SetLoading` / `Loading`; `OnClick(func(bool))`; `Focus` / `Blur` / `OnFocus` / `OnBlur`.
  - **实现**: 文案只接受纯文本自绘, 选中在左(滑块对侧) / 未选在右, 轨道宽 = max(基础宽 32 / 24, `inset(1)+滑块+间距(4)+两侧较宽文案+远端内距(5)`), 几何与像素测量同 shadcn 胶囊; 文案随 `thumbPos` 从各自区域外侧滑入 / 滑出并 `SetClipRect` 裁剪在区域内(两段文案区静止态可共享中段, 但滑动中始终隔着滑块宽, 不叠字), 字体 default 11px / sm 10px, 颜色选中 `PrimaryForeground` / 未选 `MutedForeground`, 禁用 / 加载按轨道有效底色预混(不给文字叠 alpha); `Set*Children` 调用 `FitWidth` 重量宽度并走 `reflowAfterResize` 沿父链重排; loading 合并禁交互(元素 `Enable(false)` + 关焦点 / Tab + not-allowed 指针), 滑块中心 `IconLoaderCircle` 用 `xui.Spin` 按墙钟 1s/圈旋转(默认 10 / sm 8px, 取滑块反色), 整体 65%(显式禁用仍 50%), 关闭加载显式 `Spin(false)` 停表并按自身禁用状态恢复; `OnClick` 鼠标点击与空格同路径, `OnChange` 先于 `OnClick`, 参数为本次尝试的目标态(只读 / 否决回滚时 `OnChange` 不触发而 `OnClick` 仍触发), 禁用 / 加载 / 程序化 `SetChecked` / `Toggle` 不触发; `Focus` / `Blur` / `OnFocus` / `OnBlur` 与 Checkbox / Radio 同款.
  - **registry / demo / 文档**: `registry.json` 的 `switch` 闭包补 `group.go`(用共享的 `reflowAfterResize`); demo 表单2「选择控件」卡补文案(default / sm / 英文 / 两字中文)、loading(默认 / sm / 禁用 + loading, 按钮运行时切换 `SetLoading`)、`OnClick` + `OnFocus` / `OnBlur` 状态行示例; DESIGN 组件表 / 语义汇总 / README 同步.
  - **验收**: 新增 `TestSwitchLoadingOptionAndBlocked` / `TestSwitchChildrenOptionsAndAccessors` / `TestSwitchTrackWidth` / `TestSwitchBlendAndLoaderColor`; `go test ./...` / `go vet ./...` / `go build ./...` 全绿; 临时项目单独 `add switch`(输出 switch.go / cursor.go / group.go)与 `add --all` 后 `go build ./ui` 均通过; 探针实测(600×420): 默认元素宽 38、带 `开启 / 关闭` 文案元素宽 54、动态改文案后同行兄弟右移且清空文案恢复 38; loading + disabled 时 `Toggle` 不改状态而程序化 `SetChecked` 生效、解除加载保留自身禁用、解禁用后 `Toggle` 恢复; `Focus` / `Blur` 各触发 `OnFocus` / `OnBlur` 一次且不改选中态; demo 亮 / 暗双主题实机复核文案位置 / 对比度、loading 旋转图标与禁用 65% 差异, 点击文案开关后状态与 `OnClick` 状态行同步.

- ✅ **Select 用户报障修复: 触发区按 ↑ 焦点跳到上方控件并出蓝框 / 清除重开高亮闪烁(2027-01-01)**:
  - **现象**: ① 默认不高亮首项的 Select 获得键盘焦点时按 ↑, 焦点跑到上方其它 Select 上, 一排控件全出现蓝色焦点框; ② `WithSelectDefaultActiveFirst(false)` 下清除后重新打开, 能看到上次的高亮先亮一帧再消失(闪烁)。
  - **根因**: ① 可聚焦原生 Button / Edit 的 `EnableSwitchFocus(true)` 会让框架在元素 KeyDown 之前把 ↑↓ 当焦点切换消费, 元素级 KeyDown 拦不住, 原生 `EnableDrawFocus` 还会给被切到的控件画蓝框; ② `Open` 在 `panel.ShowAt` 之后才 `setActive / clearActive`, 弹层先显示上一次残留的行焦点/高亮一帧再被清掉。
  - **修法**: ① 新增 `installKeys` 把触发区 / 搜索 Edit 的键盘挂宿主窗口级 `AddEvent_KeyDown(..., allowAddingMultiple=true)`, 先判 `XWnd_GetFocusEle` 是自身再分发并置 `pbHandled`(元素级 KeyDown 保留作回退), 销毁时按 ID `RemoveEvent`; 触发区与条目 Button `EnableDrawFocus(false)` 关原生焦点框; ↑/↓ 在弹层关闭时也打开弹层。② `Open` 先在弹层隐藏态清掉旧行焦点、写入 `active` 并重绘行, 再 `ShowAt`, 显示后只补行焦点; 非搜索行的高亮判定纳入 `active`(不受 `noHoverHl` 影响)。
  - **验收**: `go test ./...` / `go vet ./...` / `go build ./...` 全绿; demo 表单2 焦点卡实机: 聚焦后按 ↑ 打开下拉且上方一排 Select 不再出现蓝框; 清除后重开首帧无高亮残留; 搜索框选中后继续输入仍在同一 Edit 内过滤; DESIGN 第八节 252 与 DESIGN-PITFALLS 252 同步。

- ✅ **Select 用户报障修复: 多标签弹层空白/标签行不可见 / 单选框光标压在图标上 / 选后输入搜索词仍显示旧结果 / 清除后重开默认高亮上次项(2027-01-01)**:
  - **现象**: ① 标签模式录入多个标签后, 弹层底部大片空白, 自定义标签行不在列表里; ② 可搜索单选框选中条目后光标竖线压在条目图标/文字上; ③ 选中 React 后继续输入 `s`, 下拉仍显示 React / 旧候选, 必须失焦再输入才正常过滤; ④ `WithSelectDefaultActiveFirst(false)` 的常规下先选 条目 C, 清除后再次打开默认仍高亮 C。
  - **根因**: ① `ScrollArea` 是 `LayoutFrame`, 动态变高只调 `scroll.SetRectEx` 没同步 `xui.ItemSize` 布局项高度, 滚动视口仍停在首建时的 2 行高, 后面的自定义标签行被裁在视口外; ② 单选框空搜索词时透明 Edit 仍从内容起点铺满, 光标落在触发区自绘的条目图标左侧; ③ `chooseItem` 先清 `searchQuery` 再关层, `Close` 的 hadQuery 为假没标 `rowsDirty`, 下次输入打开时 `Open` 复用上次的过滤行却没按新查询重建; ④ `setActive(-1)` 直接 return, 旧的行焦点/active 没清掉, 弹层重新激活时焦点回落到上次的 条目 C 行按钮; ⑤ 单选框选中后 `focusSearchEdit` 用 `xui.StateOf(Edit).Focused` 做守卫, 弹层关闭/Edit 挪位后状态标志未及时翻转时跳过聚焦, 随后键入落不到 Edit。
  - **修法**: ① `layoutPopup` 同时 `xui.ItemSize(scroll, w, h)` + `SetRectEx`; ② 单选框空查询且已选中时有选中项时, Edit 左缘移到条目图标 + 文字之后(光标跟在 label 后), 有查询词时再回到内容起点显示搜索词; ③ `prepareRows` 记录 `builtQuery`, `Open` 发现 `rowsDirty || builtQuery != searchQuery` 就重建行; ④ 新增 `clearActive` 清 active 并清掉非搜索弹层窗口的行焦点, `setActive(idx<0)` 与 `Open` 无初始高亮时调用它; ⑤ `focusSearchEdit` 去掉状态守卫, 直接 `edit.SetFocus()`(控件禁用时早退)。
  - **验收**: 新增 `TestSelectBuiltQueryAndCustomRows`; `go test ./...` / `go vet ./...` / `go build ./...` 全绿; demo 表单2 实机复验: 标签连续创建 `dsa`/`cv`/`vvv` 后下拉高度贴合内容且自定义行可见; 单选框选中 React 后光标在文字后、紧接着输入 `s` 立即过滤出 Svelte/Solid(弹层关闭后仍保有 Edit 焦点); 清除 条目 C 后再次打开无预高亮; DESIGN 第八节 251 与 DESIGN-PITFALLS 251 同步。

- ✅ **antd Select 台账与组件扩展: 多选 chips / 标签与分词 / 搜索过滤排序与空态 / 清除 / 加载 / 前后缀 / 焦点与滚动方法 + demo 表单2 对照示例(2027-01-01)**:
  - **台账**: 新增 [docs/antd/select.md](antd/select.md) 第十七节(17.1–17.9)与 [ANTD-AUDIT.md](ANTD-AUDIT.md) 组件清单第 16 项: SEL1 单选核心 / SEL2 受控值与回调 / SEL3 多选(maxCount / maxTagCount / 退格) / SEL4 可搜索(过滤字段·自定义·关闭·排序·空态·OnSearch) / SEL5 标签自由创建 / SEL6 自动分词 / SEL7 清除 / SEL8 加载 / SEL9 前后缀 / SEL10 定位与宽度 / SEL11 尺寸(只保留 default·sm) / SEL12 校验·禁用·只读与 Field / SEL13 键盘与焦点方法 / SEL14 ScrollTo / SEL15–SEL19 不搬项(视觉钩子 / 自定义渲染 / 虚拟滚动 / React DOM 属性 / 旧写法).
  - **Select 扩展**(`components/select.go`): 选项 `WithSelectMultiple/Tags/Values/MaxCount/MaxTagCount/Search/Filter/FilterOff/OptionFilterProp/FilterSort/TokenSeparators/Tokenize/DefaultActiveFirst/NotFound/PopupWidth/Clear/Loading/PrefixIcon/PrefixText/SuffixIcon/SuffixText/OnChange/OnChangeItems/OnSelect/OnDeselect/OnClear/OnSearch/OnOpenChange/OnFocus/OnBlur/OnActive`; 运行时 `Values/SelectedItems/SetValues/SetPlaceholder/SetLoading/Loading/SetMaxCount/Focus/Blur/ScrollTo/OnChangeItems/OnSelect/OnDeselect/OnClear/OnSearch/OnFocus/OnBlur/OnActive`.
  - **实现**: 多选维护有序 `values`, 触发区 chips(高 21 / rounded-sm / text-xs, × 移除, 超宽或 maxTagCount 折叠 `+N`, 搜索词为空时 Backspace 删末尾), 点击 / Enter / Space 切换且弹层保持打开, 行右侧 Check 标出全部选中项, `maxCount` 达到上限后未选项按禁用态展示不可选(已选项仍可取消), 回调 `OnSelect/OnDeselect/OnChangeItems`(单选保留 `OnChange(item)`); 标签模式保存自定义标签并在输入未匹配文本时于下拉末尾追加同文本新建行, 点击 / 回车创建并选中; `showSearch` 在触发区叠透明原生 Edit(弹层 `newPopoverPanelEx(..., activate=false)` 非激活, 焦点留在 Edit; 点宿主空白区由窗口 `LButtonDown` 兜底关闭), 输入即过滤(默认 Text/Value 不区分大小写包含, 字段限定 / 自定义过滤 / 关闭内置过滤 / 组内稳定排序), 空态行 40 高居中 muted, 过滤变化后重建行并 resize/Relocate 弹层, 多选/标签选中后清空搜索词; 分词按分隔符集合或自定义 tokenizer 批量选中/创建; 清除钮悬停或键盘聚焦时替代箭头, 清空按文档顺序回调; loading 用 `IconRotated(loader-circle, xui.Spin(...))` 旋转并显式停表; prefix 图标/文字与 suffix 图标/文字参与量宽 / 截断 / chips 与 Edit 布局; `OnFocus/OnBlur` 走逻辑焦点(弹层打开不算失焦, 搜索形态跟随 Edit); `WithSelectDefaultActiveFirst(false)` 关闭无选中值时的首项预高亮; `Focus/Blur/ScrollTo` 与 `OnActive` 补齐.
  - **踩坑/修正**: 单选框开启 showSearch 后若沿用默认 item-aligned, 弹层会盖住触发区导致搜索词不可见 → 默认改为常规锚定下方起始(多选/标签同, 显式 `WithSelectAlignItem(true)` 可恢复); 搜索行用普通 Element + LButtonUp(不能用 Button 焦点, 也不能开 `EnableMouseThrough`), 标签/分隔线/空态行关掉焦点三件套; `SetGroups/SetItems` 替换数据时清空自定义标签并丢弃不存在值; 多选 `SetValues` / 标签同步去重并保留顺序.
  - **demo / 文档**: demo 表单2「独立 Select」卡新增: 多选(maxCount 3 / maxTagCount 2 / 清除 / 状态回调)、标签(逗号分词 / 新建 / 清除)、搜索(前缀图标 / 清除 / OnSearch·OnActive 状态)、搜索增强(多选 + optionFilterProp=label + filterSort + maxTagCount)、清除/加载/前后缀同行示例、焦点与 defaultActiveFirst(false) + 聚焦/失焦/切换 loading 按钮、Field 多选必填校验; DESIGN 组件表 / 语义汇总 / 组件 API / 已知差异与 README 组件表同步.
  - **验收**: 新增 `TestSelectModelDefaults` / `TestSelectVisibleRowsFilter` / `TestSelectTagsCreateRow` / `TestSelectValuesAndTags` / `TestSelectSplitTokensAndTokenize`(既有 typeahead 用例保留); `go test ./...` / `go vet ./...` / `go build ./...` 全绿; demo 150% DPI 亮色实机点验: 多选 chips 折叠与取消选中后未选项恢复可用、清除钮悬停显示并点击清空不弹层、标签输入 `grape` 新建行回车创建为 chip、搜索单选下方锚定可见搜索词与过滤/空态/Esc 还原、focus/OnFocus/OnBlur/OnActive 状态、loading 启停与 suffix 切换、Field 多选空值必填失败与选中后通过.

- ✅ **ANTD-AUDIT 拆分: 索引 + 按组件分文件(2027-01-01)**:
  - **改动**: `docs/ANTD-AUDIT.md`(425KB / 2508 行)拆为索引(用途 / 组件清单 / 新组件模板, 约 8KB)+ `docs/antd/` 下 15 个组件正文文件(`cascader.md` / `auto-complete.md` / `checkbox.md` / `date-picker.md` / `slider.md` / `time-picker.md` / `pagination.md` / `dropdown.md` / `menu.md` / `tabs.md` / `color-picker.md` / `transfer.md` / `input-number.md` / `mentions.md` / `radio.md`); 组件清单的组件名链接到对应文件, 各正文首行加返回索引链接, 节号 / 编号保持不变; 正文里的相对链接按新路径修正(README 退回 `../../README.md`); AGENTS.md / HANDOFF.md 的台账入口与目录树同步。
  - **验收**: 15 个文件的正文与原对应小节逐字保留(脚本断言), 索引与正文所有相对链接目标存在。
- ✅ **antd Radio 台账与组件落地: 批量 options / block 等分 / 按钮样式(描边·实心·尺寸档) / 焦点回调与方法 + demo 表单5 对照示例(2027-01-01)**:
  - **台账**: [ANTD-AUDIT.md](ANTD-AUDIT.md) 新增第十六节(16.1–16.9)与组件清单第 15 项: RD1 受控单选 / RD2 条目禁用 / RD3 批量 options / RD4 组值与回调 / RD5 方向 / RD6 组级禁用 / RD7 block / RD8 按钮样式 / RD9 描边·实心 / RD10 尺寸档 / RD11 focus·blur 与焦点回调 / RD12 Field; 样式钩子 / name·DOM 属性 / ReactNode 标签 / 非字符串值 / Grid 栅格 / 独立 Radio.Button 类型不做。
  - **Radio 扩展**(`components/radio.go`): `WithRadioDisabled` / `WithRadioButton` / `WithRadioButtonStyle` / `WithRadioButtonSize`; `Focus` / `Blur` / `OnFocus` / `OnBlur`(SetFocus/KillFocus 重绘并转发); 按钮样式按 shadcn toggle 令牌自绘(描边未选 bg-card、悬停/选中 bg-muted; 实心选中 bg-primary + primary-foreground; 禁用逐层 ×50% 且文字与宿主预混; invalid 红边与 focus-visible 环带内缩 3px), 尺寸档 `RadioButtonSizeSmall/Medium/Large` = 28/32/36 高, 按组位置收首尾外圆角、内容居中; 圆形样式 block 时内容居中。
  - **RadioGroup 扩展**(`components/radiogroup.go`): `RadioItem{Value,Text,Disabled}` + `WithRadioGroupItems` / `AddItems`; `WithRadioGroupBlock` / `SetBlock` / `Block` 横向等分(Weight 1)+居中; `WithRadioGroupOptionType` / `SetOptionType` / `OptionType` 按钮样式(间距归零成无缝组); `WithRadioGroupButtonStyle` / `SetButtonStyle` / `ButtonStyle`; `WithRadioGroupSize` / `SetSize` / `Size`(组直下条目高度随档位更新); 组级禁用改用 `SetDisabled` 逐条记录/恢复自身禁用态; 运行时切换重排重绘与主题切换重量宽保持。
  - **demo / 文档**: demo 表单5 新增批量 options(含禁用项)/ 按钮样式描边·实心 / 小·大尺寸档 / block 等分(圆形与按钮)/ 焦点回调单选示例; DESIGN 组件表 / 语义汇总 / 新增映射行、README 组件表同步。
  - **验收**: 新增 `TestRadioButtonSpecAndGroupOptions` / `TestRadioItemOptionsAndEffectiveModes`; `go test ./...` / `go vet ./...` / `go build ./...` 全绿; 150% DPI PrintWindow 探针亮 / 暗主题核对横向·竖向无缝按钮组的首尾圆角与单线相邻边、描边/实心选中色、禁用 / invalid、三档尺寸、block 等分居中与自动 Focus 焦点环; 临时探针已删除。
- ✅ **Mentions 修复: 单行常驻滚动条 / 加载图标不转 / 光标移回 @ 选新名字残留旧名(2026-12-31)**:
  - **现象**: ① 单行提及输入框空着或只有一行文字时, 悬停右侧也挂着竖向滚动条; ② 异步加载行的 `loader-circle` 图标是静态的, 不旋转; ③ 先选一个提及(如 `@alice `), 把光标移到 `@` 后从弹层再选一个(如 bob), 得到 `@bob alice ` 两个名字。
  - **根因**: ① 多行 Edit 默认 14px 字体行高 22 + 上下内边距 6×2 = 34 > 默认高 32, 滚动范围 `GetRange()=1`, 原生滚动条被判定可滚而悬停常驻(见 DESIGN 第八节 250); ② 加载行只画了静态 `p.Icon`, 没接 `xui.Spin` 旋转相位; ③ 选中只按 rc `replaceWithMeasure` 替换 `[前缀, 光标)`, 光标停在 `@` 后时旧名字在光标后原样保留。
  - **修法**: ① 提及多行上下内边距改 5(5 + 22 + 5 = 32 刚好装下一行), 溢出(换行 / 到 maxRows)时滚动条照常悬停显示; ② `paintLoadingRow` 改用 `p.IconRotated(..., xui.Spin(hEle, true)*2π)`, `SetLoading(false)` / 隐藏加载行 / 关层 / 销毁时显式 `xui.Spin(false)` 停表; ③ 新增 `mentionsReplaceMention`: 光标落在已有提及词内部(前缀后、词尾前)时整词替换到词尾, 前后分隔符去重规则不变, 词尾 / 普通输入仍走 `mentionsReplace`。
  - **验收**: 单测新增 `TestMentionsReplaceMention` 7 例(`@alice ` 光标在 `@` 后选 bob → `@bob ` / 词中 / 多提及 / 无分隔符 / 词尾与普通输入); 探针(高 32): padY 5 空与单行 `range=0`、`vShow=false`, 两行 `range=1`、`vShow=true`; demo 实机: 单行悬停无滚动条、输入换行后悬停出滚动条; 加载行图标旋转; `@alice ` Home+→ 移到 `@` 后选 bob 得 `@bob `; `go test ./...` / `go vet ./...` / `go build ./...` 全绿。

- ✅ **antd Mentions 台账与组件落地: 前缀触发 / 多前缀 / 过滤 / 选中回填与 split / OnSearch 异步 / 键盘 / 自动大小 / 前缀行锚定 / 清除 / 校验·禁用·只读与 Field / ParseMentions + demo 表单2 对照卡(2026-12-31)**:
  - **台账**: [ANTD-AUDIT.md](ANTD-AUDIT.md) 新增第十五节(15.1–15.9)与组件清单第 14 项: MENT1 提及核心与选项 / MENT2 前缀触发与校验 / MENT3 过滤 / MENT4 选中回填与 split / MENT5 OnSearch 异步 / MENT6 键盘与悬停 / MENT7 多行与自动大小 / MENT8 定位 placement / MENT9 清除 allowClear / MENT10 校验·禁用·只读与 Field / MENT11 受控值与回调 / MENT12 ParseMentions / MENT13 加载行; 形态变体 / 样式钩子 / JSX Option / ReactNode / warning / React 专属属性不做。
  - **新增组件 `mentions`**: `mentions.go` 嵌入 `Input` 多行壳体(原生 Edit 承载正文与输入法) + `popoverPanel` 非激活弹层 + `ScrollArea` 条目列表; `MentionsItem{Value,Label,Disabled}`、`MentionsPlacement`、`MentionsEntity`、`ParseMentions(text, prefixes, split)`; 选项 `WithMentionsItems/Value/Placeholder/NotFound/Prefix/Split/Filter/FilterOff/ValidateSearch/Placement/AutoSize/Rows/MaxRows/AutoFocus/Clear/Loading/Invalid/Disabled/ReadOnly/OnChange/OnSearch/OnSelect/OnClear/OnFocus/OnBlur/OnOpenChange/OnPressEnter`; 运行时 `Value/SetValue/Items/SetItems/SetLoading/Open/Close/IsOpen/SetPlaceholder/SetInvalid/Invalid/SetDisabled/Disabled/SetReadOnly/ReadOnly/OnChange/OnSearch/OnSelect/OnClear/OnFocus/OnBlur/OnOpenChange/OnPressEnter/Focus/Blur/FieldValue/SetFieldState/FieldDisabled`。
  - **实现**: 触发引擎按光标前最后一个前缀测量(多前缀取最靠后 / 邮箱连续 @ 沿用原测量 / 默认校验搜索词不含 split / 可自定义), 默认过滤按 Value 不区分大小写包含(可自定义 / 关闭), 搜索词或前缀变化才回调 `OnSearch(search, prefix)`; 选中按 rc `replaceWithMeasure` 口径把 `[前缀, 光标)` 替换为 `prefix+Value+split`(默认 `" "`, 前后分隔符去重 / 光标后重复值后缀裁剪 / 光标落在插入段后), 依次 `OnChange(新文本)` → `OnSelect(item, prefix)`, 不触发 `OnSearch`; 弹层非激活锚定前缀行(下方默认, 放不下翻上方并夹进工作区, 过滤 / 加载高度变化 `Relocate` 回锚点), 条目 28 高 ComboboxItem 风格(悬停 / 键盘高亮 Accent, 禁用 50% 预混不可选), 空态"没有找到结果。", 加载行 `loader-circle` + "加载中..."; ↑↓ 跳过禁用与隐藏循环 / Enter 选中(无可用项关闭弹层, 加载中吞掉不换行) / Esc 关闭并忽略本次测量, 弹层关闭后按键交还原生; 自动高度按 `GetRowCountEx` × 行高夹在 minRows / maxRows(到上限恢复滚动), 无上限时关原生滚动条; 清除钮复用 Input 清除钮(多行画在右上角首行), 点击依次 `OnChange("")` → `OnClear()`; 禁用 / 只读 / 校验(invalid) / Field 级联; 全程用 rune 下标处理中文与多行。
  - **Input 扩展**: `components/input.go` 多行形态放开 `clearBtn`(不再强制关闭): `syncPadding` 右侧让出 6+24+6=36、`trackHover` 多行有清除钮时也跟踪悬停、`paintAddons` 多行分支在右上角首行位置画 24×24 幽灵 ×(有文本且悬停 / 聚焦显示, 禁用 / 只读隐藏); 单行 / 多行共用新抽出的 `paintInputBtn`(悬停底色 / 按压下沉 / 命中区登记口径一致)。
  - **踩坑**: ① 多行 Edit 的 Enter 在 KeyDown 置 `pbHandled` 后仍会翻译出 WM_CHAR('\r') 写换行 → 弹层消费 Enter 时加 `suppressEnterChar` 标记并在 `AddEvent_Char` 吞掉随后的 '\r'/'\n'(见 DESIGN 第八节 248); ② 多行 Edit 的 `GetCurPos/GetLength/RowColToPos/PosToRowCol` 都是 rune 下标、`GetText` 换行是 `\n`、`GetPointEx` 的 y 是行底边、`SetSelect` 空选区不定位光标、`SetText/AddText` 程序化写入不派发 `Edit_Changed` → 触发 / 替换 / 行列换算全程 []rune, 定位用 `SetCurPosEx`, 弹层行底取 `GetPointEx`, 程序化写入加 suppress(见第八节 249)。
  - **demo / 分发**: demo 表单2 新增「提及(Mentions)」卡(基本 + 状态 / 多前缀 + 自动大小 + 清除钮 / 异步加载 + 自定义过滤 / placement top + 自定义 split / 禁用·只读·校验 / Field 必填校验); `registry.json` 新增 `mentions`(`files: mentions.go + input.go + scrollbar.go + group.go + filedialog.go + popup.go + scrollarea.go + textopt.go`, deps 空); DESIGN 组件表 / 语义汇总 / 变体映射 / 已知差异 / 第八节索引 248·249、DESIGN-PITFALLS 248·249、README 组件表、HANDOFF 组件覆盖 83 同步。
  - **验收**: 新增 `components/mentions_test.go` 7 组单测(前缀查找与触发解析含邮箱 / 过滤 / 替换与分隔符去重·后缀裁剪·中文·多行 / 行列换算 / 活动项循环跳过禁用与隐藏 / ParseMentions / 选项默认值与 nil 安全); `go test ./...` / `go vet ./...` / `go build ./...` 全绿; 临时项目 `add mentions` 与 `add --all` 后 `go build ./ui` 均通过; demo 实机点验(亮 / 暗主题): `hi @al` 弹层锚定 @ 行下方 → 回车回填 `hi @alice ` 无换行, 多前缀 `#bo` 点击行回填 `#bob`, 自动大小 2→4 行、清除钮回落 2 行, 异步 `@a` 过滤 4 条且 ↓ 跳过禁用 Charlie 选中 Frank, placement top 贴前缀行上方, Esc 关闭保留文本, 禁用 / 只读键入不生效, Field 空值报错 → 选中回填后通过。

- ✅ **antd InputNumber 台账与组件落地: 值域·步进·精度 / 高精度 stringMode / formatter·parser / 清除 / 滚轮 / 拨轮 / 超范围错误态 / Field + demo 表单1 对照卡(2026-12-31)**:
  - **台账**: [ANTD-AUDIT.md](ANTD-AUDIT.md) 新增第十四节(14.1–14.9)与组件清单第 13 项: IN1 值域·步进·精度 / IN2 值·受控·onChange / IN3 stringMode / IN4 formatter·parser·decimalSeparator / IN5 步进按钮与拨轮 / IN6 键盘 / IN7 滚轮 / IN8 失焦提交 / IN9 清除 / IN10 前后缀 / IN11 尺寸 / IN12 禁用·只读·校验与 Field / IN13 onStep 信息 / IN14 焦点与光标 / IN15–IN18 不搬项(形态变体 / 样式钩子 / addon / 清除钮配置对象).
  - **新增组件 `input-number`**: `inputnumber.go` 嵌入 `Input`, 内部定点十进制 `decNum`(`big.Int` 未缩放值 + 小数位)做解析 / 加减 / 比较 / 四舍五入; `InputNumberMode`(`InputNumberModeInput` 默认右侧上下箭头列 / `InputNumberModeSpinner` 拨轮左 − 右 +)、`InputNumberStepType`(`InputNumberStepUp/Down`)、`InputNumberEmitter`(Handler / Keyboard / Wheel)、`InputNumberStepInfo{Offset,Type,Emitter}`、`InputNumberFormatInfo{UserTyping,Input}`、`InputNumberCursor`(End / Start / All); 构造选项 `WithInputNumberValue/ValueString/Min/Max/Step/MinString/MaxString/StepString/Precision/StringMode/Formatter/Parser/DecimalSeparator/Controls/ControlIcons/Mode/Keyboard/ChangeOnWheel/ChangeOnBlur/Clear/Placeholder/Prefix/Suffix/LeadingIcon/Size/Invalid/Disabled/ReadOnly/OnChange/OnChangeString/OnStep/OnStepString/OnClear/OnPressEnter/OnFocus/OnBlur`; 运行时 `Value/ValueString/HasValue/SetValue/SetValueString/Clear/Min/Max/Step/Precision/SetMin/SetMax/SetStep/StringMode/OutOfRange/OnChange/OnChangeString/OnStep/OnStepString/OnClear/OnPressEnter/OnFocus/OnBlur/Focus/Blur/SetInvalid/Invalid/SetDisabled/Disabled/SetReadOnly/ReadOnly/FieldValue/SetFieldState/FieldDisabled`.
  - **实现**: step 只作用于步进不吸附手输值(与 `Input.WithStepper` 的吸附刻度区分); 键入合法且在范围内即时 `OnChange` / `OnChangeString`(不取整不夹取), 非法或超范围文本不改值不回调; 失焦 / 回车提交夹取值域 + 按精度四舍五入(半数远离零)+ 必要时回调 + 重写展示, 非法文本回退最近有效值, `changeOnBlur=false` 失焦不提交; 步进到边界忽略对应方向、Shift 10× step、`OnStep` 带 offset/type/emitter; 滚轮仅 `changeOnWheel` 且聚焦时接收(聚焦开启元素滚轮事件、失焦关闭, 累加 120 一档、反向清零); `allowClear` 有文本(含 "0")且悬停 / 聚焦显示 ×, 清除顺序 `OnChange(false)` → `OnClear()`; formatter 接收规范十进制字符串、parser 返回十进制字符串、`decimalSeparator` 作用于展示与解析, 键入中不重写文本; 受控超范围(`SetValue(99)` 配 max 10)与动态 `SetMin/SetMax` 不夹取不回调, `OutOfRange()` + destructive 错误样式; 尺寸 default 32 / sm 28(圆角 `min(--radius-md,10)`、上下内边距 5/3); Field 集成(`FieldValue` 规范十进制字符串 / `SetFieldState` / `FieldDisabled`).
  - **Input 钩子**: `components/input.go` 新增 `inputNumberHook` 接口与 `number` 字段(附加件左右占位 / 绘制 / 步进部件激活, Input 不直接引用 InputNumber 类型, 单独安装 input 仍可编译)、`onClearClick` 清除回调、`radiusMode` / `padTop` / `padBot` 覆盖(sm 圆角与内边距)、清除钮在只读时隐藏; 附加件(右侧 20 宽箭头列 / 拨轮 24×24 按钮)全部自绘在 Input 壳内, 不建子元素.
  - **demo / 分发**: demo 表单1 新增「数字输入框」卡(基本 + OnChange 状态 / 尺寸 + 禁用·只读·校验 / 清除 + 拨轮 / stringMode 高精度 / formatter 千分位·decimalSeparator·百分比 / 前后缀·前置图标 / 键盘与滚轮 + OnStep 状态 / 超范围 SetValue(99) + 恢复按钮 / Field 必填校验); `registry.json` 新增 `input-number`(`files: inputnumber.go + input.go + scrollbar.go + group.go + filedialog.go + select_model.go`, deps 空); DESIGN 组件表 / 语义汇总 / 映射与已知差异、README 组件表、HANDOFF 组件覆盖(82 = 63 + 19)同步.
  - **验收**: 新增 `components/inputnumber_test.go` 8 组单测(定点十进制解析·四舍五入·格式化 / 值域·步进·精度 / 键入与失焦提交 / stringMode 高精度 / formatter·parser·decimalSeparator / 清除与滚轮 / 选项·动态值域·Field / 控件几何); `go test ./...` / `go vet ./...` / `go build ./...` 全绿; 临时项目 `add input` / `add input-number` / `add --all` 后 `go build ./ui` 均通过; 运行时探针实测上下箭头点击 3→4→3、键盘 ↑↓ 与 emitter、清除回调顺序、拨轮 +/−、stringMode 1e-14 步进、聚焦后滚轮步进 + formatter 展示、SetValue(99) OutOfRange; 150% DPI 亮 / 暗主题实机截图核对基本 / 清除悬停 × / 拨轮 / 高精度 / 格式化 / 前后缀 / 前置图标 / sm / 禁用 / 只读 / invalid / 超范围错误样式.

- ✅ **Transfer 搜索框左右各外扩 2px(2026-12-30)**:
  - **改动**: `transfer.go` 搜索框在行内容内缩 8px 的对齐基础上, 左右各再向外扩 2px(`transferSearchOutset = 2`, 左缘在复选框左缘外侧 2px、右缘在计数右缘外侧 2px); 搜索图标 / Edit 位置随壳体同步; 单测断言与 DESIGN / ANTD-AUDIT / README 同步.

- ✅ **Transfer 用户报障修复: 列表滚轮失效 / 滚动条拖不动 + 搜索框左缘与复选框对齐(2026-12-30)**:
  - **现象**: 列表内容溢出时滚动条滑块拖不动; 指针停在列表上滚轮没用(内容不足时反而把外层页面滚走); 要在列表里点很多下之后滚轮才偶发滚动; 搜索框左缘比表头 / 行复选框左缘靠左 8px。
  - **根因**: ① `XE_MOUSEWHEEL` 回调里的 `pPt` 是屏幕物理坐标(WM_MOUSEWHEEL lParam), 与布局用的元素内逻辑坐标不同, 按栏命中恒失败被当成"非列表区"转发外层; ② 滚轮回调里先把 `t.scroll` 加上步长再调 `clampScrollSide` 看"是否变化", 比较的是已被写过的值, 没夹取时恒返回 false → 既不重绘也不消费滚轮(点很多下只是反复触发重绘/hover); ③ 滚动条只画不处理鼠标, 没有拖拽; ④ 搜索框从栏内边缘 `innerL` 起画, 而复选框 / 行内容内缩 8px(见 DESIGN 第八节 247)。
  - **修法**: ① 新增 `transferWheelLocal` 把屏幕物理 `pPt` 经 `ClientToScreen` + `XEle_GetWndClientRectDPI` + DPI 换算成元素内逻辑坐标再做栏命中; ② 滚轮改完 `scroll` 后与改动前旧值比较决定重绘 / 置 `pbHandled`, 到边界 / 内容不足再转发外层 `LayoutFrame`; ③ 滚动条改 6px 宽可拖拽: 命中区贴列表右缘 10px, 点轨道把滑块中心跳到点击处并开始拖, `SetCapture` 拖出元素继续, 悬停 / 拖动加深; ④ 搜索框左右内缩 8px, 左缘与表头 / 行复选框对齐、右缘与计数对齐。
  - **验收**: 单测新增 `TestTransferScrollbarMetricsAndHit` 并补搜索框左对齐断言; `go test ./...` / `go vet ./...` / `go build ./...` 全绿; 临时项目 `add transfer` 与 `add --all` 后 `go build ./ui` 通过; 探针(30 项 / 高 240, 150% DPI)实测鼠标移到列表后滚轮每格 3 行(content1..8 → content6..11)、拖滑块到 content19..24、内容不足时滚轮转发外层页面滚动; demo 表单2 实测搜索框与复选框 / 计数对齐; DESIGN 第八节 247 与索引、ANTD-AUDIT 第十三节、README 同步.

- ✅ **antd Transfer 台账与组件落地: 双栏穿梭 / 三态全选 / 双栏搜索 / 单向 / 分页 / 校验与 Field / 键盘 + demo 表单2 对照卡(2026-12-30)**:
  - **台账**: [ANTD-AUDIT.md](ANTD-AUDIT.md) 新增第十三节(13.1–13.9)与组件清单第 12 项: TR1 双栏穿梭核心 / TR2 目标键与 OnChange / TR3 选中与 OnSelectChange / TR4 全选半选 / TR5 双栏搜索 / TR6 操作按钮 / TR7 oneWay / TR8 分页 / TR9 禁用 / TR10 校验与 Field / TR11 键盘与焦点 / TR12 滚动与列表高度 / TR13–TR17 不搬项(自定义渲染 / 自定义操作文案 / 样式钩子等).
  - **新增组件 `transfer`**: `TransferItem{Key,Label,Disabled}` / `TransferDirection`(`TransferLeft/TransferRight`, `String()` 返回 "left"/"right") / `NewTransfer(x,y,cx,cy,parent, opts...)`; 构造选项 `WithTransferItems/TargetKeys/Titles/ItemUnit/NotFound/SearchPlaceholder/Search/Filter/OneWay/Pagination/ShowSelectAll/Height/Disabled/Invalid/OnChange/OnSelectChange/OnSearch`; 运行时 `Items/SetItems/TargetKeys/SetTargetKeys/SourceSelectedKeys/TargetSelectedKeys/SetSelectedKeys/SearchValue/SetSearchValue/SetDisabled/Disabled/SetInvalid/Invalid/OnChange/OnSelectChange/OnSearch/FieldValue/SetFieldState/FieldDisabled`; 程序化 `Set*` 不触发回调, 回调参数为副本.
  - **实现**: `transfer.go` 单元素自绘(两栏 Card + 1px Border + RadiusLg, 标题行 16px 三态复选框 + 标题 + 计数, 32 高行 hover bg-accent / 选中 bg-muted / 16px 复选框, 中间 32×32 图标操作钮, 页脚 28 高简单分页器, 4px 自绘滑块) + 两个透明原生 Edit 承载搜索框; 左栏按 items 顺序、右栏按 targetKeys 顺序(缺失键忽略); 右移前置 concat / 左移剔除, 移动清空源侧选中, 回调顺序清选中 → OnSelectChange → OnChange; 表头三态只统计过滤后可见且未禁用项, 隐藏选中保留; 单向右栏行尾移除钮(无复选框 / 无全选, 只留右移钮), 移除回调 direction=left; 双栏独立搜索默认大小写不敏感包含 Label, 自定义 filter 仅非空输入调用, Esc 清空回调 OnSearch(dir,""), 过滤不清选中并夹取页码; 分页每栏独立页码; 整体禁用 50% 透明并禁用 Edit, invalid 两栏边框换 Destructive, Field 集成; 根元素 Tab 站点 + 窗口级 KeyDown 分派(↑↓/Home·End/←→/Space/Enter/Ctrl+A/PageUp·Down), 键盘操作先 `xui.NoteKeyboard()` 使聚焦行 2px Ring 显示, Shift+点击过滤后可见列表区间选择.
  - **踩坑**: 父级 `LButtonDown` 里的 `SetFocus()` 会抢走子 Edit 焦点(点搜索框没反应), 命中搜索框区域时不抢(见 DESIGN 第八节 245); 根元素开 `XE_MOUSEWHEEL` 会吞掉外层 ScrollArea 滚轮, 列表滚不动 / 到边界 / 非列表区时沿父链手动 `XSView_ScrollPosYV` 转发一档(见第八节 246).
  - **demo / 分发**: demo 表单2 新增「穿梭框(Transfer)」与「穿梭框 · 扩展」两张卡(基本用法 + 回调状态 / 搜索 + OnSearch 状态 / 单向 / 分页 / 整体禁用与校验失败 / Field 必填校验 + 切换禁用按钮); `registry.json` 新增 `transfer`(`files: transfer.go + textopt.go + cursor.go`, deps 空); DESIGN 组件表 / 语义汇总 / 变体映射 / 已知差异、README 组件表、HANDOFF 组件覆盖(81 = 63 + 18)同步.
  - **验收**: 新增 `components/transfer_test.go` 9 组单测(拆分顺序 / 移动与回调顺序参数副本 / 全选三态与过滤保留 / Shift 区间 / 单向移除 / 搜索过滤与 Esc / 分页夹取 / 选项与 Field / 布局与命中); `go test ./...` / `go vet ./...` / `go build ./...` 全绿; 临时项目 `add transfer` 与 `add --all` 后 `go build ./ui` 均通过; demo 150% DPI 亮 / 暗主题实机点验: 行选中半选减号与计数、右移前置与状态 Label、搜索框聚焦键入过滤与 Esc 清空、单向右栏 × 移除、分页下一页 2/3、键盘 ↓ + Space + Enter 移动、禁用 / 校验 / Field 必填、聚焦行 Ring 与滚轮转发外层页面滚动.

- ✅ **ColorPicker 用户报障修复: 单滑块时预览块收小 + 格式下拉按钮与列表增宽(2026-12-29)**:
  - **现象**: 未开启透明度(只有一条色相条)时, 右侧 44×44 当前颜色预览块比滑块条大很多, 显得突兀; 格式下拉列表宽 64, 当前项 "RGB ✓" 的文字与对勾挤在一起, 右侧像被裁掉; 输入行左侧格式下拉钮宽 44 也太紧凑。
  - **根因**: 预览块固定 44×44 只按两条轨道(色相 + 透明度)比例设计; 格式下拉宽 64 扣掉内边距与对勾区后文字区只剩约 28px, 放不下 "RGB"; 格式钮宽 44 扣掉左右留白与 chevron 后文字区同样只有约 28px。
  - **修法**: 新增 `previewSize()`: 仅色相条时预览块 28×28(圆角 6), 开启透明度两条轨道时保持 44×44(圆角 8); 弹层默认高 344→328(开启透明度仍 354); 格式下拉宽 64→80, 文字区约 44px, "RGB" 与对勾留出间距; 格式下拉钮宽 44→60, 文本左内边距 6 / 右距 chevron 2 / chevron 右内边距 4, 文字区约 36px; RGB / HSB 三数值框因行内让位变窄, 左右文字内边距从 10 收到 5(`Input` 内部 `withInputPadX`), 三位数字仍完整显示.
  - **验收**: `TestColorPickerPopupGeometry` 更新为 296×328 / 开启透明度 354; `go test ./...` / `go vet ./...` / `go build ./...` 全绿; 临时项目 `add color-picker` / `add --all` 后 `go build ./ui` 通过; demo 150% DPI 实机: 单滑块面板预览块 28×28 比例协调、格式下拉钮与列表 "RGB ✓" 完整显示不拥挤; DESIGN 组件表、ANTD-AUDIT 12.4 同步.

- ✅ **ColorPicker 用户报障修复: 圆角 SV 色卡四角与窄胶囊滑条两端绘制异常(2026-12-29)**:
  - **现象**: SV 色卡左下 / 右上 / 右下角出现漏底色 / 重影, 色相条与透明度条两侧圆帽锯齿、边框断续(像小圆角描边又错位)。
  - **根因**: `FillRound` / `StrokeRound` 走 XDraw 自己的圆角路径, 与直通 D2D 的渐变 / 蒙版在 150% DPI 下圆角几何不一致: 描边弧内缩, 蒙版圆弧与描边不是同一条边界(DESIGN 第八节 244)。
  - **修法**: `d2dfill.go` 新增 `fillRoundRectSmooth` / `strokeRoundRectSmooth`(D2D 圆角矩形几何 + 同一套 `XDraw_ConvRect` 变换, 失败回落原 API); SV 四角蒙版后的描边、色相 / 透明度胶囊轨道与圆帽、44×44 预览块圆角填充与描边全部改走这套几何, 与渐变蒙版共用同一条边界。
  - **验收**: `go test ./...` / `go vet ./...` / `go build ./...` 全绿; 临时项目 `add color-picker` / `add --all` 后 `go build ./ui` 通过; 150% DPI `PrintWindow` 抓物理像素: SV 四角圆弧与 1px 边框同边界、无漏底色像素, 色相 / 透明度条两端圆帽与边框连续, 预览块四角平滑; DESIGN 第八节 244 与索引、ANTD-AUDIT 12.4、DESIGN 组件表同步.

- ✅ **ColorPicker 面板布局对齐 antd: 窄圆角胶囊滑条 / 透明度输入移入底部输入行 / 圆角 SV 色卡与预览块(2026-12-29)**:
  - **现象**: 面板与 antd 对照显得不协调: 色相 / 透明度条是 14px 直角粗条、透明度百分比输入占在透明度条右侧把滑块压短、SV 色卡四角是直角; 输入行左侧格式下拉带边框与输入框抢视觉。
  - **根因**: 首版面板按 232 窄宽排布, 透明度输入内联在条右侧, 滑条与 SV 用直角矩形绘制(XDraw 没有圆角裁剪, 见 DESIGN 第八节 243)。
  - **修法**: ① 面板默认宽 232→296、SV 272×156 圆角 6(矩形渐变后用 `fillPolygonsSmooth` 以面板底色盖四角 + `StrokeRound` 圆角边框, `color-picker` 闭包新增共用助手 `d2dfill.go`), 高度 344 / 开启透明度 354; ② 色相 / 透明度条改 8px 窄圆角胶囊(半径 4, `FillRound` 圆角底 + 内缩 radius 的渐变矩形 + 圆帽补色拼圆角), 色相滑块 16px / 透明度滑块 12px; ③ 透明度百分比输入(宽 68)移到输入行末尾, 与无边框格式下拉(宽 44, 对齐 antd "HEX ⌄") + 主输入同一行, 滑块列恢复与色相条等宽; ④ 预览块 44×44 圆角 8 与滑块列垂直居中; ⑤ `WithColorPickerWidth` 只改触发区宽(弹层固定 296)。
  - **验收**: `TestColorPickerPopupGeometry` 更新为 296×344 / 354; `go test ./...` / `go vet ./...` / `go build ./...` 全绿; 临时项目 `add color-picker` 与 `add --all` 后 `go build ./ui` 通过; demo 150% DPI 实机: 圆角 SV 色卡、窄圆角胶囊色相 / 透明度条、44×44 圆角预览块(半透明棋盘格底)、底部 `RGB⌄ / 139 / 92 / 246 / 100 %` 与 `HEX⌄ / # 8b5cf6 / 100 %` 布局与 antd 对照协调, `100 %` 完整显示; DESIGN 第八节 243 与索引、ANTD-AUDIT 第十二节、DESIGN 组件表同步.

- ✅ **ColorPicker 用户报障修复: 透明度条拖不到 100 / 输入 100 被截断 + 滑块右侧补当前颜色预览块(2026-12-29)**:
  - **现象**: ① 透明度条拖到最右端最多 99%, 百分比输入框输入 100 后第三位被 `%` 后缀区域截断; ② 面板里只能从触发区看当前颜色, 滑块条右侧没有当前颜色预览块(antd 面板在滑块右侧直接放当前色块).
  - **根因**: ① 滑条指针坐标范围是 `[0, w-1]`, 用 `x/w` 换算 0..1 时最右一列最大只有 `(w-1)/w`(255→253 = 99%), 色相若映射 360 还会被 `math.Mod` 折回 0; 拖拽最后一段移动可能被系统合并进 mouseup 前, 松手停在最后一次 MouseMove 的位置; ② 百分比输入框宽 62, 扣掉左右内边距与 `%` 后缀后文字区只剩约 27px, 放不下 "100"; ③ 面板滑块区原本只有色相条 / 透明度行, 没有当前色预览块(DESIGN 第八节 242).
  - **修法**: ① 新增 `sliderFraction(x, w) = clamp(x, 0, w-1)/(w-1)` 统一用于 SV / 色相条 / 透明度条指针映射(色相最右端映射 359° 不折返); `onSVUp` / `onHueUp` / `onAlphaUp` 在释放点补算一次并仅在值变化时应用(不破坏"松手不额外回调 OnChange"); ② 透明度百分比输入框加宽到 72, `100 %` 完整显示; ③ 面板色相 / 透明度行改为横向"滑块列 + 40×40 当前颜色预览块"布局: 滑块列(Weight 1)竖排色相条与透明度行, 右侧预览块自绘圆角 8 边框 + 色芯(半透明时内缩 3px 棋盘格底 + 带 alpha 色芯, 空值 muted), 纯展示不参与焦点 / 点击; 面板默认高 298→316(开启透明度仍 340).
  - **验收**: 新增 `TestColorPickerSliderFraction`(0→0、w-1→1、越界夹取、w≤1 安全), `TestColorPickerPopupGeometry` 更新为 232×316 / 开启透明度 340; `go test ./...` / `go vet ./...` / `go build ./...` 全绿; 临时项目 `add color-picker` / `add --all` 后 `go build ./ui` 通过; demo 150% DPI 实机: 透明度条拖到最右与点击最右边缘值变 `#8b5cf6ff`、输入框显示完整 `100 %`、输入 100 值变 `ff`; 47% 时预览块显示棋盘格 + 半透明紫; 非透明度分组预设面板色相条右侧同样显示红色预览块; DESIGN 第八节 242 与索引、ANTD-AUDIT 第十二节、DESIGN 组件表同步.

- ✅ **antd ColorPicker 台账批次 C 落地: 编码格式切换 / 透明度 / 分组预设 / 定位 / 紧凑触发区 / 焦点与面板键盘 + demo 表单5 扩展示例(2026-12-29)**:
  - **新增 API**: `ColorFormat`(`ColorFormatHex` 默认 / `ColorFormatRGB` / `ColorFormatHSB`, `String()` 返回 HEX/RGB/HSB) + `WithColorPickerFormat(ColorFormat)` / `WithColorPickerDisabledFormat(on ...bool)` / `OnFormatChange(func(ColorFormat))` / `WithColorPickerOnFormatChange` / `Format()` / `SetFormat(f)`; `WithColorPickerAlpha(on bool)` + `Alpha() int`(0~255, 未开启恒 255); `ColorPickerPresetGroup{Label string; Colors []string; DefaultOpen bool}` + `WithColorPickerPresetGroups([]ColorPickerPresetGroup)`; `WithColorPickerHideText()`; `WithColorPickerSide(PopoverSide)` / `WithColorPickerAlign(PopoverAlign)` / `WithColorPickerSideOffset(px int32)`; `Focus()` / `Blur()` / `OnFocus(func())` / `OnBlur(func())` 与 `WithColorPickerOnFocus` / `WithColorPickerOnBlur`.
  - **值格式(拍板)**: 透明度关闭时值恒为 6 位 `#rrggbb`(与旧行为一致), `WithColorPickerAlpha(true)` 开启后 `Value()` / `OnChange` / `OnChangeComplete` / 触发区文本恒为 8 位 `#rrggbbaa`(6 位输入补 `ff`, 预设选中复位 `ff`); `normalizeHex` 扩展接受 3 / 4 / 6 / 8 位 hex(4 位按 CSS 规则展开为 8 位); `Alpha()` 提供 0~255 读取.
  - **编码格式**: 面板输入行左侧加格式下拉钮(同输入框壳体, 当前格式名 + chevron, 悬停 `Muted`; 点击弹出 64 宽非激活下拉小窗, HEX/RGB/HSB 条目 + 当前项对勾, 点面板内其它区域 / Esc / 面板关闭收起), 按格式渲染 1 个 Hex 框(`#` 前缀)或 3 个数值框(RGB 0~255 / HSB H 0~359 · S·B 0~100, 占位符提示顺序), 三框都合法才应用; 值进出恒为 hex(格式只影响输入区显示与解析); 用户经下拉切换才回调 `OnFormatChange`, 程序化 `SetFormat` 不回调; `WithColorPickerDisabledFormat` 锁定后无下拉钮、输入区占满整行.
  - **透明度**: 开启后色相条下加透明度行 = 棋盘格底透明度条(`Background`/`Muted` 4px 格 + 透明→当前色渐变 + 1px `Border` + 白圆滑块) + 百分比输入(0~100, `%` 后缀, 宽 62); 条点 / 拖与输入走 `setAlpha`, 每次变化回调 `OnChange`, 松手 / 输入有效变化回调 `OnChangeComplete`; Hex / RGB / HSB 输入只改 RGB 保留 alpha, 透明度条 / 输入只改 alpha 保留 HSV; 触发区色块在 alpha < 255 时内缩 2px 画棋盘格底 + 带 alpha 色芯, 文本显示 8 位.
  - **预设分组 / 定位 / 紧凑**: `WithColorPickerPresetGroups` 与扁平 `WithColorPickerPresets` 二选一(后调用者生效, 空组过滤); 组头高 24(chevron 折叠右 / 展开下 + 标题, 悬停 `Muted` 底, 点击整行折叠 / 展开, 默认折叠、`DefaultOpen` 初始展开), 折叠 / 展开重算预设区高度并写回布局项、`panel.resize` + `Relocate` 重新贴回触发区; 定位默认 `Bottom / Start / 6`, 可配 `Side` / `Align` / `SideOffset`, 放不下翻转并夹进工作区; `WithColorPickerHideText` 不画文本与占位符, 默认宽收窄到 64(显式 `WithColorPickerWidth` 仍以它为准, 弹层仍 232 宽), 清除钮仍在右侧 chevron 位替代箭头.
  - **焦点 / 面板键盘**: 触发区挂 `SetFocus` / `KillFocus` 回调 `OnFocus` / `OnBlur`(禁用不触发; 打开弹层焦点移入弹层窗时触发区同样失焦回调, 与既有弹层控件一致); `Focus()` 仅在启用且未禁用时聚焦, `Blur()` 仅在焦点位于触发区时归还宿主窗口; 面板内 SV / 色相条 / 透明度条 / 预设注册 Tab 站点(顺序 SV → 色相 → 透明度 → 预设 → 输入框), 点击 SV / 色相 / 透明度同时聚焦; 键盘统一挂面板窗口级 `popupPanel.OnKeyDown` 按 `XWnd_GetFocusEle` 分派(元素开 `EnableSwitchFocus` 后框架会先把方向键当切换焦点吃掉, 见 DESIGN 第八节 152), SV 方向键 1% 调饱和度 / 亮度, 色相条 ←→ 1° + Home/End, 透明度条 ←→ 1% + Home/End, 预设 ←→ 循环移动 + Home/End + Enter/Space 选中, 不做 Tab 逐色点遍历; 键盘焦点环: SV / 色相 / 透明度内缩 2px `Ring`, 预设当前圆点外 1px `Ring` 圆环(与选中环隔 1px 缝), 仅 `FocusedByKeyboard` 时画.
  - **demo / 台账 / 分发**: demo 表单5 新增「颜色选择器 · 扩展」卡(透明度 + RGB 格式切换 + 清除钮、分组预设 + `SideTop / AlignEnd / SideOffset 8`、紧凑触发区 + `Focus()` / `Blur()` 按钮与焦点状态 Label); [ANTD-AUDIT.md](ANTD-AUDIT.md) 组件清单第 11 项 → 已落地, 第十二节 CP6 / CP7 / CP9 / CP10 / CP12 / CP15 / CP16 → 已落地, 12.1 / 12.3–12.9 同步(含值格式拍板结论); `color-picker` 闭包不变(无新增下发文件).
  - **验收**: 新增 `TestColorPickerHexNormalize` / `TestColorPickerAlpha` / `TestColorPickerFormat` / `TestColorPickerPresetGroups` / `TestColorPickerPopupGeometry`; `go test ./...` / `go vet ./...` / `go build ./...` 全绿; 临时项目 `add color-picker` 与 `add --all` 后 `go build ./ui` 均通过; demo 150% DPI 实机点验: 透明度 8 位触发区 + 棋盘格条 + 百分比输入(点条 53% → `#8b5cf687`, 输入 25 → `#8b5cf640`)、格式下拉 HEX/RGB/HSB 切换与输入解析(HSB 改 H=120 → `#5bf55bff`)、分组预设展开向上长高并选中、Tab 焦点环与方向键 / 预设 Enter 选中、SV 点击后方向键微调不被抢焦点、紧凑触发区宽 64 弹层 232 + 右侧幽灵 × 清空、Focus()/Blur() 回调与 Esc 还焦点.

- ✅ **ColorPicker 用户报障修复: 色块边框偏心(右边上边有灰框、左侧下侧没有) + 改用三步描边(2026-12-29)**:
  - **现象**: 16×16 色块的灰色边框只在右侧 / 上侧明显, 左侧 / 下侧几乎看不到, 像色块没在灰色框中心。
  - **根因**: 上一次修复用的"外圈边框色 `FillRound`(半径 4) + 内缩 1px 色芯 `FillRound`(半径 3)"在 150% DPI 下, 1 逻辑像素 = 1.5 物理像素, 整数逻辑矩形的内芯四边各自取整(左 9→13.5 取 14、右 23→34.5 取 35), 左右 / 上下各差 1 物理像素, 必然偏心(DESIGN 第八节 241 ②)。
  - **修法**: 色块改为同一个整数逻辑矩形的三步画法: `FillRound` 边框色圆角底(半径 4) → `FillRound` 色芯(半径 6, 比边框更圆, 退进描边内侧不露四角) → `StrokeRound` 1px 边框(半径 4); 边框色仍为 `colorPickerOver(色值, t.Border)`(半透明边框叠在色值上, 等价 CSS 背景 + border-box)。替代此前"外圈 + 内缩 1px 色芯"两次 `FillRound` 的做法。
  - **验收**: `go test ./...` / `go vet ./...` / `go build ./...` 全绿; demo 150% DPI 实机 + `PrintWindow` 无损取色(亮 / 暗主题): 左右边框各 1 物理像素(944 / 967)、上下各 1 物理像素(480 / 503), 色芯 22×22 居中, 四角只剩灰 / 白与蓝 / 灰抗锯齿、无填充色外漏; 暗色边框 = 色值叠 10% 白, 四边一致; DESIGN 第八节 241 与索引、ANTD-AUDIT 第十二节同步。

- ✅ **ColorPicker 用户报障修复: 清除钮改到右侧 chevron 位 + 色块四角描边杂边(2026-12-29)**:
  - **现象**: ① 触发区清除钮画在左侧色块位置上, 悬停时色块直接变成 ×(与 Combobox / DatePicker 的右侧清除钮不一致); ② 16×16 色块四角发脏, 黑色色块四角可见一圈杂边(像异常绘制)。
  - **根因**: ① 清除钮按 antd "× 替换色块"的思路放在左侧; 库内统一口径是右侧幽灵图标钮替代后缀图标(Combobox / DatePicker / TimePicker)。② 色块用 `FillRound`(radius 4) + `StrokeRound`(radius 4, 线宽 1) 画边框: 描边沿路径居中会外扩 0.5px, 小圆角圆弧上填充与描边的抗锯齿覆盖率不一致, 填充色从描边外侧漏出(DESIGN 第八节 241)。
  - **修法**: ① `colorPickerClearRect` 改为靠右贴边距 6(32 高 24×24 / sm 28 高 20×20, 与 chevron 同中心), 显示清除钮时隐藏箭头, `showClear` 补 `st.Pressed`(按下态不掉); 色块不再被替换, 文本位置不变。② 色块边框改成两次 `FillRound`: 外圈铺"色值上叠边框色"的合成色(`colorPickerOver`, 半透明边框叠在色值上, 等价 CSS 背景 + border-box)半径 4, 内缩 1px 铺色芯半径 3(该做法在 150% DPI 下边框偏心, 已由上方条目改为三步描边)。
  - **验收**: `TestColorPickerClearGeometry` 更新为右侧矩形 `{202,4,226,28}` / `{206,4,226,24}`; `go test ./...` / `go vet ./...` / `go build ./...` 全绿; demo 150% DPI 实机 + `PrintWindow` 无损取色: 悬停有值触发区右侧箭头变 ×、悬停 × 出现 `Muted` 幽灵底、点 × 清空不展开弹层; 蓝块四角像素只剩灰 / 白与蓝 / 灰抗锯齿, 无蓝灰杂点外溢; sm 20×20 × 位置正常。

- ✅ **antd ColorPicker 台账批次 B 落地: 完成事件 / 清除钮 / 开合回调 / 尺寸与禁用 API / Field 集成 + demo 表单5 对照示例(2026-12-29)**:
  - **新增 API**: `WithColorPickerOnChangeComplete(fn func(hex))` / `OnChangeComplete(fn)`: 拖动松手 / 预设点击 / Hex 有效变化各回调一次(拖动中只走 `OnChange`; 本次拖动改过色才发完成事件, 同色拖动与程序化 `SetValue` 不回调); `WithColorPickerClear(on ...bool)`(默认关, 不传默认开) + `OnClear(func())`; `WithColorPickerOnOpenChange(fn func(open bool))` / `OnOpenChange(fn)` + `WithColorPickerDefaultOpen()`; `WithColorPickerSize(SelectSize)`(default 32 / sm 28, 不做 large); `WithColorPickerDisabled()` / `SetDisabled(bool)` / `Disabled()`; `FieldValue()` / `SetFieldState(invalid, disabled)` / `FieldDisabled()`(只级联禁用, invalid 不画校验红态, 同 Slider 口径).
  - **清除钮**: 开启且有值且悬停 / 键盘聚焦 / 弹层打开时, 触发区右侧 chevron 位显示幽灵 × 替代箭头(24×24, sm 20×20, 悬停 `Muted` 底); `BnClick` 里用 `LButtonDown` 标记区分鼠标与键盘 Enter / Space, 再用光标物理坐标换算元素逻辑坐标(同 Tabs 口径)命中清除钮矩形; 点 × 清空但不展开弹层、焦点留触发区, 依次 `OnChange("")` 与 `OnClear`; 程序化 `SetValue("")` 不回调.
  - **开合回调**: `Open()` 成功显示后发 `OnOpenChange(true)`; Esc / 失焦 / 宿主滚轮 / 主动 `Close` 统一由弹层 `OnHide` 发 `OnOpenChange(false)` 并重绘触发区(清 `dragSV` / `dragHue` / `dragChanged` / `hoverClear`); `WithColorPickerDefaultOpen()` 在 `app.AfterFunc(0, ...)` 里首帧展开一次(先查 `XC_IsHXCGUI`).
  - **尺寸 / 禁用 / Field**: sm 档高 28、圆角 `min(--radius-md, 10)`、清除钮 20×20, 色块 / 字号 / 内边距不变, 弹层几何不随尺寸变; `SetDisabled(true)` 一并 `Enable(false)` / 关焦点 / 关正开着的弹层, `Disabled()` 同时认内部禁用位与外部 `Enable(false)`; `Field.Attach` 后必填校验读 `FieldValue()`, 字段禁用经 `SetFieldState` 级联.
  - **demo / 台账 / 分发**: demo 表单5 颜色选择器卡补清除钮、完成回调状态 Label、sm 尺寸示例、`WithColorPickerDisabled` + 「切换禁用」按钮(`SetDisabled`)、Field 必填校验示例 + 「校验必填」按钮; [ANTD-AUDIT.md](ANTD-AUDIT.md) 第十二节 CP2 / CP3 / CP11 / CP13 / CP14 → 已落地, 组件清单第 11 项备注与 12.1 / 12.4–12.9 同步(批次 C 仍待评估); [registry.json](../registry.json) 的 `color-picker` 闭包补 `select_model.go`(取 `SelectSize`).
  - **验收**: 新增 `TestColorPickerChangeComplete` / `TestColorPickerClear` / `TestColorPickerClearGeometry` / `TestColorPickerDisabledAndField` / `TestColorPickerOptions`; `go test ./...` / `go vet ./...` / `go build ./...` 全绿; 临时项目 `add color-picker` 与 `add --all` 后 `go build ./ui` 均通过; demo 构建后 150% DPI 实机点验: 悬停有值触发区右侧箭头变 ×、点 × 清空到占位符且不展开弹层、状态变「(未选)」、点预设后「完成回调」更新、弹层打开时触发区也显示 ×、sm 触发区矮一档、初始禁用 50% 预混不可开层、点「切换禁用」恢复后可开层、Field 必填空值校验报「请选择颜色」未通过、选色后校验通过并显示「校验: 通过(#ef4444)」、靠窗口底部的 Field 取色器弹层自动翻到触发区上方.

- ✅ **antd Tabs 台账批次 C 落地: 可关闭 / 可新增页签 + 动态条目 + demo 导航2 对照示例(2026-12-29)**:
  - **新增 API**: `WithTabsClosable(on ...bool)` / `WithTabsAddable(on ...bool)` 组级开关; `TabsItem.Closable *bool`(nil 跟随组级, true / false 单标签覆盖); `Tabs.OnTabClose(func(index) bool)` 可否决; `Tabs.OnTabAdd(func())`(+ 钮触发); `AddTab(item TabsItem, value ...string) int32` / `RemoveTab(index)` / `SetItems(items)` 动态条目; `TabsItem` 文字加 `nowrap` + 省略号(shadcn `whitespace-nowrap`).
  - **关闭交互**: 标签内右侧 20×20 命中区画 14px 固定 lucide `x`(颜色随标签文字, 悬停 `bg-accent` 圆角底; 禁用项不响应), 命中判定用光标物理坐标到元素逻辑坐标换算(同 `Sidebar.cursorInAction`, 见 DESIGN 157/158); 点 × 只关该项不切换、不触发 `OnTabClick`; 关闭当前项回退右邻(末尾回退左邻), 关空 `Active()=-1` 且值回调空串、列表保留 + 钮; 关前面的项选中下标前移并通知新下标 / 同值, 关后面的项不通知; 程序化 `RemoveTab` 不经过 `OnTabClose`.
  - **新增交互**: 列表末尾 24×24 幽灵 `+` 钮(16px lucide `plus`, 悬停 `bg-accent`), 独立原生 Button 作 Tab 站点(Tab 可聚焦, Enter 原生触发, Space 用 KeyDown 补齐, 焦点环带 + 内描边); `OnTabAdd` 回调里调 `AddTab` 追加并按需 `SetActive`; 外部触发器直接调 `AddTab` 即可.
  - **动态重排**: 按钮槽位与下标绑定复用(删条目隐藏尾部冗槽, 不在点击回调里销毁自身); 增删后重算等宽 / 纵向高度 / 换行行数(换行下 `+` 优先末行空位, 放不下另起一行)并同步布局项高度 + 通知祖先重排; `values` 同步增删, `panels` 绑定随下标前移、被移除项面板隐藏解绑; 指示条过渡在重建时作废旧序号、按当前选中标签重新落位.
  - **demo / 台账**: demo 导航2「标签页」卡新增「可关闭 / 可新增」对照示例(概览固定不可关, 详情 / 日志带 ×, 末尾 +, 状态 Label); [ANTD-AUDIT.md](ANTD-AUDIT.md) 组件清单第 10 项 → 已落地, 第十一节 TAB13 / TAB14 与 11.1 / 11.3–11.9 同步(批次 A / B / C 全部落地).
  - **验收**: 新增 `TestTabsLayoutAddable` / `TestTabsCloseGeometryAndOverride` / `TestTabsDynamicItems` / `TestTabsCloseCallback` / `TestTabsPanelShift`; `go test ./...` / `go vet ./...` / `go build ./...` 全绿; 临时项目 `add tabs` + `go build ./ui` 通过; demo 150% DPI 亮 / 暗主题实机点验: 点非当前项 × 只关不切换、点当前项 × 回退左邻更新状态、宽度随数量重算、+ 鼠标点击与 Tab 聚焦后 Enter / Space 均新增并选中、× 悬停底色与 + 焦点环带正常.

- ✅ **antd Tabs 台账批次 B 落地: `OnTabClick` 点击回调 + demo 导航2 对照示例(2026-12-29)**:
  - **新增 API**: `Tabs.OnTabClick(func(index int32)) *Tabs`(nil 安全, 传 nil 清空); 每次点击可用标签都回调(含重复点击当前选中项), 与只在选中值变化时触发的 `OnChange` / `OnValueChange` 区分; 禁用项 / 越界不触发, 程序化 `SetActive` / `SetActiveValue` 不触发.
  - **顺序**: 点击路径先 `handleTabClick`(判定 + 回调 `OnTabClick`) 再聚焦与 `setActive`; 点击同时导致切换时 `OnTabClick` 先于 `OnChange` / `OnValueChange`, 切换被 `OnValueChangeVeto` 否决时点击回调仍已发生.
  - **demo**: 导航2「标签页」卡新增「点击回调(OnTabClick)」对照示例(三标签 + 状态 Label): 点当前项只更新「点击: N」、不触发 `OnChange`, 切到别的标签更新「切换: N」.
  - **台账 / 文档**: [ANTD-AUDIT.md](ANTD-AUDIT.md) 第十一节 TAB15 → 已落地, 组件清单第 10 项备注与 11.1 / 11.5–11.9 同步(批次 C 可关闭 / 可新增页签仍待评估).
  - **验收**: 新增 `TestTabsOnTabClick`(返回自身 / 清空回调 / nil 安全 / 含当前项重复点击每次回调 / 禁用与越界不回调); `go test ./...` / `go vet ./...` / `go build ./...` 全绿; demo 实机点验: 点当前项只显示「点击」, 切换标签显示「切换」.

- ✅ **DataTable 新增行双击回调与视图行下标 + Label / Group 句柄预检(2026-12-29)**:
  - **datatable.go**: 新增 `OnRowDoubleClick(fn func(row int))`(回调给原始数据行下标, 不受翻页/排序影响)与 `ViewRows() []int`(当前筛选/排序后的原始行下标副本); 原来分开的「勾选框双击切换」与「双击进入单元格编辑」两个 `LButtonDBClick` 处理器合并为一个: 勾选框列双击只切换勾选, 可编辑列双击优先进编辑, 其余命中行触发 `OnRowDoubleClick`.
  - **label.go / group.go**: `Label.SetText` 与 `repaintTextBounds` / `repaintUnionWith` 增加 `XC_IsHXCGUI(hEle, XC_ELE)` 句柄有效性预检(失效直接跳过, 不再调 `XEle_GetWndClientRect`); 不改视觉 / 接口.
  - **验收**: 新增 `TestDataTableViewRowsAndDoubleClick`; `go test ./...` / `go vet ./...` / `go build ./...` 全绿.

- ✅ **antd Menu 台账批次 C 落地: 横向溢出折叠(省略号) + MaxWidth 上限(2026-12-29)**:
  - **menubar**: 新增 `WithMenubarMaxWidth(px)` / `SetMaxWidth(px)` / `MaxWidth()`; 超宽时末尾放不下的顶级菜单隐藏并出现末尾省略号触发钮(固定 lucide `Ellipsis`, sm ghost 28×28); 省略号面板把每个被收起菜单作子菜单条目并递归镜像源视图(共享 `menuItem`, 勾选 / 单选 / 回调状态同步, 子菜单最小宽 128 / 重叠 4px); 省略号槽参与 `←→` / 焦点 / 禁用与 `OnOpenChange`.
  - **navigation-menu**: `NewNavigationMenu` 加可选 opts + `WithNavigationMenuMaxWidth(px)` / `SetMaxWidth(px)` / `MaxWidth()`; 超宽时末尾顶级项隐藏(布局跳过 + 焦点跳过), 省略号触发钮 36×36 `Ellipsis` 16; 溢出面板列被收起项(当前页 `bg-muted/50` / 悬停 `muted` / 禁用 50%), 链接点击回调并收起, 菜单项在省略号下方打开共享视口(`panelAnchorHandle`), 上下键 / Home / End / Enter / Esc / ←→ 行导航; 非激活弹层行悬停走 `watchTick` 光标轮询.
  - **demo**: 导航5 新增「横向溢出折叠(省略号)」卡(限宽 240): 菜单栏 文件 / 编辑 / 视图 + 省略号 → 帮助(文档 / 关于 → 检查更新) / 窗口 / 工具; 导航菜单 首页 / 开始使用 / 文档 + 省略号 → 组件(共享视口) / 定价; 状态 Label 记录最近操作.
  - **台账 / 文档**: [ANTD-AUDIT.md](ANTD-AUDIT.md) 第十节 MN17 → 已落地, 组件清单第 9 项 → 已落地, 10.1 / 10.4–10.9 与 CHANGELOG 同步; 10.3 补「自定义省略号图标 / 自动量父宽不做」.
  - **验收**: 单测 `TestMenubarOverflowStep` / `TestMirrorMenubarViewSharesItems` / `TestNavOverflowMoveHover` / `TestNavItemsSame`; `go test ./...` / `go vet ./...` / `go build ./...` 全绿; 临时项目逐组件 `add menubar` / `add navigation-menu` / `add --all` + `go build ./ui` 全过; demo 构建后 150% DPI 实机点验上述溢出菜单路径全部命中状态文本.

- ✅ **antd Menu 台账批次 B 落地: navigation-menu 顶级项当前页状态 + demo 导航5 对照示例(2026-12-29)**:
  - **新增 API**: `NavigationMenuItem.SetActive(bool) *NavigationMenuItem` / `Active() bool`; `navItem` 新增 `active`, 与 `open` 共用 `bg-muted/50`(悬停回 `bg-muted`), `SetActive` 只对元件 `Redraw(false)`、不改弹层开合.
  - **语义**: 顶部导航当前页(对应 antd `selectedKeys` 与子菜单含选中项时标题高亮): 顶级普通链接直接标自己; 菜单触发区由调用方在子项激活时置 active(不自动向上聚合); 内容链接沿用已有 `SetActive`.
  - **demo**: 导航5「导航菜单」卡改为横向顶部导航对照示例: 初始「开始使用」高亮, 点内容链接后状态与所属顶级项同步高亮(「组件 / 按钮」→「组件」高亮), 点「文档」顶级链接后「文档」高亮、其它退出; 卡片描述同步.
  - **台账 / 文档**: [ANTD-AUDIT.md](ANTD-AUDIT.md) 第十节 MN7 → 已落地, 组件清单备注与 10.1 / 10.4–10.9 同步结论(批次 C 水平溢出仍待评估).
  - **验收**: 新增 `TestNavigationMenuItemActive`(nil 安全 / 返回自身 / 置位 / 重复置位 / 取消); `go test ./...` / `go vet ./...` / `go build ./...` 全绿; demo 以 `-ldflags="-s -w -H windowsgui" -trimpath` 构建, 150% DPI 实机点验: 初始「开始使用」带当前页浅底, 点「组件」→「按钮」后状态「组件 / 按钮」且「组件」接管底色、「开始使用」退出, 点「文档」后「文档」带底色、「组件」退出.

- ✅ **demo 菜单示例归位 + 禁用子菜单不可展开 + 可选菜单文案不再截断(2026-12-28)**:
  - **文件归属**: `iconpage.go` 只留图标页(`buildIconPage` / tile / 筛选分页); `buildDemoTree` 移到 `datapage.go`; 菜单状态与 `showDemoMenu` / `contextTrigger` / `showDemoContextMenu` 移到 `nav1page.go`(原本分错文件, 图标页未用到).
  - **禁用子菜单**: `components/menu.go` 新增 `underDisabledSub`, `build` / `applyItemWidths` 跳过禁用 `Sub`(含 `SetDisabled(true)` 整菜单)的后代(嵌套子菜单与分隔栏一并跳过) —— 原生菜单只拦点击、不拦悬停展开, 之前给触发项加 `Menu_Item_Flag_Disable` 仍能展开子项; 触发项本身仍保留禁用态与箭头. 记入 DESIGN 第八节 240; 单测 `TestMenuUnderDisabledSub`.
  - **文案截断**: 导航1「可选菜单」宽 176 放不下 `高级选项(禁用子菜单)` + 右侧 24px 箭头位, 文字被硬裁剪成缺右括号; 改为 `Width(224)` 后完整显示(超宽文本硬裁剪是 shadcn 口径, 组件行为不变).
  - **验收**: `gofmt` 无差异, `go test ./...` / `go vet ./...` / `go build ./...` 全绿; 实机 150% DPI 截图: 菜单完整显示「高级选项(禁用子菜单) ›」, 悬停 1.1s 无子菜单弹出.

- ✅ **antd Dropdown 台账落地: 探针确认原生菜单不可保持打开 + demo 菜单对照示例(2026-12-28)**:
  - **探针结论(批次 B)**: 原生菜单选择事件 `XWM_MENU_SELECT`(0x700d) 在 `XWM_MENU_EXIT` 与 `XMenu_Popup` 返回之后才异步派发到宿主窗口; 在 `Menu_Select` 回调里设 `*pbHandled = true` / 返回 1 / -1 都发生在菜单已关闭之后, 无法阻止关闭; xcgui 也无 keep-open API → 台账 DD12 受控保持打开 / `selectable && multiple` 点击不关层 / `onOpenChange` 的 `source` 定为不做(常驻命令面板用 `popover`), 另发现弹出后立刻销毁宿主窗口会丢掉选择回调; 记入 DESIGN 第八节 239.
  - **demo 导航1(批次 C)**: 新增「下拉菜单 · 对照示例」卡 —— 12 向定位按钮(Side × Align)、分裂按钮(ButtonGroup + 主按钮 + 图标触发钮 + primary loading 态)、可选菜单(Check 多选 / Radio 单选组 / 禁用子菜单)、状态 Label 显示最近菜单操作; `showDemoMenu` 补禁用子菜单条目.
  - **台账 / 文档**: [ANTD-AUDIT.md](ANTD-AUDIT.md) 第九节 DD12 → 不做、组件状态 → 已落地、9.7 / 9.8 / 9.9 同步探针结论与示例; [DESIGN.md](DESIGN.md) 第八节索引 + [DESIGN-PITFALLS.md](DESIGN-PITFALLS.md) 第 239 条; `menu.go` 的 `popup` 补一条注释说明条目回调在关闭通知之后异步到达.
  - **验收**: `go test ./...` / `go vet ./...` / `go build ./...` 全绿; demo `-ldflags="-s -w -H windowsgui" -trimpath` 构建并实机(150% DPI)截图核对: 新卡 12 向按钮两行不溢出、分裂按钮 normal + loading 并排、可选菜单按钮可用; 点 `bottomLeft` 在下左弹出, 点「菜单项 A」后状态 Label 更新为「最近菜单操作: 定位 bottomLeft / A」.

- ✅ **Pagination / DataTable 补齐 antd 台账批次 B: 尺寸档 / 对齐 / 紧凑槽位 / 改每页行数保留位置(2026-12-27)**:
  - **新增 API**: `Pagination`: `WithPaginationSize(SelectSize)`(只取 default 32 / sm 28, sm 文字 13 / 图标间距 4 / 上一页下一页内边距 5、8 / 圆角 `min(--radius-md, 12)` / 隐藏文字仍是方形)、`WithPaginationAlign(PaginationAlignCenter/Start/End)`、`WithPaginationCompact()`(页数 > 5 时折叠 7 槽 → 恒定 5 槽: 靠前 `[1][2][3][…][n]` / 靠后 `[1][…][n-2][n-1][n]` / 中段 `[1][…][p][…][n]`); `DataTable` 页脚: `WithDataTableKeepPageOnResize(on ...bool)`(默认关; 改每页行数按旧页首行 `(page*oldSize)/newSize` 换算新页码并夹取).
  - **实现**: Pagination 几何常量收成按尺寸档取值的 `pagSpec`(链接高 / 内距 / 图标 / 间距 / 按下预留 / 圆角 / 字体), `build` / `onPaint` / `refresh`(量宽字体) / `refreshHidden` 统一按规格计算; 内容起点抽成 `pagContentX`(对齐 + 窄容器夹左缘); 折叠序列抽成 `pagLinks`(7 槽) / `pagCompactLinks`(5 槽) 纯函数; `DataTable.SetPageSize` 开启保位时先 `dataKeepPage` 换算再 `apply(false)`(仍夹取有效页, 排序 / 筛选照旧回首页).
  - **验收**: 新增 `TestPaginationCompactLinks` / `TestPaginationSizeAndAlign` / `TestDataKeepPage` / `TestDataTableKeepPageOption`; demo 导航2 页补「尺寸档 sm 28」「紧凑槽位」「对齐: 靠左 / 靠右」「数据表: 改每页行数保留位置」示例; `go test ./...` / `go vet ./...` / `go build ./...` 全绿, `registry.json` 的 `pagination` 闭包补 `select_model.go`(SelectSize), 临时项目 `add pagination` / `add data-table` / `add --all` 后 `go build ./ui` 均通过; demo 实机验证(150% DPI): 当前页方形默认 48 物理像素 / sm 42 物理像素(= 32 / 28 逻辑像素), 紧凑槽位显示 `1 … 10 … 20`, 左右对齐不裁切, 改每页 5→10 行后从第 3 / 9 页停在第 2 / 5 页且首行保持 K-11, 暗色主题正常.

- ✅ **Pagination 快速连点下一页丢点击(点 5 下只翻到第 4 页)(2026-12-25)**:
  - **现象**: 连续快速点「下一页」5 下, 页码只前进 3 页(到第 4 页); 同样的速度 antd 能翻到第 6 页。挨得越近丢得越多。
  - **根因**: 连点同一位置时, 第 2 / 4… 次按下的窗口消息是 `WM_LBUTTONDBLCLK`, xcgui 不会派发 `LButtonDown`(同 `input.go` 吞双击的说明); Pagination 的 `pressed` 只在 `LButtonDown` 里记录, 双击那次按下没写 `pressed`, 随后的 `LButtonUp` 因 `pressed == -1` 不激活 —— 每两次快速点击丢一次(见 DESIGN 第八节 53)。
  - **修法**: `NewPagination` 把按下逻辑抽成共用回调, 同时注册 `AddEvent_LButtonDown` 与 `AddEvent_LButtonDBClick`; 双击按下同样记录 `pressed` / 悬停 / 按下位移, 抬起照常命中激活。
  - **验收**: `go build ./...` / `go vet ./...` / `go test ./...` 全绿; 实机连点验收仍待做。

- ✅ **分页翻页改元件级立即重绘(不整窗重绘) + demo 键盘说明移到分页卡片标题下方(2026-12-25)**:
  - **改动**: `Pagination.redrawNow` 从整窗立即重绘改为只对分页元件 `Redraw(true)` —— 点击 / 键盘激活在 `OnChange` 回调之后立即重绘分页自身; 探针实测调用方在回调里 `SetText + Redraw(false)` 的 Label 仍在下一帧(~7ms)落地, 不需要整窗重绘; 同时撤掉上一笔给 `DataTable` 页脚按钮 / 跳转加的整窗重绘(`setPageNow`), 恢复普通 `SetPage`; demo 导航2「Tab 进入后…」说明移到分页卡片标题与描述下方(第一个分页示例之前), 不再放在数据表下方。
  - **验收**: 探针分别测了延迟重绘与元件立即重绘在 50ms 连续翻页下的绘制时序(元件立即重绘 0ms 响应、Label 约 7ms 后补绘); `go test ./...` / `go vet ./...` / `go build ./...` 全绿; DESIGN-PITFALLS 53 与 ANTD-AUDIT 第八节口径同步。

- ✅ **分页跳转失焦不跳 + 连续点下一页发顿 + demo 键盘说明位置(2026-12-25)**:
  - **现象**: ① `DataTable` 页脚「跳至 [ ] 页」输入页码后直接点别处(失焦)不跳转, 只有按回车才跳; ② 独立 `Pagination` 连续点「下一页」响应发顿、像有延迟; ③ demo 导航2 的分页键盘说明放在数据表下方, 容易被误认为只对表格有效。
  - **根因**: ① 快速跳转只挂了 `KeyDown` 回车, 没有失焦提交; ② `Pagination` 翻页在 `setPage` / `LButtonUp` / 键盘激活里只调 `Redraw(false)`, 延迟重绘会被合并到约 65ms/帧(见 DESIGN 第八节 53), 连点一页慢一帧; 而直接对元件 `Redraw(true)` 又会吞掉调用方在 `OnChange` 里更新 Label 的待重绘区域; `DataTable` 页脚按钮同理只走延迟重绘。
  - **修法**: ① `jumpInput` 补 `KillFocus` 调 `applyQuickJump`, 回车与失焦共用同一提交路径(非法 / 空串 / 原页回填当前页; 失焦回调里先校验句柄有效); ② `Pagination` 在鼠标点击 / 键盘激活的 `OnChange` **之后**统一做一次整窗立即重绘(`redrawNow` → `XWnd_Redraw(hw, true)`), 分页新状态与调用方文字同帧落屏; 键盘焦点移动 / 焦点环改元件立即重绘; `DataTable` 页脚四向翻页与快速跳转改用 `setPageNow`(翻页后整窗立即重绘); ③ demo 把该说明移到独立分页示例之后、数据表示例之前。
  - **验收**: `go test ./components -run "TestPagination|TestDataQuickJump|TestDataTablePageRange"` / `go build ./...` / `go vet ./...` 全绿; 实机 demo 点击验收仍待做(失焦跳页、连点下一页观感、说明位置)。

- ✅ **Pagination / DataTable 补齐 antd 台账批次 A: 整体禁用 / 单页隐藏 / 快速跳转 / 总数区间(2026-12-25)**:
  - **新增 API**: `Pagination`: `WithPaginationDisabled()` / `SetDisabled(bool)` / `Disabled()`、`WithPaginationHideOnSinglePage()` / `SetHideOnSinglePage(bool)`; `DataTable` 页脚: `WithDataTableQuickJumper(on ...bool)`(默认关; 页脚「跳至 [ ] 页」输入框, 聚焦全选、回车跳转、越界夹取到 `[1, PageCount]`、非数字 / 空串回填当前页、原页不重复触发回调)、`WithDataTableTotalFormatter(fn func(total, from, to int) string)`(自定义总数 / 区间文本: 回调拿当前数据集总数(本地筛选后 / 远程 `remoteTotal` / 虚拟单页全量)与当前页起止序号 1 起, 空数据 0/0, 返回空串清空; 勾选统计仍优先).
  - **实现**: 整体禁用按 `disabled:opacity-50` 口径把前景 / 边框 / 省略号颜色与宿主底色 `Card` 对半预混, 无悬停 / 按压位移 / 焦点环, `Enable` + `EnableFocus` + `EnableSwitchFocus` 关闭并置 not-allowed 指针, 程序化 `SetTotal` / `SetPageSize` / `SetPage` 仍生效; 单页隐藏(页数 ≤ 1)不绘制条目且无命中 / 键盘 / Tab, 记住元素高与布局项高度声明后把两者收为 0 并逐级重排祖先(不用 `Show(false)`, 规避布局项声明被重置, 见 DESIGN 第八节 197), 恢复时原样写回; `DataTable.pageRange` 统一算本地 / 远程 / 虚拟页的起止序号, 快速跳转解析抽纯函数 `dataQuickJumpPage`; 「跳至」复用 `Input` 的前缀 / 后缀弱化文字, 不增 Tab 站点.
  - **验收**: 新增 `TestPaginationDisabledAndHidden` / `TestPaginationShouldHide` / `TestDataQuickJumpPage` / `TestDataTablePageRange` / `TestDataTableQuickJumpAndFormatterOptions`; demo 导航2 页补「整体禁用」「单页隐藏(条数 5↔50)」「数据表页脚：跳至 + 总数区间」示例; `go test ./...` / `go vet ./...` / `go build ./...` 全绿; `registry.json` 的 `pagination` 闭包补 `cursor.go`(controlCursor), 临时项目 `add pagination` / `add data-table` / `add --all` 后 `go build ./ui` 均通过; 实机 demo 点击验收仍待做.

- ✅ **TimePicker 可输入形态 12 小时制一位小时不生效(2026-12-20)**:
  - **现象**: `PM 03:04` 布局的可输入时间框把小时 `03` 改成 `1` 得到「下午 1:04」时不解析、失焦后恢复原值; 24 小时制 `15:04` 布局的实例把小时改成 `1` 得到 `1:30` 却能生效。
  - **根因**: Go `time.Parse` 的 24 小时 token `15` 接受 1-2 位数字, 而 12 小时零填充 token `03` 要求恰好两位; `parseTimeText` 只按原布局尝试一次。
  - **修法**: 严格解析失败后把布局里的 `03` 放宽成 `3` 再试一次(只放宽小时, 分钟 / 秒仍要求两位, 避免输入到一半被 `liveParse` 提前回写); 单个数字 `1` 仍不解析 —— 不完整时间不回写是刻意设计, 与 DatePicker 可输入形态一致。
  - **验收**: `TestTPParseTimeText` 新增 `lone digit incomplete` / `12h single digit hour` / `12h single digit hour lower`; `go test ./components -run TestTP` / `go vet ./components` 通过。

- ✅ **TimePicker 补齐 antd 台账批次 C: 可输入形态 + 范围时间(2026-12-20)**:
  - **新增 API**: 可输入形态 `WithTimePickerEditable()`(原生 Edit + 右侧时钟图标钮; 按 `WithTimePickerFormat` 多布局解析, 构成合法时间即回写并回调 `OnChange`, Enter / 失焦收尾, 解析失败恢复当前值, 清空文字走 `SetEmpty` + `OnClear`; 范围模式退回普通触发区; 默认宽 200); 范围模式 `WithTimePickerRange()` / `WithTimePickerRangeValue` / `WithTimePickerRangeOrder`(默认 true 自动交换, false 不交换并把改动的端夹到另一端) / `WithTimePickerRangeDisabledTime(end, h, m, s)` / `Range()` / `RangeSeconds()` / `RangeMode()` / `SetRange(...)` / `OnRangeChange(...)` / `OnCalendarChange(..., end)`(默认宽 220); 范围模式 `Hour()` / `Minute()` / `Second()` 返回起点, `SetTime` / `SetHMS` 把起止都设为该值.
  - **交互**: 可输入形态复用 DatePicker 可输入形态骨架(原生 Edit 承载文字 / 光标 / IME, 根元素不抢焦点、Tab 站点是 Edit, `syncEditRect` 跟随 Size 事件; 输入可写 AM/PM 或 上午 / 下午, 全角冒号按半角处理; `liveParse` 构成合法时间即回调且不回写输入框); 范围模式单触发区分段绘制 `起点 - 终点`(空态显示淡色 `开始时间` / `结束时间`), 弹层左右两组列(起点 ｜ 终点, 中间 1px 竖分隔线, 越界自动翻转)点选 / 键盘 / 滚动即时更新对应端; 空态首次改动先以 `WithTimePickerOpenValue` 基准(逐端顺延禁用项)铺满两端再应用; 分端禁用按端独立计算; 整范围清除走 `OnClear` + `OnRangeChange(零值)`; 页脚「此刻」起止都设为当前时间且只回调 `OnRangeChange`; 悬停预览显示按 order 归一后的候选区间.
  - **验收**: 新增 `TestTPParseTimeText` / `TestTPNormalizeRange` / `TestTPApplyRangeOption` / `TestTPApplyRangeOptionClamp` / `TestTPApplyRangeEmptyBase` / `TestTPRangeDisabledByEnd` / `TestTPRangeValueText` / `TestTPClearRange` / `TestTPRangePreview`; demo「时间框」页新增「时间框: 可输入形态」「时间框: 范围时间」两张卡片并真实操作验证(键入 10:45 即时回写 / 非法输入失焦恢复 / 上午 09:15 在 12 小时制解析为 Hour=9 / 清空 Enter 走 SetEmpty + OnClear / 范围两组列与分隔线 / 改起点与终点分别回调端别 0 与 1 / 空态占位词 + openValue 09:30:00 铺底 + 点终点分钟 31 得到 09:30:00 - 09:31:00); `go test ./...` / `go vet ./...` / `GOARCH=386 go build ./...` 全绿; `registry.json` 闭包无需变更.

- ✅ **TimePicker 滚动即改变: 首 / 尾项滚不到 + 改取首项 + 可选滚轮逐行(2026-12-20)**:
  - **现象**: `WithTimePickerChangeOnScroll` 按视口中心项写值, 列表滚动上限把最前几项 / 最后几项钳住, 滚到顶时中心停在 03(00-02 选不到)、滚到底时也选不到末尾几项; 且应按视口首项(顶部第一行)取选中项, 不是中心项。需要逐项对准时原生滚轮一格 3 行又偏快, 但默认交互仍要保留原生步进。
  - **根因**: 选中项居中依赖 `pos = 7 + idx*29 - (224-28)/2`, 首项与末项都无法居中(负值 / 超上限被 ListBox 钳到 0 / max); 首项规则下又需要把最后一项滚到首行, 但 ListBox 滚动上限 = 内容高 - 视口高, 列尾没有额外滚动空间, 且直接追加 7 行占位时上限会比 `(n-1)*步进` 多出 18px, 又把末项顶出半截。滚轮每格走 3 行是 xcgui 原生行为: 每格滚动 3 倍滚动单位(Windows 默认 3 行), `SetLineSize(20, 行步进)` 下一格 = 3 行。
  - **修法**: 选中项与 `changeOnScroll` 统一改为"视口首项对齐": `tpCenterIndex` 换成 `tpTopIndex`(`pos/步进` 四舍五入并夹到 0..n-1), `scrollTo` 落点改为 `idx*步进`; `syncColumnItems` 末尾追加 6 个空占位项 + ListBox 底内边距设为 15(默认 4 多 11), 实测滚动上限正好 = `(n-1)*步进`, 首尾项都能停在首行; 占位项在 DrawItem / LButtonUp / 悬停判定按 `len(col.shown)` 截断, 不参与交互。逐行滚动做成可选 `WithTimePickerWheelOneRow()`(默认关: 原生每格 3 行不变); 开启时列 `AddEvent_MouseWheel` 拦下原生滚动, 按增量累计每满 120 走一行(`tpLineStep`), 滚动仍走 `ScrollPosYV` 保持 changeOnScroll / 悬停清理链路一致。
  - **验收**: `TestTPTopIndex` 替换中心索引测试; demo 时间框「滚动即改变」实测默认滚轮一格小时 09→12(原生 3 行), 开启 `WithTimePickerWheelOneRow()` 后一格 09→10→11 逐行(向上 12→11); 小时列滚到顶 00、滚到尾 23 且选中项贴首行不被裁切, 预览 / 悬停 / 键盘定位不回归; `go test ./...` / `go vet ./...` / `go build ./demo` 全绿。

- ✅ **demo 时间框(TimePicker)演示单开一页(2026-12-20)**:
  - **改动**: 原分散在「表单4」的 TimePicker 示例(基础、格式 / 步长 / 12 小时制 / 尺寸 / 禁用、禁用时间 / 清除 / 页脚、预览 / 键盘 / 关闭动作、滚动即改变 / 默认打开值)整理到独立「时间框」页(`demo/timepickerpage.go`, 页签排在表单7之后); 「表单4」保留日期框 / 月历 / 范围与预设, 卡名改为「日期框」。
  - **附带**: `pageTitles` / `pageCount` / `buildPages` 与 `XUI_HOME_PAGE=0..27` 序列同步, HANDOFF 图标页入口同步改为 `XUI_HOME_PAGE=27`。
  - **验收**: `go test ./...` / `go vet ./...` / `go build ./demo` 全绿; demo 切到「时间框」页卡片布局与 TimePicker 交互正常。

- ✅ **TimePicker 悬停高亮在光标横向移出格子后残留 + 预览闪烁回归(2026-12-20)**:
  - **现象**: 鼠标停在时间列某一项上出现悬停高亮, 横向移出格子一些(列内留白 / 列间空隙)后高亮仍挂着; 悬停预览同样不恢复。初版修法上线后, 悬停预览的黑 / 灰闪烁又出现。
  - **根因**: ① 列 MouseMove 只用 `tpItemAtY` 按 Y 算条目、完全不看 X, 指针在列内左右留白仍判为悬停; 同时原生 ListBox 的元素级 MouseLeave 不可靠(同 DESIGN 第八节 21), 光标横向移出 ListBox 进入列间空隙时可能收不到 MouseLeave, 留下旧 `hoverIdx`。② 初版修法用 `HitTestOffset` 在行内探横向(它按整点重算条目, 会把行缝 / 滚动偏移的偶发 -1 带回来), 又让弹层窗口级 MouseMove 按换算坐标与 ListBox 自己的 MouseMove 各算一遍(两边差 1px 时互相清 / 设), 预览因此重新闪烁。
  - **修法**: `updateColumnHover(col, x, y)` 纵向仍用 `tpItemAtY` 把行缝归到最近一项, 横向改认 `DrawItem` 记录的条目矩形 `RcItem`(缓存到列的 `itemL / itemR`, 不再调 `HitTestOffset`); 弹层窗口级 MouseMove 只做收口: 按停留元素 `XWnd_GetStayEle` 判断是否还在任一列(列滚动条子树不算), 不在就清掉全部悬停与预览, 列内刷新仍只归 ListBox 自己的 MouseMove(同一套客户区坐标), 窗口级 MouseLeave 同步收口。
  - **验收**: demo 实测悬停分钟列 `31` 高亮 + 触发区淡色预览 `09:31` 正常, 移到 31 / 32 行缝上预览保持相邻项高亮与预览不回落, 移到条目左侧留白 / 列间空隙后高亮与预览同时消失; `go test ./...` / `go build ./demo` / `go vet ./...` 全绿。

- ✅ **TimePicker 清空后重开仍默认选中被禁用的 0 点 / 能点出 00:xx(2026-12-20)**:
  - **现象**: 禁用 00-07 与 19-23 点时, 点 × 清空后重开弹层, 小时列把禁用项 00 画成深色选中; 选其他列时还把 0 点当基准, 能写出 `00:xx`。
  - **根因**: 空态的 `effectiveHMS()` 直接返回 `openValue`(缺省 00:00:00), 不检查 `disabledTime`; `rebuildDisabled()` 又用这个禁用值算所有列的禁用集合; `DrawItem` 画选中态时也没排除禁用项。
  - **修法**: 新增 `tpNextEnabled` / `tpSnapEnabled`: 空态基准落进禁用集合时, 按"时 → 重问回调 → 分 → 重问回调 → 秒"顺延到最近可选值, 结果存 `openBase`, `effectiveHMS()` 空态返回它(禁用 00-07 点即定位 08:00), `rebuildDisabled()` 用顺延后的基准算禁用集合; `DrawItem` 的 `isSel` 增加 `!disabledOpt`(被禁用的当前值也不画选中态); 全列禁用时保留原值。
  - **验收**: 新增 `TestTPSnapEnabled`(含 `disabledMinutes` 依赖小时、全禁用、秒顺延); demo 禁用时间实例实测: 清空后重开小时高亮 08、禁用行置灰无深色选中, 点分钟得到 `08:04` 而非 `00:xx`; `go test ./...` / `go vet ./...` / `go build ./...` 全绿。

- ✅ **TimePicker 关闭动作: 双击选项 / Enter 关闭 + 可选页脚「关闭」按钮(2026-12-20)**:
  - **现象 / 动机**: 选完时间只能点外面空白或 Esc 关弹层(Enter 只被吞掉不关闭), 操作别扭; 补齐关闭操作 —— 双击选项 / Enter, 以及可选的页脚「关闭」项; 选值在点选时已即时生效, 按钮本质只是关闭弹层, 所以文案与 API 用"关闭"而不是"确定 / 确认", 避免被误解为点了才算选中。
  - **根因 / 设计**: 多列选择要连续改时 / 分, 不能选一列就关; 保持"选值即时生效"不变(`OnChange` 时机不改), 补齐关闭动作 —— 500ms 内再次点到同一列的同一项(双击)或 Enter 关闭弹层、焦点归还触发区; `WithTimePickerCloseButton(on ...bool)` 才在页脚显示「关闭」项(默认关, 与此刻 / 清空同为幽灵项, 选值点选时已生效, 只关层不提交 / 不暂存值), 默认弹层高度与既有页脚不受影响。
  - **修法**: `tpClickRec` 记录上一次点选的列 / 选项值 / 时间(500ms 窗口, 切换项或列不算双击); 列 LButtonUp 应用后命中双击调 `closeByUser()`; `handleKey` 的 Enter 由吞掉改为关闭; `buildFooterItems` 末位按 `showCloseButton` 追加「关闭」, 沿用页脚统一的幽灵项样式(不单独画主色按钮); `Open` / `OnHide` 重置点选记录与页脚悬停。
  - **验收**: 新增 `TestTPClickRec`; demo 表单4 新增 closeButton 示例并实测 —— 点页脚「关闭」关闭且标签 `当前: 09:30 · 关闭`, 双击小时 10 更新为 `10:30` 并关闭, Enter 关闭, 普通实例默认无「关闭」页脚; `go test ./components -run TestTP` / `go build ./...` / `go vet ./...` 全绿。

- ✅ **TimePicker 触发区在窄单元格里截断时间文字(2026-12-20)**:
  - **现象**: demo 数据3 表格"提醒时间"列(列宽 116, 触发区宽 100)里时间显示成 `03:0` 加半个 `0`; 未悬停时右侧却空着一块不可见清除钮的位置。
  - **根因**: `onPaint` 不论清除钮是否显示都恒扣 `8` 右边距 + `28` 清除钮区, 文字区只剩 `100-32-36=32px`, 放不下 `03:00`(14px 雅黑约 35px); 且清除钮显示时实际只需让到按钮左边 4px, 恒扣还多占 6px。
  - **修法**: 新增 `tpTextRight(w, h, clearVisible)`: 清除钮未显示时文字右边界只留 8px; 显示时右边界 = 清除钮左边 - 4px(宽 100 时文字区 38px, `03:00` 完整; 占位符"选择时间" 56px 在 60px 内完整); 删除不再使用的 `tpClearArea`。
  - **验收**: 新增 `TestTPTextRight`; demo 数据3 时间列普通态 / 悬停出现 × 时 `03:00` 均完整, 清空后占位符"选择时间"完整; `go test ./components -run TestTP` / `go build ./...` / `go vet ./...` 全绿。

- ✅ **TimePicker 悬停预览在条目行缝上闪烁 / 高亮与预览不同源(2026-12-20)**:
  - **现象**: 鼠标在时间列条目上上下移动时, 触发区悬停预览文字在灰色候选与黑色当前值之间来回切换, 表现为闪烁; 指针落在两行之间的行缝上时预览已换成相邻项(如 07:30), 列表里却没有任何一项高亮。
  - **根因**: 列表条目高 28、行步进 29, 相邻两项之间有 1px 行缝; 预览用 `ListBox.HitTestOffset` 取条目(行缝返回 -1, 于缝隙处被清掉、移回条目又亮起), 而条目高亮又来自原生 `NState`(行缝上同样不高亮) —— 两者口径不一致, 与月历格子 `indexAt` 的"间隙归到最近一格"是同一问题。
  - **修法**: `components/timepicker.go` 新增 `tpItemAtY(y, scroll, n)`(首项 top=7 含内边距内缩, 行步进 29; 行缝与顶部内缩归到最近一项, 越过末项底边的空白返回 -1), 列 MouseMove 用它同时更新组件自跟踪的 `col.hoverIdx` 与悬停预览; DrawItem 的高亮改用 `idx == col.hoverIdx`(不再看原生 `NState`), 高亮与预览永远同源; 鼠标移出列 / 关闭弹层 / 列项重建 / 列滚动时清空 `hoverIdx`。
  - **验收**: 新增 `TestTPItemAtY`(条目带内每一像素含行缝都不返回 -1、行缝归到相邻项、滚动偏移换算、短列表空白区 -1); demo 表单4 悬停分钟 28 时触发区预览 `09:28` 且该行同步出现 accent 高亮; `go test ./components -run TestTP` / `go build ./...` / `go vet ./components` 全绿。

- ✅ **TimePicker 补齐 antd 台账批次 A/B(2026-12-20)**:
  - **新增 API**: 格式与秒列 `WithTimePickerFormat`(Go 布局决定时 / 分 / 秒 / 上午下午列与显隐, 默认 `15:04` 两列)+ `Second()` / `SetHMS`; 步长 `WithTimePickerHourStep` / `WithTimePickerMinuteStep` / `WithTimePickerSecondStep`; 禁用时间 `WithTimePickerDisabledTime` / `WithTimePickerHideDisabledOptions`; 触发区清除钮 `WithTimePickerClear`(默认开, 点 × 清空不弹层、焦点留触发区、只回调 `OnClear`); 尺寸 `WithTimePickerSize`(default 32 / sm 28); 整控件禁用 `WithTimePickerDisabled` / `SetDisabled` / `Disabled`; 12 小时制 `WithTimePicker12Hours`; 开合与定位 `OnOpenChange` / `WithTimePickerDefaultOpen` / `WithTimePickerSide` / `WithTimePickerAlign`; 焦点 `OnFocus` / `OnBlur` / `Focus` / `Blur`; 悬停预览 `WithTimePickerPreview`; 页脚 `WithTimePickerFooter` / `WithTimePickerShowNow`; 默认打开值 `WithTimePickerOpenValue`; 滚动即改变 `WithTimePickerChangeOnScroll`.
  - **实现**: 列按布局 token 推导并生成 12 小时制 / 步长候选, `disabledTime` 按当前时 / 分 / 秒缓存禁用项(默认置灰不可点、键盘跳过), `hideDisabledOptions` 重建可见列并保留滚动位置; 12 小时制小时列 `12, 01..11` + `上午 / 下午` 列, 内部仍存 0-23, 文本默认 `下午 03:04`; 点击改走元素 `LButtonUp + HitTestOffset`(不依赖原生选中项), 弹层键由窗口 `OnKeyDown` 统一处理(↑↓ 换项、←→ / Tab 切列、Home / End、Enter、最后一列 Tab 或 Esc 关闭并归还触发区), 触发区 `Enter` / `Space` / `↓` 开层 + focus-visible 环; 页脚幽灵按钮按可用宽换行并撑高弹层; 悬停预览只在触发区淡色显示不写值不回调; `changeOnScroll` 取 `GetViewPosV()` 换算中心项, 并记录程序化落点屏蔽打开定位 / `SetTime` / 重建列触发的滚动; 关闭经 `OnHide` 清预览、还原触发区并回调 `OnOpenChange`.
  - **验收**: demo 表单4 新增两张时间框卡片并真实点击 / 键盘 / 滚轮操作验证(3 列秒 + 步长、12 小时制上午 / 下午切换、清除 ×、置灰禁用与 hideDisabledOptions 重建列、页脚「重置 / 此刻 / 清空」换行撑高与弹层高度重算、悬停预览、键盘开层与列间移动、changeOnScroll、defaultOpenValue + side=top、sm / 禁用、暗色主题); 修正实测发现的两处问题 —— 页脚命中改用页脚元素宽度(原先用触发区宽度导致点「此刻」无效), 滚动位置改取 `GetViewPosV()`(原先用 `ScrollView_Scroll_V` 的 pos 参数会算错中心项); 新增 `components/timepicker_test.go`(格式→列、步长、12 小时换算、禁用映射、居中索引、应用选项与回调去重); `go test ./...` / `go vet ./...` / `GOARCH=386 go build ./...` 全绿; `registry.json` 的 `time-picker` 闭包补 `select_model.go` / `calendar.go`、去掉不再需要的 `button` 依赖, 临时项目 `add time-picker` 与 `add --all` 均 `go build ./ui` 通过; ANTD-AUDIT 第七节批次 A/B 标已落地(批次 C 可输入形态 / 范围选择仍待评估)。

- ✅ **Slider 轨道两端对齐刻度线外缘(2026-12-19)**:
  - **现象**: 带刻度短线(marks)的滑动条, 轨道两端落在刻度线中心线上, 2px 宽的刻度短线各有 1px 探出轨道端外(仅刻度吸附的 极慢 / 极快 与垂直刻度的高 / 低 最明显), 轨道看起来比首尾刻度跨度短一截。
  - **根因**: 轨道矩形按值轴 `[min, max]` 取端点, 端点刻度以端点为对称中心画 2px 宽, 外缘天然比轨道端多出半个线宽(1px); 改刻度位置又会破坏它与步进点 / 滑块同心。
  - **修法**: `components/slider.go` 新增 `trackDrawRect`: 有刻度短线的端点(marks 含值域端点, 按几何端点判定, 兼容 inverted)把绘制用轨道沿轴外扩 1px(`sliderTickW/2`), 已选区间够到该端时同步外扩; 值轴口径 `trackRect` 不变, 刻度 / 步进点 / 滑块中心都不移动, 无刻度的端点不扩(见 DESIGN 第八节 238)。
  - **验收**: 150% DPI PrintWindow 抓物理像素: 水平仅刻度吸附轨道首列 = 刻度外缘列(941), 垂直刻度 高 / 低 轨道首尾行与刻度外缘齐平; 水平 marks+dots 滑动条视觉不变(轨道端被圆点盖住); 新增 `TestSliderTrackDrawRectExtendsToTickEdge`(无刻度 / 单端 / 双端 / 垂直 / inverted); `go build ./...` / `go vet ./...` / `go test ./...` 全绿; DESIGN-PITFALLS 238 与 DESIGN.md 第八节索引同步。

- ✅ **垂直刻度顶部刻度短线离轨道有缝(2026-12-19)**:
  - **现象**: 垂直刻度滑动条(表单1 垂直刻度示例)值在 max 时, 顶部"高"刻度短线与轨道圆角之间有一道白缝, 看起来悬空; 底部"低"端因压在已选黑色轨道上不显眼。
  - **根因**: 端点刻度以轨道端点为对称中心后正落在胶囊圆角处, 短线只向轨道内叠 1px(`Right = track.Left+1`), 而圆角处轨道边界向内收 0.68~1.32px, 叠加后够不到弧线(150% DPI 实测短线末列 965、轨道圆角首列 967)。
  - **修法**: `components/slider.go` 的 `sliderTickRect` 横向一直画到轨道中线(垂直 `Right = track.Left+2`; 水平 `Top = track.Top+2`), `paintMarks` 挪到轨道 / 已选区间**之前**画: 落在轨道内的部分被轨道盖住(不切进轨道), 端点刻度顶进圆角与弧线重叠, 不再留缝; 步进点仍在轨道之后画, 盖住短线靠近圆点的一段(见 DESIGN 第八节 238)。
  - **验收**: 150% DPI PrintWindow 抓物理像素: 垂直刻度顶部短线末列与轨道圆角列重叠(无白缝), 底部与水平仅刻度吸附端点同样相接且不再压进轨道; 水平 marks+dots 滑动条刻度仍与圆点同心; `TestSliderTickRectTouchesRail` 更新为断言伸到轨道中线; `go build ./...` / `go vet ./...` / `go test ./...` 全绿; DESIGN-PITFALLS 238 与 DESIGN.md 第八节索引同步。

- ✅ **Slider 刻度短线没居中在步进圆点下 / 步进圆点偏小(2026-12-19)**:
  - **现象**: 带 `marks` + `dots` 的滑动条(表单1 刻度 + 步进点示例)在 0°C / 50°C 处刻度短线压在步进圆点右缘, 看起来没有居中; 步进圆点只有 4px 实心, 落在已选区间上只是一道 4px 白缝, 与 antd 的 8px 描边圆点差距明显。
  - **根因**: 滑块中心与步进点中心都落在整数逻辑坐标 `pos` 上(圆点 `[pos-4, pos+4]` 的中心正好是 `pos`), 而刻度短线按 1px 宽 `[pos, pos+1]` 画, 中心偏右半逻辑像素(`pos+0.5`), 150% DPI 下物理取整后偏 0.5~1 个物理像素(50°C 实测圆点中心 166.0、短线中心 167.0); 1px 线在偶数宽圆点上无法与整数中心同轴对称; 4px 实心点与 4px 轨道等高, 看不出"圆点"。
  - **修法**: `components/slider.go` 的 `sliderTickRect` 改为以 `pos` 为中心画 2px 宽(`[pos-1, pos+1]`, 垂直同理), 沿轴夹进 `[track 起点, 终点]`(端点刻度仍以端点为中心); `paintDots` 按 antd dot 几何重做 —— 8px 描边色实心圆 + 4px 内芯(2px 描边在圆内), 内芯取 `Card`, 激活描边取 `Ring`(primary 的中间色, 与滑块描边同色)、未激活取 `Border`; 绘制顺序改为先 `paintMarks` 后 `paintDots`(圆点盖住短线靠近轨道的一段); 抽稀最小间距 6→12, 短线伸出轨道 4→6(被 8px 圆点盖住 2px 仍露出 4px)(见 DESIGN 第八节 238)。
  - **验收**: 150% DPI 下 PrintWindow 抓物理像素: 圆点外径 12 物理像素(8 逻辑)、内芯 6 物理像素(4 逻辑), 短线 3 物理像素宽; 0% / 50% / 100% 三处短线中心与圆点中心差 0.5 物理像素(像素栅格极限, 旧实现偏 0.5~1); 亮 / 暗主题下激活点 / 未激活点描边与内芯均清晰可辨, 垂直刻度与仅刻度吸附滑动条正常; `TestSliderTickRectTouchesRail` 更新为断言短线以 `pos` 为中心; `go build ./...` / `go vet ./...` / `go test ./...` 全绿; DESIGN-PITFALLS 238 与 DESIGN.md 第八节索引同步。

- ✅ **轨道两端与首尾刻度之间留缝 / 已选区间左端露一截灰轨道(2026-12-19)**:
  - **现象**: 普通滑块的已选区间左端与滑块之间露出一截灰色轨道; 仅刻度吸附滑块右端的轨道看起来"没到" 极快 刻度; 垂直刻度滑块上 / 下两端的刻度短线悬在轨道圆角外, 与轨道之间有一条白缝(150% DPI 缩放下肉眼可见)。
  - **根因**: 三个叠加的绘制口径问题 —— ① 高亮区间端点按滑块中心口径(`axisPosByFrac`)定位, 而 edge 对齐的滑块中心两端内缩半个滑块, 区间起点比轨道端点靠里 6px, 滑块之外露出一截灰轨道; ② 刻度短线用 D2D 的 `FillRectColorF` 画、轨道用 XDraw 的 `FillRound` 画, 两者在 150% DPI 下取整不同, 端点处会差 1~2px; ③ 值在 min / max 的刻度 `valueAxisPos` 正好落在轨道端点上, 按 `[pos, pos+1]` 画的短线整条掉到轨道矩形外, 胶囊形轨道端点又向内收圆角, 圆角与短线之间留下楔形白缝。
  - **修法**: ① 高亮区间改回**轨道**比例定位(`track.Left + round(f*trackLen)`): 无 marks / dots 的 edge 滑块区间起点 = 轨道端点、终点落在滑块中心附近被滑块盖住; 有 marks / dots 时轨道比例与滑块中心同口径, 两种情况区间都从轨道端点起画; ② 刻度短线与轨道统一走 XDraw `FillRound`, 不混用 D2D `FillRectColorF`; ③ 抽出 `sliderTickRect(track, pos, vertical)`: 短线沿轴夹进轨道 `[起点, 终点-1]`(min / max 端刻度不再掉到轨道外), 横向再向轨道内叠 1px(垂直 `Right = track.Left+1`、水平 `Top = track.Bottom-1`)贴住圆角(见 DESIGN 第八节 237)。
  - **验收**: 150% DPI 下 PrintWindow 抓物理像素逐列比对: 普通滑块区间从轨道左端起、左侧无灰轨道; 仅刻度吸附轨道两端贴 极慢 / 极快 刻度; 刻度 + dots 轨道两端贴 0°C / 100°C 刻度; 垂直刻度滑块 高 / 低 两端短线与轨道圆角之间无白缝; 新增 `TestSliderTickRectTouchesRail`; `go build ./...` / `go vet ./...` / `go test ./...` 全绿。

- ✅ **滑块/刻度/步进点对不齐, 值落不到步进点上; 轨道比首尾刻度外伸(2026-12-19)**:
  - **现象**: 刻度 + 步进点滑动条的值设为 10 时, 10 的圆点被滑块盖住, 滑块看起来停在 0 与 20 之间(最近的可见圆点是 20 的); 只把刻度 / 点移到滑块中心后, 轨道两端又比首尾刻度各多出半个滑块(仅刻度吸附滑动条的轨道左 / 右端伸到 极慢 / 极快 刻度外面)。
  - **根因**: shadcn slider 的 `thumbAlignment="edge"` 让滑块中心只在 `[halo+thumb/2, W-halo-thumb/2]` 间移动(两端内缩半个滑块 6px), 而 marks / dots 按轨道端点百分比定位, 与滑块中心最多差 6px(中点重合、越靠两端越偏); 反过来把 marks / dots 移到内缩的滑块中心上时, 轨道仍跨满 `halo..W-halo`, 两端就会多出 6px。
  - **修法**: `components/slider.go` 抽出 `useEdgeAlignment()` —— 无 marks / dots 时保持默认 edge 对齐(shadcn 一致), 有 marks 或 dots 时改为"滑块中心贴轨道两端"(span = 整条轨道), 轨道端点 = 首尾刻度 / 步进点位置、滑块中心正好压在点上; 刻度、标签、步进点、气泡锚点统一走 `sliderAxisPos` / `valueAxisPos`(与 `thumbAxis` 同一 axisSpan), 已选区间(高亮)例外按**轨道**比例定位(按滑块中心口径画会让区间起点比轨道端点靠里半个滑块, 滑块外露一截灰轨道, 见上一条)。
  - **验收**: demo 表单1 刻度 + 步进点滑动条方向键从 0 到 10, 滑块中心压在 10 的步进点上、轨道两端贴 0°C / 100°C 刻度; 仅刻度吸附滑动条值在 快 时轨道左端贴 极慢、右端贴 极快、无外伸; 新增 `TestSliderAxisPosAlignedWithThumbCenter` / `TestSliderMarksUseRailEndAlignment`; `go build ./...` / `go vet ./...` / `go test ./...` 全绿; DESIGN-PITFALLS 236 与 DESIGN.md 第八节索引同步。

- ✅ **Slider 补齐刻度 / 数值气泡 / 逐滑块禁用 / 整段拖拽 / 动态增减节点与焦点(2026-12-19)**:
  - **新增 API**: 刻度 `SliderMark` + `WithSliderMarks` / `SetMarks` / `Marks` / `WithSliderDots` / `WithSliderIncluded` / `WithSliderStartPoint` / `WithSliderSnapMarks`; 数值气泡 `WithSliderTooltipFormatter` / `WithSliderTooltipHide` / `WithSliderTooltipOpen` / `WithSliderTooltipSide`; 键盘与焦点 `WithSliderKeyboard` / `OnFocus` / `OnBlur` / `Focus` / `Blur`; 逐滑块禁用 `WithSliderDisabledThumbs` / `SetThumbDisabled` / `ThumbDisabled`; 范围高级交互 `WithSliderDraggableTrack` / `WithSliderEditable(minCount, maxCount)`.
  - **实现**: marks 标签在水平滑块下方 / 垂直滑块左侧自动留白并避让重叠, 点击标签把最近可用滑块移到该刻度, 仅刻度吸附模式下拖动 / 点击 / 方向键只落 `marks / min / max`; dots 按 step 画点(过密按 6px 抽稀, 激活点用反色 `primary-foreground`); `included=false` 不画已选区间且 marks / dots 不着激活色; `startPoint` 只改单值模式高亮区间与激活范围。数值气泡复用运行时 Tooltip, 加内部手动锚点模式 `withTipManual()`: 每个滑块一个透明 MouseThrough 锚点子元素 + 独立 Tooltip 实例, 悬停 / 拖动 / 键盘焦点显示当前滑块(默认数值文本保留两位小数), 常显模式同时显示全部可用滑块, 拖整段 / 待删除 / 禁用时收起。`WithSliderKeyboard(false)` 保留聚焦但不响应键盘调值 / 删除。逐滑块禁用按索引作为固定边界, 拖动 / 键盘 / 点击跳转都不越过它, 有禁用滑块时 editable 自动关闭, 全部禁用等价整体禁用。整段拖拽按住首尾滑块之间的已选区间平移(按 step 对齐、两端夹进值域、保持跨度), 与 editable 互斥、仅刻度吸附与禁用滑块下不生效。动态增减节点点击轨道空白插入滑块并直接进入拖动(达 maxCount 后回落到移动最近滑块), 垂直拖出超过 130 逻辑像素或 Delete/Backspace 删除(受 minKeep 限制、删除后焦点落到前一个), 松手与删除各走 `OnValuesChange` / `OnValuesCommit`。另加宿主窗口级 MouseMove 作为悬停兜底(ScrollArea 里的元素收不到元素级 MouseMove), 拖出元素后仍以元素级回调为准并在 `LButtonUp` 用释放点再判一次删除阈值(见 DESIGN-PITFALLS 234 / 235)。
  - **附带**: demo 表单1 滑动条卡片新增刻度 + 步进点、仅刻度吸附、startPoint / included、逐滑块禁用、范围整体拖拽、动态增减节点、垂直刻度示例; `registry.json` 的 `slider` 闭包补 `tooltip` 依赖; DESIGN-PITFALLS 234 / 235 与 DESIGN.md 第八节索引同步; ANTD-AUDIT Slider 批次 A–D 全部落地。
  - **验收**: `go build ./...` / `go vet ./...` / `go test ./...` / `GOARCH=386 go build ./...` 全绿(新增 marks 归一 / 刻度吸附 / 单值起点区间 / 禁用边界 / 可编辑插入 / 整段拖拽门槛与位移夹取 / 气泡目标判定单测); demo 表单1 亮 / 暗主题实机验证 —— 刻度标签点击跳值、方向键按刻度吸附跳格、气泡悬停 / 拖动跟随与暗色配色、逐滑块禁用边界、整段拖拽 `20 - 70` → `35 - 85`、可编辑点击新增 `25/45/75` 与垂直拖出删除回到 `25/75`、垂直刻度与右侧气泡; 临时项目逐个 `add slider` 与 `add --all` 后 `go build ./ui` 通过。仍待验收: 150% DPI 像素对照、超长标签窄容器省略、常显气泡多滑块同屏实机定位。

- ✅ **禁用态滑块看起来透明(2026-12-19)**:
  - **现象**: 表单1「垂直(轨道 120) + 提交回调 / 禁用」里的禁用滑动条, 滑块只剩一圈很淡的描边, 深色的已选区间从滑块内部透出来, 像一个空心透明圈.
  - **根因**: 禁用态把轨道 `t.Muted` / 已选区间 `t.Primary` / 滑块白底 / 描边 `t.Ring` 逐层各自加了 50% alpha; 上游 `data-disabled:opacity-50` 是作用在整个 Control 上的组级透明 —— 组内不透明的白底滑块本应完全盖住轨道与区间, 整组再与宿主底色对半合成, 逐层加 alpha 让下层区间从半透明滑块里透出来.
  - **修法**: `components/slider.go` 禁用时改为按整组合成的结果取不透明色: 轨道 / 已选区间 / 滑块白底 / 滑块描边各自与宿主底色 `t.Card` 对半预混(`Mix(t.Card, 0.5)`), 层叠顺序不变; 亮色下滑块回到不透明白底 + 淡描边, 暗色下为实心中灰圆(与开关禁用滑块同口径).
  - **验收**: `go build ./...` / `go test ./...` 全绿; demo 表单1 亮 / 暗主题实机截图放大确认 —— 禁用滑块内部均匀不透明(亮色白底 / 暗色中灰), 已选区间止于滑块边缘不再透出; DESIGN-PITFALLS 61 补充"层叠图元的组级半透明须不透明预混".

- ✅ **悬停预览在日期格间隙闪烁(2026-12-19)**:
  - **现象**: 开启 `WithDatePickerPreview` 后指针在日期格之间移动, 经过行间隙(以及两个月之间的间隙 / 周数列列内 / 月·季·年网格的格间 gap)时悬停高亮与预览熄灭, 触发区恢复成实际值的深色, 下一格又变淡色预览 —— 移动中一闪一闪.
  - **根因**: `Calendar.indexAt` / `granCellAt` 只认"点落在格矩形内", 落在格间 gap 返回 -1, 悬停高亮与悬停预览一起被清空; antd 日期格之间没有缝隙, 指针在格间始终有最近的一格处于悬停态.
  - **修法**: `indexAt` 与 `granCellAt` 在网格区域内按最近一格吸附 —— 行 / 列间隙按格中心等距归到后一行 / 后一列, 月间 gap 归到较近的月块, 周数列列内归到当天第一列, 网格区域之外仍返回 -1; 点击与悬停 / 预览共用同一套索引, 所见高亮即所点.
  - **验收**: demo 表单4「悬停预览 / 周数列」单月面板指针停在两行日期之间 —— 最近一格(16)保持高亮, 触发区保持淡色预览 `2026年12月16日` 不恢复原深色; 新增 `TestCalIndexAtGapSnap` / `TestCalGranCellAtGapSnap`(行间隙 / 周数列 / 月间 gap / 月·季网格间隙 / 网格外 -1); `go test ./...` / `go vet ./...` 全绿.

- ✅ **DatePicker 批次 C: 范围空端 / 端点锁定 / OnCalendarChange、悬停预览、周数列(2026-12-19)**:
  - **新增**: `WithDatePickerRangeEmpty(from, to)` 允许范围逐端留空 —— 悬停 / 聚焦 / 弹层打开时允许留空且已填的那一端在文字后显示小 ×, 点击只清该端不弹层(回调 `OnRangeChange` + `OnCalendarChange(from, to, end)`, 两端都清空再走 `OnChange(零值)` + `OnRangeChange(零值, 零值)` + `OnClear`); 面板点选只有起点→补终点、只有终点→补起点并归一到 `(所点日期, 终点)`、完整区间→重新开始; 开启后触发区按「起点 分隔符 终点」分段绘制, 空端显示淡色占位词「开始日期 / 结束日期」.
  - **端点锁定**: `WithDatePickerRangeDisabled(from, to)` 锁定范围起点 / 终点 —— 面板只改另一端, 锁定起点时早于起点的点选忽略、锁定终点时晚于终点的点选忽略、两端都锁定点选不生效(不交换, 锁定端保持原值; 预设 / 今天页脚仍一次给完整区间); `rangeDone` 按可改端判定何时关闭弹层.
  - **端点回调**: `OnCalendarChange(fn(from, to, end))` 在面板点选 / 键盘选中 / 单端清除时触发, `end`: 0 起点 / 1 终点(预设 / 今天页脚 / 程序化 `SetRange` 不触发); Calendar 新增 `calRangeAfterClickEx` 端点约束状态机与 `lockFrom/lockTo` / `onRangeEdit`.
  - **悬停预览**: `WithDatePickerPreview(true)`(默认关) + Calendar `WithCalendarOnPreview` —— 悬停日期格 / 粒度单元 / 预设页脚时触发区用淡色临时显示候选值: 单选显示悬停日期; 范围已选起点未选终点显示 `起点 - 悬停格`(自动归一先后), 完整区间 / 空范围显示悬停的单个日期, 悬停预设显示预设区间; 移出 / 关闭恢复; 不写 `Value()` / `Text()`、不回调、不写可输入形态的原生 Edit(可输入形态不预览); 锁定端约束拒绝的点选不预览.
  - **周数列**: `WithDatePickerShowWeek(on bool)` 透传 Calendar 的 ISO 周数列(周一开头; 未设置时周粒度默认开、其它粒度默认关, `false` 可关掉周粒度的周数列); 弹层宽度 / 页脚换行按带周数列重算; Calendar `WithCalendarWeekNumbers(on ...bool)` 改为可显式开关(周粒度不再强制打开).
  - **附带**: demo 表单4 第四行新增「范围空端 / 端点锁定」「悬停预览 / 周数列」两张卡片.
  - **验收**: `go test ./...` / `go vet ./...` 全绿(新增 `TestCalRangeAfterClickEx` / `TestDatePickerRangeOpenText` / `TestDatePickerPreviewDisplay` / `TestDatePickerShowWeekNumbers` / `TestCalendarPreviewInfo` / `TestDatePickerClearRangeEnd` / `TestDatePickerRangeDone`); demo 表单4 亮 / 暗主题实机验证 —— 单端 × 分别清空起点 / 终点与整范围清空回调、空端范围面板补端、锁定起点早于起点的点选被忽略 / 晚于起点落值关闭、单选与范围（含预设）悬停淡色预览且值不变、showWeek 打开的单月周数列与周粒度关闭周数列; `add date-picker` / `add calendar` / `add --all` 闭包编译通过; `registry.json` 未改.

- ✅ **暗色校验失败 InputGroup 整块透红 / Combobox 清除钮点击闪烁(2026-12-19)**:
  - **现象**: ① 暗色表单1「校验失败 / 禁用」里 `WithInputGroupInvalid()` 的 InputGroup 整块底色变成暗红, 只剩四周一圈更深的红边; ② 有值的 Combobox 悬停触发区显示 `×`, 单击触发器的一瞬间变回下拉箭头, 等选项弹层出现后又变回 `×`, 出现闪烁。
  - **根因**: ① `Painter.RingFrameCorners` 先整块填环色再盖内缩 3px 的内芯, 依赖内芯不透明; 上批把暗色 InputGroup 背板改成半透明 `Input.ScaleAlpha(0.30)` 后, 底下的 destructive/40 环色从内芯里透满整块; ② xcgui 原生 Button 按下进入 Down 态时 `st.Hover` 变 false, 清除钮显隐只认 `Hover || hoverClear || focused || IsOpen`, 在按下到弹层 `ShowAt` 之间出现"未悬停 / 未聚焦 / 未打开"的一帧, 画回箭头。
  - **修法**: ① `RingFrameCorners` 改为先画内芯, 再用 D2D 路径几何(外圆角矩形顺时针 + 内圆角矩形逆时针, WINDING 挖洞)只填充 [0,3] 的 3px 环带(`fillRingSmooth`, 带 DPI 变换与元素 alpha 乘法), 环带内边界按物理像素取整对齐 XDraw 的内芯 / 内边框(150% DPI 下 3 逻辑 = 4.5 物理, XDraw 取整到 5px; 不取整会在环与边框之间露出 0.5px 暗缝), 非 D2D 环境保留覆盖式回落; ② `clearVisible` 把 `st.Pressed` 与 `st.Hover` 一视同仁(输入框形态先合入 `Edit` 的 `Pressed`), 与 onPaint 的悬停口径一致。
  - **验收**: `go build ./...` / `go vet ./...` / `go test ./...` 全绿; demo 实机验证 —— 暗色表单1 校验失败 InputGroup 内部为深色卡片底(`#212121` 左右)、仅外圈 3px 红环 + 内缘 1px 红边, 150% DPI 物理像素剖面外环 5px 紧贴内边框无暗缝(与旧实现一致), 同页聚焦 InputGroup 焦点环四边等高且内部无蓝色透底; 表单2 悬停有值 Combobox 出现 `×`, 按住鼠标不放截图仍为 `×`, 松开后弹层打开、搜索框聚焦且右侧保持 `×`; 文档 DESIGN-PITFALLS 232 / 233 与 DESIGN 索引同步.

- ✅ **弹层跟宿主滚动分离 / 清除钮口径统一 / InputGroup 暗色底板(2026-12-19)**:
  - **现象**: ① DatePicker 弹层打开时滚一下背后的页面, 宿主内容滚走、弹层停在原地与触发区分离; ② AutoComplete / Combobox 选中条目后输入框里的 `×` 一直不消失, 而 Input 有内容就常显清除钮, Cascader 只在指针压进右侧箭头区才变 `×`, 几处口径不一致; ③ 暗色表单页里 InputGroup 的输入组底板明显发灰发亮, 与同页普通输入框不一致。
  - **根因**: ① 弹层是独立置顶小窗, 不进宿主流式布局, 宿主收到滚轮滚动内容时没有任何关闭/重定位信号; ② 清除钮显隐在 paint 里按焦点现算, 选中条目后焦点仍在输入框, 隐藏后的命中测试还沿旧矩形把点击吞成清空; 输入框形态的焦点 / 悬停又发生在叠着的原生 Edit 上, 只看 Button 状态不成立; ③ 暗色 `Input` 令牌自带 15% alpha, `Mix(Background, Input, 0.3)` 把 alpha 一起插值成了不透明灰(同 DESIGN 第八节 35 的 alpha 乘法)。
  - **修法**: ① `popoverPanel` 在 activate 弹层创建时给宿主窗口挂 `AddEvent_MouseWheel`, 弹层打开时一滚就 `Hide`, `Destroy` 校验后反注册(非激活弹层 / Tooltip 保持原有路径); ② 统一清除钮口径为"有值且悬停 / 聚焦 / 弹层打开才显示, 否则留位" —— Input / Combobox / AutoComplete / DatePicker / Cascader 全部对齐, Combobox / AutoComplete 选中后 `clearSuppress` 先收起直到再次悬停 / 点击 / 输入, 绘制与命中共用 `clearVisible()`(按 onPaint 同口径合并 Edit 状态), Cascader 悬停触发区任意位置或键盘聚焦即切成 `×`; ③ InputGroup 暗色底板改 `t.Input.ScaleAlpha(0.30)`.
  - **验收**: `go build ./...` / `go vet ./...` / `go test ./components ./cmd/xui` 全绿; demo 实机验证 —— 表单4 日期弹层: 滚轮在弹层上时弹层保持、宿主不动, 滚轮在宿主空白处时宿主滚动且弹层同帧关闭; 表单2 AutoComplete 选中 `shanghai` 后指针在别处 `×` 隐藏、悬停输入框出现 `×`、点击清空不弹层, Combobox 悬停有值触发区显示 `×`; 表单1 Input `shadcn` 悬停显 `×`、移开隐藏, 暗色 InputGroup 底板回到 4.5% 白叠加的轻微提亮; 表单7 Cascader 悬停触发区文字区右侧即切成 `×`; 文档 README / DESIGN / DESIGN-PITFALLS 229~231 同步; `registry.json` 未改.

- ✅ **DatePicker: 清除钮选完不消失 / 可输入形态按钮压焦点环 / 当前月高亮可关(2026-12-18)**:
  - **现象**: ① 选择日期关闭弹层后 `×` 仍显示, 鼠标早已离开触发区, 直到点击其它元素才消失; ② 可输入形态(sm 28 高)聚焦后悬停右侧 × / 日历按钮, 悬停底色压到焦点环; ③ 月份 / 季度 / 年份网格还高亮当前 12 月等当前单元, 与选中 / 范围色带混在一起.
  - **根因**: ① 普通触发区鼠标点选后仍保留系统焦点, 原清除钮只看 `st.Focused`, 而焦点环只在键盘焦点画 —— 两者口径不一致; 另外普通 Element 不维护可用 Stay 状态且状态变化不自动重绘, 悬停本来也不会刷新 ×; ② 按钮固定 24px 居中, sm 28 高时上下只留 2px, `FocusFrame` 的 3px 环带画在元素内侧, 悬停底色覆盖环带(与 DESIGN 第八节 85 同源); ③ 月 / 季 / 年网格复用日期格的"今天"判定, 把当前粒度单元画成 accent 底.
  - **修法**: ① 清除钮改用与焦点环一致的可见焦点口径(普通触发区仅键盘聚焦算, 可输入形态聚焦即算), 并自己跟踪悬停 / 在 MouseStay·MouseLeave 重绘; ② 按钮边长按 `min(24, h-8)` 随高度缩(32→24 / 28→20), 水平距边 6、间距 4、圆角 5, 清除 / 图标钮共用几何, 普通形态清除钮同步; ③ 新增 `WithCalendarTodayHighlight(on bool)` 与 `WithDatePickerTodayHighlight(on bool)`: 月 / 季 / 年网格默认不高亮当前单元, 日 / 周默认高亮今天; `false` 关日 / 周今天高亮, 网格传 `true` 可恢复高亮.
  - **验收**: `go test ./...` / `go vet ./...` 全绿(新增按钮几何与高亮选项单测); demo 表单4 实机验证 —— 选日期后鼠标离开触发区 `×` 立即消失, 悬停触发区时 `×` 与悬停底色出现、移开消失; 可输入 sm 聚焦后悬停 × / 日历钮焦点环连续不被覆盖; 月份范围面板 12 月不再高亮; 文档 README / DESIGN / DESIGN-PITFALLS 85 同步; `registry.json` 未改.

- ✅ **DatePicker 粒度 / 格式 / 清除 / 边界 / 面板控制 / 焦点键盘(2026-12-18)**:
  - **粒度**: 新增 `DatePickerType`(`DatePickerDate / Week / Month / Quarter / Year`)与 `WithDatePickerType`; 周粒度整行选中 ISO 周一并自动带周数列(触发区 "2026年第43周"), 月 3×4 / 季 2×2 / 年 3×4(当前十年段 + 前后各 1 年)单网格面板; 回填统一归一到粒度规范值(周=周一 / 月=月首 / 季=季首 / 年=1 月 1 日); 范围模式日 / 周并排两月, 月 / 季 / 年共用单网格两次点击; Calendar 同步新增 `WithCalendarType` / `WithCalendarMinDate` / `WithCalendarMaxDate` / `OnViewChange` / `SetViewDate` / `ViewDate`, 键盘按粒度网格或整周移动.
  - **格式 / 清除**: `WithDatePickerFormat(layouts ...string)`(第一个显示, 其余供可输入解析) / `WithDatePickerFormatFunc` / `WithDatePickerSeparator`; `WithDatePickerClear(on bool)`(默认开) + `OnClear`, 有值且悬停 / 聚焦 / 弹层打开显示 ×(同 Input 清除钮, 可输入形态在日历图标钮左侧), 点击清空不弹层、焦点留在触发区, `OnChange(零值)` + `OnClear` 各一次(范围另回调 `OnRangeChange(零值, 零值)`); 程序化 `Clear()` 只回调 `OnClear`; `SetValue(零值)` 静默.
  - **边界 / 尺寸 / 禁用**: `WithDatePickerMinDate` / `MaxDate` 越界禁选(与 disabledDate 取并集)并夹取翻页按钮 / 年月下拉 / 键盘翻页; `WithDatePickerSize(SelectSize)`(default 32 / sm 28, 可输入形态 Edit 内边距同步, 不做 large); `WithDatePickerDisabled()`(整控件禁用) + `SetDisabled` / `Disabled`; **破坏性改名**: 原禁选日期选项 `WithDatePickerDisabled(fn)` 更名为 `WithDatePickerDisabledDate(fn)`, 空参 `WithDatePickerDisabled()` 改作整控件禁用(内部调用点同步).
  - **面板 / 事件 / 预设页脚**: `WithDatePickerDefaultMonth`(每次打开重置面板日期) / `SetPickerValue` / `PickerValue`(受控面板日期) / `OnPanelChange(month, 类型)`(用户翻页 / 下拉 / 跨页触发, 程序化切换不触发); `CalendarPreset` 扩展 `At` / `AtTo` 具体日期与 `Fn func() (from, to time.Time)` 函数式取值; `WithDatePickerFooter(items ...CalendarFooterItem)` 透传文本 / 按钮 / 禁用项并与预设共用自动换行页脚, 弹层高度计入页脚; `WithDatePickerDefaultOpen`; `WithDatePickerSide` / `WithDatePickerAlign`(四方位 + 交叉轴对齐 + 自动翻转夹取); `OnFocus` / `OnBlur` / `Focus()` / `Blur()`(普通形态落在触发区, 可输入形态落在 Edit, 禁用不触发).
  - **键盘**: 普通触发区登记 Tab 站点并画 focus-visible 环, Enter / Space / ↓ 开层; 弹层打开后焦点交给内嵌月历(方向键 / PageUp·Down / Home·End / Enter / Space 直接可用), Esc 关闭并把焦点还给触发区 / Edit; 可输入形态仍保持原生光标 / IME 与 Enter / ↓ / 失焦行为.
  - **附带**: `DatePickerCell` 改用 `WithDatePickerSize(SelectSizeSm)` 并关闭清除钮, 保留表格单元格原来的日期文字宽度; demo 表单4 新增「粒度与格式」「边界 / 尺寸 / 页脚 / 定位」两张卡片(月 / 年 / 季 / 周、月份范围 + `OnPanelChange`、自定义格式与分隔符、具体 / 函数式预设、min/max 与页脚透传、sm / 禁用 / 可输入布局、上翻居中、defaultMonth).
  - **验收**: `go test ./...` / `go vet ./...` 全绿(新增粒度规范化 / 周起始 / 格式解析 / 预设解析 / 边界 / 网格几何单测); 实机验证月份 / 年份 / 季度 / 周面板与选中、月份范围与 OnPanelChange、自定义格式与分隔符、清除钮(普通 / 可输入)、min/max 置灰与翻页到界禁用、sm / 禁用、defaultMonth、上翻居中、Tab 焦点环与 Enter 开层, 暗色主题下年 / 月网格、范围面板与页头正常; 临时探针验证 defaultOpen、OnOpenChange、OnFocus / OnBlur、禁用不聚焦、`Clear()` 回调口径、`SetPickerValue` 跨重开、`OnPanelChange` 程序化静默与 minDate 夹取; `add date-picker` 闭包(`registry.json` 补登 `select_model.go`, 提供 `SelectSize` 枚举)与 `add calendar` / `add --all` 单独安装编译通过; 未新增组件或依赖.

- ✅ **AutoComplete: 切回窗口时自动重开建议弹层(2026-12-18)**:
  - **现象**: 光标停在输入框中、弹层已收起(如 Esc 关闭 / 选中建议后), 切到其他软件再切回来, 弹层自己弹出。
  - **根因**: 自由输入建议形态在 `SetFocus` 里"聚焦即展开建议"; 窗口重新激活时 xcgui 会把焦点还给原 Edit 并再派发一次 `SetFocus`, 被当成了新的键盘聚焦。
  - **修法**: 参考 HoverCard 的 `skipRestoreFocus` 口径 —— 旁听宿主窗口 `AddEvent_KillFocus` 置 `suggestSkipRestoreOpen`, 窗口恢复焦点时的那次 `SetFocus` 只回调 `OnFocus` 不展开弹层; 用户点击输入框(`LButtonDown`)、按 Tab(窗口 `KeyDown` 清标记)或继续打字时才正常展开; 程序化 `Open` 也会清标记。
  - **验收**: demo 表单2 sm 尺寸 AutoComplete 输入 `b` 后 Esc 收起, 切到其它软件再切回 —— 输入仍为 `b`、弹层保持收起; 再点输入框正常展开(Alpha / Beta, 仅 Beta 带勾); `go test ./components -run "AutoComplete|Combobox"` 与 `go vet ./components` 通过。

- ✅ **AutoComplete: 替换输入后旧候选仍带勾(2026-12-18)**:
  - **现象**: sm 尺寸 AutoComplete 值为 `b`(Beta 带勾)时, 选中字符 `b` 改输 `a` —— 弹层同时列出 Alpha / Beta(两者都含 a), 但 Alpha 与 Beta 右侧**都画着勾**。
  - **根因**: 自由输入建议形态的行勾跟着当前文本 `suggestValue` 走; 过滤后仍然可见的旧行(此例 Beta 仍匹配 `a`)元素状态没变, `Show(true)` 不会触发重画, `applyFilter` 又没有主动 `Redraw`, 于是 Beta 保留了上一次的勾。
  - **修法**: `Combobox.applyFilter` 在 `suggest` 形态下对每行 `Show` 后补 `r.ele.Redraw(false)`, 让右侧勾随当前文本刷新(过滤行显隐 / 高亮逻辑不变)。
  - **验收**: demo 表单2 sm 尺寸 AutoComplete 输入 `b` 后替换为 `a` —— 弹层列出 Alpha / Beta, 只有 Alpha 带勾、Beta 无勾; `go test ./components -run "AutoComplete|Combobox"` 与 `go vet ./components` 通过。

- ✅ **AutoComplete 自动完成 + Checkbox 台账缺口(2026-12-18)**:
  - **新增组件 AutoComplete(桌面扩展, 借鉴 Ant Design)**: `components/autocomplete.go`, `registry.json` 登记 `autocomplete`(deps: combobox); 复用 Combobox 的输入框形态 / 弹层 / 条目 / 滚动 / 过滤(在 `combobox_search.go` 加 `suggest` 分支, 普通 Combobox 路径不变), 语义为"带建议列表的自由文本输入框": 输入文字即值, 点击 / 聚焦 / ↓ 展开全部候选, 输入才按文本过滤(默认大小写不敏感包含 Value/Text, `WithAutoCompleteFilter` 自定义 / `WithAutoCompleteFilterOff` 关闭), 选中建议回填 `Value`; 原始候选为空不弹层, 过滤到 0 条显示空态; `allowClear` 有文字且悬停 / 聚焦显示清除钮; `backfill` 键盘 ↑↓ 临时回填且不触发回调 / 不重过滤, Enter 落值, Esc / 失焦还原; `SetItems` / `SetGroups` 在弹层打开时原地重建行不关层(支持 `OnSearch` 动态候选); `WithAutoCompletePopupWidth` 固定宽, 默认 ≥ 触发区宽并随内容加宽; 事件 `OnChange` / `OnSearch`(仅键入) / `OnSelect` / `OnClear` / `OnOpenChange` / `OnFocus` / `OnBlur`, `SetValue` 静默; Field 集成(`SetFieldState` / `FieldValue`).
  - **Checkbox 台账缺口补齐**: `CheckboxItem{Value, Text, Disabled}` + `WithCheckboxGroupItems` / `AddItems` 批量条目(Text 空回落 Value); `CheckboxGroup` 父项三态 `syncParent` 只统计可切换条目(禁用子项不再让父项卡在半选, 点父项仍跳过禁用子项); `WithCheckboxGroupHorizontal` / `SetHorizontal` / `Horizontal` 横向排列(条目按文字自然宽、主题切换重量宽, 对齐 RadioGroup); `Checkbox.OnFocus` / `OnBlur` 焦点回调与 `Blur()`(宿主窗口 `SetFocusEle(0)` 归还焦点).
  - **验收**: demo 表单2 新增 AutoComplete 卡片(基本过滤 / 分组图标禁用 + 固定宽 / backfill / 动态 OnSearch + SetItems / sm·invalid·disabled) —— 真实点击输入 `sh` 过滤出 2 条并默认高亮首项, Enter 回填 `shanghai` 弹层关闭且状态 `值: "shanghai" · 搜索: 2 次 · 选中: 1 次`, 清除后不弹层、焦点保留可继续输入, Esc 保留文本、再点开显示全部候选, 动态候选输入 `api` 出现 2 条、删空自动收起; demo 表单5 新增批量 options 含禁用项 + 横向排列 + 焦点回调卡 —— 初始 `a,b` 选中且父项选中(禁用 C 未勾不影响三态), 取消 A 后父项变半选减号, 点父项恢复选中, 「聚焦并失焦」后状态从"未聚焦"变"已失焦"; `go test ./...` / `go vet ./...` 全绿; 逐组件单独安装 `add autocomplete` / `add checkbox` / `add --all` + `go build ./ui`(本地 replace)全部通过.


- ✅ **v0.17.0 发布(2026-12-19)**: 新增 AutoComplete 自动完成输入框; Slider 补齐刻度 marks / 步进点 dots / 数值气泡 / 逐滑块禁用 / 整段拖拽 / 动态增减节点 / 键盘焦点; DatePicker 与 Calendar 补齐粒度(日/周/月/季/年)、格式、清除钮、min/max、页脚透传、面板控制与范围空端 / 端点锁定 / 悬停预览 / 周数列; CheckboxGroup 补齐批量条目 / 横向排列 / 焦点回调; 以及弹层滚动收起、清除钮口径统一、焦点环 D2D 挖洞与 Slider 刻度/步进点系列修复。组件 / API 变更走 minor; **破坏性改名**: DatePicker 的 `WithDatePickerDisabled(fn)` 更名为 `WithDatePickerDisabledDate(fn)`、空参 `WithDatePickerDisabled()` 改为整控件禁用。本周期 CLI 未改, `cliChange` 保持 v0.16.1, `runtime` 抬到 v0.17.0。
  - **顺序**: 组件与文档提交(`894f7c6` 等)→ 版本示例 + `fallbackXuiVersion` 提交(`d64c09c`)→ 轻量 tag `v0.17.0`(指向 `d64c09c`)→ `runtime` 抬到 v0.17.0(`5fa6a2f`, tag 之后)。
  - **推送**: main 与 tag 推到四个远端(GitHub / Gitee / GitCode / cnb.cool); `git push origin main` 在 GitHub 连接失败后中止(Gitee 已成功), 按远端 URL 逐个补推 GitHub / GitCode / cnb.cool 成功; tag 四远端一次成功。
  - **Release**: https://github.com/twgh/xui/releases/tag/v0.17.0 , 名称 `v0.17.0 — AutoComplete / Slider 刻度与数值气泡 / DatePicker 粒度与范围增强`; name/body 从 `.verify/v0.17.0.name.txt` / `.verify/v0.17.0.md` 以 UTF-8 读入后 POST, 线上逐字校验一致(4880 字符), `draft=false / prerelease=false`。
  - **下限回归**: 临时项目 `go mod edit "-require=github.com/twgh/xui@v0.17.0"` → 本地 registry `add --all --no-install` → `go mod tidy && go build -mod=mod ./ui` 通过(goproxy.cn 首次拉新 tag 报 stream INTERNAL_ERROR, 重试后拉到并编译通过)。
  - **CI**: `5fa6a2f` 的 CI #43 两个 job 全 success。
  - **线上校验**: GitHub `main` = `5fa6a2f`, `registry.json` 为 `runtime=v0.17.0 / cliChange=v0.16.1`; README 两处版本示例与 `fallbackXuiVersion` 已指向 v0.17.0; tag `refs/tags/v0.17.0` = `d64c09c`。

- ✅ **v0.16.1 发布(2026-12-17)**: 修复 v0.16.0 升级问题 —— `xui update` 刷新已装组件时不补装它跨版本新增的依赖(data-table → rating), 更新完编译不过。只改 CLI, 组件源码与 v0.16.0 相同; `cliChange` 与 `runtime` 同步抬到 v0.16.1。
  - **顺序**: 修复 + 测试 + 文档(`d1e4bee`)→ 版本示例 + `fallbackXuiVersion` 提交(`296349b`)→ 轻量 tag `v0.16.1`(指向 `296349b`)→ `runtime` / `cliChange` 同批抬到 v0.16.1(`087e602`)。
  - **推送**: main 与 tag 推到四个远端(GitHub / Gitee / GitCode / cnb.cool)全部成功。
  - **Release**: https://github.com/twgh/xui/releases/tag/v0.16.1 , 名称 `v0.16.1 — xui update 补装已装组件新增依赖`; name/body 从 `.verify/v0.16.1.name.txt` / `.verify/v0.16.1.md` 以 UTF-8 读入后 POST, 线上逐字校验一致(756 字符), `draft=false / prerelease=false`。
  - **下限回归**: 临时项目 `go mod edit "-require=github.com/twgh/xui@v0.16.1"` → 本地 registry `add --all --no-install` → `go mod tidy && go build -mod=mod ./ui` 通过(goproxy.cn 首次拉新 tag 报 stream INTERNAL_ERROR, 回退 direct 拉到并编译通过)。
  - **CI**: `087e602` 的 CI #40 两个 job 全 success。
  - **线上校验**: GitHub `main` = `087e602`, `registry.json` 为 `runtime=v0.16.1 / cliChange=v0.16.1`; README 两处版本示例与 `fallbackXuiVersion` 已指向 v0.16.1; tag `refs/tags/v0.16.1` = `296349b`。

- ✅ **`xui update` 升级已装组件时不补装新增依赖**(2026-12-17):
  - **现象**: 已有项目里装过 `data-table`, 升级到含单元格控件的版本后跑 `xui update`, 报 `rating 没装过, update 只更新已装组件 —— 要装它: xui add rating`, 没有装 `rating`; 随后编译报 `ui\datatablecell.go:259:9: undefined: NewRating` / `WithRatingSize` / `RatingSmall`(手工 `xui add rating` 后编译通过)。
  - **根因**: `update` 先按依赖闭包展开出 `rating` 等新依赖, 再用 `dropUninstalled` 把"本地一个文件都没有"的组件一律当成"没装过"丢弃并提示 —— 没区分"用户没装过的独立组件"与"已装组件跨版本新增的依赖"。`rating` 只有 `rating.go` 一个文件(不像 switch / checkbox 有共享的 `cursor.go` 蹭中 `anyFileLocal`), 于是唯独它被丢掉, 父组件却照常刷新 → 编译不过。
  - **修法**: `updateOrder` 只对**根组件**(用户点名的 / 裸 update 推出来的已装组件)做"没装过"判定与提示; 已装组件的依赖闭包整条带上, 缺的依赖随父组件一起补装(并记进清单); 没装过的根若恰好是已装组件的依赖, 随闭包装上不再提示。`--diff` 的缺失文件提示同步用 `updateCovers` 判断"update 会补上"。
  - **验收**: 新增 `TestUpdateInstallsNewDependencyOfInstalledComponent`(裸 update / 点名 update 两条路径 + `--diff` 提示); 用 v0.15.0 CLI 装出只有旧版 data-table 的临时项目, 新 CLI `update` 零"没装过"提示、补装 `rating.go` 等新依赖, 切运行时 v0.16.0 后 `go build ./ui` 通过; `go test ./...` / `go vet ./...` 全绿。

- ✅ **v0.16.0 发布(2026-12-17)**: 自 v0.15.0 以来新增 Cascader 级联选择与 FloatButton 悬浮按钮(含按钮组)、DataTable 单元格真实控件(11 种工厂)与 Button 虚线变体; 虚表滚动崩溃、悬浮 / 虚线按钮与 Cascader 系列修复; 组件 / API 变更走 minor, **无破坏性变更**。本周期 CLI 未改, `cliChange` 保持 v0.14.0, `runtime` 抬到 v0.16.0。
  - **顺序**: README 组件表补 Cascader / TimePicker 空态(`3193769`)→ 版本示例 + `fallbackXuiVersion` 提交(`a083d93`)→ 轻量 tag `v0.16.0`(指向 `a083d93`)→ `runtime` 抬到 v0.16.0(`6464428`, tag 之后)→ registry 给 `time-picker` 补 `button` 依赖(`ba71d0a`)。
  - **推送**: main 与 tag 推到四个远端(GitHub / Gitee / GitCode / cnb.cool)。GitHub 直连当时不稳(本机 hosts 的 302 加速通道时通时断), 最终经加速通道补推成功。
  - **Release**: https://github.com/twgh/xui/releases/tag/v0.16.0 , 名称 `v0.16.0 — Cascader 级联选择 / DataTable 单元格真实控件 / 悬浮按钮与虚线按钮`; name/body 从 `.verify/v0.16.0.name.txt` / `.verify/v0.16.0.md` 以 UTF-8 读入后 POST, 线上逐字校验一致(3216 字符), `draft=false / prerelease=false`。
  - **CI**: 首跑(`6464428`, #37)`registry-closure` 在 `time-picker` 单独安装编译失败 —— `WithTimePickerClearable` 的清空按钮引用 `NewButton` / `WithSize` 等, registry 的 `time-picker.deps` 漏了 `button`; 补上后本地 79 个组件逐个安装编译全通过, 推送 `ba71d0a` 后 CI #38 两个 job 全 success。
  - **下限回归**: 临时项目 `go mod edit "-require=github.com/twgh/xui@v0.16.0"` → 本地 registry `add --all --no-install` → `go mod tidy && go build -mod=mod ./ui` 通过(goproxy.cn 已收录新 tag)。
  - **线上校验**: GitHub `main` = `ba71d0a`, `registry.json` 为 `runtime=v0.16.0 / cliChange=v0.14.0`(79 组件); README 两处版本示例与 `fallbackXuiVersion` 已指向 v0.16.0; tag `refs/tags/v0.16.0` = `a083d93`。

- ✅ **Cascader 内嵌面板: 第三级点选后高亮消失**(2026-12-17):
  - **现象**: 内嵌面板展开三列后点击第三级叶子, 该行只剩勾选, 高亮只剩上级列 / 叶子行失去高亮。
  - **根因**: `commit` 只更新了 `value / valueNodes`, 没有把当前操作路径(`active / chain / curDepth`)对齐到已提交路径; 浮层形态提交后弹层关闭, 重新打开由 `prepareCursor` 恢复高亮, 内嵌面板不关闭所以暴露。
  - **修法**: 新增 `syncActiveToPath`, `commit` / `confirmPending` 后同步 `active / chain / curDepth` 并重建列, 当前操作路径(含末节点)继续强高亮。
  - **验收**: demo 表单7 内嵌面板展开 江苏 / 苏州 / 工业园区 并点击最后一级后移开鼠标 —— 三列路径保留强高亮, 工业园区保留勾选; 新增 `TestCascaderSyncActiveToPath`; `go test ./...` / `go vet ./...` 全绿。

- ✅ **Cascader: 动态加载与内嵌面板**(2026-12-17):
  - **新增**: `WithCascaderLoadData(fn(path, done))` + `CascaderNode.IsLeaf` —— 未加载非叶子显示展开箭头, 点击 / 悬停展开 / 键盘展开时行尾换成旋转图标并异步加载, `done(children)` 可在任意 goroutine 调用、返回后写入 `Children` 并展开下一列, `done(nil/[])` 表示无下级转叶子; 多选复选框触发加载并在返回后完成勾选(未加载分支不算全选); 与搜索互斥(同时配置时搜索关闭)。`NewCascaderPanel` / `CascaderPanel` —— 无浮层内嵌面板, 复用同一套列 / 搜索 / 键盘 / 多选逻辑, 点击条目或卡片空白获得键盘焦点, `cx / cy` 为 0 的轴随可见列与搜索态自动调整尺寸并通知祖先流式容器重排。
  - **修法要点**: 面板缩小后旧边框 / 列分隔线残影用整窗重绘覆盖; 加载空结果时把光标落到该节点并收掉右侧旧列; 加载完成后停止旋转图标定时器。
  - **验收**: demo 表单7 新增「动态加载」「内嵌面板」两张卡片 —— 点击省份显示旋转图标并加载城市 / 城市继续加载区县 / 叶子提交更新当前值; 广东空回调后箭头消失且收掉旧列、再次点击可提交; 键盘 `↓` + `Enter` 触发加载; 内嵌面板展开 / 收起列与搜索态自动缩放无残影、`←` 跨列返回、搜索"杭州"平铺结果点选后勾更新、`Esc` 清词回到列视图; 亮 / 暗主题均正常; `go test ./...` / `go vet ./...` 全绿, `add cascader` 闭包安装编译通过。

- ✅ **Cascader: 暗色多选 chips 底色与触发区几乎同色**(2026-12-17):
  - **现象**: 暗色下多选触发区的标签只有白字, 标签底色看不出边界。
  - **根因**: 触发区自带 `input/30` 叠加底(约 `#202020`), 与 `Muted`(`#262626`)明度只差几级, 叠加后几乎融为一体。
  - **修法**: 暗色下 chip 底色在 `Muted` 里掺 8% 前景色抬亮一档(约 `#373737`), 文字与 × 配色不变; 禁用态仍按整组 50% 混 Card。
  - **验收**: demo 表单7 暗色「多选」卡片 —— 标签底色与触发区肉眼可辨(底色实测 53 vs 33), 文本与悬停 × 正常; `go test ./...` / `go vet ./...` 全绿, `add cascader` 闭包编译通过。

- ✅ **Cascader: 弹层列表项与弹层四周 / 搜索行之间的空隙不一致**(2026-12-17):
  - **现象**: 带搜索行的弹层里, 条目高亮块左右有留白但紧贴上面的搜索分隔线; 各列高亮块的留白来源不统一。
  - **修法**: 行高亮改为铺满列行, 留白统一由"弹层 p-1 / 分隔线左右外边距 4px / 搜索行与列表之间 4px"提供: 列分隔线加左右 4px 边距(弹层宽度同步加宽 8px), 搜索行底线下方的列表区下移 4px(弹层高度同步加 4px); 条目内容与右侧图标按 6px 内距重排, 搜索行同款。
  - **验收**: demo 表单7 亮色展开多列并高亮当前路径 —— 高亮块到弹层左 / 右 / 顶(搜索分隔线)以及到列分隔线的留白均为 4px, 搜索行与列表之间留出空隙; `go test ./...` / `go vet ./...` 全绿, `add cascader` 闭包编译通过。

- ✅ **Cascader: 暗色搜索光标不可见 / 暗色禁用配色发灰 / 行高亮贴边**(2026-12-17):
  - **现象**: ① 暗色下弹层搜索框光标看不见; ② 暗色下禁用单选文字几乎不可见, 禁用多选整块变成发亮的灰饼; ③ 列内高亮条目贴住列边缘与分隔线, 相邻列高亮块之间没有空隙。
  - **根因**: ① 搜索 Edit 没下发插入符色; ② 禁用态用 `Input.WithAlpha(128)` 覆盖透明度, 暗色 `input` 令牌本身是半透明白, 被拉成 50% 白; ③ 行高亮直接铺满整行矩形。
  - **修法**: ① `applyEditTheme` 同步 `SetCaretColor(Primary)`; ② 对齐 NativeComboBox / Combobox: 底色保持 `Card`, 边框 / 文字 / 占位符 / 图标各乘 50%(chips 同款与 Card 对半混); ③ 列行与搜索结果行高亮左右各内缩 4px, 内容按内缩 4 + 内距 6 排版, 列宽量宽公式同步加宽。
  - **验收**: demo 表单7 暗色主题 —— 搜索框输入后浅色光标可见; 禁用单选可读、禁用多选保持卡片底色 + 半透明 chips; 亮色展开三列, 一级 / 二级高亮左右均有明显空隙且不贴分隔线; `go test ./...` / `go vet ./...` 全绿, `add cascader` 闭包编译通过。

- ✅ **Cascader 多选: 高亮行复选框不可见 / 各列对勾水平位置不齐**(2026-12-17):
  - **现象**: ① 当前操作路径行(强高亮底)未选中的复选框只剩文字, 框看不见; ② 并排多列的复选框里, 第 1 / 3 列的对勾看起来偏左, 第 2 列正常。
  - **根因**: ① 强高亮底是 accent 混 6% 前景色, 亮色主题下与 `border-input` 几乎同色, 未选复选框没有底色打底所以描边被吃掉; ② 对勾用 `p.Icon` 整型绘制, 150% DPI 下各路坐标截断到左/上, 且半个像素的列偏移会让相邻列截断结果相反, 看起来时偏左时正常。
  - **修法**: ① 未选 / 禁用复选框先用 `Popover` 面板色打底再描边(暗色仍叠 `input/30`); ② 对勾 / 减号改为与 Checkbox 组件相同的浮点 `DrawLineF` 几何(`cascaderDrawCheck` / `cascaderDrawMinus`), 不再走整型截断的图标绘制。
  - **验收**: demo 表单7「多选」页真实点击高亮行 —— 未选复选框白底描边清晰可见; 三列同时勾选(安徽 / 合肥·芜湖 / 蜀山·包河)时对勾居中一致; 暗色主题下高亮行未选与选中态同样清晰; `go test ./...` / `go vet ./...` 全绿, `add cascader` 闭包编译通过。

- ✅ **Cascader 多选(复选框级联 / chips 回填 / 搜索联动多选)**(2026-12-17):
  - **新增**: `WithCascaderMultiple` / `WithCascaderCheckedStrategy`(`CascaderShowParent` 默认 / `CascaderShowChild`) / `WithCascaderMaxTagCount` / `WithCascaderValues`, `Values` / `SetValues` / `OnValuesChange`; 每行左侧自绘 16px 复选框(全选 / 半选减号 / 未选 / 禁用), 父级勾选级联全部可选后代, 子项变化回算父级三态; 触发区按策略回填 chips(bg-muted / rounded-sm / text-xs, × 单个移除, 超宽或超 `MaxTagCount` 折叠成 "+N"); 搜索结果行带复选框, 切换勾选时弹层 / 搜索词 / 焦点保持; 键盘空格切换当前行、Enter 展开父项或切换叶子、搜索框为空时 Backspace 移除末枚 chip。
  - **语义**: 值始终是叶子路径集合(禁用子树与禁用节点不参与聚合也不进入值); `SHOW_PARENT` / `SHOW_CHILD` 只影响 chips 回填; 多选忽略 `changeOnSelect`, 变化走 `OnValuesChange`(不触发 `OnChange`); 只读多选可展开浏览但勾选 / 移除 chip 不生效; 弹层在勾选后不关闭。
  - **验收**: demo 表单7 新增「多选」两列卡片覆盖多选+搜索 / SHOW_CHILD+MaxTagCount / SHOW_PARENT 收敛 / 只读 / 禁用, 真实点击验证级联全选、半选减号、搜索结果勾选不关弹层、Esc 清词、Backspace 删末尾 chip、chip × 移除、"+N" 折叠、键盘切换与暗色主题; `go test ./...` / `go vet ./...` 全绿; `add cascader` 闭包安装编译通过。

- ✅ **Cascader: 方向键移动后上一行仍保留选中底色**(2026-12-16):
  - **现象**: 用方向键在列内上下移动(如叶列从已选的蜀山移到包河), 鼠标不在列表上, 移走后上一行仍亮着。
  - **根因**: 行强高亮的判定是 `当前操作路径 || 已选末节点`, 键盘光标移开时已选叶子仍有实底; 这与"同一时刻只有一个强高亮"冲突, 打开时按已选路径恢复列本来就会把光标放回末节点, 不需要再靠"保留实底"维持观感。
  - **修法**: 强高亮只跟当前操作路径(`activeAt`), 已选值只由勾表示(changeOnSelect 临时值优先); 打开时仍按已选路径恢复光标, 开屏观感不变。
  - **验收**: demo 表单7 真实按方向键 —— 默认值 江苏/南京/鼓楼 打开后 `↓` 到玄武: 鼓楼无底色只留勾、玄武实底; `←←` 回省列再 `↓`: 江苏底色消失、安徽实底; changeOnSelect 例子 `↓` 到宁波: 杭州无底色只留勾、宁波实底; 截图放大核对; `go test ./...` / `go vet ./...` 全绿。

- ✅ **Cascader: changeOnSelect 单击新父项后旧值仍显示勾与选中底色**(2026-12-16):
  - **现象**: 已选 浙江, 在 changeOnSelect 弹层里单击江苏(触发区已变成淡色"江苏"), 列表里浙江仍打着勾、保留选中实底。
  - **根因**: 勾与"末节点实底"取自已确认值 `valueNodes`, 而触发区显示的是临时值 —— 两者不一致; 临时值只在触发区生效, 列表没有跟着让位。
  - **修法**: 新增 `selectedNodes()` 统一"当前选中路径"(有临时值时以临时值为准), 行勾、末节点实底、搜索结果勾都改用它; 取消临时值(Esc)后自动回到已确认值。
  - **验收**: demo 表单7 真实操作 —— 先双击浙江确认(触发区实色"浙江"、当前值 zj), 重开后单击江苏: 浙江只剩展开箭头、无勾无底色, 江苏为实底 + 勾并展开南京/苏州, 触发区淡色"江苏"; 点外部确认后触发区转实色、当前值 js; 再单击安徽后 Esc: 触发区与当前值都回到江苏; `go test ./...` / `go vet ./...` 全绿。

- ✅ **Cascader: changeOnSelect 改为父级"临时值"确认模型**(2026-12-16):
  - **现象**: 只选父级时, 单击父项就提交并关闭; 期望单击只让触发区显示该值(淡色)并展开下一列, 双击父项或单击外部空白才确认。
  - **修法**: 增加临时值状态 —— 单击父项 `setPending`(触发区淡色, 不触发 `OnChange`, 不写入 `Value`)并展开; 500ms 内再次单击同一父项, 或弹层因点外部 / 失焦隐藏时 `confirmPending`; Esc 取消临时值; 叶子仍单击提交; 新增 `HasPending` / `PendingValue` 读取临时值。
  - **验收**: demo 表单7 真实操作 —— 单击安徽: 触发区淡色"安徽" + 展开合肥/芜湖; 双击安徽: 关闭且"当前值: ah"; 单击江苏后点外部: "当前值: js"; 单击广东后 Esc: 触发区回到"江苏"、当前值仍为 js; `go test ./...` / `go vet ./...` 全绿。

- ✅ **Cascader: 点击另一父项后旧选中路径仍高亮**(2026-12-16):
  - **现象**: 已选 浙江 / 杭州 / 上城, 点江苏再悬停苏州, 浙江仍保持选中底色; antd 里点另一项后旧选中态会消失。
  - **根因**: 行底色把"已提交值路径"也算进高亮, 没有区分**当前操作路径**与**已提交值**。
  - **修法**: 底色只看当前操作路径(`active`)与鼠标悬停; 已提交的末节点可见时保留实底 + 勾, 祖先不参与; 当前路径用 `Accent` 混 6% 前景色, 悬停另一项用标准 `Accent`, 两种颜色区分。
  - **验收**: 点江苏 → 悬停苏州: 浙江无底色, 江苏深色, 苏州浅色; 重新打开仍按已选路径恢复高亮; `go test ./...` / `go vet ./...` 全绿。

- ✅ **Cascader: 鼠标移出列表后悬停高亮回跳到选中项**(2026-12-16):
  - **现象**: 悬停最后一项后把鼠标移出弹层, 高亮跳回已选项; Select 的行为是留在最后停留项。
  - **根因**: 行的 MouseLeave 直接清掉 hoverDepth, 绘制时回落到 active / 路径高亮。
  - **修法**: 去掉行的 MouseLeave 清理, 悬停高亮保留到最后一次停留项; 键盘接管(方向键 / Home·End / Enter)时先清掉该悬停高亮, 避免它压住键盘光标; 禁用行不写入悬停态。
  - **验收**: demo 表单7 页把鼠标从广东移出弹层, 广东保持高亮; `go test ./...` / `go vet ./...` 全绿。

- ✅ **Cascader: 选中/悬停双高亮、禁用项可悬停、搜索可选禁用子树、sm 路径折行**(2026-12-16):
  - **现象**: ① 已选上城后悬停西湖, 两行同时有底色; ② 悬停禁用的舟山仍有高亮; ③ 搜索"定海"能选中(其父舟山禁用); ④ sm 触发区里路径第二段被折成竖排。
  - **根因**: ① 悬停进入新列时只重绘了新旧悬停行, 没有重绘该列原来的"已选 / 路径"行 —— `rowLit` 已返回 false, 但画面没刷新; ② `hoverRow` 没挡 `Disabled`; ③ 搜索只校验路径末节点, 且 DFS 会进入禁用节点的子树; ④ 触发区文字没加 `NoWrap`, 窄宽下被 xcgui 自动折行。
  - **修法**: ① 悬停换列时整列重绘(进 / 出列都重绘), 列内移动仍只重绘两行; ② 禁用节点不进悬停态, 进入禁用行时清掉旧悬停并重绘该列; ③ 搜索 DFS 跳过禁用节点整棵子树, 提交与键盘选择都校验整条路径(`cascaderPathEnabled`); ④ 触发区占位符 / 自定义显示 / 路径分段与行文字统一加 `TextFormatFlag_NoWrap`, 超宽改为裁剪。
  - **验收**: demo 表单7 页真实操作 —— 上城选中后悬停西湖, 上城保留勾与选中实底、西湖为浅色悬停底(后续统一为两色语义, 见上一条); 悬停舟山无底色; sm "江苏 / 苏州" 单行显示; 新增 `TestCascaderPathEnabled` 与禁用子树搜索用例; `go test ./...` / `go vet ./...` 全绿。

- ✅ **新增 Cascader 级联选择**(2026-12-16):
  - **新增**: `Cascader` / `CascaderNode` —— 单浮层多列级联、路径值(`[]string`)、自定义分隔符 / 显示文字、changeOnSelect、点击展开 / 悬停预览、清除钮、节点禁用、invalid / 禁用 / 只读 / default·sm 尺寸、弹层顶部搜索(完整路径平铺结果, 上限 50)、空态「暂无数据」/「没有找到结果。」、键盘 ↑↓ / ←→ / Home·End / Enter / Esc; 弹层定位复用 Popover 的 side / align / sideOffset。
  - **语义**: 借鉴 Ant Design Cascader 的交互语义, 视觉按 shadcn —— 触发区同 Select, 弹层同 Popover / Combobox, 条目同 ComboboxItem, 路径分隔符与搜索结果祖先段用 muted; 多选 / 动态加载 / 内嵌面板未实现, 排在 [ANTD-AUDIT.md](ANTD-AUDIT.md) 的批次 C/D。
  - **修复**: `popoverPanel` 的 Esc 先给内容层一次处理机会 —— 搜索框里的 Esc 先清关键词, 再按一次才关弹层; 其余弹层组件行为不变。
  - **验收**: demo 表单7 页真实点击验证 —— 多列展开 / 叶子提交 / changeOnSelect 父级提交 / 悬停预览 / 清除 / 搜索(含无结果空态与 Esc 清词) / 键盘跨列 / 禁用·invalid·只读·sm; 18 项的列出现滚动条且滚轮按光标所在列滚动; 无值打开不预高亮; `go build ./...` / `go vet ./...` / `go test ./...` 全绿; `add cascader` 与 `add --all` 逐组件安装编译通过。

- ✅ **移除自绘图标操作列助手, 行操作统一用真实按钮**(2026-12-15):
  - **变更**: 删除 `PaintIconButtonsCell` / `CellIconButtonAt` 及配套几何, 以及只为它服务的 `DataCell.MouseX/MouseY` / `Pressed` 与鼠标跟踪(按下 / 松开状态、行内移动重绘); demo「数据3」页去掉「图标操作」对照列, 行操作只留 `ButtonCell`(单按钮)与 `ButtonGroupCell`(多按钮)。保留 `DataTable.OnCellClickAt` —— 一格分多个热区(标签 / 链接 / 迷你图点选)时要拿单元格矩形与点击点。
  - **原因**: 自绘按钮只能手画悬停 / 按压, 焦点环、键盘激活、禁用态、提示都缺, 放在真实按钮旁边对比明显; 而表格只为可见行创建控件("每行零元素"省得很少), 不值得拿交互保真度去换。指针位置 / 按压态只服务于"自绘可交互子区域"这一种模式, 留着是死代码 + 每次移动都重绘自绘列的隐性开销。
  - **验收**: `go build ./...` / `go vet ./...` / `go test ./...` 全绿; demo 数据3 页只剩两列操作, 单按钮与多按钮的点击回调正常。

- ✅ **时间框占位符被裁 / 弹层开合时触发区高亮不跟手 / 自绘图标钮点击无反馈**(2026-12-15, DESIGN 第八节 228):
  - **现象**: ① 空时间的单元格里, 占位符"选择时间"的最后一个字被触发区右缘裁掉; ② 点时间框弹出列表时触发区没有任何"打开中"的底色, 点过时间项才出现; 选完时间点表格上方空白处关闭弹层, 高亮又一直挂着不褪(看着像焦点残留); ③ 「图标操作」列的铅笔 / 复制 / 删除点击时外观毫无变化。
  - **根因**: ① 触发区文字区在 116 宽列里只有 56px, 四个中文字刚好占满, 抗锯齿的最后一列像素被裁; ② 触发区外观按 `IsOpen()` 现算, 但弹层是独立小窗, `Show` / `Hide` 都不会重绘宿主里的触发区, 状态变了要等别的原因重绘才看到; ③ 自绘图标钮只有"行悬停提亮图标", 没有逐钮状态 —— 原生 List 只在行级悬停变化时重绘, 行内横向移动也不会有任何重绘。
  - **修法**: ① 文字区左右内边距收到 6 / 8(DatePicker 同款骨架一并改, 两处保持一致); ② `Open` 在 `panel.Show` 之后补 `Redraw(false)`, 关闭统一放 `popoverPanel.OnHide`(ESC / 点外部 / 主动 Hide 都走); ③ `DataCell` 新增 `MouseX/MouseY`(表格客户区坐标, 不在表内为 -1)与 `Pressed`, DataTable 自己跟踪鼠标、跨格或进出自绘列时补重绘, `PaintIconButtonsCell` 按鼠标位置画逐钮悬停 accent 块、按下加深一档并让图标下沉 1px。
  - **验收**: computer-use 真实点击 demo 数据3 页 —— 清空后占位符"选择时间"完整显示(放大截图逐字核对); 点开时间框触发区立即出现 accent 底色, 选 04:00 后点表格上方空白处关闭, 同一帧内褪回白底; 图标列悬停时复制钮亮出 accent 块、移到垃圾桶时块跟着过去, 按住左键时块加深、松开复原; `go build ./...` / `go vet ./...` / `go test ./...` 全绿。

- ✅ **DataTable 多按钮列 / 自绘图标操作、TimePicker 空态、隐藏撑满列后重分宽度**(2026-12-15):
  - **新增** `ButtonGroupCell`: 单元格里一排真实按钮(横排居中、间距 8), 每个按钮独立文字 / 图标 / 变体 / 回调; 与 `ButtonCell` 同一套复用模式, 回调延后一拍派发。
  - **新增** 行操作自绘助手: `PaintIconButtonsCell`(右侧贴边画一排 28×28 图标钮, 每行零元素)、`DataTable.OnCellClickAt`(给出单元格矩形与点击点)、`CellIconButtonAt`(命中第几个) —— 三者同一套几何, 点哪个图标都落在正确的回调上。
  - **新增** TimePicker 空态: `SetEmpty/Empty/Clear/OnClear` + `WithTimePickerClearable`(弹层底部"清空"按钮, 弹层高度相应 +36); 空态触发区画 muted 占位符、`Text()` 返回空串; 触发区文字加 NoWrap + 裁剪(窄列里占位符不再折成两行)。`TimePickerCell` 随之改为 `get` 返回 `ok`、`onChange(row, h, m, ok)`, 列里可以直接支持"未设置"。
  - **修复** 隐藏撑满列后整表缩在左边: `tableColumns` 在撑满列被隐藏时把 Fill 角色交给第一个可见列(`NoHide` 的操作列跳过); 只有原始列里本来就有撑满列时才这么做, 全固定宽的表格保持原样。
  - **demo**: 数据3 页增加「更多」(多按钮)与「图标操作」(自绘 3 图标)两列、一行空时间(显示占位符); 打开「视图」列显隐, 隐藏掉的列能勾回来。
  - **验收**: computer-use 真实点击 demo 逐项核对 —— 空态时间框画占位符、弹层底部"清空"点后触发区回到占位符; 多按钮列的铅笔 / 垃圾桶分别打印 `多按钮: 编辑/删除 同步任务 1`; 自绘图标列三个图标点击分别打印 `图标: 编辑/复制/删除 同步任务 1`; 单按钮列打印 `按钮: 查看 同步任务 1(03:00, #3b82f6)`; 列头隐藏「备注」后行数据完整、首列「任务」接管撑满宽度, 再从「视图」勾回恢复正常。

- ✅ **隐藏首列后整张表行区变空白(首列是控件列时一行都加不进去)**(2026-12-15, DESIGN 第八节 227):
  - **现象**: 在「数据3」页点"任务"列头的隐藏, 表头与页脚(共 30 行 / 第 1-3 页)都正常, 行区却一片空白; 再显示回来又好了。全列都是 `DataColumn.Cell` 控件列的表从头就是空白。
  - **根因**: `XList_AddRowText` 建行时把文本写进该行**首列**的 `itemID=1`; 控件列的宿主里没有 `shapeText`, 首列恰是控件列时返回 -1、行根本没建出来(`Table.AddRow` 没检查返回值), 与行高无关。
  - **修法**: 控件宿主里保留一个 `0×0` 的空 `shapeText itemID="1"`(绑定同列 `nameN`), 给建行 / `SetItemText` 一个落点; `<list_Item>` 同时显式写 `widthT` / `heightT`(取 `t.rowH`), 行高不再依赖模板内容撑开。
  - **验收**: 探针(30 行 / 每页 10, 与 demo 数据3 同列结构)隐藏首列: 修复前 `AddRowText` 返回 -1、`Rows()=0`、截图只剩表头页脚; 修复后 `Rows()=10`、四个控件列按各自行数据正常显示并垂直居中, 显示回首列也正常, 隐藏撑满列(第 2 列)不受影响; 全文本列的对照表隐藏首列本来就不受影响。

- ✅ **DataTable 单元格控件补齐: 常显输入框 / 时间 / 颜色 / 单按钮**(2026-12-15, DESIGN 第四节语义表 / 第八节 223/224):
  - **新增**: `InputCell`(每行真实 `Input`, 28 高, 宽度跟随列宽)、`TimePickerCell`(两列时间弹层)、`ColorPickerCell`(色块 + `#rrggbb` + 色板弹层)、`ButtonCell`(单动作真实按钮, 默认 sm + outline, 宽度按文字量出并居中); 与既有六个工厂同一套宿主与复用模式, 回调延后一拍派发(`ButtonCell` 用 `BnClick`, 鼠标与 Enter 都触发)。
  - **口径**: 文本列分两种 —— "偶尔改一列"用 `WithDataTableEditing` 的共享输入框(全表一个 Edit), "常显可编辑"才用 `InputCell`(每可见行一个原生 Edit, 大表不要用); 行操作列只有一个动作时用 `ButtonCell`(焦点环 / Tab / Enter / 禁用态是真的), 两三个图标钮或"更多"菜单仍用 `Render` + `OnCellClick` 自绘(每行零元素)。
  - **约束**: `InputCell` 的回调里**不能** `SetCellValue` / `Refresh` —— 那会 `Clear` + 重建行, 正在输入的控件被销毁, 焦点与光标每次按键都丢; 回调只改数据即可(Sync 同值不重写, 刷新不会清文字)。
  - **修复**: `ColorPicker` 触发区文字加 `NoWrap`(窄列里 `#rrggbb` 不再折成两行, 与 DatePicker 同一处口径); 颜色列给到 148 宽才放得下"色块 + 七位色值 + chevron", demo 按这个宽度示范。
  - **demo**: 新增「数据3」页(铺满型)一张单元格控件矩阵表: 任务 / 备注(输入框) / 提醒时间 / 标记色 / 操作(查看), 30 行、每页 10 行(翻下一页可直接看出控件实例复用后回填的是新行的值)。
  - **验收**: 探针(150% DPI, 真实鼠标 + WM_CHAR)实测: 点击输入框获得焦点、逐字回调把 `XYZ` 写进数据、刷新后文字不丢; 按钮点击回传正确行号, 聚焦后按 Enter 同样触发; 时间框 / 颜色弹层点开并从弹层里选取, 值写回第 0 / 1 行; 翻页后复用实例回填的是第 3~5 行的值; 亮 / 暗两套 `PrintWindow` 截图与像素采样核对(输入框 `#0a0a0a` 底 + `#2f2f2f` 边、按钮 outline 填充、色块 `#22c55e`), demo 数据3页亮暗两版截图核对布局与不换行。`go build ./...` / `go vet ./...` / `go test ./...` 全绿; 逐组件安装回归 `add data-table` 与 `add --all` 单独编译通过。

- ✅ **表格复选框在滚动 / 编辑刷新时重播勾选动画**(2026-12-14, DESIGN 第八节 226):
  - **现象**: 虚表滚出新行时, 已勾选的复选框会从空框"画"到勾选; 双击可编辑列触发刷新时, 勾选框会闪一下, 像又播了一遍勾选动画。
  - **根因**: 勾选态由 `HoverItem` 的 0→1 过渡驱动, 新建元素的过渡条目从 0 起步; 而模板创建 / 复用 / 数据刷新用 `SetChecked` 写值, 被当成一次状态变化播放过渡。
  - **修法**: 运行时新增 `xui.SnapHoverItem` 把过渡值直接钉到端点; `Checkbox.setCheckedSilently`(单元格回填)与 `WithCheckboxChecked`(初始选中)走静默落位, 用户点击 / 空格仍走过渡。
  - **验收**: 探针确认回填后立即读到 `HoverItem == 1.000`(修复前约 0)、40ms 后不变, 交互路径 40ms 时约 0.35 仍正常过渡; 数据2页滚动与双击编辑不再闪。

- ✅ **修复虚表滚动时的崩溃: 项模板实例销毁后"宿主 → 控件"记录未清理**(2026-12-14, DESIGN 第八节 225):
  - **现象**: 10 万行虚表(带控件列)快速滚动一段时间后, XCGUI 弹"输入句柄可能无效"的内部错误框, 正文 API 是 `XEle_Redraw` / `XBtn_IsCheck`, 点"是"进程直接退出; 日志里能看到模板创建事件中同步了一个已销毁的控件。
  - **根因**: 虚表只保留可见行的项模板实例, 滚出视野的实例会被 List 销毁, 控件随之销毁; 但宿主 / 控件句柄会被后续新实例回收复用, `cellWidgets` 里按宿主句柄留着的旧条目撞上新实例时, `Sync` 就写到了已销毁的控件上。
  - **修法**: 订阅 `XE_LIST_TEMP_DESTROY`, 按"上次同步的行"删掉该实例的条目; `syncRowWidgets` 使用前用 `XC_IsHELE` 校验宿主与控件句柄, 失效的删掉重建。映射条目数稳定在"可见行 × 控件列"。
  - **验收**: 10 万行连续滚动 60+ 次(约 5000 行), 再隐藏 / 显示控件列并继续滚动, 进程稳定、控件值仍与行数据一致, `xcgui_err.log` 无新增。

- ✅ **DataTable 单元格控件扩展: 复选框 / 可搜索下拉 / 日期 / 星级评分**(2026-12-14, DESIGN 第四节语义表 / 第八节 223/224):
  - **新增**: `CheckboxCell`(每行真实复选框)、`ComboboxCell`(触发区 + 带搜索框的弹层, sm 28 高)、`DatePickerCell`(真实月历弹层)、`RatingCell`(sm 5 星); 与既有 `SwitchCell` / `SelectCell` 同一套宿主与复用模式 —— 每可见行一个实例、滚动复用、Sync 用静默写入回填值, 用户操作回调延后一拍派发(允许回调里 `SetRows` / `Refresh` 重建表格)。
  - **配套**: `Rating.SetBackdrop` 让星星区 / 文案区 / 焦点环内芯跟随宿主底色(与 Switch / Checkbox 同口径), 悬浮 / 勾选行不再露出卡片白底; `DatePicker` 触发区文字改 `NoWrap`(窄列不再把日期折成两行); registry 的 `data-table` 依赖补 checkbox / combobox / date-picker / rating。
  - **demo**: 数据2(虚拟滚动)状态列改可搜索下拉, 新增完成(复选)/截止(日期)/评分列; 10 万行滚动复用后控件与行数据一致。
  - **验收**: 亮 / 暗两套截图核对; 勾选切换、状态下拉打开并写回、日期弹层选日、评分点选均生效; 隐藏 / 再显示列后控件重建且值正确; `go build ./...` / `go vet ./...` / `go test ./...` 全绿; 逐组件安装回归 `add data-table`(工作区替换)与 `add --all` 单独编译通过。

- ✅ **点击单元格控件后出现的系统焦点框**(2026-12-05, DESIGN 第八节 210):
  - **现象**: 点击单元格里的开关 / 下拉后, 控件外面多出一个覆盖整格的矩形蓝框, 点别处才消失。
  - **根因**: 控件宿主是项模板里的普通 Element, 默认可聚焦并画系统焦点框; 点击命中后焦点落在宿主上。
  - **修法**: 项模板 XML 的控件宿主写 `enableFocus="false" drawFocus="false"`(`mouseThrough` 保持 false 让控件收点击); 控件自身仍是 Tab 站点。
  - **验收**: 点击后单元格区域零蓝色像素, 开关仍能翻转、Tab 仍能进入控件; `go build ./...` / `go test ./...` 全绿。

- ✅ **表格行悬浮 / 勾选时开关背后的白块**(2026-12-05, DESIGN 第八节 224):
  - **现象**: 鼠标悬停表格行时, 开关四周出现一个白色矩形, 行底色只在它外面变化。
  - **根因**: `Switch` 每次绘制都用 `Card` 铺满整个元素(含焦点环内边距)防止残影, 单元格里它画在行底色之上, 把悬浮 / 勾选色盖住了。
  - **修法**: `TableCell.Backdrop` 在绘制期把该行最终底色下发给控件, `SwitchCell` 用 `SetBackdrop` 跟随; 勾选底色由 DataTable 另补一次。
  - **验收**: 悬浮行 / 勾选行逐像素比对, 开关内边距与行底色一致; `go build ./...` / `go test ./...` 全绿。

- ✅ **DataTable 单元格真实控件(XML 项模板 + 宿主 layout)**(2026-12-05, DESIGN 第四节语义表 / 第八节 223):
  - **新增**: `DataColumn.Cell` 用真实控件呈现单元格; 内置 `SwitchCell` / `SelectCell`(开关 / 下拉); `TableColumn.Cell` + 内部按列生成的 List 项模板(每列一个宿主 layout, 控件只建一次、滚动复用时按新行同步); `DataTable.SetCellValue` 写回单格并重算视图; `Switch.setCheckedSilently` 让数据刷新不播滑块动画。
  - **行为**: 控件列自动只读(双击不弹输入框), 点击由控件消费、`OnCellClick` 不再为它触发; 列显隐 / 换序走既有的 `SetColumns` 重建路径, 模板与控件一起重建。自绘版开关 / 下拉(`PaintSwitchCell` / `PaintSelectCell`)不再保留 —— 交互一律走控件; 徽章 / 图标文字继续用绘制助手。
  - **demo**: 数据页状态列改真实下拉、启用列改真实开关; 优先级列保留自绘 + 固定选项菜单做对照。
  - **验收**: 点击开关 / 下拉可交互且回调里重建表格不崩; 列隐藏/显示、排序、翻页、虚表(300 行)后控件与行数据一致; `go build ./...` / `go test ./...` / 逐组件安装编译(data-table 闭包 + `add --all`)全绿。

- ✅ **DataTable 单元格增强(按值上色 / 单元格控件助手)**(2026-12-04):
  - **新增**: `DataColumn.TextColor` 按值给普通列上色(取色发生在原生单元格模板创建 / 滚动复用时); `OnCellClick` 不再要求 `WithDataTableSelection`(非勾选模式也上报单元格点击); 新文件 `datatablecell.go` 提供 `PaintBadgeCell` / `PaintIconTextCell` 两个只读绘制助手, registry 的 data-table 闭包已补登该文件。
  - **demo**: 数据页状态列改为下拉框外观(单击弹固定选项菜单)、新增"启用"开关列(点击翻转)。
  - **验收**: 开关列点击可翻转, 状态列弹选项菜单; `go build ./...` / `go test ./...` 全绿。

- ✅ **虚线按钮暗色下的悬停边框不再亮成白线**(2026-12-03, DESIGN 第四节语义表 / 第八节 221):
  - **现象**: 暗色主题里鼠标停在虚线按钮上, 整圈虚线从暗灰突然变成接近纯白(比同屏文字还抢眼), 不像 shadcn 的 hover 观感。
  - **根因**: 悬停边框用的是主题**主色**, 而暗色主题的主色是近白 `#e5e5e5`(shadcn 里 primary 就是白) —— 静止态是 input 15% 白(约 `#3a3a3a`), 一悬停直接跳到最亮档。亮色主题的主色是近黑, 所以那边看不出问题。
  - **修法**: 悬停强调色按主色的**彩度**分流(`colorSpread`) —— 自定义彩色主色(如绿/蓝)照 antd 语义转主色; 默认黑白主色(亮色近黑 / 暗色近白)转 **ring 档**(亮色 `#a3a3a3` / 暗色 `#737373`), 只保留"比静止态更醒目"的克制强调。文字**不再**跟着转主色(边框已经提亮, 文字再变会像整块在发光), 与 shadcn outline 的 hover 口径一致。
  - **验收**: 暗色 demo 逐区域扫描: 静止态虚线仍在 `#42` 附近(input 15% 白, 与 outline 同档), 悬停态落在 `#737373` 档而不是 `#e5e5e5`; 自定义绿色主色(`#22c55e`)时悬停虚线实测就是 `#22c55e`(静止态仍是中性灰); `go build ./...` / `go test ./...` 全绿。

- ✅ **修复悬浮按钮按下时图标与文字没跟壳体一起下沉**(2026-12-03, DESIGN 第八节 88):
  - **现象**: 按住方形的悬浮按钮(图标 + 文字)时, 壳体下沉了, 图标和文字却像卡在半路 —— 150% DPI 下尤其明显。
  - **根因**: FloatButton 的 `onPaint` 把**已下移**的视觉矩形直接传给内容排版。`active:translate-y-px` 的 1 逻辑像素在 150% 下是 1.5 物理, 壳体的下移量被取整成 1 或 2 物理像素, 而图标盒 / 文字排版各自取整的相位不同 —— 与 Button 当年踩的是同一个坑(见 88), 只是没走同一套口径。
  - **修法**: 与 Button 统一:内容按**未按下**的矩形排版, 按下时先用 `shellPressShift` 量出壳体的实际物理位移 `N`, 图标用 `IconRotatedOffset(..., dy=N)`、文字用 `TextF` 加 `N/scale` 逻辑偏移。
  - **验收**: 150% DPI(系统 144 DPI)探针按住按钮后 `PrintWindow` 抓图, 逐区域平移匹配: 壳体左右边框、加号图标、文字"新建"的垂直位移**全部为 2 物理像素**(匹配误差 0), 三者完全同步。`go build ./...` / `go vet ./components` / `go test ./...` 全绿。

- ✅ **修复虚线按钮的虚线粗细不匀 + 悬浮按钮投影上少下多**(2026-12-03, DESIGN 第八节 221):
  - **现象**: 虚线按钮放大看, 同一条边框上有的虚线段粗、有的细 —— 直边那几段是实心的一整行像素, 圆角段明显更细更淡; 悬浮按钮(FloatButton)的投影只往下堆, 上方几乎看不到柔光, 看着像"下面多、上面少"。
  - **根因**: ① 虚线是逐段 `DrawLineF` 描边(线宽 2 居中在元素边界), 外半圈被元素裁剪掉, 直边的剩余覆盖恰好对齐整行像素(实心)、圆弧上的覆盖跨像素被抗锯齿摊薄, 加上每小段独立描边在端点接缝重复合成, 于是同一条虚线粗细深浅不一; ② 投影原本 3 层、顶部外扩 = `d-1` 且整体下移 1px, 最内层恰好贴边不外溢 → 顶部只有 2px 层次、底部 4px。
  - **修法**: ① 虚线改为"每段沿轮廓内法向展开成 1px 窄带, 所有段放进同一条 D2D 几何一次 `FillGeometry`"(`buttonDashBand` + `fillPolygonsSmooth`), 宽度只由几何决定, 直边/圆角处处一致、重叠处只合成一次; D2D 不可用时仍回落逐段描边。节拍段数改为向上取整后均分步长, 首尾不留碎点(`buttonDashIntervals`)。② 投影改 4 层、alpha 内深外淡(12/10/8/6), 顶部也有 3px 渐变, 只保留下移 1px 的落地感。
  - **验收**: 100% DPI 探针 `PrintWindow` 抓图 + 逐列像素扫描: 顶边每段都是 1 物理行的 229 灰(与主题 border 同色), 圆角段与直边同宽; 投影纵向梯度顶部 5~6 行渐淡、底部略重但两侧对称。`go build ./...` / `go vet ./components` / `go test ./...` 全绿; 逐组件安装回归: `add button` / `add input-group` / `add sidebar` 单独编译通过、`add --all` 全量编译通过(`registry.json` 给这三个闭包补登 `d2dfill.go`)。

- ✅ **借鉴 Ant Design: 虚线按钮 + 悬浮按钮(FloatButton / FloatButtonGroup)**(2026-12-02, DESIGN 第八节 220/221):
  - **Button**: 新增 `ButtonDashed` 变体(第 7 个变体, 桌面扩展): 透明底 + 1px 虚线边框, 悬停边框与文字转主色(antd 的 colorPrimaryHover)、底色换 bg-muted, 禁用与 outline 同一套 50% 口径; 虚线沿圆角轮廓采样后自己切段画(drawx 没有虚线样式, 见 221), 节拍 4 实 / 3 空。
  - **FloatButton(新组件, registry key `float-button`)**: 带投影的圆形/方形悬浮动作钮, `FloatButtonDefault` / `FloatButtonPrimary` 两类型; 方形可带图标 + 文字并按内容量宽(圆形忽略文字, 同 antd); 右上角数字徽标(>99 显示 99+)或圆点、悬停提示气泡、禁用、点击回调; 投影是三层外扩的半透明黑, 按下整体下沉 1px, 键盘焦点环画在按钮外侧; `PinTo(父级, 角落, dx, dy)` 贴住窗口或自绘容器的角, 父级尺寸变化时自动重贴。
  - **FloatButtonGroup**: `NewFloatButtonGroup` + `AddItem` 组成动作钮组; 触发方式 `FloatButtonTriggerClick`(默认)/ `Hover` / `None`(静态堆叠), placement 支持上/下/左/右; 展开时条目从触发钮一侧滑出并淡入(150ms, 复用 `xui.Presence`), 触发图标同步旋转 45°(+ → ×); 收起语义同 antd: 点组内条目只执行动作、不收起, 点击模式点触发钮或组外任意位置收起(宿主窗口 WindProc 旁听, 不吞点击), 悬停模式在指针离开「触发钮 + 全部条目」并集 120ms 后收起。
  - **修复**: 组收起后原地残留一条黑色圆弧残影 —— 过渡宿主原是触发钮, `Presence` 只重绘宿主, 条目滑走腾出的旧像素没人擦; 改为以**父容器**为过渡宿主(每帧刷父级擦旧位置), 收起末帧隐藏条目后再补刷一次父级。
  - **验收**: demo 基础1 新增虚线按钮一行与「悬浮按钮」卡片(类型/形状/文字/徽标陈列 + PinTo 预览区); `PrintWindow`(DPI 感知探针)核验: 虚线 4px 实 / 3px 空、圆角连续、亮暗两套配色与悬停主色正确; 预览区右下角的 FAB 与组触发钮贴角(16px 内缩), 窗口拉宽后仍贴右下角; 悬停组触发钮后 3 个条目完整向上展开、图标变 ×, 指针移开自动收起; 点条目只执行动作、组保持展开(同 antd), 点击模式点触发钮或组外收起; 悬停 FAB 弹出「回到顶部」气泡。`go build ./...` / `go vet ./...` / `go test ./...` 全绿; 逐组件安装回归: `add float-button` 单独编译通过、`add --all` 全量编译通过。`registry.json` 只加组件条目, `runtime` / `cliChange` 未动。

- ✅ **修复 DataTable 右键与空白处拖动留下的"点不掉"高亮行**(2026-11-30, DESIGN 第八节 219):
  - **现象**: 勾选模式右键表格里的一行, 该行亮成选中底色(复选框未勾); 之后左键点其它行、翻页都不消失, 只有点表格空白处才清掉。在最后一行下方空白处按下左键往上拖过几行, 松手后同样留下几行高亮。
  - **根因**: 行底色除勾选集合外还有第二个来源 —— 原生 List 的 `List_Item_State_Select`(`table.go` 的 `onDrawItem` 铺 `Muted`)。该选中状态不只来自左键: 右键按下会选中命中行, 空白处按下会起拖动框选, 键盘导航也会挪它; 而勾选模式把行内 `LButtonDown` 吞了(见 170), 点其它行到不了原生, 选中状态就留在原地。
  - **修法**: ① 勾选模式置 `Table.noSelectBk`, `onDrawItem` 不画原生选中底色, 行底色只来自勾选集合(非勾选模式仍用它表示"刚点过的行"); ② 表格注册 `AddEvent_RButtonDown` 一律吞掉, 右键不再改选中行、也不再顺带发一次行点击; ③ `LButtonDown` 命中测试失败(空白处)时勾选模式也吞掉, 原生不从空白处起框选。
  - **验收**: 探针(150% DPI)实测右键第 5 行后全表无 `(245,245,245)` 底色, 左键点第 6 行、翻到第 3 页仍无高亮; 第 3 页(4 行)从空白处拖到第 1 行松手, 四行全 `(255,255,255)`; 点勾选框后该行 `(245,245,245)`、悬停行 `(250,250,250)`, 勾选/悬停/全选/翻页均正常。`go build ./...` / `go test ./...` 全绿; `registry.json` 的 `runtime` / `cliChange` 未动。

- ✅ **v0.15.0 发布(2026-11-17)**: 自 v0.14.0 以来组件特性核查收官(63 个可核查组件全部核查, Q5~Q8 拍板项与第二十一批 C4 全部落地),跨 20+ 个组件补齐 base-nova 语义与 API; 组件/API 变更走 minor,**无破坏性变更**(默认视觉 / 交互口径有若干调整,逐条见 Release notes)。本周期 CLI 未改,`cliChange` 保持 v0.14.0,`runtime` 抬到 v0.15.0。
  - **顺序**: 组件与文档提交(`e2b867b`)→ 版本示例 + `fallbackXuiVersion` 提交(`e734775`)→ 轻量 tag `v0.15.0`(指向 `e734775`)→ `runtime` 抬到 v0.15.0(`1e9cc4f`,tag 之后);`cliChange` 未动。
  - **推送**: `git push origin main v0.15.0` 四个远端全部成功(GitHub / Gitee / GitCode / cnb.cool)。数据源是 main,推送当刻新组件与设计文档即对用户生效,不等 tag。
  - **Release**: https://github.com/twgh/xui/releases/tag/v0.15.0 , 名称 `v0.15.0 — 组件核查收官 / 交互与图表语义补齐 / Card 图片槽`;name/body 从 `.verify/v0.15.0.name.txt` / `.verify/v0.15.0.md` 以 UTF-8 读入后 POST,线上逐字校验一致(3423 字符),`draft=false / prerelease=false`。
  - **下限回归**: 临时项目 `go mod edit -require=github.com/twgh/xui@v0.15.0` → 本地 registry `add --all --no-install` → `go mod tidy && go build -mod=mod ./ui` 通过(goproxy.cn 拉新 tag 报 stream INTERNAL_ERROR,改用 `GOPROXY=direct GOSUMDB=off GOWORK=off`)。
  - **CI**: push 后 `1e9cc4f` 的 CI run success。
  - **线上校验**: GitHub `main` = `1e9cc4f`,`registry.json` 为 `runtime=v0.15.0 / cliChange=v0.14.0`;README 两处版本示例与 `fallbackXuiVersion` 已指向 v0.15.0;tag `refs/tags/v0.15.0` = `e734775`。

- ✅ **组件特性核查第二十一批: Card 图片槽(直角 + 自适应高)**(2026-11-17, 依据 [COMPONENT-AUDIT.md](COMPONENT-AUDIT.md) 第五节 Q4 / 3.3 C4):
  - **Card(C4)**: 新增 `Card.Image(path)` / `Card.ImageData(img)`: 卡片直接子项的通栏图片槽, 宽铺满卡片、直角(按 Q4 决定不做圆角裁剪), 高度 = 当前卡宽 × 图片高/宽; 宽度变化时排队一轮消息回写固定高度(与 AspectRatio 同款去重/防重入), 卡片 Auto 高度随之自撑; 加载失败返回 nil。放在 `ContentStack` 之前即在内容上方。
  - **验收**: 探针实测(2:1 图片, 卡宽 400→560): 槽尺寸 400×200 → 560×280, `ImageData` 槽高 150, 失败路径返回 nil; `PrintWindow` 截图确认图片铺满卡宽、四角为直角、标题在图片下方。`go build ./...` / `go vet ./...` / `go test ./...` 全绿; 新增 API 不改现有卡片行为; 圆角裁剪仍记在 DESIGN 第七节能力边界(与 Avatar 的 CPU 蒙版方案差异已写明)。`registry.json` 的 `runtime` / `cliChange` 未动。

- ✅ **组件特性核查第二十批: Menu 打开否决/条目高亮与 MessageScroller 交互信号停跟随**(2026-11-17, 依据 [COMPONENT-AUDIT.md](COMPONENT-AUDIT.md) 第五节 Q8-2 / Q8-5):
  - **Menu(CM3)**: `Menu.OnOpenChangeVeto(func(open bool) bool)` 与 `ContextMenu.OnOpenChangeVeto` —— 弹层出现前询问, 返回 false 取消本次弹出(否决在 build 之前, 不留游离原生菜单); 原生菜单的关闭由系统完成、无法拦截, 所以只询问 open=true。
  - **Menu(CM3)**: `OnItemHighlighted(func(text string))` —— 从原生菜单绘制回调的 Stay 状态观测热条目, 鼠标悬停与键盘导航都触发; 离开全部条目时延迟一轮消息确认没有下一条接棒, 再回调空串。
  - **Menu(CM3)**: `WithMenuLoopFocus` 不做 —— 原生菜单不暴露键盘循环开关, 记入 DESIGN 差异表(能力边界)。
  - **MessageScroller(MSC1)**: 非滚动交互算用户接管 —— 窗口级 `LButtonUp` 命中容器子树(选择文本 / 链接 / 按钮)或容器内焦点按 ↑↓ / Home / End / PageUp / PageDown / 空格时调 `noteUserScroll(false)`, 立即取消跟随; 事件在组件销毁时摘除。
  - **验收**: `go build ./...` / `go vet ./...` / `go test ./...` 全绿; MSC1 只改交互后的跟随状态, 默认滚动落点不变; demo 无需改动。`registry.json` 的 `runtime` / `cliChange` 未动。

- ✅ **组件特性核查第十九批: Marker 纵向布局 / Drawer 抓手开关**(2026-11-17, 依据 [COMPONENT-AUDIT.md](COMPONENT-AUDIT.md) 第五节 Q8 剩余可直接排期项):
  - **Marker(MK1)**: 新增 `WithMarkerVertical(bool)`: 根改竖排、图标在上, 图标与文字水平居中(间距仍 8); 文字改按量宽居中, 不再铺满截断, 对应上游 flex-col 的 With Icon 形态。
  - **Drawer(DR4)**: 新增 `WithDrawerSwipeHandle(bool)`(默认 true): 控制底部抽屉顶部抓手是否显示; 关掉后仍可点遮罩 / ESC 关闭, 只是没有拖拽关闭入口。
  - **验收**: `go build ./...` / `go vet ./...` / `go test ./...` 全绿; 两项默认行为不变(抓手默认显示、Marker 默认横排), demo 无需改动。`registry.json` 的 `runtime` / `cliChange` 未动。

- ✅ **组件特性核查第十八批: Spinner 换图标 / Marker 流式微光 / MessageScroller 前置保位开关与浮动按钮样式**(2026-11-17, 依据 [COMPONENT-AUDIT.md](COMPONENT-AUDIT.md) 第五节 Q8 剩余可直接排期项):
  - **Spinner(SP1)**: 新增 `WithSpinnerIcon(path)`, 换掉默认的 Loader2(16px lucide path); 旋转仍由 `xui.Spin` 驱动, 颜色/尺寸选项不变。
  - **Marker(MK2)**: 新增 `WithMarkerShimmer(bool)`, `Content(text)` 返回的文本走流式"微光扫过"(`chatText.SetShimmer`), 用于进行中状态。
  - **MessageScroller(MSC2)**: 新增 `WithMessageScrollerPreserveOnPrepend(bool)`(默认 true = 现有行为); 关闭后前置历史不再保位, 走追加口径(新锚点顶到视口顶部 / 贴底跟随滚到末尾)。
  - **MessageScroller(MSC3)**: 新增 `WithMessageScrollerButtonStyle(variant, size)`(默认 `ButtonOutline` + `ButtonSizeIconSm`); 浮动按钮边长按尺寸档的方形宽取(非方形档按高兜底), 滑入/滑出位置同步, 图标仍居中。
  - **验收**: `go build ./...` / `go vet ./...` / `go test ./...` 全绿。四项默认值都保持原行为, demo 无需改动; 新增选项沿用现有运行时路径(Spin / SetShimmer / Presence), 不新增定时器。`registry.json` 的 `runtime` / `cliChange` 未动。

- ✅ **修复 AutoWrap 标签改文案长高后不重绘, 下方内容留下重影**(2026-11-17):
  - **现象**: 表单6 问卷在自由输入框填文字后走到最后一步点 "Save plan", 提交状态文案变长折成多行; 鼠标移入下方说明区时出现两段说明文字交错、重置按钮与说明重叠。
  - **根因**: `Label.reflowAutoWrap` 折行高度变化后只调 `reflowAfterTextHeight` 逐级重排, 没有重绘 —— 状态标签长高把重置按钮与说明文字整体下移, 旧位置的文字像素不会被自动擦除; 鼠标移入触发局部重绘时新旧两行叠在一起(与 DESIGN 第八节 204 的"兄弟平移必须整窗重绘"同一类)。
  - **修法**: `reflowAutoWrap` 写回新高度并逐级 `AdjustLayout` 之后, 对宿主窗口整窗重绘一次(同 Alert / Field 错误区的量高口径); DESIGN-PITFALLS 204 补记 AutoWrap 这一情形。
  - **验收**: 临时把提交状态文案加长到 3 行, 提交后重置按钮/说明文字正常下移, 鼠标移入说明区无残影; 临时改动已还原。`go build ./...` / `go vet ./...` / `go test ./...` 全绿。

- ✅ **组件特性核查第十七批: Message 页眉固定 start / Questionnaire 自定义校验与输入框可见 label**(2026-11-17, 依据 [COMPONENT-AUDIT.md](COMPONENT-AUDIT.md) 第五节 Q8-3 / Q8-4):
  - **Message(MSG2)**: 页眉从"随 align 右对齐"改为**恒 start 对齐**(上游 header "stays aligned to start regardless of align"): `newMessageMetaRow` 的 `alignEnd` 对 header 恒传 false, 与页脚解耦; 头像槽缩进不变, end 消息的页眉文字从内容列左缘起排, 页脚仍随消息侧。
  - **Questionnaire(QN1)**: 新增 `WithQuestionnaireValidate(func(item QuestionnaireItem, answers map[string][]string) string)`: 内置必填检查通过后执行(被显式跳过的题与禁用题不跑), 返回非空文案即视为该题未通过并显示这段错误; 文案随答案变化时同步更新错误标签并重排。
  - **Questionnaire(QN2)**: `QuestionnaireInput.Label` 在自由输入框上方渲染可见标签(medium 字重, 空串不占布局), 对应官方"placeholder is not a label"。
  - **验收**: `go build ./...` / `go vet ./...` / `go test ./...` 全绿; message / questionnaire 逐组件安装 + `go build ./ui` 通过(workspace replace)。demo 表单6 的问卷补 "Another answer" 可见 label 与 "signals 至少选两项" 自定义校验; PrintWindow 抓图核对 —— 对话页 end 消息页眉在左侧、气泡与页脚仍在右侧; 表单6 自由输入上方标签正常; 第 2 题只选 Progress 时按 Enter 被拦下, 四个选项行红边、红色文案 "Pick at least two signals, or skip this question." 显示且动作行未被遮挡。`registry.json` 的 `runtime` / `cliChange` 未动。

- ✅ **修复: Chart 平滑折线的峰值附近有"膝点"、放大后能看出直线段拼接**(2026-11-17, 用户反馈, DESIGN 第八节 159):
  - **现象**: `WithChartCurve` 的折线在峰谷附近先陡后折, 像被掰了一下; 图表拉宽后整条曲线由可见的短直线段拼成。
  - **根因**: ① Catmull-Rom 的极值点切线取相邻两点割线平均, 峰顶切线不归零, 曲线进峰/出峰斜率突变; ② 每段固定采样 12 点, 段宽 100+ 逻辑像素时弦长约 9px, 放大或高 DPI 下棱角明显。加密采样后又暴露出第三处: 2px 宽、1.5px 一采样的短线段用 `DrawLineF` 逐段描边, 相邻段的端帽在斜线上互相覆盖, 边缘呈贝壳状起伏(放大看"凹凸不平")。
  - **修法**: 平滑改为单调三次 Hermite(d3.curveMonotoneX 同口径): 极值点切线钉成 0、其余切线按 Fritsch-Carlson 限幅(不过冲), 采样数按弦长自适应(约 1.5 逻辑像素一点, 8~512 点/段); 描边不再逐段 `DrawLineF`, 改为把曲线转成"描边带"多边形(左右各偏移半个线宽)交给 `fillPolygonSmooth` 一次抗锯齿填充(GDI 回落仍逐段描边); 面积填充与描线共用同一组点。
  - **验收**: `go build ./...` / `go test ./components -run TestChart` 全绿(测试校验首尾落点、x 单调、不过冲与描边带偏移); demo 图表页折线图 6x 放大核对 —— 2月峰值圆滑对称、无膝点, 下降段边缘连续无贝壳状起伏; 数据点仍精确落在曲线上。

- ✅ **组件特性核查第十六批: Chart 提示卡指示条 / 标题格式化 / 图例置顶**(2026-11-17, 依据 [COMPONENT-AUDIT.md](COMPONENT-AUDIT.md) 第五节 Q8-1):
  - **Chart(CH1)**: 提示卡每行色块可选样式 `WithChartTooltipIndicator` / `SetTooltipIndicator`(`ChartIndicatorDot` 圆点默认 / `ChartIndicatorLine` 整行高竖条 / `ChartIndicatorDashed` 3px 实段 + 3px 空档虚线)与 `WithChartTooltipHideIndicator` / `SetTooltipHideIndicator`; 色块宽度参与提示卡量宽, 隐藏时文字左移贴内边距。
  - **Chart(CH2)**: `WithChartTooltipLabelFormat` / `SetTooltipLabelFormat`(对应 `labelFormatter`, 入参分类名)与 `WithChartTooltipHideLabel` / `SetTooltipHideLabel`; 隐藏标题时提示卡高度不再保留标题行与行间距。
  - **Chart(CH3)**: `WithChartLegendTop()` / `SetLegendTop(bool)`(对应 `ChartLegendContent.verticalAlign="top"`): 图例行画在内容区顶部, 绘图区上沿扣除图例高度; 默认仍是底部居中、只缩底边。极坐标 / 横向柱 / 直角坐标三种布局共用同一上沿。
  - **验收**: `go build ./...` / `go vet ./components` / `go test ./...` 全绿; demo 图表页改为柱状图图例置顶、折线图用竖线色块 + 标题追加" 访问量", 亮暗两套主题 PrintWindow 抓图核对 —— 顶部图例在绘图区上方且底部图例的堆叠柱不受影响, 折线图悬停提示卡标题为"3月 访问量"、两行均为竖条色块, 暗色下卡片底色/边框/文字正常。`registry.json` 的 `runtime` / `cliChange` 未动。

- ✅ **组件特性核查第十五批: Sidebar 菜单按钮内容槽 / Resizable 折叠与面板级禁用**(2026-11-17, 依据 [COMPONENT-AUDIT.md](COMPONENT-AUDIT.md) 第五节 Q6-2 / Q6-4):
  - **Sidebar(SB2)**: `SidebarMenuButton.Content()` 返回自定义内容槽(横向布局、子项垂直居中、间距 8), 替代默认图标 + 文字, 用于团队切换器 / 用户卡(头像 + 两行文字 + 尾部图标); 内容槽占按钮内边距盒(四周 8, SizeLg 可用高 32), 点内容任意位置等同点整行(原生按钮截获子元素事件); 徽章 / 动作 / 子菜单 chevron 仍画在内容之上; 图标栏形态内容整体隐藏、回落居中图标。有内容槽的行, 悬停改由宿主窗口坐标命中 —— 内容子元素会挡住原生按钮的 hover, 不兜底时只有鼠标落在行内空白处才亮。
  - **Resizable(RS1)**: 面板级 `WithResizableCollapsible()` / `WithResizableCollapsedSize(percent)` 与 `SetCollapsible` / `SetCollapsedSize` / `SetCollapsed` / `Collapse` / `Expand` / `Collapsed()`; 分隔条聚焦后 Enter 折叠/展开相邻面板(优先前一个, 不可折叠时看后一个), 折叠尺寸默认跟随 min、显式 0 合法; 折叠释放的份额按比例分给其它面板, 展开恢复折叠前百分比(不低于 min); 折叠态拖出/方向键先恢复再调整, 双击复位前先展开相邻折叠面板。
  - **Resizable(RS4)**: 面板级 `WithResizablePanelDisabled()` / `SetDisabled` / `Disabled()` 与分隔条级 `WithResizableHandleDisabled()` / `SetDisabled` / `Disabled()`; 相邻任一面板禁用 → 该分隔条不可拖/不可聚焦/不画抓手与焦点环, 双击与 Enter 一起失效; 与组级 `SetDisabled` 叠加。
  - **修法要点**: 折叠/展开用 `pinResizableSize` 把折叠面板钉在目标百分比、差额按比例分摊(直接归一化会把折叠期间被抬大的其它面板一起缩放, 恢复不到原值); 显式 `collapsedSize=0` 与"未配置"用独立标记区分, 否则 0 会被当成未配置回落到 min; 内容槽在按钮尺寸事件里按内边距盒重排并触发自身布局, 自定义 Label 需 `xui.ItemFill` 声明宽度(否则宽 0 不显示)。
  - **验收**: `go build ./...` / `go vet ./...` / `go test ./...` 全绿, 新增 Resizable 纯计算单测(pin / 折叠展开 / 折叠尺寸默认值 / Enter 切换 / 叠加禁用); demo 视觉核对 —— 侧栏头部团队切换器展开态显示头像 + 两行文字 + 尾部 chevron、图标栏折叠态只剩居中图标; Resizable 左面板折叠后宽度归零、分隔线贴分组边缘且抓手隐藏, 面板级禁用的分隔条无抓手、启用分隔条有抓手; `registry.json` 的 `runtime` / `cliChange` 未动。

- ✅ **组件特性核查收口: Q6 / Q7 拍板 + 第十四批落地(Empty Header 最大宽 / InputOTP readOnly)**(2026-11-17, 依据 [COMPONENT-AUDIT.md](COMPONENT-AUDIT.md) 第五节 Q6 / Q7):
  - **Q6 拍板**: SB2(Sidebar 菜单按钮内容槽)与 RS1 / RS4(Resizable collapsible / 单栏锁定)排期下一批; CL2(任意挂载)、BC3(链接进 Tab 链)、NM2(嵌套子菜单)、RS2(preserve-pixel-size)不做; MB2 / MB3(Menubar 完整几何)、SB3(分组折叠)暂缓; HC2 等与 CL4 等维持原决定。
  - **Q7 拍板**: CR1 / CR3(Carousel 多页同屏与页对齐)不做默认变更(单页铺满是默认口径); NS2 / NS3(NativeSelect 分组 / 值文本分离)不做, 保持原生弹层 + 字符串语义, 富条目继续由 Select 承担; IT2 / IT3(Item 内建 image/avatar 媒体态、整行链接焦点)不做(媒体用 `Media()` 挂 Avatar/图片; 整行链接会改 Tab 顺序, 用子按钮); EM2 / OTP1 本批落地。
  - **Empty(EM2)**: Header 增加 `max-w-[384px]` 等价钳制 —— 容器可用宽(减左右 p-6)超过 384 时锁成 384 并由 Body 水平居中, 更窄时保持整宽; 量宽挂在 Body 尺寸事件上并排到下一轮消息(`app.AfterFunc`), 避免在布局趟内改子项宽度重入。
  - **Input OTP(OTP1)**: 新增 `WithInputOTPReadOnly()` / `SetReadOnly(bool)` / `ReadOnly()`; 原生 `EnableReadOnly` + `onChar` / Backspace / Delete / Ctrl+V 拦截双保险, 只读时格子仍可聚焦、可选中复制、在 Tab 链里, 程序化 `SetValue` / `Clear` 仍生效; 与 `SetDisabled` 独立组合。demo 表单1 增加一行预填 `240815` 的只读示例。
  - **验收**: `go build ./...` / `go vet ./...` / `go test ./...` 全绿; demo 视觉核对 —— 表单1 只读验证码显示预填 `240815`、6 格分两组、样式与正常态一致(未置灰), 旁边禁用 / 校验示例不受影响; Empty 用 900 宽探针核对 —— 长描述折行收在 384 居中, 不再铺满整卡(探针已删除)。`registry.json` 的 `runtime` / `cliChange` 未动。

- ✅ **修复: 暗色主题下禁用的下拉框 / 取色器触发区是一块发亮的灰饼**(2026-11-17, 用户反馈):
  - **现象**: 暗色下 NativeSelect 禁用态触发区是整块亮灰色、文字仍是全亮白, 看起来像"高亮"而不是禁用; ComboSearch 与 ColorPicker 的禁用触发区同样偏亮。
  - **根因**: 三处禁用分支都用 `t.Input.WithAlpha(128)` 近似 `bg-input/50`。暗色 `Input` 令牌本身是"白 15% 半透明", 用 WithAlpha **覆盖**成 50% 等于把白色拉到 50%, 叠在卡片上就是亮灰饼; 且文字/箭头没跟随组级 50% 淡出, 对比更强(同 DESIGN 第八节 61 记录过的禁用合成坑)。
  - **修法**: 按"整组半透明"口径统一三处 —— 底色保持 `Card`(不透明底乘 50% 仍等于卡片色), 边框用 `t.Input.ScaleAlpha(0.5)`; 文字/占位符/箭头用 `Mix(t.Card, 0.5)` 预混(原生文字不再叠 alpha)。亮色禁用底色由 `#f2f2f2` 回到卡片白, 与上游 `bg-transparent + opacity-50` 一致。
  - **验收**: 暗色 demo(表单2)禁用行底色 = 卡片 `#171717`、文字约 `#8a8a8a`、边框/箭头同档淡化; 亮色为卡片白 + 淡字/淡边; 禁用行点箭头仍不弹层; `go build ./...` / `go vet ./...` / `go test ./...` 全绿。

- ✅ **组件特性核查第十三批: Carousel 页码指示 / Item xs 尺寸档 / NativeSelect 整体禁用**(2026-11-17, 依据 [COMPONENT-AUDIT.md](COMPONENT-AUDIT.md) 3.10 的可直接排期清单):
  - **Carousel(CR2)**: 新增 `Carousel.Dots(hParent, opts...)`, 返回自绘 `CarouselDots` 页码指示行 —— 每页一个 6px 圆点(间距 6、行默认 10 高, `WithCarouselDotsSize/Gap/Height` 可改), 当前页取 `Foreground`、其余取 `Border`; 页过渡落定与页数变化自动重绘; 纯展示(鼠标穿透、不聚焦、不进 Tab)。demo 基础3 原来内联拼的 dots 改为调这个方法。
  - **Item(IT1)**: 新增 `ItemSizeXs`(gap 8 / px 10 / py 8, Content 内间距 0); default / sm / xs 的 gap、padX、padY、contentGap、媒体块边长统一抽成 `itemMetrics` 按档查表。新增 `Item.MediaSize()`(xs 24, 其余 32)与 `WithItemMediaSize(px)`, 让 icon 媒体底板随档位缩小; 媒体内图标按元素实际尺寸居中。
  - **NativeSelect(NS1)**: 新增 `WithNativeSelectDisabled()` 与 `NativeSelect.SetDisabled(bool)` / `Disabled()`; 走 `SetFieldState` 同一条禁用路径(置灰 + 不聚焦 + 不进 Tab), 原生弹层打不开。demo 表单2 增加一行禁用示例。
  - **验收**: `go build ./...` / `go vet ./...` / `go test ./...` 全绿; carousel / item / native-select 逐组件单独安装后 `go build ./ui` 通过; demo 视觉核对 —— 基础3 轮播下方 4 个圆点水平居中、当前页深色, 点两次"下一张"后第三个圆点变深色; 基础4 xs 行媒体底板 24、标题 14 / 说明 12、左右内边距 10; 表单2 禁用行底色 `bg-input/50`、文字保持原色, 点箭头不弹层(同位置点启用行会弹出作对照)。

- ✅ **组件特性核查第十二批: Carousel / Aspect Ratio / Kbd / Empty / Item / Native Select / Input OTP(只核查, 未改源码)**(2026-11-17, 依据 [COMPONENT-AUDIT.md](COMPONENT-AUDIT.md) 的 3.10 与 Q7):
  - **核查范围**: #45~#51 按台账顺序逐条比对 base-nova 文档 / 本地 `carousel.tsx` `kbd.tsx` `native-select.tsx` `input-otp.tsx` 与 xui 对应源码;逐组件结论(官方页 / 已具备 / 未实现但可实现 / 明确不做)写进台账 3.10, 顶部总表与 HANDOFF 待办指针同步到 #52 Spinner。
  - **可直接排期**: CR2(Carousel 页码指示, `Index()` / `SlideCount()` / `OnChange` 已具备, 加自绘圆点行)、IT1(Item xs 尺寸档, 几何按档查表)、NS1(NativeSelect 整体禁用, 加 `WithNativeSelectDisabled()` / `SetDisabled()` 与置灰)。三项本批未落地, 按固定流程排期。
  - **待拍板(Q7)**: CR1 / CR3(Carousel 多页同屏与页对齐, 改页宽 / 步进 / 循环位移公式)、NS2 / NS3(NativeSelect 分组标题 / 选项禁用 / `value` 与文本分离, 要换 `[]NativeSelectItem` 并兼容 `[]string`;原生弹层对分组标题支持有限, 富条目本就分工给 Select)、IT2 / IT3(Item image / avatar 媒体态与整行链接焦点, 后者改 Tab 顺序)、EM2(Empty Header 最大宽 384 的窄容器口径)、OTP1(InputOTP readOnly, 本地参照实现有示例;拦改写但保留焦点与选中复制)。
  - **已覆盖 / 不涉及**: AspectRatio 唯一 prop `ratio` 已完整覆盖;InputOTP 文档示例里的格数 / 过滤 / 分隔符 / 禁用 / 受控 / 校验 / 粘贴 / 完成回调均已覆盖, 额外 props(textAlign / pasteTransformer)列为暂缓;跨格选择、圆角裁剪、DOM `render` / `data-*` 与 RTL 记为能力边界或范围外, 不计入可实现项。
  - **验收**: 本批只改台账 / HANDOFF / CHANGELOG 三份内部文档, 未动组件源码与 `registry.json`; `go test ./...` 全绿(基线, 五个包均通过)。

- ✅ **修复: `WithCalendarCellSize` 只放大了字, 格子/宽高没变**(2026-11-16, 用户反馈):
  - **现象**: 日历配 `WithCalendarCellSize(36)` 后, 字号/内边距明显变大, 但格子宽度与整卡宽高跟默认 28 时一样, 看着像"只放大了字"。
  - **根因**: `calMetricsFor` 里格子宽一直是"按元素可用宽度均分"算出来的, `cellPx` 只进了缩放比 `s`(影响内边距/标题/星期行/字号), 从没影响格子本身。而演示卡片又把宽度锁在包级 `CalWidth()`(212, 不知道元素自己配了多大格子), 于是格子被压回 28、字却按 36/28 放大。
  - **修法**: ① 指定格子尺寸且**放得下**时, 格子就是 `px(--cell-size)`, 宽度只决定左右留白(内容已按 `monthsLeft` 居中); ② 放不下时**整块退回按宽度等比缩放**(不能只退回格子 —— 那又会变回"只有字变大"); ③ 新增实例方法 `Calendar.NaturalWidth()/NaturalHeight()`, 按元素自己的配置(含格子尺寸、周数列、页脚)算自然尺寸, 替代不知道配置的包级 `CalWidth()*`。demo 的两张月历卡改用 `ItemFill` + 格子 36。
  - **口径**: 格子尺寸是"定宽模式"——元素比自然宽还宽时, 多出来的宽度只会留白(网格居中); **要跟着容器宽一起长就别配格子尺寸**, 让宽度驱动(格子/字号等比放大)。demo 的三张月历卡统一成"定宽模式"(格子 36 + `NaturalWidth()`, 卡片变宽不横向拉伸), 想让日历跟着容器一起长就去掉格子尺寸。
  - **验收**: 尺寸表探针 —— width 240 / cell 36 → 退回 s=1.0 cell 28; width 309 / cell 36 → cell 36、pad 10、monthW 288; width 360 / cell 36 → 格子固定 36 + 居中(s 不跟随宽度); 7 列 300 宽 / cell 36 → cell 36。`go build ./...` / `go test ./...` 全绿。

- ✅ **修复: 通知展开过程中后排卡片是空白, 到尺寸才刷出内容**(2026-11-16, 用户逐帧查看反馈):
  - **现象**: 悬停展开通知组时, 后排两张卡在整个 180ms 过渡里只有纯色卡面, 展开到位那一刻文字才突然出现。
  - **根因**: 上一版为"折叠态不画内容"加的判据是"卡片比完整尺寸小就不画", 而过渡途中卡片本来就小, 于是整段过渡都被判成折叠态。
  - **修法**: 判据收窄成"**已经收在折叠位上的后排卡片**"(目标 scale < 1 且元素矩形正好等于折叠目标尺寸)才不画内容; 展开/收起过渡途中照常画, 内容裁在卡片边缘 —— 展开就是随卡片长大逐步露出, 收起就是跟着卡片一起被裁掉。判据仍是纯当前状态(scale + 元素矩形), 不依赖到位回调, 空白卡问题不会回来。
  - **验收**: 探针四态(折叠 / 展开 +40ms / 展开 +120ms / 到位 / 收起)`foldedSteady` 全部符合预期: 稳定折叠 true, 过渡途中与展开后 false; `go build ./...` / `go test ./...` 全绿。

- ✅ **修复: 通知展开后后排卡片变成空白卡**(2026-11-16, 用户反馈):
  - **现象**: 两条以上通知展开(或某次展开后停住)时, 后面几张卡是完整的圆角矩形但**没有任何内容**, 只剩最新那条正常。
  - **根因**: "折叠中的后排卡片不画内容"原本由一个 `hideContent` 状态位控制, 而它只在位置过渡的**到位回调**里复位。到位回调没赶上(过渡刚跑完又来一次 layout、窗口级 AdjustLayout 把元素钉回目标矩形, 或一次性过渡条目被提前回收)时, 状态位就停在 true —— 卡片已经是完整尺寸, 却仍然画成空白。
  - **修法**: 判据改成**卡片当前矩形**与完整尺寸的比较(`contentHidden()`: `cur.w < w || cur.h < h`) —— 折叠态天然为真、展开到位天然为假, 与动画状态彻底解耦; 顺带在 `moveTo` 里把"已在目标上"的分支放到"目标没变就早退"之前, 免得丢失的到位回调把 `moving` 永久卡住。
  - **验收**: 探针按 `折叠 → 展开(+60ms 中途, +600ms 到位) → 收起` 四态打印 `cur / moving / hidden`: 折叠态后排 hidden=true、展开到位后全部 hidden=false、收起重回 hidden=true; `go build ./...` / `go vet ./...` / `go test ./...` 全绿。

- ✅ **修复: 通知展开/收起无动画、暗色命令面板搜索框偏亮**(2026-11-16, 用户反馈):
  - **现象**: ① 鼠标移入通知组时卡片直接跳到展开位置(收起同理), 中间没有过渡; ② 暗色主题下命令面板的搜索框是一块明显偏亮的灰底块, 与 base-nova 的 `bg-input/30` 不符。
  - **根因**: ① 折叠/展开只做了"目标矩形计算", `layout()` 直接把元素矩形写死, 没有任何过渡; ② 暗色的 `input` 令牌是"白 15%"(alpha 38), 搜索框把令牌 `Mix` 进面板底色 —— `Mix` 连 alpha 一起插值(38 → 190), 等于画了一块 75% 不透明的浅灰; 亮色 input 不透明所以只有暗色出问题。
  - **修法**: ① 卡片位置改走 `xui.PresenceOnce` 的 180ms 矩形过渡(每次交互都用新键, 中途反向从当前矩形接着走; 目标没变时不重启), 窗口缩放仍走"立即落位"的 `layoutEx(false)` 以免跟手时追不上; 过渡途中与折叠态的后排卡片 `hideContent` 不画内容(元素比完整卡片小时文字会被挤压), 到位后才画。② 搜索框底色/描边改成 `t.Input.ScaleAlpha(0.3)`(不透明度叠加, 暗色 = 15% × 30% = 4.5% 白), 不再预混进底色。
  - **附带**: 新增 `WithDatePickerCellSize(px)` —— 弹层内月历的格子边长(默认 28), 弹层宽高、月历、字号一起放大(单月 36 → 273×330, 范围模式 545×330); 之前弹层尺寸写死按默认格子反算, 用户无法放大 DatePicker 里的月历。demo 表单4 新增「放大的日期框弹层」卡。
  - **验收**: `go build ./...` / `go vet ./...` / `go test ./...` 全绿; 暗色 demo(导航1)截图核对搜索框已是"几乎与面板同色、只深一点的圆角块"(不再是浅灰块); 尺寸换算探针: cell 28/36/42 → 单月 212×256 / 273×330 / 318×384。

- ✅ **Q5 三项拍板落地: Toast 折叠堆叠 / Command 搜索行 InputGroup 化 / Calendar 默认几何 + 键盘网格**(2026-11-16, 依据 [COMPONENT-AUDIT.md](COMPONENT-AUDIT.md) 第五节的 Q5-1~Q5-3):
  - **Toast(TS2)**: 两条以上折叠堆叠 —— 最前一条(最新)贴边保持原尺寸, 后面每层向堆叠方向多露 12px、逐层缩放 0.9/0.8…(下限 0.5), 被盖住的区域只画底色与描边(卡片内边距 16 > 露出的 12, 露出来的那条本来就没有内容, 所以缩放只改元素矩形、不重排文字); 鼠标进入**整组**时展开成平铺(间距 10)并同时暂停全部倒计时。悬停判定从"窗口停留元素"改成"整组并集矩形": 展开后卡片之间有 10px 缝, 用停留元素会把缝判成"离开", 秒收再展开地抖; 卡片层序显式排(最前置顶、后面依次压在前一张下面), 不再依赖创建顺序。容量仍由 `WithToastMaxVisible` 控制。
  - **Command(CMD4)**: 搜索行改成上游 base-nova 的 InputGroup 形态 —— 面板 p-1(4) + 行内 p-1(4) 两层内边距, 32 高圆角 chip(`bg-input/30` 底 + `border-input/30` 描边, 亮色也有底色), **去掉下边框**; 图标离块左 8、图标与文字间距 6、输入框右侧留 10。默认高度随之 36+288 → 40+288+4 = 332, `DatatableFacet` 的筛选面板高度公式同步补面板下内距(否则最矮的列表会冒出滚动条)。
  - **Calendar(CAL4 / CAL5)**: 默认几何回到上游 1:1 —— 格子 32×1.12(36) → 28, 内边距 p-3(12) → p-2(8), 卡片底色 popover + ring → `bg-background`(不再有双层边框感), 范围中段 accent → `Muted`(文字保持 foreground); 单月默认尺寸 278×325 → 212×256, DatePicker 弹层跟着变小。新增 `WithCalendarCellSize(px)` 映射到缩放比(px/28, 传 0 恢复跟随宽度), 想要大格子时显式放大而不是抬默认缩放。
  - **Calendar(CAL3)**: 键盘网格 —— 根元素进 Tab 站点, 维护"焦点日"(初始 = 已选日期 / 今天 / 视图月 1 号); 方向键按 7 列移动并自动翻月(多月并排整块平移), PageUp/Down 换月(日期不存在时收到月末)、Shift+PageUp/Down 换年, Home/End 到行首行尾, Enter/空格选中(与点击同一套状态机); 焦点环按 `focus-visible` 只画在键盘操作之后, 隐藏越界日期时空格子不落点。方向键必须挂**窗口级** KeyDown, 元素自己的 KeyDown 收不到(见 DESIGN 第八节 152)。
  - **分流**: 无破坏性变更(默认尺寸/配色变化属视觉口径对齐); CMD5(尾部勾选)、TS3 / TS4(swipe / F6)、CAL6(纵向折叠)仍暂缓。
  - **验收**: `go build ./...` / `go vet ./...` / `go test ./...` 全绿(`calendar_test.go` 的默认尺寸断言同步改成 212 / 424 / 256 / cell 28, 并新增 `WithCalendarCellSize` 的缩放断言); 探针实测(布局项矩形, 150% DPI)—— 命令面板根 320×332、chip 距面板左边 8 且高 32、列表 288 + 底部 4; 月历 212×256; 通知折叠态三张 356/320/285 灰阶缩放、层间露 12, `setPaused(true)` 后变三张 356 全宽 + 间距 10(展开与折叠两态的数值都在探针里断言过); demo 反馈2 新增「连续三条」按钮演示折叠与悬停展开。


- ✅ **修复: 嵌套控件 Tab 焦点 / HoverCard 激活重开 / 省略号焦点环卡住**(2026-11-16, 用户反馈):
  - **现象**: ① 按 Tab 时 HoverCard 触发区的焦点环不出现(鼠标移到别处才补上), 卡片也不弹; ② 点过触发区后切换到其它窗口再切回来, 卡片必然重新弹出; ③ 点面包屑省略号后按 Tab, 焦点环一直留在省略号上。
  - **根因**: xcgui 原生 Tab 只在当前焦点的**直接父容器**内循环(见 DESIGN 第八节 218): 卡片里的触发区 Tab 进不去, 省略号进去后也出不来。Button 的焦点环只在 paint 里按状态现画, 而 Tab 改焦点不触发重绘; HoverCard 则在窗口失焦收起后, 把重新激活时 xcgui 恢复焦点的 SetFocus 当成新的键盘聚焦重新打开。
  - **修法**: 运行时 `focus.go` 在 `AttachWindow` 的窗口级 KeyDown 里接管 Tab —— 深度优先收集整棵元素树里的 Tab 站点并跨层移动(Shift+Tab 反向, `EnableKeyTab` 的编辑器保留 Tab 输入), 处理过的 Tab 置 handled; Button 补 SetFocus/KillFocus 重绘; HoverCard 在窗口 KillFocus 后忽略一次"焦点恢复"的 SetFocus(用户按 Tab 时先清标记, 新一次键盘聚焦照常打开)。
  - **验收**: 探针(窗口含 LayoutFrame + 卡片 + HoverCard 触发区 + 面包屑省略号)—— Tab 从顶层按钮依次进入卡片里的触发区(焦点环出现、卡片打开)、第二个按钮、省略号, 再离开省略号到下一控件; Shift+Tab 反向; 最小化/还原后卡片保持关闭, 按 Tab 后照常打开; `go build ./...` / `go vet ./...` / `go test ./...` 全绿; button / hovercard 单独 add 与 `add --all` 后 `go build ./ui` 通过。

- ✅ **组件特性核查第十一批: Hover Card / Collapsible / Breadcrumb / Navigation Menu / Menubar / Sidebar 对齐 base-nova**(2026-11-16, 依据 [COMPONENT-AUDIT.md](COMPONENT-AUDIT.md) 的 3.9 与 Q6):
  - **Hover Card(HC1)**: 默认延时改为 600ms 打开 / 300ms 关闭(Base UI PreviewCard 默认值; 官方示例传 10/100 是演示覆盖); 卡片几何对齐 `w-64 p-2.5`: 宽 256 / 内边距 10 / sideOffset 4 / alignOffset 4, 新增 `WithHoverCardAlignOffset`; 触发区键盘聚焦立即打开、失焦按 300ms 关(面板仍是非激活窗口, 不抢焦点)。demo 基础3 的卡片说明缩短到 256 宽内不再省略。
  - **Collapsible(CL1)**: 补 `OnOpenChangeVeto(func(open bool) bool)`(Base UI Root 的 `eventDetails.cancel()`): 点击 / 空格回车 / Toggle 可否决, 程序化 `SetOpen` 不经过; 否决时不改状态、不播高度过渡。demo 导航3 的「高级设置」加了"锁定收起"复选框演示拦截。
  - **Breadcrumb(BC1 / BC2)**: `NewBreadcrumbSeparatorText` 用文字做分隔符(按字号量宽、换主题重量); 省略号新增 `WithBreadcrumbEllipsisOnClick`, 可悬停反馈、进键盘焦点环、Enter / 空格触发(下拉菜单在回调里自行组合)。demo 导航2 换成「首页 / … / 设置 / 个人资料」。
  - **Navigation Menu(NM1)**: 几何与配色对齐 base-nova —— 列表 gap 0、视口 p-1 + sideOffset 8、圆角 `RadiusLg`; 触发区 / 链接悬停与按下取 `Muted`, 展开态 50%(悬停回全亮), 去掉 accent 配色; 链接新增 `SetIcon`(16px 前置图标, 标题右移)与 `SetActive`(当前页 `bg-muted/50`)。demo 导航5 更新说明与"安装"链接图标。
  - **Menubar(MB1 / MB4)**: 整条 `WithMenubarDisabled` / `SetDisabled` / `Disabled`(触发器置灰、鼠标与键盘均不响应, 已开的弹层关闭); `OnOpenChange` 只在"任一菜单打开 / 全部关闭"变化时发。单选组补齐 `RadioGroupValue` / `SetRadioGroupValue` / `OnRadioGroupChange`(条目文本即组值, 与 Menu 同一口径; 组内互斥沿用现有模型)。demo 导航5 加"禁用/启用菜单栏"按钮, 用户菜单改用组回调。
  - **Sidebar(SB1)**: 新增 `NewSidebarMenuSkeleton` / `SidebarGroup.AddSkeleton`: 32 高行, 可选 16px 图标块 + 16 高文字条(宽度 10~100%, 默认 70%), 2s 不透明脉冲, 图标栏只留图标块。demo 导航6 加「加载中」组, 分组动作重播 1.2s 骨架加载, 完成后换出真实条目(同时补了隐藏/显示后的重绘)。
  - **分流**: 无破坏性变更; MB2 / MB3(Menubar 完整 base-nova 几何与右侧指示器)、CL2(触发区/内容任意布局)、SB2(菜单按钮内容槽)、BC3(链接 Tab 焦点)、NM2(嵌套子菜单)、RS1 / RS2 / RS4 列为 Q6 待拍板; HC2(弹层 zoom/slide)等暂缓, keepMounted / 移动端等为能力边界。下一轮核查从 #45 Carousel 起。
  - **回归修复**: `breadcrumb.go` 新用 `linkCursor()` 后, `registry.json` 的 breadcrumb 文件清单漏了共享助手 `cursor.go`, 逐组件单独安装时报 `undefined: linkCursor`; 已补上清单。
  - **验收**: `go build ./...` / `go vet ./...` / `go test ./...` 全绿; 7 个组件逐个单独 `add` 后 `go build ./ui` 通过(该步骤发现并修复了 breadcrumb 的 cursor.go 缺登记), `add --all` 后 `go build ./ui` 通过; demo 150% DPI 实机核对 —— HoverCard 600ms 打开且卡片宽 256/p-2.5、聚焦打开、省略号点击与文字分隔符正确、折叠面板锁定后收起被拦截、导航菜单展开态为 Muted 且当前页/图标正确、菜单栏禁用后不响应且开合状态正确、单选组回调返回条目文本、侧栏 3 条骨架行脉冲并在 1.2s 后换成真实条目; 暗色下导航菜单与侧栏骨架配色同样正确。

- ✅ **修复: 命令面板清空搜索词后两项同时高亮**(2026-11-16, 用户反馈: 悬停「日历」→ 搜索「设置」→ 删除关键字):
  - **现象**: 清空搜索词后, 「日历」和「设置」两行同时带选中底色, 键盘上下键的高亮起点与视觉不一致。
  - **根因**: `applyFilter` 在重建可见列表前没有清掉旧高亮: 旧 `active` 下标只对旧列表有效, 却直接被置为 -1; 若那条仍匹配新列表, 它的 `active` 标记会留着, 随后「自动高亮第一项」再点亮另一条, 于是两项同时亮。
  - **修法**: 重建 `visible` **之前**按旧下标清掉旧高亮, 再置 `active = -1`; 重建后照常自动高亮第一条。
  - **验收**: demo 导航1 复现路径(首项高亮 → 搜 `hotkey` 只剩「键盘快捷键」高亮 → 删光关键字), 清空后只有「日历」高亮; `go build ./...` / `go vet ./...` / `go test ./...` 全绿。

- ✅ **组件特性核查第十批: Toast 同 ID 更新 + Toggle / Toggle Group / Pagination / Command / Calendar / Date Picker 对齐 base-nova**(2026-11-16, 依据 [COMPONENT-AUDIT.md](COMPONENT-AUDIT.md) 的 3.8 与 Q5):
  - **Toast(TS1)**: `ToastOptions.ID` 让 `Show` 按 ID 原地更新(同 ID 复用旧条目并 `Update`, 保留堆叠位置与 presence key; 正在退场的旧条不复用); 新增 `Toaster.Update(id, opts)` / `Close(id)` / `Get(id)` 与内部 ID 表, 条目销毁时自动摘表。demo 反馈2 新增「同 ID 更新」: loading 卡 1.5s 后原地变成功态, 不叠加新卡。
  - **Toggle(TG1~TG3)**: 尺寸与配色按 base-nova 重做 —— 高 32/28/36、水平内距 10、图标-文字间距 4、字号 14/13/14、图标画布 18/16/18(视觉等价 16/14); 悬停与按下都取 `Muted`(原来悬停是 Accent), outline 描边 `Input`; 补 `WithToggleDisabled` / `SetDisabled` / `Disabled`(自身、组级、Field 级联三层互不覆盖)与运行时 `SetSize` / `SetVariant`(连量宽一起重算)。
  - **Toggle Group(TGR1~TGR3)**: 补纵向组(`WithToggleGroupVertical` / `SetVertical`, 组内等宽、首尾外角、connected 描边合并)、整组禁用(程序化 `SetValue` 仍生效)、`OnValueChangeVeto`(参数是切换后的完整集合, 否决时回滚按下态且用户回调不触发); 默认间距 8(上游 spacing=2)、connected = 0 与上游一致。
  - **Pagination(PG1)**: 上一页/下一页内距改为靠图标侧 6、靠文字侧 10, 图标-文字间距 6(上游 `pl-1.5!` + `px-2.5` + `gap-1.5`); 隐藏文字时仍是 32 方块。
  - **Command(CMD1~CMD3)**: 选中态改 `data-selected:bg-muted` 等价(`Muted` + `Foreground`, 图标与快捷键同步转前景色); 根圆角 `RadiusXl`、列表上限 288(`max-h-72`); 新增 `WithCommandFilter` / `SetFilter(func(text, keywords, query string) bool)` 替换默认的包含匹配。
  - **Calendar(CAL1 / CAL2)**: `WithCalendarCaptionLabel()` 画居中"2026年10月"纯文本标题(无年月热区/chevron, 翻页保留); `WithCalendarHideOutsideDays()` 让越界格留空、不可点、无悬停, 6 行网格高度不变。demo 表单4 新增"纯文字标题月历"卡。
  - **Date Picker(DP1~DP3)**: `WithDatePickerOnOpenChange` / `OnOpenChange`(打开含编程 `Open` 为 true, 选中 / ESC / 失焦 / `Close` 经弹层 `OnHide` 为 false); 可输入形态在文字构成合法日期时即时同步选中值并回调(解析失败不回写、不打断键入), Enter/失焦仍做收尾; 可输入形态弹层改用上游示例的右对齐 / sideOffset 10 / alignOffset -8(`popoverPanel.ShowAligned`)。
  - **分流**: 无破坏性变更; TS2(折叠堆叠 + 悬停展开)、CMD4(搜索行 InputGroup 化)、CAL3~CAL5(键盘网格 / 默认 28 几何 / 格子尺寸选项)列为 Q5 待拍板; TS3 / TS4、CMD5、CAL6 暂缓; aria / RTL / chrono-node 级自然语言等为能力边界。下一轮核查从 #38 Hover Card 起。
  - **验收**: `go build ./...` / `go vet ./...` / `go test ./...` 全绿; 逐组件安装回归 toast / toggle / toggle-group / pagination / command / calendar / date-picker 单个 add 后 `go build ./ui` 通过, `add --all` 后 `go build ./ui` 通过; demo 150% DPI 实机核对——切换按钮按下/悬停为 Muted 且尺寸档正确、connected 组首尾外角正确、分页上一页/下一页内距与图标间距正确、命令面板选中行为浅灰且快捷键转前景色、纯文字标题月历无下拉且越界格留空、可输入日期框弹层右对齐且间距 10、Toast 同 ID 由 loading 原地变成功态(仅一张卡)。

- ✅ **组件特性核查第九批: 面板内容槽 + Select 定位/typeahead**(2026-11-16, 依据 [COMPONENT-AUDIT.md](COMPONENT-AUDIT.md) 的 Q1 / Q2 决策):
  - **Dialog / Sheet / AlertDialog 内容槽(Q1 / D4 / AD3 / SH5)**: `Header()` / `Footer()` 返回布局容器, 标题与描述是 Header 的首批子项, 可继续追加徽章、复选框等任意控件; `Title()` / `Description()` 改为只改样式和文本(不再单独摆位)。Dialog / AlertDialog 页脚横排(自定义内容在按钮左侧, AlertDialog sm 在按钮行上方), Sheet 页脚竖排(自定义内容在按钮上方); 追加控件后用 `ItemFill` / `ItemWidth` 声明宽度, 再调 `Refresh()` 重排。实现上标题/描述改由 `headerBox` 流式容器摆放, 用负外边距保留原有行高节奏; 头/尾高度按实际子项占位测量。焦点顺序按 DOM 顺序: Header → 内容 → Footer → 按钮 → 关闭钮。页脚带是 bg-muted/50 叠在面板底色上, 会铺宿主底色的自绘控件(复选框)按页脚实际颜色 `SetBackdrop`, 默认 `t.Card` 会在灰带上露出白块; demo 的对话框构建器统一放回 `feed1page.go`(原先误留在 `iconpage.go`)。
  - **Select 弹层定位(Q2 / S1)**: 默认仍是 `alignItemWithTrigger`(选中项对齐触发器); `WithSelectAlignItem(false)` 切到触发器锚定, 配合 `WithSelectSide` / `WithSelectAlign` / `WithSelectSideOffset` / `WithSelectAlignOffset`(默认 bottom + center + 4 + 0, 放不下翻转并夹工作区, 与 Popover 共用定位)。
  - **Select 键盘 typeahead(Q2 / S2)**: 打开时键入字母/数字/空格按标签前缀跳转: 750ms 后重置, 从当前高亮下一项起环形搜索、跳过禁用项; 同一首字母连续快速键入时循环同名项(标签前两位相同的组不启用该循环, 避免误判)。关闭时清空缓冲。
  - **验收**: `go test ./...`(新增 `select_test.go`: 前缀匹配/环形/跳过禁用/快速循环判据/键位映射)、`go vet ./...`、`go build ./...` 全绿; 探针确认 typeahead(V → Vue → Enter → value=vue)与关掉 alignItem 后的 anchored 定位(弹层顶边 = 触发器底边 + sideOffset, 左对齐); demo 在浅色/深色 + 150% DPI 下逐页检查 Dialog 头部徽章、页脚复选框、Sheet 头尾内容槽与 AlertDialog 页脚说明, 位置与间距正确。逐组件安装回归通过(单个 add 与 `add --all` 后 `go build ./ui`)。

- ✅ **v0.14.0 发布(2026-11-15)**: 自 v0.13.0 以来组件特性核查八批落地(跨 20+ 组件)、Combobox 三种形态、Field 必填/校验基础设施, 修复装饰元素焦点框 / 改字改尺寸残影 / 头像圆边 / Tooltip 可移入 / Badge 校验态 / Select 悬停 / 过渡到位帧等一批问题; 同批修复裸 `xui update` 漏更上游新增文件的已装组件。组件与 API 变更走 minor, **无破坏性变更**(两处默认视觉行为可回退: Slider `edge` 对齐 / Sheet 进场)。
  - **顺序**: 修复与文档提交(`222bea1`)→ 版本示例 + `fallbackXuiVersion` 提交(`33615f2`)→ 轻量 tag `v0.14.0`(指向 `33615f2`)→ `registry.runtime` / `cliChange` 同时抬到 v0.14.0(`dfbe10c`, tag 之后)。最初按 patch 建的 `v0.13.1` tag(`b0866a1`)在发 Release 前已从本地与四个远端删除(未建 Release); 本周期含组件/API 变更, 按约定最终版本号定为 v0.14.0。
  - **推送**: `git push origin main v0.14.0` 四个远端全部成功(GitHub / Gitee / GitCode / cnb.cool)。数据源是 main, 推送当刻新组件与设计文档即对用户生效, 不等 tag。
  - **Release**: https://github.com/twgh/xui/releases/tag/v0.14.0 , 名称 `v0.14.0 — 组件语义批量补齐 / Combobox 三形态 / CLI 更新判定修复`; name/body 用 `[IO.File]::ReadAllText(..., UTF8)` 读文件后转 UTF-8 字节 POST(`gh auth token` 取 token), 线上校验名称、正文与 `.verify/v0.14.0.md` 逐字一致, `draft=false / prerelease=false`。
  - **下限回归**: 临时项目 `go mod edit -require=github.com/twgh/xui@v0.14.0` → 本地 registry `add --all --no-install` → `go mod tidy && go build ./ui` 通过(goproxy.cn 拉新 tag 报 stream INTERNAL_ERROR, 改用 `GOPROXY=direct GOSUMDB=off`, 并 `GOWORK=off`)。
  - **CI**: push 后 `b0866a1` / `33615f2` / `dfbe10c` 的 CI run 均 success(按 `runtime=v0.14.0` 的已发布 tag 取运行时逐组件编译)。
  - **线上校验**: GitHub `main` = `dfbe10c`, `registry.json` 为 `runtime=v0.14.0 / cliChange=v0.14.0`; README 两处版本示例与 `fallbackXuiVersion` 已指向 v0.14.0; tag `refs/tags/v0.14.0` = `33615f2`; notes 草稿在 `.verify/v0.14.0.md`。

- ✅ **修复: 裸 `xui update` 漏更「上游新增了文件」的已装组件**(2026-11-15, 用户用本地 registry 升级 stocktools 时发现):
  - **现象**: `XUI_REGISTRY=<本地仓库> xui update -p ui` 只刷 10 个组件; 项目里装过的 input / switch / checkbox / radio / separator / textarea / sidebar 一个都没动。`go build` 照样通过, 所以看不出来, 只能显式点名 19 个组件才刷干净。
  - **根因**: `installedComponents` 要求 registry 里该组件列出的**全部文件**都在本地才算"已装"(本意是防止只装了 select 时把 date-picker / popover / dialog 全判成已装)。上游给组件新增共享助手文件(`cursor.go` / `filedialog.go` / `checkboxgroup.go`)后, 这些组件反而因"缺新文件"被判成未安装 —— 恰恰是最该升级的一批。点名路径由 `dropUninstalled` 的宽松判定兜住了(其注释也写了"跨版本升级常在组件里新增共享文件"), 但裸 update 不经过它, 两条路径口径不一致。
  - **修法**: ① `.xui-manifest.json` 新增 `components` 字段, `add` / `update` 结束时把本次处理的组件(含依赖闭包)并进去; 裸 update 优先照它刷新, 上游新增**专属**文件也不再有歧义。② 老清单回退按三选一判定: 文件齐全 / 有一个专属文件(只被这一个组件引用)在场 / 缺的全是被 ≥3 个组件引用的高共享助手; 阈值 3 把只被 1~2 个组件引用的主文件与同族文件(toggle.go / radio.go / select_model.go)挡在外面。③ `dropUninstalled` 注释同步口径。
  - **验收**: 真实 registry 数据模拟: 新判据零漏更、零误判, 只新建 3 个本就必需的文件(旧判据漏 checkbox 且误建 toggle.go); 修复后的 CLI 在 stocktools 上裸 `xui update -p ui --dry-run --strict` 输出 31 项全部"已一致", 与显式点名结果完全一致。新增 3 组回归测试(启发式判据 / 清单优先 / 裸 update 两条路径补齐新增文件且不误装); `go vet ./...` / `go build ./...` / `go test ./...` 全绿。

- ✅ **修复: 等宽 / 嵌套在 ScrollArea 里的 Label 同一高度内改字不刷新**(2026-11-15, 用户反馈 demo 导航6"最近操作未及时更新", 根因同第八节 196):
  - **现象**: demo 导航6 点击左侧菜单, "最近操作"标签在没有任何其它重绘时一直停在旧字; 有其它控件顺带重绘时才跳成新值。
  - **根因**: `Label.SetText` 只在元素矩形变化时重绘(旧/新矩形并集); 等宽(Fill / Fixed)标签改字不改变矩形, 原生按钮也不保证刷新, 画面停在旧帧(同第八节 196 的流式文本)。
  - **修法**: `Label.SetText` 写完文本后无条件 `Redraw(false)`; A/B 实测: 去掉重绘时 12s 定时改字后仍显示"—", 加上后立即显示新文案。
  - **验收**: demo 导航6 点击"项目"/父项/动作钮/"+" 状态即时更新; `go build ./...` / `go vet ./...` / `go test ./...` 全绿。

- ✅ **修复: 徽章校验态对齐官方(只有红描边, 不画常驻红环)**(2026-11-15, 用户截图反馈并提示核对官方, 结论见 `badge.tsx` 与 `WithBadgeInvalid` 注释):
  - **核对**: 官方 `badge.tsx` 的 aria-invalid 只有 `ring-destructive/20`(环色), **没有** `aria-invalid:ring-3`(环宽); 环宽只在 `focus-visible:ring-[3px]` 里给。Input / Textarea / Select 的类名里才有 `aria-invalid:ring-3`。所以官方未聚焦的校验徽章只有 1px 红描边, 之前那圈常驻红环是我们自己加的; 小尺寸下它还会与描边连成一条粗红边。
  - **修法**: 校验态只保留 1px destructive 描边, 移除常驻红环; focus-visible 仍画 3px 环(可点击/链接徽章), 环带走"环带在外、底色与描边内缩 3px"的画法(外扩环会被元素裁掉, 描边在外、环带贴里面会被读成粗边框)。
  - **验收**: demo 基础2 的文案由"内侧红环"改为"红描边"; 150% DPI 探针顶边为 1 行 `(231,0,11)` 描边 → 白底, 无环带; `go build ./...` / `go vet ./...` / `go test ./...` 全绿。

- ✅ **修复: 可移入提示"范围太往下"的真根因(窗口尺寸二次缩放) / Select 悬停态对齐上游 / 淡底闪烁**(2026-11-15, 用户反馈, 根因与实测见 DESIGN 第八节 216~217):
  - **Tooltip 范围太往下**: 不是命中判定写错, 是气泡窗被建大了 1.5² 倍 —— `XWnd_SetWindowPos` 的位置参数是物理像素、宽高却是逻辑像素(框架再乘一次 DPI), 旧代码四个参数都乘了 scale。150% 下逻辑 213×35 被建成 479×78, 底边压进按钮 26px, 光标其实一直"在气泡窗口里"。改为位置传物理、宽高传逻辑后, 探针实测 157×35 的气泡建成 236×53(期望 235.5×52.5), 气泡底边与锚点顶边差 1px。
  - **去掉 100ms 巡检兜底**: 巡检在首次显示时因 `shown` 尚未置位根本不会启动, 还会误收键盘焦点弹出的提示; 它想解决的"按钮外仍被判在气泡里"由尺寸修复解决, 巡检调用同一判定也修不了。回到事件驱动(锚点/气泡 MouseLeave + 200ms 延迟确认 + 两矩形判定)。
  - **Select 悬停态**: 原生按钮的悬停不挪焦点, 默认模式只画 `Hover||Focused` 会让初始选中项与悬停行同时高亮("选中项一直有悬浮态")。改为自己记 `hoverIdx`, 悬停时把高亮/焦点搬过去; `WithSelectHighlightOnHover(false)` 按上游语义 —— 纯悬停**不画任何反馈**(不是画淡底), 高亮只由键盘与初始选中项决定, 也消除了半透明过渡的闪烁。探针: 默认模式悬停第 3 行后第 1 行复原、只剩一行高亮; 关悬停高亮时第 3 行始终为底色, 行中心扫描无描边。
  - **验收**: `go build ./...` / `go vet ./...` / `go test ./...` 全绿; 150% DPI 探针尺寸/命中/收起均通过。

- ✅ **修复: 第八批上线后四个回归(徽章红环有缝 / 可移入气泡进不去 / Select 首项恒高亮 / 选择卡片文字消失)**(2026-11-15, 用户截图反馈, 根因与实测见 DESIGN 第八节 214/215):
  - **Badge 校验环贴边**: 内侧环原来按 2px 内缩画, 与最外 1px 描边之间留下一条底色缝隙(看起来像两道不相干的红边)。改成 1px 内缩(环覆盖 1~4px), 紧贴描边; 150% DPI 抓像素: 边框行 `rgb(231,0,11)` 之后立即是 `rgb(250,204,206)` 的淡红, 不再有白缝。
  - **Tooltip 可移入**: 光标从锚点移向气泡时, 中间那几像素属于宿主窗口, 窗口级命中测试在"不在任何绑定元素上"时**无条件 Hide**, 于是只能从箭头那一小块(属于气泡窗口)挪进去。修法: 命中测试与延迟确认都改用"锚点 / 气泡两个矩形"判定(`cursorInHoverZone`), 延迟 120 → 200ms。首版把两块矩形的**包围盒**当连通区, 气泡比按钮宽时包进了按钮左下角一大片空区, 用户反馈"范围太大、按钮外也不消失", 已收紧成只认两个矩形本身。记入 DESIGN 214。
  - **Select 悬停高亮开关**: 原实现里的"淡底"用了 `Muted`, 而默认主题 `Muted` 与 `Accent` 同值, 悬停与高亮看起来完全一样。改成半浓度 accent; `highlightItemOnHover=false` 的语义按上游保留 —— **初始高亮仍落在选中项/首项**, 只是鼠标悬停不再搬动它(不能理解成"打开时不高亮", 那是另一回事)。
  - **RadioGroup 横向布局回归**: `applyItemWidths` 只改**组容器直下**条目的宽度(`GetParentEle() == g.Handle`)。原来 `Attach` 里统一声明宽度, 把选择卡片右端的单选指示器也 `ItemFill`, 卡片内容列被挤成 0 宽 → 标题/说明全部消失。记入 DESIGN 215。
  - **验收**: `go build ./...` / `go vet ./...` / `go test ./...` 全绿; 几何探针: 选择卡片标题宽 704(原为 0), 横向组条目 47/47/47/62 同一行; demo 受影响页面逐页启动正常。

- ✅ **组件特性核查清单第八批: 可直接排期条目一次性落地(28 条, 跨 18 个组件)**(2026-11-15, 依据 [COMPONENT-AUDIT.md](COMPONENT-AUDIT.md) 第五节的"可直接排期"清单):
  - **Input / Textarea(I1 / I6 / TA2 / TA3)**: `WithFileInput(dlgOpts...)` / `WithFileInputMulti` / `WithFileInputMaxFiles` 把输入框变成文件输入 —— 只读显示文件名(多选 `首个 +N`)+ 右侧"选择文件"文字钮, 点它调 FileDialog(类型过滤器 / 标题 / 初始目录透传), 取消不改值; `SetFiles` / `Files` / `ClearFiles` / `OnFilesChange`, `FieldValue()` 在文件形态下返回路径列表(必填 = 必须选文件)。`WithTextareaRows(n)` 的最小高度按实际行高换算(与 cy 二选一), `WithTextareaResize()` 右下角抓手拖拽改最小高度(屏幕物理增量 ÷ DPI, 抓手区用斜向光标, 自动长高继续生效)。原生 Edit 侧补 `WithInputSelectColor`(选区底色, 默认主色 25%)/ `WithInputCaretWidth` / `WithInputAutoSelect` / `Undo` / `Redo`。
  - **Select(S6)**: `WithSelectHighlightOnHover(false)` / `SetHighlightOnHover` —— 悬停只给一层淡底, 键盘高亮不跟着鼠标走(Base UI 的 `highlightItemOnHover`)。
  - **Tooltip(TT1 / TT2)**: `WithTipHoverable()` 让气泡可移入(动态去掉 `WS_EX_TRANSPARENT`, 锚点 MouseLeave 延迟 120ms 按光标位置确认, 跨过箭头/间距不闪), `WithTipArrowPadding(px)` 让箭头离气泡两端留内距。踩坑与物理像素判定记入 DESIGN 第八节 213。
  - **Badge(BA1)**: 可点击徽章进 Tab 链、Enter/空格触发; focus-visible 环与 aria-invalid 环画在胶囊内侧 2px(元素矩形就是胶囊); `WithBadgeInvalid` / `SetInvalid` / `Invalid`。
  - **Tabs(TB3 / TB4)**: 选中项被禁用时自动回退到最近的可用标签(全禁用则清空选中, 程序化 SetActive 仍可选禁用项); line 变体指示条切换带 150ms 滑动(运行时过渡表, 不在过渡中时每帧跟住当前标签矩形)。
  - **Switch(SW3)**: 滑块位移过渡 150ms(运行时一次性过渡), 回滚(只读/否决)同样跟着回, 初始值直接落位。
  - **RadioGroup(RG4)**: `WithRadioGroupHorizontal` / `SetHorizontal` 横向排列, 条目宽按文字量成固定宽(横向主轴是宽度), 换主题重新量。
  - **Card(C3 / C5)**: `FullBleed(cy)` 通栏块做**卡片的直接子项**(内容区的元素 padding 逃不出去, 见第八节 212); 卡片头宽 < 300 时动作列换到标题下方(容器查询的等价)。
  - **Menu(DM2 / DM3 / DM4)**: `Side` / `Align` / `Offset(side, align)` 对应 side / align / sideOffset / alignOffset(默认 bottom + start + 4, 放不下翻对侧再夹工作区); `SetRadioGroupValue` / `RadioGroupValue` / `OnRadioGroupChange` 用条目文本当组值; `SetDisabled(true)` 整菜单按禁用态构建。
  - **Table(TBL1 / TBL2)**: `SetCaption` / `SetFooter` 两条表外横带(与表格同父的兄弟元素, 见第八节 211), 合计行 border-t + bg-muted/50 并按列对齐; 两者同用时说明压在最下面。
  - **Data Table(DT1)**: `WithDataTableRemote()` 服务端分页 —— rows 就是当前页, 本地不排序/筛选, 总数走 `SetTotalRows`, 翻页/每页行数/排序/筛选只发 `OnQueryChange(DataTableQuery)`。
  - **Progress(PR4)**: `NewProgressLabel` / `NewProgressValue(bar, ...)` 独立摆放的标题与数值(数值自动跟随, `SetFormat` 覆盖格式)。
  - **Avatar(AV5)**: `OnImageStatus(func(ok bool))`(注册即回调一次)+ `ImageLoaded()`。
  - **ScrollArea(SA3)**: `ScrollTo` / `ScrollIntoView`(已可见不动)/ `ScrollToCenter`。
  - **Dialog / Sheet / AlertDialog(SH6 / SH7 / AD2 / AD4)**: `WithDialogOverlayColor` / `WithDialogOverlayAlpha` 覆盖遮罩(默认对话框黑 10%、Sheet 黑 50%); Sheet 进场改成 base-nova 的 2.5rem(40px)小位移 + 整组淡入(`WithSheetSlideDistance` 可回到整块推入), 测试同步更新; AlertDialog 的媒体块可放图片 —— `WithAlertDialogMediaImage` / `SetMediaImage` / `MediaImage`, CPU 侧裁剪成圆角矩形(与 Avatar 同一套采样, 但**不能跨文件复用**, 闭包单独下发)。
  - **验收**: `go build ./...` / `go vet ./...` / `go test ./...` 全绿。几何探针(720×620)实测: 卡片 400 宽时内容区 `(0,16)-(400,68)`、通栏块 `(0,84)-(400,124)` 左右到边; 表格 `(0,0)-(260,200)` / caption `(0,206)-(260,226)` / footer `(0,226)-(260,262)`; `WithTextareaRows(3)` 高 82(3×22 行高 + 16 内边距); 横向 RadioGroup 两项各 77 宽、同一行。临时项目逐组件 `add input / textarea / input-group / color-picker / table / data-table / progress / alert-dialog / sheet / scroll-area / select / card / menu / tabs / switch / radio-group / badge / tooltip / avatar` 与 `add --all` 后 `go build ./ui` 均通过。
  - **登记**: 新依赖写进 registry —— `input` / `textarea` / `input-group` / `color-picker` 的 files 补 `filedialog.go`(文件输入要用 FileDialog), `table` 的 deps 补 `label`(说明文字用 Label); `scroll-area` 与 `alert-dialog` 的闭包里没有 colorpicker.go / avatar.go, 因此这两处的钳制与图片采样各自留了本地副本。`runtime` / `cliChange` 不动(未打 tag)。

- ✅ **修复: 手风琴整组禁用后点分隔线 / 内容末尾会冒出一圈蓝色焦点框**(2026-11-15, 根因与实测见 DESIGN 第八节 210): 分隔线(1px)、内容末尾的 10px 占位块、手风琴与折叠面板的根容器/内容区都是普通 Element, 而 xcgui 的普通 Element **默认可聚焦并绘制焦点框**(`EnableFocus` / `EnableDrawFocus` 默认开)。整组禁用后触发区 `Enable(false)` 不再接收鼠标, 按下消息落到这些装饰元素上, 框架就照元素矩形描一圈系统高亮色 —— 1px 的线被描成横贯整宽的蓝色细矩形, 容器则是一整块大框。修法: 非交互元素创建时关掉三件套 `EnableMouseThrough(true)` / `EnableFocus(false)` / `EnableDrawFocus(false)`(`separator.go` 全部分隔线、`accordion.go` 的根容器与 `ensureBottomPad` 占位块、`collapsible.go` 的根容器与内容区)。只关绘制也能消框, 但焦点仍会跳到装饰元素上, 所以一起关。验收: 探针(720×340 手风琴两项 + 整组禁用)里 `XWnd_GetFocusEle` 修复前落在分隔线句柄(矩形 `(0,115)-(704,116)`)、修复后点同一位置焦点无变化; demo 基础4 点"禁用整组"后点分隔线, 前后截图**逐像素 diff = 0**。

- ✅ **组件特性核查清单第七批: 核查 #24 Accordion~#30 Scroll Area, 落地 Accordion 根禁用与两级否决 / Slider edge 对齐与 largeStep / Skeleton 配色 / Separator 颜色与撑满 / ScrollArea 常显 / Sheet·AlertDialog 开合接口**(2026-11-15, 依据 [COMPONENT-AUDIT.md](COMPONENT-AUDIT.md) 3.7 与第五节):
  - **Accordion(ACC1~ACC3)**: `WithAccordionDisabled` / `SetDisabled` / `Disabled` —— 整组禁用只忽略用户交互(点击 / 空格回车 / Toggle), 程序化 `SetValue` / `SetOpen` 仍生效, 条目自身的禁用状态独立记录、整组启用后各自恢复; `OnValueChangeVeto(func(next []string) bool)` 对应 Base UI Root 的 `eventDetails.cancel()`, 入参是"将要变成的完整集合"(single 互斥已算进去), 一次交互只问一次; 条目 `OnOpenChangeVeto(func(open bool) bool)` 对应 Item 的 cancel。**被否决时把触发区原生 Check 的勾选位翻回去** —— 勾选位在事件到达前已被框架改掉, 与 Checkbox 同一套回滚(第八节 198), 否则会留下"亮了但没展开"。
  - **Slider(SL1~SL3)**: 两端对齐改成 base tsx 的 `thumbAlignment="edge"` —— 值在 min/max 时滑块**边缘**贴轨道端点(两端各内缩半个滑块), 不再溢出轨道; 旧语义用 `WithSliderThumbAlignment(SliderThumbCenter)` 回退。轴区间抽成纯函数 `sliderAxisSpan`, 点击跳转 / 拖动 / 命中测试 / 绘制共用同一口径。`WithSliderLargeStep` 让 **Shift+方向键** 与 PageUp·PageDown 走大步进(默认 step×10, 连续模式为值域一半, 与旧行为一致)。禁用态补上滑块的半透明: 白底与 border-ring 描边一起乘 50%(上游是 Control 整体 `opacity-50`, 原来只淡轨道, 滑块比轨道还显眼)。
  - **Skeleton(SK1)**: 底色由 `Accent` 改 `Muted`(base-nova 的 `bg-muted`); 默认主题两者同值, 自定义主题下才会走对令牌。
  - **Separator(SEP1/SEP2)**: `WithSeparatorColor` / `SetColor` / `Color()` 覆盖线色(传 `xui.None` 回到 Border 令牌); `WithSeparatorStretch()` 让垂直分隔线在布局里撑满父级高(=`self-stretch`), 长度参数可传 0。
  - **ScrollArea(SA1)**: `WithScrollAreaScrollbarAlways()` 滚动条常显(对应 `type="always"`)—— alpha 拉满且不挂悬停判定, 内容不足时仍由原生自动隐藏, 不会出现"不能滚却挂着条"。
  - **Sheet(SH1~SH4) / AlertDialog(AD1)**: 转发 `OnOpenChange` / `SetOpen`(Sheet 另有 `OnClosing`), 与 Dialog 同一套开合、"未保存内容"否决与受控入口; Sheet 几何/配色对齐 base-nova —— 关闭钮 `top-3 right-3`(12)、SheetHeader 间距 `gap-0.5`(2)、面板底色 `bg-popover`(Drawer 仍用页面底色)。
  - **核查结论**: #24~#30 七页的逐条比对写进 COMPONENT-AUDIT 3.7。剩余缺口集中在"面板内容槽"(ACC4 / AD3 / SH5 同一形态)、Slider 碰撞策略与单滑块禁用(SL4/SL5)、ScrollArea 横向滚动(SA2)—— 都需要先确认需求。
  - **验收**: `go build ./...` / `go vet ./...` / `go test ./...` 全绿; 新增 `TestAccordionUserOpenVeto` / `TestAccordionValuesWith` / `TestAccordionProgrammaticSkipsVeto` / `TestAccordionRootDisabledFlag` / `TestSliderEdgeAlignment` / `TestSliderLargeStep` / `TestSheetGeometryMatchesBase`。临时项目逐个 `add accordion / slider / separator / skeleton / scroll-area / sheet / alert-dialog / dialog / drawer / item` 与 `add --all` 后 `go build ./ui` 均通过。demo 150% DPI 实测: 基础4 手风琴点"禁用整组"后三个触发区一起变淡、点击不再开合, 恢复后正常; 点被否决的第 3 项时箭头与勾选态都不变; 反馈3 的右侧面板暗色下量得面板色 `#171717`(Popover, 修改前是 `#0a0a0a` 的 Background); 探针窗口量四个滑块: 值 0 的圆左缘 74 = 轨道左端、值 100(edge)圆右缘 522 = 轨道右端, 而 center 对照的圆右缘 531(溢出 9 物理像素)。
  - **登记**: `registry.json` 给 `separator` 补 `cursor.go`(同文件里的链接徽章用到 `linkCursor` / `controlCursor`, 逐组件安装时发现单独 `add separator` 编译失败); `runtime` / `cliChange` 不动(未打 tag)。

- ✅ **组件特性核查清单第六批: Select 只读与值格式化 / Input 长度硬限制 / Tabs 可否决与无选中 / Badge 图标内距与链接 / Alert 自定义配色 / Data Table 空态文案**(2026-11-15, 依据 [COMPONENT-AUDIT.md](COMPONENT-AUDIT.md) S4 / S8 / I4 / TB1 / TB2 / BA2 / BA3 / AL1 / DT2):
  - **Select(S4 / S8)**: `WithSelectReadOnly` / `SetReadOnly` / `ReadOnly` —— 弹层仍可打开、条目仍可高亮浏览, 但选中不落值也不发 `OnChange`(只关弹层), 触发区不置灰, 与 `SetDisabled` 区分; `WithSelectValueText(func(SelectItem) string)` / `SetValueText` 只改触发区文字(前缀/单位/多字段拼接), 弹层条目仍显示各自 `Text`; 顺带修掉触发区在 `Text` 为空时不回落 `Value`(现在显示与量宽同口径)。
  - **Input / Textarea(I4)**: `WithMaxLength(n)` / `SetMaxLength` / `MaxLength` 按字符数硬限制(中文算 1), 覆盖打字、粘贴与输入法上屏; 单行用 `XEdit_GetSelectRange` + `SetSelect` 把插入符放回(最多挪到截断点), 多行回末尾; `SetValue` 程序化写入同样受约束。踩过的坑记入 DESIGN 第八节 209: 原生 `SetText` / `AddText` 不派发 `XE_EDIT_CHANGED`, 只挂变更回调会让程序化写入绕过上限。
  - **Tabs(TB1 / TB2)**: `OnValueChangeVeto(func(value string) bool)` 在选中值落地前询问, 点击 / 方向键(automatic) / Enter·空格(manual) 统一生效, 程序化 `SetActive` / `SetActiveValue` 不经过; 无选中态用 `WithTabsActive(-1)` / `SetActive(-1)` / `ClearActive()`, 面板全部隐藏、值回调收到空串、键盘从第一个可用标签进入(焦点回调与按键处理都做了 `-1` 兜底, 不会越界)。
  - **Badge(BA2 / BA3)**: 有图标那一侧内距收到 6(`has-data-[icon]:px-1.5`)、无图标侧仍 8, 内容在不称内距内居中; 新增 `NewLinkBadge(x, y, cx, cy, text, url, parent, opts...)` / `SetLinkURL` / `LinkURL` —— link 样式 + 手型光标 + 点击 `wapi.ShellExecuteW` 打开链接。
  - **Alert(AL1)**: `WithAlertColors(bg, border, fore, desc)` / `SetColors` 四层自定义配色, 覆盖后不随变体与主题取色(官方 Custom Colors 示例的等价能力)。
  - **Data Table(DT2)**: `WithDataTableEmptyText(s)` / `SetEmptyText` 覆盖内置空态与"无匹配"文案(设置后两种空态共用, 对应 "No results.")。
  - **验收**: `go build ./...` / `go vet ./...` / `go test ./...` 全绿; 新增 `TestSelectDisplayText` / `TestSelectReadOnlyOption` / `TestInputMaxLengthOption` / `TestTabsVetoAndNoSelection` / `TestBadgeSidePads` / `TestBadgeLinkURL` / `TestAlertCustomColors` / `TestDataTableEmptyTextOption`。临时探针窗口验 `WithMaxLength`: `SetValue` 写 14 字 → 显示 12/12 且尾部截掉、插入符在末尾; 空框收到 20 个 `WM_CHAR` → 同样停在 12/12。demo 150% DPI 截图: 表单2 只读 Select 显示"方案: 标准"且不置灰、可展开; 导航2 否决标签页(「发布」被拦下、清除选中按钮可见); 基础2 出现 `shadcn 文档 ↗` 链接徽章, 图标侧内距与相邻徽章一致; 反馈2 的紫色自定义配色 Alert 底色/描边/标题/描述四层都按给的颜色画; 数据页筛选框输入不命中的关键字显示 "No results."。
  - **登记**: 无新增组件文件; `registry.json` 只改 badge 的 files(补 `cursor.go` —— 链接徽章用到 `linkCursor` / `controlCursor`, 逐组件安装时发现单独 `add badge` 编译失败); `runtime` / `cliChange` 不动(未打 tag)。

- ✅ **补充说明: 固定高行里的按钮按下时底边被削平(行高要给足按压预留)**(2026-11-15, 用户反馈截图):
  - **现象**: 「提交」「切换「用户名」必填」、文件对话框的四个按钮、表单2 的「聚焦 / 聚焦后失焦」、导航3 的「上一步 / 下一步 / 推进进度」在**按下时**下边框与下圆角消失, 底边变成一条平线; 松开又恢复正常。
  - **根因**: 按钮的 `active:translate-y-px` 是整块下沉 1px, 所以元素高 = 视觉高 + 1px 按压预留(Default 33 / Sm 29 / Xs 25 / Lg 37)。这些按钮都放在高度**只等于视觉高**(h-32)甚至更小(h-28, sm 按钮)的固定高 HStack 里, 父级把元素底部那 1px 裁掉, 按下时下移的底边正好落在裁切线外 → 下边框被削平。不按下时壳体底边在预留边之上, 所以看不出来。弹层触发区(`hasPopup`)本来就不下沉, 不受影响。
  - **结论**: 保留原本"整块下沉"的按压几何, **不改成底边固定**; 这是使用方留空间的问题。`ButtonSize` 补 `Height()` 返回视觉高(Default 32 / Sm 28 / Xs 24 / Lg 36), 约束写进 `NewButton` 与 `press.go` 的注释、DESIGN 第四节末与第八节 208: 按钮放进固定高行时, 行高至少给 `ButtonSizeXxx.Height() + 1`(Default 33 / Sm 29 / Xs 25 / Lg 37), 或让行高 Auto。demo 已把表单3 的提交 / 文件对话框行、表单2 的聚焦行、导航3 的两行按钮、基础3 的弹层按钮行改成 `Height()+1`。
  - **验收**: 150% DPI 亮/暗按住截图, 行高给足后 primary(提交) / outline(h-32 与 h-28 两档) 的下边框与下圆角都完整; 原生像素扫描按下态底部逐行收窄(暗色提交按钮 529 行 254..283, 中段 249..288), 不再是整行平切; `go build ./...` / `go vet ./...` / `go test ./...` 全绿。

- ✅ **组件特性核查清单第五批: Field 必填与校验基础设施(I3 / S9 / L3 / RG3 / FL3 同批设计)**(2026-11-15, 依据 [COMPONENT-AUDIT.md](COMPONENT-AUDIT.md)):
  - **Field(必填 / 校验器)**: `WithFieldRequired()` / `SetRequired` / `Required` 在标签后追加破坏性色 `*`(同上游 Input#Required 的 `Required Field *`), 运行时切换立即显隐; `WithFieldRequiredMessage` / `SetRequiredMessage` 覆盖必填文案(默认 "This field is required."); `WithFieldValidator` / `AddValidator(func(value string) error)` 注册字段级规则。`Validate()` 一次收集必填与全部校验器文案, 写进已 `AttachError` 的错误区并置 invalid, 通过时清空并恢复配色; `ValidationErrors()` 返回最近一次结果(没接错误区也能取到), `Value()` 读第一个可报告值的已接控件。
  - **控件取值(S9 / RG3)**: 新增可选接口 `FieldValueProvider`(`FieldValue() string`, 空串 = 未填写), 内置 Input / Textarea / Select / Combobox / NativeComboBox / NativeSelect / RadioGroup / Checkbox / Switch / CheckboxGroup / InputGroup / InputOTP / TagInput / DatePicker / TimePicker / ToggleGroup / Slider / Radio / Toggle 均已实现 —— 文本控件返回文本, 选择类返回选中值, 勾选类返回 "1"/"", CheckboxGroup/ToggleGroup/TagInput 以逗号连接。自定义控件实现该接口即可参与必填与校验器。
  - **FieldGroup(FL3)**: `NewFieldGroup` 返回 `*FieldGroup`(内嵌 `*widget.LayoutEle`, 原有用法不变), 新增 `Fields()`(按视觉顺序深度优先列出组内全部字段, 含放在 Content / 普通容器 / 嵌套组里的)、`Validate()`(逐字段校验并让每个字段各自展示错误, 不在第一个失败处停下)、`Submit(fn)`(校验通过才执行提交回调)。
  - **必填星号的实现**: Field 的标签改为「横向行 = 主标签 + 破坏性色 `*`」, 行承担布局宽度(竖排 Fill / 横排 Weight), 主标签保持自身宽度让星号紧跟文字; 星号随 `SetDisabled` 一起调暗、`SetRequired` 一起显隐。踩坑记入 DESIGN 第八节 207(原生控件放进布局父级默认宽为 0, 必须显式 Auto)。
  - **顺带修复**: `registry.json` 的 combobox 闭包补 `group.go` —— combobox 直接内嵌 `label.go`, 而 `label.go` 的 `SetText` 引用 `group.go` 的 `repaintTextBounds`, 之前单独 `xui add combobox` 会编译失败(依赖回归时发现)。
  - **验收**: `go build ./...` / `go vet ./...` / `go test ./...` 全绿; 新增 `TestFieldValidationMessages`(必填空白 / 自定义文案 / 校验器顺序 / nil 与空 error 跳过); 临时项目逐个 `add field / input / select / combobox / native-select / checkbox / switch / radio-group / radio / input-group / input-otp / tag-input / date-picker / time-picker / toggle / slider / textarea / label` 与 `add --all` 后 `go build ./ui` 均通过; 运行时下限(v0.13.0, 不带 replace)`add --all` + `go build` 也通过(未新增运行时导出)。demo 表单3 新增必填校验卡, 150% DPI 实测(亮/暗): 空表单点提交 → 3 个字段同时变红并各自显示「请输入用户名 / 请选择部门 / 请选择订阅计划」, 状态「校验未通过: 3 个字段待修正」; 用户名输入 `ab` 再提交 → 必填通过、校验器改报「用户名至少 3 个字符」(错误文案替换而不是叠加); 填好三项后提交 → 状态「提交成功: 用户名 abtwgh / 部门 eng / 计划 yearly」, 标签/控件/错误区全部恢复; 点「切换必填」→ 星号隐藏且状态提示, 再点 → 星号恢复; 既有表单3 的竖排/横排/响应式/禁用字段标签与表单5 选择卡片在亮暗下都无布局回归。
  - **登记**: `registry.json` 改 `field`(无新增文件, FieldGroup 仍在 field.go)与 `combobox` 的 files; `runtime` / `cliChange` 不动(未打 tag)。

- ✅ **组件特性核查清单第四批: Progress 宽度过渡 / Field 响应式取向与选择卡片**(2026-11-15, 依据 [COMPONENT-AUDIT.md](COMPONENT-AUDIT.md) PR2 / FL1 / FL2):
  - **Progress(PR2)**: 值变化时指示器宽度按 150ms 过渡(上游 Indicator 的 `transition-all`), 从**当前显示宽度**续跑 —— 过渡中途再改值不会跳回起点; 动画由运行时 `PresenceOnce` 逐帧推进, 组件不自起定时器、不在 paint 里缓存插值; 到位帧的重绘在 done 之前, done 里补一次重绘保证终值落地。不确定态仍是短条往返, 值过渡与它互不干扰。
  - **Field(FL1)**: `FieldResponsive` —— 宽度 ≥ 448(上游 `@md/field-group` 容器查询 = 28rem)时横排、不足时竖排, 窗口/卡片尺寸变化跨断点自动切换; 新增运行时 `SetOrientation` / `Horizontal`(查实际取向)。切换时标签按竖排满宽 / 横排吃剩余(Weight), `Content` 横排固定 240、竖排满宽; 直属的「Fill 宽 + 高度非 Auto」控件(Input / Button 等)横排收成 240(上游 responsive 的 `[&>*]:w-auto`), 切回竖排恢复满宽, 期间被调用方改成别的固定宽的不动。断点判定与重排走 `AfterFunc`, 不在尺寸事件里重入布局。踩坑记入 DESIGN 第八节 206。
  - **Field(FL2)**: `NewFieldChoiceCard` 把整卡可选模式从 demo 提升为组件 —— 卡片是唯一命中区(内容文字与指示器都鼠标穿透), 点整卡 = 聚焦指示器 + 切换/选中; 选中 = bg-accent + border-primary, 指示器宿主底色跟随卡片(不留异色方块), 键盘焦点环由卡片代理; `Label/Description/Content` 建内容列, `Attach(Checkbox/Radio/Switch)` 一次接好穿透 / 焦点环 / 底色 / 选中同步。`Switch` 补 `SetBackdrop`(轨道前的宿主底色, 同 Checkbox/Radio)。RadioGroup 里被别的卡片换下时 Radio 不会回调 false, 需在组 `OnChange` 里对其余卡片批量 `SetActive(false)`(demo 已示范)。
  - **顺带修复**: `registry.json` 的 label 闭包补 `group.go` —— `label.go` 的 `SetText` 引用 `group.go` 的 `repaintTextBounds`, 之前单独 `xui add label` 会编译失败(依赖回归时发现); field 闭包同时登记新增的 `choicecard.go` 与 `cursor.go`。
  - **验收**: `go build ./...` / `go vet ./...` / `go test ./...` 全绿; 临时项目逐个 `add field / progress / label / card / alert / checkbox / radio / radio-group / switch / button` 与 `add --all` 后 `go build ./ui` 均通过; 按已发布运行时下限(v0.13.0, 不带 replace)`add --all` + `go build` 也通过(未新增运行时导出)。demo 150% DPI 实测(亮/暗): 进度条 30% → 点 0%(中帧实测 37/421 px)→ 中途点 100%(中帧 323/421 px, 从当前宽度向上续跑)→ 终值 421/421 px, 全程无跳变; 表单3 响应式字段在宽卡片横排(标签左、Content 240)、窗口拖窄跨 448 后竖排(输入框满宽)、最大化后恢复横排, 固定 320 窄容器恒竖排, 直属输入框横排收窄/竖排恢复; 表单5 点 Plus 标题整卡换选(Pro 同步取消)、点复选框卡说明整卡取消勾选且卡片底色/复选框宿主底色一起还原。
  - **登记**: `registry.json` 改 `field` 的 files 与 `label` 的 files; `runtime` / `cliChange` 不动(未打 tag)。

- ✅ **修复: 头像右下角被裁成直角 + 徽标环溢出**(2026-11-14, 用户反馈截图):
  - **现象**: lg 尺寸头像的右下角是**方的** —— 圆的轮廓在那一块被切平, 徽标环和卡片底色连成一片; 只在带头像/徽标时出现。
  - **根因(两层)**: ① 位图边长按"直径 × 4"(或逻辑直径)生成, 绘制时又传一个**内缩过**的目标矩形(色环让出 2px); 位图与目标矩形像素尺寸不一致时, 框架按位图自身像素尺寸落图, 多出的部分被元素矩形裁掉 —— 圆的最低/最右弧线正好落在裁切线外, 四边被切平、角变直角。② 徽标盒贴到元素右下角, 盒角落在圆外; 徽标环是 `Background` 色(与卡片同色), 圆外那部分与卡片融为一体, 视觉上圆角被"啃"掉。
  - **修法**: 位图边长恒等于**元素物理尺寸**(逻辑直径 × DPI), 绘制时用**整块元素矩形**铺满、不做内缩; 色环 / 焦点环的 2px 改成让位图自己扣半径(`circleInset`), 透明边透出绘制前铺的环带色; 环带宽度变化(SetRing / SetInteractive)时重建位图。徽标盒整体内缩 `circleInset`, 保证整个盒(含环)落在圆内。踩坑记入 DESIGN 第八节 205。
  - **验收**: demo 基础2 运行时尺寸按钮 sm / default / lg 三态各放大 6~8 倍: 圆的四边弧线完整、右下角不再是直角, 照片区包围盒 54×54 物理像素且左右边界逐行按圆弧收敛; 头像组与可交互头像同样干净; 亮/暗与 150% DPI 一致; `go build ./...` / `go vet ./...` / `go test ./...` 全绿。
  - **登记**: 无新增文件、无 `registry.json` 改动; `runtime` / `cliChange` 不动(未打 tag)。

- ✅ **修复: 改文字/改尺寸后的残影 + 头像圆形边缘发毛**(2026-11-14, 用户反馈截图):
  - **残影(按钮文字变短、头像 lg→sm 后旧图还在)**: `cx=0` 的原生 Button / Label 在 `SetText` 里会按新文字自撑宽度、元素当场缩小, 而尺寸变化的刷新只重绘"新旧元素矩形的并集"; 同一行里的兄弟还会跟着平移(头像缩小 → 右侧按钮整体左移), 它们腾出的旧位置不在并集里; 实测 `XWnd_RedrawRect`(逻辑坐标 / 设备坐标 / 立即 / 延迟都试过)在这类透明布局壳上擦不掉残影。**修法**: 尺寸或文字变化前后各取一次元素矩形, **矩形真的变了就 `XWnd_Redraw(hwnd, true)` 整窗重绘一次**, 没变就什么都不做(定宽槽里的标签改文字是高频操作, 不值得每次整窗刷新); `SetText` / `FitWidth` / 换图标 / 换加载态 / 切尺寸档统一走 `reflowAfterResize` 与 `repaintTextBounds` 两个 helper, 不再各自 `SetWidth + Redraw`。踩坑记入第八节 204, 并回注 200 的"后续修正"。
  - **头像边缘发毛**: 圆形蒙版原来按 4× 逻辑尺寸生成(n = 直径×4, 至少 96), 绘制时被框架下采样一次, 1px 的抗锯齿边缘被抹掉 → 圆边出现硬台阶(大尺寸档最明显)。**修法**: 按窗口 DPI 生成**物理像素**尺寸的位图(逻辑直径 × DPI, 用 `XWidget_GetHWINDOW` + `XWnd_GetDPI` 取 DPI, 取不到按 96), 与目标 1:1 绘制, AA 边缘落在设备像素上。
  - **验收**: `go build ./...` / `go vet ./...` / `go test ./...` 全绿; demo 基础2 连点"循环改尺寸"(lg → default → sm)每次截图旧药丸与旧头像都不残留, 头像圆边放大 6× 无硬台阶; 基础1 运行时尺寸按钮(固定行)与表单页计数标签同样干净; 亮/暗与 150% DPI 一致。
  - **登记**: 无新增文件、无 `registry.json` 改动; `runtime` / `cliChange` 不动(未打 tag)。

- ✅ **Avatar 可交互 `WithAvatarInteractive`(作弹层触发区)**(2026-11-14, 台账 AV3):
  - **组件**: 头像默认是纯展示(不接焦点、不进 Tab); 新增 `WithAvatarInteractive()` / `SetInteractive(bool)` 打开焦点与 Tab, 配合已有的 `NewPopover(avatar.Handle)` / `Menu.PopupAtElementRect` 即成"点头像弹资料卡"(上游把 Avatar 放进 DropdownMenuTrigger 的写法)。普通元素的触发区在 Popover 侧已补 Enter/空格开合, 键盘可达。
  - **焦点环为什么画在内侧**: 头像元素尺寸就是直径, 没有像 Switch 那样"元素比可见形状大 3px"的余量, 外扩会画到父容器上; 所以交互态获焦时先用 Ring 色铺满圆、再把内容内缩 2px, 留出一圈内描边(仅键盘焦点可见, 鼠标点击不画)。
  - **验收**: `go build ./...` / `go vet ./...` / `go test ./...` 全绿; 临时项目 `add avatar` + `go build ./ui` 通过; demo 基础2 新增"可交互头像"一例, 150% DPI 实测点它弹出资料卡(标题/描述/按钮), 弹层复用 Popover 的初始焦点与 ESC 关闭。
  - **登记**: 无新增文件(`avatar` 闭包仍为 avatar.go + group.go); `runtime` / `cliChange` 不动。

- ✅ **组件特性核查清单第三批: Popover 焦点与受控 / Input Group 自定义控件 / Avatar 运行时尺寸与图标 / Progress 轨道配色**(2026-11-14, 依据 [COMPONENT-AUDIT.md](COMPONENT-AUDIT.md)):
  - **Popover(PO2/PO3)**: 打开后默认聚焦内容区第一个可聚焦控件(深度优先, 跳过隐藏项), `WithPopoverInitialFocus(hEle)` 可指定; 关闭时**只有 ESC 或显式 `finalFocus` 才把焦点搬回触发区** —— 点窗口里别的控件把弹层关掉时不抢焦点(那会把用户刚点的输入框抢走), 口径同 Base UI Popup 的 `finalFocus`。非 Button 触发区补 Enter/空格开合; 新增 `WithPopoverDefaultOpen()` 与 `WithPopoverControlled(true)`(触发区只通过 `OnOpenChange` 发意图, 实际状态由调用方 `SetOpen` 决定)。
  - **Input Group(IG2)**: `AttachControl(hEle)` / `Controls()` 把外部控件接进组 —— 焦点环判断、`Focus()` 落点、`SetDisabled` 的启用状态都把它算进来(对应 `data-slot=input-group-control` 的 Custom Input)。
  - **Avatar(AV2/AV4)**: 运行时 `SetSize(AvatarSize)`(连布局项一起改, 并按新直径重建圆形蒙版 —— 只改矩形会被父级下次布局压回原尺寸)、`SetRing(bool)`; `SetIcon(path)` 让无图头像居中放图标, `AvatarGroup.AddCountIcon(icon)` 对应上游 "Avatar Group with Icon"。
  - **Progress(PR3)**: 轨道是独立部件, 补 `WithProgressTrackColor` / `WithProgressTrackColorFunc` / `WithProgressRadius` 与运行时 `SetTrackColorFunc` / `SetRadius`,`ProgressField` 同款(`WithProgressFieldTrackColor` / `WithProgressFieldRadius`)。
  - **验收**: `go build ./...` / `go vet ./...` / `go test ./...` 全绿; 新增 `TestAvatarBadgeOptions` / `TestAvatarIconOption` / `TestProgressStyleOptions`; 临时项目 `add popover` / `add input-group` / `add avatar`(新增 `group.go` 进闭包)/ `add progress` 与 `add --all` 后 `go build ./ui` 均通过; demo 150% DPI 实测 —— 受控弹层的状态标签随开合变化、受控开关由 `SetOpen` 落地、卡片不越界; 头像 `SetSize` 实测 sm/default 两态直径 48 与 54 物理像素(default 32 / lg 40 含 2px 环)—— 修复前只改矩形被父级布局压回;**量测方式**: 用饱和像素包围盒量照片区, 不靠目测; 图标计数头像(Plus)与 "+3" 并排; 自定义轨道色 + 圆角 3 的进度条与默认胶囊条同屏对比。
  - **登记**: `registry.json` 给 `avatar` 加上 `group.go`(`SetSize` 复用共享的 `reflowAfterResize`); `runtime` / `cliChange` 不动(未打 tag)。

- ✅ **组件特性核查清单第二批: Popover / Input Group / Field / Avatar / Progress 补齐**(2026-11-14, 依据 [COMPONENT-AUDIT.md](COMPONENT-AUDIT.md) 的实现顺序建议):
  - **Popover(PO1)**: `popupPosition` 拆出 `popupPositionOffset`, 支持 radix 的 `alignOffset` —— 在 align 之上沿交叉轴平移(上下方位正数向右、左右方位正数向下, 口径同 Floating UI 的 `alignmentAxis`), 偏移在摆放之后、夹进显示器工作区之前应用, 贴边仍会被夹回; 新增 `WithPopoverAlignOffset(px)`。
  - **Input Group(IG1)**: 点 inline addon 的文字/图标/空白区聚焦输入框(对应上游 `InputGroupAddon.onClick` 的 `querySelector('input').focus()`)。布局元素默认鼠标穿透, 这里显式 `EnableMouseThrough(false)` 后挂 `LButtonUp`(DESIGN 185); 按钮是独立命中目标, 事件不会冒泡到 addon, 点击语义不变。
  - **Field(FL4)**: `Field.AttachError(*FieldError)` + `Field.SetErrors(...)` 让错误区与校验态同源 —— 写文案自动置 `invalid`, 传空自动清除并恢复标签/控件配色; 反过来 `FieldError.SetErrors` 也会沿父链找回所在字段(错误区放字段直属或 `Content()` 里都行)。新增 `FieldError.HasErrors()` 与 `Field.Errors()`。demo 表单3 的用户名卡改用它, 切换按钮只剩一句 `fName.SetErrors(...)`。
  - **Avatar(AV1)**: 徽标底色/图标色/直径可覆盖 —— `WithAvatarBadgeColor` / `WithAvatarBadgeColorFunc`(主题函数, 切主题实时重算) / `WithAvatarBadgeIconColor` / `WithAvatarBadgeSize`, 运行时 `SetBadgeColor/SetBadgeIconColor/SetBadgeSize`; 自定义底色时图标色按底色亮度在 Foreground / Background 之间自动挑(局部实现, 不让 avatar 单组件安装去依赖 chart.go)。
  - **Progress(PR1)**: `WithProgressMin` / `SetMin` / `Min()`, 百分比与指示器宽度改按 `(value−min)/(max−min)` 算, 支持负值域(如 -50~50); `ProgressField` 同款(`WithProgressFieldMin`)且默认数值文本改读 `Percent()`。
  - **验收**: `go build ./...` / `go vet ./...` / `go test ./...` 全绿; 新增 `TestProgressMin`(负值域 / 端点 / 空值域不除零); 临时项目 `add popover` / `add input-group` / `add field` / `add avatar` / `add progress` 与 `add --all` 后 `go build ./ui` 均通过; demo 150% DPI 实测 —— `align start −8` 弹层左缘确实比触发区左缘再左 8px(亮/暗)、点输入组前置 `@` 图标后插入符出现在输入框内、字段错误一键清除/恢复(标签红↔黑、错误块显隐时 Auto 高链跟着收放)、四个徽标(绿点/红点/Chart4 勾/黄底深勾)与默认主色徽标并存、`-50~50` 的进度条填充实测 62.0%(12 的值), 与 `24/100`、`150/200` 两条对照一致。
  - **登记**: 无新增组件文件、无 `registry.json` 改动; `runtime` / `cliChange` 不动(未打 tag)。

- ✅ **组件特性核查清单第一批落地: Card / Dialog / Label / Select / Menu / Input / Switch / RadioGroup 的语义补齐**(2026-11-14, 依据 [COMPONENT-AUDIT.md](COMPONENT-AUDIT.md) 的「未实现但可实现」清单):
  - **Card**: `WithCardSpacing(px)` / `SetSpacing(px)` 支持 `--card-spacing` 任意值(16/20/24/32), 一次同步内容区左右内距、上下外边距与页脚内距(`Card.Padding` 字段单独改不会下发, 一直是易错点); 新增 `CardFooter.SetPadding(px)`; **有页脚时内容区底部内距归 0**(上游 `has-data-[slot=card-footer]:pb-0`), 内容与页脚之间不再多出一整段内距。
  - **Dialog**: `OnOpenChange(func(bool))` 统一 Show / Hide / SetOpen / ESC / 点遮罩 / 关闭钮 / Close 全部路径(同一状态不重复通知), `SetOpen(bool)` 作受控入口; `WithDialogDismissOutside(bool)` 与 `WithDialogEscClose(bool)` 分别开关遮罩 / ESC 关闭(前者等价于 Base UI 的 `disablePointerDismissal` 取反); `OnClosing(func() bool)` 可否决关闭("未保存内容"拦下 ESC / 遮罩 / X), 程序化 `Hide` / `SetOpen(false)` 不经过否决; `WithDialogInitialFocus` / `WithDialogFinalFocus` 指定打开与关闭后的焦点(未指定时关闭仍还焦点给下层模态)。Sheet / Drawer 的滑出与拖拽关闭同样走这套回调与焦点还原。
  - **Label**: `BindFor(hEle)` 点击标签聚焦目标控件(= `htmlFor`, 目标禁用不响应), `BindToggle(hEle, fn)` 聚焦后再切换(Choice Card 整块可点); 独立 Label 补 `SetDisabled` / `Disabled`(字色按 `peer-disabled:opacity-50` 变淡)、`SetInvalid` / `Invalid`(字色转破坏性色)、`SetAlignRight`。
  - **Select / Menu**: 补 `OnOpenChange(func(bool))` —— Select 打开后通知 true, ESC / 失焦 / 点外部 / Close 统一经弹层 `OnHide` 通知 false; Menu 在弹出前通知 true、关闭后通知 false(原生 Popup 阻塞, 只描述这一次弹出)。
  - **Input / Textarea**: `WithInputReadOnly` / `SetReadOnly` / `ReadOnly` 走原生 `XEdit_EnableReadOnly`(可聚焦、可选中复制、打不进字), 与禁用(`SetDisabled` / `Disabled`, 同时关焦点与键盘)分成两档; `SetFieldState` 收敛到 `SetInvalid` + `SetDisabled`。Textarea 内嵌 `*Input`, 两个能力自动继承。
  - **Switch**: `WithSwitchReadOnly` / `SetReadOnly` / `ReadOnly`; `OnCheckedChange(func(checked bool) bool)` 可否决(鼠标 / 空格 / `Toggle` 同一条路径, 程序化 `SetChecked` 不经过否决)。
  - **Radio / RadioGroup**: 条目 `WithRadioReadOnly` / `SetReadOnly`; 组 `WithRadioGroupReadOnly` / `SetReadOnly` 与 `OnValueChangeVeto(func(value string) bool)`。组级只读/否决要**还原到上一个被接受的值**(`committed`), 不能只把新项退回去 —— 同父项的原生互斥已经把原选项取消了, 只退回新项会变成谁都没选。只读组的方向键仍搬焦点但不改变组值。
  - **踩到的坑**: 原生 Check 类按钮的勾选位在 `XE_BUTTON_CHECK` 到达前已经改完, 只读与否决都只能在事件里回滚(同 Checkbox, 第八节 198); 单选组的回滚必须由**组**来做, 条目自己回滚会留下空选状态。
  - **已知未做(留待后续批次)**: 弹层的开合动画与 `alignItemWithTrigger` 定位开关、Dialog 的 `DialogHeader`/`DialogFooter` 任意内容槽、Input 的 `maxLength` / 文件输入形态、Field 层的必填与组级校验、Tooltip 的 `disableHoverableContent` / `arrowPadding` —— 逐项状态见台账。
  - **demo**: 表单1 输入框卡补只读态(并排展示禁用), 表单3 通知分组补只读开关, 表单5 单选组补整组只读 / 否决换选、复选卡补标签关联(`BindToggle`)。
  - **验收**: `go build ./...` / `go vet ./...` / `go test ./...` 全绿; 新增纯逻辑用例 `TestDialogCanCloseVeto` / `TestDialogOnOpenChange` / `TestMenuOnOpenChange` / `TestSwitchReadOnlyOption` / `TestSwitchAllowChange` / `TestRadioGroupVetoAndReadOnly` / `TestCardSpacingOption` / `TestCardFooterPaddingOption`; 临时项目单组件 `add card` / `add dialog` 与 `add --all` 后 `go build ./ui` 均通过; demo 150% DPI 实测 —— 卡片页脚与按钮之间的间距等于页脚上内边距(约 16 逻辑像素, 修复前多出一整段内距), 只读输入框点进去有插入符但键入 `XYZ` 文本不变, 只读开关点击后保持选中、普通开关点击正常切换(对照), 只读单选组点 B 仍停在 A, 点标签文字可切换复选框。亮/暗两套主题下核过卡片与表单页。

- ✅ **Combobox 可编辑组合框 `WithComboboxEditable`**(2026-11-14, 用户反馈: 需要一个可编辑的组合框, 输入框不负责搜索):
  - **组件**: 独立选项(不依赖 `WithComboboxInput`), 单选把触发区换成可编辑原生输入框 —— 接受任意文字, **打字不搜索、不过滤、也不自动打开列表**; 点右侧箭头或 ↓ 才展开固定选项的全量列表(打开不预亮条目, Enter 留给提交文字; ↓ 再点亮第一项)。文字在 Enter / 失焦 / 点触发区外时提交: 与某条目的 Text/Value 精确相等(不区分大小写)时选中该条目, 否则整段文字作为自定义值(`SelectItem{Value: 文字, Text: 文字}`, OnChange 正常回传); 提交空文字 = 清空值; ESC 放弃未提交的文字(恢复原值); 箭头收起列表时也提交。与 `WithComboboxInput` 互斥、后写的生效(前者是边打字边过滤的自动补全), 多选忽略本项。
  - **数据模型**: 自定义值不进 `groups`, 单独记录在 `hasCustom/custom`; `Value/Selected/Values/OnChange` 都带上它; 数据里后来出现同值条目时以数据条目为准。
  - **踩到的坑**: "点触发区外 = 提交"原先挂在"弹层开着"的宿主窗口点击处理上 —— 弹层关着时点窗口空白(非可聚焦元素)Edit 不失焦, 未提交的文字永远不落值; 现在宿主窗口点击无条件提交, 弹层是否开着只决定要不要收起。
  - **验收**: 新增 `TestComboboxTypedValue`(自定义值/空白不提交/大小写不敏感精确命中数据条目/数据补充后转正)与 `TestComboboxEditableInitialActive`(展开不预亮); `go build ./...` / `go vet ./...` / `go test ./...` 全绿; 临时项目单组件 `add combobox` + `go build ./ui` 通过; 150% DPI 探针实测(亮/暗): 箭头展开全量 4 条、无搜索行、无预亮; 列表开着输入 `Vue` 文字更新而列表保持全量、不过滤; 无高亮时 Enter 提交自定义值并关闭; 点条目选中(Value 回传 `svelte`); 有值时输入 `Remix` 按 ESC 恢复原标签、不落值; 弹层关着输入 `Nuxt` 点窗口空白提交并精确命中 Value `nuxt`; 删空文字点空白清值、占位符恢复; ↓ 打开并点亮首项、再 ↓ 移动、Enter 选中; 箭头二次点击提交并收起。demo 表单2 保留 Basic 输入过滤例子, 新增可编辑组合框例子(位置在页下半部分, 大窗口截图核对过布局)。
  - **登记**: 无新增文件、无 `registry.json` 改动; `runtime` / `cliChange` 不动(未打 tag)。

- ✅ **Combobox 补上游 Basic 输入框触发形态 `WithComboboxInput`**(2026-11-14, 用户反馈 demo 里的 Combobox 没有可输入的例子):
  - **组件**: 新选项把触发区换成叠在按钮上的透明原生 Edit(Button 仍画边框/箭头/清除钮), 点开或 ↓ 会全选已选文字(直接打字是替换), 打字即过滤并自动打开弹层; 输入框形态的弹层不带搜索行, 且**不激活窗口**(否则抢走输入焦点), 键盘焦点全程留在触发区; 点触发区外 / 失焦 / ESC 关闭, 关闭后输入框恢复显示已选标签, 删空文字即清值; 仅单选, 与 `WithComboboxMultiple` / `WithComboboxChips` 一起用时忽略本项(多选仍在弹层搜索框里输入)。
  - **踩到的坑**: 原生 Edit 替换**整段选中文字**时会先报一次空文本、再报新文本, 直接按"空文本 = 清值"会把"打字替换标签"误判成用户删空 —— 清值判定推迟到下一轮消息确认; 在 `KeyDown` 里拦退格会吃掉原生删除、让 `Changed` 完全不触发, 已去掉(第八节 202)。`SetText` 后按元素手动刷新规则补 `Redraw`, 聚焦态光标用 `MoveEnd` 归位。
  - **实现**: 裸 Edit 作为 Button 子元素, 用 `SetRectEx` 跟随触发区尺寸(同 TagInput 的裸输入); 主题切换走 `OnThemeChangeFor` 同步字体/文字色/占位符色/插入符色; 弹层复用 popoverPanel 的 `activate=false` 形态, 外部点击收起用宿主窗口 `AddEvent_LButtonDown` + 触发区矩形判定。
  - **demo**: 表单2 自动补全卡置顶新增"输入框形态(上游 Basic)"例子(5 条, 含禁用项)。
  - **验收**: `go build ./...` / `go vet ./...` / `go test ./...` 全绿; 临时项目单组件 `add combobox` + `go build ./ui` 通过; demo 150% DPI 亮/暗实测: 点开全量 5 条、键入 `sve` 过滤到 SvelteKit、Enter 选中回填、再点开打字替换不丢值、Esc 关闭恢复标签、全选退格清值且高亮回第一条、点页面空白收起、按钮形态的弹层搜索与分组条目回归正常; 输入框的占位符/文字/焦点环与按钮形态对齐。
  - **登记**: 无新增文件、无 `registry.json` 改动(仍为 combobox_search.go 闭包); `runtime` / `cliChange` 不动(未打 tag)。

- ✅ **修复: 过渡到位帧残留 + 按钮缩小残影**(2026-11-14, 用户反馈):
  - **复选组全选/取消全选后停在中间色**(`anim.go` 的 `hoverTick`): 普通 `Hover/HoverItem` 的终值由组件 paint 现读, 到位那一帧 `itemsActive` 已为 false 且没有 apply 回调, 原逻辑跳过了最后一次重绘 —— 屏幕停在接近终值的上一帧, 勾选态黑↔白的大色差表现成"灰底/半截勾号", 鼠标再动一下才恢复。修法: tick 记录本帧是否有条目刚 settled, `settledNow` 一并触发最终重绘(元素 owner 重绘元素, 窗口 owner 整窗重绘), 定时器照常停; 淡入淡出/弹层的 apply 行为不变。踩坑记入第八节 199。
  - **按钮 Lg→Xs 残留大号底色**(`group.go` 的 `reflowAfterResize`): `SetSize` 改小元素矩形后, 新矩形之外的旧像素不属于任何重绘区域, 自绘底色留在画布上。修法: 尺寸变更并沿祖先链重排后, 比较直接父级尺寸 —— 没变(固定行)只重绘新旧元素矩形的并集(`XWnd_RedrawRect`, 外扩 2px); 父级尺寸变了(Auto 链整体移动)才整窗重绘。布局壳是透明的, 重绘父元素擦不掉旧像素。踩坑记入第八节 200。
  - **进基础3时分栏左右跳动**(`resizable.go` 的 `mainSize`): 隐藏页上保留的旧宽/旧高让第一次 `syncLayout` 按旧主轴算像素宽, 父级重排后又按新主轴算回来, 日志里主尺寸在 1144/1086 间交替 4 次(约 50ms), 分隔条来回跳。修法: 主轴尺寸取自身与直接父级的较小值 —— Fill 时父级是真实可用空间, 带外边距/Fixed 时自身更小仍以自身为准; 第一次 sync 就按正确宽度落位。踩坑记入第八节 201。
  - **验收**: `go build ./...` / `go vet ./...` / `go test ./...` 全绿; 临时项目 77 个可安装名逐个 `add` + `go build ./ui` 及 `add --all` 通过; demo 150% DPI 亮/暗实测 —— 父项全选→取消全选→单击子项半选, 每次操作后立即截图均为干净终态(修复前残留中间灰, 强制 MouseMove 后才正常); 运行时尺寸按钮 Default→Lg→Xs 切换后旧尺寸残影消失(亮/暗); 基础3 进出页的调试日志显示主尺寸恒为 1086、面板宽只应用一次, 分隔条不再跳动。
  - **登记**: 本次改了运行时 `anim.go` 与组件 `resizable.go` / `group.go`, **发布时必须照常把 `registry.runtime` 抬到新 tag**(本次未打 tag, 暂不动); `cliChange` 不动(CLI 行为未改)。

- ✅ **Checkbox 语义补齐 + CheckboxGroup / Field 状态联动 + Button 运行时尺寸与链接**(2026-11-14, 用户提供的可实现项清单):
  - **Checkbox**: 补 `WithCheckboxChecked`(defaultChecked)/`WithCheckboxReadOnly`/`WithCheckboxDisabled` 与运行时 `SetReadOnly`/`SetDisabled`;新增可否决的 `OnCheckedChange(func(checked bool) bool)` —— 鼠标/空格/`Toggle` 走同一条路径, 任一回调返回 false 即取消本次切换, 程序化 `SetChecked` 不经过否决;只读保留焦点与键盘可达性(不同于 `Enable(false)`);纯指示器(无文字)默认元素 40×32, 点击热区约等于 `after:-inset-x-3 -inset-y-2`;有文字时按文字自动量宽(新增 `FitWidth`);`SetFocusRingProxy` 把键盘焦点环交给外层卡片/FieldLabel(对应上游 `group-has-[:focus-visible]/field-label:ring-0`);选中/未选配色改用 `xui.HoverItem` + `Fade` 过渡(transition-colors)。
  - **CheckboxGroup**(`components/checkboxgroup.go`): 竖向组 + `Add(value,text,opts...)` / `Attach(c,value)` / `SetParent(parentCheckbox)` + `Values/SetValues/OnChange`;父项三态(全选/半选/未选)与子项双向联动, 组值只在集合真正变化时通知;`SetDisabled/SetInvalid/SetSpacing/SetFocusRingProxy` 级联条目;实现 `FieldControl`, 可被 Field 直接 `Attach`。
  - **Field 联动**: 导出 `FieldControl` 接口(`SetFieldState(invalid, disabled)` + `FieldDisabled() bool`), 内置 19 个控件全部实现 —— 单组件安装时 Field 不需要 import 具体控件;`Field.Attach(controls...)` 接上后 `SetInvalid`/`SetDisabled` 级联, 字段禁用时保留控件原本的单独禁用状态, 重新启用不会误开;新增 `WithFieldDisabled` / `WithFieldFocusProxy`;标签/说明随字段禁用整体变淡。
  - **Button**: 运行时 `SetSize(ButtonSize)` 切高度档(方形档同步宽, 自动宽按钮重新量宽)并沿父链重排(共享 `reflowAfterResize`, 同 195 的祖先链);`WithButtonLoadingAtEnd` 把转圈放 inline-end(同时开启加载态), 另有 `WithButtonLoadingIcon` / `WithButtonLoadingColorFunc`;`NewLinkButton(x,y,cx,cy,text,url,parent,opts...)` = Link 变体 + 手型光标 + `ShellExecuteW` 打开 URL, `SetLinkURL/LinkURL` 运行时改地址;新增 `SetDisabled`/`Disabled` 与 `SetFieldState`;普通控件默认箭头, `UsePointerCursor(true)` 全局改手型(`components/cursor.go`), 禁用控件恒 not-allowed。
  - **踩到的坑**: 原生 Check 按钮在 `XE_BUTTON_CHECK` 到达前**已经改完勾选位**, 事件没有取消能力 —— readOnly 与否决只能在事件里 `SetCheck(!bCheck)` 回滚(不确定态一并恢复)并补 `Redraw`, 否则界面停在按下态(第八节 198)。
  - **登记**: `registry.json` 把 `cursor.go` 加进 button / checkbox / radio / radio-group / switch / input-group / sidebar, `checkboxgroup.go` 加进 checkbox(`deps` 仍为空);`runtime` / `cliChange` 不动(仅组件与文档改动, 未打 tag)。
  - **demo**: 基础1 新增"运行时尺寸 / 尾部加载 / 外部链接"一行(SetSize 循环、inline-end 红色转圈、shadcn 文档链接);表单3 的邮箱字段接 `Attach` + 字段级禁用按钮, 用户名走 `SetInvalid` 级联;表单5 新增复选组(父项全选/半选 + 组值)、只读/否决、纯指示器热区, 选择卡片与 FieldLabel 改由卡片代理焦点环。
  - **验收**: `go build ./...` / `go vet ./...` / `go test ./...` 全绿;临时项目把 `xui list` 的全部 77 个可安装名逐个单独 `add` + `go build ./ui`(再加 `add --all` 全量)全部通过;demo 150% DPI 亮/暗实测 —— inline-end 转圈出现、SetSize 高度档切换且行/卡片跟随重排、字段禁用连标签一起变淡、Attach 后 Invalid 级联、复选组父项全选/取消/半选与组值同步、只读与否决点击不改变、纯指示器在 16px 方框外约 30px 处仍可点、选择卡片整卡可选中、暗色下指示器与禁用组无残留底色。

- ✅ **本地 shadcn 参照项目切到 base-nova**(2026-11-14, 参照策略调整):
  - **动因**: 上游新组件(combobox / questionnaire / message-scroller)三种变体已齐发, 且 radix 变体在 Radix 缺原语时同样直接用 `@base-ui/react` / `@shadcn/react`; 参照项目留在 `radix-nova` 会让"本地唯一权威"与 base 文档混用。视觉令牌两边同源(nova), 切换只换无头原语, 既有 xui 组件不做复核。
  - **改动**: `D:\GOProject\src\ui\shadcn` 的 `components.json` 改 `base-nova`; 39 个已装组件按 base 重装(`@base-ui/react` 进依赖), 并补装 `combobox` / `questionnaire` / `message-scroller`(`@shadcn/react`)。App.tsx 迁移: 17 处 `asChild` → `render={<Button/>}`; Tabs `forceMount` → `keepMounted`(不再需要 `data-[state=inactive]:hidden`); Accordion `type="single|multiple"` + 字符串 `defaultValue` → `multiple` + 数组; Slider `onValueChange` 收窄 `number | readonly number[]`; Collapsible 箭头 `group-data-[state=open]` → `group-data-[panel-open]`; scroll-area 生成文件的未用 React 导入删除。
  - **验证**: `pnpm build` 通过; headless Chrome 截图 base / 表单 / 反馈三页渲染正常(按钮、输入组下拉、Select、手风琴、触发器均正常)。切换前的 radix 版本留在该目录的 git 历史(`dc71d82`, 切换提交 `5e54b35`)。
  - **边界**: DESIGN 各组件参考列里的 `radix-nova` 是旧批次的历史出处, 不据此回改; AGENTS / HANDOFF 已写明"新组件/新交互一律对照 base"。

- ✅ **Combobox 对齐上游 base 新增细节: chips / 清除钮 / autoHighlight**(2026-11-14, 参 shadcn base combobox 文档):
  - **chips 多选**: `WithComboboxChips`(需配 `WithComboboxMultiple`)把触发区从"首个值 +N"换成 chips —— 几何对齐 base-nova(`bg-muted` / 高 21 / `text-xs` 12 / `rounded-sm` / `px-1.5`, 容器 gap 4、有 chip 时左右内距 4);每枚右侧 × 单独移除(× 半透明, 悬停过渡到全色),搜索框为空时退格删末尾;上游容器是多行换行、触发区会长高,本库触发区高度固定(布局链 32/28),放不下的合并成 `+N` 标记(标记不可移除, 点击照常开弹层)。
  - **清除钮**: `WithComboboxClear` —— 有选中值时在触发区右侧画 X(ghost 按钮的 hover 底 + 图标提亮),并像上游一样**隐藏下拉箭头**;点击清空全部选中值并触发 `OnChange`(单选/多选都生效);无值时仍显示箭头。命中块与 chip × 都在触发区 `LButtonUp` 里优先于"打开弹层"处理。
  - **autoHighlight**: `WithComboboxAutoHighlight(bool)` —— 过滤后是否自动高亮第一条匹配项。**默认保持 true**(本库既有语义: 打完字 Enter 直接选首条);传 false 对齐上游 base 默认(打字不移动高亮,需 ↓/Home/End 或悬停才点亮)。打开/清空搜索词时仍定位选中项。
  - **itemToStringValue ≈ Text/Value**: `SelectItem.Text` 是显示/搜索标签(空时回落到 `Value`), `Value` 是程序侧值 —— 对应上游 `itemToStringLabel` / `itemToStringValue`;`triggerText` / chips / 条目绘制 / 过滤统一走回落,只填 Value 的条目不再显示空文本。
  - **验收**: 新增 `TestComboboxAutoHighlightOff`(过滤不高亮 → ↓ 落首条 → 再过滤清空 → 清空搜索词回选中项),既有高亮用例显式开 autoHighlight;`go build ./...` / `go vet ./...` / `go test ./...` 全绿。demo 表单2 自动补全卡新增 chips / 清除钮 / autoHighlight 关闭三例;150% DPI 亮暗截图 + 真实点击实测:Golang chip 的 × 移除、清除钮清空后恢复箭头、chips 弹层里退格删末尾(Python/Rust 各一次)、autoHighlight 关闭时输入 `n` 无高亮、↓ 后 Next.js 行出现 bg-accent、Enter 选中关闭;chip × 悬停墨迹由 127 → 5(近黑)。临时探针实测窄宽:260 宽 `TypeScript × Golang × +4`、160 宽 `+6`、110 宽 `+3`,长标签单条也折叠为 `+N` 且清除钮让位正常。
  - **登记**: 无新增文件、无 `registry.json` 改动(仍为 combobox_search.go 闭包);`runtime` / `cliChange` 不动(未打 tag)。

- ✅ **v0.13.0 发布(2026-11-11)**: 新增上游 `message-scroller` / `questionnaire` 两个组件, 运行时补 `xui.VStack` / `xui.FocusElement`, 修复 Bubble 流式 `SetText`, demo 拆成一页一文件; 组件与运行时 API 变更走 minor, **无破坏性变更**。
  - **顺序**: 组件与文档提交 → 版本示例 + `fallbackXuiVersion` 提交(`0255b9c`)→ 轻量 tag `v0.13.0`(指向 `0255b9c`)→ `registry.runtime` 抬到 v0.13.0(`7fd6fac`, tag 之后); `cliChange` 保持 `v0.11.0`(本次未改 CLI 命令行为 / 内嵌模板 / 资源, 机械抬 fallback 与 runtime 按约定不算 CLI 改动)。
  - **推送**: `git push origin main v0.13.0` 四个远端全部成功(GitHub / Gitee / GitCode / cnb.cool)。数据源是 main, 推送当刻新组件与设计文档即对用户生效, 不等 tag; 没有语义翻转或类型改名, 无需迁移。
  - **Release**: https://github.com/twgh/xui/releases/tag/v0.13.0 , 名称 `v0.13.0 — 会话滚动容器 / 多步问卷 / 流式气泡修复`; name/body 用 `[IO.File]::ReadAllText(..., UTF8)` 读文件、转 UTF-8 字节 POST(本次 `gh auth token` 可取到 token; `git credential fill` 在 PowerShell 管道里报 "missing protocol field", 改用 gh 取), 线上校验名称、正文与 `.verify/v0.13.0.md` 逐字一致, `draft=false / prerelease=false`。
  - **下限回归**: 临时项目 `go mod edit -require=github.com/twgh/xui@v0.13.0` → 本地 registry `add --all` → `go mod tidy && go build ./ui` 通过。踩到两个本地环境问题: ① PowerShell 里 `-require=...` 不带引号会被拆成 `-require=github` + `com/...`(报 `need path@version`), 参数要用单引号包住; ② `GOPROXY=direct` 时校验走 `sum.golang.org` 的 IPv6 超时, 加 `GOSUMDB=off` 后通过(仅临时项目, 不进仓库)。临时项目仍需 `GOWORK=off`, 否则受工作区 `go.work` 影响。
  - **线上校验**: GitHub `main` 的 `registry.json` 为 `runtime=v0.13.0 / cliChange=v0.11.0`; README 两处版本示例(旧值零残留)与 `fallbackXuiVersion` 已指向 v0.13.0; tag `refs/tags/v0.13.0` = `0255b9c`; notes 草稿在 `.verify/v0.13.0.md`。
  - **CI**: 本次 push 的 `Build & test` / `Registry closure` 均为 success(后者按 `runtime=v0.13.0` 的已发布 tag 取运行时逐组件编译)。

- ✅ **新增上游 `questionnaire`(多步问卷)**(2026-11-11, HANDOFF 待办「Questionnaire」):
  - **组件**: `components/questionnaire.go` —— 根 = 进度 → 当前题 → 动作行, 题间 gap-16、选项间 gap-8; 选项行是自绘命中区(最小高 44 / 圆角边框 / 指示器 16 / 标题 14 medium + 描述 + 快捷键角标 20, 悬停与选中叠 muted, 校验失败红边 + 红色文案); 单选点行即换选、多选切换; 可选自由输入是原生 `Input`; 动作行 = Previous / Skip(仅可选题)/ Next / Submit(最后一题), 空文案回落默认。
  - **语义**: 对齐 `@shadcn/react` questionnaire 无头原语 —— 必答题未作答时 Next/Ctrl+Enter 触发校验并聚焦首项; 可选题必须显式 Skip(答案清空, 自由输入文字保留、再输入即恢复 answered); 字母 A-Z / 数字 1-9 快捷键每题独立分配、禁用项不占号、只选中不前进; ↑/↓ 在选项间移动(单选顺带选中、跳过禁用), ←/→ 切题, Enter 在已选/已填写时继续, Ctrl+Enter 随时校验并继续/提交, 输入框聚焦时快捷键让位; 提交只带"有答案且未被跳过"的题; 条件题 `SetItemDisabled` 整体退出进度/导航/校验/提交; `SetItem` 外部受控跳题不校验; `Answers` / `Status` / `Reset` / `OnSubmit` / `OnStatusChange` / `OnItemChange` 完整。
  - **踩到的坑**: ① 选项行是 `LayoutEle`, 默认鼠标穿透, 必须 `EnableMouseThrough(false)` 才能点(第八节 185); ② 切题/重置时被 `Show(false)` 过的输入框、错误标签、动作按钮布局项类型变成 `Layout_Size_Disable`, `Show(true)` 不恢复 —— 重新显示要重写尺寸与声明再逐级 reflow(第八节 197), 错误标签在"校验失败 → 作答清错"时同理(不重写会让 Next 被顶回旧位置); ③ Auto 高的题容器在显隐切换后要沿祖先链重排(195); ④ 重排只改坐标不擦旧像素, 动作行随错误文案上移会留下按钮重影, 布局结束后要整窗重绘(102); ⑤ 绘制位置更新后命中区仍停在旧位置(点新位置没反应、点旧位置才触发), 隔一轮消息再排一次才重建命中映射(118 补充)。
  - **登记**: `registry.json` 加 kebab-case key `questionnaire`(`files: questionnaire.go`, `deps: button + input + label`), 可安装名 76 → 77(shadcn 官方 62 → 63); README 组件表、DESIGN 技术路线 / 语义表 / 第六节依赖 / 第七节差异(键盘焦点、自绘指示器)、HANDOFF 覆盖数字与页索引同步。`runtime` / `cliChange` 不动(未打 tag)。
  - **demo**: 新增「表单6」页(`XUI_HOME_PAGE=9`, 后续页顺延, 当前 0..24), 左卡上游英文三题问卷(单选带说明 / 多选 / 自由输入 / 字母快捷键 / 状态标签 / 重置), 右卡可选题 Skip + 开关启用的条件复查题 + 数字快捷键。
  - **验收**: `go build ./...` / `go vet ./...` / `go test ./...` 全绿(含 `questionnaire_test.go`: 快捷键分配与校验文案); 临时项目单独 `xui add questionnaire` + `go build ./ui` 通过(依赖闭包自动带 button / input / label), `add --all` 全量编译通过; demo 真实点击/键入 —— 快捷键选中、Enter 前进、必答校验红边与错误文案、作答后错误区收回且动作行随之上移(新位置可直接点, 无重影)、多选、Ctrl+Enter 与按钮两条提交路径(答案映射与跳过项排除)、重置恢复、条件题开关、Skip 到第 2 题后 Submit、输入框键入与快捷键让位; 150% DPI 亮/暗主题截图验收勾选、校验、动作按钮与进度。

- ✅ **demo helper 上移运行时: `xui.VStack` / `xui.FocusElement`**(2026-11-11, 用户确认上移建议):
  - **`xui.VStack`**(`container.go`): 宽 Weight + 高 Auto 的列(卡片列), 构造里在列宽确定 / 变化时把 Fill 子项锁成 Fixed(与 Card 头部 `syncTitleWidth` 同一套实测语义), 避免 Weight 宽不下发给嵌套布局的 Fill 子项、列里的 InputGroup / Collapsible 变 0 宽(DESIGN 59/101/129); `VStackWeight` 的注释改为"高自撑的卡片列用 VStack", 两种列的选择不再靠用户自己拼。
  - **`xui.FocusElement`**(`focus.go`): 先用 `HostWindowOf` 沿父链找宿主窗口, 再 `XWnd_SetFocusEle`; 不再直接 `XC_hWindowFromHWND(XWidget_GetHWND(ele))`, 元素在 ScrollArea / 弹层容器里时不会因映射不到窗口而静默失败。
  - **验收**: 探针: 列宽 444 → 544 时卡片 444 → 544、卡内输入框 412 → 512; ScrollArea 里的复选框 `FocusElement` 后 `XWnd_GetFocusEle` = 该元素且 `XEle_IsFocus` 为真; demo 全量替换 56 处 `col` → `xui.VStack`、2 处 `focusElement` → `xui.FocusElement`, `go build ./...` / `go vet ./...` / `go test ./...` 全绿。

- ✅ **demo 主源码按页面拆分文件**(2026-11-11, main.go 5153 行过大):
  - **拆分**: 一页一文件 —— `base1page.go`…`base4page.go` / `form1page.go`…`form5page.go` / `nav1page.go`…`nav6page.go` / `feed1page.go`…`feed3page.go` / `chartpage.go` / `datapage.go`(数据) / `datapage2.go`(数据2) / `iconpage.go`(对话两页原已独立); 两个数据页共用的任务表 helper 单独 `datatask.go`, `borderedBox` 归 main.go 的共享布局助手, 页专用 helper(弹出层与头像卡、轮播与分栏、choiceCard、可折叠、tray / Sheet / Drawer、虚拟表菜单与单元格、图标网格)随页文件走; 窗口骨架 / 主题 / 页签 / `row` / `colStretch` / `autoCard` / `newPage` 留在 main.go。
  - **结果**: main.go 5153 → 651 行, 最大页面文件 539 行(图标)、483 行(反馈2); 纯搬移, 无行为与布局改动。
  - **验收**: `go build ./...` / `go vet ./...` / `go test ./...` 全绿, `gofmt -l demo/*.go` 无输出; `XUI_HOME_PAGE=0` 启动正常(24 项页签与基础1 页面渲染), 页面函数的跨文件引用由编译覆盖。

- ✅ **修复 Bubble 流式 `SetText` 不长高 / 同高度不重绘**(2026-11-11, message-scroller 验收发现, 第八节 195/196):
  - **现象**: message-scroller demo 真实点击「发送」后, 回复气泡只显示到 "…as soon as the" 就停住; 探针确认空文本创建的气泡自身能从 36 长到 56, 但外层 Message / 滚动条目一直停在 27 高(气泡溢出条目)。
  - **根因**: ① 气泡 reflow 只对直接父级 `AdjustLayout`, xcgui 不会因子元素改尺寸自动重算 Auto 高的祖先; ② `SetText` 只排 reflow, 宽高没变时 reflow 提前返回, 没有 `Redraw`, 同折行高度内新增的文字永远不显示。
  - **修法**: `bubble.go` 改尺寸后沿父链逐级 `AdjustLayout` 到滚动框架(框架内容区交给框架排, 见 195); `SetText` 写完立刻 `Redraw(false)` 再异步 reflow(196); demo 的流式 tick 调整判断顺序, 把最后一个字符也写进去。
  - **验收**: 探针: 逐级重排后条目高度随气泡同步(空泡 62 / 两行 82); demo 真实键入 "stream anchor check" 并点发送, 回复完整显示, 逐字长高期间 u7 锚点保持不动; `go build ./...` / `go vet ./...` / `go test ./...` 全绿; 逐组件 `bubble` / `message-scroller` + `add --all` 安装编译通过。

- ✅ **新增上游 `message-scroller`(消息滚动容器)**(2026-11-11, HANDOFF 待办「Message Scroller」):
  - **组件**: `components/messagescroller.go` —— 根(纯 Element)= 滚动视口(`ScrollArea`)+ 悬浮按钮; `AddItem(id, scrollAnchor)` / `PrependItem` 注册条目, 条目宽铺满、高自撑。行为对齐 `@shadcn/react` 的 message-scroller: `autoScroll` 默认关, 开启后**只在贴底时跟随**新内容, 任意上滚立即放手、回底重新跟随; 追加新轮次(锚点)时把该轮第一个锚点顶到视口顶部、上方保留上一条 64px(流式回复在下方长高时锚点不动), 贴底一次追加多个轮次则直接贴底; 前置历史默认保持视口内容不跳; 首次落点 end/start/last-anchor; 浮动按钮只在对应方向还能滚时出现, 200ms 滑入 / 400ms 滑出, 点击 220ms 平滑滚到端点; `ScrollToMessage` 支持 start/center/end/nearest 对齐, `ScrollState` / `CurrentAnchorID` / `VisibleMessageIDs` + `OnScrollStateChange` / `OnVisibilityChange` 对应上游三个 hook。
  - **踩到的坑**: ① `ScrollPosYV` 按滚动单位(默认 20px/行)向下吸附(388→380、996→980), 锚点差 0~19px; 把滚动单位设 1px 后滚轮又只剩 3px/格 → 关吸附 + 组件自己接管 `AddEvent_MouseWheel` 按 60px/格滚并吞消息(第八节 193); ② 内容/尾部 spacer 改高后只排内容元素不会更新框架总大小, 必须内容与框架各 `AdjustLayout` 一次(第八节 194); ③ `InsertChild` 只能插游离元素, 条目先以 `hParent=0` 创建再插入; ④ `SetZOrder(0)` 是放到最底层, 悬浮按钮靠"视口之后创建"压在上层; ⑤ 状态回调/可见性在滚动事件里同步改 Label 文本会被当次绘制吞掉 → 两者都合并到下一轮消息循环再发; ⑥ `ScrollState.end` 是"还能向下滚"(上游 Scrollable 语义), 不是"已在底部", 跟随/按钮判断统一按 `atEnd = !end`; ⑦ 平滑滚动用 `PresenceOnce` + 代次号(每次点击新键, 用户滚轮立即作废当前动画), 不用常驻 `Presence` 键。
  - **登记**: `registry.json` 加 kebab-case key `message-scroller`(`files: messagescroller.go`, `deps: button + scroll-area`), 可安装名 75 → 76(shadcn 官方 61 → 62); README 组件表、DESIGN 语义表 / 映射表 / 第六节依赖 / 第七节差异、HANDOFF 覆盖数字与页索引同步。`runtime` / `cliChange` 不动(未打 tag)。
  - **验收**: `go build ./...` / `go vet ./...` / `go test ./...` 全绿; 临时项目单独 `xui add message-scroller` + `go build ./ui` 通过(依赖闭包自动带 button / scroll-area); demo 新增「对话2」页(`XUI_HOME_PAGE=22`, 图标页顺延 23): 发送 → 用户消息锚定到顶部、回复逐字流式长高时锚点保持, 滚到顶/底、跳到第 2 轮、载入更早历史(视口不动)均实测; 探针实测滚轮 60px/格、未贴底追加不跳、贴底追加跟随、前置历史前后 m0 的屏幕位置均为 -1352、浮动按钮 rect/alpha 进出场与点击后平滑滚动中间帧(336→408→505→567→602→624→634→636)、`ScrollPosYV` 1px 精确落位; 150% DPI 亮色截图验收布局与状态标签。虚拟化未做(上游也不含, 长会话请分页/虚表).

- ✅ **v0.12.0 发布(2026-11-10)**: 新增消息/聊天组 5 个组件, 两项破坏性改名(registry 键名对齐 shadcn、Go 类型 `ComboBox` → `NativeComboBox`), 对话组三处与 Combobox 两处高亮修复; 有组件 / API 变更走 minor。
  - **顺序**: 组件与文档提交 → 版本示例 + `fallbackXuiVersion` 提交(`1fee5ae`)→ 轻量 tag `v0.12.0`(指向 `1fee5ae`)→ `registry.runtime` 抬到 v0.12.0(`352cd1f`, tag 之后); `cliChange` 保持 v0.11.0(本次未改 CLI 命令行为 / 内嵌模板 / 资源, 机械抬 fallback 与 runtime 按约定不算 CLI 改动)。
  - **推送**: `git push origin main v0.12.0` 四个远端全部成功(GitHub / Gitee / GitCode / cnb.cool)。⚠️ 数据源是 main, **推送当刻两项破坏性改动即对用户生效**, 不等 tag; 告知写进 Release notes 首条(`xui add combobox` 含义翻转 + `ui.NewComboBox` 迁移), notes 草稿在 `.verify/v0.12.0.md`。
  - **Release**: https://github.com/twgh/xui/releases/tag/v0.12.0 , 名称 `v0.12.0 — 消息/聊天组 5 组件 / Combobox 键名与类型改名 / 弹层高亮修复`; name/body 用 `[IO.File]::ReadAllText(..., UTF8)` 读文件后 POST(本机 curl 有 schannel TLS 握手问题, 改用 PowerShell `Invoke-RestMethod`); 线上校验名称、tag、正文与草稿一致(归一化后同为 3256 字符, 长度口径差异来自 UTF-16 计数与末尾换行)。
  - **下限回归**: 临时项目 `go mod edit -require=github.com/twgh/xui@v0.12.0` → 本地 registry `add --all` → `go mod tidy && go build ./ui` 通过。默认 `goproxy.cn` 当时尚未收录新 tag(报 `INTERNAL_ERROR`), 且临时项目受 `go.work` 影响不能带 `-mod=mod` —— 改用 `GOWORK=off GOPROXY=direct` 后通过; CI 本次 push 的 `registry-closure` 亦为 success。
  - **线上校验**: GitHub `main` 的 `registry.json` 为 `runtime=v0.12.0 / cliChange=v0.11.0`; README 两处版本示例已指向 v0.12.0; tag `refs/tags/v0.12.0` = `1fee5ae`。

- ✅ **修 Combobox 打开时高亮永远落在第一项**(2026-11-10, 用户报障):
  - **现象**: 选中 Nuxt.js(勾在第三项)后再次点开弹层, bg-accent 却在 Next.js(第一项); 无论选中哪一项, 打开时高亮都固定在第一条, 勾与高亮对不上。鼠标悬停本身正常 —— 移到第二/三项灰底会跟着走, 停留 2 秒不回弹。
  - **根因**: `applyFilter()` 收尾无条件 `setActive(firstEnabled(0,1))`, 打开与清空搜索词都走这一条路径, 完全不看 `c.picked`。上一轮清掉跨开合残留的 `r.active` 之后, 只剩这一条"永远第一条"的初始高亮, 与选中项的勾分离就更显眼。
  - **修法**: 新增 `rowOfPicked()`(当前选中值对应的可见可高亮行; 多选取数据顺序里第一个已选中的) 与 `initialActive()`: 搜索词为空时优先落在选中项, 有搜索词时落到第一条匹配项, 选中项被过滤掉/禁用/不存在或无匹配时按 `firstEnabled` 回落到第一条(无匹配则不高亮)。`applyFilter()` 收尾改调 `setActive(c.initialActive(), false)`。语义写进 DESIGN 第四节末。
  - **依据**: 项目内 `Select` 已有"打开即把焦点放到选中项"(radix, DESIGN 第四节末 / `select.go` 的 `Open`), cmdk 也是用 `value` 驱动 `data-selected`; 过滤时仍高亮第一条匹配项, 保持"输入即过滤 + Enter 直接选中搜索结果"。
  - **验收**: 新增 `TestComboboxInitialActiveFollowsPicked`(打开 / 输入 / 清空 / 选中项不在结果 / 无匹配 五种落点) 与 `TestComboboxInitialActiveMultiple`(多选取首个已选中), 连同上一轮两条共 6 条全绿; `go build ./...` / `go vet ./...` / `go test ./...` 全绿。demo 重编译后按报障步骤实测(XUI_HOME_PAGE=5): 选 Nuxt.js → 重开, 四条竖线扫描的灰底只剩 `[642, 664]` 一段且与勾同在第三项; 输入 `sve` 后高亮落到唯一匹配项 SvelteKit; 退格清空搜索词后回到 Nuxt.js。未改 `registry.json` 与组件闭包, 无需逐组件安装回归。

- ✅ **修 Combobox 弹层重开后同时出现两条高亮**(2026-11-10, 用户报障):
  - **现象**: 单选先选第一项, 再打开选第二项, 第三次点开弹层时两个条目都有 bg-accent 悬浮背景(截图里 Next.js 与 SvelteKit 同时带灰底, SvelteKit 另带选中勾)。
  - **根因**: 弹层只 `popoverPanel.Hide()`, 行元素与 `comboboxRow.active` 跨开合保留; `applyFilter()` 收尾只把 `c.active` 置 -1 就调 `setActive(first)`, 而 `paintRow` 判的是 `r.active` —— 旧行的 true 没清, 新行又被点亮, 于是两条高亮并存。同理, 过滤时被隐藏的高亮行在清空搜索词后也会带着旧高亮重新出现。`Close()` 只 Hide、`setActive` 只清 `c.active` 指向的那一行, 都不构成兜底。
  - **修法**: 加 `clearActive()` —— 遍历 `rows` 把 `r.active` 置 false 并 Redraw 变化的行, 再置 `c.active = -1`; 在 `applyFilter()` 收尾替换原来那句 `c.active = -1`, 并在 `Open()` 的 `ShowAt` 之前、`Close()` 里各调一次(失焦关闭走 `popoverPanel.Hide`, 不经过 `Combobox.Close`; 显示前清一次可避免 `ShowAt` 到 `applyFilter` 之间闪一帧旧高亮)。
  - **验收**: 新增 `components/combobox_test.go` 两个纯状态机用例(重开弹层 / 过滤后清空搜索词); 把 `applyFilter` 临时改回旧写法实测两例都失败(`row 1 active = true` / `row 2 active = true`), 恢复修法后全绿; `go build ./...` / `go vet ./...` / `go test ./...` 全绿。demo 重编译后按报障步骤实测(选第一项 → 再打开选第二项 → 第三次打开), 150% DPI 截图按 x=800/900/1000/1100 四条竖线扫描, 高亮带只剩 `[597, 618]` 一段(第一项), SvelteKit 行只剩勾、底色纯白。未改 `registry.json` 与组件文件闭包, 无需逐组件安装回归。

- ✅ **修对话组三处: 附件虚线框四角、Trace 折叠箭头不可点/悬浮不变色**(2026-11-10, 用户报障):
  - **现象**: ① Attachment 的 idle 虚线边框在四个圆角处没有线(四角像被切掉); ② TraceCollapsible 点右侧 chevron 没反应, 必须点整行才展开/收起; ③ 悬浮在 chevron 上时箭头不跟着变色。
  - **根因**: ① `chatDashedBorder` 只沿四条直边布点, 圆角段直接留空 —— 卡片圆角 12, 四角空白在浅色底上很显眼; ② 尾部 chevron 是 `NewTraceCollapsible` 在建好触发条后追加的子元素, 触发条的 `bindChild` 没有覆盖它, 图标自己吞掉了悬停/点击(同第八节 140/158 的子元素吞事件); ③ chevron 的颜色函数写死成 `t.MutedForeground`, 没接触发条的 `colorOf`(行内其它图标/标题都走 `colorOf` 的悬停淡入)。
  - **修法**: ① 虚线框改成"四边 + 四段 1/4 圆弧", 圆弧按弧长用 `DrawLineF` 分段画短划(每段 dash 4 / gap 3), 四角连续; ② 建好 chevron 后调 `trigger.bindChild(arrow.Handle)`, 悬停变前景色、松开左键与原整行点击走同一条 `Toggle`; ③ chevron 的 `SetColorFunc` 改用 `tc.trigger.colorOf`, 与行内图标/标题同一条配色(悬停淡入前景色、error 转红)。
  - **验收**: `go build` / `go vet` / `go test ./components` 全绿, `add message` 与 `add --all` 安装编译回归通过; demo 重编译后 150% DPI 实测 —— idle 附件四角虚线连续(7× 放大确认右上角弧线上有 dash), 点 `Ran npm --version` 行尾 chevron 可展开(出现 `10.9.4`、chevron 转 90°)与再次收起, 无需点整行; 悬浮前后截图对比, 箭头像素由 muted 灰变为前景色近黑, 未悬停的上一行箭头保持灰色。

- ✅ **新增上游消息/聊天组 5 个组件: `marker` / `message` / `bubble` / `trace` / `attachment`**(2026-11-10, HANDOFF 待办首项):
  - **组件**: 共享基件 `components/chat.go`(自绘单行文本与图标、按单词边界折行与量高、微光文字、虚线边框) + 五个组件: `marker`(default / border 底边 1px / separator 两侧横线居中); `message`(MessageGroup gap-8; 页眉 → 头像槽 + 内容列 → 页脚, `align=end` 整行镜像; Header/Content/AvatarSlot/Footer 按需创建, `SetMetaFlush` 对应 ghost 的 px-0); `bubble`(7 变体、宽度上限父级 80%、ghost 全宽、`AddReaction` 叠边胶囊 + 点击、`WithBubbleOnClick`); `trace`(4 状态 + 标题微光 + `TraceCollapsible` 折叠段, deps `collapsible`); `attachment`(5 状态 / 3 尺寸 / 横竖朝向 / 动作钮, deps `button`)。
  - **踩到的坑**: ① xcgui 的 DrawText 按字符折行, 英文单词会被拦腰截断 → 气泡自绘按空格断词、超长单词硬切(中文不受影响); ② 消息 `align=end` 时内容列是 Weight 宽, 里面的 Fill 子项拿到 0 宽(同 101)→ 按列实际宽度锁 Fixed 并在尺寸事件里重算; ③ 水平主轴 Fill 会独占整行, Trace 标题与附件内容改用 Weight; ④ 子元素吞掉点击, Trace 整行点击由子元素转发; ⑤ Marker separator 用子项窗口坐标画在元素本地画布 → 减去元素窗口原点; ⑥ Attachment 垂直朝向改媒体宽度后 Auto 根不重新长高 → 改完媒体调 `chatReflow`; ⑦ 系统字体没有彩色 emoji 字形, 反应条改成文字胶囊(差异写进 DESIGN 第七节); ⑧ 上游的页眉/页脚在 MessageContent 里, 天然与内容列对齐 —— 本实现页眉/页脚是正文行外的整宽行, 有头像时文字会跑到头像下方, end 消息的页眉也要右对齐 → `syncMetaIndent` 按"头像宽 + 行间距"给内侧让位并在 `reflowBody` 里随缩放更新。
  - **验收**: `go build ./...` / `go vet ./...` / `go test ./...` 全绿; 临时项目 `add marker` / `message` / `bubble` / `trace` / `attachment` 各自 `go build ./ui` 与 `add --all` 全部通过; 150% DPI 亮/暗截图验收 —— 消息左右对齐与头像槽、7 种气泡、反应胶囊点击、三种 marker、trace 四态与折叠展开(chevron 旋转、内容出现)、附件 5 状态 / 3 尺寸 / 竖排组均正常; demo 新增「对话」页(`XUI_HOME_PAGE=21`, 图标页顺延 22)。
  - **登记**: `registry.json` 加 5 个 kebab-case key(每个的文件清单都带 `chat.go`; `trace` 另 deps `collapsible`, `attachment` 另 deps `button`), 总数 70 → 75; README 组件表、DESIGN 语义表 / 映射表 / 第六节 `chat.go` 与依赖 / 第七节差异、HANDOFF 覆盖数字与页索引同步。`runtime` / `cliChange` 保持 v0.11.0(无 CLI 改动, 未打新 tag)。

- ✅ **Go 类型 `ComboBox` 一族改名 `NativeComboBox`**(2026-11-07, 破坏性, 已本地提交未推送):
  - **现象**: `Combobox`(自动补全, = shadcn 文档名)与 `ComboBox`(原生载体)只差一个大写 B; 选项函数还有三对只差一个 box —— `WithComboPlaceholder/Size/Invalid` vs `WithComboboxPlaceholder/Size/Invalid`, 比类型名那对更容易敲错。
  - **改哪一侧**: 改原生载体。`Combobox` 等于 shadcn 文档名与刚定的 registry 键 `combobox`, 不能动; 原生载体的键已是 `native-combobox`, 按键名→类型名的机械映射(`native-select`→`NativeSelect`)就该是 `NativeComboBox`, 且 `NativeSelect` 已立"Native* = 原生载体"这一族 —— 它本身就嵌着这个类型。
  - **改名清单**: `ComboBox`→`NativeComboBox`、`NewComboBox`→`NewNativeComboBox`、`ComboBoxOption`→`NativeComboBoxOption`、`ComboBoxSize`→`NativeComboBoxSize`、`ComboSizeDefault/Sm`→`NativeComboBoxSizeDefault/Sm`、`WithComboPlaceholder/Size/Invalid`→`WithNativeComboBox*`。顺带修一处惯例不一致: 全仓库尺寸常量都跟类型同词干(`ButtonSizeSm` / `SelectSizeSm` / `ToggleSizeSm`), 只有这里是 `ComboBoxSize` 配 `ComboSizeSm`。`Combobox` 一侧一个字未动(它的尺寸用 `SelectSize`, 不受影响)。
  - **没动的**: `*widget.ComboBox` 嵌入字段与 `widget.NewComboBox` / `xc.XComboBox_*` 原生 API; 文件名 `combobox.go` / `combobox_search.go`; 散文里"原生 ComboBox"一律保留(指 xcgui 控件), 只把指代 xui 组件的注释与文档改口径(README 2 处 + DESIGN 13 处 + DESIGN-PITFALLS 5 处, 以及各组件文件里的散文注释; DESIGN 第八节索引 135 与 PITFALLS 标题同步改)。机械改名一度误伤 `widget.NewComboBox`, 已修回并全库 grep 复核残留的 `ComboBox` 全部确指原生控件。
  - **破坏点(实测)**: 类型定义在**拷给用户的组件源码**里、不在运行时模块, 所以 `xui update` 一拉, 用户自己写的 `ui.NewComboBox(...)` 直接编译不过 —— 临时项目实测退出码 1, 报 `undefined: ui.NewComboBox (but have NewCombobox)`; 换成 `ui.NewNativeComboBox` 退出码 0。**告知里要写明别顺着编译器提示改成 `NewCombobox`**(那是自动补全, 语义不同)。另: `NativeSelect` 的嵌入字段随之从 `n.ComboBox` 变成 `n.NativeComboBox`, 而 `n.ComboBox` 之后会 promoted 到 widget 层 —— 老代码若这么写会静默换语义。按约定不加兼容别名。下游 sitless / myapp 的应用代码(`ui/` 之外)grep 零调用, 只有拷过去的注释。
  - **验收**: `go build ./...` / `go vet ./...` / `go test ./...` 全绿; demo 交叉编译出 exe 通过; 临时项目逐组件 `native-combobox` / `native-select` / `combobox` / `select` 各自 `add` + `go build ./ui` 通过, `add --all` + `go build ./ui` 通过。
  - **推送**: 与下面的键名交换**同一次推送**, 告知里两条都要写; 数据源是 main, 推送即生效, 不等 tag。

- ✅ **registry 键名与 shadcn 文档路径对齐: `combobox` / `native-combobox`**(2026-11-07, 破坏性, 已本地提交未推送):
  - **现象**: `xui add combobox` 装到的是原生 ComboBox 载体, 而 shadcn 文档的 Combobox(输入即过滤的建议列表)要敲 `combobox-search` —— 与"组件 key 与 shadcn 文档路径同名"的约定冲突。
  - **修法**: 键交换 —— `combobox-search` → `combobox`(combobox_search.go 闭包), 原 `combobox` → `native-combobox`(combobox.go 闭包, 与 `native-select` 同族), `native-select.deps` 跟着改。**文件名与 Go 类型名一律不动**: `.xui-manifest.json` 记的是文件名 → sha256, `installedComponents` 按 files 是否齐全判定, 改文件名会让老项目的"本地改过"判定失效; 改类型名破坏的是下游源码。跟随更新 `select_model.go` 注释、README 组件表补 `xui add` 名、CLI 归一化测试 fixture 换成 combobox / native-combobox 这对同族名。
  - **破坏点**: `xui add combobox` 含义翻转(老用户敲同一命令会装到自动补全); `combobox-search` / `comboboxsearch` 变成未知组件, 退出码 1, 且编辑距离超阈值不给候选。按"不留 legacy 别名"的约定没加兼容键。
  - **老项目不受影响(实测)**: 模拟只装过旧 `combobox` 的项目(本地仅 combobox.go / group.go / press.go / scrollbar.go / tooltip.go), 改名后 `xui update` 无参数只报这 5 个文件"已一致", 不会把自动补全那套误判成已安装; 手动改过 combobox.go 再 update, 仍正确报"本地已修改, 跳过"且改动保留。
  - **验收**: `go build ./...` / `go vet ./...` / `go test ./...` 全绿(TestLookupComponent 覆盖精确名 `combobox` 不被 `native-combobox` 抢走); `xui list` 四个键的文件闭包正确; 临时项目逐组件 `combobox` / `native-combobox` / `native-select` / `select` 各自 `add` + `go build ./ui` 通过, `add --all` + `go build ./ui` 通过; `add combobox --dry-run` 出的是 combobox_search.go 闭包。
  - **生效时机与版本账**: 数据源是 `main`, **本提交推送后 `xui add combobox` 的含义立刻翻转, 不等 tag** —— 推送前先备好告知。`runtime` / `cliChange` 保持 v0.11.0(registry 属数据源、CLI 逻辑未改); 配套 tag 发布时按流程抬 `runtime`, `cliChange` 不抬。

- ✅ **v0.11.0 发布(2026-11-07)**: DataTable 分页 / 虚拟滚动双模式与枚举 / 数值编辑，Tree 勾选，Label 自动折行，CLI 升级提示收敛到 `cliChange`，窗口拖动透明闪烁修复，走 minor(组件 / API 变更)。
  - **顺序**: 组件与文档提交 → 版本示例 + `fallbackXuiVersion` 提交(`e9449f1`)→ 轻量 tag `v0.11.0` → `runtime` + `cliChange` 抬到 v0.11.0(`18f2bc5`, tag 之后)。
  - **推送**: `git push origin main v0.11.0` 四个远端全部成功(GitHub / Gitee / GitCode / cnb.cool)。
  - **Release**: https://github.com/twgh/xui/releases/tag/v0.11.0 , 名称 `v0.11.0 — DataTable 虚拟滚动 / 类型化编辑 / Tree 勾选`; 用 `git credential fill` 取 token 后 `Invoke-RestMethod` 创建(name/body 用 `[IO.File]::ReadAllText(..., UTF8)` 读, 线上校验名称 / 正文与草稿一致)。
  - **下限回归**: 临时项目 `go mod edit -require=github.com/twgh/xui@v0.11.0` → 本地 registry `add --all` → `go mod tidy && go build -mod=mod ./ui` 通过(默认代理已收录新 tag)。

- ✅ **DataTable 金额列只允许数值输入**(2026-11-07, 用户建议):
  - **API**: `DataColumn.EditNumeric`: 输入过程中只保留数字 / 最多一个小数点 / 开头负号, 非数字字符直接丢弃; 提交时至少一位数字才落盘(空 / 只有符号不写回); 加载原值不经过过滤, 带格式的旧值不会被静默改写。
  - **实现**: 编辑器 `Input.OnChange` 里过滤并用 `editorSyncing` 防止递归; 提交 `commitCellEdit` 再做一次 `dataNumericOK` 校验。
  - **demo**: 「数据2」页金额列开启 `EditNumeric`; 文本列仍是普通编辑。
  - **验收**: 150% DPI, 双击金额输入 `abc12.3.4x` → 显示 `12.34`, 提交后单元格为 `12.34`; 只输入 `.` 提交被拒绝并保持原值; `-5.5` 可输入; `go build ./...` / `go vet ./...` / `go test ./...` 全绿; 逐组件 `data-table` + `add --all` 编译通过。

- ✅ **DataTable 枚举列改为固定选项编辑**(2026-11-07, 用户建议):
  - **背景**: 状态 / 优先级这类列双击后弹自由文本输入框, 用户可以输入任意值, demo 只能在 `OnCellEdit` 里拒绝非法值。
  - **API**: `DataColumn.EditOptions []string`: 非空时**单击**弹选择菜单(当前值带勾), 选中立即提交, 不再出现文本输入框; 空 = 普通文本编辑, `ReadOnly` 优先; 双击固定选项列不再进入文本编辑。
  - **实现**: 菜单**等鼠标左键松开后**再打开(16ms 轮询 + 10ms 宽限, 避开双击第二次按下的松开消息), 锚定在单元格下方; 提交仍走 `OnCellEdit` 门控 + `setCellValue`, 分页 / 虚拟滚动共用。
  - **修坑**: 首版在双击消息后立即弹菜单, 底部行菜单向上翻到光标下时, 同一次双击的松开会直接选中第一项并关掉菜单(用户看不到菜单); 改为等键抬起后再弹。
  - **demo**: 「数据」「数据2」页的状态 / 优先级配 `EditOptions`; 标题 / 金额仍是文本编辑。
  - **验收**: 150% DPI, 两页单击状态 / 优先级弹固定选项菜单并更新徽章 / 图标; 标题等文本列仍双击弹输入框; 底部行单击会先滚到完整可见, 菜单保持打开; `go build ./...` / `go vet ./...` / `go test ./...` 全绿; 逐组件 `data-table` + `add --all` 编译通过。

- ✅ **DataTable 滚动到非整行位置后双击编辑, 输入框上移**(2026-11-07, 用户截图报障, DESIGN 192):
  - **现象**: 拖动滚动条停在非整行位置(首行只露出一部分), 双击一个完全可见的单元格, 输入框整体上移约半行, 与单元格错位。
  - **根因**: 编辑几何用 `(pt.Y-top)%rh` 反推行顶, 隐含假设滚动偏移是行高整数倍; 滚动条可停在任意像素。
  - **修法**: 用 `GetViewPosV()` 的真实滚动偏移 + `HitTestOffset` 的行号算行顶(`top + row*rh - scroll`); 首/末行被视口裁掉时先 `VisibleRow(row)` 再重算。
  - **验收**: 150% DPI, 数据2 页滚动条拖到约第 37612 行(首行部分可见), 双击优先级格 —— 修复前输入框上移半行, 修复后与单元格重合; `go build ./...` / `go vet ./...` / `go test ./...` 全绿.

- ✅ **DataTable 双击勾选框只响应一次**(2026-11-07, 用户报障, DESIGN 170):
  - **现象**: 勾选列里双击复选框, 期望"先勾选再取消"(两次点击), 实际只切换一次; 与之前 Tree 勾选框的问题相同。
  - **根因**: 连点的第二下是 `WM_LBUTTONDBLCLK`, 原生 List 不再派发第二次 `LButtonDown`; 只绑 `LButtonDown` 时第二次切换丢失。
  - **修法**: 勾选模式额外注册 `AddEvent_LButtonDBClick`; 命中第 0 列(勾选列)时 `*pbHandled=true` 吞掉双击并再切一次勾选, 非勾选列直接返回 —— 单元格编辑的双击回调不受影响(同 DESIGN-PITFALLS 170 的 Tree 做法)。
  - **验收**: 150% DPI 探针(分页 / 虚拟滚动两种模式)—— 未选行双击最终未选(勾→取消), 已选行双击最终已选(取消→勾), 单击仍正常, 双击标题仍进编辑; `go build ./...` / `go vet ./...` / `go test ./...` 全绿.

- ✅ **DataTable 双模式: 分页(默认) + 虚拟滚动(`WithDataTableVirtualScroll`)**(2026-11-07, 用户要求两种模式并存):
  - **能力**: `Table` 增加原生虚表承载(行数在外部, 只在可见行模板创建/复用时填文本); `DataTable` 新增 `WithDataTableVirtualScroll`: 一次展示全部筛选结果, 页脚只留总行数 / 勾选统计, 分页控件隐藏, `SetPage` / `PageCount` / `OnPageChange` 在虚拟模式下不生效(排序 / 筛选 / 换数据回到顶部); 排序 / 筛选 / 勾选 / 编辑 / 列显隐 / 空状态与分页共用同一套逻辑.
  - **修坑**: ① 虚表没有数据适配器, 编辑清格改走 `refreshVirtual`(文本 provider 对编辑格返回空串), 滚动(滚轮 / 拖滚动条 / 键盘)统一挂 `ScrollView_Scroll_V` 先落盘; ② 虚拟模式布局最小高度不再按 pageSize 行算(否则短容器把页脚挤出可视区), cy=0 初始高度仍按 10 行; ③ 关键字筛选后补 `updateToolbar`, "重置"按钮按筛选状态出现.
  - **验收**: 探针 10k / 100k / 1M 行 —— 虚拟模式首帧 5ms、滚动 p50/p95 4.2/4.9ms、1M 行的原生行副本只 +2.4MB(业务数据仍在 Go, 约 187MB), 排序 / 筛选耗时与分页模式一致; 150% DPI 双表截图验收 —— 虚拟表跳到第 5000 行、勾选、双击编辑、滚轮滚动、Shift+排序、筛选 0 / 50 行、列显隐, 分页翻页 / 编辑均正常; `go build ./...` / `go vet ./...` / `go test ./...` 全绿; 逐组件 `table` / `data-table` + `add --all` 编译通过.
  - **demo**: 新增「数据2」页(10 万行虚拟滚动表, 勾选 / 双击编辑 / 排序 / 分面筛选 / 列显隐; 与「数据」页的分页表对照), 页签顺延为 0..21; 10 万行数据**首次进入该页才生成**, 默认启动不占这份内存(实测启动工作集 156.7MB, 进入后 177.8MB, 增量约 21MB)。
  - **登记**: README DataTable 行、DESIGN 差异表「DataTable(模式)」与 API 清单、HANDOFF 双模式口径同步; `registry.json` 未变(table.go / datatable.go 已在清单), 无 CLI 改动, 不打 tag.

- ✅ **修复阴影窗口拖动改大小时整窗闪透明**(2026-11-07, 用户报障):
  - **现象**: 在反馈2 页反复拖标题上沿改窗口大小, 拖动过程中窗口主体会闪现透明(露出背后的终端/桌面), 1~2 帧后恢复。
  - **根因**: 主窗口是 `Window_Transparent_Shadow` 分层窗口, 尺寸变化后要重新提交整张分层表面; xcgui 把这趟提交排进下一次重绘, 提交前 DWM 合成到的是空层, 于是整窗透明一帧。窗口级 `WndProc` 的 `WM_SIZE` 回调早于 xcgui 内部尺寸处理, 在那里同步重绘只能减少(53 → 11 帧)不能根除(见 DESIGN 第八节 191)。
  - **修法**: `NewAppWindow` 改在窗口 `AddEvent_Size`(事件总线在内部尺寸处理之后派发)里 `XWnd_Redraw(h, true)`, 每次尺寸变化都在同一消息内提交完整表面。
  - **验收**: 150% DPI, 反馈2 页, `ffmpeg ddagrab`(Desktop Duplication, DWM 合成后的真实画面) 60fps 录屏逐帧统计窗口中部亮度 —— 顶边连续拖动 9.5s/698 帧: 修复前亮色 53 帧掉到 85(露出背后窗口), 修复后亮色 / 暗色均 0 帧; 最大化还原、底边拖动无透帧; `go build/vet/test` 全绿, 逐组件 `window` + `add --all` 编译通过。
  - **登记**: DESIGN-PITFALLS 191 + DESIGN 第八节索引; `registry.json` 未变(window.go 已在清单), 无 CLI 改动, 不打 tag。

- ✅ **抽出通用的 `Label.SetAutoWrap()`**(2026-11-07, 用户建议):
  - **动机**: demo 的自动折行说明需要量 `WrappedHeight`、改高度、逐级 `AdjustLayout`, 是用户写长说明时反复遇到的样板; 放在 demo 里不可复用。
  - **API**: `components/label.go` 新增 `SetAutoWrap()`: 宽度确定后量折行高度, 写回元素高度 + 布局项 Fixed, 逐级通知祖先重排; 宽度 / 文本 / 字体变化时重新量。`SetText` 保持原生返回签名并触发重量; `SetWrap` 仍是"只换行、调用方管高度"。
  - **归一**: Alert / Dialog 原先各自复制的 12px 文字区 inset、4px 末行补高与祖先重排循环收进 label.go(`labelWrapInsetX/PadY`、`labelWrapHeight`、`reflowAfterTextHeight`), 行为不变, Alert 单测照旧。
  - **验收**: demo 数据页两条长说明改用 `SetAutoWrap` 后默认 2 / 3 行、拖窄到 1021 宽重排为 3 / 4 行且完整; 探针确认 `SetText` 后高度按内容 20 → 64 → 20; `go vet/test/build` 全绿; 逐组件 `label/alert/dialog/empty/field` 与 `add --all` 编译通过; `components/label_test.go` 覆盖整行取整与末行补高。
  - **登记**: README Label 行、DESIGN 组件解剖 / 差异表 / API 清单、HANDOFF 最近一批同步; `registry.json` 未变(label.go 已在清单, Alert/Dialog 已依赖 label), 无 CLI 改动, 不打 tag。

- ✅ **demo 数据页两条长说明自动折行**(2026-11-07, 用户报障):
  - **现象**: 数据表格 / 树形视图上方的说明只显示一行, 尾部是省略号, 后面的内容看不到。
  - **根因**: demo 的 `desc()` 固定高度 36; 主题 14px 文字的行高 20, 36 连两行都放不下, 原生 Button 只排一行并用省略号去尾。
  - **修法**: 数据页两条长说明改用 `Label.SetAutoWrap()`(抽取见上一条), 其它单行说明仍用 `desc()`。
  - **验收**: 150% DPI 亮色数据页截图 —— 默认 1176 宽时左侧数据表格说明完整折成 2 行、右侧树说明折成 3 行, 均无省略号; 把窗口拖窄到 1021 宽后两条说明重新折成 3 / 4 行且仍完整, 树/表格在说明长高后继续正常铺满剩余高度。

- ✅ **Tree 支持勾选模式(`WithTreeCheckable`)**(2026-11-07, HANDOFF 待办"tree 勾选与多选"):
  - **组件**: `components/tree.go` 增加构造选项 `WithTreeCheckable()`(模板必须在建树前确定); 项模板在 chevron 槽后加 16px 占位, 复选框由 `XE_TREE_DRAWITEM` 自绘(16×16 / 圆角 4; 未选 = border-input 空心 + 暗色 input/30 底, 选中 = primary 底 + primary-foreground 勾, 半选 = primary 底 + 减号); 新增 `Checked/SetChecked/CheckedKeys/OnCheckChange`。
  - **语义定死**: 状态按项 ID 存, 父节点由**直接子项**聚合(全勾 = 全选、有勾/有半选 = 半选); 点父节点级联全部后代, 半选父节点点一下落到全选; 点复选框在 `LButtonDown` 命中后 `*pbHandled=true` 吞消息, **不改变原生单选行**(复用 DESIGN 第八节 170 的做法); `CheckedKeys()` 返回前序快照(包含全选父节点, 半选父节点不包含); `OnCheckChange(id, checked)` 只回调被操作项, 级联变化用 `CheckedKeys()` 取完整集合。
  - **修复(用户报障)**: ① 在复选框位置双击会把项展开/收起 —— 原生 Tree 把第二次点击的 `LButtonDBClick` 当展开动作; ② 只吞消息不切勾选时, 双击只响应第一次, 用户要的是"双击 = 两次点击"。修法: 注册 `AddEvent_LButtonDBClick`, 命中复选框时先 `*pbHandled=true` 吞掉原生展开, 再照常 `toggleChecked`(第一次 `LButtonDown` 已切过一次); 验收: 150% DPI 亮色双击 `components` 复选框 —— 从半选变成全不选(先级联全选、再级联取消), 节点始终保持展开、子项可见、原生选中行不变; 同位置再双击仍回到全不选(双击是两次切换, 不是一次), 单点一次才恢复全选。
  - **验收**: `components/tree_test.go` 覆盖半选聚合与命中区不压 chevron/文字; 探针实测 —— 初始 `[]` → 勾 a 得 `[a c]`(r1 半选) → 勾 r1 得 `[r1 a c b]` → 删除未勾选的 b 后 r1 自动转全选 `[r1 a c]` → 清空 `[]`, 根级 r2 也在 `CheckedKeys` 里; 150% DPI 亮/暗截图 —— src/components 半选减号、button.go/README.md 全选、暗色下选中框转 primary 浅底深勾; 真实点击 table.go 勾选后选中行仍是 button.go, 点 components 级联全选/取消, 点 demo 的 chevron 只展开、不切勾选; `go build ./...` / `go vet ./...` / `go test ./...` 全绿; 逐组件 install tree + `add --all` 均编译通过。
  - **登记**: demo 数据页树改为勾选模式并预置半选/全选样例; README 组件表、DESIGN 第四节末语义表、HANDOFF 最近一批 / 待办、DESIGN-PITFALLS 170 同步; `registry.json` 的 tree 条目文件未变(仍是 `tree.go` + `scrollbar.go`), 无 CLI 改动, 不打 tag。

- ✅ **CLI 升级提示改为"只在真改了 CLI 时才提示";设计文档与组件同源**(2026-11-06, 用户报障):
  - **现象**: 组件批次一发 tag, 之后每条 `xui` 命令末尾都提示"xui 有新版 v0.9.0 → v0.10.0", 而 `cmd/xui` 那阵子一行没改 —— 用户以为自己错过了 CLI 的修复。
  - **根因**: 提示的依据是模块 `@latest` 解析到的 tag, 但 tag 里装的东西远不止 CLI:`init` / `add` 写进用户项目的 `DESIGN.md` / `DESIGN-PITFALLS.md` 是从**已安装 CLI 自己的模块目录**读的, 项目模板与 `app.ico` 也随 tag 走。所以"tag 更新"确实带着内容更新, 只是提示语把它说成了"CLI 有新版";而且只要版本落后, 每条命令都重复提示一次。
  - **修法**: ① 文档随数据源下发 —— `docContent` 改走 `src.read("docs/<name>")`(与组件同一个基址), 拉不通或代理回了非 markdown 页面才退回 CLI 自带的那份, 并在 stderr 说明用的是哪一份; ② `registry.json` 新增 `cliChange` = CLI 最后一次改动的 tag(校验同 `runtime`, 认不出 `vX.Y.Z` 就警告后忽略), 提示条件改成"装的版本低于 `cliChange`" —— 依据本来就随 registry.json 到手, 于是后台子进程 `__update-check`、`UserCacheDir/xui/update-check.json` 缓存与 24h TTL 整套删除; ③ `self-update --check` 报三行(当前 / 最新 tag / CLI 最后改动), `upgradable` 只在真有 CLI 改动时为真, 数据源没这个字段时退回比 tag 并说明是退路; ④ `info` 不再报"上次检查时间"(它离线, 拿不到依据), 改报 `noticeDisabled`;`list -j` 增加 `cliChange`; ⑤ 同源之后新增两处消歧: DESIGN 第五节删掉抄自 `--help` 的命令清单(只留三条入口 + 一句"清单以 `xui --help` 为准" —— 文档随 main 下发而二进制可能更旧, 抄一份就会跑到人前面), `ensureRuntime` 把运行时升到比 CLI 更新的 tag 时补一句 `noteVersionSplit`(go.mod 里的 `github.com/twgh/xui` 是运行时库, 与 CLI 二进制两个号, 不必为此升级 CLI)。
  - **验收**: 端到端 —— 临时数据源目录里给 `docs/DESIGN.md` 追加标记, `xui init ui` 装出来的 `ui/DESIGN.md` 带该标记;再改标记后 `xui update DESIGN.md` 输出"更新 …(版本升级)"并跟上;删掉源里的 `docs/` 后 `xui add DESIGN.md` 退回 CLI 自带版本并打印"没能从数据源拉到 … 这次用 CLI 自带的版本";源里塞一个 `<html>` 页也认出来、不写进项目。`self-update --check` 对 Gitee 镜像(还没同步新字段)答"数据源没声明(只能按最新 tag 判断)", 对本地源答"CLI 最后改动: v0.10.0"。单测: `TestUpdateNotice` 改按 `cliChange` 判定(含"落后好几个 tag 但 CLI 没改"不许提示), 新增 `TestParseRegistryCLIChange` / `TestDocContentFollowsSource`,`TestSelfUpdateCheckOnly` 与 `TestSelfUpdateCheckJSON` 各加"tag 新但 CLI 没变"两例, 删除缓存/探测三项。`go build ./...` / `go vet ./...` / `go test ./...` 全绿; 改了 `registry.json` 按固定流程跑下限回归(临时项目 `add --all` + `go build ./ui`)通过。

- ✅ **v0.10.0 发布(2026-11-05)**: 新增 status-bar 状态栏, 并修掉 Tooltip 的跟随 / 裁剪命中 / 滚动收起与抓手拖动气泡残留, 走 minor(组件变更)。
  - **顺序**: 组件与文档提交(`ca55bd7`)→ 版本示例 + `fallbackXuiVersion` 提交(`d9bc9e6`)→ 轻量 tag `v0.10.0` → `runtime` 抬到 v0.10.0(`a19c89d`, tag 之后)。
  - **推送**: `git push origin main v0.10.0` 四个远端全部成功(GitHub / Gitee / GitCode / cnb.cool)。
  - **Release**: https://github.com/twgh/xui/releases/tag/v0.10.0 , 名称 `v0.10.0 — StatusBar 状态栏 / Tooltip 跟随与命中修复`; 本机 `gh` token 失效, 按 HANDOFF 用 `git credential fill` 取 token 后 `Invoke-RestMethod` 创建(name/body 用 `[IO.File]::ReadAllText(..., UTF8)` 读)。
  - **下限回归**: 临时项目 `go mod edit -require=github.com/twgh/xui@v0.10.0` → 本地 registry `add --all` → `go mod tidy && go build -mod=mod ./ui` 通过(默认代理已收录新 tag, 不用 `GOPROXY=direct`)。

- ✅ **调整 `status-bar` 尺寸抓手: 贴到窗口右下角, 并缩成 16×16 方块**(2026-11-05, 用户报障):
  - **现象**: 右下角那三条斜线离窗口角还有一截(实测离右边 9 逻辑像素、离底 6), 得往右挪才"对上角"; 抓手跟整条一样高(28), hover 高亮在右端竖出一道高高的色块。
  - **根因**: 抓手是条里的最后一个布局项, 条的右内边距 8 把它推离窗口边; 元素高度又直接用了整条高。
  - **修法**: 抓手外面套一个整条高的 `LayoutEle` 容器并 `SetAlignV(Layout_Align_Bottom)`, 抓手本体改成 16×16 贴底; 条的右侧内边距在抓手启用时收到 0(`gripPadRight`), `SetGrip` 切换时同步改内边距并连容器一起显隐(只隐抓手会让中槽一直偏半个抓手宽)。抓手不再顶到条的上沿, 也就去掉了原来补画顶边那一步。
  - **验收**: 探针读回条 `(8,0)-(392,28)`、抓手 `(376,12)-(392,28)` = 16×16 且右边/底边与条严丝合缝; 150% DPI 截图里三条斜线离窗口角约 3 逻辑像素。`go build ./...` / `go vet ./...` / `go test ./...` 全绿。

- ✅ **修复 `Tooltip`: 弹出后滚动页面, 气泡不收起**(2026-11-05, 用户报障, 见 DESIGN 第八节 190):
  - **现象**: 悬停控件弹出提示后直接滚轮翻页, 气泡留在原地, 而它描述的控件已经被滚走。
  - **根因**: 内容位移不产生鼠标事件 —— 滚动期间没有 `MouseMove`, 元素级 `MouseLeave` 与窗口级 `hitTest` 都不触发, "按事件隐藏"的链路整体失效。
  - **修法**: 宿主窗口(`watchHost`)挂一次 `AddEvent_MouseWheel`, 滚轮一到就收起当前气泡并取消排队中的延迟显示; 与浏览器 tooltip 的"滚动即消失"一致。
  - **验收**: 150% DPI 亮色, 表单2 页用 `Tooltip.Show` 程序化弹出"切换运行时环境"(截图确认在屏), 在页面上滚 5 格后再截图 —— 气泡消失, 页面区域像素对比 2169 点变化证明确实滚动了。`go build ./...` / `go vet ./...` / `go test ./...` 全绿。

- ✅ **修复 `Tooltip`: 滚出视口的控件会在视口外弹提示**(2026-11-05, 用户报障, 见 DESIGN 第八节 189):
  - **现象**: 表单2 页滚到末尾再往上滚两下, 光标放到标签栏 / 标题栏一带, 直接弹出页面顶部那个默认尺寸 ComboBox 的提示("切换运行时环境"), 光标下面并没有该控件。
  - **根因**: 窗口级命中测试(`hitTest`)只判"点在元素矩形内 + 可见", 而 `XEle_GetWndClientRect` 给的是**未裁剪**矩形 —— 滚出 ScrollArea 视口的控件坐标仍在内容位置上(正好落在标签栏那一带);滚动不影响 `XWidget_IsShow`, 原有的可见性判断挡不住。
  - **修法**: 命中后沿父元素链补一次裁剪判定 `clippedByAncestor`(点必须同时落在每个有尺寸祖先的矩形内), 视口外的部分不再参与命中, 元素只在自己露出来的区域响应。
  - **验收**: 探针(视口 (20,90)-(580,210) + 跨上沿的子元素 (40,50)-(240,130)): 点 (45,55) 判为裁剪、(45,95) 正常弹提示;注释掉该步则 (45,55) 会弹提示(复现报障)。`go build ./...` / `go vet ./...` / `go test ./...` 全绿。

- ✅ **修复 `status-bar` 抓手: 拖完窗口大小后提示气泡不消失**(2026-11-05, 用户报障, 见 DESIGN 第八节 188):
  - **现象**: 按住右下抓手拖动松手后, "拖动调整窗口大小"气泡停在拖动开始的位置一直挂着, 鼠标移出窗口也不再消失。
  - **根因**: 抓手 `SetCapture` 之后持续收到 `MouseMove/MouseStay`, 拖动中提示被反复 `request`; `Tooltip.request` 对"已显示在同一个元素上"直接返回、不重新落位, 抓手随窗口缩放移动而气泡停在旧坐标;收手时既没有 `MouseLeave`, 光标又常在缩小后的窗口之外(没有窗口级 `hitTest`), 于是永久残留。
  - **修法**: ① `Tooltip` 新增元素级临时压制 `suppress(hEle, on)`(压制期间 `request` 直接返回并立即 `Hide` 正在显示的那条, 元素销毁时清登记);抓手 `onDown` 起手压制、`endDrag` 解除压制并补 `HideTooltip`。② `request` 对"已显示在同一元素上"不再直接返回, 而是比对落位时记录的元素屏幕矩形, 元素动过就重新落位(只挪气泡窗 + 重画, 不重播进场) —— 拖窗口/窗口缩放/布局重排/滚动时提示都会跟着目标走, 不再僵在旧坐标。静止悬停只多两次矩形查询, 不做重量。
  - **验收**: `go build ./...` / `go vet ./...` / `go test ./...` 全绿;150% DPI 亮色实测: 抓手按住拖动(窗口 1620 → 1542 物理宽)松手后尺寸读数同步刷新、屏幕上无气泡残留。

- ✅ **新增 `status-bar`: 窗口底部状态栏**(2026-11-05, HANDOFF 待办; 上游 shadcn 无 tsx, 交互语义由本库定死并写进 DESIGN 第四节末):
  - **组件**: `components/statusbar.go` 单文件(registry key `status-bar`, deps `tooltip`)。整条 = `LayoutEle`(宽 Fill / 高 Fixed 28, 可 `WithStatusBarHeight`/构造 cy 覆盖), 左/中/右三槽各返回 `LayoutEle` 可放任意控件; `NewStatusBarItem` 自绘条目(图标 12 + text-xs + hover 150ms 过渡 + 按下 + 禁用 + active), `NewStatusBarSeparator` 画槽内 1px 竖线, `NewStatusBarGrip` 形态的右下 16 宽 NWSE 抓手 + 可选 `W × H` 读数。选项 `WithStatusBarGrip/SizeReadout/Height/MinWindowSize/Tooltip` + `SetGrip/SetSizeReadout` + 条目的 `WithStatusBarItemIcon/Tooltip/OnClick/Disabled/Active/Width`。
  - **语义定死**: 左 Weight1 / 中 Auto / 右 Weight1, 右槽开头一段 Weight 撑子把条目顶到行尾 ⇒ 中槽按**整条**居中(右下抓手占 16 只让中心左偏半抓手宽, 不是"左右剩余空间"的中心); 左右内边距走元素 padding(不用子项外边距); 点击在 `LButtonUp` 触发且禁用态不响应, 程序化 `SetText/SetIcon` 不触发; 提示固定朝上(`TipTop`), 空串即解绑; 抓手拖动以**屏幕物理**增量 ÷ 窗口 DPI 换算成逻辑像素并 `SetCapture` 跟手(元素坐标会随窗口缩放漂), 最大化态与缩到下限(默认 320×240)都不动作, 读数跟宿主 `WM_SIZE` 刷新; 条目是自绘 Element, 不进 Tab 焦点链(同 157)。顶边 1px 按设备像素对齐, 抓手自己补画被它盖住的那一段。
  - **验收**: `go test ./...` / `go vet ./...` / `go build ./...` 全绿; `xui add status-bar` 单组件闭包与 `add --all` 全量各两套(带 `replace` 到工作区、以及不带 `replace` 走 v0.9.0 运行时)编译通过; 150% DPI 亮/暗截图 —— 中槽实测居中(条 78..1526, 文字中心 801)、hover 底色 `#F5F5F5`、气泡朝上(卡片样例里盖住上方"点击条目"一行属预期)、点条目后回显"点击条目: main"、禁用条目 50% 字色且底色不变、窗口改尺寸后读数从 `1176 × 836` 变 `1056 × 636`、暗色下 `Go` active 转浅底深字、抓手三条斜线正常; `components/statusbar_test.go` 覆盖读数格式、下限夹取、选项落位(非法值忽略)与条目选项。
  - **登记**: `registry.json` 加 `status-bar`(`files: ["statusbar.go"]`, `deps: ["tooltip"]`); demo 基础4 新增"状态栏"卡(28 默认 + 24 带读数两条样例)并在窗口底部挂一条真实状态栏(`XUI_HOME_PAGE` 0..20 不变); README 组件表、DESIGN 语义表 / 差异表 / 第九节 API 清单、HANDOFF 最近一批与待办同步。

- ✅ **新增 `tag-input`: 可就地删除的 chips 输入**(2026-11-05, HANDOFF 待办首项; 本地 shadcn 参考实现没有对应 tsx, 交互语义由本库定死并写进 DESIGN 第四节末):
  - **组件**: `components/taginput.go` 单文件(registry key `tag-input`, 无 deps);外壳自绘胶囊 + 焦点环/校验环/禁用态, 内部一个 `SetRectEx` 定位的裸 `Edit` 只负责文字/光标/IME。回车提交、分隔符(默认 `,` / `，` / 换行)即时切段、空输入退格删末个、点 × 删除;胶囊排满换行、外壳按行数自撑。`WithTagInputTags/Max/AllowDuplicates/Separators/Validator/Disabled/Invalid/Placeholder` + `Tags/SetTags/AddTag/RemoveTag/Clear/Value/SetValue/Focus/SetMax/OnChange`。
  - **语义定死**: trim 首尾空白、空串忽略、默认精确匹配去重(重复静默忽略);到上限或被校验器拒绝时**输入文字原样保留**(不清空, 免得用户以为内容被吞);输入框非空时 Backspace 按原生删字符;双击 × 也要命中(只挂 `LButtonDown` 时连点会漏一半);`OnChange([]string)` 只由交互触发, `SetTags/AddTag/RemoveTag/Clear/SetValue` 等程序化改值不广播, 避免回调里再改值递归。
  - **修复①(换行压住下一张卡)**: 输入 8 个标签后组件长到 3 行, 但"上限 3 个"提示与第二个 TagInput 仍停在旧位置, 胶囊直接压在下一张卡上。根因: 在 `XE_EDIT_CHANGED` / `XE_SIZE` 回调里同步 `SetHeight` + `LayoutItem_SetHeight` 重入布局趟, 且沿父链逐级 `AdjustLayout` 时中间层 `Weight` 把卡片/内容区临时排成 0 宽、兄弟位置不更新。修法: 量高走 `app.AfterFunc(0)` 合并同轮请求(同 Textarea / Alert), 只重排最近的 `LayoutFrame`/窗口;胶囊矩形与裸 Edit 定位仍立即更新(不碰自身高度)。验收: 亮色 150% DPI 截图 —— 8 标签 3 行, 提示/第二个输入框/禁用/校验卡依次下移无重叠;连按 6 次退格回到单行、兄弟项同步上移且无残影(见 DESIGN 第八节 187)。
  - **hover 跟踪**: 首轮像素对比 hover 前后差 0, 诊断日志显示是测试点落在 × 命中区下方(元素内 y=29, 命中区 8..24), 事件本身正常;顺手把跟踪从窗口级 `MouseMove` 简化为普通 Element 的元素级 `AddEvent_MouseMove` + `MouseLeave`(每次移动都触发, pPt 就是元素客户区坐标, 不用换算窗口坐标、不用判祖先可见), 命中矩形与点击共用。验收: 正确坐标下 × 区域 1040 像素变化、最大通道差 100, `xui.HoverItem/Fade` 过渡正常。
  - **验收**: `go test ./...` / `go vet ./...` / `go build ./...` 全绿;`xui add tag-input` 单组件闭包与 `add --all` 全量两套回归(带 `replace` 到工作区、以及不带 `replace` 走 v0.9.0 运行时)都编译通过;150% DPI 亮/暗截图 —— 回车新增 Design 并触发 OnChange、逗号一次切成 A/B、退格删末个、点 × 删除、焦点环、上限 3 / 禁用 / 校验失败三态、暗色胶囊配色均正常;`components/taginput_test.go` 覆盖多字节分隔符切分、去重/上限/校验器与 `Tags()` 副本。
  - **登记**: `registry.json` 加 `tag-input`(`files: ["taginput.go"]`, `deps: []`); demo 表单1 右列新增"标签输入"卡(不新增页签, `XUI_HOME_PAGE` 0..20 不变); README 组件表、DESIGN 语义表 / 第八节索引 187 / 第九节 API 清单、DESIGN-PITFALLS 187 同步。

- ✅ **Rating 补齐 Ant Design Rate 的 6 项特性**(2026-11-05, 用户需求"看看 rating.go 有没有值得添加的特性", 参照 [Ant Design Rate](https://ant.design/components/rate-cn) 与 `rc-rate` 源码; 第 6 项焦点回调按用户追加要求一并做):
  - **allowClear**: 默认开, 再次点击当前值归 0 并触发 `OnChange(0)`; `WithRatingAllowClear(false)` / `SetAllowClear` 可关。清除后用 `cleaned` 压住悬停预览(同 `rc-rate` 的 cleanedValue), 否则指针没动、MouseMove 会立刻把刚清掉的星又点亮, 画面与读数不一致。
  - **预览与文案**: `OnHoverChange(fn)`(离开/清除传 -1) + `WithRatingLabels([]string)` 在星星区右侧画 ceil(当前值或预览)-1 对应文案, 半星按 ceil 取上一档, 值为 0 不画; 文案宽用 `xui.TextWidth` 量一次并计入元素自然宽, 文案区单独铺 `Card` 底擦掉上一帧文字残影(透明元素重绘不擦底)。
  - **keyboard 开关**: `WithRatingKeyboard(false)` / `SetKeyboard` 把 ←/↓/→/↑/Home/End 交回 xcgui 的焦点切换; 观察型 `OnKeyDown` 在开关关闭时仍转发按键。
  - **尺寸档**: `RatingSmall/Medium/Large` = 星边长 15/20/25(AntD `controlHeight×0.625`); `ratingNaturalWidth/Area/StarRect/ValueAt` 全部改成按实例 `starSize` 计算, 奇数尺寸的中线判定要向上取整(15 的一半仍属左半)。只在构造时给, 运行中改会让元素矩形与自然宽脱节。
  - **自定义图标与 hover 反馈**: `WithRatingIcons(outline, full, half)` 三态 SVG(口径同 `StepItem.Icon` / `Painter.Icon`); `Painter` 没有裁剪 API, 半星必须自带沿 x=12 闭合的左半 path。悬停那颗星用运行时 `xui.HoverItem` 取过渡值, 经 `Painter.Icon` 的可选 `scale` 放大 1.1 倍(AntD `starHoverScale`), 命中测试矩形不动。
  - **焦点/按键回调(第 6 项)**: `OnFocus` / `OnBlur` / `OnKeyDown(vk)` 透出事件, `Blur()` 用宿主窗口 `XWnd_SetFocusEle(0)` 把焦点交还窗口(xcgui 没有元素级 KillFocus API); 失焦顺带清悬停预览。实测 `SetFocusEle(0)` 会触发 KillFocus, `Blur()` 有效。
  - **未纳入**: AntD 的黄色 `starColor`/`starBg` 组件 token(保持 shadcn 的 `primary` + `muted-foreground/50` 语义)、RTL、`autoFocus`、受控 `value`、逐星 `tooltips` 弹层(整块单元素 + `Tooltip.Bind` 按元素绑定会与组件自己的 MouseMove 抢时序)、运行时改尺寸档/文案(元素矩形不会自己变宽)。
  - demo 表单2 "选择控件"卡评分段扩展为: 半星 + 文案 + 清除、只读/禁用/不允许清除、三档尺寸、心形三态 + 关闭键盘、焦点/按键回调 + `Blur()` 两个按钮; registry 无变化(仍只有 `rating.go`)。
  - **验收**: `go test ./components -run TestRating`(值吸附、三档几何/命中映射、清除取值、文案与悬停索引、选项复制、SVG 解析、焦点回调/Blur 安全)、`go build/vet/test ./...` 全绿; `xui add rating` 闭包与 `add --all` 逐组件编译通过; 150% DPI 亮/暗截图 —— 3.5 半星 + "好"、再点当前星归 0(5 空星、文案消失)、悬停第 5 颗显示"很好 / 预览: 5"、点击提交到 5、Home 归零且出现焦点环与"键 0x24"、`Blur()` 后显示"焦点离开"、keyboard=false 行点第 4 颗变 4 但按 → 不变、三档尺寸与心形三态在亮/暗两套配色下均正常。
  - **追加修复(hover 放大不回退)**: 鼠标移出评分组件后, 被悬停的那颗星仍保持 1.1 倍放大, 预览星与文案也一并残留。根因: `clearHover()` 只清状态没重绘 —— 逐项 hover 过渡的回退靠 paint 每帧调用 `xui.HoverItem(active=false)` 推进, 而 MouseLeave 之后不会再有 MouseMove, 少这一帧就永远停在放大终态。修法: `clearHover()` 无条件 `Redraw(true)`(hover 已是 -1 也要重绘, 过渡值可能还停在 1)。验收: 150% DPI 截图 —— 悬停第 1 颗星显示"预览: 1 / 很差"且该星放大, 移开后恢复 3.5 半星 + "好"、5 颗星等大、预览文案消失; `go build/vet/test ./...` 全绿。

- ✅ **Steps 补齐状态 / 进度 / 可点 / 尺寸**(2026-11-05, 用户需求"看看步骤条有没有值得添加的特性", 参照 Ant Design Steps):
  - **状态**: 新增 `StepStatus`(`Auto / Wait / Process / Finish / Error`)与 `StepItem.Status` 单步覆盖; 出错步 = 破坏色实心圆 + X, 指向它的连接线也转破坏色; `WithStepsStatus` 指定当前步的默认状态(如整条流程标红)。
  - **进度**: `StepItem.Percent`(1..100) 在进行中步骤的圆点环上画主色进度弧, 并新增 `SetItemPercent(i, pct)` 供上传/安装流程动态推进; 连接线保持状态色, 不重复表达进度。
  - **可点性**: `WithStepsClickable` 放开任意非禁用、非当前步(默认仍只可点回已完成步); `StepItem.Disabled` 单步禁用但保留显示与键盘浏览; 命中/键盘激活统一走 `canActivate`。
  - **尺寸与编号**: `WithStepsSize(StepsSmall)` 走独立几何/字号表(圆点 20、标题 18/说明 14); `WithStepsInitial(n)` 只偏移显示编号, 不影响索引与点击语义。
  - **绘制**: 进度弧用扇环多边形拼(同图表扇区), 填充走 D2D 直通 `FillGeometry` 获得抗锯齿 —— `XDraw_FillPolygonF` 在 D2D 下是硬填充, 小圆点上的弧会出现一圈台阶(见 DESIGN 第八节 160); 公共助手抽到 `d2dfill.go`, chart 与 steps 的 registry 闭包共同包含(单组件安装仍可独立编译); 四态圆点/图标/标题/说明配色与错误段连接线在 `onPaint` 内实时取主题令牌。
  - **未纳入**: AntD 的 `type`(dot / navigation / inline / panel)、`progressDot`、`maxCount`、`responsive`、`subTitle`、`labelPlacement` / `titlePlacement`、`variant` 与逐条 `content` —— 与现有单元素自绘的布局方向/组件边界不匹配或收益不明确, 不增加公共 API。
  - demo 导航3 步骤条卡: 自定义图标行改为可点 + 第 4 步禁用; 新增出错状态行(红色连接线 + X)与小号/进度/起始编号行(进度按钮从 35% 动态推进)。
  - **验收**: `go test ./components -run TestSteps`(自然高度含小号档、横/竖向布局、命中谓词、statusAt 覆盖优先级、canActivate 禁用与可点), `go build/vet/test ./...` 全绿; 150% DPI 亮/暗截图 —— 错误节点与入线变红、进度弧从 35% 随按钮推进到 95%、小号几何与编号 3..6、点图标行第 3 步三行联动、点禁用第 4 步无变化; `xui add steps` 闭包与 `add --all` 编译通过。

- ✅ **demo 导航2 页面拆分**(2026-11-05, 用户反馈"导航2页面太长了"):
  - **导航2** = 标签页 / 面包屑 / 分页; 新增 **导航3** = 步骤条 / 可折叠面板; 新增 **导航4** = 时间轴(竖向 start/交替/end + 水平三行)。原导航3/4(导航菜单/菜单栏、侧边栏)顺延为 **导航5/6**。
  - `pageTitles`、页面枚举、构建函数与页头注释同步; `XUI_HOME_PAGE` 映射变为 **0..20**(导航2=10 / 导航3=11 / 导航4=12 / 图标页=20), HANDOFF 的启动页清单与图标页说明一并更新。
  - **验收**: `go build/vet/test ./...` 全绿; 150% DPI 截图确认页签 21 项按 11+10 两行均衡换行, 导航2 停在分页卡、导航3 从步骤条滚到可折叠面板、导航4 覆盖全部时间轴示例、导航5 菜单与底部图标页(20)映射正确; 各页滚动条范围正常, 无空白页。

- ✅ **Timeline 支持两侧交替 / 水平取向 / 节点样式**(2026-11-05, 用户需求"支持交替展现, 内容在时间轴两侧轮流出现; 支持水平方向", 并参照 Ant Design Timeline 补齐值得做的特性):
  - **取向与模式**: `WithTimelineOrientation(ui.TimelineHorizontal)`; `WithTimelineMode(ui.TimelineStart / TimelineEnd / TimelineAlternate)`。竖向 start 轴线在左、内容在右, end 轴线在右、内容右对齐, alternate 轴线居中、左右交替(第一条在左); 水平 start 轴线在顶、内容在下, end 轴线在底、内容在上, alternate 轴线居中、上下交替(第一条在上), 各条等分容器宽度。
  - **节点样式**: `WithTimelineItemColor(ui.TimelineColorPrimary / Destructive / Muted)` 或 `WithTimelineItemColorFunc` 自定义主题色; `WithTimelineItemIcon` 用 16px 图标代替圆点; `WithTimelineItemLoading` + `SetLoading` 画运行时旋转指示器; `WithTimelineVariant(ui.TimelineOutlined)` 把实心点改成空心环(中心用宿主底色挖洞, 轴线不会穿过)。优先级: 加载 > 图标 > 空心环 > 实心点。
  - **水平几何**: 条目先按 1fr 参与首轮布局, 尺寸确定后由延迟 reflow 锁成等宽 Fixed(横向 Weight 列不会把宽度下发给 Fill 子项); 实测各条内容高, 按共享轴线写上下内边距, 使每条总高相等(start = 内容 + 32, end/alternate 按两侧最高内容对齐), 线条才能横贯一条直线。竖向 alternate 的轴线位置与左右内边距按容器宽度实时计算, 窗口缩放后重新居中。
  - **踩坑(窗口卡死 / 未响应)**: 初版在 `AddItem` 里同步 `AdjustLayout` 祖先、且 reflow 每次都无条件上推最近框架; 水平时间轴第一次排完后的尺寸事件又触发下一轮 reflow, 滚动条/卡片 Auto 高在两次布局结果间来回, 页 10 启动即 100% CPU、白屏不绘制。**修法**: 构建期只排自己, 祖先重排只针对最近的 ScrollArea 框架(或窗口)一次; reflow 先比对宽度/内边距/轴线值, 没变化就直接返回, 不再触发外层布局。修复后同一页面连续缩放、亮暗切换均稳定。
  - **未纳入**: AntD 的 `reverse`(调用方加条目时自行倒序即可)、`titleSpan`(本库节点列宽固定 32)、逐条 `placement` 覆盖(与 `mode` 重叠)、旧版 `pending` 虚线尾巴(用 loading 节点表达进行中)。这些没有明确收益, 不增加公共 API。
  - demo 导航2: 原竖向 start 卡保留, 新增"时间轴 · 两侧交替"卡(语义色/图标/加载态 + 竖向 end)与"时间轴 · 水平"卡(start / end / alternate + 空心节点三行)。
  - **验收**: `go test ./components -run TestTimeline`(模式取向对应侧、竖向 alternate 左右等宽与轴线间距、水平三种模式的内边距总和与轴线间距)、`go build/vet/test ./...` 全绿; 150% DPI 亮/暗截图 —— 竖向 start/end/alternate、水平 start/end/alternate、图标/空心/灰点/红色节点/旋转加载态、轴线逐段连续且首末不越界; 窗口缩窄后水平条目等分重算、竖向 alternate 轴线重新居中、无卡死; `xui add timeline`(自动带 label)与 `add --all` 编译通过。

- ✅ **Timeline 时间轴组件**(2026-11-05, 组件缺口盘点中"timeline"一条; shadcn 无官方组件, 语义按社区通行做法定死并写进 DESIGN 第四节末):
  - `components/timeline.go`: `NewTimeline(x, y, cx, cy, parent, WithTimelineGap/Backdrop)` + `AddItem(WithTimelineItemTime/Title/Description)` + `SetBackdrop`。条目本身是竖向 `LayoutEle` 内容槽, 内置 时间/标题/说明 三个 Label, 之后可继续加任意 Label / Item / Card。
  - **绘制**: 左侧轴线 2px `border` + 实心圆点 10px `primary`(外加 7px 宿主底色光环盖住轴线), 圆点对齐条目**第一个可见子项**的垂直中心; 首条不画上方线、末条不画下方线。
  - **关键几何**: 条目间距用**元素底部内边距**表达(默认 24), 轴线画满这段内边距才能和下一段接上; 如果改用布局项外边距, 线会被条目矩形裁掉, 相邻两段之间永远缺一截。
  - **擦除**: 每个条目先把自己左侧节点列(32px)铺成宿主底色再画线和点 —— 线条长度随内容高度变化, 透明元素重绘不擦底会留下上一帧的线头; 默认 `Card`, 非 Card 容器用 `WithTimelineBackdrop`/`SetBackdrop`。
  - demo 导航2 加"时间轴"卡片(订单时间线 4 条: 已创建 / 已付款 / 已发货 / 待收货, 第三条内容槽里嵌一个 outline `Item` 展示物流信息); registry 加 `timeline`(files: `timeline.go`, deps: `label`)。
  - **验收**: `go build/vet/test ./...` 全绿; 150% DPI 亮/暗截图确认四条时间线轴线连续、圆点与首行(时间)垂直居中、首条无上方线、末条无下方线、内嵌 Item 后轴线延伸到条目底部; `xui add timeline` 闭包(自动带上 label)与 `add --all` 编译通过。

- ✅ **Rating 星级评分组件**(2026-11-05, 组件缺口盘点中"rating"一条; shadcn 无官方组件, 语义按社区通行做法定死并写进 DESIGN 第四节末):
  - `components/rating.go`: `NewRating(x, y, cx, cy, parent, WithRatingValue/Max/Half/Readonly/Disabled)` + `Value / SetValue / SetReadonly / SetDisabled / OnChange`。
  - **语义**: 5 星(可配)、整星/半星(0.5 步进); 悬停预览、点击提交(命中星左半 = i+0.5, 右半 = i+1); 只读只展示、禁用 50% 透明且不响应; 整块一个焦点元素, ←/↓ 减一档、→/↑ 加一档、Home/End 两端(到端点不循环), 键盘改值立即 OnChange。
  - **绘制**: 空星用 lucide `IconStar` 描边(`muted-foreground/50`), 实心/半星用同色 **实心 SVG 多边形**叠画(`primary`); 半星 = 星形沿 x=12 中轴线闭合的左半。焦点环只围星星区(不用 `p.FocusFrame` 的元素整矩形), 元素被 `ItemFill` 拉宽时不会围出一整行空环。
  - **踩坑(形状对不上)**: 第一版填充多边形按"外径 10 / 内径 4.2"估算, 比 lucide 星形瘦一圈, 实心星描边内侧露出一圈背景白缝(像空心星套了个描边); 按 lucide 的实际曲率改成内径约 6.0 后贴合, 半星也沿中轴线闭合无缝。
  - demo 表单2 左列"选择控件"卡加评分段(3.5 半星 + 只读 4 星 / 禁用 3 星 + 实时标签); registry 加 `rating`(files: `rating.go`)。
  - **验收**: `go test ./components -run TestRating`(值吸附/自然宽度/命中映射/实心星 SVG 解析)、`go build/vet/test ./...` 全绿; 150% DPI 亮/暗截图 —— 3.5 半星、悬停第 5 颗预览 5 星、点第 1 颗变 1、按 → 两次(半星步进)到 2 且焦点环出现、Home 归零、点第 3 颗左半到 2.5、只读悬停/点击与禁用点击均不变化; `xui add rating` 与 `add --all` 的闭包编译通过。

- ✅ **Steps 支持自定义图标**(2026-11-05, 用户需求"支持自定义图标, 而不只是序号"):
  - `StepItem` 新增 `Icon string`(与 `Button.WithIcon` / `Painter.Icon` 同口径: `icons.IconXxx` 常量、path 数据或整段 SVG)。非空时圆点里**三态都画该图标**, 代替当前/未达态的序号与已完成态的对勾; 完成与否仍由圆点填充/环色与连接线颜色表达(同 Ant Design / Element Plus 的 step icon 口径, 写进 DESIGN 第四节末)。
  - 图标边长 14(对勾 12): 24px 圆点、2px 环的洞是 20px, 14 留 3px 呼吸; 复杂 lucide 轮廓在 12px 下容易糊。
  - demo 导航2 步骤条卡片加第三行"自定义图标"(用户 / 邮件 / 锁 / 完成四枚图标, 与横向、竖向联动)。
  - **验收**: `go build/vet/test ./...` 全绿; 150% DPI 截图确认横向/竖向三态图标都居中、已完成白图标压在主色实心圆上清晰、当前主色图标、未达弱化图标; 点击已完成步回退时图标态随当前步联动; 亮/暗主题各看一遍。

- ✅ **v0.9.0 发布(2026-11-04)**: 新增 FileDialog / Steps 两个组件, 走 minor。
  - **顺序**: 组件与文档两笔提交 → 版本示例 + `fallbackXuiVersion` 提交(`9783427`)→ 轻量 tag `v0.9.0` → `runtime` 抬到 v0.9.0(`2258748`, tag 之后)。
  - **推送**: `git push origin main v0.9.0` 四个远端全部成功(GitHub / Gitee / GitCode / cnb.cool), `git ls-remote` 逐一对上; GitHub / Gitee 的 raw `registry.json` 已能看到 `runtime: v0.9.0` 与 `file-dialog` / `steps`。
  - **Release**: https://github.com/twgh/xui/releases/tag/v0.9.0 , 名称为 `v0.9.0 — FileDialog / Steps / 文档配套下发`; 正文与 `.verify/v0.9.0.md` 逐行一致(只差 GitHub 去掉的尾部空行)。
  - **下限回归**: 临时项目 `go mod edit -require=github.com/twgh/xui@v0.9.0` → 本地 registry `add --all` → `GOPROXY=direct GOSUMDB=off go mod tidy && go build ./ui` 通过。
  - **踩坑**: PowerShell 5.1 把无 BOM 的 `.ps1` 当 ANSI 读, 脚本里直接写中文会让 release 名称乱码; `Get-Content -Raw` 的正文经 `ConvertTo-Json` 还会被当成对象写进发布页。改为 `[IO.File]::ReadAllText(path, UTF8)` 读 name/body 后 PATCH 修复。工作流已补进 HANDOFF「发布流程」。

- ✅ **文档体积优化: DESIGN 第八节拆到 DESIGN-PITFALLS.md + HANDOFF 瘦身**(2026-11-04, 用户反馈 HANDOFF 单行太长/文件太大、DESIGN 400 多 KB 费 token):
  - **DESIGN.md**: ≈439KB/2097 行 → 156KB/825 行。第八节的 186 条正文原样移到同目录的 `DESIGN-PITFALLS.md`(310KB/1474 行), DESIGN 第八节只留编号 + 标题索引, 两处编号一一对应; 正文逐条原样搬运(空白归一化后与原第八节逐行相等), 顺带把 48~52 条误缩进在 47 下的嵌套列表提回顶层。
  - **HANDOFF.md**: 1205 行 → 237 行。按时间记录的 129 条完成 / 修复记录原样移到 `docs/CHANGELOG.md`, HANDOFF 只留当前状态、待办、仓库结构、命令与验证工作流。
  - **CLI**: `init` / `add DESIGN.md` 同时下发 `DESIGN-PITFALLS.md`; 老项目(拆分前 init 过、DESIGN.md 已在)跑 `update` 会补装缺失的配套文件(它属于 DESIGN.md 第八节正文, 不算 update 新增), `--dry-run` 只预告; `update` 点名 DESIGN.md 也连配套一起刷新。`xui --help`、init 完成提示、两份下发的 AGENTS 模板与生成项目的 README 目录清单同步。
  - **Markdown 坑(已写进 AGENTS 硬规则)**: 有序列表内容缩进 = 编号位数 + 2 空格, 三位编号 `100.` 之后仍用 4 空格会让 100 条以后整段渲染成缩进代码块; 拆分前已把 372 行各加 1 空格修正(GitHub Markdown API 复验只剩第 129 条里那段有意的 Go 代码块)。
  - **验收**: `go build/vet/test ./...` 全绿; 真 binary 临时目录回归 —— `init -n` / `init` / `add DESIGN.md` 三路都出两份文档且不误写 AGENTS.md, 老项目 `update` 补装、`--dry-run` 不落盘、空目录 `update DESIGN.md` 只指路不建目录; 逐组件安装编译与 demo 构建不受影响。
  - **DESIGN 第五/六节的 CLI 说明同步**: 补齐 `init -n` 的 winres/ 与 xc 生成、普通 `init` 在空目录等同 `init -n .`、组件目录里的 `DESIGN-PITFALLS.md`/`AGENTS.md` 清单、裸 `update` 连已下发文档一起刷新与老项目补装配套文件、`add/update DESIGN.md` 的配套关系、`--no-install` 对 `init -n` 还跳过 tidy/xc; 并改掉"普通 init 不覆盖已有文件"的旧说法(实际按基线刷新)与 `-f` 的错误提示文案。

- ✅ **Steps 步骤条**(2026-11-04, 组件缺口的第二条; shadcn 无官方 stepper, 语义按社区通行做法定死并写进 DESIGN 第四节末):
  - `components/steps.go`: `NewSteps(x, y, cx, cy, parent, []StepItem{{Title, Description}}, WithStepsOrientation/Current/Backdrop)` + `SetCurrent / Current / OnChange / SetBackdrop`。
  - **形态**: 横向 = 等宽列、圆点居中、标题/说明在圆点下方居中、圆点间横线; 竖向 = 圆点在左、文字在右、行间竖线; 元素高于自然高度时余量均摊到竖向行距。
  - **三态**: 已完成 = 主色实心圆 + 对勾; 当前 = 主色环 + 主色编号; 未达 = 边框环 + 弱化编号; 已完成段连接线取主色。圆点/环用两层实心 `FillEllipse`(同 ColorPicker), 挖洞色取 `SetBackdrop`(默认 `Card`)。
  - **交互**: 只有已完成步可点回(`OnChange`), 当前/未达步不响应鼠标; 整块一个 Tab 站点, ←/→/↑/↓ 在**所有步骤**间移动焦点(未达步可只读浏览)、Home/End 首末、Enter/空格回退到已完成步; 键盘挂窗口级(DESIGN 152), 焦点环画在圆点外侧(元素四周预留 3px)。
  - **修复(同日用户报障"键盘我按下没用")**: 原实现方向键只在内部焦点里挪(范围还被夹在 0..current), 鼠标点过组件后 `FocusedByKeyboard()` 为假 → 按 ←/→ 既不画焦点环也不改当前步, 画面完全不动; 按 → 从当前步出发更是无路可走。**修法**: 焦点范围放开到全部步骤, 并在 `onKeyDown` 开头调 `xui.NoteKeyboard()` —— 只要用了键盘就切到键盘焦点态, 鼠标点过后直接按方向键也能立即看到焦点环移动; Enter/空格仍只回退已完成步(前进口径未变, 仍是"只能点回已完成步")。复测: 点当前步后按 ←/→ 焦点环左右移动、按 ← 到已完成步后 Enter 回退、Home/End 首末、连续按 ←/→ 到头不循环。
  - registry 加 `steps`(files: `steps.go` + `textopt.go`); demo 导航2 加卡(横向 + 竖向右联动、上一步/下一步按钮与状态标签, 按钮随端点禁用)。
  - **验收**: `go test ./components -run TestSteps`(自然高度 / 横向等宽 / 竖向行距分配 / 命中只认已完成步)、`go build/vet/test ./...` 全绿; 150% DPI 亮/暗主题截图 —— 4 步横向 3 态、竖向 4 步、点击横向/竖向已完成步回退、当前/未达步点击无响应、键盘 ←/Enter 回退与焦点环、1200 → 745 宽横向列等比收缩; `xui add steps` 闭包与 `add --all` 编译通过。

- ✅ **FileDialog 文件对话框门面**(2026-11-04, 组件缺口盘点后的第一条):
  - `components/filedialog.go`: `NewFileDialog(hWindow, WithFileDialogTitle/Filters/InitialDir/DefaultName/DefaultExt/MaxFiles)` + `Open / OpenMulti / Save / PickDir`; `FileFilter{Name, Patterns}` 自动格式化成 "名称 (通配符)"; 取消返回空串 / nil。
  - 底层走 `wutil.OpenFileEx / SaveFileEx`(保存默认带覆盖提示); 多选 `OFN_ALLOWMULTISELECT | OFN_EXPLORER | OFN_PATHMUTEXIST`, 默认最多返回 10 个; 选择文件夹自己拼 `BrowseInfoW` + `SHBrowseForFolderW`(`wutil.OpenDir` 标题写死"请选择目录", 这里要支持 `WithFileDialogTitle`)。
  - registry 加 `file-dialog`; demo 表单3 加卡(打开 / 打开多个 / 保存 / 选择文件夹四个按钮 + 结果标签), 卡片挂在 demo 主窗口上作 owner。
  - **验收**: 四种对话框逐一点开截图确认 —— 打开(过滤器显示"图片 (*.png;*.jpg;*.jpeg;*.gif;*.bmp)")、多选(`Ctrl+点` 两个 .go 返回 2 个、首个路径正确)、保存(默认名 `demo.png` + 类型过滤 + 同名文件弹"确认另存为"覆盖提示, 选否后取消)、选择文件夹(自定义标题生效、返回选中的目录); 取消后标签显示"已取消"。`go test ./...`、`go vet`、demo build 通过; 逐组件安装(`xui add file-dialog` → `go build ./ui`)与 `add --all` 编译通过。

- ✅ **`xui init` 在空目录里生成完整项目**(2026-11-04, 用户报障: 新建的空目录里 `xui init` 只得到 `ui/`):
  - **现象**: 空目录(用户那个是 `D:\...\ui\myapp2`)里跑 `xui init`, 只创建组件目录, 然后下一步让人 `go get github.com/twgh/xui github.com/twgh/xcgui` —— 可现场根本没有 `go.mod`, `go get` 直接失败, 目录里也没有 `main.go`, 既不能 `go run` 也不能装依赖。用户的预期是"空目录 = `xui init -n 目录名`"。
  - **根因**: `init` 的两种形态按**有没有 `-n`** 分派, 与目录内容无关; 空目录走进"已有项目只写组件目录"那条, 而空目录里根本没有"已有项目"。
  - **修法**: 分派从 `main` 的 switch 抽成 `initCommand(opts)`(便于单测直接打这条路径), 新增判据 `isBlankProjectDir(cwd, uiDir)` —— 四条同时成立才在当前位置建项目: ① 目录里没有内容(`.git` 不算, `git init` 后建仓是常规顺序); ② 不在别人的 Go 模块里(`findGoMod(cwd)==""`, 否则组件该并进那个模块, 不该在子目录里再起一个 `go.mod`); ③ 目录名能当项目名(`projectNameFromDir!=""`, 盘根这类拿不到名字就退回旧行为, 不报错); ④ 组件目录落在其内(`uiDir=="."` 或绝对/含 `..` 时用户要的是"组件放别处", 沿用 `checkUIWithinProject`)。满足即 `initNewProject(".", uiDir, force=true, w)` —— **这里的 force 不是放开非空闸门**, 空/只有 `.git` 是上一步自己判的。
  - **不满足**时旧行为不变(含 `init .` 与 `init -p ..\out`: 组件目录不是一个"项目里的子目录" = 用户要的是"组件放别处/铺在根上", 不改建项目), 只补一句指路: `initProject` 收尾时若 `findGoMod(dir)==""`, 说明第 1 步的 `go get` 没有地方写, 给出"自己 `go mod init` 或 `xui init -n <项目名>`"。
  - **文案**: 走脚手架时先打一行"当前目录是空的: 在这里生成完整项目 (项目名 X, 同 xui init -n .)"; CLI 帮助、README「新建项目/已有项目/命令清单」同步。
  - **测试**: `TestInitCommandInEmptyDirBuildsProject` 六条 —— 空目录出全套(go.mod/main.go/README/AGENTS/.gitignore/winres/ui)、只有 `.git` 的目录同样且 `init components` 跟着目录名、非空目录只写组件目录并给指路、别人模块里的空子目录不起第二个 go.mod、组件目录跳出当前目录不改建项目、`--dry-run` 一个条目都不落盘。把 `isBlankProjectDir` 短路成 `false` 复跑确认前三条断言会红(不是空过)。
  - **实测(真 binary + 临时目录)**: 空目录 `xui init --no-install` → 骨架齐全, 现场 `go mod tidy` + `GOWORK=off go build ./...` 通过; `-c <空目录> init`、`init components`、`init .`、`init -p ../out`、`--dry-run`、只有 `.git` 的目录六种写法分派逐一对上;`go build/vet/test ./...` 与 gofmt 全绿。

- ✅ **运行时升级后补 `go mod tidy`(2026-11-03, 用户报)**:
  - **现象**: `xui update` / `add` 打完"运行时已升到 v0.8.2 (go.mod 与 go.sum 一起更新)", 项目 `go.sum` 里 v0.8.1 的 h1 / go.mod 两行却原样留着 —— 看着像没升干净。
  - **根因**: `ensureRuntime` 只跑 `go get module@tag`。`go get` 只往 `go.sum` **追加**新版本条目, 旧版本的条目不会删(Go 的既定行为); `go.sum` 的过期条目只有 `go mod tidy` 会清。
  - **修法**: `go get` 成功后补一次 `go mod tidy`(新测试缝 `tidyModules`, `TestMain` 默认 stub 掉)。tidy 失败不算升级失败(`go.mod` 已抬上去), 只 warn 并给手动命令与残留说明 —— 大项目 tidy 可能撞上 `runGo` 的 2 分钟超时, 不该把整次安装判失败。
  - **实测**: 钉 v0.8.1 的项目(go.sum 只有 v0.8.1 两行)跑 `xui add checkbox` → 输出"整理依赖 (go mod tidy) ..." → `go.sum` 只剩 v0.8.2 两行; 旧版本条目消失。
  - **文案同步**: CLI 帮助的"运行时版本"段、`--dry-run` / `--no-install` 的预览命令、README「运行时版本」、DESIGN 第五节、两份下发的 AGENTS 模板都改成"go get + go mod tidy 两条"。
  - **注意**: v0.8.2 已发布, 不含这个修复 —— 用户要拿到它需要下一个 patch tag。
- ✅ **v0.8.2 发布(2026-11-03)**: 只有 CLI 与文档变更, 走 patch。
  - **顺序**: 先把 `fallbackXuiVersion` 与 README 的版本示例抬到 v0.8.2 并提交(`805b857`) → 打轻量 tag `v0.8.2`(指向该提交, devel 构建回退的版本与 tag 一致) → 同一批把 `registry.json` 的 `runtime` 抬到 v0.8.2(`6d9e9f9`, 写早了 `go get` 拉不到 tag)。
  - **推送**: `git push origin main v0.8.2` 一条命令三远端都成功(Gitee / GitHub / GitCode), 无需逐远端重复。
  - **下限回归**(发布后): 临时项目 `go mod edit -require=github.com/twgh/xui@v0.8.2` → `add --all`(71 个 .go) → `go build ./ui` 通过。**踩坑**: goproxy.cn 对新 tag 还没收录(返回 `stream error: INTERNAL_ERROR`), `GOPROXY=direct` 又卡在 sum.golang.org(被墙); 实际可用组合是 `GOPROXY=direct GOSUMDB=off` —— 下次发布直接这么跑, 省一轮。
  - **GitHub Release 未建**: 本机 `gh auth status` 报 keyring token 失效(`gh auth refresh -h github.com` 是交互式, 不能在 agent 会话里跑), 且访问 api.github.com 报 `x509: certificate signed by unknown authority`。notes 正文在 `.verify/v0.8.2.md`(gitignored), 认证恢复后 `gh release create v0.8.2 --title 'v0.8.2 — CLI 参数审计收尾' --notes-file .verify/v0.8.2.md` 即可; 或网页建 Release 粘贴正文。
  - **文档**: 状态行与本文条目记录; README `@v0.8.2` 示例、`fallbackXuiVersion`、`registry.runtime` 三处版本引用已同步(测试夹具里的 v0.8.x 是样例, 不动)。
- ✅ **审计后又实测出三个缺陷(2026-11-03)**:
  - **`update <组件>` 仍是 add**: 裸 update 已按 `installedComponents` 过滤, 但**显式点名绕过它** —— 空目录里 `xui update button` 把 button 全套"创建"出来(`ui/` 目录都一起建了)。与 `update --all` 被拒掉是同一条纪律的残留。修法 `dropUninstalled`: **一个文件都不在本地**的组件只 warn 指路 `xui add`, 不进 `install`; 部分文件缺失仍补齐 —— 跨版本升级会在组件里新增共享文件, 不补直接编译不过(与 `installedComponents` 的"全都有才算已装"互补)。测试: `TestUpdateDoesNotInstallUninstalledComponents`(不建目录、不建文件、提示 add)+ `TestUpdateFillsMissingFileOfInstalledComponent`(缺 press.go 会补回)。
  - **AGENTS.md 正文随 `-p` 写法抖动**: 模板会把组件目录写进正文("本目录叫 X" + "-p X"), 而当时直接渲染 `opts.uiDir` 原样 —— `-p ui` / `-p .\ui` / `-p D:\proj\ui` 生成**三份不同内容**。后果: 同一份没改过的文件下次 update 被判"版本升级"静默重写(内容里还写着绝对路径), 用户改过的那份换个写法就误报"本地已修改"。修法 `docUIDir`: 绝对路径折成相对当前目录、反斜杠转斜杠, 落在 cwd 之外才保留绝对路径(要能照抄进命令)。测试 `TestDocUIDirIsStable` 覆盖五种写法 + 越界绝对路径。
  - **多 GOPATH 时找不到刚装的 xc**: `winres.go` 的 `goBinDirs` 对 `go env GOPATH`(**Windows 用 `;` 分隔多目录**)整串做 `filepath.Join(d, "bin")` → 拼出一个不存在的路径, `findXc` 装完仍报"已执行 go install 但没找到 xc"。改用 `filepath.SplitList`(与 `queryGoBinDir` 同一写法)。
  - **`init -n -p` 的脏目录名会进 import**: `-p .\components` / `-p components/` 被原样渲染进 `main.go` 的 `ui "app/./components"`, 而 Go 的 import 路径不认点段与尾斜杠(直接编译不过); 同一个值还会进 README/AGENTS 的路径。修法: 解析阶段 `filepath.ToSlash(filepath.Clean(...))`, 并拒掉 `-p .`(组件是 `package ui`, 与 `main` 同目录编译不过)与空位置参数(以前会 Clean 成 `.`)。真 binary 复验: `-p .\components` → `ui "app/components"`, `go mod tidy && go build` 通过。
  - **`--diff` 的缺失文件提示改成按"组件装没装"分岔**: 原来一律说"update 会创建", 但 update 已经不装新组件了 —— 整个组件没装过时改说"要装它请用 xui add X"(JSON 的 `state` 仍是 `missing`, 契约不变)。
  - **`--dry-run` 之外的小修**: `self-update --check` 在本地版本**高于** `@latest`(未发布 / 代理滞后)时 switch 没有分支、只打两行版本号不给结论 → 补 default「本地版本不低于 @latest, 无需升级」; `reportSkipped` 的汇总句不再断言"本地有改动"(无基线的那类只是"判断不了来源", 逐行已分开说); `unifiedDiff` 新增/删除空文件的一侧 hunk 头改为 `@@ -0,0 +1,N @@`(标准写法, 原 `-1,0` 会被 patch 当成"删了第 1 行"); 数据源选路/换源的进度行改受 `-s` 约束(降级到内嵌源码那句仍始终打), 显式 `XUI_REGISTRY` 不再印出空的 `()`。
  - **`--view`/`--diff` 的过滤值没命中改为失败(退出码 1)**: 原来只 warn 就退出 0, 与"匹配上了但没差异"只差一行字 —— 脚本(尤其 `-j`)会把"你写的过滤值不存在"当成"拿到了空结果"。改法: `viewFiles`/`diffFiles` 返回 matched, 调用方 `requireMatched` 走 `fatal`(JSON 模式先照打结果再失败, 结构里的 `matched=false` 仍是权威)。`TestDiffFilterMissExitsNonZero` 用子进程验退出码(fatal 路径不能直接调, 会把测试进程杀掉 —— 与 `TestSkippedSummaryAndStrictExitCode` 同一范式); `TestJSONOutputShapes` 改成直接调 `diffFiles` 断言返回值。
  - **`init -n` 换 `-p` 重跑会另起一套**: 忘了带 `-p`(默认 `ui`)或换了目录名时, 项目里多一套组件与清单, 而骨架文件的基线在旧清单里 —— 之后 `main.go`/`README.md` 全被报"无法判断来源"。新增 `otherProjectComponentDir`(扫项目根下三层, 找清单里带 `project_files` 的目录), 命中就 warn 一句**但不阻断**(一仓两套罕见但合法)。`TestInitNewProjectWarnsAboutSecondComponentsDir` 验首次不提醒、第二次提醒、两套都真的写出来。
  - **文档**: DESIGN 第五节 `update` 那条补"点名未装组件只提示、不替你装; 已装组件缺的个别文件照补", 另补过滤没命中的退出码与 `init -n` 换 `-p` 的提醒; README 命令表、选项表(`--view/--diff`)与退出码段同步。
  - **实测**: 真 binary 空目录 `update button` → 只提示且 `ui/` 不存在; `update AGENTS.md` 连跑 `-p .\ui` / 绝对路径 / `-p ui` → 一次归一化后两次"已一致", 正文只剩 `ui`; `go test ./cmd/xui/... -count=1` 全绿。
- ✅ **裸 update 也刷已在的两份文档(2026-11-03)**:
  - **缺口**: 上一批只做到"点名才刷", 于是 `xui update` 一次都不提 `DESIGN.md`/`AGENTS.md`(实测 grep 计数 0), 可这两份**已经记在清单里**、是 CLI 交付过的东西。我当时把"`update` 不新增它没装过的东西"错用成了"`update` 不管它们" —— 刷新已在的文件不是新增, 那条纪律管不着。
  - **改法**: `existingDocs(uiDir)` —— 裸 update 时把目录里**已有的**那两份并入目标;缺的一份都不补、也**不提示**(只用 `add` 装组件的项目不该每次被提醒), 点名时才给"要单独拿它: `xui add X`"的指路。含义变成: 裸 `update` = "把这个目录里 CLI 给过的都刷新"。
  - **测试**: `TestNamedDocTargets` 补四断言 —— 裸 update 提到两份文档;删掉 AGENTS.md 后裸 update 既不重建也不吭声;点名时才提示 `xui add`;`--view` 模式仍不拆文档名。
  - 实测(真 binary): 裸 update 输出含 DESIGN.md/AGENTS.md;`update DESIGN.md` 仍是只刷那一份。
  - 文档: CLI 帮助的 update 行、DESIGN 第五节(随 init 下发)、README 命令表一行。
- ✅ **修掉自己引进的基线缺陷: 按"交付后盘上内容"记(2026-11-03)**:
  - **缺陷**: 上一批把模板基线记成"**打算写的字节**", 而同一次 `init -n` 后面会**自己改写 `go.mod`** —— `ensureRuntime` 抬配套运行时(`registry.runtime` 比 CLI 自身版本新时, 即刚发版而用户 CLI 还旧)和 `go mod tidy` 都动它。于是文件一交付就和自己的基线不一致, 下次 `init -n --force` 会说"**本地已修改**, 跳过", 可用户根本没动过。方向是保守的(不会覆写, 安全), 但**措辞是假话** —— 正是这一整轮在消灭的那类。
  - **修法**: 循环里记下 `delivered`(这次真交付了哪些), 全流程结束后重新加载清单、按盘上内容重算这些键再存一次。**只重算交付过的**: 被跳过的那份(用户改过)绝不洗成基线, 否则下次模板升级会连用户的改动一起替换掉 —— 测试里专门断了这条。清单必须**重新加载**, 因为 `scaffoldUI` 里的 `add` 中途已存过一份, 手上的 `inst` 是旧的。
  - **验证有效性**: 把修复临时关掉跑新测试 → 立刻变红并复现出 `xui: app\go.mod 本地已修改, 跳过`(且基线哈希 ≠ 盘上), 开上即绿 —— 证明缺陷可复现、测试真能抓到, 不是走过场。桩必须**真的改写 go.mod**(只记录调用复现不出来)。
  - 另核一件事: 用户问"`project_files` 五项有什么用" —— 读者只有 `initNewProject` 的模板循环一处, 即**只在重跑 `init -n`(需 `--force` 过闸门)时生效**; `add`/`update`/普通 `init` 都不读它。价值是"拒绝覆写 + 说清原因"而非"帮你刷新"(`main.go` 是应用入口、必然被改)。真 binary 自查: `init -n app --no-install` 后五个键全等于盘上哈希, 重跑 `--force` 五次"已一致"。
- ✅ **文档可以点名 add/update(2026-11-03)**:
  - **动机**: 上一批只让 `init` 能刷文档, 于是 ① 只用 `add` 装过组件、没跑 `init` 的项目拿不到这两份文档; ② 想只刷一份也得连组件一起动。
  - **做法**: `cliDocs = {DESIGN.md, AGENTS.md}` + `splitForWrite`(只按**基名**比对, `ui/DESIGN.md` 也认;`--view/--diff` 模式一律不拆, 文档名留给 registry 解析去报错) + `placeDocs(create)`。`add` 传 `create=true`(可创建), `update` 传 `false`(只刷已存在的, 缺了就答"没有 X (它由 xui init 写入; 要单独拿它: xui add X)") —— 与"`update` 不顺手装新组件"是同一条纪律。`lookupComponent` 的报错也指路: `"DESIGN.md" 不是组件, 是 CLI 下发的文档`。
  - **`scaffoldUI` 改为复用 `placeDocs`**(判定/清单只有一条路);顺带去掉 `docContent` 里对 DESIGN 的无意义 `renderUI`(见上一条的更正)。
  - **踩坑**: 把文档写入搬进 `placeDocs` 后**没人建目录了** —— `xui add DESIGN.md` 直接 fatal "写入失败: open ui\DESIGN.md"。修法: `placeDocs` 在真要写之前 `MkdirAll`(与 `install` 同一纪律), 且只在真写过之后才存清单 —— 否则 `update` 空跑会留下一个空 `ui/`。
  - **测试**: `TestNamedDocTargets`(点名 add 只创建被点的那份 + 混合目标 `add DESIGN.md AGENTS.md card` + update 不新增 + 改过的保留 + 基名容忍 + `--view` 模式不拆)。**测不出来的一次**: 该 bug 在 `captureOutput` 里走 `fatal` → `os.Exit`, 测试只剩 `exit status 1` 没有断言输出, 是真 binary 一把跑出来的 —— 记着: `fatal` 路径要用子进程测(如 `TestSkippedSummaryAndStrictExitCode` 那样), 不然静默变成"测试挂了但没说为什么"。
  - **实测**(真 binary 四步): `add DESIGN.md AGENTS.md card` 三个都创建;`update DESIGN.md` 只碰 DESIGN.md(手改的 AGENTS.md 计数不变);空目录里 `update DESIGN.md` → 只提示、不建 `ui/`;`init -n app -p components` 后 `update DESIGN.md -p app/components` → `已一致`。
- ✅ **组件目录的 DESIGN.md / AGENTS.md 纳入清单(2026-11-03)**:
  - **缺口**: 这两份以前是"存在就永远跳过" —— 等于第一次 `init` 那一刻定版, 之后 CLI 改了文档也传不到已有项目。实测证据: `myapp`(v0.8.x 建的)两份 AGENTS 里"API 看第九节"的错指(第九节其实是 **xcgui** 的清单)无法自愈。
  - **做法**: 新增 `placeFile`(内部就是 `classifyPlace` + 同一套措辞 + 写基线), `scaffoldUI` 先加载清单、写 DESIGN.md/AGENTS.md 并记录基线、存清单, 再进 `add()`(它 load 时会带上这两条, 合并保存不丢)。AGENTS.md 的写入从 `initProject` 移进 `scaffoldUI`(加 `dirAgents` 参数标明两种 init 的差异), 顺带补上以前漏做的 `{{UIDIR}}` 渲染 —— **给 `components/` 项目拷过去的 DESIGN.md 里写的还是 `ui/xxx` 路径**。
  - **`theme.go` 按用户要求不纳入**: 它就是给用户改主题的, 保持"存在就跳过, 加 `-o` 也不覆写"。
  - **写位置不变**: 目录级 AGENTS.md 仍只由普通 `init` 写(`init -n` 写项目根那份, 已在 `project_files` 清单里) —— 这次只解决"能不能更新", 不改"放哪"。
  - **更正(下一批核实的)**: 上面"做法"里那句"顺带补上 DESIGN.md 漏做的 `{{UIDIR}}` 渲染、以前拷进 `components/` 还写着 `ui/xxx`"**说过头了** —— `docs/DESIGN.md` 里 `{{UIDIR}}` 出现 0 次, 它的行文按 AGENTS 的规矩本就是同目录裸文件名、与目录叫什么无关, 没有漏渲染这回事。代码里那个 `renderUI(DESIGN 内容)` 是无意义调用, 已删并在 `docContent` 注释写明"需要渲染的只有 AGENTS.md"。
  - **测试**: `TestInitRefreshesTrackedDocs` 覆盖清单登记、改过保留、没改过随版本刷新、`-o` 才丢弃、`theme.go` 永不动、`--dry-run` 不改文件。**三条断言我自己写反过两次**(② 基线设成改动前的哈希 → 落进 placeEdited 而非 placeUpgrade; ③ 用非 -o 分支的措辞去断言 -o 分支; ② 的"刷新后应等于 designData"恰好是正确结果), 修正后全绿。
  - **实测**(真 binary, 六步): 首次 init 创建两份并登记清单; 手改 AGENTS.md 重跑 → `本地已修改, 跳过` 且内容保住; 改仓库 `docs/DESIGN.md` 模拟 CLI 升级 → `更新 ui\DESIGN.md (版本升级)` 且内容刷新; 还原后再跑 → 仍是"版本升级"不说"丢弃"; 未改动重跑 → `已一致`; 两次 init 幂等(16 行"已一致/跳过")。依赖回归 `add alert` / `add --all` + `go build ./ui` 通过。
  - **文档**: DESIGN 第五节加一条"文档也会跟着升级"(随 init 下发), README 未动(等用户对"已有项目"段用哪版表态)。
- ✅ **README 瘦身: 只留"怎么用"(2026-11-03, 461 → 394 行)**: 用户反馈太长。按 AGENTS 的分工把不属于"面向用户的安装与用法"的五类内容清出去, 规则已写进 AGENTS 的 README 条目(避免下次再长回来)。
  - **A 修复史与辩驳口吻(9 处)**: 「以前 `--force` 一个旗同时干两件事…能把你改过的 main.go 无声覆掉」「以前这条是写死 ui/ 的」「init 以前完全没有预览, 只能赌一把」「不会拿"没有差异"糊弄你」「收下 `-j` 又不生效是骗人」「默认 0 是有意的」「不该去改那个不相干模块的依赖」等 —— 全是向 reviewer 解释"为什么改", 用户只需要"怎么做"。**这些改动的过程与实测证据本来就在本文各批条目里, 没有信息损失**。
  - **B CLI 内部机制**: 探测就是拉一次 `registry.json`(6s 超时)、选路逐行打 stderr、拷到一半换源并"粘住"、清单里 `project_files` 这个字段名、`undefined: xui.PresenceOnce` 的成因推导。留结论(会换源、不会留半套、五种情况不动依赖), 细节以代码与 DESIGN 为准。
  - **C 三份重复**: 同一约定在 README / DESIGN 第五节 / `xui --help` 各抄一份(grep 证据: `只压进度输出` 1/1/3, `配套运行时` 2/1/7)。定死归属 —— **开关清单与改动判定以 `xui --help` 为准**, `-j` 的 JSON 字段表只在 README(别处没这份), 原理与坑在 DESIGN, 时间线在本文。README 的选项从 17 条散段改成一张 15 行的表。
  - **D 仓库内部/贡献者内容**: 删 `## 设计要点`(与 DESIGN 一~三节重复)、`## 参考实现` 一节(shadcn 仓库内路径 + "demo/ 是视觉验证程序")、"改任何组件的交互前先看 DESIGN 第四节末"那条**给 AI 的规则**(AGENTS 已有)。**核实过没有信息损失**: AGENTS 记的本地参考实现路径更准确(令牌在 `src/index.css`, README 原写的 `app/globals.css` 是上游仓库的形状), 逐组件的上游来源本文各条目也各有记录; hover 过渡/`xui.Hover`/`Presence` 机制在 DESIGN 有 17 处, 所以 README 的动画段压成"要做的两件事 + 指针"。
  - **E 组件表**: 逐行去掉 `With*/Set*` 全量枚举(59 → 58 行, 合并了 Avatar/AvatarGroup 与 Toggle/ToggleGroup 两行), 每行只留"作用 + 会影响选型的注意点"(ComboBox/Combobox 的命名陷阱、Popover 内嵌自弹窗要 `WithPopoverKeepOnBlur`、Tray 单实例警告、Textarea 随内容长高 vs Input+WithMultiline)。**踩到一次静默缺失**: 整段替换先吃掉了 `Label / Card / Badge / Separator`, 补回后仍漏了 Carousel / Resizable / Tabs / Tooltip —— 是拿 `registry.json` 逐键比对才发现的, 只 diff 上一版看不出来(上一版本身就是错的对照)。教训已写进上面的验证条。
  - **顺带修准一处死指针**: README 原说 DESIGN 第九节是"已验证 API 清单", 实际那是**本库依赖的 xcgui** 的 API 清单, 不是 xui 各组件的选项表 —— 组件完整选项改指向 pkg.go.dev 与组件源码注释(每个 `With*` 都有注释)。AGENTS 的 DESIGN 条目同步写清, 免得以后再指错。
  - **验证**: 组件名与 `registry.json` 逐键比对(65 键, 唯一两个不匹配是 `combobox-search` 这个文件键与顶层 `components` 键, 都不是组件名);表格行都以 `|` 收尾;`#cli` 锚点仍在(第 45 行引用它);被删的辩驳措辞 grep 无残留;`docs/` 与 AGENTS 没有指向被删章节的死引用。
- ✅ **CLI: 一批参数设计问题(2026-11-03, 延续 -o 措辞那条规则)**:
  - **规则**: 参数被接受就必须生效; 措辞不能超出证据; 结果(payload)与进度(progress)分两层。
  - **`-s/--silent` 不再吞掉命令结果**: 新增 `out`/`outRaw`(结果, 永远打 stdout)与 `info`/`infoRaw`(进度, 受 -s 压)。改为结果输出的有 `list` 的组件表与计数、`view`/`--diff` 的源码与差异头、`infoCommand`、`self-update --check` 的对比、`xui version`(原来走裸 `fmt.Println`, 与 -s 的关系不明)。实测修复前 `xui list -s` / `xui info -s` = **0 字节 + exit 0**(脚本读到"什么都没发生"), 修复后分别 3207 / 252 字节。
  - **升级提示改走 stderr**: `notifyAvailableUpdate` 原来 `info` 到 stdout, `xui view button.go > button.go` 会把"有新版"那行写进源码文件。
  - **`--diff`/`--view` 的过滤值匹配不到时不再谎报"没有差异"**: `diffFiles` 把 `matched`(过滤命中)与 `differs`(真有差异)拆开; 一个都没命中 → stderr `没有匹配的文件: X (给组件名或文件基名, 组件见 xui list)`, 命中但相同 → stdout `没有差异`。过滤值新增 `filterHit`: 文件基名、带路径的基名、**组件名**(`--diff=button` 与 `--diff=button.go` 等价, 用户刚在命令里打过它)。
  - **`self-update --check` 不接受版本参数**: 解析抽成 `parseSelfUpdateArgs`, `target + --check` 直接报错(原来把 `v9.9.9` 收下又丢掉)。
  - **`--view`/`--diff` 与 `--dry-run` / `-o` / `--no-install` 互斥报错**: 原来 `add()` 的 switch 让 view/diff 先赢、其余参数静默失效。
  - **`--no-install` 泛化到 add / update / 普通 init**: 字段 `componentOptions.noInstall` 早就存在且已接到 `ensureRuntime`, 只是解析器不给填 —— 于是"写组件但不动 go.mod"这个组合只有 `init -n` 能用。同时删掉"`--no-install` 只用于 `init -n`"那条限制(普通 init 也走 add 路径、也会抬依赖)。
  - **`update` 拒绝 `--all`**: `parseComponentArgs(cmd, args)` 现在带命令名。原来 `update --all` = `allComponents(reg)` 实测把 59 个从没装过的文件"将创建"出来 —— 名字叫 update、行为是 add。省略组件名本来就是"已装的全部"(实测 12 个)。
  - **测试**: `TestSilentKeepsCommandResults` / `TestDiffAndViewFilterTakeComponentName` / `TestParseSelfUpdateArgs` + 扩充 `TestParseComponentArgs`、`TestParseInitArgs`。
  - **文档**: CLI 帮助、README 选项表与「运行时版本」段、DESIGN 第五节(随 init 下发)。
  - **`--force` 与 `-o/--overwrite` 拆开(第二批)**: 以前一个 `-f` 同时干两件事 —— 既是"目录已存在且非空"的闸门([main.go 的 initNewProject](../cmd/xui/main.go)), 又透传成组件 install 的 overwrite, 而 `go.mod` / `main.go` / `README.md` / `AGENTS.md` / `.gitignore` 这五个模板是**无条件 `os.WriteFile`**、不看内容(实测 `--force` 后用户改的 `main.go`、`README.md` 直接没了, 只打一句"覆盖";同批的 `ui/button.go` 反倒有基线判定)。现在:
    - `force` 只开闸门;`-o/--overwrite` 才允许丢弃改动, 普通 `init [ui目录]` 给它 `-f` 直接报错(它本来就不覆盖已有文件, 收下不生效是骗人)。
    - 判定抽成共用的 `classifyPlace`(五种: create/same/upgrade/edited/unknown), `install` 的组件文件与 init 的模板文件走**同一套**;措辞与 `-o` 那条规则一致(基线对得上=升级直接替换, 对不上=本地已修改默认保留, 没基线=只说"无法判断来源")。
    - 模板基线记在同一份 `.xui-manifest.json` 的新字段 `project_files`(键相对项目根) —— `installation.Project` 由 `loadManifest`/`save` 全程保留, `initNewProject` 先写模板+存清单, 再由 `scaffoldUI` 里的 `add` 读回同一份补组件哈希(所以顺序必须是模板在前: `ensureRuntime` 要靠 `go.mod` 已在)。
    - **实测**: 改过 main.go/README.md/ui/button.go 后 ① `--force` → 三处都"本地已修改, 跳过"、内容保住;② `--force -o` → 三处"覆盖 (本地修改已丢弃)";③ 覆盖后基线重建, 再跑一次不再说丢弃;④ 清单里 `project_files` 五个键齐。
    - 测试: `TestInitForceKeepsEditedTemplates`(覆盖三条路径 + 无基线分支)、`TestParseInitArgs` 新增 `-o`/普通 init 的 `-f` 用例;`initNewProject` 签名多一个参数(4 个调用点同步)。
  - **参数一致性第四批(2026-11-03)**: 四项都是"能跑但不合逻辑"的那类。
    - **`list`/`search` 接位置参数当搜索词**: 实测 `xui search button` 原来报"未知参数 button"(最自然的写法走不通)。现在位置参数 ≡ `-q`;给两个不同的词报错不猜(`搜索词给了两个: -q "table" 与 "card"`), 同一个词用 `-q` 和位置各给一次不算矛盾、不报错。
    - **`-v` 的报错要指去向**: 上游 shadcn 是 `add -v, --view`, 我们的 `-v` 归了全局版本号(取舍不变), 但 `xui add -v button` 原来只说"未知选项 -v", 照文档敲的人会以为 `--view` 不存在。现在报错直接给"打印组件源码用 --view[=组件或文件]"。
    - **空值统一当场报错**: 新增 `inlineValue` 与 `nextValue` 的空值分支, 所有带值选项(`-c/--cwd`、`-n/--name`、`-p/--path`、`--view=`、`--diff=`、`-q/--query`、`-l/--limit`、`-o/--offset`)两种写法都不许给空值。原来只有 `-p=`/`-c=`/`-n=` 报错, 而 `--view=` / `-q=` 静默当"没给" —— `--view=` 于是从"只看一个文件"翻转成"全部打印";更狠的是 `xui add button -p ""` 会让 `filepath.Join("", f)` 退化成裸文件名, 把组件**直接拷进当前目录根**, `xui init -n ""` 则静默降级成普通 init。值被 shell 变量吃掉时必须当场失败。
    - **`info` 认 `-p/--path`**: 它原来写死读 `ui/` 且拒绝一切参数, 组件装在 `components/` 的项目里回答 "ui/: 未初始化" 是错的。新增 `parseInfoArgs`(`-p 目录` / `-p=目录` / `--path=目录`), 报告里的目录名跟着实际目录走。
    - 测试: `TestParseListArgsPositionalQuery`、`TestParseInfoArgs`、`TestParseComponentArgs` 补空值与 `-v` 用例;`TestParseListArgs` 里"裸 `button` 应报错"那条旧断言删除(行为已改)。
    - 实测(真 binary): `search button` 出 2 条;`-q table card` / `list button card` 报错;`add -v button` 指向 `--view`;`--view=` / `-p ""` / `-n ""` / `-q=` 全部当场失败;`info -p components` 报 `components: 未初始化`。
  - **第五批: 补上缺的三个能力(2026-11-03, 参数审计到此清完)**:
    - **`-j/--json`**: 新增 `printJSON` 与五个结果类型(`listJSON` / `infoJSON` / `viewJSON` / `diffJSON` / `checkJSON`), 覆盖 `list`/`search`、`info`、`view`、`add/update --view/--diff`、`self-update --check`。**只在真有结构化输出的命令上接受** —— `xui add card --json` 直接报错(写文件那条路径输出的是过程日志, 收下 `-j` 又不生效是骗人), `self-update --json` 必须配 `--check`。两条约定: 空数组给 `[]` 不给 `null`; 过滤没命中用 `matched=false` 表达(否则空 `files` 会被读成"这组件没文件"/"没有差异")。`--diff` 的 `state` 直接复用 `classifyPlace` 的四值(`missing`/`upgrade`/`edited`/`unknown`), 与人类可读输出同源。
    - **跳过汇总 + `--strict` + 退出码**: `install` 返回 `skipped`, 新增 `reportSkipped` 与 `exitPartial=2`。默认只向 stderr 打"共 N 个文件被跳过(…)"并 **exit 0** —— 保守跳过本地改动是这套设计的正确行为, 不该让人类手里的 `xui update` 报错; `--strict`(add/update)才用 2 失败, 与 `fatal` 的 1 分开, CI 由此能区分"跑挂了"与"没更新干净"。`--strict --dry-run` 成立(预览"会被跳过" + exit 2), 那就是 CI 的检查姿势。init 不给 `--strict`(建仓一步的取舍归人), 只给同一句汇总。
    - **`init --dry-run`**: 散装 bool 加到 5 个已经读不出含义(`initNewProject("app", true, true, false)` 里第二个 `true` 是什么?), 收成 `writeOpts{overwrite, noInstall, dryRun}`, `initProject` / `scaffoldUI` / `initNewProject` / `scaffoldProjectWinres` 统一走它。预览纪律 = 不建目录、不写文件、不写清单、不联网、不调 `xc`, 措辞一律"将…"。两个细节: ① 预览不落清单(写清单本身就是副作用, 还会洗掉旧条目); ② 预览新项目时 `ensureRuntime` 原来打"没找到 go.mod, 跳过运行时版本检查"—— 而 go.mod 正是这次"将创建"的东西之一, 这句会让人以为依赖不会被抬, 改成"(预览) 项目里还没有 go.mod; 真跑时会把配套运行时抬到 …"。
    - 测试: `TestJSONOutputShapes`(含 state 四值与 matched 语义)、`TestJSONFlagOnlyWhereItDoesSomething`、`TestSelfUpdateCheckJSON`、`TestSkippedSummaryAndStrictExitCode`(子进程验真实退出码 0/2 且改动保住)、`TestInitDryRunWritesNothing`(目录没被创建 / 不用完成时态 / 不调 xc / 改动保住)。setup 一律 `noInstall`, 单测不联网跑 `go mod tidy`。
    - 文档: CLI 帮助(退出码一段)、README(`-j` 字段表 + 退出码 + `--dry-run` / `--strict`)、DESIGN 第五节(随 init 下发)。
    - 实测: 退出码 6 条路径逐一对上; `init -n demo --dry-run` 前后 `ls` 为空; `info -j` 的 `componentsDir` 跟着 `-p` 走; `--diff nomatch.go -j` 给 `matched=false`。
  - **CLI 参数审计清完**(第一~五批)。唯一**故意不改**的: `-o` 在 `add/update` 是 `--overwrite`、在 `list/search` 是 `--offset` —— 那是 shadcn 自己的形状, 两个命令永不重叠, 跟着改反而破坏对齐。
  - **第六批: 审计时漏掉的两条(2026-11-03)**:
    - **`init -n` 的组件目录名以前写死 `ui/`**: 想要 `components/` 的人拿不到一个目录名正确的完整项目 —— `init -n` 必然先建 `ui/`, 再靠 `xui init components` 补第二个目录、手工删 `ui/`, 而且生成的 `main.go`/README/AGENTS 说的都是 `ui`。改法: `parseInitArgs` 让 `-p` 对两种 init 都成立(`init -n` 时它是"新项目里的组件目录", 普通 init 时与位置参数是同一个东西, 两个都给且不同则报错不猜), `initNewProject(name, uiSub, force, w)` 带着它走。模板里 16 处路径改成 token `{{UIDIR}}` + `renderUI` 渲染 —— **不用再加一个 `%s`**: 这些模板已有 `%s` 在填模块路径/项目名, 再加动词会让 `Sprintf` 参数顺序一眼看不出来, 填错一位就是一份能编译但说假话的 README。校验: 绝对路径与含 `..` 段的目录一律拒(清单落在组件目录里, 跳出去之后就找不到自己的基线)。**踩坑两条**: ① 校验里想用 `filepath.Join("root", uiDir)` 判跳出是无效的 —— Join 会把 `..` 直接消化掉(`../ui` → `ui`), 改成逐段找 `..`; ② 替换文案里写了反引号, 而模板本身是 Go raw string → 字符串被提前终止(本会话第二次踩这条, DESIGN 里就写着"原始字符串不能包含反引号")。
    - **`ensureRuntime` 会改到无关模块**: `findGoMod` 从组件目录**向上**找最近的 `go.mod`, 原来只挡了"找到 xui 仓库自己"这一种。在临时目录 / 别人 monorepo 的上层跑 `xui add`, 会去 `go get` 改那个不相干模块的依赖。判据两条满足其一才动手: 那份 `go.mod` 在当前目录之下(= 用户站着的项目, `-c` 已把 cwd 定在项目根), 或者它本来就 `require github.com/twgh/xui`(在子目录里跑的合法形态保住); 都不满足只提示不动。
    - 测试: `TestInitNewProjectCustomComponentsDir`(components/ 与清单落点 + 不该再生成 ui/ + `ui "app/components"` + 成品里不许漏未替换的占位符 + 之后 `add -p` 指得回去)、`TestEnsureRuntimeDoesNotTouchForeignGoMod`(无关父模块不动 / 父模块本来用 xui 则要抬)、`TestEnsureRuntimeStillBumpsProjectRoot`(守卫不能过头)、`TestParseInitArgs` 补 8 条 `-p` 用例。
- ✅ **CLI: 使用时提示可升级(2026-11-02)**:
  - **做法**: 缓存文件 `UserCacheDir/xui/update-check.json`(拿不到退 Temp)记 `checked_at + latest`; 每条命令正常结束后 `notifyAvailableUpdate(cmd)` 读缓存决定提不提示, 缓存放空/过期(24h)时**先写占位时间戳再派生** `xui __update-check`(隐藏命令, `Start` 不 `Wait`, 输出丢弃)后台跑 `go list -m github.com/twgh/xui@latest` 写回缓存 —— 前台永远不等网络。`fatal` 走 `os.Exit` 不触发 `defer`, 失败的命令不唠叨。
  - **提示条件**: 只有 `isReleaseTag(displayVersion())` 且缓存里也是发布 tag 且更低才提示(devel/go run 构建不提示, 那本来就是开发者在仓库里跑的);文案同时给 `self-update --check` / `xui self-update` / 关闭方式。
  - **关闭**: `-s/--silent`(连派生一起关, 静默模式不该起子进程)、`XUI_NO_UPDATE_CHECK=1`、`self-update` 与 `__update-check` 自身跳过。`xui info` 显示上次检查时间与结果(排查用)。
  - **测试**: `updateNotice`/`shouldProbeUpdate` 表驱动(有新版/已最新/本地更新/devel/没查到/缓存里是垃圾; 从没查过/23h/25h/时间戳在未来)、缓存读写与损坏退回空、路径形状。实跑验收: 首条命令秒回且几秒后缓存出现 `latest=v0.8.0`(证明异步不挡前台)、24h 内时间戳不变(不重复派生)、`XUI_NO_UPDATE_CHECK=1` 与 `-s` 都不写缓存、`info` 打出一行检查信息。提示文案本身由单测断言(devel 构建不会走到打印分支)。
- ✅ **CLI: `xui self-update` 自我升级(2026-11-02)**:
  - **命令**: `xui self-update [版本]`(默认 `latest`, 也吃 `main` / `HEAD` / `vX.Y.Z` / commit 短哈希; 裸 `0.8.1` 自动补 `v`; 认不出的直接报错不跑命令), `--check` 只比较当前版本与 `@latest` 解析到的版本不安装。流程 = `go install github.com/twgh/xui/cmd/xui@<目标>`。
  - **三个坑**: ① **正在运行的 exe 不许就地覆写**(Windows 拒绝访问、Linux 是 `ETXTBSY`)—— `go install` 失败且"跑的就是 GOBIN 那份"时, 把它改名成 `xui.exe.old` 让路再重试一次(改名两边都允许), 失败就报错给手动命令; ② **成功与否以新二进制跑出来的版本为证据**, 不看 `go install` 的退出码; ③ **跑的不是安装出来的文件**(路径里有 `go-buildXXXX`, 即 `go run` / `go test` 的临时产物)时直接拒绝并给出 `go install` 那条命令 —— 只认这个标记, 不认"在临时目录下", 免得把装在自定义 Temp 里的二进制误挡。
  - **GOBIN 与实际运行的那份不是一个文件**时: 照常升 GOBIN 并明确警告"你 PATH 里敲的 xui 是另一份"(本机就是这样: PATH 首选 `D:\GOProject\src\ui\xui\xui.exe`, GOBIN 是 `D:\GOProject\bin\xui.exe`)。
  - **查最新 tag 用 `go list -m github.com/twgh/xui@latest`** —— 查**包路径** `.../cmd/xui` 会一无所获(cmd/xui 不是独立模块), 这条是实测踩出来的; 走 go 命令而不是抓 tag 接口, 用的就是用户机器上的 GOPROXY, 与他 `@latest` 的结果(包括缓存滞后)一致。
  - **测试**: `cliInstallSpec` / `isTempBuildPath` 表驱动; `selfUpdateAt(exe, current, target, checkOnly) error` 是可测内核(seams: `goInstall` / `goListLatest` / `goBinDir` / `readBinaryVersion` 都是 var), 覆盖 默认目标/幂等/版本没变要说代理滞后/改名让路重试/网络失败给手动命令/临时构建拒绝/无 GOBIN 不谎报。实跑三条: `--check` 报 (devel) vs v0.8.0、`go run ./cmd/xui self-update` 被拒、`xui self-update v0.8.0` 升 GOBIN 副本并核对新二进制版本。
  - **文档**: README 安装/升级与命令表、DESIGN 第五节命令表、CLI 帮助、包注释。
- ✅ **`registry.runtime` 语义改成「配套版本」, 每次发布都抬(2026-11-02, v0.8.1)**:
  - **报障**: 用户 `xui update -o` 后 CLI 自己升到 v0.8.1, 但项目 `go.mod` 的运行时只升到 v0.8.0(= 当时 `runtime` 的值), 只能再手动 `go get -u github.com/twgh/xui`。
  - **根因**: 字段按"组件**要求的最低**运行时版本"来定 —— v0.8.1 只改 CLI、没新增运行时符号, 组件确实不需要它, 于是"够用就不抬"。但组件跟 `main` 走, 用户拿的是最新组件, 运行时停在旧 tag 就等于**少拿运行时的修复**(过渡表泄漏这类只改运行时的改动不会触发下限抬升)。
  - **改法**: 语义定为「与 main 上这批组件**配套的**运行时版本」= 刚发布的那个 tag,**每次发布都抬, 只改 CLI 也抬**;CLI 代码逻辑一行没动(目标本来就读 `runtime`), 改的是数据 + 措辞 + 发布流程。顺序仍是"先打 tag 再改 runtime"(写早了 `go get` 拉不到, CI 红)。
  - **同步**: `registry.json` → `v0.8.1`、schema 的 description/$comment、CLI 帮助与 `ensureRuntime` 三条提示语("配套运行时是 …")、README「运行时版本」段、DESIGN 第五节、AGENTS 硬规则、`init` 下发的 README/AGENTS 模板。
  - **验收**: `go vet/test ./cmd/xui` 绿;下限回归 —— `require=github.com/twgh/xui@v0.8.1`(goproxy.cn 还没收录, 用 `GOPROXY=direct`)后 `add --all` + `go build ./ui` 通过, 证明"配套 v0.8.1"编得过。
- ✅ **运行时版本下限: registry.runtime + CLI 自动抬 go.mod(2026-11-02)**:
  - **背景**: 组件跟 `main`, 运行时 `github.com/twgh/xui` 只能按 tag 取 —— 组件用了 main 新增的运行时助手(如 `xui.PresenceOnce`)而用户项目还钉着旧 tag 时, `add` 装得成功、`go build` 直接 `undefined`。v0.8.0 批次就踩过(this: toast/drawer/navigationmenu/screentoast 都要 PresenceOnce, 而 v0.7.1 tag 里没有)。
  - **做法**: `registry.json` 顶层加 `runtime`(起初定成"这批组件要求的最低运行时 tag",**同日改成"与 main 组件配套的版本 = 最新 tag",见上面那条**;schema 同步 + `parseRegistry` 校验格式, 认不出就忽略并警告); CLI 新增 `ensureRuntime(uiDir, floor, dryRun, autoInstall)` —— 从组件目录向上找 `go.mod`, 解析 `github.com/twgh/xui` 的 require/replace, 低于目标就 `go get github.com/twgh/xui@<tag>`(go.sum 一起更新)。挂在 `add`/`update` 的写入分支与 `scaffoldUI`(经 `add`)上。
  - **不动用户依赖的四种情况**: `--dry-run` 只预览、`init --no-install` 只打印命令、`go.mod` 把该模块 `replace` 到本地工作副本(开发者自己管版本)、找到的 `go.mod` 就是 xui 仓库自己(在仓库里跑 CLI)。
  - **CI 才算得住**: `registry-closure` 逐组件编译**不再 replace 到工作区**, 改成 `go mod edit -require=github.com/twgh/xui@<registry.runtime>` —— 组件引用未发布 tag 的运行时符号时直接编不过, 把"先打 tag 再上 main"变成机器保证(以前 replace 写法等于用本地最新运行时, 永远测不出这个洞)。
  - **测试**: `TestMain` 默认把 `goGetModule` 换成桩(单测绝不联网), `stubGoGet` 记录 dir+spec; 覆盖 add 抬版本/dry-run 不动/够新不动/更高不动/replace 不动/xui 自身 go.mod 不动/缺 require 也抬, 外加 `goModRuntimePin` 与 `versionBefore`/`isReleaseTag`/`parseRegistry(runtime)` 表驱动。端到端实测: 钉 v0.7.0 的临时项目 `xui add checkbox` 后 go.mod 变 v0.8.0 且 `go build ./ui` 通过。
  - **顺带**: `fallbackXuiVersion` v0.2.0 → v0.8.0(devel 构建生成项目时的回退版本, 旧值早就编不过)。
- ✅ **CLI: `-o` 不再把纯版本升级说成"本地修改已丢弃"(2026-11-02)**:
  - **背景**: 用户报障 —— 0.7.0 初始化、一个字符没改过的项目跑 `xui update -o`, 每个升级过的文件都打"覆盖 ui\checkbox.go (本地修改已丢弃)", 看着像自己有改动被丢了。
  - **根因**: `install` 的 switch 里 `case overwrite` 排在"本地哈希 == 清单基线(版本升级)"**之前**, `-o` 直接把所有差异文件归到覆盖分支、共用一句"本地修改已丢弃"。
  - **修法**: 把基线判定提到 `overwrite` 之前(未改动一律"更新 (版本升级)", `-o` 也是这句);`-o` 覆盖分支再按**有没有该文件的基线**分两种措辞 —— 基线对不上才说"本地修改已丢弃", 没基线(老项目 / 手删清单)说"无安装清单基线, 无法判断是否改过";默认跳过分支同样把原来"整份清单为空"的判定改成逐文件 `inst.Files[f]` 缺失, 避免"清单里没这个文件"被说成"你改过"。`--diff` 的来源标注同步。行为不变(该写的照样写), 只改判定顺序与措辞。
  - **测试**: 新增 `TestOverwriteWordingTellsUpgradeFromLostEdit`(干净项目 `-o` → 版本升级且无"已丢弃" / 真改过 `-o` → 本地修改已丢弃 / 无基线 → 默认只说"无法判断来源"、`-o` 只说"无安装清单基线"), 用新加的 `captureOutput`(换 `os.Stdout`+`os.Stderr` 到同一 pipe)抓文案;`install` 的函数注释与 README「更新时的判定」表同步成五种本地状态。
  - **验收**: 真实场景复现 —— 用 v0.7.0 的 registry 装 `checkbox radio`、再拿本地 main 跑 `update -o`, 输出改为"更新 ui\checkbox.go (版本升级)";`go vet/test/build`(amd64+386)全绿。
- ✅ **过渡条目不再随交互累积(2026-11-02)**:
  - **运行时**(`presence.go` / `anim.go`): 新增 `xui.PresenceOnce(hOwner, visible, dur, apply, done)`(键自分配、到位即回收)与 `xui.DropPresence(hOwner, key)`;导航菜单换页、抽屉拖拽回弹改用一次性键(固定键会命中已到位条目、动画只跑第一次);`newHoverOwner` 给宿主窗口挂 `WM_DESTROY` 摘表(只删表, 不对销毁中的句柄 `KillXCTimer`);通知被超量挤出 / `Clear` 直接销毁时用 `DropPresence` 清自己那条;图表宿主窗口的悬停监听登记同样在 `WM_DESTROY` 摘(残留失效句柄会让句柄复用后的新窗被误判"已挂过回调", 悬停提示再也不弹)。见 DESIGN 183。
  - **验收**: 探针 2 万次 `PresenceOnce` 只多几十个对象(同参数 `Presence` 多 2 万个);`go vet/test/build ./...`(amd64+386)与逐组件安装 + `add --all` 编译全绿。
- ✅ **ColorPicker 颜色选择器 + CLI `xui version`(2026-11-02)**:
  - **组件**(`components/colorpicker.go`): 触发区(色块 + `#rrggbb` + chevron, 走 `BnClick` —— 原生 Button 不向外部派发 `LButtonUp`)+ 弹层(SV 方块 / 色相条 / 预设色 / Hex 输入), 颜色以 `#rrggbb` 进出;`NewColorPicker` + `WithColorPickerValue/OnChange/Width/Placeholder/Presets` + `Value/SetValue/OnChange/Open/Close/Toggle/IsOpen`。圆与环一律两层实心 `FillEllipse`(1~2px 描边落在半像素上会毛边);选中环与圆点留 1px 缝(环色与色块常同色, 否则糊成"双圈甜甜圈");色相位置先夹进条内(否则 `h>360` 被 `math.Mod` 折回另一端);预设色列宽浮点四舍五入(整数截断让圆心列列左移)。见 DESIGN 184 前后与第四节组件表。
  - **CLI**: `xui version`(同 `-v` / `--version`)离线可用、不拉数据源, 本地构建带短 commit 与 `+dirty`。
  - **demo**: 表单5 新增「颜色选择器」卡。registry: 新增 `color-picker`(闭包 colorpicker / popup / input / scrollbar / group / textopt)。
  - **验收**: `xui add color-picker` 单独安装 + `go build ./ui` 通过;`add --all` 编译通过。
- ✅ **demo 主题面板 + 标题栏双击 / 弹层嵌套修复(2026-11-02)**:
  - **demo**: 亮暗切换独立成太阳/月亮按钮, 主题按钮改弹 Popover 卡片 —— 可点选的主题色块 + `ColorPicker` 自定义主色(前景色按亮度自动黑/白), 色块选中态用中央对勾而不是外圈环。
  - **Popover**(`popover.go`): 新增 `WithPopoverKeepOnBlur(bool)` —— 内容里嵌 ColorPicker 这类"自己会弹窗"的控件时必须开(否则一点宿主卡片先失焦关掉);打开时给**宿主窗口**挂 `WM_LBUTTONDOWN` 关卡片(元素级 `LButtonDown` 在点元素时被消费、窗口收不到, 只有空白区能关), 点触发区那一下先关再被 `RecentlyClosed` 挡下 = "再点一下关掉"。见 DESIGN 184。
  - **Window**(`window.go`): 标题栏自定义按钮上的双击不再把窗口顶成最大化 —— 元素级 `LButtonDBClick` 吞双击 + `pointOnCaptionButton` 矩形命中兜底(双击序列里 `GetStayEle` 可能已归零, 光靠它拦不住)。
- ✅ **DataTable 双击编辑 + Radio/Checkbox 编程接口(2026-11-02)**:
  - **DataTable**(`datatable.go`): `WithDataTableEditing()` 双击原地编辑(Enter/失焦提交、Esc 取消)、`OnCellEdit(fn(row, col int, old, next string) bool)` 校验回调、`DataColumn.ReadOnly`;自绘列也可编辑(编辑期间该格让位);编辑框挂窗口绝对定位, 单元格矩形由表头缓存 + 行高取模反推(不依赖滚动偏移);`releaseEditor` 用 `XC_IsHELE` 守卫 —— 窗口退出已先行销毁编辑器, 不再报"句柄无效"。
  - **Radio / Checkbox**: 新增 `Select()` / `SetSelected()` / `Toggle()` 与 `SetBackdrop(fn(*Theme) Color)`(整卡可点时需要: 指示器设鼠标穿透、由卡片统一调);`table.go` 配合小改。
  - **demo**: 表单5 新增 RadioGroup 选择卡片与整卡可点字段卡片;数据页表演示双击编辑。DESIGN 185(`LayoutEle` 默认鼠标穿透, 当命中区必须 `EnableMouseThrough(false)`)。
- ✅ **勾号 / 减号改 `DrawLineF`(2026-11-02)**: 整数版 `DrawLine` 把比例算出的亚逻辑像素坐标统一截断(且方向一致), 勾号整体偏左、右臂偏短, 减号不对称;改按 lucide 24 网格映射到 14px 内容区、减号两端对称取中心。线宽是物理像素、不随 DPI 缩放, 与坐标口径不同。DESIGN 186。
- ✅ **ScreenPopup 屏幕右下角常驻弹窗(2026-11-01)**:
  - **组件**(`components/screenpopup.go`): 复用 `popoverPanel` 的非激活阴影窗承载任意 xui 内容; `NewScreenPopup(hAnchor, WithScreenPopupWidth/Height/Offset/Padding/Gap/Duration/Focusable/CloseButton/Header/OnOpenChange/Content)` + `Show/Hide/Toggle/IsOpen/FitContent/Content/Handle/Destroy`; 自动高(隐藏时离屏量、打开中新增内容后同步父布局再 resize)、贴锚点窗口所在显示器工作区右下角、随锚点销毁(主动 Destroy 反注册监听)、主题切换重量重排; 不是通知: 单面板、手动显隐、不堆叠。
  - **退场淡出**: `Hide`/X/超时走 `popoverPanel.HideWithFade`(100ms 元素 alpha + 阴影浓度同步); 逻辑状态立即关闭, 窗口淡出结束才隐藏。阴影是窗口级绘制、不跟元素 alpha, 屏幕弹窗用 `SetShadowInfo` 的 depth=50×v 一起降(整窗 alpha 对复用透明窗会冻结, 不能用)。进出场共用面板的 `presenceKey`, 淡出中途重新 Show 从当前透明度反向淡入; `alwaysAnimate` 禁用快速重开跳过淡入, 保证退场有过渡可反向; `Destroy` 仍立即销毁。
  - **焦点配置**: 默认 `activate=false` 不抢焦点; `WithScreenPopupFocusable(true)` 传正常窗口(去 `WS_EX_NOACTIVATE`/不拦 `WM_MOUSEACTIVATE`), 但 Show 与离屏量高仍用 `SW_SHOWNOACTIVATE`、不调 `SetForegroundWindow` —— 显示不抢前台, 用户点击弹窗才由系统激活, 之后输入框可用、ESC 收起。配套 `keepOnBlur=true`: 失焦不自动关, 保持常驻面板语义。
  - **自动关闭与标题栏**: `WithScreenPopupDuration` 每次 Show 重新计时、Hide/Destroy 取消, 用自增 `autoGen` 丢弃已取消但已排队的旧回调(避免把重新显示的弹窗提前关掉), 计时不因悬停暂停; 到点走 Hide, 所以 `OnOpenChange(false)` 必触发。`WithScreenPopupHeader(title)` 在内容前建 28 高标题行(Weight 标题 + 28x28 ghost X 调 Hide), `WithScreenPopupCloseButton` 只要 X; `WithScreenPopupOnOpenChange` 给外部按钮/文案同步开关状态。
  - **修复(DESIGN 181)**: `WS_EX_NOACTIVATE` 只能拦住系统的点击激活, xcgui 处理元素点击时仍会把窗口顶到前台 —— 非激活弹层补 `WM_MOUSEACTIVATE → MA_NOACTIVATE`; 显示后与点击后 `GetForegroundWindow` 都保持主窗口。该修复同时覆盖 HoverCard / NavigationMenu / 菜单子层。
  - **demo**: 反馈2 新增「屏幕弹窗」卡(显示/隐藏、弹窗内「加一行」调 FitContent 向上长高、弹窗内「关闭」), 弹窗用 10s 自动关 + 「传输队列」标题 + X; 同卡加「可输入弹窗」演示 `WithScreenPopupFocusable(true)`(显示不抢前台, 点击后激活可输入, 常驻不超时, ESC/X/按钮收起); 两个弹窗互斥显示, 卡片状态文案随开关更新, 文案说明与 ScreenToaster 的分工。
  - **验收**: 150% DPI + 双屏真实鼠标 —— 主/副屏都贴对应工作区右下角(卡片距工作区 24, 窗口外含 5px 阴影带); 显示/点按钮/追加行/关闭后前台始终是 demo 主窗口; 追加 1 行窗口高 219→261 物理像素、底边不动, 新行可见; 标题 + X 显示在右上角, 10s 内点 X 立即收起、等待约 10s 自动收起, 两种关闭后前台都仍是 demo 且卡片按钮/状态同步(修复了 Button.SetText 后不重绘); 「可输入弹窗」显示后前台仍是 demo(不抢焦点), 点输入框后弹窗才激活并可键入文字, 点主窗口不自动收起(失焦保活), ESC 与 X 都能关且关后前台回到 demo; 关闭播放 100ms 淡出(XUI_ANIM_SCALE=5 逐帧抓到半透明中间帧); 阴影带亮度随内容一起升到背景值(外圈不再残留), 重新打开后阴影恢复; 淡出中途重新 Show 能反向淡入且 1.2s 后仍可见(旧退场回调没把窗口藏掉); 打开中切暗色卡片同步换色; 宿主销毁时弹窗一起销毁; `go build/vet/test ./...` 全绿; `xui add screen-popup` 闭包与 `add --all` 编译通过。
  - registry: 新增 `screen-popup`(files: screenpopup.go + popup.go; deps: button + label —— 标题栏的标题/关闭按钮, popup.go 是弹层底座、不是独立组件 key)。
- ✅ **winres 资源 + CLI init 生成图标资源(2026-11-01)**:
  - **demo 资源重新生成**: 删掉 `rsrc_windows_arm64.syso` —— xcgui 不支持 ARM, 只出 386/amd64; `demo/winres/winres.json` 用 `xc res init` 重新生成, 补齐 `RT_MANIFEST`(per monitor v2)与 `RT_VERSION`(项目名/文件名), 不再是只有图标的精简版; 自定义图标放回 `winres/icon.ico` 后执行 `cd demo && xc res make --arch amd64,386` 重出 syso。
  - **CLI `init -n` 生成 winres**: 新文件 `cmd/xui/winres.go` —— 内嵌默认图标(`cmd/xui/assets/app.ico`) + `xc res init` 同款完整 winres.json 模板(项目名按 JSON 转义后填进 RT_VERSION); 生成项目时写 `winres/`(已存在则跳过), 再执行 `xc res make --arch amd64,386`(只有 386/amd64)。本机没有 `xc` 时自动 `go install github.com/twgh/xc@latest`, 到 `GOBIN` / `GOPATH/bin` 找可执行文件; `--no-install` 不联网装, 只提示命令。
  - **测试**: `winresMake` 留测试缝(桩不依赖本机 xc), 断言 `winres/icon.ico`、完整 `winres.json`(三段 + APP + 项目名)、`rsrc_windows_{386,amd64}.syso` 且无 arm64; `projectWinresJSON` 覆盖项目名转义; `findXc(false)` 覆盖 xc 缺失报错。
  - **窗口图标一起设**: 只在托盘上设图标不会同步任务栏 / Alt+Tab / 任务栏预览窗。`xui init -n` 生成的 main.go 内置 `setWindowIcons`(从 APP 资源取 24x24 小图标与默认大图标)并按下面方式调用, demo 也补了同样两行; 生成的 README / AGENTS.md、仓库 README 与 DESIGN 180 写清三者分工与 `LR_SHARED` 不释放。
  - **配套**: 生成的 README / AGENTS.md 增加「图标与版本信息」小节(换图标 → `xc res make --arch amd64,386`, 没装先 `go install`, 只支持 386/amd64, 资源名 APP); 仓库 README 的 `init -n` 说明与 `--no-install` 口径同步。
  - **验收**: `go build/vet/test ./...` 全绿; 临时目录实跑 `xui init -n myapp` 生成 winres + 两个 syso, `go build` 出的 exe 带图标; 删掉 PATH 里的 xc 后重跑会走 `go install` 兜底。
- ✅ **托盘 + 主题跟进(2026-11-01)**:
  - **托盘左键保持最大化**: `showHost` 不再无条件 `SW_RESTORE`; `w.IsMaxWindow()` 时走 `SW_SHOWMAXIMIZED`, 否则 `SW_RESTORE`(见 DESIGN 178); demo 菜单的「显示主窗口」同样处理。实测: 最大化时点托盘图标仍最大化; 最大化 → 最小化 → 点托盘, 回到最大化并前台。
  - **托盘图标改用 exe 资源**: `demo/winres/winres.json` + `icon.ico` 由 `xc res make` 生成 `rsrc_windows_{386,amd64}.syso`(随仓库提交); 启用托盘时 `LoadImageW(GetModuleHandleW(""), "APP", IMAGE_ICON, 0, 0, LR_SHARED|LR_DEFAULTSIZE)` + `WithTrayIconHandle`, 删掉原来"写临时 .ico"的路径, 也顺带给 demo.exe 带上图标。README / DESIGN 178 补充该用法。
  - **主题色演示**: 标题栏调色板菜单新增「主题色」分组, 基础1 右列新增「主题色」卡片(默认/蓝色/绿色/紫色/玫瑰/橙色); `applyDemoTheme` 克隆内置主题后替换 `Primary / PrimaryForeground / Ring / SidebarPrimary / SidebarPrimaryForeground`, 亮/暗各一套, 全窗口实时生效(不重建窗口); README「换肤」补运行时改主色的代码示例。
  - **验收**: 亮色点"蓝色"后 Default 系列/步进器箭头/加载条变蓝, 切暗色仍保持蓝色且前景色自动换成深色; 卡片标签与菜单勾选同步; 托盘图标出现在任务栏溢出区(UIA 按名 `xui demo` 找到并可左键); 最大化/最小化恢复如上; `go build/vet/test ./...` 全绿; `xui add tray` 闭包与 `add --all` 编译通过。
- ✅ **ScreenToast 屏幕通知 + Tray 托盘图标/菜单 + demo 主题菜单**(2026-11-01):
  - **ScreenToast**(`components/screentoast.go`): 每条通知一个 `Window_Transparent_Shaped + WS_EX_TOOLWINDOW|WS_EX_NOACTIVATE` 置顶小窗, 贴显示器工作区右下角; `NewScreenToaster(hAnchor, WithScreenToastWidth/Offset/Gap/Duration/MaxVisible/RichColors/CloseButton)` + 与 Toast 同形的 `Show/Success/Error/Warning/Info/Loading/Promise/Update/Close/Clear/Count`。卡片排版/绘制复用 `toast.go`; 过渡挂锚点窗口(`withToastAnimOwner`)、转圈走 `xui.SpinDetached`(定时器挂宿主), 悬停整组暂停; 宿主 `WM_DESTROY` 自动销毁全部在屏小窗; 主题切换重新量高/重排(见 DESIGN 177)。
  - **Tray**(`components/tray.go`): `NewTray(hWindow, iconPath, tips, WithTrayMenu/WithTrayIconHandle/WithTrayLeftClick)`; 左键默认还原宿主, 右键弹出每次重建的 themed 菜单(`Menu.PopupAtCursor`); 监听 `TaskbarCreated` 在 Explorer 重启后恢复; HICON 所有权/宿主销毁清理已处理; xcgui 托盘 API 是进程级全局状态(见 DESIGN 178)。
  - **demo**: 反馈2 新增「屏幕通知」卡(成功/错误/警告/信息/带动作/常驻长文本)与「系统托盘」卡(启用/停用托盘; 菜单: 显示主窗口 / 发送屏幕通知 / 退出); 标题栏调色板按钮弹出「外观: 亮色/暗色」主题菜单; `demo/winres/icon.ico` 经 `xc res make` 编进 exe, 托盘用 `LoadImageW` 取 HICON(见下方 winres 条目)。
  - **修复(DESIGN 179)**: 任何承载 xui 组件的窗口都会经 `AttachWindow` 登记进主题重绘表, 但此前只有 AppWindow 在销毁时反注册 —— 关掉屏幕通知后再切主题, `XWnd_Redraw` 打到失效句柄会弹模态错误框并退出。现在 `AttachWindow` 在窗口 `WM_DESTROY` 时自动 `UnregisterWindow`, `SetTheme` 再用 `XC_IsHXCGUI` 过滤失效句柄。验证: 通知在屏时切亮/暗(窗口与通知同步换色)、关掉通知后再切主题不再崩。
  - **验收**: 150% DPI 真实点击 —— 成功通知 4s 自动关; 常驻通知手动关; 悬停 6s 不关闭、移开后 4s 关闭; 两条通知堆叠(新的在下); 切暗色时通知窗口同步变暗; 启用托盘后图标进入任务栏溢出区, 通过 UIA 触发图标左键回调(showHost 日志), 托盘菜单(同一 builder 弹出)亮/暗主题渲染与条目正确。`go build/vet/test ./...` 全绿; `xui add screen-toast` / `xui add tray` / `add --all` 闭包编译通过。
  - registry: 新增 `screen-toast`(files: screentoast.go; deps: toast)、`tray`(files: tray.go; deps: menu)。
- ✅ **CLI: 下发文档不再写死 `ui/` + 新增 AGENTS.md**(2026-10-31):
  - **DESIGN.md 目录无关**: 源码引用从 `ui/button.go` 改为同目录裸文件名(`button.go`), "ui/ 目录"表述改为"组件目录(默认 ui/)"; 目录名是 `widgets` / `src/widgets` 时下发的文档不再指向不存在的 `ui/`。
  - **AGENTS.md**: `xui init -n` 在项目根生成(运行/目录/添加更新/最小用法/改组件规则); `xui init [目录]` 在组件目录生成(不写死目录名)。README 归用户、可能被改写, 所以用法留一份在 AGENTS.md。已存在则跳过, 不覆盖用户改动。
  - **配套**: 生成的 README 模板、仓库 README、DESIGN 第五/六节同步; 仓库 AGENTS.md 增加"DESIGN 文件引用写裸文件名"与"用法说明随 init 下发 AGENTS.md"两条规则。
  - **验收**: `go test ./cmd/xui` 新增 `TestInitProjectDocsAreDirAgnostic`(自定义目录名、DESIGN 无 `ui/*.go`、重复 init 不覆盖 AGENTS.md)与 init -n 的 AGENTS 断言; 临时项目实跑 `init -n myapp` + `init widgets`。
- ✅ **DESIGN 面向用户的清理**(2026-10-31, 用户反馈"下发用户的文档不要写内部验证文本"):
  - 删掉内部验证过程与仓库流程: 探针/demo/验收与验证清单/上游参考同步/pnpm/测试文件名/本地参考实现路径/报障与录屏口径(约 250 行);"验证来源"列改"参考";组件路径统一 `components/` → 同目录裸文件名。
  - 合并重复的"实测"口径说明;保留全部技术结论、踩坑与第八节编号(源码注释依赖)。AGENTS 的 DESIGN 写作规则同步补充"不写内部验证过程"。
- ✅ **批次 12: Input Group 复合 addon**(2026-10-31, 参 shadcn input-group 文档 + 本地 App.tsx 对照卡):
  - **前置**: 本地 shadcn 参考实现补 `input-group.tsx` / `textarea.tsx` / `kbd.tsx` / `spinner.tsx`, 表单页加「输入组」对照卡(图标 / 文字 / 按钮 / Kbd / 下拉菜单 / Spinner / Textarea / block-start-end / 按钮尺寸档 / 禁用与校验), `pnpm build` 通过。
  - **组件**(`components/inputgroup.go`): 新增 `InputGroupAddon.MenuButton(text, icon, build)` —— 组内下拉菜单触发(默认 ghost + icon-xs, 菜单 click 弹出, 只 build 一次);addon 支持一个容器里放多个控件;按钮 xs/sm/icon-xs/icon-sm 的**布局高按尺寸档**算(24/28, 此前后者被压成 23);外扩量改加在 **addon** 上(含按钮 5 / 只含 Kbd 2, 每个 addon 只外扩一次)。
  - **踩坑(DESIGN 165)**: ① 外扩照搬到每个按钮上会让多按钮 addon 外扩两次(输入框多占 10px、按钮间距少 5px);② `fixButtonBox` 写死 24 会把 sm 按钮压扁;③ MenuButton 的菜单只 build 一次以保留勾选状态, 原生菜单是模态的(与 radix 非模态下拉不同)。
  - **demo**: 表单1 输入组卡新增两行(下拉菜单 / 一个 addon 里两个按钮 sm + icon-sm)。
  - **验收**: 探针矩形(单按钮 addon 溢出 5 / 按钮右缘距边框 3、两按钮只溢出 5 且间距 8 / 元素高 29、Kbd 溢出 2 且距边框 6、菜单点击出现 All/Files)+ demo 亮/暗 150% DPI(无裁切/重叠)+ `go build/vet/test ./...` 全绿;`xui add input-group` 闭包与 `add --all` 编译通过。
  - registry: `input-group` 的 deps 加 `menu`(MenuButton)。
- ✅ **批次 11C: 分面筛选升级成 shadcn 的 Popover+Command 面板**(2026-10-31, 对齐 tasks 的 `DataTableFacetedFilter`):
  - **面板**(新文件 `datatablefacet.go`): `Popover + Command` 取代原来的 `Menu.Check` —— 顶部搜索选项、条目左侧勾选框 + 右侧**当前行数**、点一项**不关闭**(连续多选)、底部"清除筛选"按钮;计数用 `facetCounts`(统计时排除本列自身的分面筛选, 与 TanStack `getFacetedUniqueValues` 同口径)。
  - **触发区自绘**(`facetTrigger`): Button 画不出"列名 | 竖分隔 | 选中胶囊", 改成自绘元素 —— 有选中铺 secondary、无选中 1px 描边; 胶囊最多两个, 3 个起收敛成"N 个已选"。
  - **Command 扩展**: `WithCommandItemChecked / WithCommandItemCount` + `SetChecked/SetCount`(勾选框 16px 在图标左侧, 数量右对齐 12px muted)。
  - registry: `data-table` 的 `files` 加 `datatablefacet.go`, `deps` 加 `command`、`popover`。
  - **验收**: 打开面板 → 4 项带图标与计数(7/7/6/4)、搜索框可用; 勾 1 个 → 表实时过滤、触发区出现一个胶囊; 勾 3 个 → 胶囊收敛"3 个已选"、面板不关闭、页脚同步; `go build/vet/test ./...` 全绿; 单装 + `add --all` 编译通过。
  - **用户复看后的修**: ① 面板改 `PopoverAlignStart` 左对齐; ② **每列只建一个常驻 Popover**(原来每次点击都新建 → 触发元素上的 toggle 回调越挂越多, 表现为"越开越闪"); ③ `WithCommandItemCheckable` 让未选中也画空框(否则勾选行左移 24px 对不齐); ④ Command 高度去掉多余的 heading 高度(最后一项与清除按钮之间原来空一大块); ⑤ 清除按钮改固定宽 + 左右 6px 边距(原来 `ItemFill` 让悬停底色溢出弹窗); ⑥ 列表与清除按钮之间补 1px 分割线。
  - **第二轮复看**: ⑦ 清除按钮高度 26 → 32(悬停底色太窄看着不舒服), 左右边距 6 → 4; ⑧ **Command 的布局项高度一起钉住**(`ItemSize`), 只设宽时分割线被推到更低的位置 → 那才是"空白太大"的真因, `cy = 输入行 + 条目数×条目高 + 8`(再少就裁行 + 出滚动条); ⑨ **未勾选时不显示清除按钮**(与 shadcn 一致), 收起要连布局项一起归零, 高度用新加的 `Popover.SetContentHeight` 直接改窗口(打开中 Refresh 不改高度, 会整块空白); ⑩ 点清除按钮时 `Command.ClearActive()`, 否则列表里那行还留着高亮(看着像两处都有焦点)。
  - **第三轮复看(2026-11-01, 前两轮未解决)**: 根因是**结构错了**, 不是数值没调准 —— 清除行是 Popover 内容流里的独立 Button, 内容区给每个子项自带 8px 间距, 于是"最后一项→分割线""分割线→按钮"各多 8px; 窗口高度再按内容补偿, 补少了按钮被裁到底边、补多了又变成白带。这轮把清除行搬进 `Command` 列表内部(内部分隔线 + 居中条目, 对应 shadcn 的 `CommandSeparator` + `CommandGroup` + `CommandItem`), 去掉 `p.line` / `p.clear` 与全部高度余量 → 最后一项→分割线 4、分割线→清除行 4、清除行→底边 4(150% DPI 原生截图逐像素量过)。
  - **第三轮工具栏**: 顺序对齐 tasks = 定宽筛选框(`dataTableSearchW=200`) → 分面触发区 → 重置(文字 + X) → `Weight` 撑开 → 视图。原来搜索框 `Weight 1` 会让胶囊变宽时输入框变窄、分面按钮整体左滑, 弹层却锚在原位 → 就是"状态按钮跑到弹层左边"; 现在输入框定宽, 分面左缘固定、只向右长, 视图始终贴右。窗口缩到 960 时固定 200 + 分面 + 重置会把视图挤出卡片, 所以工具栏 Size 时按可用宽度收窄搜索框(下限 100); 1200 宽下仍恒为 200, 已在 960/1200 双向缩放验证(窄窗收窄时触发区会随输入框移动, 这是固定宽与视图贴右不可兼得时的取舍)。
  - **第三轮行为**: 清除行现在走 CommandItem 的选中路径, 点它**只清选择、不关闭面板**(shadcn 的 Popover 语义), 搜索框焦点保持; 面板高度随底部行显隐前移/后移, 不再出现"按钮贴底"。`Command.ClearActive()` 的 `setActive(-1)` 修复保留(鼠标从底部行移回列表时最后一项能重新高亮)。
- ✅ **批次 11D: Data Table 多列排序 / 表头悬停 / 列拖拽 / 跨页全选**(2026-11-01, 补齐 11C 之后的待办):
  - **多列排序**: `DataSortKey{Col,Dir}` + `SetSortKeys/SortKeys/OnSortKeysChange`;`SetSort/Sort` 保留为主键入口。列头菜单仍是单列排序(勾选另一列 = 换成只按它排), **Shift+点击可排序表头**直接在该列上循环 升序 → 降序 → 取消, 未排序时追加为次键; 次键箭头后画次序数字(10px 加粗, 避免 9pt 常规被画成宋体)。`dataTableViewKeys` 按主 → 次逐键比较, 全键相等保持稳定顺序。
  - **跨页全选**: 表头勾选框普通点击仍只切**整页**; **Shift+点击**跨页勾满/清空当前筛选结果, 新增 `SelectAllFiltered/AllFilteredSelected`; 页脚"已选 x / y"本来按筛选结果统计, 跨页后自动正确。
  - **表头悬停 / 列拖拽**: 原生 List 表头只改 `NState` 不重绘 → 订阅表头元素 `MouseMove/MouseLeave/LButtonDown/LButtonUp`, 命中缓存的 `hdrRects` 后改状态并 `Redraw(false)`; 悬停底色走 `xui.HoverItem(表头句柄, 列号, active)` 过渡。只有可排序 / 可隐藏的表头可交互(勾选列、`NoHide` 操作列静止)。4px 起判拖拽, 目标边界画 2px 主色竖线; **起拖时**就置"吞点击"标志, 防止原生补发 `Header_Click` 弹出菜单; 松手在表头外时用左键位收掉残留状态。`DataTable.order` 保存全部列的显示顺序(隐藏列位置也保留), 拖拽只重排它, `DataColumn` 下标与排序 / Facet / Render 语义不变; "视图"菜单按当前显示顺序列。
  - **修复(用户复看)**: 悬停表头时第 N 行数据也跟着亮 —— 表头绘制回调收到的 `hEle` 是 List 本体, 与行悬停共用 `HoverItem` 的 owner+索引键; 改用 `GetHeaderHELE()` 的表头元素句柄做 owner, 行/表头键空间分开(见 DESIGN 176)。
  - **行拖拽未做**: 原生 List 没有行拖拽; 排序列 / 筛选 / 分页把"看到的位置"与原始行下标解耦, 拖拽落点要由业务定义(是否改原始顺序、跨页与隐藏行怎么算), 组件不替调用方决定 —— 见 DESIGN 差异表「DataTable(未做)」。
  - **文档**: DESIGN 新增 176(表头事件/拖拽), 162/170 更新, 交互语义表同步; 差异表只留下行拖拽与"拖拽不改列下标"两条。
  - **验收**: 150% DPI demo 真实鼠标 —— 悬停标题出现内侧圆角底色; Shift+点标题(升)+ Shift+点状态(次键, 显示 ↑2); 普通点标题菜单仍锚在该列下方; 把状态列拖到标题左侧立即换位且不弹菜单; 隐藏/显示优先级后拖拽顺序保留; Shift+点表头复选框页脚"已选 24 / 24 行"、翻到第 3 页仍全勾, 再 Shift+点清空; 普通点表头复选框只选当前页(4 / 24)。`go build/vet/test ./...` 全绿。
- ✅ **批次 11B: Data Table 分面筛选 / 列头菜单**(2026-10-31, 参 shadcn tasks 示例的 `data-table-faceted-filter.tsx` / `data-table-column-header.tsx`):
  - **分面筛选**: `DataColumn.FilterOptions []DataFilterOption{Label,Value,Icon}` —— 工具栏按列生成 `⊕ 列名` 按钮, 点开 `Menu.Check` 勾选清单(带图标), 有选中时按钮文字变"列名 N"并切 `ButtonSecondary`, 菜单底部有"清除筛选"; 判定 = 单元格**原始文本**相等, 列内 OR / 列间 AND, 与关键字叠加; 新增 `SetFacet/FacetValues/ResetFilters/OnFacetChange`, 关键字或分面生效时工具栏出现"重置"。
  - **列头菜单**: 表头点击不再循环排序, 改为弹 `升序 / 降序 / 隐藏` 菜单(`Menu.PopupAtCursor`); 升序降序是勾选项, 再点当前项 = 取消排序(保住原来的"升→降→取消"); `DataColumn.NoHide` 让行操作列不出现在"隐藏"里; 删掉 `nextDataSort`。
  - **踩坑(DESIGN 171/172)**: 分面筛选必须比原始文本(自绘列的原生文本是空串, 拿渲染结果没法比); 布局项"收起"要 `ItemWidth(0)` + `ItemMargin(0,…)` + `Show(false)` 三件套, 展开后按 `naturalWidth` 重算并 `XEle_AdjustLayout`, 只 `Show(false)` 会留一块空白。
  - **demo**: 状态列挂 4 个筛选项(待办/进行中/已完成/已取消, 带状态图标)、优先级列挂 3 个(高/中/低, 带箭头), 操作列 `NoHide`; 卡片描述改为"分面筛选 + 列头菜单"。
  - **验收**: 真实鼠标点 `状态` → 菜单四项带图标 → 勾"进行中" → 表只剩 7 行、按钮显示"状态 1"、"重置"出现、页脚"筛选出 7 / 24 行"、页码回 1/1; 点列头 → 升序/降序/隐藏菜单(锚在该列正下方);`go build/vet/test ./...` 全绿;`xui add data-table` 闭包 + `add --all` 编译通过。
  - **后续修复(用户报障, DESIGN 173/174)**: ① 工具栏在菜单里改状态后残留旧像素(旧输入框边框线 / 取消勾选后少一段边框) —— 模态菜单关闭时会用自己保存的屏幕盖回去, 改成菜单返回后 `updateToolbar() + Redraw(true)`;② 列头菜单跟着鼠标松开处跑 —— 表头绘制时缓存 `RcItem`, 用 `Menu.PopupAtElementRect` 锚到该列下方, 并试过 `LButtonDown` 按下即弹(会被随后的松开消息立刻关掉, 已回退)。
- ✅ **批次 11A: Data Table 富单元格 / 行勾选 / 列显隐**(2026-10-31, 参 shadcn tasks 示例的 `columns.tsx` / `data-table-view-options.tsx`):
  - **Table**(`components/table.go`): 加 `TableColumn.Align`(原生文本对齐)、`Table.SetColumns(cols)` 换列结构(`DeleteColumnAll` 后**必须重建行适配器**, 见 DESIGN 169)、内部钩子 `onCellExtra`(按单元格的扩展绘制, 见 167/168)。
  - **DataTable**: `WithDataTableSelection`(勾选列 + 表头整页全选 / 不确定态, 勾选按**原始行**存, 翻页 / 排序 / 筛选不丢, 勾选行整行铺 `Muted`)、`WithDataTableColumnToggle`(工具栏"视图"下拉 = `Menu.Check` 列清单)、`DataColumn{Render,Align,Hidden}`(富单元格不写原生文本)、`OnCellClick(row,col)`、`Selected/SetSelected/ClearSelection/IsSelected/SelectedCount/OnSelectionChange`、`SetColumnVisible/ColumnVisible/SetColumns`; 有勾选时页脚把总行数换成"已选 x / y 行"。
  - **踩坑(DESIGN 167~170)**: ① 单元格扩展必须挂 Table 内部钩子(另注册 `AddEvent_List_DrawItem` 会被行底色 + 行底边盖掉), 列索引/矩形直接取 `pItem.ISubItem` / `RcItem`;② 自绘列必须清空原生文本 —— 单元格文字是**项模板子元素**, `pbHandled` 拦不住, 会在自绘内容上再叠一层;③ `DeleteColumnAll` 不重建行适配器, 加回的新列文本全丢(`CreateAdapter` 才是重建点);④ 勾选模式给表格挂 `AddEvent_LButtonDown`, 用 `List.HitTestOffset`(元素客户区坐标)取行/列, 处理完 `*pbHandled = true` 吞掉消息, 原生单选才不会把行点亮。
  - **demo**: 数据页换成 tasks 风格任务表(勾选列 / 徽章 + 标题 / 状态图标 / 优先级图标 / `ellipsis` 行操作 + 官方 Edit/Copy/Favorite/Labels 子菜单/Delete), 行数扩到 24、页大小 10/20/30; 表格卡描述改成一行(长描述会被卡片裁掉)。
  - **验收**: ① 勾选 3 行 → 表头变不确定态(白色横杠)、3 行铺 Muted、页脚"已选 3 / 24 行"; ② 隐藏优先级列 → 列结构重建、标题列吃掉空出来的宽度、勾选与页码保留; ③ 真实鼠标点行 ≈ `OnRowClick` 触发且**没有**原生单选高亮(勾选模式); ④ `go build/test ./...` 全绿; ⑤ `xui add data-table` 闭包 + `add --all` 编译通过。
  - registry: `data-table` 的 deps 加 `menu`(视图下拉), 否则单装 `data-table` 会缺 `NewMenu`/`MenuOnCheck`。
- ✅ **批次 11: Data Table 数据表格**(2026-10-31, 参 shadcn data-table 文档 / TanStack Table 的 tasks 示例):
  - **组件**(`components/datatable.go`): `NewDataTable(x,y,cx,cy,parent, []DataColumn{Title/Width/Sortable/Compare}, WithDataTableSearch/NoSearch/PageSize/PageSizes/FilterColumns)`;`SetRows/AddRow/Refresh`、`SetFilter/Filter`、`SetSort/Sort`、`SetPage/Page/PageCount`、`SetPageSize/PageSize`、`TotalRows/FilteredRows`、`OnSortChange/OnPageChange/OnFilterChange/OnRowClick`。
  - **交互**: 可排序表头点击循环 **升序 → 降序 → 取消**(后来在 11B 改为列头菜单, 11D 加 Shift+点击多列排序; 图标 arrow-up-down/up/down, 平局保持原顺序);排序与筛选变化都回第一页;顶部筛选不区分大小写、子串匹配、默认全列;页脚 = 总行数(筛选时"筛选出 x / y 行")+ 每页行数 Select + "第 x / y 页" + 首页/上一页/下一页/末页(到端点禁用);空态"暂无数据 / 没有匹配的数据";行点击沿用 Table 的原生单选, 回调回传**原始数据**行下标。
  - **排序口径**: 数字(允许货币符号/千分位/百分号)按数值;英文与数字段按自然顺序(同 `localeCompare numeric:true`);中文按 UTF-8 码位;`DataColumn.Compare` 可覆盖。
  - **踩坑(DESIGN 162~164)**: ① 排序图标必须在 Table 的表头绘制回调里追加 —— 另注册 `AddEvent_List_Header_DrawItem` 会被组件自己的不透明底色盖掉;空状态走 List 的 `PAINT_END`;② Input 的清除按钮走程序化 `XEdit_SetText`, **不发原生变更事件**, 清空后筛选不刷新;修在 Input(内部 `changeFns` + 清除后 `emitChange`), 并在程序化 `SetFilter` 后补 `Redraw`(内嵌件命中区是 paint 时重建的);③ `cy=0` 时 Auto 父级里的 Weight 表格塌成 0, 连 `ItemMinSize` 都不算 —— 根元素要先把初始高度设成"工具栏 + 每页行数 + 页脚"。
  - **附带修复**: `Input` 的清除按钮现在会触发 `OnChange`(所有 `WithClearButton + OnChange` 的输入框同步受益, 此前点 × 清空后回调不执行)。
  - **demo**: 数据页「数据表格」卡改用 DataTable(12 行客户数据、页大小 10/20/30、全列可排序), 树卡片保留;页签仍 19 页。
  - **验收**: 探针(清除筛选 6→12 行、表头点击 sort col/dir、页脚 Select 弹出窗口 1→2、下一页/首页、Auto 高 484)+ demo 150% DPI 亮/暗(排序三态与图标、输入筛选 6/12、空态、每页行数 10→20→10、翻到第 2 页、运行中切主题)+ `go build/vet/test ./...` 全绿;`xui add data-table` 闭包与 `add --all` 编译通过。
  - registry: 新增 `data-table`(files: datatable.go; deps: table/input/button/label/select)。
- ✅ **CLI: `update` 区分"版本升级"与"本地改动"**(2026-10-30):
  - **背景**: 以前 `install` 只比对"本地内容 vs 远端内容", 分不清"用户改过"和"版本升级导致源码变了" —— 跨版本 update 时每个文件都算"有差异", 默认全部跳过, `xui update` 实际等于空转(只刷一串警告)。
  - **做法**: `add` / `update` 结束时在组件目录写 `.xui-manifest.json`(CLI 版本 + 文件名 → sha256, 点开头 go 工具链忽略)。update 时逐文件: 缺失 → 创建; 内容一致 → 跳过; **本地哈希 == 清单哈希**(装完没人动过) → 直接替换并报"更新: 版本升级"; 哈希对不上 / 没有清单 → 保持"警告 + 跳过", `-o` 覆盖后清单重建。
  - **兼容**: 老项目没有清单 → 退回保守模式(一律跳过, 提示"没有安装清单可判断来源"), 加一次 `-o` 即重建清单。
  - **验收**: 新增 `TestUpdateUsesManifestToTellUpgradeFromLocalEdit`(add 写清单 → 远端升级自动替换 → 手改后跳过 → 删清单回退保守); 真实 CLI 在临时项目走通四条路径(add 生成清单 / 换源升级"更新 (版本升级)" / 手改后跳过 / `-o` 丢弃改动)。帮助文本与 README 同步(update 行改写 + "更新时的判定"表)。
- ✅ **CLI 参数一致性审查**(2026-10-30):
  - **未知命令的退出码**: 以前打 usage 后返回 0, 脚本里 `xui foo || exit 1` 判不出来; 现在 `xui: 未知命令 "foo" (见 xui --help)` + 退出 1。
  - **`-h` / `--help`**: 任何位置都打帮助(`xui add --help` 以前报"未知选项 --help"), 退出 0; usage 的选项表补上这一行。
  - **需要值的选项不再吞掉后面的选项**: `xui add -p --all` 以前把 `--all` 当目录名, 最后报出莫名其妙的"用法: xui add <组件...>"; 现在 `-p 需要一个值 (后面紧跟的是选项 "--all")`。统一走 `nextValue`(负数不算选项, `-l -1` 仍落到"需要正整数")。
  - **短选项支持 `-x=值`**: `-p=src` / `-c=dir` / `-q=词` / `-l=5` / `-o=2`, 以前只有 `-n=` 与长选项支持, `-p=ui` 会报"未知选项 -p=ui"。
  - **全局选项可放在命令前**: `xui -s list` 以前把 `-s` 当未知命令; 现在先剥全局选项再认命令。
  - **`--diff` 标出差异来源**: 每个文件头注明「本地没有 / 本地未改动, 纯版本差异 —— update 会直接替换 / 本地已修改 —— update 会跳过, 需 -o」, 与 update 的判定对齐。
  - **dry-run 文案**: 跳过类提示改为"将跳过"(其余分支都已是"将创建/将覆盖/将更新")。
  - 单测: 未知命令退出码(子进程)、`-h` 任意位置、短选项 = 形式、选项后紧跟选项报缺值; `go build/vet/test ./...` 全绿, 真实 CLI 逐条实测退出码与文案。
- ✅ **批次 10: Chart 图表**(2026-10-30, 参 shadcn chart / recharts 示例):
  - **组件**(`components/chart.go`): `NewChart(x,y,cx,cy,parent, WithChartKind(ChartBar/ChartLine/ChartArea/ChartPie/ChartDonut), WithChartData(labels, ChartSeries{Label, Values}...), WithChartStacked/Curve/Dots/BarLabels/Grid/Tooltip/Legend, WithChartYFormat/YDomain, WithChartInnerRatio, WithChartCenter(title, sub))`;运行时 `SetData/SetKind/SetStacked/SetCurve/SetDots/SetGrid/SetTooltip/SetLegend/SetBarLabels/SetYFormat/SetYDomain/SetCenter/SetInnerRatio`,点击数据点 `OnPointClick`。
  - **形态**: 柱状(多路并排, 柱顶数值 + 数据端圆角 4)、**横向柱(`WithChartHorizontal`)**、堆叠柱、折线(平滑采样 + 数据点)、堆叠面积、饼图、环形图(中心两行文字)、**径向图(`ChartRadial`, 每分类一层同心弧 + 背景轨)**、**雷达图(`ChartRadar`, 等角轴 + 闭合多边形 + 悬停轴高亮)**;数值轴按数据自动取整齐刻度(1/2/2.5/5 × 10^n),图例可点(点后临时隐藏该分类)。
  - **交互**: 悬停柱/曲线出竖向指示线 + 提示卡(分类 + 各路数值),饼环悬停扇区外扩 + 提示卡;坐标柱可点(`OnPointClick(cat, series, value)`)。
  - **踩坑(DESIGN 159 / 160)**: ① D2D 下曲线绘制是空实现, 平滑曲线自己采样成折线;② ScrollArea 里的元素收不到元素级 MouseMove, 悬停挂宿主窗口级 `AddEvent_MouseMove` + `XEle_GetWndClientRect`;③ 隐藏页图表矩形还在原位, 命中前沿父链查 `XWidget_IsShow`;④ 中性主题 `Chart1..5` 是灰阶, 片内百分比按亮度差在 Foreground/Background 里取更对比的(不能写死 background, 也不能按"片色亮就用 Foreground" —— 暗色主题的 Foreground 也接近白);⑤ 提示卡画在元素内(翻转/夹紧), 不建小窗;⑥ **扇区边缘锯齿**: `XDraw_FillPolygonF` 无抗锯齿, 改走 D2D 直通 `FillGeometryColor`, 且必须先用 `XDraw_ConvRect` 换算坐标 + 按 `sx/sy/DX/DY` 设变换(否则高 DPI 下整个图形缩到 1/1.5 并偏左上), 变换要 defer 恢复;⑦ 百分比标签卡着 `TextWidth` 给框会被折行(`DrawText` 自动换行), 左右各留 4px。
- **本轮(2026-10-30)用户报障二次修**: 环形图/饼图外缘锯齿 + 扇区内数字折成 `48` / `%` 两行 —— 见 DESIGN 160;探针像素扫描确认边缘出现 1px 中间灰度(255→207→64)、标签为单行, 亮/暗主题各验一次。
- **同日补齐三种形态**: 横向柱(`ChartBar + WithChartHorizontal`)、径向图(`ChartRadial`)、雷达图(`ChartRadar`), demo 图表页 6 卡 → 9 卡(新增"横向柱状图/径向图"一行 + "雷达图"整行), 实现坑见 DESIGN 161。验收: 探针三图截图(横条数值/分类对齐、径向四层弧按值扫角、雷达六边形网格与两多边形/标签不被裁)+ 真实光标悬停三图各出提示卡(横向柱命中"4月"、径向命中"平板 130/15%"、雷达命中"性能 186/80")。
  - **demo**: 新增**图表**页(17 号页, 9 张卡: 柱状 / 堆叠柱 / 折线 / 面积 / 环形 / 饼 / 横向柱 / 径向 / 雷达——末两张一行, 雷达整行), 页签总数 19(基础4 / 表单5 / 导航4 / 反馈3 / 图表 / 数据 / 图标);目录 `registry.json` key = `chart`。
  - **回归**: `add chart` 闭包与 `add --all` 均编译通过;`go test ./...` 通过;截图核对柱/折线/面积与探针里的饼/环(含悬停提示卡)。
- ✅ **批次 9: Sidebar 侧边栏**(2026-10-30, 参 shadcn sidebar / radix-nova):
  - **组件**(`components/sidebar.go`): `NewSidebar(x,y,cx,cy,parent, WithSidebarSide/Variant/Collapsible/Width/IconWidth/Open/Rail/NoShortcut/OnOpenChange)`;外壳 = 左侧(或右侧)面板 + 主内容区 `Main()`, 只接受确定高度(内部 Content 是 ScrollArea, 吃剩余高度)。`Header()` / `Content()` / `Footer()` 三段 + `AddHeaderItem` / `AddFooterItem`;`AddGroup(label)` 返回分组(标签/组动作/菜单), `AddItem(text, icon, WithSidebarItemActive/Size/Variant/Badge/Tooltip/Disabled/OnClick/Action/ActionOnHover)`;`AddSub()` 子菜单(`mx-3.5 + 1px 竖线 + px-2.5`, 右侧 chevron, 点击父项 200ms 开合, `SubOpen` / `SetSubOpen` / `ToggleSub`);`AddSeparator` / `AddTrigger`;`Open` / `SetOpen` / `Toggle` / `OnOpenChange`;`SetActive` / `SetBadge` / `SetTooltip` / `SetAction` / `SetDisabled`。
  - **交互**: 宽度 200ms 过渡(offcanvas 面板滑出 / icon 收成 3rem 图标栏 / none 固定);icon 折叠时菜单项 32×32、分组标签/子菜单/徽章/动作隐藏, 菜单项悬停弹右侧 tooltip(delay 0);子菜单点击父项开合、chevron 旋转;Ctrl+B 开合;rail 16px 热区悬停出 2px 线、点击开合;三种外观(sidebar 内缘 1px 分隔线 / floating 8px 边距 + 圆角 + 描边 / inset 外层 sidebar 底色 + 主内容区圆角卡片)。
  - **踩坑(DESIGN 158)**: ① 原生 Button 会截走子元素鼠标事件且 BnClick 仍发到整行 —— 菜单动作钮改成按钮内部 20×20 命中区;② Button 事件 `pPt` 与元素客户区口径不一致, 用 `GetCursorPos + ClientToScreen + XEle_GetWndClientRectDPI` 反算;③ 普通 Element 悬停不自动重绘(In ScrollArea 里 MouseStay 也不可靠), rail 改窗口级 MouseMove 命中;④ 构造期 `SetZOrderEx` 访问违例, 用 `SetZOrder(0)`;⑤ 面板高度必须确定(Content 的 Weight);⑥ icon 折叠必须同时关掉动作命中, 否则不可见命中区会盖住中央图标;⑦ 初始 `WithSidebarOpen(false)` 要直接把 progress 落 0。
  - **demo**: 新增**导航4**(13 号页) —— inset 外观 + icon 折叠 + 分组/子菜单/徽章/显示在悬停的动作钮 + rail + Ctrl+B;主内容区状态文字跟随点击/动作/分组动作实时更新。页签总数 18(基础4 / 表单5 / 导航4 / 反馈3 / 数据 / 图标)。
  - **上游参考**: `shadcn/src/components/ui/sidebar.tsx`(registry new-york-v4, 727 行)+ `src/hooks/use-mobile.ts` + `skeleton.tsx`, App.tsx 导航页加对照卡(固定高容器内 override `sidebar-container:absolute`), `pnpm build` 通过。
  - **验收**: 探针(展开 256 / icon 收起 48、floating 收起 66(面板 50)、offcanvas 收起 main 全宽且面板滑出、右侧镜像; item/label/sub 矩形; 长文本省略; 禁用降色)+ 真实交互(demo 150% DPI: 点击触发器/菜单项/动作钮/分组 +、子菜单开合与 chevron 旋转、Ctrl+B、rail 悬停 2px 线并点击、折叠态 tooltip、亮/暗主题、状态文字跟随)+ `go build/vet/test ./...` 全绿; `xui add sidebar` 闭包与 `add --all` 编译通过。
  - registry: 新增 `sidebar`(files: sidebar/scrollarea/scrollbar/tooltip/button/group/textopt/press; deps: 无)。

- ✅ **批次 8: Resizable 可调整分栏**(2026-10-30, 参 shadcn resizable / react-resizable-panels v4):
  - **组件**(`components/resizable.go`): `NewResizableGroup(x,y,cx,cy,parent, WithResizableVertical/Disabled/OnResize)` + `AddPanel(WithResizableSize/Min/Max)` + `AddHandle(WithResizableGrip)`; 面板按百分比分主轴空间(手柄固定 4px, 窗口缩放保持相对比例), 像素宽用累计边界取整; 分隔条 1px `bg-border` + 4px 热区 + 可选 4×24 抓手; 拖动捕获到分组(手柄随布局移动, 不能当坐标原点), 相邻面板到 min 后继续挤压同侧更远的、增长端受 max; 方向键 5%、Home/End 到边界、双击"有显式默认值的一侧"复位; 点击分隔条聚焦后方向键可用(嵌套元素不在 xcgui 的 Tab 链上, 见 DESIGN 157)、focus-visible 一条更粗的 ring 单线、col/row-resize 光标; 一侧面板收到 0 时分隔线贴到分组边缘、抓手隐藏; 面板是流式容器, 内容直接放进去。
  - **踩坑(DESIGN 157)**: ① 分组主轴必须确定尺寸(Auto 下百分比面板停在创建时的 1px); ② 百分比→像素按累计边界取整, 逐块 round 会留 1px 缝/向右溢出; ③ 鼠标捕获必须落到**分组**而不是手柄(手柄只有 4px 且拖动中会移动), 坐标换算到分组客户区; ④ 键盘同 152 挂窗口级; ⑤ 探针合成鼠标: `XEle_GetWndClientRect` 是逻辑坐标而 `ClientToScreen/SetCursorPos/mouse_event` 走物理坐标, 150% 下要 `XEle_GetWndClientRectDPI`; `PostMessage(WM_LBUTTONDBLCLK)` 不会派发到元素, 双击要真实 `mouse_event`(间隔小于系统双击时间), 并先把光标移进窗口刷新悬停命中。
  - **demo**: 基础3 新增「可调整分栏」卡(横向 35/65 + 右侧嵌套纵向 40/60, 带抓手), 百分比文案跟随 `OnResize` 实时更新; 各面板都设 `WithResizableMin(20)`, 分隔条拖到端点时不会贴到 demo 外框(否则分隔线 + 外框看起来像"两条线")。
  - **验收**: 探针全绿(初始 35/65 与嵌套 40/60、窗口缩放保持比例、SetSizes、→/Home/End、真实双击复位 30/70、真实拖动 +120 逻辑像素 = 41.19%、纵向 ↓、禁用后键盘无效) + demo 150% DPI 拖动/键盘/双击/切页回归 + 暗色焦点环截图; `go build/vet/test ./...` 全绿; `xui add resizable` 与 `add --all` 闭包编译通过。
  - **后续修正**(用户截图): ① 抓手没居中(左多右少)—— 抓手用整数 `(Left+Right)/2`, 分隔线按设备像素取整, 150% 下差半个逻辑像素; 改为两者共用 `(c+0.5)/scale` 设备中心, 抓手用 `FillRoundRectF`。② 纵向分隔条拖到上面时出现两条线 —— 焦点环原本是内缩 1px 描边, 在 4px 厚的手柄上变成上下两条平行线; 改为以分隔线为中心的一条 ring 色带(约 3 逻辑像素, 线画在带中央)。③ 二轮反馈"还是偏左": 4 逻辑像素的抓手在 150% 下是 6 物理像素(偶数), 以 1 物理像素的线为中心永远一边多 1px; 厚度轴改取**奇数设备像素**(5), 实测抓手与线中心差 <0.1px。④ 二轮反馈"上面还是两条线": 焦点态不再叠"色带 + 细线", 直接画一条更粗的 ring 色**单线**(约 3 逻辑像素), 从根上避免任何"两条线"的观感; 聚焦/未聚焦都只有一条线, 只是粗细和颜色不同。
  - **再修正**(二轮截图): ⑤ 用户要求允许面板收到 0 —— demo 去掉 min, 改为"收起侧的分隔线贴到手柄外缘、抓手隐藏": 线画在中心时距外框 2px, 顶边是两条线、底边因取整只差 1px 看着像一条; 贴边后顶/底都并进外框(探针: 顶 95/底 481 各只剩 1 行)。⑥ **Tab 到不了分隔条是 xcgui 的限制**: Tab 链只覆盖窗口内容区的直接子元素, 套一层布局容器就被跳过(探针: 直挂内容的可聚焦 Element 可达, 放进 LayoutEle/Element 后 Button 也跳过; EnableKeyTab 是"接收 Tab 输入"不是加入焦点链); 已从 demo 文案与 DESIGN 中移除"Tab 可聚焦"的承诺, 并在 DESIGN 第七节登记; 分隔条改为点击聚焦后方向键操作。
  - ⚠️ 如果是在**已拷贝组件**的项目里验收: 本轮修复只在本仓库 `components/resizable.go`, 需要在该项目里 `xui update resizable`(或重新 `xui add resizable`)才会生效。
  - registry: 新增 `resizable`(单文件, 无依赖)。

- ✅ **Tabs / Tooltip 补齐上游特性**(2026-10-29, 参 shadcn radix tabs / tooltip 文档, DESIGN 155/156):
  - **Tabs**(`components/tabs.go`): `NewTabsItems` + `TabsItem{Text, Icon, Disabled}` 支持行内图标(size-4 + gap-1.5)与单标签禁用(文字/图标 50% 预混、点击与方向键都跳过); 键盘改为 **radix 的 roving focus**: 整块列表一个 Tab 站点, 标签按钮全部 `EnableFocus(false)`, ←/→/↑/↓ 移动内部焦点、Home/End 首末、端点不循环, `WithTabsActivation`/`WithTabsManual` 控制"移动即切换 / Enter·空格才切换"(默认 automatic), 焦点环只画在内部焦点标签、且仅键盘来源; value 语义 `WithTabsValues` + `ActiveValue`/`SetActiveValue`/`OnValueChange`; `BindPanel` 按选中项显隐面板并重排父级; line 变体补 gap-1 与"下划线贴当前行底边"; 暗色选中态改 `bg-input/30 + border-input`。
  - **Tooltip**(`components/tooltip.go`): 四方向 `WithTipSide` + `WithTipAlign` + `WithTipOffset`, 放不下自动翻对侧再夹进工作区(箭头始终指向元素中心并夹进圆角); 显示延迟 `WithTipDelay`/`SetDelay` 与跳过延迟 `SetSkipDelay`(radix 的 skipDelayDuration, 默认 300ms); 键盘焦点进入也显示(鼠标点击产生的焦点不算); 内容右侧可挂快捷键块 `WithTipShortcut`(Kbd, 同时把右内边距收到 6); 受控 `Show`/`Hide`/`IsOpen`。
  - **踩坑**: ① 多个 Tooltip 实例共用固定过渡键 → 抢同一条 presence, 后显示的停在元素 alpha 初始值(气泡发灰), 改为每实例 `xui.NextPresenceKey()`; ② 显示中切换目标时上一次的进场帧还在跑, 会用旧 px/py 把窗口拉回旧位置(表现为"时好时坏"), 加 `fadeGen` 代际作废过期帧; ③ **ScrollArea(LayoutFrame) 里的元素收不到元素级 MouseMove/MouseStay**(窗口级回调有、元素计数器为 0) → 页面里 tooltip 全不弹, 加窗口级命中测试兜底; ④ `windowOf` 一步 `XC_hWindowFromHWnd(XWidget_GetHWND(ele))` 对滚动区元素返回 7, 沿 HWND 父链找真窗口; ⑤ 命中测试必须判祖先可见性(隐藏页面的元素矩形还在原位, 会弹出别的页的文案); ⑥ 标签按钮不可聚焦后点它列表拿不到键盘焦点, 在 `BnClick` 里补 `XWnd_SetFocusEle`; ⑦ 焦点环不能整块填充(未选中标签透明, 内圈会透出来发灰), 画外扩 3px 的**环带**描边; ⑧ 键盘处理仍必须挂窗口级(同 152)。
  - 附带修掉的历史问题: ① demo 内容全面改用 ScrollArea 后, 页面上所有 tooltip 其实一直不弹(③④), 只是没人注意; ② 同一根因还让 `AttachWindow` 在滚动区里拿不到窗口 → 滚区里的组件不参与主题重绘、Tab 键也进不去。统一新增根包 `xui.HostWindowOf(hEle)`(沿 HWND 父链找真窗口), `AttachWindow` / Tabs 键盘钩子 / Tooltip 全部改用它。
  - **后续修正**(用户截图反馈): ① 侧向气泡的箭头过大 —— `tipArrow` 从 10 降到 7(shadcn `size-2.5` 旋转 45° 的露出高度), 并给夹紧区间加 `hi < lo → 居中` 兜底(单行气泡下界 > 上界时旧写法会退化成贴边大三角); ② Tabs 用 Tab 显示焦点环后再鼠标点击, 环不消失 —— 环画在列表上而点已选中项不触发列表重绘, 标签与列表的 `LButtonDown` 里补 `Redraw`。
  - 验收: 探针键盘断言全绿(automatic 跳过禁用 / 端点不循环 / Home·End / manual 需 Enter / value / 面板显隐), tooltip 探针断言四方向贴边、align=end、offset、快捷键块占宽、焦点触发与失焦隐藏、延迟 400ms 与 skipDelay 跳过、`go test ./components -run Tabs`(换行网格 + 键盘 seek); 亮/暗两套截图(真实鼠标 hover 触发路径、四个方向内联、kbd 内容、焦点环); demo 导航2 标签页卡与反馈1 提示气泡卡改成新特性; `xui add tabs|tooltip` 各自闭包 + `add --all` 编译通过; `go build/vet/test ./...` 全绿。
  - registry: `tabs.files` 补 `textopt.go`(中文 Vcenter 半步校正)。

- ✅ **分页 icon-only 形态残留文字竖条**(2026-10-29, 用户截图报障, DESIGN 153):
  - **现象**: `WithPaginationHideText` 那行, 上一页 chevron 右侧一条竖线(`< |`)、下一页左侧一个冒号(`: >`)。
  - **根因**: 隐藏文字只把量出的文字宽置 0, 绘制分支仍然调用 `drawText`, 退化成一两像素宽的文字矩形 → "上一页/下一页"被裁成一条竖条。
  - **修法**: `hideText` 时直接跳过 `drawText`(两条分支都改); 顺带把 icon-only 链接宽收回 32 方形(与上游 default 按钮 pl-1.5/pr-2.5 + size-4 一致), 图标继续保持居中。
  - 验收: 探针窗口 150% 截屏逐列扫描墨迹 —— icon-only 行只有 chevron 与页码两类列簇, chevron 与相邻条目之间没有任何 1~3px 残条; `go build/vet/test ./...` 全绿。

- ✅ **Pagination 三种形态 + 键盘可达, Toast Loading / Promise**(2026-10-29, 参 shadcn pagination / sonner 文档, DESIGN 152/153/154):
  - **Pagination**: 补 `WithPaginationSimple`(只有页码)、`WithPaginationNavOnly`(只有上一页/下一页, 配"每页行数"选择器)、`WithPaginationHideText`(只留 chevron, 对应文字上的 `hidden sm:block`); 条目序列抽成 `sequence()` 并加 `components/pagination_test.go`(三形态槽位恒定 / 键盘 seek 跳过省略号与禁用项 / 焦点下标收敛)。键盘: 整块一个 Tab 站点, 进入后 ←/→/↑/↓ 移动、Home/End 首末、Enter/空格翻页, 到端点不循环; 焦点环只画在当前条目、且只在键盘获焦时出现。
  - **踩坑(键盘)**: 元素开 `EnableSwitchFocus`(Tab 才进得来)后, 框架**先**把 ←/→ 当"切换焦点"执行, 元素 `AddEvent_KeyDown` 里焦点已经跑到下一个控件, 处理不了; 回车还会被当成"激活"发给新焦点控件(实测把另一个分页翻了一页)。改挂**窗口级** `AddEvent_KeyDown`(先判 `XWnd_GetFocusEle` 是自己, 处理过置 pbHandled), 探针确认焦点保持不动、Tab 仍能走到分页。
  - **Toast**: 补 `ToastLoading` 变体(转圈, 默认常驻)、`Toaster.Loading`、`Toaster.Promise(fn, ToastPromise{Loading,Success,Error})`(fn 在 goroutine 跑, 结果经 `xc.Auto` 回 UI 线程改同一条通知, panic 用 recover 转成错误态)、`WithToastCloseButton`(整组带关闭钮)、`OnAutoClose` / `OnDismiss`(区分倒计时到点与主动关闭, `OnClose` 仍两种都发)。
  - **踩坑(转圈)**: `xui.Spin` 是一次登记持续运行, 后续不再调用并不会停表 —— 切出加载态必须显式 `xui.Spin(handle, false)`, 否则卡片一直按帧重绘(DESIGN 154)。
  - demo: 导航2 分页卡补三行(简洁 / 仅导航 / 只留图标 + 键盘说明), 反馈2 通知卡补 Promise、失败 Promise、常驻加载三钮。
  - 验收: 探针(键盘: 右右+Enter 翻到第 12 页、End/Home 到端点不越界、Tab 从普通按钮可达; Toast: Promise 成功与 panic 两路都转成结果态、OnAutoClose 与 OnDismiss 各自触发、Clear 清空计数归零) + demo 两页渲染 + `go build/vet/test ./...` 全绿。

- ✅ **InputGroup addon 按钮字号/圆角对齐上游**(2026-10-29, 用户截图报障, DESIGN 147):
  - **现象**: 输入组里的"查询/发送"比旁边的输入文字小一圈、看起来"粗细不同"。用 `ButtonSizeXs` 建 addon 按钮, 字号被降到 12px(周围是 text-sm 14px), 圆角也用了 Button xs 的 10(上游是 calc(--radius-5px)=5)。
  - **修法**: `applyInputGroupButton`: 字号固定跟主题正文(`fontPx` + `FitWidth`), 圆角按 InputGroupButton 语义覆写(Button 新增未导出的 `radiusMode`: xs=radius-5, sm=radius-md)。IconButton 同步。
  - **发送按钮偏上**: 两处叠加 —— ①块级行的按钮布局高被压成 24, 视觉壳只剩 23, 按钮高 2 物理像素(`fixButtonBox`: 布局高 25 + 底边距 -1, 块级行补 1px 底部内边距给按下位移); ②说明文字用整型 `p.Text`、按钮文字走了 151 的中文上移半像素, 按钮仍高 1 物理像素(`InputGroupAddon.Text` 改 `TextF` + `textVDy`, 仅 addon 内有文字按钮时启用, 行内 addon 因旁边是原生 Edit 保持不偏移)。实测"我们会发送验证码/发送"墨迹 203–223 完全重合, 按下壳体整体 +2 物理且底边不被裁; 行内 "example.com" 前缀与占位符保持原对齐。
  - 验收: 探针截图 + 像素测量, 查询/发送墨迹高 20/21(修前 18), 与周围 14px 文字一致; hover 圆角 5px; 按下文字与壳体同步 +2 物理; `go build/vet/test ./...` 全绿, `xui add input-group` 闭包编译通过。

- ✅ **中文文本偏低 + 分页按下图标/文字不同步**(2026-10-29, 用户截图报障, DESIGN 151/88):
  - **中文偏低**: 先报导航菜单"开始使用", 后报卡片页"了解详情/开始使用"。150% 实测: 同一套 Vcenter 下拉丁墨迹中心在行盒中心上方约 1 物理像素, **中文**在下方约 1 物理像素, 14px→11pt 再低一点, 叠加后中文低 1.5 物理像素。修法: 新增 `components/textopt.go` 的 `textVDy(text)`(含中文返回 0.5 逻辑像素, 纯拉丁 0), Button/ButtonGroupText/Toggle/Select/ComboboxSearch/NavigationMenu/Pagination/Accordion 用 `TextF` 浮点矩形上移半步。实测卡片页两按钮 +0.5(Chrome 同尺寸 +0.5, 修前 +1.5), 导航 0.0; 拉丁按钮维持 0/-0.5/-1.0。
  - **分页按压**: 上一页/下一页按下时图标与文字位移不一致(和按钮当年同一个坑, DESIGN 88)。修法: 壳体量实际物理位移 `shellPressShift`, 内容按**未按下矩形**排版, 文字 `TextF` 加 `N/scale`、图标 `IconRotatedOffset(...,N)`。150% 实测按下后文字与 chevron 都 +2 物理像素。
  - 验收: demo 导航2/导航3/基础3 150% DPI 原生截图 + 逐像素测量; `go build/vet/test ./...` 全绿。

- ✅ **12px 文字被画成宋体 + xs/sm 按钮文字偏高**(2026-10-29, 用户截图报障, DESIGN 149/150):
  - **字体**: 徽章的 "打开文档"(12px → 9pt)显示成宋体。探针确认是 xcgui 对 **<10pt 的常规字重**整体替换成宋体(微软雅黑/Arial/Consolas 的 9pt 常规字形完全相同, 10pt 起正常, 9pt 粗体正常)。抬到 10pt 会让 text-xs 从 12px 变 13.33px、xs/sm 字号档合并, 故改为 `FontHandle` 对 <10pt 常规字重从字体文件创建: GDI+ 取英文族名("微软雅黑"→"Microsoft YaHei")+ Fonts 注册表(HKLM/HKCU)找文件 → `font.NewByFile`, 字号保持 12px; 解析失败回退 `font.NewEX`。新增 `fontfile.go` + `font_test.go`(解析/缓存/不存在字族)。
  - **居中**: xs/sm 文字整体偏高 1 物理像素。根因是早期给文字矩形减 1px 的 "字形偏下" 回补 —— 同尺寸 Chrome HTML 按钮实测墨迹上下留白相等, 该回补本身就是偏差。`Button`(纯文字 + 行内图标)、`ButtonGroupText`、`Toggle`、`Select`、`ComboboxSearch`、`NavigationMenu`、`Pagination`、`Accordion` 的文字矩形统一去掉 `Top-1/Bottom-1`。
  - 验收: demo 基础1/2/表单2/导航2/导航3 150% DPI 逐页截图; "Xs"/"Sm"/"Default" 墨迹中心与壳体中心差 0.0 / -0.5 / -1.0 物理像素(Chrome 同尺寸 0 / 0 / -0.5); 徽章/链接文字恢复雅黑; `go build/vet/test ./...` 全绿。

- ✅ **Combobox 弹层两处交互修复**(2026-10-28, 用户报障, DESIGN 148):
  - **过滤后弹层跳边**: 触发器在屏幕底部、弹层翻上方后, 输入过滤让列表变矮, resize 按 sideBottom 重算导致弹层跳到下方。修法: 打开/resize 后记录弹层实际在哪一侧(`lastTop`, 弹层底边 ≤ 触发区顶边), resize 沿用。探针数据验证: 过滤后弹层底边固定、顶边随高度上移(保持上方)。
  - **多选勾选刷新不及时**: 勾选画在弹层行上, 点击切换后只重绘了触发区。修法: 多选分支补 `refreshRows()` 且行改用 `Redraw(true)`(立即重绘, 弹层行独立于宿主待重绘区域)。
  - 验收: Combobox 弹层方向探针数据(打开 (650,618)-(1040,812) → 过滤后 (650,702)-(1040,812), 底边贴触发区保持上方); `go build/vet/test ./...` 全绿。

- ✅ **Badge 图标/加载/自定义配色 + Input Group + Combobox 自动补全**(2026-10-28, 参 shadcn badge / input-group / combobox 三篇文档):
  - **Badge**(`separator.go`): 补 `WithBadgeLeadingIcon` / `WithBadgeTrailingIcon`(行内图标, data-icon)、`WithBadgeLoading` / `SetLoading`(前置 spinner, 相位由 `xui.Spin` 驱动)、`WithBadgeColors` / `SetColors`(自定义配色)、`WithBadgeOnClick` / `OnClick`(链接形态, 点击回调)、`SetText`;`cx` 传 0 时按内容量宽(图标 + 文字 + 图标整体居中, link 下划线按文字块画), 文字变化后自动重量。
  - **Input Group**(`components/inputgroup.go`, 新): `NewInputGroup` + `Addon(InlineStart/InlineEnd/BlockStart/BlockEnd)`, addon 内容支持 `Text` / `Icon` / `Button`(默认 ghost+xs)/ `IconButton` / `Kbd` / `Spinner` / `Content()`;`Input()` / `Textarea(cy)` / `Search(placeholder)`;`SetInvalid` / `SetDisabled` / `Focus`。内层输入是**裸输入**(`input.go` 新增 `WithInputBare` + `setBareInsets`): 不画壳体/环, 边框、焦点环、校验环、禁用底色全由容器画, 焦点用 `AddEvent_SetFocus/KillFocus` 让容器重绘。block-* 存在时自动切成"标题行 + 输入行 + 页脚行"。踩坑见 DESIGN 147(addon 宽不能用 Auto、inline-start 用 `SetZOrder(0)` 调顺序、`InsertChild` 会卡死)。
  - **Combobox 自动补全**(`components/combobox_search.go`, 新): 触发按钮(outline + chevrons-up-down)+ 弹层(顶部搜索框 + 建议列表 + 空态), 输入即过滤(不区分大小写)、↑↓ 循环跳过禁用、Home/End、Enter 选中、ESC 关闭;单选选中即关闭,`WithComboboxMultiple` 多选点击切换且保持打开(触发区"首个值 +N");条目模型复用 `SelectItem` / `SelectGroup`(从 select.go 抽出 `select_model.go`);弹层高度随过滤结果 `resize + Relocate`(坑: 布局容器位置参数被覆盖、内边距要用元素 padding + 子项锁 Fixed 宽, 见 DESIGN 148)。
  - registry 新增 `input-group` / `combobox-search`(select 的 files 补 `select_model.go`);demo: 基础2 徽章卡加"图标/加载/自定义/可点击"两行、表单1 新增"输入组"卡(8 种形态)、表单2 新增"自动补全"卡(单选/多选/校验/禁用)。
  - 验收: 探针截图逐项(输入组 8 形态 / 徽章 6 变体 + 图标 + loader + 自定义 + 点击回调触发 / Combobox 弹层过滤 + 多选切换 + 空态)、demo 三页 150% DPI 截图、`xui add input-group|combobox-search|select|badge|input` 各自闭包 `go build ./ui` 通过 + `add --all` 通过、`go build/vet/test ./...` 全绿。

- ✅ **Checkbox / Radio 三态、校验态与 RadioGroup**(2026-10-28, 参 shadcn radio-group / checkbox 文档): Checkbox 补不确定态(`WithCheckboxIndeterminate` / `SetIndeterminate`, 减号 + 点击落到选中)、aria-invalid(红边框 + 常驻红环, 选中边框保持 primary)与空格切换;Radio 补同款校验态、`SetSelected` 与空格选中。新增 `components/radiogroup.go`:`NewRadioGroup` + `AddItem` / `Attach`(跨 Field 父级入组)+ `Value` / `SetValue` / `OnChange` / `SetDisabled` / `SetInvalid` / `SetSpacing`;↑↓←→ 循环移动并选中、Home/End 首末、空格选中。根因: 同父兄弟手动 `SetCheck(false)` 会让原生单选把刚选中的项一起取消, 键盘 `SetFocusEle` 需延迟到消息循环, 见 DESIGN 143。验收: 独立探针(点击互斥、方向键/Home/End、Space、Field 嵌套项、SetValue、禁用) + demo 新增表单5页两卡(单选组: 默认/Field 说明项/禁用组/可切换校验态; Checkbox 三态与校验);亮暗两套截图核对不确定态与红环;`go build/vet/test ./...`、`xui add radio-group` 与 `add --all` 闭包编译通过。
- ✅ **菜单栏触发区垂直居中**(2026-10-28, 用户截图报障, DESIGN 142): 触发区悬停/展开的底色块与文字整体偏上 1 逻辑像素, 条本身也比上游高 2。根因: Button 元素高 = 视觉高 + `pressShift`(1px, 留在底边), 菜单栏却按元素高居中, 条高又按旧预留量写成 38。修法: 条高改回上游 h-9 = 36, 触发区按壳体高居中, 弹层锚点改从视觉底边量 sideOffset。验收: 探针 + demo 导航3页 150% DPI 像素实测(条 36、壳体 28、上下各 4; 文字墨迹中心与条中心差 0.5 物理px; 弹层卡片顶边 = 条底边 + 4), `go build/vet/test ./...` 全绿, `xui add menubar` 与 `add --all` 闭包编译通过。

- ✅ **手风琴收起后卡片文字重影**(2026-10-26, 用户报障, DESIGN 136): 收起第一项后卡片说明文字在旧位置留一整行没擦掉, 且这一次收起没有 200ms 过渡(直接跳到底)。根因在 `Collapsible`: demo 建页时该页还是隐藏页, `expand()` 量到内容高度 0 走早退分支 → 这个键的 presence 值一直停在 0; 第一次收起的 target 也是 0 → `Presence` 幂等不起过渡、**done 永不回调**, 而终态(隐藏内容)与整窗重绘都写在 done 里 → 布局变了、屏幕一次都没重绘, 旧帧留在屏上。修两处: `startPresence` 接住返回值, 值已在目标上就自己落终态 + `redrawNow`; `expand()` 早退分支把值抬到 1(让后续收起回到正常过渡)。验收: 探针慢放对比(修前旧帧实测停留 20s 不消失、内容 `show=true`;修后逐帧缩、`show=false`、旧帧擦净)、demo 两条进入路径各连点 8 次 + 可折叠面板页 6 次, 像素级"同一行文字出现两遍"检测全 0、`go build/vet/test ./...` 全绿、`accordion collapsible card` 与 `add --all` 闭包编译通过。

- ✅ **副屏第二批: 下拉框弹层偏下 / 子菜单错位一行**(2026-10-26, 用户报障, 同一块右上副屏):
  - **ComboBox 弹层(DESIGN 135)**: 表单2 的下拉框点开, 弹层比触发区低 300+ 物理像素。根因是 `alignComboPopup` 的边界写死 `screenTop=0` + `SM_CYSCREEN`(只有主屏), 副屏 y 为负 → item-aligned 的期望位置恒被压到 y=0。改为两端都取 `xui.MonitorWorkArea(窗口真实句柄)`。实测副屏上「默认尺寸」弹层首项重新压在触发区上(选中项与触发区中心重合), 顶/底夹住时仍走原来的"滚动列表让选中项作首项"。
  - **子菜单 Y(DESIGN 134, 五组窗口位置 × 两块屏探针数值实锤)**: 触发区贴近窗口底部、父菜单翻到上方后, 子菜单整体低一行。上一版的"给子菜单补一份父级纵向位移"不成立 —— 原生算子菜单 Y 时会把它的底边夹进**父弹窗创建时矩形**的底边(我们 `SetRect` 之前的位置), 截断一旦发生位移与结果不再同比例(实测父级位移 +93 逻辑时子菜单只跟到 +139 而非 +200)。改为彻底自己算: 子菜单 Body 顶 = 父弹窗 Body 顶 + 该条目在同组内的行偏移(条目 28 / 分隔栏 4, 与 `SetItemHeight`/原生槽高一一对应), 分组弹层顶记在 `Menu.groupTop` 里支持任意层嵌套, 再夹进工作区; X 保留原生(它锚父弹窗实际矩形右缘, 会跟随)。实测五组配置子菜单 Body 顶统一 = 触发行顶 − 4 逻辑, 下拉菜单与右键菜单都齐平。
  - **顶级弹窗夹取边界(并入 DESIGN 132)**: 工作区改按**弹窗自己的句柄**取 —— 宿主窗口横跨两屏时 `MonitorFromWindow` 只认占多数的那块, 实测会把弹层夹到另一块屏的顶边。
  - 验收: 副屏 demo 截图(下拉框弹层贴触发区、子菜单首项与触发行齐平)、`probe_sub2` 五组矩形逐项吻合、`go build/vet/test ./...` 全绿、`menu combobox tooltip` 与 `add --all` 闭包编译通过。

- ✅ **副屏三问修复: 菜单弹层错位 / ToolTip 恒朝下 / 失焦停转**(2026-10-26, 用户报障, 右侧上方副屏 y 为负):
  - **菜单弹层位置(DESIGN 132, 探针数值实锤)**: 窗口在副屏时下拉菜单弹到触发区右上方几百像素外。根因是 `XMenu_Popup` 把"显示器**物理**矩形 × DPI"当钳制边界 —— 150% 下副屏左缘 2570 被当成 3855, 触发区物理 x=2618 的弹窗被强行推到 3855(钳制特征: 2618/3018 都吸到 3855, 4618 越线才正确); y 同理(右下副屏 (2618,1024) → (3840,1286))。位置输入无法绕过, 修法 = `Menu_PopupWnd` 回调里按锚点重算 Body 落位(下贴 +4 / 放不下翻上方 / 夹进 `xui.MonitorWorkArea` 工作区), 用 `SetRect`(逻辑像素)落地。探针验证: 大位移不崩、子菜单跟随父窗实际矩形(父右缘 +1)、挪过的菜单悬停/点击正常; 副屏三组 + 主屏三组落位/夹取/上翻逐项吻合(±1~2px 为原生取整噪声)。demo「更多操作」实测贴回触发钮下方; 「筛选」在合成滚动后命中区滞后点不动(旧版 HEAD 构建同样复现, 与本改动无关, 属 DESIGN 118 类现象), 其菜单与「更多操作」同走 `PopupAtElement`。
  - **ToolTip 方向(DESIGN 133)**: 标题栏按钮悬停时气泡翻到下方压住页面, 窗口上方明明还有空间。根因同属"拿虚拟屏原点 (0,0) 当边界"—— 副屏 y 为负, `y < 0` 恒成立; 改为按窗口所在显示器工作区判断翻转/夹紧(取不到时回退旧行为)。实测副屏上「切换主题」气泡显示在按钮上方。
  - **失焦停转 → 可见即转(DESIGN 106 修订)**: 用户确认窗口可见但失焦时加载/骨架屏应继续转(此前为省 DWM 做的前台暂停, 在副屏上看起来像卡死)。去掉 `animForeground` 前台判定, 只在最小化/隐藏/滚出视口/祖先隐藏时停表。实测焦点切到主屏浏览器后, 副屏 demo 的 Spinner 仍在转。
  - **打包连带**: `monitorWorkArea` 原在 `popup.go`(弹层底座), ToolTip/Menu 引用它会破坏逐文件安装闭包 → 上移为运行时 `xui.MonitorWorkArea`(`monitor.go`), registry 不变。
  - 验收: 副屏截图(菜单贴钮、气泡朝上、失焦转圈)、边缘数值探针(主/副屏各 3 组)、`go test ./...` 全绿、`xui add menu tooltip` 与 `add --all` 闭包编译通过。

- ✅ **下游问题清单复核与修复**(2026-10-26, sitless 项目报告, 13 条):
  - **布局内边距溢出(DESIGN 129/130, 真问题)**: 480 宽 Fill 卡片探针确认 —— ContentStack 四边外边距 16 时自身 448 宽, 内部 Fill 行却是 480(右溢 16); 改为左右 `SetPadding` + 上下外边距后行宽 448。同一写法一并修掉 `CardFooter.Content`、`Alert` 行容器、`Empty.Body`、`Command` 分组、`popup.LayoutContent`(Popover/HoverCard); `ScrollArea` 文档样例同步改为安全写法。Alert 改用正确内边距后暴露第二个问题: 横向行里 Weight 宽文本列的 Fill 标题/描述宽度变 0(嵌套 Weight 不下发宽度, DESIGN 101), reflow 现在按文本列实测宽把两者锁 Fixed(130)。demo 反馈2页 Alert 文字恢复、行尾 Undo/New 不再被卡片边界裁掉。
  - **复验回归(同日)**: 内边距修复还让卡片内容区里的嵌套 Weight 列(Fill 子项)宽变 0 —— 基础3 的 CardHeader 标题/说明、基础4 的 Item、导航2 的 Collapsible 正文整块消失。CardHeader 增加 `syncTitleWidth()`(按标题列实测宽锁标题/说明 Fixed); demo 的 `col` helper 用 `synced` map 在列宽变化时重新锁 Fill 子项。修正后 1200 与 960×660 下页面 2/3/9 正常, 16 页缩略图逐页核对。**踩坑**: 锁过一次后子项布局项类型已从 Fill 变 Fixed, 后续 resize 若只按 Fill 筛选就会跳过它们 —— 行尾按钮会停在旧宽被卡片裁掉; 必须记录本容器锁过的子项(见 DESIGN 130)。
  - **弹层 z 序(DESIGN 2, 真问题, A/B 截图)**: 宿主 `SetTop(true)` 时 `popup.go` 的 `HWND_TOP` 弹层被整个盖住(只有触发区可见); 改为 `HWND_TOPMOST` 后 Select 下拉正常显示, 与 tooltip 一致。`resize` 里带 `SWP_NOZORDER` 的一处保持不动。**全量复核**(DESIGN 131): Tooltip 原本就是 TOPMOST; 原生 `XMenu_Popup` 菜单与 ComboBox/NativeSelect 下拉是宿主拥有的 popup 窗口, 探针截图确认在 TOPMOST 宿主上仍可见, 不需要改; Dialog/Sheet/Drawer/AlertDialog/Toast 是宿主窗口内覆盖元素, 不涉及独立窗口 z 序。
  - **AppWindow NoMinMax**: 双击标题栏处理器补 `noMinMax` 守卫, 只留关闭钮的窗口不再被最大化到没有还原入口。
  - **HStack**: 补 `EnableAutoWrap(false)`, 行内超宽不再把子项甩到下一行/整块消失(DESIGN 41)。
  - **CLI**: `update` 无参数改为"files 全部存在才算已安装" —— 只装 select 时不再把 datepicker/popover/dialog/table/tree/combobox/toggle 等共享 `popup.go/scrollarea.go/scrollbar.go` 的组件整套拷进 ui/; `init -n .` 支持当前空目录, 且当前目录为空、目录名 == 项目名时直接铺在当前目录(不再生成 sitless/sitless)。两项都加了测试。
  - **主题模板**: `init` 生成的 `ui/theme.go` 增加 `UseDark(v bool)`(切换本文件里 light/dark 副本, 保留逐字段定制)。
  - **Toast**: 新增 `ToastTopCenter` / `ToastBottomCenter`(sonner 六种位置补齐), 居中按 Body 水平居中, 进场沿堆叠方向、退场向上/下; 探针双 Toaster 截图确认上下居中与堆叠顺序。补 `richColors`: `WithToastRichColors()`(整组)/ `ToastOptions.RichColors`(单条)开启后按 sonner 的 `--{success,info,warning,error}-{bg,border,text}` 给卡面/描边/文字上色(亮/暗两套), 色值取自 sonner styles.css, 不是 xcgui 限制; demo 通知卡加 richColors 按钮。
  - **未复现/非缺陷**: Label 的 `SetBorderSize(1,0,1,0)` 在 150% DPI 下与无 border 组的省略号阈值完全相同(38/40/42 截断、44 起完整), 不移除(保留 g/p 下伸修复, DESIGN 109 已补复核); HStack 行内未声明布局项的 Input(96)/Label(100)保持创建尺寸, 未复现"被收缩"现象; `AddCaptionButton` 默认 14 适用于满网格图标, 线条类图标用返回按钮的 `SetIconSize(18)` 即可, 不新增 API; 固定尺寸窗口 SetRect 白屏属下游自建窗口场景(上游 AppWindow 始终带 Drag_Border), 未改代码。
  - 验收: `go test ./...` 全绿; demo 页面 0/4/7/12 亮色 + 页面0暗色 150% DPI 截图; 探针元素矩形逐项核对(Card 480/448、Empty、Popover 内容 288/256、Alert 文本 506); 弹层 z 序 A/B 截图(旧 HWND_TOP 不可见 / 新 TOPMOST 可见)。逐组件安装编译见下方回归记录。
- ✅ **标题栏按钮图标墨迹对齐**(2026-10-25, 用户报"最大化图标看着比最小化/关闭大"):
  - **根因**: lucide 24 网格里各图形墨迹占比差很多 —— minus 14/24、x 12/24(对角线 0.707)、square 18/24、copy/eye 20/24; 同一名义尺寸下闭合方框类比线条类大一圈, 还原态的 copy 比 square 还大。旧值(minus/x=20、square/自定义=16)是随手定的, 换算墨迹 square(12) 仍大于 X(10)。
  - **修法**: 常量改为**两档按墨迹相等校准**(`window.go`): `appWndIconLine=18`(minus/x, 墨迹 10.5)与 `appWndIconBox=14`(square/copy 与 AddCaptionButton 的 eye/moon 等满网格图形, 墨迹 10.5); 描边 2(24 网格)随尺寸缩放 1.5/1.17px, 与 shadcn 模板(16/12)同款比例; 18/36 = 图标占按钮宽一半也与模板相同。标题左侧应用图标用独立 `appWndTitleIcon=16`(Logo 不参与校准)。
  - **校准过程**: 探针用生产同款绘制路径渲染 6 组候选(20/16·20/15·20/14·18/14·18/13·16/12), PIL 量墨迹 + 放大目测 —— JPEG/抗锯齿噪声(±1 逻辑px)分辨不出 0.75px 级差异, 目测定案 18/14(范围与描边同时匹配, minus 不再是"粗短杠")。
  - 验收: demo 标题栏亮/暗两主题 + 最大化(restore 的 copy 图标)放大截图, 五键(eye/moon/─/□/×)体量一致; `go vet/test ./...` 与逐组件安装编译通过。

- ✅ **修复: 通知在缩放窗口时跑到左侧 + 页签行与卡片间距收窄**(2026-10-25, 用户报障):
  - **现象**: 通知显示中拖拽缩放窗口(或最大化/还原), 通知跑到窗口左侧 —— 与此前"切页后 Toast 跑到左下角"同源(DESIGN 96), 但那次只堵了"切页别调 `XWnd_AdjustLayout`"一个触发点。demo 里复现出的完整链条: 最大化让页签从两行变一行 → Tabs 延迟重排 → `reflowAncestors` 逐级升到 `XWnd_AdjustLayout` → 窗口级布局趟把窗口直属的绝对定位 Toast 当布局项排到流式位置(左侧)。
  - **为什么不能事后补救**: 探针实测 `XE_ADJUSTLAYOUT_END`(布局完成事件)在 1.4.3 **注册即崩**(事件总线与 `XEle_RegEventC` 两条路径都崩, 访问违例); `AfterFunc(0)` 延迟重摆又与组件自己的延迟重排(Tabs 换行同为 AfterFunc(0))存在排队竞态。探针还确认: 窗口内部布局在 Size 事件**之前**就把 toast 排到左侧(x=8), Size 事件里的重摆本身有效。
  - **修法(DESIGN 128)**: `toast.go` 新增 `pin(bodyRect)` —— 每次落位用 `XWidget_LayoutItem_SetPosition` 把通知元素四边钉成相对 Body 的 inset。探针实测钉位语义: ① 布局趟把钉住的项摆到钉位(缩放/重排后按新父尺寸重算), 不再流式; ② 钉在 `XEle_SetRect` 之后仍然存活(进出场动画逐帧挪动不清钉); ③ 四边都钉的项在布局趟里被拉伸到四边之间 —— insets 必须与元素矩形一致, 窗口 Size 事件里的 `layout()` 必须按新 Body 重钉, 否则缩放瞬间元素变形; ④ 只改钉不触发布局趟(对"干净"布局显式 AdjustLayout 是空操作), 落位仍靠 SetRect。钉住后任何来源的窗口级布局趟反而会把通知摆回正确位置。
  - **页签行与卡片间距**(同日报障"空白区域缩小"): PIL 逐像素实测页签块底边到卡片顶边 30 逻辑px = 页签行下边距 6 + 页面体上边距 24; 改为页签行下边距 0 + 页面体上边距 16(`newPage`), 总间隙 30 → 16, 与页内行距 `gap` 一致(复测 16.2)。
  - 验收: 常驻通知(长文本)下最大化 / 还原 / 拖拽缩放 / Win+方向键分屏四种缩放, 通知始终右下角; `go vet ./...` / `go test ./...` 全绿; 逐组件安装编译(toast 闭包 + 全量)通过。

- ✅ **demo 页签再拆分**(2026-10-25, 基础/表单/导航/反馈单页仍然过长):
  - **基础1** = 按钮 / 按钮组 / 切换按钮 / 切换按钮组; **基础2** = 徽章·分隔线·标签 / 头像 / 快捷键 / 加载指示器 / 骨架屏; **基础3** = 弹出层 / 轮播 / 卡片 / 比例容器; **基础4** = 滚动容器 / 列表项 / 手风琴。
  - **表单1** = 输入框 / 验证码输入 / 滑动条; **表单2** = 选择控件 / 下拉框 / 独立 Select; **表单3** = Field / FieldSet; **表单4** = 日期与时间 / 月历 / 范围与预设。
  - **导航1** = 命令面板 / 下拉菜单 / 右键菜单; **导航2** = 标签页 / 分页 / 面包屑 / 可折叠面板。
  - **反馈1** = 对话框 / 提示气泡 / 警示对话框 / 对话框变体; **反馈2** = 提示条 / 破坏性·动作 / 通知 / 进度 / 空状态。
  - 页签 **14 个**; `XUI_HOME_PAGE` 映射改为 **0..13 = 基础1/基础2/基础3/基础4/表单1/表单2/表单3/表单4/导航1/导航2/反馈1/反馈2/数据/图标**; 页面序号、`pageTitles`、构建函数同步。
  - **Tabs 换行**: 页签行宽度改为跟随窗口(`xui.ItemFill`), `Tabs` 新增 `WithTabsWrap`: 宽度装不下单页最小 72 时按"行数最少、每行均衡"换行, 同步自身高度并逐级触发祖先重排; line 变体的下划线改为贴**当前行**底边(不再固定列表底边)。选换行而不是横向滚动, 是为了页面入口不被藏起来。960 宽下 14 页排成 7+7 两行, 1200 宽自动回到一行。
  - 交互密集卡仍保持在页首(基础3 弹出层、导航1 命令面板), 规避 DESIGN 118 的长页命中偏移; 基础1 用 5:4 两列让按钮与切换按钮并排, 按钮组放回左列与按钮卡同宽; 导航2 标签页与面包屑并排。
  - 验收: `go build/vet/test ./...` 全绿; 150% DPI 亮/暗主题逐页截图, 960×660 下页签换两行、点第二行页签可切换、窗口拉回 1200 后恢复一行且内容跟随上移; 基础3 的 Popover 弹层正常打开。

- ✅ **批次 3: Popover / Hover Card / Avatar / Command**(2026-10-25, 上游 tsx 同步):
  - **前置完成**: 本地 shadcn 参考实现补齐 `popover.tsx` / `hover-card.tsx` / `command.tsx` / `avatar.tsx`(取自 shadcn.com.cn registry), App.tsx 加"基础/表单/导航"对照卡, `pnpm build` 通过。
  - **Popover(★★)**: 公开 `NewPopover(trigger, WithPopoverContent(...))`; 弹层底座在 popup.go 上扩展出"布局内容 + 离屏量高"(第八节 115), 默认 w-72(288)/p-4; 点击触发(Button 走 BnClick、普通元素 LButtonUp)、失焦/ESC 关闭、ESC 回焦点; side/align 支持下方优先 + 自动翻转 + 工作区夹取; `PopoverHeader/Title/Description` 助手; 固定高/自适应高、`Refresh`。
  - **HoverCard(★★)**: 非激活弹层(`WS_EX_NOACTIVATE` + SW_SHOWNOACTIVATE, 不调 SetForegroundWindow、不依赖 KillFocus, 第八节 116); 悬停 700ms 打开/移出 300ms 关闭, 指针在卡片/触发区上时关闭检查续期; 内容可交互、不抢输入焦点; 支持 side/align/delay/width/padding。
  - **Avatar(★★)**: 圆形 sm 24/default 32/lg 40; 本地图片或 `image.Image` → CPU 居中裁剪 + 4× 抗锯齿圆形蒙版 → `XImage_LoadFromDataRGBA` + `XDraw_ImageEx`(第八节 117), 无图回落首字母; 右下角徽标(圆环内缩, 可带图标); AvatarGroup 用横向布局负间距 -8 叠放 + 组内 2px 背景色环 + `AddCount`。
  - **Command(★★★)**: 搜索行(自绘搜索图标 + 透明原生 Edit + 设备像素对齐下边框) + ScrollArea; 分组标题/条目/快捷键/禁用/空状态; 输入即过滤(不区分大小写 + keywords), ↑↓ 循环跳过禁用、Home/End/PageUp/PageDown、Enter 选中、ESC 清空; 鼠标悬停高亮、点击选中并回焦搜索框; 选中不自动关闭, 用 Dialog + Command 组合成命令面板弹窗。
  - **验收**: 探针逐项验证 —— Popover 自动高度/锚点居中/翻转; HoverCard 非激活显示、悬停进入卡片保持、移出 300ms + 轮询后续期关闭; Avatar 圆形裁图/徽标/叠放组/负间距; Command 键盘 ↓×2+Enter、输入过滤、空状态、ESC 清空、点击回焦; demo 基础2 页首加弹出层/头像卡、导航页首加命令面板卡(避开长页面滚到底后深层卡片的命中偏移, 见第八节 118)。逐组件安装 avatar / popover / hover-card / command 与 `add --all` 均编译通过; `go test ./...` 全绿。
  - **新结论**: 隐藏窗口里 LayoutEle 的 Auto 高恒为 0, 弹层要离屏显示一次再量(115); 非激活悬停弹层的关闭改用 MouseLeave + 指针位置轮询(116); 圆形头像用 RGBA 蒙版 + XDraw_ImageEx(117); 长页面滚到底后深层嵌套卡片的命中区可能比绘制位置低 20~30 逻辑像素(118, 根因未定位, 交互密集卡片放页首规避)。
  - **复验(阴影过宽, 二轮)**: 用户二次反馈"阴影还是在很外面"且"文字贴到按钮" —— ① 首轮把阴影带从 8/48 收到 5/50 只解决了一半; 探针枚举窗口发现弹层窗口 671×356 物理, 卡片只有 288 逻辑宽 —— `popoverPanel.resize` 把窗口尺寸乘了 DPI 再传给 `SetWindowPos`, 而该 API 的 **cx/cy 是逻辑像素**(x/y 才是物理像素), 尺寸被二次缩放, 多出来的区域就是"阴影"; 改为尺寸传逻辑值后窗口 447×237, 与卡片+5px 阴影带严格贴合(见 DESIGN 第八节 119)。② 内容区子项默认间距 0 导致末行文字贴按钮, Popover/HoverCard 内容宿主改为 gap 8; demo 的说明拆两行。Select / DatePicker / TimePicker 不调用 resize, 不受尺寸 bug 影响, 但共用收紧后的阴影带。

- ✅ **批次 4: Sheet / Drawer / Menubar**(2026-10-25, 上游 tsx 同步):
  - **前置完成**: 本地 shadcn 参考实现补齐 `sheet.tsx` / `drawer.tsx`(vaul)/ `menubar.tsx`(取自 shadcn.com.cn registry), `pnpm add vaul`, App.tsx 反馈页加「抽屉」对照卡、导航页加「菜单栏」对照卡, `pnpm build` 通过。
  - **Sheet(★★)**: 复用 Dialog 覆盖层与模态栈(焦点陷阱/ESC/点遮罩/最小化挂起), 面板贴 Body 四边: 左右占满高、宽 min(3/4, 384), 上下宽度铺满、高按内容自撑; 遮罩 bg-black/50(比 Dialog 的 10% 深), 面板 bg-background + 贴边侧 1px border; 头部 p-4、页脚按钮纵向铺满; 打开/关闭从贴边侧滑入/滑出(300/200ms, 可用 WithSheetDuration 覆盖), 面板与直接子元素按偏移整体平移(第八节 120/125)。
  - **Drawer(★★)**: Sheet 的底部形态 + 顶部抓手(100×8 胶囊, 热区 100×24)、max-h-[80vh]、上方两角圆角; 抓手按住捕获鼠标, 下拖过面板高 1/3 关闭、否则回弹; 方向可改 top/left/right(抓手只在底部)。**踩坑**: 起拖时 DropTransitions 会删掉主 presence 键, 导致关闭动画的 done 永不执行、透明遮罩一直吞点击(第八节 121, 已修)。
  - **Menubar(★★★)**: 原生 `XMenu_Popup` 阻塞, 期间主窗口收不到鼠标移动, 无法实现 radix 的"打开后悬停其它触发区即切换", 所以弹层改自绘(复用 popoverPanel 阴影窗 + 自绘条目 Element); 条目模型与 Menu 共用 `menu_model.go`(MenuOpt 构造器原样可用), 支持条目/勾选/单选/分组标签/分隔线/快捷键/禁用/破坏性/前置图标/inset/子菜单; ↑↓/Home/End/Enter/←→/ESC/Tab 键盘导航, ESC 关闭后焦点还给触发区; 子菜单是第二个激活弹层, 父层 `keepOnBlur` 防止焦点转移时失焦关闭, 移出父/子矩形才收起(第八节 122~125)。
  - **demo**: 新增 **导航3**(菜单栏)与 **反馈3**(右侧表单 Sheet / 左侧导航 Sheet / 底部 Sheet + 底部 Drawer), 页签总数 **16**; 交互密集卡片放在页首, 规避第八节 118。
  - **验收**: `go build/vet/test ./...` 全绿; 逐组件安装 sheet / drawer / menubar 与 `add --all` 均编译通过(dialog / menu / alertdialog 的文件清单变更也一并回归); 150% DPI 亮色实机验证 —— Sheet 四向打开/遮罩/ESC/X/遮罩点击/焦点落输入框, Drawer 抓手拖拽关闭与短拖回弹、关闭后页面仍可点击, Menubar 打开/悬停切换/子菜单点击/勾选/禁用/键盘 ↓↓Enter、ESC 后 ↓ 重新打开同一菜单。
  - **新结论**: 面板滑入靠平移直接子元素(120); 拖拽关闭不能清主 presence 键(121); 原生菜单无法承载悬停切换, 弹层自绘(122); 子菜单必须激活 + 父层 keepOnBlur(123); 普通 Element 的 Auto 宽在布局里是 0(124); XWnd_GetRect 是逻辑像素(125); 原生 Edit 自带的两个滚动条子元素默认矩形在左上角(126)。
  - **复验(用户截图三问)**: ① **菜单栏字号没跟上** —— 触发区走 Button sm 预设是 13px, 上游是 text-sm(14): Button 加内部 `fontPx` 覆盖字段(不新增公开 API), Menubar 设 14 后 `FitWidth()` 重量宽, 实测触发区与弹层条目墨迹等高(150% DPI 下都是 11 图像像素), 高度仍按 sm 的 28。② **右侧面板输入框左上角出现两个灰条** —— 150% DPI 下本机未复现, 但探针确认原生 Edit 一创建就带 H/V 两个滚动条子元素, 矩形 (0,0,100,12) / (0,0,12,100) 起点就在左上角, 一旦被"内容超出自动显示"点亮就是截图里那块带箭头的灰条; 单行输入框构造时 `EnableAutoShowScrollBar(false)` + 两个滚动条 `Show(false)`(多行分支不受影响, 表单页文本域回归正常), 见第八节 126。③ **底部面板直角** —— 与上游一致: sheet.tsx 四向都没有圆角, 只有 vaul 的 Drawer 有 rounded-t-lg / rounded-b-lg(我们的 Drawer 有圆角, Sheet 没有)。
  - **二轮复验(用户再报两点)**: ① **灰条"第二次打开才出现"** —— 探针实测: 单行 Edit 的两个滚动条子元素是**控件首次真正显示时才补建**的, 第一次整树 `Show(true)` 枚举不到它们所以正常, 关闭再开就被 `showEleTree` 一起点亮(矩形 (0,0,100,12)/(0,0,12,100) → 画在输入框左上角)。修两处: 单行输入框构造时关掉自动显示并隐藏滚动条 + `showEleTree` 跳过 `XC_SCROLLBAR` 子树(只做前者仍会翻车), 见第八节 126; 探针复验第二次打开 hShow/vShow 仍为 false, 实机第二次打开截图干净。② **关窗后进程不退** —— 菜单栏的弹层窗口是懒创建、只隐藏不销毁的, 主窗口关了它们还在 → 消息循环不退出(与 Tooltip 同一个坑, 第八节 77); 补 `bar.AddEvent_Destroy` + 宿主窗口 `WM_DESTROY` 两级销毁钩子(递归销毁子菜单弹层)。**A/B 实测**: 两个钩子都停用 → 关窗后枚举到 2 个残留 XCGUI 窗口、进程不退; 装回钩子 → 开过顶级菜单 + 子菜单后关窗, 进程正常退出。
  - **三轮复验(子菜单移不过去)**: 子菜单与父菜单之间有一条缝, 鼠标穿过就关掉 —— ① 定位把"重叠 4"写成了"间隙 4"(符号错); ② 光标归属按**卡片矩形**判定, 而弹层窗口的透明阴影带也属于该窗口, 光标一进阴影带父面板就收不到 MouseMove, 于是"两边都不在"被误判为离开。改为与父面板重叠 4(radix `alignOffset: -4` 的本意)+ 判定按**窗口矩形**(卡片矩形外扩阴影带宽), 见第八节 127。实机验证: 悬停「分享」→ 移入子菜单条目保持高亮 → 移回父面板其它行只收子菜单、父菜单留着。

- ✅ **批次 5: Navigation Menu**(2026-10-27, 上游 tsx 同步):
  - **前置完成**: 本地 shadcn 参考实现补齐 `navigation-menu.tsx`(取自 registry, radix-nova), App.tsx 导航页加对照卡(共享视口 + 两个菜单 + 一个普通链接), `pnpm build` 通过。
  - **组件(`components/navigationmenu.go`)**: `NewNavigationMenu(parent)` + `AddMenu(title, func(c *ui.NavigationMenuContent), WithNavigationMenuWidth(w))` + `AddLink(title, fn)`; 触发区/顶级普通链接是"原生 Button 行为 + 全自绘外观"(ghost 底、focus-visible 环、chevron 300ms 旋转 180°); **所有菜单共用一个非激活 popoverPanel 视口** —— 贴列表左缘下方 6px, 宽高随当前菜单内容变化, 切换时不收起重弹; 内容页用 `c.Link(标题, 说明, fn)` / `c.LinkIn(父容器, …)`(多列网格用 `xui.HStack` + `xui.ItemWeight`) 或 `c.Handle()` 放任意控件。
  - **交互**: 悬停 200ms 打开、离开 150ms 收起、关闭后 300ms 内切其它触发区立即打开(之后恢复 200ms); 点击触发区开合; ESC/Tab/点击关掉后指针还停在触发区上时不会被一次轻微移动重新打开(离开再进入恢复, radix 的 wasEscapeClose/wasClickClose 语义); 打开后悬停其它触发区立即切换; 切换时视口立即 resize + 新内容从切换方向滑入 208px 淡入(200ms); ESC / Tab / 宿主窗口失焦 / 移动 / 缩放关闭; 视口不抢焦点(悬停打开不会打断页面里的输入)。
  - **键盘**: ←→ 在顶级项之间移动焦点、↓/Enter/Space 打开、↓ 进入内容; 内容里 ↑↓←→/Home/End 移动链接高亮、Enter 激活、ESC 关闭; `Value/SetValue/OnValueChange`。
  - **新结论(DESIGN 137~139)**: ① 非激活弹层里普通元素拿不到 Stay/hover、也收不到 MouseMove —— 打开期间用 30ms 观察器 + `XWnd_GetStayEle` 做链接悬停与收起判定; ② KeyDown 里同步 `XWnd_SetFocusEle` 会让按键重派发给新焦点, ←→ 一次跳两项, 改动推迟到消息循环; ③ `panel.resize` 后的布局趟会复位手动滑入位移, 动画延后到布局落定再起、每帧重写偏移。
  - **验收**: 探针(临时 main 包)全绿 —— 200ms 延迟/150ms 收起、打开中悬停其它触发区立即切换、关闭后 300ms 内立即打开、各菜单视口宽高(400/520/300, C 菜单 136 高)、视口左缘对齐列表且间距 6、视口非激活(前台窗口不变)、指针进入内容不收起/离开后收起、内容滑入矩形与 alpha(213→150→8)、宿主缩放关闭; demo 导航3页亮/暗 150% DPI 实机 —— 悬停打开、链接行 hover 底色、键盘高亮环、两列网格、普通链接点击、ESC/Tab、点触发区关闭; `go build/vet/test ./...` 全绿; `xui add navigation-menu` / `add menubar` / `add --all` 闭包编译通过。

- ✅ **批次 6: Carousel**(2026-10-28, 上游 tsx 同步):
  - **前置完成**: 本地 shadcn 参考实现补齐 `carousel.tsx`(registry radix-nova, 依赖 embla-carousel-react, 已 `pnpm add`), App.tsx 基础页加对照卡(4:3 宽卡 + 循环 + 两侧圆形钮), `pnpm build` 通过。
  - **组件(`components/carousel.go`)**: `NewCarousel(x,y,cx,cy,parent, opts...)` + `AddSlide(func(s *ui.CarouselSlide))`; 每页宽 = 视口宽 − 16(-ml-4 + pl-4 的等价写法), 整页位移; 上/下张 = outline + icon-sm + rounded-full, 放在内容外侧 48 的槽位里(等价 shadcn 示例外层 px-12), 边界禁用、loop 始终可用; 循环用"模总长"折回, 首尾相接无克隆页; 300ms 位移过渡走 `xui.Presence`, 连点用 `pending` 目标页(第二次点击不会被旧 index 吃掉); 拖拽从窗口级事件起手 + `SetCaptureEle` 跟手, 松手按最近一页吸附(6px 阈值区分点击); ←/→ 在轮播内控件获焦时翻页(上游 onKeyDownCapture 语义); 纵向用上下箭头, 选项 `WithCarouselLoop/Vertical/Controls/Gap/Duration/InitialIndex/Autoplay/OnChange`; `SetIndex/Next/Prev/SetLoop/SetAutoplay/PrevButton/NextButton`。
  - **自动翻页**: 非 shadcn 核心(embla autoplay 插件), 按插件默认语义实现 —— 用户拖动/点箭头/按键后停止(stopOnInteraction), 循环模式一直转、非循环到末页停, 隐藏页(尺寸 0)不跑; 定时器用元素 `XEle_SetXCTimer`, 销毁时一并停。
  - **新结论(DESIGN 140/141)**: ① 元素鼠标事件不冒泡 —— 指针在子元素上时父元素收不到任何 Mouse 事件, 只有子元素与窗口各一份; 拖拽必须窗口级起手, 越阈值后 `SetCaptureEle(viewport)` 跟手, 窗口外松手没有 UP、用 MouseMove 的 `nFlags & 1` 收尾; 视口的 LButtonDown 不能无条件清拖拽预备状态(窗口与元素会各收到一次)。② Go `math.Mod` 符号跟被除数, 循环轮播折回必须先归正(否则第一张永远进不来); `carousel_test.go` 固定了 0/末页/拖过末页三种位置。
  - **验收**: 探针全绿 —— 初始几何(视口 840/滑片 824, 步进 840)、300ms 中间帧、末页按钮禁用、连点 0→2、SetIndex 跳转、循环 2→0 与 0→2(中间帧第一张从右侧/左侧进入)、自动翻页 400ms 后变化、用户交互后停止、纵向滑片 280×68 + 上下按钮; demo 基础3 实机 150% DPI 亮/暗 —— 点箭头、拖拽 240 松手吸附、键盘 ←/→、连点三次 2→3→4→1、切主题、像素测量(滑片 974×200 @150%, 按钮 28, 圆点 6/间隙 6, 槽位 48); `go build/vet/test ./...` 全绿; `xui add carousel` 与 `add --all` 闭包编译通过。

- ✅ **批次 2 收尾: Native Select / Select / Input-OTP / Accordion**(2026-10-24, 上游 tsx + App.tsx 对照卡同步):
  - **前置完成**: 本地 shadcn 参考实现补齐 `native-select.tsx` / `input-otp.tsx` / `accordion.tsx`(`npx shadcn add`), select.tsx 原有; App.tsx 基础页加手风琴对照卡、表单页加「独立 Select / NativeSelect」「验证码输入」对照卡, `pnpm build` 通过。
  - **NativeSelect(★)**: ComboBox 的 value 语义封装 —— 触发区/原生弹层与 NewComboBox 完全一致, 补 `<option value>` 字符串 API(`Value/SetValue/OnValueChange`, SetValue 匹配不上取消选中)。
  - **Select(★★★)**: radix Select(item-aligned)的自绘弹层独立版 —— 触发区与 ComboBox 同一套 paint 规则; 弹层 = popoverPanel + ScrollArea + 自绘条目按钮(悬停/焦点 = bg-accent、选中右侧 check、禁用置灰、分组标签/分隔线); item-aligned = 选中项正对触发区(中心对齐推导同 alignComboPopup), 内容超高时算好 `pendingScroll` 落位后 `ScrollPosYV`; 键盘 ↑↓(跳过禁用)/Home/End/Enter 走 `popoverPanel` 新增的 `OnKeyDown/OnEsc` 钩子(ESC 把焦点还给触发区), 打开即把焦点放到选中项。实现期修掉两个 bug: ① `syncValue`/`Selected` 查懒构建的 flat(没弹过层是空表)导致"SetValue 后触发区还显示占位符", 改查源数据 groups; ② build 的循环闭包没拷贝循环变量(Go 1.18 旧语义, HANDOFF 硬规则), 所有条目画成最后一条。
  - **InputOTP(★★★)**: 每格一个原生 Edit(32×32) + 自绘壳; 字符在 `AddEvent_Char` 拦截后自己落格(打进已填格 = 替换并前进、非法字符不入格, 原生没有 maxlength 放行会越填越长); ←→/Home/End 移动、Backspace 空格退格清前一格、Ctrl+V 读剪贴板分发(过滤非法字符, 焦点停最后写入格); 全满触发 OnComplete。文字居中走原生 `SetTextAlign(Center|Center_V)`(单行 Edit 程序 SetText 同样生效; 实现期一度误判"对齐不生效"改成按字宽设左右 border, 结果把数字右半截裁掉, 见 DESIGN 第八节 110); aria-invalid 的组外圈画在容器 PAINT_END(普通 paint 阶段画的环会被格子盖掉); `WithInputOTPValue` 在选项阶段格子还不存在, 先记 initial 格子建好后落位。剪贴板读 = wapi 的 Clipboard 系列 + GlobalLock(vet 坑: uintptr 别直转 unsafe.Pointer, 用同布局自定义 slice 头读 UTF-16)。
  - **Accordion(★★)**: 每项 = Toggle 式全自绘触发钮(check 类型, 键盘空格/回车自补, 高度固定 40) + 复用 Collapsible 的内容高度过渡; 触发区 hover:underline **手绘 1px 线**(字体侧 `FontStyle_Underline` 不渲染), 箭头随开合在 ChevronUp/Down 间互换(上游就是互换无旋转); 条目间 1px 分隔线(末项没有); single 单开互斥可全收 / multiple 独立, 互斥收起只通知一次; 根 `Value/SetValue/OnChange`。
  - **验收**: 探针(独立 main 包, AppWindow 样板)亮/暗双主题逐项截图 —— Select 弹层(分组/图标/禁用/勾/高亮/item-aligned)、OTP(逐格前进跨分隔符、居中、退格、预填/禁用/invalid 红环)、Accordion(单开互斥、箭头切换、分隔线)、NativeSelect(原生弹层+value 流); 键盘导航(↓×2 跳禁用项 + Enter 选中回写)与 ESC 关闭实测通过。**两个排查教训**: ① "弹层开着但看不见"这轮是测试环境问题 —— 用 PowerShell 把探针窗口设成 `HWND_TOPMOST` 后, 非 topmost 的弹层被压在探针后面(点击全被探针截走 → KillFocus 秒关), 换 `HWND_TOP` + SetForegroundWindow 即正常, 组件代码没有问题; ② 合成滚轮/滚动条拖动不可用是已知限制(DESIGN 66 末), 弹层类验收改走"程序化开合 + 点击/键盘注入"的探针路线。逐组件安装 native-select / select / input-otp / accordion 与 `add --all` 均编译通过; `go build/vet/test ./...` 全绿。registry 新增 4 项(accordion 依赖 button+collapsible+separator, 首跑漏了后两个已补), demo 表单1/基础2 页各加展示卡。
  - **复验(同日, 用户报障后)**: ① 手风琴展开抖动 —— 根因是"每条 Collapsible 各挂一条动画定时器 + 每帧 apply 各自立即整窗重绘"(一帧两张中间态), 以及"内容区 pb-2.5 用外边距导致动画目标 34 / 终态 Auto 24, 收尾跳 10px"; 改为过渡归属宿主窗口 + 占位元素表达内边距(DESIGN 111)。② 触发区 hover 下划线看不到 —— `FontSpec.Underline`(FontStyle_Underline)在 D2D 文本路径下不渲染, 改手绘 1px 线; 运行时 `FontSpec` 的 `Underline` 字段已删。③ 验证码文字显示不全 —— DESIGN 110 结论错误, 对齐本来生效, border 技巧才是裁字根源, 已回退。④ 顺带修: 手风琴 demo/文档示例的内容标签漏了 `xui.ItemFill`(标签 0 宽, 展开后一片空白)、触发区高度按预设 33 而非 40。
  - **二轮复验(用户截图报障)**: ① 手风琴焦点环整条触发区被填成灰色圆角块 —— 环带只画了"整块铺环色", 漏了"内芯铺回宿主底色", 补上(照 Button 的 focus-visible 画法, DESIGN 112); ② 内容区顶部那个"看起来像多出来的分隔线"的细矩形 —— 是 pb-2.5 占位元素的原生 1px 边框(`EnableBkTransparent` 只清背景), 补 `EnableDrawBorder(false)`(DESIGN 111 末); ③ 验证码: 第二组首格没有左边框/圆角、格子顶底横线在竖线处断 1px、聚焦时最左格环带方角 —— 圆角与外侧边改按"组"算、擦边只擦中段、环带用同一套 corners(DESIGN 113); ④ 禁用态验证码点进去还有光标 —— `XEle_Enable` 不禁鼠标聚焦, 补 `EnableFocus(false)` + caret 染底色兜底 + `Focus()` 在禁用时直接返回(DESIGN 114), 分隔符的减号也跟着 50% 透明; ⑤ Select 组标签贴左边框 —— 标签文字补 6px 左内距, 与条目内容对齐。
  - **三轮复验(手风琴内容间距)**: 描述离触发区太远、离分隔线太近 —— pb-2.5 的占位在 `ContentStack` 里就挂了, 排在第一个子项**之前**; 改成开合时挂到末尾(幂等, 用户再加内容会把占位挪回末尾), 占位高度扣掉内容区行间距。实测内容区 = 标签 24 + 间距 6 + 占位 4 = 34, 文字上下各 12 逻辑像素, 与 shadcn 的 `pt-0 + pb-2.5` 观感一致(DESIGN 111 末)。
  - **四轮复验(焦点环压字 + 分隔线一粗一细)**: ① 焦点环盖到文字/箭头上 —— 上游 `ring-3` 画在框外, 我们的环画在元素内必然吃 3px 内容区; 触发区文字加 `accordionPadX = 4` 让位、环带不再描内缘; 箭头绘制块贴右缘(chevron 墨迹自带内缩, 视觉间隙与文字一致, 逐像素探针确认左右都 ≈2 设备像素)(DESIGN 112 末)。② 两条分隔线一粗一细(实测 2 物理行 vs 1 行)—— 根因是 `widget.NewElement` 的原生 1px 边框在 1px 高的元素上就是那条线, 框架对它按 y 相位取整; 关掉边框后由自绘画"对齐整设备像素"的 1 物理行(`FillRectColorF` + 中心设备行), 全 DPI 恒定。顺带修: `Painter.Scale` 在 `BeginPaint` 里一直是 0, 现在填 `DPI/96`(DESIGN 10)。

- ✅ **Toggle / Toggle Group**(2026-10-24): 补齐 shadcn 批次 2 前两项 —— `ui.NewToggle`(default/outline 变体、h-9/h-8/h-10 三档、行内图标、aria-invalid、禁用、焦点环; 鼠标/空格/回车切换 + `OnChange`)、`ui.NewToggleGroup`(单选默认互斥且可全部取消 / `WithToggleGroupMultiple` 多选, `AddItem(value,text,...)` + `Value/SetValue/OnChange/SetSpacing`, spacing=0 首尾外角、组级 variant/size 覆盖条目); demo 基础1页第四行; 亮/暗 150% DPI 验收, 点击/空格/Tab 焦点环/单选互斥与全部取消/多选/组回调/首尾圆角/间距逐项确认; 新结论: 原生 Check 按钮不响应空格/回车(元素 KeyDown 能收到), 组件自补键盘激活并与鼠标共用回调, 见第八节 108; 逐组件安装 toggle / toggle-group 与 `add --all` 均编译通过
- ✅ **Label 下伸裁剪修复**(2026-10-24): 卡片说明 "ToggleGroup:" 的 g 尾巴被切平; 探针对比 20/21/22/23/24/26 行高, 根因是原生 Button 默认四边 border=1, 20 高标签的文字区上下各少 1px, 14px 字体的行盒装不下; Label 构造时 `SetBorderSize(1,0,1,0)`, 只清上下内缩、不增加布局高度; 探针与实际 demo 说明行均确认 20 高墨迹与 24 高一致(见第八节 109)
- ✅ **Item / Breadcrumb / Kbd / Skeleton / Spinner**(2026-10-24): 补齐 shadcn 批次 1 剩余五项 —— `ui.NewItem`(Media/Content/Actions/Header/Footer + 3 变体 × 2 尺寸 + ItemGroup/Separator/Title/Description/Media)、`ui.NewBreadcrumb`(Item/Link/Page/Separator/Ellipsis, 链接 hover 过渡 + OnClick)、`ui.NewKbd` / `NewKbdGroup`、`ui.NewSkeleton`(2s 脉冲, 运行时新增 `xui.Pulse`)、`ui.NewSpinner`(Loader2 1s/圈, 运行时 `xui.Spin`); demo 基础1页第三行 + 基础2页列表项 + 导航页面包屑, 亮/暗 150% DPI 截图验收, Spinner 逐帧确认旋转、Skeleton 逐帧确认脉冲、Breadcrumb hover 过渡与 OnClick 回调确认; 三处新结论: `XEle_SetPadding` 可替代外边距 pad、Item 内容区要按实测宽度锁 Fixed、Label 精确按 TextWidth 设宽会被原生 Button 内边距截断(见第八节 103~105); 另修暗色 ItemMuted 上徽章露出深色方底(Badge 不再给不透明变体铺 Card 方底), 以及首页多动画掉帧/GPU 高(Spin/Pulse 共享宿主窗口定时器、按动画元素矩形分组局部重绘(XWnd_RedrawRect)、60fps(前台暂停已于 2026-10-26 取消, 见最新条); 最小化/隐藏/滚出视口自动停表, app GPU ≈0.5%、DWM 后台 ≈0.03%、前台约 10~14%(30fps 实测仍 ~10%, 已回退 60fps 保证流畅), 见第八节 106); 逐组件安装 spinner / skeleton / kbd / breadcrumb / item 与 `add --all` 均编译通过
- ✅ **Empty / Field**(2026-10-24): 新增空状态容器 `ui.NewEmpty`(Header/Content/Body 槽位 + 图标底板/无底板媒体 + 标题/描述)与表单字段布局 `ui.NewField`(Label/Title/Description/Content/SetInvalid + FieldSet/Group/Legend/Separator/Error);demo 反馈页 + 表单1页亮暗验收,校验错误区显示/隐藏时卡片高度正确伸缩;横向 Content 的嵌套布局拿不到 Weight/Percent 宽,默认改 Fixed 240(见第八节 101);隐藏错误区后旧位置文字会留重影,重排结束补整窗重绘(见第八节 102);逐组件安装 empty / field 与 `add --all` 均编译通过
- ✅ **Menu 右键触发 / 前置图标 / inset 扩展**(2026-10-23): 新增 `NewContextMenu(元素, build)`(窗口级右键命中触发区, 子元素上右键也生效; `SetEnabled` / `OnOpenChange`)、`MenuIcon`(条目/Sub 前置图标)、`Label` / `Sub` 支持 `MenuInset`;Check/Radio 未选中也保留右侧 24(`pr-8`); 弹层宽度改为**逐条按自绘字体量宽**(原生字体与自绘不一致, 内容自适应的长中文会被裁, 见第八节 99);demo 导航页新增虚线右键触发区 + shadcn ContextMenuDemo 同构菜单。**菜单进场动画整个去掉**(用户录屏: 整窗 alpha 会透出背景文字, 改成"面板不透明 + 只淡内容"又会先闪一帧空白面板, 两条路都闪; 位移/缩放会崩)—— 现在与原生菜单一样弹出即全内容, 见第八节 99; 顺带修正触发区文字居中对齐(`XDraw_SetFont` 会重置对齐, 顺序必须是先字体后对齐, 见第八节 100), 并去掉 demo 里 `人员` 分组标签的 `MenuInset`(本菜单勾选在右侧, 条目文字从 6 起, 加了 inset 反而错位); 右键触发区补 hover / 展开反馈(`bg-accent` + 虚线变 `Ring`, `OnOpenChange` 驱动, 透明元素先铺 `t.Card` 擦底), 让右键不再像凭空出现, 与左侧按钮菜单的 hover→展开节奏一致。其余验收:亮/暗两主题右键触发、子菜单、勾选/单选状态持久、破坏性样式;独立探针验证自适应长文本不裁 + 短菜单 128 下限;`go test ./components -run Menu` 通过
- ✅ **P0 运行时**:Color/Theme 令牌、主题管理器(SetTheme 零成本换肤 + OnThemeChange)、Painter、字体缓存(单位坑见 31)、focus-visible 焦点来源跟踪(16)
- ✅ **P1 组件**:Button(6 变体×8 尺寸档)、Checkbox、Radio、Input、Label、Separator+Badge、Card
- ✅ **P2 组件**:Switch(2 尺寸)、Progress、Slider、Tabs(default/line)、Tooltip、ComboBox、图标系统
- ✅ **Slider 渲染缺陷彻底修复**:悬浮/拖动冒方块、两端 ring 被裁、灰环残留(根因与结论见 25/26/27/28)
- ✅ **CLI**:`init / add / list`(registry.json 驱动,组件源码拷入用户项目);`update` 与 `--all` 后续补齐(见上面 2026-10-30 那条与 2026-11-03 的参数审计批次)
- ✅ **demo + 用户项目 E2E**:拷贝出的组件在独立用户模块编译/运行/渲染全部正常
- ✅ **demo 布局化 + 布局 API 收口**(2026-10-04~08):改用 `widget.NewLayoutEle` 流式布局;布局项统一到 `xui.Item*`(只声明要改变的那条轴, 哨兵 `xui.ItemKeep=-1`), 容器骨架统一到 `xui.HStack` / `xui.VStackWeight` / `ui.Card.ContentStack`;语义与"纵向溢出换列"坑见 29/41
- ✅ **参考实现补齐**(本地 shadcn 对照页):switch/progress/slider/tabs/tooltip/select/table/dropdown-menu 源码落盘 + `App.tsx` 对照卡(含新第 6 页「图标」);`pnpm build` 通过
  - 2026-10-14 再补:`scroll-area.tsx`(`npx shadcn add scroll-area`, 交互语义权威)+ 基础页"滚动容器"对照卡(与 demo 同构)。
- ✅ **ComboBox 弹层对齐 shadcn**:ring 四边完整(画在 `XE_PAINT_END` 内缩 1px)、item-aligned 定位 + 屏幕边界截断滚动(30)
- ✅ **Dialog**(2026-10-04):路线 = 窗口内覆盖元素(全窗遮罩 + 居中面板 + 页脚 + 幽灵图标关闭钮), ESC / 点遮罩 / 关闭钮关闭 + Tab 焦点陷阱;backdrop-blur-xs(33/34/47)
- ✅ **Menu**(2026-10-05):原生菜单承载行为 + 窗口级 `XWM_MENU_DRAW_*` 自绘皮肤(36)
- ✅ **Table**(2026-10-05):原生 List 载体 + 外观全自绘(表头/行底/边框/滚动条)(40/41)
- ✅ **Tree**(2026-10-06):原生 Tree 载体 + `XE_TREE_DRAWITEM` 自绘;"隐藏容器首显空白"回归已改为组件内自愈(42/51)
- ✅ **hover 过渡动画**(2026-10-06):150ms cubic-bezier(0.4,0,0.2,1), 运行时 `anim.go` 驱动, 组件侧只用 `xui.Hover / HoverItem + Fade`(45)
- ✅ **重绘节流调优**:应用初始化 `a.SetPaintFrequency(10)`, 实测 30.9 → 59.0 fps;`XC_SetTextRenderingHint` 在 D2D 下是空操作(46)
- ✅ **弹层/对话框进出场动画**(2026-10-06):`xui.Presence(...)` + `SetElementsAlpha / FadeWindowAlpha / SlideWindowAlpha`;窗口 alpha 永远不精确 = 0(47)。⚠️ **异型透明窗上不要用整窗 alpha 做动画**(只认第一次调用, 见 57), 淡入淡出改成元素 alpha
- ✅ **backdrop-blur-xs**(2026-10-07):抓窗快照 + Go 盒式模糊 + BkM 图片填充;改物理像素管线后全屏弹窗 160ms → 61ms(47)
- ✅ **Pagination + demo 图标页改造**(2026-10-08):恒定 7 槽位折叠, 搜索 / 翻页 / 悬浮 Tooltip / 点击复制图标名(53)
- ✅ **图标系统**:抗锯齿改**直通 D2D 几何填充**(`d2dicon.go`);**lucide 资源预处理**(2130 个图标, `icons/` 子包)—— 原理 / 坑 / 性能见 43/44,速览见下方「图标系统」
- ✅ **与 shadcn 逐条核对变体/尺寸并补齐**(2026-10-09):核对本地 18 个 tsx 的 cva variants/props 后补齐 —— Button 补 Link 变体 + 8 档尺寸(xs/sm/default/lg + 4 个方形图标档)、Badge 补 ghost/link、Card 补 sm 尺寸与说明/页脚、ComboBox 补 sm 触发区、Slider 补 min/max/step、Separator/Tabs 补纵向取向;像素实测按钮高度 24/28/32/36 与 shadcn h-6/7/8/9 完全吻合。映射与**仍然存在的差异**(aria-invalid / CardAction / Menu inset / chart·sidebar 令牌)记在 DESIGN 第四节末「变体/尺寸与上游的映射、已知差异」;1px 细条的绘制结论见 10
- ✅ **demo 全面布局化 + 分类重规划 + `Card` 改布局容器**(2026-10-09):窗口 800×590 → **1200×860**(最小 960×660), 页面/卡片去掉全部"算出来的绝对坐标", 改为流式布局(窗口最大化即整页自适应, 像素实测: 卡片左边距 36 = 阴影 12 + 页边距 24 ✓, 最大化时 24 ✓, 数据页表格跟随长到 ~1000 逻辑高)。页签重规划为 **基础 / 表单 / 导航 / 反馈 / 数据 / 图标**(原"控件/结构/新增变体"散布的内容各归其位, 不再挤在一页)。`Card` 底层换 `LayoutEle`、内容区随卡片尺寸联动(见 DESIGN 第八节 56);布局尺寸语义(尤其"`Fill` ≠ 剩余空间"、"`Weight` 需父级确定尺寸")见第八节 55
- ✅ **页面宿主的"叠放换页"不需要绝对定位**(2026-10-09):布局会跳过 `Show(false)` 的子项(排成 0x0), 所以 6 个页是宿主里的 6 个 Fill/Weight 兄弟, 切页只 `Show` + `AdjustLayout`(实测, 见 55)
- ✅ **Tooltip 气泡"显示着却看不见"根因修复**(2026-10-09):症状是悬停后提示不出现(用户侧描述"点几次切换主题后 ToolTip 就不显示了"), 实际窗口**被显示出来了**(可见、矩形正确、位置还随动画滑动), 但 layered alpha 被永久钉在 3/255 —— 异型透明窗的整窗透明度**只认第一次调用**(探针复现, 见 57)。修法: 进出场改淡**元素** alpha, 整窗 alpha 只在显示后设一次 1; 验收=亮/暗双主题各 3 轮、连续 6 次切主题后每轮气泡像素增量完全一致
- ✅ **Tooltip 跟随主题切换**(2026-10-09):气泡挂在屏幕上时点"切换主题", 它过去会保持旧配色 —— 自建的独立置顶小窗不在 `RegisterWindow` 重绘清单里, 得自己 `OnThemeChangeFor` 订阅并重算+重绘(见 58); 顺带把窗口扩展样式改成 `window.NewEx` 一次传入。验收=光标停在主题按钮上直接点它, 气泡当场从深色块变浅色块

- ✅ **表格"首屏自适应列宽塌成最小值"修复**(2026-10-10):数据页刚进来时最后一列只有 20px(表头裁成"日"、单元格全显示 `...`), 拉一下窗口才正常 —— 根因是"列宽按元素宽度算, 而 `Show()` 之前元素宽度是 0"; 现在组件自己订阅 `List.AddEvent_Size` 自愈(`lastW` 防震荡), 调用方不必再记得调 `FitColumns`(见 60)
- ✅ **Menu 弹层阴影 + p-1 边距 + 进场淡入**(2026-10-10):弹窗转 `Window_Transparent_Shadow`(官方 DrawMenu 同款, 圆角+投影+整窗 alpha 一次解决); `SetBorderSize(4)` 落实 shadcn p-1(高亮距弹层左右边缘 4 逻辑像素对称, 修掉"与参考差 1px"); 分隔栏改全宽(-mx-1); 进场 fade-in 100ms(Presence 挂宿主窗驱动)。三处深坑: 过渡闭包捕获 `Menu_PopupWnd_` **指针**会读到 0/垃圾(0=淡入冻结, 垃圾=崩进程), 必须拷贝句柄值 + `XC_IsHXCGUI` 守卫; 对菜单弹窗 `SetWindowPos` 位移直接崩进程 → slide-in 不可实现, 只做淡入; `XMenu_SetItemWidth` 实测有效(早期"无效"结论已修正, 见 64)
- ✅ **暗色禁用/未选态配色按 shadcn 逐像素对齐**(2026-10-10):复选框未选态(暗色 `bg-input/30`)、复选框/单选框/开关的禁用态、禁用输入框过去都错用 `WithAlpha` 覆盖半透明令牌(暗色下画出发亮灰块 / 亮白框线 / 全亮白滑块)。现在统一为"**先铺宿主底色(Card) + 每个图层各乘 50%**":形状全部跟随, 原生文字保持原色, 输入框禁用文字预混变淡(见 61); 顺带修掉透明元素重绘**不擦底**留下的旧像素(焦点环 / 上一个状态)。验收=让"切换后的渲染"与"直接建成目标状态"逐像素比, 亮/暗各一轮都是 **0 像素差**(色值与 shadcn 的整组 50% 合成理论值逐条吻合)
- ✅ **本地 shadcn 参照页(界面展示)与新 demo 同构**(2026-10-10):`shadcn/src/App.tsx` 重整为与 demo 一致的六页(**基础 / 表单 / 导航 / 反馈 / 数据 / 图标**), 内容逐条对应(6 变体 × 4 档尺寸 + 4 方形图标档、徽章 6 变体、CardFooter、多行与禁用输入、滑动条两档、开关 default/sm、Tabs default/line/纵向、恒 7 槽分页、表格 12 行 + 树); 新增 `?tab=form` 这类初始页签参数(对应 demo 的 `XUI_HOME_PAGE`), 便于分页截图对照; `pnpm build` 通过

- ✅ **SVG 解析层上移到上游 `xcgui/svgp`**(2026-10-11): path 语法解析、SVG 文档遍历(`<g>` 继承/viewBox)、
  子路径分组与绕向统一、d2d 几何组装全在那边(纯 Go, 14 个单测, 不经过 DLL —— 而 xcgui 自带的 svg 是
  DLL 内 C++ 且不支持svg的一些特性, 纯 Go 是唯一可继续改进的路径); xui 只留图标语义(24 网格归一化、
  `!` 填充前缀、SVG 原文缓存、GDI 折线回落), 删掉本地解析器约 500 行。验收: 改动前后各编一份 demo,
  图标页 light 148/2322000(0.0064%) / dark 185 / 基础页 **4** 像素, 全是 `Z` 闭合语义的 AA 级微差;
  墨迹量 143083 → 143082。

- ✅ **图标支持整段 SVG 字符串**(2026-10-11): 与 path 数据**共用 `Painter.Icon` 入口**(自动识别: 首字符
  是不是 `<`), 另有 `ParseIconSVG(svg)` 供"先校验/自己缓存" ——
  提取 `<path>`(多个, 支持 `<g>` 继承 fill/stroke/stroke-width)、按 viewBox 归一到 24 网格(任意网格)、
  按 fill/stroke 判定填充子路径、建议线宽取 stroke-width; 解析结果按 SVG 原文缓存, 几何照旧走图标几何缓存。
  于是 heroicons / feather / iconfont 的 SVG 可以直接贴, "只吃 24 网格 path"这条限制解除。
  验收见 DESIGN 第八节 44 末尾; 顺带修了 `parseIconPathEx` 对尾部空白的误判。

- ✅ **CLI 远程 registry(v2)+ `update` / `add --all`**(2026-10-11):数据源四态 —— 默认源
  `raw.githubusercontent.com/twgh/xui/main`(**自动选路:直连 → Gitee 镜像 `gitee.com/twgh/xui/raw/main`
  → GitCode 镜像 `api.gitcode.com/api/v5/repos/twgh/xui/contents`(v5 API, JSON+base64;
  raw 直链对 `.go` 匿名访问只回 403; 匿名 **50 次/分钟**, 实测 0.4~0.8s/请求) → 加速代理 ghfast / gh-proxy**,
  探测 = 拉一次 registry.json, 6s 超时, 第一个通的跑完本次命令, 选路
  过程逐行打 stderr; **拷到一半单文件失败(限速/挂起)按候选顺序换下一个源并把新源粘住**
  (`source.rest`, 免得留下半套 `ui/`); 组件跟 main 永远最新)、`XUI_REGISTRY` 指向本地目录或任意 `http(s)://` 基址
  (离线 / 锁组件版本; **写什么用什么, 不套镜像/代理**)、全不通时降级 `moduleRoot()` 内嵌源码树
  (显式设了 `XUI_REGISTRY` 则报错不降级);`update` 无 manifest
  语义 = 缺则建 / 一致跳过 / 用户改过警告跳过(`-o/--overwrite` 覆盖),省略组件名 = 更新 `ui/` 里已装的全部;
  新增 `-o/--overwrite` / `--all` 两个旗标。验收全绿
  (本地路径 / 本地 HTTP / 404 / 不可达 / 降级 / update 四态 / 逐组件单独安装后编译 / init 后编译),
  行为已固化为 `cmd/xui/main_test.go`(候选顺序 / 数据源解析 / httptest 端到端 / 显式源失败退出 / GitCode API 解码 / 单文件换源)。
  **顺带修掉 registry.json 的依赖缺陷**:`dialog` 漏 `backdrop.go`、`combobox`/`menu` 漏 `tooltip` 依赖
  —— 过去 `xui add dialog` 拷出来的组件根本编译不过。

- ✅ **页面滚动容器 `ui.ScrollArea`**(2026-10-14):载体是原生 **`LayoutFrame`(布局框架 = 布局盒子 + 滚动视图)**, 内容总大小**按子项自动撑开**、溢出自动出纵向滚动条(不需要手动 `SetTotalSize`)。探针实测定死一批语义(子项 `Fill` = 视口高且内层溢出**不算**滚动范围、`Weight` 恒为 0、`EnableOverflowHide` 是"布局时把子项高度裁掉"**不是**裁剪显示、首帧内容宽少一个滚动条宽要补排一次、`ScrollPosYV` 才是像素)与滚动条皮肤(轨道透明 + `bg-Border` 圆头滑块 + `OnThemeChangeFor` 换肤跟随)—— 全部记进 **DESIGN 第八节 66** + API 清单。demo 六个页全部换成滚动容器(不再被 `EnableOverflowHide` 裁掉): **自撑型**(基础/表单/导航/反馈/图标, 内容区 Auto 高, 窗口小于内容时滚)与**铺满型**(数据页 `SetContentFill`, 表格/树仍跟随窗口长高、整页不滚);demo 的 `row` 骨架同步改成行高 Auto(`rowStretch` 给数据页)。验收: 980×700 下表单页出滚动条 + 真实滚轮滚动(先点一下页内空白让窗口拿到焦点)+ 滚动条滑块随主题亮(#e5e5e5)→暗(#232323)现场切换;大窗(1500×880)无滚动条且卡片右缘 = 视口右缘 − 24 页边距(无"12px 空白"回归);六页 + 对话框浮层在两种尺寸/两种主题下逐页抓图核对;基础页加了一张"滚动容器"卡片(组件形态, 嵌套滚动)。⚠️ 滚动条**滑块拖动**在合成输入下未复现(裸 LayoutFrame 同样拖不动、表格 List 的能拖 —— 非组件引入的差异, 见 DESIGN 66 末尾)。

- ✅ **D2D COM 直通底座上游化到 xcgui**(2026-10-11):xcgui "交给 Go 侧裸 `ID2D1Factory` /
  `ID2D1RenderTarget` 指针却不给封装"留下的空白, 现在收进 xcgui 新子包 **`github.com/twgh/xcgui/wapi/d2d`**,
  COM 基础件(`ComProc`/`IUnknown`/`IUnknownVtbl`/`InterfacePtr`)抽到 **`wapi/com`** 子包共用, d2d 以
  类型别名引用(edge 自带一份同源实现, 迁移面大暂未动)。该包还提供 **amd64 的汇编转发器**(`CallWithFloat32`/
  `CallWithFloat64`/`CallWithFloat32RetFloat`)—— 让"形参含浮点"的 COM 方法也能调(SyscallN 设不了 XMM);
  三个实测坑(必须经 SyscallN 借 cgocall 切系统栈、调用点 16 字节对齐 + 32 字节 shadow、浮点槽号要按接口
  实测)与 386/amd64 的参数规则都写在包的注释里, 见 DESIGN 第八节 65。封装形式照 **`edge` 包(WebView2)**那套:每个 COM 接口一个文件、**按 SDK 声明顺序完整列出**的虚表结构体
  (索引由字段顺序决定, 不写魔数) + `ComProc.Call`(带 `//go:uintptrescapes`) + 中文注释与 MSDN 链接;
  接口结构体按 COM 继承链**值嵌入**(`IUnknown` → `ID2D1Resource` → …), 三件套与 `GetFactory` 各只实现
  一次, 自己的方法用 `vtbl()` 取 `i.Vtbl` 重解释虚表。含 ABI 三条硬规则、几何/画刷的创建释放、几何自检
  (`Usable`)、`NewGeometry`/`FillGeometryColor`。8 个单测:颜色换算 / 点打包 / **虚表槽位**
  (`TestVtblIndexLayout`, `unsafe.Offsetof` 钉住 FillGeometry=23、IsSupported=50 等) / **虚表解析**
  (`TestVtblResolution` —— 曾把"对象地址"当虚表, demo 启动即 panic PC=0x989680) / 结构体布局 / 继承复用 /
  nil 安全 / 空句柄。
  顺手把 `XDraw_GetD2dRenderTarget` / `XDraw_ConvRect` / `XC_GetD2dFactory` 的注释补齐了"直通调用拿的是
  父级坐标系, 必须先 `ConvRect`"这条坑。本仓库 `d2dicon.go` 只剩图标语义(描边展开 + 盒计算 + 缓存 +
  元素 alpha), 少约 200 行重复底座。**验收**:图标页/基础页 × 亮/暗三组 PrintWindow 抓图逐像素 **0 差**;
  图标页鼠标扫动 CPU 交替多轮无可辨差异(±10% 噪声); 细节见 DESIGN 第八节 43。**联调方式**: 本仓库用
  **`go.work`** 把本地 xcgui 工作副本接进来(该文件已在 `.gitignore`), `go.mod` 保持干净的 `require v1.4.2`。
  ⚠️ 在 xcgui 工作副本里**只跑 `go test ./d2d/ ./wapi/com/`**, 别跑 `go test ./...` —— 那是 GUI 库,
  全仓测试会不停弹真窗口(实测弹到没法干活); `go build ./...` / `go vet ./d2d/ ./wapi/com/` 是安全的。
  ⚠️ **本仓库 `go.mod` 的 go 指令是 1.18(用户明确不升级)**: 即使工具链是 Go 1.22+, `for range` 的循环
  变量也按**旧语义共享** —— 在循环里注册回调/起 goroutine 必须 `v := v` 拷一份(探针踩过: 三个元素全画成
  最后一个)。xui 自身的循环注册点已扫过(vet + 人工, 只有两处"for opts"是误报), 新代码保持这个习惯。
  后来又补了 `SetTransform` / `GetTransform`(矩阵按**指针**传, 不受"按值浮点走 XMM"的限制)——
  矩阵往返一致(单位矩阵 → 平移 12,34 → 设回单位矩阵)。
  借它把图标**位置从几何缓存里外置**了: 几何只按 (path, size, strokeW) 缓存、绘制时用平移矩阵移过去 ——
  窗口 resize 不再重建几何(实测尺寸来回切 10 次的 CPU 78/93ms → 62/62ms), 像素验收两组 0 差、图标页
  6/2322000 像素(AA 边缘); 前提是**成对恢复变换**(实测 XDraw 用的是绘制当时的 RT 变换, 见 DESIGN 43/65)。
  **再进一步(2026-10-11): 描边也交给 D2D 了** —— `wapi/com` 新增 `CallWithFloat32Stack`(最多 4 个栈参数)
  后, `ID2D1RenderTarget::DrawGeometry`(线宽在 XMM3、style 压栈)可用, 图标折线不再在 CPU 侧展开:
  `d2dicon.go` 删掉 `strokeOutline/addArc/miterPoint` 约 300 行, 缓存 key 精简成 (path, size), 角/端点由
  D2D 按 SVG 的 round 语义画(实测"角变圆"、墨迹量 +0.09%)。**性能: 微观 4 倍(2 万次 20ms vs 80ms)、
  真实场景在噪声内** —— 收益是质量与代码量, 不是帧率(详见 DESIGN 43 末尾)。

- ✅ **滚动条统一: shadcn 几何 + 两套配色 + 悬停显隐**(2026-10-15, 两轮):五处原生滚动条载体(ScrollArea
  页面与卡片内 / Table / Tree / ComboBox 弹层 / **多行 Input, 原先是系统滚动条**)的几何、配色、显隐
  全部收敛到 `components/scrollbar.go` 的 `styleScrollBar` + `showScrollBarOnHover`。
  **几何**: 轨道 10(`w-2.5`)、滑块内缩 1(`p-px`) → 8 逻辑像素宽、`rounded-full`(圆角 4);
  **配色两套**(用户对照浏览器原版提出): 容器型 = `bg-border` 悬停不换色(radix 语义), 嵌入式
  (Input/Table/Tree/弹层, 原版里是浏览器原生滚动条) = 前景色淡化 + 悬停加深(对齐 Win11 Fluent,
  亮 #8b8b8b→#636363 的观感); 颜色一律 `flatOn` **展平成不透明**(暗色 Border 是半透明白, 不展平
  会"同一滑块在页面 #232323、卡片 #2f2f2f"地不一致 —— 用户报的 bug);
  **显隐**: 初始 `SetSubtreeAlpha(0)`, 窗口 MouseMove + `XWnd_GetStayEle` 判定(宿主子树 → `Presence`
  淡入/淡出 150ms; 滚动条子树 → 滑块换悬停色), 不用 Show(false)(会改视口宽、内容跳变)。
  三个踩坑(详见 DESIGN 第八节 21): ① 滑块三态的背景对象必须**各用各的 id** —— 共用一个 id 时只有
  第一个生效, hover 会回退默认绘制(表现为"悬停时变宽且圆角消失"); ② 元素级 MouseStay/MouseLeave
  不可靠(多行 Edit 收不到 leave、原生 List 不把悬停路由给滚动条) → 一律走窗口级 GetStayEle;
  ③ 淡出到位那帧 anim 不重绘, 要 done 回调补 `XEle_Redraw`, 否则留淡残影。Table 的自适应列让宽
  12→14; registry 的 5 个组件已登记 `scrollbar.go`(逐组件安装+编译复验过), demo 多行输入框加了
  初值。**验收**: 五处载体 × 亮/暗, 隐藏/显示/悬停加深三态全部像素扫描通过(滑块物理 12px @150%;
  亮色静止 #919191 / 悬停 #6a6a6a, 暗色两容器统一 #2f2f2f)。

- ✅ **combobox 弹层进场动画(P3 收尾, 2026-10-17)**:下拉弹层是原生自建普通窗口, `SetTransparentAlpha` 对它无效;
  在 `XE_COMBOBOX_POPUP_LIST`(此时窗口**还没显示**)里转 `Window_Transparent_Shaped` 后整窗 alpha 即可播放
  100ms 淡入, 且**连续改 alpha 每帧生效**(与 57 的 tooltip 结论不同, 三档抓图
  #40A0FF/#A0D0FF/#FFFFFF), 区域裁剪的圆角与 ring/条目绘制全部照常。过渡挂宿主窗驱动 + `XC_IsHXCGUI` 守卫 +
  每次弹出用 `xui.NextPresenceKey()` 取键(各组件自起计数器会撞车, 见下条修复); 真实组件逐帧抓图看到
  5 帧淡入曲线。原理与坑见 DESIGN 第八节 30/69/70。
  - ⚠️ **本条"每帧生效"的结论已被推翻**(见下方"快速选择后点触发器没反应"): 那次探针是孤立地隔帧设三个值, 真实交互下逐帧改会概率性冻结在第 2 帧前后, 弹层停在 alpha 3/255 —— 看不见但照样吞点击。进场淡入已删除。

- ✅ **与 shadcn 的边角补齐(2026-10-17)**:
  - **aria-invalid**(Button / Input / ComboBox): `WithButtonInvalid()` / `WithInputInvalid()` / `WithComboInvalid()`
    + 运行时 `SetInvalid(bool)`; 红边框 + ring-3 destructive/20(暗色 border /50、ring /40), 常驻不要求焦点,
    与 focus-visible 同时成立时红色优先。demo 基础页加了三个按钮、表单页加了输入框, 亮/暗各验一轮。
  - **CardHeader / CardAction**: `ui.NewCardHeader(parent, space)` + `TitleStack()` / `ActionStack()`, 左列标题+说明
    占 `1fr`、右列动作 `auto` 且跨两行顶端对齐; demo 的「卡片」示例改成头 + 省略号动作钮。
  - **`MenuInset()`**: 对应 shadcn dropdown-menu 的 `inset` prop(`data-inset:pl-7`), 条目文字左缘 = 28,
    普通条目借此与带勾选/图标的条目对齐;demo 菜单加了一项。
  - **`--chart-1..5` / `--sidebar-*` 令牌进 `xui.Theme`**(Chart1..5 / Sidebar*): Chart 按分类序号取 Chart1..5(超额循环), Sidebar* 供侧栏/用户应用取用;
    `manager_test.go` 有守卫防漏填。DESIGN 第七节已无菜单宽度差异(原"`XMenu_SetItemWidth` 无效"结论有误, 已修正, 见 DESIGN 64)。

- ✅ **修复: 弹层键撞车导致"点击没反应"(2026-10-17, 用户报障)**: 选过 sm 下拉框后第一次点"打开菜单"无反应(第二次才开),
  反过来先开菜单再点下拉框也无反应。事件日志证明 BN_CLICK 已触发 —— 菜单确实弹了, 但 alpha 停在 `AlphaFloor`(全透明)且处于模态,
  把下一次点击吃掉。根因是 `xui.Presence` 的幂等语义 + menu/combobox **各自的计数器都从 1 开始**(键撞上已完成的过渡 →
  动画不跑、apply 不调)。修法: 新增 `xui.NextPresenceKey()` 全局分配键(menu/combobox/dialog 全改用), `Presence` 立即
  apply 一次兜底。详见 DESIGN 第八节 70。

- ✅ **逐组件单独安装 + 编译回归(2026-10-17)**:20 个组件各建临时项目 `xui init` + `xui add <组件>` + `go build ./ui`
  (本地 `XUI_REGISTRY` + 模块 replace), 另加 `add --all` 一项, 21/21 通过。

- ✅ **Calendar / DatePicker / TimePicker 三个新组件(2026-10-18, 参考 HUMUI HouTai017)**:
  - **`ui.Calendar` 月历卡片**(`components/calendar.go`): 全自绘(不用原生 MonthCal —— 其格子/比例不可控), 248×292、
    6×7 固定网格(高度不跳), 格 32 圆角 6; 选中实心/今天浅底/悬停过渡/非本月弱化; 周一开头可配(`WithCalendarWeekStart`);
    可独立摆放, 弹层内 `WithCalendarFlat` 免双层边框。
  - **`ui.DatePicker` 日期框**(`components/datepicker.go` + 弹层骨架 `popup.go`): 触发区 = outline 按钮(calendar 图标 +
    "2006年1月2日"/占位符), 弹层 = 自建阴影窗(卡片由 body 画, 月历 flat) + item 左下对齐(sideOffset=4)、
    下方放不下翻上方、夹屏幕内; 淡入 100ms(Presence 挂宿主窗 + `NextPresenceKey`); 选中即回写+关闭+回调;
    点外部(KillFocus)/ESC 关闭; **点触发区关闭后 250ms 内不重开**(KillFocus 先于 LButtonUp, 否则"点两次才关掉");
    Open/Close/IsOpen 程序化控制, 销毁时弹窗跟着销毁, `OnThemeChangeFor` 跟主题重绘。
  - **`ui.TimePicker` 时间框**(`components/timepicker.go`): 触发区同款(clock 图标 + "09:30"); 弹层两列原生 ListBox
    (时/分, 64 宽、8 项可见), 条目背景/文字自绘(选中 bg-primary 反色、悬停 bg-accent 过渡), 滚动条统一皮肤;
    选择即生效、弹层保持打开; 打开时选中项滚到中间(行步进 = 项高+1 + 首项固有内缩, 见 DESIGN 72)。
    ⚠️ ListBox 手动创建的一批语义(适配器先行/两套索引/模板文字静态色)记 DESIGN 第八节 72。
  - **弹层骨架 `popup.go`**(阴影窗 + 自绘卡片 body + KillFocus/ESC 关闭 + 定位翻转 + 淡入): datepicker/timepicker 的
    files 里各带一份, registry 已登记。
  - **验收**: 亮/暗、打开/选中回写/外部关闭/重开/翻月逐项通过、demo 表单页两张新卡片(深色滚动截图);
    逐组件安装编译 calendar/datepicker/timepicker + `add --all` 全部通过; registry.json 已登记 3 个组件。
  - 新坑记 DESIGN 第八节 **71**(阴影窗元素坐标原点 = 窗口矩形原点, 卡片要放 (band,band))、**72**(手动 ListBox 自绘列表语义)。

- ✅ **修复: 日期框/时间框弹层"闪烁/抖动"(2026-10-18, 用户报障 + 60fps 录屏, 四个根因全修)**:
  - **根因 A(白闪)**: 弹窗不设背景时 xcgui 画**白色默认底**, 淡入期间白底从半透明卡片下透出(帧级抓图: 第二次
    显示 mean=228 白帧)。修法: 弹窗创建时 `XBkM_Clear + XBkM_AddFill(alpha=0)` 垫透明填充(同第八节 30)。
  - **根因 B(淡入路线)**: 整窗 alpha 对透明窗只认第一次调用(57), 复用弹窗整段失效(两次显示都瞬间全亮)。
    修法: 淡入改**元素 alpha**(SetSubtreeAlpha(body) + 每帧重绘, tooltip 同款), 显示前压 0。
  - **根因 C**: `hoverTick` 对已到位的旧 presence 条目仍每帧调 apply, 二次弹出时互相打架(实测 12↔85 交替)。
    修法(anim.go): settled 条目不再调 apply; menu/combobox/dialog 同表受益。
  - **根因 D(用户 60fps 录屏"抖动", 快速点击更明显)**: 过渡挂**宿主主窗口** → 淡入 100ms 里每帧全量重绘
    整个表单页, 快速点击时重绘排队、UI 线程卡到出系统忙碌光标(用户录屏可见蓝圈)。修法: 整窗 alpha 时代挂宿主窗
    是被迫的(DWM 合成要宿主带动), 改元素 alpha 后**过渡挂弹窗自己**(400×500 物理像素, 每 tick 重绘无压力)。
  - **根因 E(用户逐帧"直接显示 → 消失 → 再淡入")**: 复用窗口再次 ShowWindow 首帧合成的是**表面残留的上一次
    内容**(关闭前全亮卡片), 元素 alpha=0 要等首次重绘才落地。修法: **屏幕外预显示** —— SetWindowPos(-30000) +
    Redraw 画好透明首帧再挪到目标位置。
  - **根因 F(时间框点击闪退 + "SetAlpha 句柄无效"弹窗)**: `GetChildByIndex` 对原生 ListBox 返回**非 0 但无效**
    的子句柄(type=62 延迟创建对象, 显示后依然存在, 每列约 8-16 个) → `XEle_SetAlpha(无效句柄)` 触发 DLL 错误
    弹窗 —— DLL 错误不产生 Go panic, 被吞掉后可能 access violation 闪退。修法: `fadeSubtreeAlpha` 与
    `setAlphaTree` 对每个句柄加 `XC_IsHXCGUI(h, XC_ELE)` 守卫 + fadeSubtreeAlpha 跳过滚动条子树(滚动条显隐自理)。
  - **根因 G(概率性半透明透字 + 滚动条不隐藏)**: 淡入中途被 hide(快速点击/选日期/点外部)时 alpha 停在中间值、
    条目未 settled —— ①300ms 内 fast 重开只设属性**没有重绘**, 屏幕上还是中间值的残留帧(弹层半透明透出页面文字,
    且滚动条随子树一起可见); ②未 settled 的旧条目每帧 apply(v=1.0) 与新状态互相覆盖。修法: Hide 时
    `xui.DropTransitions(弹窗)`(新 API, 清条目+关残留定时器) + `SetSubtreeAlpha(1)` 归位终态 + OnFaded 恢复
    滚动条隐藏; fast 路径补 `Redraw(true)` 让属性落地。验证: 60fps 录屏半透明卡住段 0, 快速交互进程存活。
  - **交互补充**: 关闭后 300ms 内重开(`popoverReopenFadeSkip`)**跳过淡入直接完成态** —— 快速连点时弹层反复从
    透明渐显会"眨眼", 对齐 CSS 过渡的中断语义(不重播动画)。
  - **滚动对齐(用户截图"两列选中项不在同一高度")**: 两个叠加原因 —— ①`SetSelectItem` 触发 xcgui 内建"选中项
    滚入视口"的异步滚动, 布局完成后执行并**覆盖**紧跟的 ScrollPosYV; ②`ScrollPosYV` 的落点被吸附到**滚动单位
    网格(默认 20px)**, 实测 170→160、779→760(都是 floor(p/20)×20), 两列请求值除 20 的余量不同 → 吸附后错位。
    修法: `syncLists` 不再 SetSelectItem(选中态由 DrawItem 按组件值绘制, 不依赖原生 Select) + 滚动定位挪到
    `OnFaded`(首帧绘制前) + **`SetLineSize(20, 行步进)`** 把滚动单位设为行步进(29), 两列 pos 相差整行数,
    吸附后仍差整行 → 选中项必然同高。PrintWindow 抓弹窗验证: 两列选中块同一水平线、滚动条隐藏。
  - 详见 DESIGN 第八节 73(含排查方法论: 帧级抓图 > 亮度采样; 弹窗进程内自抓 > 外部轮询; 录屏坐标要按实际
    内容校准; DLL 错误弹窗 ≠ Go panic)。验证: 60fps 录屏逐帧分析 —— 白帧 0, 弹层出现为纯渐显(19→31 无全亮相),
    快速连点段无爆闪、无忙碌圈; 时间框连点两次进程存活。

- ✅ **Calendar 三块新能力(2026-10-19, 参考用户截图)**:
  - **年月可选**: 标题行原来是一整块"2026年10月", 现在拆成「2026年 ⌄」「10月 ⌄」两个热区, 点开是贴着标题的自绘下拉
    (bg-popover + ring, 行高按 12 行塞满可用高度自适应, 当前值右侧 check, 超出高度滚轮滚动 + 2px 细滚动条); 面板内点击=取值、
    面板外=关闭、点另一个热区=直接切换; 只改显示月份不动选中日期。年份范围默认"视图年 ±50", `WithCalendarYearRange` 可配。
  - **禁用日期**: `WithCalendarDisabled(fn)` + 运行时 `SetDisabled`, 内置 `CalendarDisableBefore/Weekend/Dates/Any` 四个 helper;
    禁用格 text-muted-foreground opacity-50, **不可点、无悬停、不触发 OnSelect**(探针点周六验证无选中变化)。
  - **页脚**: `WithCalendarFooter(items...)` / `WithCalendarFooterToday()` / 构造后 `AddFooterItem/Button/Text` / `ClearFooter`;
    页面全宽 1px 分隔线 + 居中按钮行(ghost 化: 悬停 bg-accent), 元素未指定高度时自动长高 `CalFooterHeight()`(37);
    要放原生控件时用 `FooterRect()` 取内容区矩形自行摆放(子元素盖在自绘内容之上, 点击不穿透)。
  - **验收**: 探针(亮色, 两张卡片: 周末禁用 / 页脚)逐项截图 —— 年列表开合与滚轮滚动、选年切月、月份列表、页脚「今天」回本月并选中、
    点禁用日期无响应; demo 表单页「月历卡片」改为 周末禁用 + 页脚(今天/清除)。`go test ./...`、`go vet` 通过。
  - **注意**: 下拉是**元素内自绘**(不是独立弹层窗口), 因此受卡片尺寸限制 —— 行高会自动压缩以塞下 12 行; 鼠标离开卡片即收起
    (自绘下拉没有原生弹层的 KillFocus 失焦机制); 滚轮事件只在打开时 `EnableEvent_XE_MOUSEWHEEL(true)`, 关闭即还回外层 ScrollArea。

- ✅ **月历等比缩放 + 弹层不压任务栏(2026-10-19 用户报障)**:
  - **月历内部随尺寸缩放**: 原来几何是写死的 32px 格子/12px 内边距, demo 把卡片放大 1.12 倍只有空白变大。现在
    `Calendar.geom()` 按**元素宽度**算一整套几何(内边距/格子/标题行/星期行/页脚/字号全部等比), 高度只决定 6 行之间的
    行距(多余空间均摊到行间), 绘制与命中判定共用同一套值; 下拉面板的行高/字号/内边距同样跟着缩放。
  - **默认尺寸改为 1.12 倍**: `CalWidth/CalHeight/CalFooterHeight` = 278×327 / 41(设计基准 248×292 的比例), 即用户
    截图里"乘 1.12"的效果; demo 去掉手写的 ×1.12, 直接用 `NewCalendar(0,0,0,0,...)`。
  - **新增 `CalHeightFor(width)` / `CalFooterHeightFor(width)`**: 只想改宽度时 `cy` 传 0(NewCalendar 自动配平),
    或显式 `CalHeightFor(w)+CalFooterHeightFor(w)` —— 手写 `CalHeight()*1.5+CalFooterHeight()` 会少算页脚的缩放, 底行被页脚压住。
  - **弹层夹边界改用显示器工作区**(`MonitorFromWindow`+`GetMonitorInfo` 的 `rcWork`, 见 DESIGN 第八节 74): 最大化窗口 +
    页面滚到末尾时, 贴着任务栏的日期框向下弹会被任务栏盖住; 现在下方放不下先翻上方, 上方也放不下就贴工作区底边。
    ⚠️ **必须传 Win32 HWND**(`xc.XWnd_GetHWND`), 传 xcgui 窗口句柄会让 `MonitorFromWindow` 返回 0 并静默退回整屏 —— 这是
    第一次修完仍然"被任务栏遮挡"的根因(用户第二次报障); 现在取不到显示器时还会退回 `GetDesktopWindow()` 再查一次。
  - **验收**: 探针(默认 + 1.5 倍宽两张卡片, 高度传 0 自动)截图确认内部等比、6 行不裁切; **真实复现路径**——demo 表单页
    最大化 + 滚到最底部点日期框, 枚举弹层矩形 (48,531)-(489,1046), 底边 1046 < 任务栏 1520, 弹层翻到触发区上方完整可见;
    demo 表单页月历卡片改用默认尺寸。
  - **注意**: 探针里别在 goroutine 里 `dp.Open()` —— xcgui 创建窗口/元素不是线程安全的, 会出现"弹层白板不画月历"的假象(实测)。
  - **上游化(同一日)**: xui 里散落的 Win32 声明全部收进 xcgui 的 wapi —— 新增 `GetWindowDC / ReleaseDC /
    PrintWindow / MonitorFromWindow / GetMonitorInfo` + `PW_` / `MONITOR_` 常量 + `wapi.MONITORINFO`(types 包),
    gdi 侧复用已有的 `gdi.CreateCompatibleDC / CreateDIBSection / SelectObject / DeleteObject / DeleteDC`;
    `components/backdrop.go` 的 `modUser32/modGdi32` 与 `components/popup.go` 的 MONITORINFO 声明都已删除,
    xui 中**不再有裸 `syscall.NewLazyDLL`**。上游补了 `TestGetMonitorInfo / TestGetWindowDC`(实测工作区
    1707×1019 vs 整屏 1707×1067, 任务栏 48px 被扣掉)。

- ✅ **Toast 通知(2026-10-19, `components/toast.go`)**:
  - **载体**: 窗口内覆盖元素(每条通知一个自绘 Element, 无子元素), 右下角堆叠、跟随窗口移动/缩放/最小化
    (落位时用布局项置位置把元素四边钉成相对 Body 的 inset, 扛住一切窗口级布局趟, 见 DESIGN 128);
    不占用原生控件, 关闭按钮/动作按钮的命中在卡片局部坐标里算。
  - **API**: `ui.NewToaster(w.Handle)` + `Show(ToastOptions{...})` / `Success / Error / Warning / Info`;
    `Duration` 传负数 = 常驻, `Action` + `OnAction` 动作按钮, `CloseButton` 显示关闭钮;
    选项 `WithToastPosition/Width/Offset/Gap/Duration/MaxVisible`, 实例 `Update/Close/Handle`。
  - **交互(对齐 sonner 默认值)**: 自动关闭 4s; **悬停任意一条暂停全部倒计时**(窗口级 MouseMove +
    `GetStayEle`, 元素级 Stay/Leave 不可靠, 见 DESIGN 21/75); 超出 3 条移除最旧;
    进场淡入 + 滑入 12px(200ms), 退场淡出 + 侧滑 24px(180ms); 主题切换重新量高重排。
  - **验收**: demo 反馈页「通知」卡片(成功/错误/警告/信息/带动作/长文本), 亮/暗两主题抓图:
    单条与三条堆叠、图标语义色、长描述折行、动作按钮与关闭按钮点击、悬停 6s 不消失、移开后自动关闭;
    `go build ./...` / `go vet ./...` / `go test ./...` 通过。
  - **内边距对称性(像素实测)**: 卡片排版坐标必须用"卡片矩形"(元素比卡片四周大 6px 画投影),
    否则卡片可见高度少 12、下内边距被吃掉 6(用户报障"底部空白比顶部小")。修后两行卡片
    topGap=botGap=28 物理像素(@150% DPI)、单行卡片 26/27; `GetTextShowRect` 的 CY 已含行距
    (13px: 单行 18 / 两行 36), 别再补偿(见 DESIGN 75)。
  - 原理与坑见 DESIGN 第八节 **75**(单元素自绘 / 窗口级悬停 / 倒计时用元素 XCTimer / 位置动画挂窗口整窗重绘)。

- ✅ **DESIGN.md 改造为"随源码分发的自定义指南"**(2026-10-19):
  - `xui init` 现在把 `docs/DESIGN.md` 拷到用户 `ui/DESIGN.md`(已存在则跳过, 读不到不阻断) —— 组件注释里
    "见 DESIGN 第 N 节"在用户项目里可达。
  - 内容改写: 去掉 73 处日期、10 处"用户报障"、43 处 demo 页签引用;
    `components/` 路径改 `ui/`; 第五~七节从"CLI 实现现状 / 仓库结构 / 路线图"改为
    "安装与更新 / ui 目录与组件依赖 / 组件覆盖与已知限制"。**章节与第八节条目编号未动**(源码注释靠编号引用)。
  - 开头加"按需查"导航 + 两条说明(示例程序 = 仓库 `demo/`;探针 = 临时验证小程序)。
  - AGENTS/HANDOFF 补规则: DESIGN 会拷给用户, 不写日期/报障时间线/待办/发布流程。
  - 验收: 临时项目 `xui init` → `ui/DESIGN.md` 存在且与源文件 MD5 一致; 重复 init 跳过;
    `go build ./...` / `go vet ./...` / `go test ./...` 通过。

- ✅ **AppWindow 主窗口封装**(2026-10-19, `components/window.go`):
  - `ui.NewAppWindow("标题", w, h)` = 圆角阴影 + 无系统标题栏 + 自绘三键(最小化/最大化/关闭) + 主题化底色;
    内容放进 `w.Content()`(纵向流式 Weight 1), `AddCaptionButton` 在标题栏加自定义按钮(排在最小化左边)。
  - 选项: `WithAppWindowMinSize/CaptionHeight/NoMinMax/Icon/ContentPadding`。
  - 封装期踩到两个坑(细节见 DESIGN 76): ① 窗口 `EnableLayout` 漏调 → 内容区高 0, 界面只剩标题栏;
    ② 双击判定用 `GetStayEle != 0` → 因标题/图标 MouseThrough 而整段失效, 改成只拦 `XC_BUTTON`。
  - 验收: 亮/暗两主题、最大化(图标自动切"还原")、双击最大化/还原、拖动、关闭;
    `ui/window.go` 单组件安装编译通过(依赖 button)。
  - **demo 已整体迁移**(标题栏的 logo / 布局边界 / 主题按钮走 `WithAppWindowIcon` + `AddCaptionButton`,
    tooltip 照常绑定): 六页切换、亮/暗、最大化/还原、双击标题栏、拖动全部回归通过; demo 自己那套
    窗口/标题栏/双击代码已删(`captionH` / `shadowSize` 常量一并移除)。
- ✅ **发布 GitHub + 首个版本 v0.1.0**(2026-10-19):
  - 仓库公开(https://github.com/twgh/xui),`main` 已推;tag **v0.1.0** 已打并推送(指向 `7d2e7a7`)。
  - 依赖: `go.mod` 升到 `github.com/twgh/xcgui v1.4.3`(含 `svgp` / `wapi/d2d`), `go.sum` 已更新。
  - 验收(`GOWORK=off`, 即不依赖本地 xcgui 工作副本): `go build/vet/test ./...` 全过;
    全新项目 `go run .../cmd/xui@v0.1.0 init` 生成 theme.go + 基础组件 + DESIGN.md;
    `GOPROXY=direct go list -m ...@latest` → v0.1.0。
  - ⚠️ goproxy.cn 的 `@latest` 元数据有 CDN 缓存延迟, 刚发版时可能返回旧伪版本(内容同样是 main 最新),
    显式 `@v0.1.0` 或 `GOPROXY=direct` 不受影响; 其 zip 下载偶发一次 `stream error`(重试即好)。
- ✅ **xcgui 已发 v1.4.3(含 `d2d`/`svgp`), `go.mod` 已升级**(2026-10-19): 不再依赖 `go.work` 联调,
  `GOWORK=off go build ./...` 通过;发布前必须保持"公共模块可编译" —— 改回本地联调时记得再验证一次。
- ✅ **D2D 直通能力的上游化, 一次做齐**(2026-10-11)(趁上游发版窗口把原待办三项做完, 细节见 DESIGN 第八节 43 末 / 65):
  ① **"按值浮点形参"的封装扩到基本图元**: `DrawLine`(线宽在**栈[0]** —— 5 个参数, 位置 4 已超出前 4 个 XMM 槽)/ `DrawRectangle` / `DrawEllipse` / `FillRectangle` / `FillEllipse`(各带 `*Color` 便利版); 转发器升级为"最多 4 个栈参数"的 `wapi/com.CallWithFloat32Stack`(栈上的 float 占 8 字节槽、值放低 4 字节)。
  ② **形状几何与参数上移**: `ID2D1Factory` 补 `Create{Rectangle,RoundedRectangle,Ellipse}Geometry`(配 `D2D1_ELLIPSE`/`D2D1_ROUNDED_RECT`); 绘制/填充口参数从 `*ID2D1PathGeometry` 上移到 `*ID2D1Geometry`(各几何加 `Base()`, `Usable()` 随之上移), 于是"任意几何"都能画。
  ③ **几何缓存策略**做成通用的 `d2d.GeometryCache[K comparable]`(按工厂作废 + 失败也记 + 统一 Release), 本仓库的图标几何改用它 —— 重构后墨迹量逐像素不变(143083), 鼠标扫动 734/765ms(此前 828/836ms)。
  ④ 原来的"描边展开算法上游化"**作废**: 描边走 D2D 真描边(见上一条), CPU 展开代码已从本仓库删除。
  8 种图元/几何一次抓图全对; `wapi/com`/`d2d` 单测(槽位/布局/nil 安全)在 CI 与离线均可跑。

- ✅ **CLI 参数对齐 shadcn + 新项目脚手架**(2026-10-20):
  - `xui init -n <项目名>` 创建完整 Go 项目: `go.mod`(依赖版本从 CLI build info 取,
    本地 devel 构建回退 `v0.2.0`)、`main.go`(AppWindow + 示例卡片)、`README.md`、
    `.gitignore`、`ui/`(theme.go + DESIGN.md + 基础组件); 非空目录需 `-f/--force`;
    生成后**自动在项目目录执行 `go mod tidy`**（`GOWORK=off`、2 分钟超时，失败只告警不阻断），
    离线可加 `--no-install` 跳过。
  - `add/update`: `-o/--overwrite`(移除旧 `--force` 命名)、`-p/--path`、`-a/--all`、
    `--dry-run`、`--view[=文件]`、`--diff[=文件]`; 新增 `view` / `info` 命令; `list/search` 支持
    `-q/-l/-o`; 全局 `-c/--cwd`、`-s/--silent`。
  - `xui init [ui目录]` 旧行为不变(空目录改走完整项目是后来的事, 见本文顶部 2026-11-04 那条); 参数解析、脚手架、dry-run、diff、过滤/分页均有单测。
  - 验收: 临时目录生成(自动生成 go.sum) → `go build` + 启动截图 + 关闭进程正常;
    手动跑过 list/view/dry-run/path/overwrite/diff/silent; `go build/vet/test ./...` 通过。
- ✅ **Menu 弹层宽度对齐 shadcn**(2026-10-20, trigger 宽 + min-w-32 下限):
  - 依据: `XMenu_SetItemWidth` 逐项设"条目文本区宽度"实测有效 —— 弹窗宽 = max(各条目有效宽) + 固定开销
    (BorderSize(4)/条目高 28 配置下 48), 且**设定值完全覆盖自然宽**(自然文本宽 229 的长条目设 60 后弹窗仍 108,
    长条目不会撑宽弹层)。早期"实测无效"的结论已证伪修正(详见 DESIGN 64)。
  - 实现(`components/menu.go`): `PopupAtElement` 记录触发区宽(逻辑像素), build 时给每个**顶级**条目设
    `max(触发区宽, 128) − 48` → 弹层宽 = max(触发区宽, 128), shadcn `w-(--radix-dropdown-menu-trigger-width)
    min-w-32` 语义齐了; 右键菜单(PopupAtCursor)无触发区 → 内容自适应 + 128 下限; 子菜单条目不设宽
    (shadcn SubContent 是内容自适应 + min-w-96, 不跟触发区); 分隔栏不设。长文本由自绘 `XDraw_SetClipRect`
    硬裁剪(= overflow-x-hidden; 原生条目文本同样裁在弹层边缘, 截图验证)。显式覆盖 = `Menu.Width(w)`
    (对应 shadcn 在 Content 上加 `className="w-56"` 这类宽度类 —— **shadcn 参考卡 App.tsx:815 就是 w-56=224**,
    所以参考页里看到的"默认"其实带了这个覆盖; demo 已同步 `Width(224)` 对齐)。
  - 验收: 探针(直接用 `ui.Menu` + 真实触发钮)断言弹窗客户区宽 —— 触发钮 240 → 240 ✓, 触发钮 60 → 128 ✓,
    `Width(224)` → 224 ✓; 窄触发 + 超长条目截图放大: 文本裁在弹层边缘内、勾选/快捷键/destructive/label 全部正常;
    `go build/vet/test ./...` 通过。

- ✅ **关窗后进程不退修复**(2026-10-20, 用户报障):
  - 现象: demo 点关闭钮后主窗口消失, 进程仍在(枚举到一个 `XCGUI` 残留小窗,
    悬停过标题栏按钮时还可能直接留在屏幕上)。
  - 根因: 消息循环的退出条件是**所有用户创建的窗口对象都销毁**, 不看可见性。Tooltip 的置顶小窗只 `SW_HIDE`
    不销毁, 且宿主销毁后挂在宿主上的退场过渡不再执行 —— 于是主窗口关了, `a.Run()` 还在跑。
  - 修法(`components/tooltip.go`): 气泡首次在某宿主窗口显示时给宿主挂 `WM_DESTROY`, 销毁气泡窗并清状态
    (先清状态再 `DestroyWindow`; 宿主销毁期间 `dying` 集合拒绝迟到的 `show()`, 避免 `XEle_SetRect` 无效句柄错误框);
    气泡属于其他仍存活宿主时保留。
  - 验收: ①气泡可见时关主窗 → 进程退出; ②气泡已隐藏时关 → 进程退出; ③标题栏"布局边界/主题"两个按钮各来一轮,
    均无残留窗口; `go build/vet/test ./...` 通过。详见 DESIGN 77。

- ✅ **Input 补 shadcn 的 input-group 特性 + 步进器**(2026-10-20, 参 shadcn input 文档):
  - 新增内嵌附加件(全部自绘在壳体内部, 不建子元素): `WithLeadingIcon` / `WithPrefixText` / `WithSuffixText` /
    `WithClearButton` / `WithPasswordToggle` / `WithCounter(max)`; 文字区左右内边距按附加件实际宽度算
    (`syncPadding`), 清除钮空内容时留位不画(打字时文字不跳)。
  - 新增步进器 `WithStepper(min,max,step)` + `SetNumber/Number/OnStep`: 右侧 −/+ 内嵌按钮、↑/↓ 键 ±1 步、
    回车提交, 失焦/回车时夹取+吸附+非法回退; 步长小数位决定显示精度。到边界时对应按钮画成不可点。
  - 两个深坑(已记 DESIGN 78/79): ①内嵌按钮动作**不能放 LButtonDown** —— 连点时第二下是 `LBUTTONDBLCLK`,
    收不到 Down 事件且原生 Edit 会当成"选中单词"(现象: 点两下只加一步 + 数字被全选), 放 `LButtonUp` 才对,
    且 `SetFocus()` 后必须 `MoveEnd()`; ②密码遮挡符默认 `*` 太小, 显式 `XEdit_SetPasswordCharacter(hEle,'●')`
    (每次重开密码模式都会重置回 `*`)。
  - 验收: 亮/暗双主题截图放大核对(步进器/前后缀/清除/圆点/计数); 交互实测 —— 连点 + 三次 42→45(无选中)、
    999 失焦夹到 100、`abc` 失焦回退 100、按 ↓ 两次 100→98、点眼睛切明文 "secret-123" 且图标变划线眼、
    点 × 清空。`go build/vet/test ./...` 通过。
  - 2026-10-20 用户报障三连修(详见 DESIGN 80/81):
    ①**多行文本域贴边框** —— `syncPadding` 在多行分支直接 return, 原生 Edit 的内边距是 0; 现给 `10/6/10/6`,
    并把演示的文本域高度 72 → 84(否则加了纵向内边距后少显示小半行); 实测滚动条与描边之间有了间隙。
    ②**后缀 `.com` 贴右边框** —— 尾部第一件的内缩改成按类型取(`trailingInset`: 按钮 4, 文字/计数 10),
    与左侧图标的内缩对称; 绘制与内边距同源, 不会再走样。
    ③**到上限后连点 + 会选中数字** —— 到边界时不再"不登记命中区"(那样点击会穿透到原生 Edit, 连点的第二下
    变双击选中单词), 改成命中区无条件登记 + 图标画淡 40%, 动作由 `stepBy` 夹住(空操作); 另关掉
    `EnableAutoSelAll(false)`, 避免 `SetFocus()` 把内容整段选成蓝底/留下选中残影。
    验收: 值设 100 后连点 + 两次 → 内容不被选中、值仍是 100、"+" 显示为淡灰; 亮/暗双主题截图核对。
  - 2026-10-20 追加两条(详见 DESIGN 78 补充 / 82):
    ①**双击内嵌按钮仍然选中文字** —— 连点的第二次**按下**是 `WM_LBUTTONDBLCLK`, 不走 `LButtonDown`,
    只在 Down 里吞是挡不住的; 补 `AddEvent_LButtonDBClick`(与 Down 共用处理函数)。实测: 42 上双击 + → 44、
    连点 4 下 → 48、到 100 后再连点 4 下 → 仍是 100 且无选中。
    ②**输入框文字比周围小一圈 / 数字挤在一起** —— 原生 Edit 不继承窗口字体, 用的是 xcgui 内置
    **9pt 微软雅黑**(探针 `XEle_GetFontEx` 实测), 主题是 11pt; 构造与换主题时都 `SetFont(FontHandle(t.FontDefault))`。
    验收用"同一串 18 位数字的实际绘制宽度": 126 → 153 逻辑像素, 与自绘前缀的 152 基本一致。
  - 2026-10-20 再修一条(详见 DESIGN 84): **密码框切明文后字距被撑开**(`s e c r e t - 1 2 3`,换主题后自愈)、
    再切回密文圆点也被撑开 —— `XEdit_EnablePassword` 只换遮挡开关, 缓存的字符步进还是上个模式的。
    修法: 切换后 `syncPadding()` 触发一次重排(**不要用重设文本**, 会给用户假的 OnChange)。
    顺带公开 `SetPasswordVisible(bool)` / `PasswordVisible()`, 与点眼睛走同一路径。验收: 探针里明文行与
    同窗口普通输入框的墨迹宽度/字形块数完全一致(108 逻辑像素 / 10 块), 密文圆点行与切换前逐像素一致。
  - 2026-10-20 再修一条(详见 DESIGN 85): **有焦点环时右侧按钮的悬停底色压到边框上** ——
    环带画在元素内缩 3px 处, 而按钮的悬停底色只从 4px 起, 圆角处就贴上了;
    尾部按钮内缩 4 → **6**(环宽 + 3, 同 shadcn 的 `pr-1.5`)。验收: 深色主题下聚焦 + 悬停放大截图, 方块与环之间留 3px。
  - 2026-10-20 补齐步进器形态(用户对照原生 number 输入框提的): `WithStepperArrows()` 画**上下三角**
    (20×24 的列, 每枚箭头一个 8×8 正方形绘制块 + 上下各 2px 留白 —— 用户反馈"再缩小些, 上下要有留白",
    三角实际 8×6.4; 箭头 = 24 网格 SVG path 走**图标管线**
    (`!` 填充前缀 + Q 曲线倒角, D2D 几何按 path+size 缓存) —— 手写多边形逼近圆角试了三版
    (尖角/浮点/只圆尖角), 10px 尺寸下不是歪就是糊、底角圆弧还把墨迹洇到底边外, 最终改走 SVG);
    `WithStepperAutoHide()` 让步进按钮只在"鼠标停在输入框上 或 输入框有焦点"时出现, 否则只占位(文字不跳、
    该区域点击落回文本区)。步长本来就是 `WithStepper(min,max,step)` 的参数(1/10/0.1 均可, 小数位由 step 推出)。
    验收: 悬停 → 箭头出现; 点 ↑ 两次 320→340、点 ↓ 330; 移开鼠标但仍有焦点 → 保持显示;
    Tab 移走焦点 + 鼠标移开 → 箭头消失、值不变。
    按压反馈(用户要求"像原生按钮那样往下沉"): 按下时图标**下沉 1px**、松开回弹, 底色保持悬停态
    (上下三角的半高块底色也恢复了 —— 用户最终选择与 −/+ 观感统一, "无底色 + 缩放"方案已弃)。
    实现是"簿记 + 画时平移": Down 记 `pressed`(元素 Down 态拿不到 —— Down 事件被吞了, st.Pressed 恒 false),
    paint 时把图标矩形整体 +1; 千万别用 d2d 变换缩放那套 —— 每帧尺寸都变会击穿几何缓存。
    到值域边界的 dim 按钮(用户报障"禁用态还能点击, 图标也跟着变"): 命中登记带 `dim` 标记,
    Down/Up 仍然吞掉点击(防双击穿透)但**不进按压反馈也不执行动作** —— 禁用态图标必须完全静止。
  - 2026-10-20 再追加两条(详见 DESIGN 80 补充 / 83):
    ①**文字偏上(下面留白更大)** —— 修法: 单行内边距改成上 7 / 下 5(多行仍 6/6), 实测 32 高输入框的
    墨迹上下留白 14/17 → 16/15(物理像素)。
    ②**带计数的输入框字体/字距异常** —— `BeginPaint` 的建图对象在回调之后还给原生文字用,
    `paintAddons` 里为计数换的 12px 字体没还原, 正文就跟着变小、字距走样; 现在 `onPaint` 结尾统一
    `p.Draw.SetFont(主题字体)` 还原。验收: 搜索/密码/计数三行正文字形与字距一致, 计数 "15/120" 仍为 12px 灰字。

- ✅ **Button 补齐 shadcn 剩余可落地特性 + ButtonGroup**(2026-10-21, 参 shadcn button / button-group 文档):
  - Button 新增: **行内图标+文字** `WithButtonLeadingIcon` / `WithButtonTrailingIcon`(对应 `data-icon=inline-start/end`,
    gap 4/6、图标侧内边距收窄 6/8; 图标尺寸按档 14/16/18);**胶囊** `WithButtonRounded`;**弹层触发区态**
    `WithButtonExpanded`(aria-expanded: outline/ghost 换 bg-muted、secondary 保持 secondary 底)与
    `WithButtonHasPopup`(aria-haspopup: 按下不再整体下沉);暗色 outline/ghost/destructive 底色按上游
    `dark:bg-input/30` 等规则补齐。`cx=0` 的文字按钮现在按 `TextWidth` 自动量宽(纯图标仍用方形预设),
    `FitWidth()` 可手动重算。
  - 新增 `components/buttongroup.go`: `ButtonGroup`(横向/纵向、宽高按内容自撑、首尾外角、相邻边直角、
    嵌套组自动 8px 间距)+ `ButtonGroupText`(bg-muted 文本块)+ `ButtonGroupSeparator`(bg-input 分隔条,
    跟随组高);纵向组用逐项 -1 上边距消掉按钮 1px 按压预留缝。输入框/下拉框壳体也接入了同一套组内圆角
    (含焦点环/校验环),可直接放进组里。公共组语义抽到 `components/group.go`。非显然的布局语义记在 DESIGN 第八节 86。
  - `registry.json`: 新增 `buttongroup`(依赖 button);`button`/`input`/`combobox` 的文件清单都带上 `group.go`,
    并已在临时模块里逐组件拷贝编译验证(button / input / combobox / buttongroup 四种闭包均通过)。
  - 2026-10-21 追加修复: **暗色主题下禁用按钮看起来像可用** —— 旧实现只把壳体乘 50%, 文字/图标仍是全色
    (旧结论"文字保持原色"只在白底+白字时成立)。现在按钮文字/图标按宿主 `Card` 对半预混;暗色 outline
    禁用底用 `input/30 × 50%`、destructive 用 `/20 × 50%`, 亮色实心钮白字仍是白色。验收: 暗色探针里
    secondary/outline/primary/destructive 的禁用态与正常/展开态一眼可分;禁用示例是"Generating"。
  - 2026-10-21 demo 修正: "筛选" 之前用 `WithButtonExpanded` 永久展开、却没绑点击事件 —— 点击无效,
    浅底也一直挂着。现改成真实筛选菜单: 点击时 `SetExpanded(true)` + `Redraw(true)`(菜单是阻塞式原生弹窗,
    不立即重绘看不到展开色), 菜单关闭后 `SetExpanded(false)`;展开时的 bg-muted 是 shadcn `aria-expanded`
    的正常表现, 不应一直存在。
  - 2026-10-21 追加: **加载图标原来只是静态 lucide 图标**。新增 Button `WithButtonLoading()` / `SetLoading()`
    (行内前置位置绘制 1s/圈 linear 旋转的 loader;纯图标按钮替换图标;只负责视觉,禁用仍可转);运行时新增
    `xui.Spin(hOwner, active)`(复用每元素动画定时器,按墙钟算相位,`SetAnimationScale(0)` 可冻结截图)与
    `Painter.IconRotated`(旋转走 D2D 渲染变换,不重建几何;GDI 回落也旋转)。demo "Generating" 已改用。
    详见 DESIGN 第八节 87。
  - 2026-10-21 追加: **150% DPI 下按钮的文字/图标/壳体按下位移不同步**(用户主观感受"没一起下沉",
    sm 的 New Branch 一度正常)。60fps 逐帧质心实测: 壳体和文字可能移 2 物理像素、图标只移 1, 且
    **同一 DPI 换一个 y 位置, 文字也可能只移 1** —— 所以第一版"按 round(1×scale) 给图标补偿"是错的,
    会把原本正常的 New Branch 顶过头(用户录屏复现: 文字 +1、图标 +2)。
  - 最终修法: 按下时先用 `XDraw_ConvRect` 量**壳体自身**的实际物理位移 N(1 或 2), 然后让内容统一
    跟随 N: 文字用 `TextF` 的浮点矩形加 `N/scale` 逻辑偏移, 图标用 `Painter.IconRotatedOffset` 加
    N 物理偏移; 壳体保持原整数逻辑位移。四种组合(sm/default × 前导/尾随)逐帧验证壳体、文字、图标
    位移完全一致。详见 DESIGN 第八节 88。
  - demo 基础页新增"按钮组"卡片(横向/文本块/嵌套/纵向/尺寸档/行内图标/展开/胶囊/加载态),菜单触发钮改用
    `WithButtonHasPopup` + `SetExpanded`; `registry.json` 增加 `buttongroup`(依赖 button),README 组件表同步。
    按钮组行末的"…"也接了真实菜单(导出/归档/删除), 标记 `WithButtonHasPopup` —— 弹层触发区按下**不下沉**,
    打开期间只显示展开底色; 组内普通按钮仍照常下沉。
  - 验收: 探针断言组/文本块/分隔条矩形(嵌套组外框 120 = 56+8+56、纵向组 65 = 33+33−1、文本块 32 高、
    sm 文本组高 29(按钮元素高 29, 文本块压到 28));
    亮/暗主题整窗截图 + 4× 放大核对首尾圆角、无缝边框、文本块/分隔条对齐;hover/按压态截图确认组内按钮
    仍整体下沉、背景过渡正常;`go build` / `go vet` / `go test ./...` 通过。

- ✅ **Dialog 补齐文档能力 + AlertDialog**(2026-10-21, 参考 shadcn dialog / alert-dialog 文档):
  - **Dialog**: 标题/描述按面板宽折行(量高口径同 Alert, 见 DESIGN 90/91); 修正无页脚时漏算的下内边距;
    新增 `WithDialogScroll(maxHeight)`(内容区 ScrollArea, 头部/页脚固定, max 0 = 70vh)与 `BindClose`
    (任意控件绑成 DialogClose); 页脚按钮宽度改用 `xui.TextWidth`(旧的 `GetTextShowRect width=0 + CX*2`
    会把英文按钮挤成两行); 无关闭钮/自定义关闭钮均可配。
  - **`components/alertdialog.go`**: 对齐 alert-dialog.tsx(radix-nova) —— default/sm 两尺寸
    (default 桌面 384、sm 320; 头部 default 左对齐 / sm 居中)、media 40×40 图标块(破坏性配色)、
    sm 页脚等宽双列; 无右上角 X、点遮罩不关闭(radix onInteractOutside preventDefault)、ESC 关闭、
    打开时焦点强制 Cancel; `AddCancel` / `AddAction` 点击后关闭, 变体可经 `CancelButton()` 改。
  - **多层模态栈**: 同一窗口叠两层时只有栈顶响应 ESC/Tab/遮罩, z 序按打开顺序抬升, 关闭上层后焦点
    还给下层最近聚焦控件; 最小化还原时只有栈顶抢焦点。demo 反馈页加了「警示对话框」四例 +
    「对话框变体」(无关闭钮 / 嵌套警示 / 滚动内容), registry 新增 alertdialog(依赖 dialog)。
  - 验收: 探针亮/暗双主题逐例截图 —— default 左对齐 + 右对齐按钮、sm 居中 + 等宽双列、media 并排/堆叠、
    destructive 红底图标 + 默认 outline Cancel(有边框)、滚动内容头部/页脚固定且可滚、嵌套 Alert 在 Dialog 之上、
    ESC 第一次只关上层第二次关下层、关闭上层后焦点回到下层按钮、连点两次遮罩不关闭; 真实鼠标从触发钮打开时
    焦点落在 Cancel 且不显示焦点环; 对话框打开时滚轮被遮罩吞掉、页面不滚; `go build/vet/test` 与
    dialog/alertdialog/`add --all` 三种安装闭包编译全部通过。

- ✅ **修复: 对话框页脚带上沿出现深一档的条带**(2026-10-21, 用户截图):
  - 现象: 按钮上方一条 rgb(247,247,247) 横带, 与页脚其余部分(#fafafa)不同色。
  - 根因: 页脚带是**半透明**的 `bg-muted/50`; 旧画法先画整块圆角矩形, 再用方角矩形补上沿
    两个角, 交叠的 radius 高区域被合成两次。与第八节 89 的 Tooltip 箭头是同一类问题。
  - 修法: `onPaint` 改用 `Painter.FillRoundCorners` 一次画出"上平下圆"的页脚带; 实测截图沿
    页脚全高采样统一为 250, 条带消失。Dialog 与 AlertDialog 共用这块绘制, 两处同时修复。

- ✅ **Alert 提示条**(2026-10-21): `components/alert.go` 对齐 shadcn alert.tsx(radix-nova):
  图标(16, 下移 2)+ 标题/描述 + 右上动作槽;`AlertDefault` / `AlertDestructive`(标题/图标 destructive、
  描述 destructive/90);标题/描述随宽度自动折行, 高度按内容自撑, 动作槽可放 Button / Badge。
  折行高度不在 Layout 的 Auto 里自撑, 组件按"元素宽−12"量高、多行 +4, 改高后逐级重排祖先;
  ScrollArea 里要调 LayoutFrame 而不是它的内容区(否则 Alert 宽度被打成 0)。详见 DESIGN 第八节 90。
  Label 新增 `WrappedHeight(width)` 与 `SetColorFunc(fn)`(语义色实时解析)。demo 反馈页新增
  "提示条 / 破坏性·动作"两张卡片(仅标题、仅描述、长文本、动作、Badge);`registry.json` 增加
  `alert`(依赖 label), README 组件表同步。验收: 亮/暗、1200/960/1500 三种宽度, 长文本完整折行无省略号,
  动作贴右上; 运行时切换主题颜色实时跟随; `go test ./components` 通过(alert 纯计算/配色断言)。

- ✅ **Tooltip 淡入/淡出时"倒三角上方多一个正三角"**(2026-10-21, 用户逐帧录屏):
  - 现象: 气泡经过半透明阶段时, 下缘箭头上方浮出一个更深的三角鬼影; 不透明时几乎不可见。
  - 根因: `XEle_SetAlpha` 是**逐图元**混合, 不是整层合成。箭头画的是完整菱形, 再用气泡盖住内侧一半 ——
    半透明时重叠区被混了两次, 被盖住的半个菱形显形(实测 alpha≈0.3 时气泡 178、重叠区 120 灰)。
    这是旧画法固有的, 与窗口残留/擦除无关。
  - 修法(`components/tooltip.go`): 只画露在气泡外的三角形, 底边与气泡边线共线, 箭头与气泡填充零重叠;
    上下两种朝向都改。`SetAnimationScale(20~200)` 放慢到 alpha≈0.5 逐帧截图验证, 鬼影消失、接缝无暗线。
  - 详见 DESIGN 第八节 89。

- ✅ **Calendar / DatePicker 对齐 shadcn 文档能力(2026-10-21, 参 shadcn calendar / date-picker 文档页)**:
  - **Calendar 新能力**(`components/calendar.go`): **范围选择** `WithCalendarRange/SelectedRange/OnRangeSelect` + `SetRange/SelectedRange/RangeMode`(两次点击落区间, 早于起点自动交换, 完整后重开; 中段 bg-accent 色带 + 两端 primary, 起止同日只画一个实心格); **多月并排** `WithCalendarMonths(1~4)`(翻页钮在整块两端, 每月自己的年月下拉, 下拉只改被点的那个月); **ISO 周数列** `WithCalendarWeekNumbers`(取该行的周一算 ISOWeek, 周日开头的行 +1 天); **预订划线** `WithCalendarStrike` + `CalendarStrikeDates`(被划线格不再叠禁用的 50% 变淡 —— shadcn booked = disabled + opacity-100 的 line-through, 半透明线压半透明字实测不可见); **预设** `WithCalendarPresets(CalPreset(label,days,to))`; 页脚**自动换行**(行数多时高度跟着长); `CalendarDisableAfter` / `CalendarDisableBefore` 对称; 尺寸 helper `CalWidthFor(months)` / `CalWidthForWeekNumbers(months)` / `CalHeightForMonths(width,months)`; **宽度被布局拉伸时自动按新宽度重算高度并逐级重排祖先**(见 DESIGN 93)。单选 API 全兼容(hover 键位从 100 起, 页脚/下拉键挪到 1000+, 容纳 4 个月 ×42 格)。
  - **DatePicker 新能力**(`components/datepicker.go`): **范围模式** `WithDatePickerRange` + `WithDatePickerRangeValue` + `Range/SetRange/OnRangeChange`(弹层并排两个月; 起点未落终点时保持打开, 补上终点关闭; 触发区 "起点 - 终点"); **预设** `WithDatePickerPresets`; **年份范围** `WithDatePickerYearRange` / **禁用日期** `WithDatePickerDisabled`; **可输入形态** `WithDatePickerEditable` = InputGroup(文字区原生 Edit + 右侧 ghost 日历钮, Enter/失焦解析回写, ↓ 打开弹层; Edit 宽度随触发区 Size 事件同步, 见 DESIGN 93); `ParseDateText(s)` 解析 2026-10-22 / 2026年10月22日 / 今天/明天/后天/大后天 / N天后 / N周后。范围模式不支持可输入(自动退回普通触发区)。弹层高度含预设页脚的换行高度。
  - **修复: 弹层淡入停在半透明**(用户可见的"透字"弹层): `hoverTick` 里过渡**到位那一帧**不再重绘(active 已 false), 屏幕留在倒数第二帧, 等无关重绘才变实 —— 重绘条件改成 `active || len(applies)>0`(见 DESIGN 92)。60fps 抓帧验证: 弹层出现后 ≤2 帧到全亮、无半透明滞留。
  - **demo**: 表单页第二行新增 4 张卡(日期范围框+预设 / 可输入日期框 / 范围月历(禁用未来) / 周数+预订划线+预设); `registry.json` 无新文件(datepicker 本就带 calendar.go/popup.go)。
  - **不适用**(shadcn 文档里有但 Go/xcgui 侧做不了或无意义): RTL(dir=rtl)、波斯/Jalali 历、timeZone、自然语言解析(chrono-node 无等价物; 常用相对日期已被 `ParseDateText` 覆盖)。已记 DESIGN 第七节。
  - 验收: 亮/暗双主题整卡 + 双月弹层/预设/周数/删除线逐项截图; 交互实测 —— 范围两次点击(第一次保持打开、第二次关闭)、预设"未来 30 天"回写、可输入键入 2026-10-22 回车回写、图标钮打开弹层(年份 1900 起)、ESC/点外部关闭; `go build/vet/test ./...` 通过; calendar/datepicker 纯逻辑单测(范围状态机/ISO 周数/几何基准/ParseDateText/Text)在 `components/calendar_test.go`。
  - **2026-10-21 用户报障两连修 + 一条改判**: ①**点年份无效、点月份弹出年份** —— `headerHit` 的编码(块*2 + 0 年/1 月)被直接当 `calDrop*` 用, `calDropNone=0` 恰好是"年"的编码 → 点年份变成关面板、点月份落到 `calDropYear`; 新增 `calHeadKind(head)` 换算(DESIGN 语义表同条)。②**双月范围出现 3 个"选中"的 10** —— 相邻块的 outside 区按日期判定也会画端点/色带(9 月块拖尾 = 10 月上旬); 改为选中/范围标识只画在本月格上, outside 重复格只画弱化文字(DESIGN 多月并排条目)。③**跨多月范围重开停在起点** —— 曾按报障改成"终点对齐", 后确认上游 `defaultMonth={from}` 本就只认起点(区间比窗口长时终点在窗外、翻页可看), 属预期行为, 已按用户意见改回起点对齐(DESIGN 范围条目注明)。

- ✅ **Card 页脚补齐 + AspectRatio 新组件**(2026-10-22, 参 shadcn card / aspect-ratio 文档):
  - **CardFooter**(`components/card.go`): 从纯绘制元素改成横向布局容器 —— 内层 `Content()` 承担四边内边距(default 16 / sm 12)、子项垂直居中(`items-center`)、`cy=0` 时高度按内容自撑; 新增 `Card.Footer(cy)` 自动匹配卡片尺寸、`Card.TitleSize()`(16 / sm 14) 与 `ContentStack(space)`。demo 的「卡片」页脚改用新形态(文字垂直居中), 并新增一张 sm 卡片验证 12px 内边距与 14px 标题。
  - **`ui.AspectRatio`**(`components/aspectratio.go`): 宽度驱动高度(高 = 宽 / ratio); 尺寸事件只排队, 下一轮把所有待处理比例框的高度/内容尺寸**批量**写回, 再统一框架重排 + 整窗重绘(Auto 高卡片 / ScrollArea 会跟着长); `SetRatio` / `Ratio` / `Content()` / `ContentStack(space)`; `cy>0` 或布局项高度被 Fill/Weight/Fixed 接管时比例不生效(同 CSS 宽高都确定时 aspect-ratio 失效)。单测 `aspectratio_test.go`(几何换算 / 非法比例)。
  - **未做**: Card 的 `overflow-hidden` 与首末图片自动圆角 —— xcgui 没有元素级圆角裁剪 API, 已记 DESIGN 第七节; 需要图片横幅时用 AspectRatio 作卡片的第一个子项、内容自绘圆角。
  - registry 登记 `aspectratio`; demo 基础页新增「比例容器」(16:9 / 1:1 / 9:16)与 sm 卡片; README / DESIGN(技术路线、语义表、映射表、94/95 条)已更新。
  - 验收: `go build/vet/test ./...`; 探针 800→600 宽 + `SetRatio(1)` 几何断言 **784×441 → 584×329 → 584×584**, 内容区与比例框逐次等大; 亮/暗主题截图核对页脚内边距/居中与三种比例, 960×660 最小窗口下三块比例仍完整(Weight 宽会重新分配); 逐组件安装编译见下。
  - **2026-10-22 用户报障: 页脚上方一条 #f7f7f7 色带** —— 页脚"下两角圆角"旧画法是 `FillRound` 整块 + 方角块补上沿两角, 半透明 `bg-muted/50` 在补角区被合成两次(与对话框页脚带同因, DESIGN 第八节 89 同源坑条已补注); 改成 `Painter.FillRoundCorners` 一次画"上平下圆"。验收: 亮/暗主题扫描页脚列, border-t 往下到卡片底边全程单一色值(亮 250 / 暗 31), 无深一档条带。

- ✅ **demo 导航页拆分**(2026-10-22, 部分页内容过长):
  - **基础 → 基础1 / 基础2**: 基础1 = 按钮 / 徽章·分隔线·标签 / 按钮组; 基础2 = 卡片 / 比例容器 / 滚动容器。
  - **表单 → 表单1 / 表单2**: 表单1 = 输入 / 选择控件 / 滑动条 / 下拉框; 表单2 = 日期与时间 / 月历 / 日期范围 / 可输入日期 / 范围月历 / 周数与预订。
  - 页签 **8 个、总宽 640**(每个 80); `XUI_HOME_PAGE` 映射改为 **0..7 = 基础1/基础2/表单1/表单2/导航/反馈/数据/图标**; 页面构建函数拆成 `buildBase1Page/buildBase2Page/buildForm1Page/buildForm2Page`, 页面序号与注释同步。
  - **拆分后暴露并修复的 AspectRatio 问题**: ①隐藏页首次显示时卡片重叠(9:16 比例框画到下一张卡片上) —— 根因是重排后没有重绘被推走的兄弟; 现在批量写高后统一 `XWnd_Redraw`。②首次进入时比例块**逐帧展开**(先 16:9/1:1、再变高、最后 9:16 弹出) —— 根因是每块比例框各自跑一轮延迟布局; 改成**全局批量**(先写完所有高度, 再统一框架重排/整窗重绘), PrintWindow 逐帧抓页签切换首帧即最终布局。③中间一版把 `SetHeight` 放进尺寸事件里导致宽度 335↔0 布局震荡、**点基础2直接卡死**; 最终版不在布局趟里改尺寸, 只调最近的 ScrollArea 框架, 尺寸未变不重排, 切换后 CPU 稳定。见 DESIGN 94。验收: 基础2/表单2 首帧不再重叠/展开, 8 个页签逐页切换正常, 960×660 下比例块仍按宽重算。
  - **隐藏页首次显示后命中区域未刷新**(用户报"点日期框/时间框没反应, 滚一下鼠标滚轮才行"): ScrollView 的命中映射停在旧滚动位置, 画面却是对的; demo 切页显示后延迟 32ms 对页面调一次 `AdjustLayout` + `Redraw` 即可恢复。时间框也从 HStack 挪成卡片内容区的直接子项(嵌套水平容器同样有命中矩形滞后风险)。中途加过一个 `ScrollArea.RefreshHitTest()`(滚动位置往返), 实测页面级重排已够, 不需要额外 API, 已删。见 DESIGN 66。验收: 切到表单2 后不滚轮直接点日期框/时间框, 弹层均能打开。
  - **切页后 Toast 跑到左下角**(用户报): 页签 `show` 里为刷新命中区调了 `XWnd_AdjustLayout`, 窗口级布局把绝对定位的 Toast 卡片当布局项排到左侧; 已移除, 只保留页面级 `AdjustLayout` + `XWnd_Redraw`。见 DESIGN 96。验收: 反馈页右下角弹通知, 切到基础1后仍在右下角。

- ✅ **修复: ComboBox 快速连续选择后"点触发器没反应"**(2026-10-22, 用户报):
  - **现象**: 反复点开下拉框并选不同项, 若干轮之后点触发器不再弹出下拉列表。
  - **根因**: 弹层的 100ms 进场淡入用**整窗 alpha**(弹层窗口被转成 `Window_Transparent_Shaped`)。异型窗的整窗 alpha **逐帧改会概率性冻结**(停在第 2 帧前后的 3/255), 而淡入的 apply 日志显示 255 已经写进去了 —— 弹层其实开着, 只是完全透明, 又正好 item-aligned 盖住触发区, 于是后续点击全被这个透明窗吃掉。与 DESIGN 57 是同一条规律, 69 条早期"每帧生效"的结论是孤立探针得出的误判。
  - **修法**: 删掉 ComboBox 弹层的进场淡入(`fadeInComboPopup`), 弹出回调只做上色与定位(转类型也不再需要)。上游是 `fade-in-0 duration-100`, 属可牺牲的观感; 元素 alpha 路线不可行(弹层白底是窗口自绘, 不是某个元素)。
  - **排查手法(值得复用)**: 用 `EnumWindows`(空标题 + 尺寸阈值)判"弹层在不在", 用 `GetLayeredWindowAttributes` 判"看不看得见", 两者一合就能区分"没弹出"和"弹出了但透明"; 组件侧再挂 `AddEvent_Combobox_Popup_List/Exit_List/Select` 日志对时间戳。合成点击要用**客户端坐标**(窗口枚举给的是屏幕坐标, 差一个 `ClientToScreen` 原点, 混用会把"点不中项"误判成组件 bug)。
  - **验收**: 40 轮复现脚本在修复前 3/40 轮 alpha=3, 修复后 **70 轮"开→立刻选不同项"全部正常**(每轮都读到弹出窗口、无低 alpha、无残留窗); 弹层样式(item-aligned、ring、勾、圆角)截图与修复前一致。见 DESIGN 30/69。

- ✅ **Collapsible 可折叠面板(2026-10-23, 参 shadcn collapsible 文档)**:
  - `components/collapsible.go`: 根容器(竖向流)+ `Content()` / `ContentStack()` + `BindTrigger(*Button)`; `Open/SetOpen/Toggle/OnOpenChange/SetDisabled`; 展开态同步触发按钮的 aria-expanded 视觉(`Button.SetExpanded`), 禁用时触发按钮一起禁用; `WithCollapsibleOpen/Disabled/Duration`。
  - 内容收起时隐藏且不占布局; 展开/收起 200ms 高度过渡走 `xui.Presence`: 展开先 `Auto` 量高 → `Fixed 0` 起步逐帧长高, 每帧从根向上 `AdjustLayout` 并整窗立即重绘, 到位后恢复 `Auto`; 收起动画结束才 `Show(false)`。探针确认 xcgui 会按父矩形裁剪子元素(新增 DESIGN 97), 动画不需要额外遮罩。
  - Button 新增 `WithButtonAlign(ButtonAlignStart/Between)` + `SetAlign`: 整宽触发区文字靠左、尾随图标贴右(对齐 shadcn 示例里的 justify-start/justify-between)。
  - demo 导航页新增「可折叠面板」卡: 订单详情(图标触发区)+ 嵌套文件树; 本地 shadcn `App.tsx` 同步对照卡 + `src/components/ui/collapsible.tsx`(registry 原样); 新增 `XUI_ANIM_SCALE=5` 把动画慢放 5 倍, 便于抓中间帧。
  - **验收**: 订单(图标按钮)/ 文件树(整宽文字触发 + 嵌套)的展开、收起、慢放中间帧逐帧截图; 中间帧内容被内容区矩形裁切, 卡片高度与页面滚动范围同步长高/回缩; 状态行文字完整。`go test ./...`、`go vet`、demo build、本地 shadcn `pnpm build` 通过; registry 加 collapsible 后逐组件安装(`xui add collapsible` → `go build ./ui`)与 `add --all` 均编译通过。

- ✅ **修复: 可滚动对话框"有时候打开就显示滚动条"**(2026-10-23, 用户截图):
  - **现象**: 可滚动对话框打开时, 滚动条有时候一开始就是亮的; 鼠标不动就一直亮, 移出去才淡出。
  - **根因**: 对话框进出场用 `SetSubtreeAlpha` 给整棵子树逐个设 alpha, 把滚动条也一起设成了 1 —— 但滚动条的 alpha 是 `showScrollBarOnHover` 的悬停显隐状态(初始 0, 移入宿主才 1), 被整组淡入覆盖后就常亮了。
  - **修法**: 运行时新增 `xui.SetSubtreeAlphaSkipScrollBars`(遍历跳过 `XC_SCROLLBAR` 子树); 对话框**打开**的初始归零/淡入/最小化还原改用它, **关闭**淡出仍用普通 `SetSubtreeAlpha`(滚动条跟着淡出); `showScrollBarOnHover` 在宿主 `XE_SHOW(false)` 时归零并 `DropTransitions`, `Dialog.Show` 主动 `resetScrollBarHover` 覆盖淡出中途快速重开。见 DESIGN 98。
  - **验收**: 打开时鼠标移开 → 滚动条隐藏; 移入内容区 → 淡入; 滚动条亮着时关闭再打开 → 仍从隐藏开始; 页面切换/最小化恢复不残留亮条。
