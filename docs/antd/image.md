> 台账索引: [ANTD-AUDIT.md](../ANTD-AUDIT.md)

## 二十三、Image

### 23.1 结论

Ant Design Image 值得汲取的是**可预览图片的完整交互语义**: 缩略图(宽高 / alt / 加载占位 / 失败兜底 / 悬停遮罩)、点击打开全屏预览(遮罩 / 关闭 / 缩放 / 旋转 / 翻转 / 拖拽 / 双击复位)、底部工具栏与左右翻页、以及多图 `PreviewGroup` 的计数与切换。本库没有既有组件承担图片预览(Card.Image 是卡片封面槽、Avatar 是圆形头像), 因此**新建 `image` 组件**(`Image` + `ImageGroup`, 文件 `image.go` / `imagepreview.go`)。桌面侧把 antd 的 `src` URL 映射为本地文件 / `image.Image` / 编码字节三种来源, 把全屏 `getContainer` 预览层映射为**覆盖宿主窗口 Body 的窗口内覆盖层**(每窗口懒创建单实例, 会话随每次打开切换), 把 React 自定义节点全部收敛为纯文本 / 固定几何。

实现路线: 缩略图是纯自绘 `widget.Element`(无圆角时直接 `XDraw_ImageEx` + `SetClipRect` 裁切; 有圆角时按物理像素在 CPU 侧渲染带圆角蒙版的位图); 预览层是一个透明 `widget.Element`(常驻宿主窗口、隐藏态 + 150ms `Presence` 淡入淡出), 在 `Paint` 里直接画遮罩 / 图片 / 计数 / 关闭钮 / 左右箭头 / 底部工具栏, 鼠标命中与按钮状态由同一套几何函数计算, 键盘事件在打开时挂到宿主窗口(最新注册, 优先于底层对话框并吞掉全部按键, 关闭时按 id 反注册)。视觉不搬 antd 的 `rgba(0,0,0,0.45)` 遮罩与 `18px` 操作图标原值, 按 shadcn 的深色覆盖层与 `bg-muted / border / primary` 令牌重做。

### 23.2 特性汲取表

| 编号 | 特性 | antd 语义 | 本库处理 | 优先级 | 状态 |
|---|---|---|---|---|---|
| IMG1 | 图片来源与尺寸 `src` / `width` / `height` / `alt` | `src` 为浏览器图片地址; `width` / `height` 设 `<img>` 尺寸(只给一边按比例); `alt` 为替代文本 | 已落地(桌面来源): `WithImageSrc(path)`(本地 png / jpeg / gif 文件) / `WithImageData(image.Image)` / `WithImageBytes([]byte)`; 构造参数 `cx` / `cy` 为宽高(逻辑像素, 传 0 = 按图片比例自动推导; 只给宽则高度随宽度等比、父级拉伸宽度时高度跟着变; 都无图时 160×100 默认框); `WithImageAlt(s)` / `SetAlt`: 空态 / 失败态显示 alt(或默认"暂无图片" / "图片加载失败"), 正常显示时不画字; URL 抓取不搬(见 IMG15) | P0 | 已落地 |
| IMG2 | 适配与圆角 | `<img>` 受父级 `object-fit` / 圆角 CSS 控制 | 已落地: `WithImageFit(ImageFitContain / Cover / Fill)`(默认 Contain; Cover 用 `SetClipRect` 裁切, Fill 拉伸); `WithImageRadius(r)` / `SetRadius` 由 CPU 侧按物理像素生成带圆角蒙版位图(高 DPI 边缘平滑, 三种 Fit 都生效); `WithImageBackdrop(fn)` / `SetBackdrop` 指定留白 / 圆角外缘 / 占位面板的宿主底色(默认 `Background`) | P0 | 已落地 |
| IMG3 | 加载占位 `placeholder` | `{ progress: true }` 渐变动画; `{ progress: { percent } }` 百分比进度; 或任意 ReactNode | 已落地(手动加载态): `WithImagePlaceholder(PlaceholderNone / Skeleton / Spinner / Progress)` + `SetLoading(true)` / `SetLoading(false)` + `SetProgress(0~100)`(桌面包地图同步解码, 由调用方在异步准备期间维持 loading); Skeleton = `Muted` 脉冲块(`xui.Pulse`), Spinner = 脉冲块 + 旋转加载图标(`xui.Spin`, 对应 progress:true), Progress = 脉冲块 + 居中百分比 + 底部进度条; 离开加载态 / 换图 / 销毁时显式停表; 自定义 ReactNode 不搬(见 IMG14) | P0 | 已落地 |
| IMG4 | 容错 `fallback` / `onError` | 加载失败显示 fallback URL(也能是默认失败图标); `onError` 回调 | 已落地: `WithImageFallback(path)` 加载失败时尝试兜底本地文件(成功按当前 Fit 显示, 失败画内置失败面板); 内置失败面板 = `Muted` 底 + 居中 `ImageOff` 图标 + alt / "图片加载失败"; 无图空态 = `Image` 图标 + alt / "暂无图片"; `OnError(func(error))` / `OnLoad(func())`(注册时若已处该状态立即回调一次, 换图见 IMG12) | P0 | 已落地 |
| IMG5 | 点击预览与悬停罩 | 默认 `preview` 为 true, 悬停出现半透明遮罩 + 眼睛图标, 点击打开预览; `preview=false` 禁用; `preview.src` 自定义预览图 | 已落地: 默认可预览, `WithImagePreview(false)` / `SetPreviewEnabled(false)` 关闭(同步去掉手型光标与悬停罩); 加载成功且非加载态时点击(`LButtonUp`)打开预览; 悬停 `xui.Hover` 过渡出半透明黑罩 + 居中 `Eye` 图标; `WithImagePreviewSrc / WithImagePreviewData / WithImagePreviewBytes`(及 `SetPreviewSrc / SetPreviewImageData / SetPreviewBytes`)自定义预览图, 加载失败回落原图; 失败 / 仅兜底图 / 加载态不响应预览 | P0 | 已落地 |
| IMG6 | 预览遮罩、开合与模态 | 全视口遮罩(默认可点关闭; `mask` 可为 boolean 或 `{ enabled, blur, closable }`); `open` 受控 / `onOpenChange`; ESC 关闭; 进场淡入 | 已落地: 覆盖宿主窗口 Body(让开阴影带)的半透明黑遮罩, 默认不透明度 0.85, `WithImagePreviewMask(on)` / `WithImagePreviewMaskAlpha(0~1)` / `WithImagePreviewMaskClosable(on)` / `WithImagePreviewCloseOnEsc(on)`; 点击图片外遮罩、右上角 ×、ESC 关闭; `OpenPreview()` / `ClosePreview()` / `IsPreviewOpen()` 与 `OnOpenChange(func(bool))`; 150ms `Presence` 整层淡入淡出; 打开时暂存并清空窗口焦点、关闭后还原; 键盘钩子打开时注册 / 关闭时注销且吞掉全部按键(压在底层对话框之上); 窗口尺寸变化重排、最小化挂起 / 还原恢复(同 Dialog 的异型窗规避); 遮罩 blur 不搬(见 IMG15) | P0 | 已落地 |
| IMG7 | 缩放 `minScale` / `maxScale` / `scaleStep` / `wheel` | 默认 1~50 倍, 每步倍率 `1 + scaleStep`(默认 0.5); 滚轮缩放(6.6.0 `wheel`); 工具栏放大 / 缩小; 双击缩放 / 复位 | 已落地: 默认 1~50 / 0.5, `WithImagePreviewMinScale / MaxScale / ScaleStep` / `WithImagePreviewWheel(on)`; 工具栏放大 / 缩小钮(达上下限禁用并变暗, 25% 白), 键盘 `+`/`-`(主键盘与小键盘), 滚轮按每 120 格 ×/÷1.1(以光标为锚点, 关闭后仍吃掉滚轮不穿透); 放大 / 缩小以视口中心或光标为锚点并夹紧平移; 双击: 默认变换时按 `1+scaleStep` 放大到指针位置, 已有变换时复位; 达到 minScale 时平移自动归零 | P0 | 已落地 |
| IMG8 | 拖拽平移 `movable` | `movable` 默认 true: 按住图片即可拖动(预览层跟随鼠标移动), 松开按边界收拢 / 回弹 | 已落地: `WithImagePreviewMovable(on)`(默认 true); **任意倍率**按住图片都可拖(不再要求先放大到超出视口, `scale=1` 的小图也能在视口留白内移动并停留; 关闭 movable 后按住图片既不拖也不关遮罩); 按下即捕获鼠标, 移动超过 2px 进入拖拽, 拖出窗口外仍跟手; 位移实时夹在每轴 `|显示尺寸 − 视口|/2` 内(图片更大时 = 溢出量, 边缘不露出空白; 图片更小时 = 两侧留白量, 始终完整留在视口内; 夹紧代替 antd 的 dragRebound 回弹, 见 IMG15); 悬停图片为手型光标, 拖拽中每次实际移动触发 `move` 动作 | P0 | 已落地 |
| IMG9 | 旋转与翻转 | 工具栏 rotateLeft / rotateRight / flipX / flipY; 预览 transform 状态保留; 复位 | 已落地: 左右旋转 90°(归一化 0/90/180/270, 旋转后平移归零, 保持当前缩放), 水平 / 垂直翻转(屏幕轴向); 旋转 / 翻转变化时由源图 NRGBA 重新生成变换位图(纯像素搬移, 无插值损失); `ImageTransform` 的 `Rotate` 用角度, `FlipX` / `FlipY` 布尔; 工具栏常驻 7 个动作含复位钮(不随变换增删, 位置固定), 复位于缩放 / 旋转 / 翻转 / 平移任一非默认时可用、默认态禁用变暗, 复位回 `Scale=1`(夹在 min~max) / 其余归零 | P0 | 已落地 |
| IMG10 | 工具栏与 `onTransform` | 底部工具栏默认 6 个操作(flipY / flipX / rotateLeft / rotateRight / zoomOut / zoomIn) + 变换后的复位; `onTransform({transform, action})` 的 `TransformAction` 枚举 | 已落地: 底部居中胶囊工具栏(32 见方按钮, 悬停白 14% 底, 图标白 65% / 悬停 95% / 禁用 25%), 顺序 flipY / flipX / rotateLeft / rotateRight / zoomOut / zoomIn / reset(复位钮常驻, 无变换时禁用变暗, 避免按钮位置跳变); `ImageTransformAction` 与 antd 同名动作: `flipY / flipX / rotateLeft / rotateRight / zoomOut / zoomIn / reset / close / prev / next / wheel / doubleClick / move`; `OnTransform(func(ImageTransform, ImageTransformAction))` 在每次变换及关闭 / 切换时回调(切换后的复位态随 prev / next 上报, 关闭时上报当前变换 + close); 关闭后不再接收 | P1 | 已落地 |
| IMG11 | 多图预览组 `PreviewGroup` | 上下文包裹多张 Image; `items` 直接给图片数组; 左右切换箭头 / ←→ / 计数; `current` / `onChange(current, prevCurrent)` / `onOpenChange(open, {current})` / `onTransform` | 已落地(显式登记替代 React 上下文): `NewImageGroup(opts ...ImagePreviewOption)` + `WithImageGroup(g)` / `Image.SetGroup(g)`; 点击组内任意可预览图片打开组预览(只纳入已加载且允许预览的图, 保留原组下标); 左上角"当前 / 总数", 两侧圆形箭头(首尾禁用), 键盘 ←/→; 组配置与单图共用 `WithImagePreviewXxx` 选项, 单图 `WithImagePreviewOptions` 覆盖、`WithImagePreview(false)` 退出; `Count() / Images() / Current()`(关闭时 -1) / `IsOpen() / Preview(index) / Close() / Next() / Prev()`; `OnChange(func(current, prev int))` / `OnOpenChange(func(open bool, current int))` / `OnTransform(...)`; 图片销毁自动移出组, 正在预览的图销毁则关闭预览 | P1 | 已落地 |
| IMG12 | 运行时更新 | 改 `src` / `preview` 等 props 重渲染 | 已落地: `SetSrc / SetImageData / SetBytes / Clear`(重解码并触发 OnLoad / OnError, 清空不报错; 按新图比例重算自动宽高并重排祖先); `SetAlt / SetFit / SetPlaceholder / SetFallback / SetLoading / SetProgress / SetRadius / SetBackdrop / SetPreviewEnabled / SetPreviewSrc / SetPreviewImageData / SetPreviewBytes / SetGroup`; 读取 `Src / Loaded / Err / ImageSize / Loading / Progress / Radius / PreviewEnabled / Group`; `SetLoadingProgress(percent)` 组合入口 | P1 | 已落地 |
| IMG13 | 样式钩子与 Semantic DOM | `classNames` / `styles`(root / image / cover / popup.*)、`prefixCls`、`rootClassName`、DOM 属性、`<img>` 其他属性 | 不做: 外观走主题令牌与固定几何, 无组件级样式钩子; 预览层是窗口内覆盖层, 没有 DOM / 语义节点; 需要改视觉用 `WithImageRadius` / `WithImageBackdrop` / 预览遮罩与缩放选项 | P2 | 不做 |
| IMG14 | ReactNode 自定义内容 | `placeholder` 自定义节点、`imageRender` / `actionsRender` / `toolbarRender`、`closeIcon` ReactNode、`preview.cover` ReactNode / CoverConfig 位置、`cover` 等 | 不做: 占位固定为 4 种形态, 工具栏固定 6+1 个动作与 lucide 图标, 关闭钮固定 `X`, 悬停罩固定居中眼睛; `countRender` 不开放, 计数固定 `current+1 / total`; 需要完全自定义内容时用现有控件自行组合预览 | P2 | 不做 |
| IMG15 | 浏览器 / 已移除能力 | 远程 URL 抓取与跨域、`getContainer` 挂载节点、`mask.blur` 背景模糊、触摸双指缩放 / `touchZoom`、`dragRebound` 回弹动效、`forceRender` / `destroyOnClose`、`visible` / `onVisibleChange` / `toolbarRender` 旧别名、RTL | 不做: 桌面图片来源为本地文件 / 已解码图 / 字节(远端由调用方下载后传入); 预览层固定覆盖宿主窗口 Body, 不做跨窗口 / 指定容器挂载; xcgui 无原生背景模糊, 预览层不做模糊(不搬)也不做快照模糊(会与拖拽 / 缩放打架); 无触摸手势, 滚轮缩放与鼠标拖拽已覆盖桌面; 拖拽直接夹紧不回弹; `forceRender / destroyOnClose` 因无常驻 React 子树而无需对应; 旧别名统一用新名字替代; 无 RTL 语义 | P2 | 不做 |

### 23.3 不搬

- **antd 视觉与 token**: `rgba(0,0,0,0.45)` 遮罩、`rgba(255,255,255,0.65/0.25/0.85)` 操作图标色、`fontSize: 14` 计数样式、`box-shadow: 0 6px 16px rgba(0,0,0,0.08)` 面板投影、`duration: 0.3s` 进出场 —— 改为固定深色遮罩(默认 85% 黑) + 白色图标(65% / 悬停 95% / 禁用 25% 白) + 底部深色胶囊 + 150ms 淡入淡出; 缩略图与占位 / 失败面板的颜色全部取当前主题的 `Muted / MutedForeground / Border / Primary / Background` 令牌。
- **图片 URL**: antd 的 `src` / `fallback` / `preview.src` 是浏览器 URL; 桌面版只接受本地文件路径、已解码 `image.Image`、编码字节(支持标准库内置的 png / jpeg / gif), 远端图请由调用方下载/解码后传入。
- **浏览器级加载进度**: 网页图片加载由浏览器驱动, 进度与占位自动出现; 桌面本地文件同步解码, 因此加载态由调用方用 `SetLoading(true)` 维持、`SetProgress` 更新(或用 `SetLoadingProgress`), 加载完成 / 失败后自动退出。
- **遮罩模糊与自定义遮罩**: `mask: { blur: true }` 依赖 CSS `backdrop-filter`, xcgui 没有可用实现; 也不做对话框那套"静态抓屏快照模糊"(预览层内容会拖拽 / 缩放, 快照无法跟随), `mask` 只保留 boolean 语义 + 可配不透明度。
- **自定义节点**: `placeholder` 自定义 ReactNode、`imageRender`、`actionsRender` / `toolbarRender`、`closeIcon`、`cover` / `CoverConfig` 位置、`countRender` 全部收敛为固定形态; 工具栏动作与图标、悬停罩位置固定; 需要复杂预览内容请另行组合控件。
- **触摸手势**: 双指缩放 `touchZoom`、触摸旋转 / 惯性滑动不做; 桌面只有鼠标滚轮缩放与左键拖拽平移。
- **拖拽回弹动效**: antd 可在边界外拖出后松手回弹(`dragRebound`); 本实现拖动中直接夹紧在边界内, 不产生回弹过渡, 也不发 `dragRebound` 动作。
- **`getContainer` / 跨窗口挂载**: 预览层固定挂在图片所在宿主窗口的 Body 上, 覆盖当前窗口内容(含自绘标题栏); 不把预览挂到别的窗口 / 元素 / `body`。
- **样式钩子与 DOM**: `classNames / styles / rootClassName / prefixCls`、Semantic DOM(`popup.root / popup.mask / popup.body / popup.footer / popup.actions / popup.close` 等)、`<img>` 的 `crossOrigin / referrerPolicy / decoding` 等其他属性不搬。
- **已移除 / 旧别名属性**: `forceRender`、`destroyOnClose`、`visible` / `onVisibleChange`、`toolbarRender`、`maskClassName`、`rootClassName` 作为 `PreviewType` 字段使用 —— 组件没有常驻 React 子树, 开合统一用 `OpenPreview / ClosePreview / OnOpenChange`; 样式相关字段不搬。
- **React 受控 `open`**: antd 的 `preview.open` 是受控属性; 本库由组件持有预览状态, 程序化打开 / 关闭走 `OpenPreview / ClosePreview`(或组 `Preview / Close`), 状态变化走 `OnOpenChange`。
- **RTL / 移动端**: 无方向性布局与移动端断点语义。

### 23.4 shadcn 映射

shadcn 没有 image / lightbox 组件(现有 `Avatar` 是圆形头像、`Card.Image` 是卡片封面槽)。缩略图按 shadcn 的表单与媒体口径组合, 预览层按 shadcn 的弹层覆盖层口径自绘(不带 shadcn 组件依赖):

```
缩略图                                   悬停(可预览时)              占位 / 失败
┌──────────────────────┐                ┌──────────────────────┐   ┌──────────────────────┐
│   图片(Contain/Cover) │  ← 圆角/适配   │░░░░░░░░░░░░░░░░░░░░░░│   │   bg-muted 面板       │
│                      │                │         ◉ Eye        │   │      ◉ ImageOff      │
└──────────────────────┘                └──────────────────────┘   │    图片加载失败 / alt  │
                                                                  └──────────────────────┘

预览层(覆盖宿主窗口 Body)
┌──────────────────────────────────────────────────────────────┐
│ ███ 1 / 3 ███████████████████████████████████████████  [ × ] │  左上是组计数 · 右上是关闭钮
│ ████████████████████████████████████████████████████████████ │
│ ████ [‹] ██████████┌──────────────────┐██████████ [›] ███████ │  左右是组切换箭头(首尾禁用)
│ ████████████████████│   居中图片(适配) │█████████████████████ │  Ctrl / 滚轮锚点缩放 · 拖拽平移
│ ████████████████████└──────────────────┘█████████████████████ │
│ ██████████████████╭──────────────────────────╮███████████████ │
│ ██████████████████│ 翻转V 翻转H 旋转L 旋转R 缩小 放大 [复位]│████ │  底部胶囊工具栏(32 见方按钮)
└──────────────────────────────────────────────────────────────┘
```

| 部位 | 规格 |
|---|---|
| 缩略图载体 | 纯自绘 `widget.Element`, 构造尺寸 = `cx` / `cy`(0 按图片比例自动推导; 无图 160×100); `LayoutItem` 宽高 Fixed; 只设 `EnableBkTransparent` / 关焦点框, 不接收键盘焦点、不进 Tab 链; 鼠标悬停 / 离开事件维护悬停罩 |
| 缩略图绘制 | 先铺 `backdrop`(`Background` 或 `WithImageBackdrop` 自定义, 圆角时 `FillRound` 让外角透明); 成功加载时: 无圆角 = `XDraw_ImageEx`(Contain 等比完整居中 / Cover 按 `max` 比例居中且 `SetClipRect` 裁到元素矩形 / Fill 直接拉伸); 有圆角 = CPU 侧按物理像素(宽高 × DPI/96)双线性采样生成带圆角蒙版的位图缓存, 尺寸 / Fit / 圆角 / 源图变化时重建; 加载态 = 占位面板; 失败 / 空态 = `Muted` 底 + 居中 24 图标 + 13px 文案 |
| 占位形态 | `Skeleton` = `Muted` 与底色按 `0.75+0.25cos` 脉冲(2s/圈, `xui.Pulse`); `Spinner` = `Muted` 底 + 居中 24 的 `LoaderCircle` 持续旋转(1s/圈, `xui.Spin`); `Progress` = `Muted` 底 + 居中粗体百分比(如 `65%`) + 底部左右 16、距底 16、高 4 的轨道(`Border`)与填充(`Primary`, 宽 = 轨道宽 × 进度%); 停加载 / 换图 / 销毁显式停表 |
| 空态 / 失败面板 | `Muted` 填充 + 居中 24 图标(`ImageOff` 失败 / `Image` 空态) + 下方 13px 文案; 文案取 `alt`(空串回落 "图片加载失败" / "暂无图片"); 高度 < 44 时只画图标; 失败但有兜底图时显示兜底图(不画面板、不可预览) |
| 悬停罩 | 仅可预览且已加载且非加载态: `xui.Hover` 过渡, 半透明黑(最大 alpha 110)+ 居中 `Eye` 图标(边长 = 元素短边 28%, 夹在 20~40; 白色按过渡值衰减); 手型光标仅在可预览时设置 |
| 预览覆盖层 | 每宿主窗口懒创建单实例(挂在窗口上的透明 `Element`, 覆盖 Body 区、让开阴影带); 隐藏态常驻; 打开时抬到最顶层 + 150ms 淡入 + 注册窗口键盘钩子; 关闭时注销钩子、淡出完成后隐藏并清空会话位图; 窗口尺寸变化时重排; 最小化挂起 / 还原恢复; 主题切换时整窗重绘 |
| 预览遮罩与布局 | 遮罩 = 固定黑(默认 alpha 0.85, 可关 / 可调); 关闭钮 / 左右箭头为 44 见方圆形热区, 距左右 16、顶 40(让开 30 高的自绘标题栏)、箭头垂直居中; 左上计数 `current+1 / total`(14px 粗体白 92%)在距左 16、距顶 38 处; 适配区左右各让 48、顶让 88、底让 88 给计数与工具栏; scale=1 时小图不放大(1:1), 大图等比缩小到适配区 |
| 预览图片与变换 | 源像素 = 自定义预览图(若配置且可解码)否则主图; 旋转 / 翻转变化时由 NRGBA 源图按四分之一圈 + 屏幕轴向翻转重生成 xcgui 位图; 显示矩形 = 适配尺寸 × `Scale`, 中心 = 视口中心 + `(X,Y)`; 缩放锚点公式 `C' = P + f·(C−P)`(f = 新旧缩放比), 平移夹在每轴 `|显示尺寸−视口|/2` 内(图片更大时为溢出量, 更小时为视口留白量, `scale=1` 也能拖动); 每帧以 `XDraw_ImageEx` 把变换位图绘制到显示矩形 |
| 底部工具栏 | 居中深色胶囊(高 44、按钮 32 见方、间距 4、左右内距 8、距底 20, 背景黑 78% + 1px 白 10% 描边); 动作顺序 `flipY / flipX / rotateLeft / rotateRight / zoomOut / zoomIn`, `reset` 常驻(无任何变换时禁用, 见 `hitEnabled`); 图标 18px 白色, 默认 alpha 166 / 悬停 242 + 圆角 16 白 13% 底 / 禁用 64; 缩小在 minScale 禁用、放大在 maxScale 禁用、复位在默认变换下禁用 |
| 切换箭头 | 仅组内图片数 > 1 时出现: 首张禁用左箭头、末张禁用右箭头(不回绕); 可用时黑 51% 圆底 + 白 84% 图标, 悬停白 21% 底, 禁用黑 27% 底 + 白 31% 图标; 点击 / ←→ 切换后重置变换并触发 `onChange(current, prev)` 与 `onTransform(..., prev/next)` |
| 预览关闭 | 右上 ×、点击图片外遮罩(`MaskClosable`, 默认开)、ESC(`CloseOnEsc`, 默认开)均走同一关闭路径: 逻辑立即关闭(注销键盘钩子、归还焦点、触发 `onTransform(close)` 与 `onOpenChange(false)`, 组复位 `open=false / current=-1`), 视觉 150ms 淡出后隐藏并释放位图; 关闭回调里可再次打开 |
| 回调 | 单图: `OnLoad / OnError / OnOpenChange(func(bool)) / OnTransform(func(ImageTransform, ImageTransformAction))`; 组: `OnChange(func(current, prev int)) / OnOpenChange(func(open bool, current int)) / OnTransform(...)`; 程序化 `Set*` 不触发加载回调以外的交互回调; 组切换时旧图 `previewOpen` 置 false、新图置 true |

### 23.5 建议 API

```go
// image.go + imagepreview.go(随 image 下发, 另带 group.go / cursor.go 共享助手)
type ImageFit int
const (
    ImageFitContain ImageFit = iota // 完整显示(默认)
    ImageFitCover                   // 铺满裁切
    ImageFitFill                    // 拉伸铺满
)

type ImagePlaceholder int
const (
    ImagePlaceholderNone ImagePlaceholder = iota
    ImagePlaceholderSkeleton
    ImagePlaceholderSpinner
    ImagePlaceholderProgress
)

type ImageTransform struct {
    X, Y   float64
    Rotate float64 // 度, 顺时针 0/90/180/270
    Scale  float64
    FlipX  bool
    FlipY  bool
}

type ImageTransformAction int
const (
    ImageActionFlipY ImageTransformAction = iota
    ImageActionFlipX
    ImageActionRotateLeft
    ImageActionRotateRight
    ImageActionZoomOut
    ImageActionZoomIn
    ImageActionReset
    ImageActionClose
    ImageActionPrev
    ImageActionNext
    ImageActionWheel
    ImageActionDoubleClick
    ImageActionMove
)
func (a ImageTransformAction) String() string

// 预览配置(单图 WithImagePreviewOptions 与 NewImageGroup 共用)
type ImagePreviewOption func(*imagePreviewConfig)
func WithImagePreviewMinScale(v float64) ImagePreviewOption     // 默认 1
func WithImagePreviewMaxScale(v float64) ImagePreviewOption     // 默认 50
func WithImagePreviewScaleStep(v float64) ImagePreviewOption    // 默认 0.5(每步倍率 1+step)
func WithImagePreviewMovable(on bool) ImagePreviewOption        // 默认 true
func WithImagePreviewWheel(on bool) ImagePreviewOption          // 默认 true
func WithImagePreviewMask(on bool) ImagePreviewOption           // 默认 true
func WithImagePreviewMaskAlpha(a float64) ImagePreviewOption    // 默认 0.85
func WithImagePreviewMaskClosable(on bool) ImagePreviewOption   // 默认 true
func WithImagePreviewCloseOnEsc(on bool) ImagePreviewOption     // 默认 true

type ImageOption func(*Image)
func WithImageSrc(path string) ImageOption
func WithImageData(img image.Image) ImageOption
func WithImageBytes(data []byte) ImageOption
func WithImageAlt(s string) ImageOption
func WithImageFit(f ImageFit) ImageOption
func WithImagePlaceholder(p ImagePlaceholder) ImageOption
func WithImageFallback(path string) ImageOption
func WithImagePreview(enabled bool) ImageOption
func WithImagePreviewSrc(path string) ImageOption
func WithImagePreviewData(img image.Image) ImageOption
func WithImagePreviewBytes(data []byte) ImageOption
func WithImagePreviewOptions(opts ...ImagePreviewOption) ImageOption
func WithImageRadius(r int32) ImageOption
func WithImageBackdrop(fn func(*xui.Theme) xui.Color) ImageOption
func WithImageGroup(g *ImageGroup) ImageOption

func NewImage(x, y, cx, cy int32, hParent int, opts ...ImageOption) *Image

Image:
  SetSrc(path string) / SetImageData(img image.Image) / SetBytes(data []byte) / Clear()
  Src() string / Loaded() bool / Err() error / ImageSize() (w, h int32)
  SetAlt(s string) / Alt() string
  SetFit(f ImageFit) / Fit() ImageFit
  SetPlaceholder(p ImagePlaceholder) / Placeholder() ImagePlaceholder
  SetFallback(path string)
  SetLoading(on bool) / Loading() bool / SetProgress(percent float64) / Progress() float64
  SetLoadingProgress(percent float64)
  SetRadius(r int32) / Radius() int32 / SetBackdrop(fn func(*xui.Theme) xui.Color)
  SetPreviewEnabled(on bool) / PreviewEnabled() bool
  SetPreviewSrc(path string) / SetPreviewImageData(img image.Image) / SetPreviewBytes(data []byte)
  SetGroup(g *ImageGroup) / Group() *ImageGroup
  OpenPreview() / ClosePreview() / IsPreviewOpen() bool
  OnLoad(fn func()) / OnError(fn func(error)) / OnOpenChange(fn func(bool))
  OnTransform(fn func(ImageTransform, ImageTransformAction))

// 预览组(无布局载体)
func NewImageGroup(opts ...ImagePreviewOption) *ImageGroup
ImageGroup:
  Count() int / Images() []*Image / Current() int / IsOpen() bool
  Preview(index int) / Close() / Next() / Prev()
  OnChange(fn func(current, prev int)) / OnOpenChange(fn func(open bool, current int))
  OnTransform(fn func(ImageTransform, ImageTransformAction))
```

### 23.6 交互与键盘

- **打开**: 点击可预览的缩略图(`LButtonUp`); 打开时暂存并清空窗口焦点, 在宿主窗口注册新的 `KeyDown` 回调(倒序执行, 保证压过已经打开的 Dialog 与全局 Tab 钩子), **预览打开期间吞掉全部按键**; 关闭时按回调 id 从 `xc.WndEventBus` 移除并还原之前的焦点。
- **快捷键**: `Esc` 关闭(可配); `←` / `→` 组内上一张 / 下一张(到边界停住); `+` / `=` 与小键盘 `+` 放大; `-` 与小键盘 `-` 缩小; `0` 与小键盘 `0` 复位。
- **缩放**: 工具栏 / 键盘以视口中心为锚点, 滚轮与双击以指针为锚点; 滚轮每 120 单位倍率 ×1.1; 范围夹在 `[minScale, maxScale]`, 达边界时按钮禁用且不重复回调; 缩小到 `minScale` 时平移自动归零。
- **双击**: 图片区域内双击, 当前有任何非默认变换(缩放 / 旋转 / 翻转 / 平移)则复位, 否则按 `1 + scaleStep` 放大到双击位置; 双击遮罩不触发; xcgui 对双击的第二次按下只发 `LButtonDBClick`(不再发 `LButtonDown`), 因此落在工具栏 / 箭头 / 关闭钮上的双击按第二次点击处理(同一次动作再执行一次), 保证快速连点每一步都生效。
- **拖拽**: `movable` 开启时任意倍率按住图片都可拖(含 `scale=1` 小图, 可在视口留白内移动并停留; 否则点击图片无动作); 按下图片即捕获鼠标, 移动超过 2px 进入拖拽, 实时按每轴 `(显示尺寸 − 视口) 的绝对值 / 2` 夹紧(更大时夹溢出量, 更小时夹视口内留白); 拖出窗口或松开左键由 `MK_LBUTTON` 位兜底收尾; 拖拽中不触发悬停高亮; 悬停可拖拽的图片显示手型光标。
- **遮罩点击**: 按下时命中图片 / 控制钮以外区域才记遮罩按压, 抬起时仍在遮罩上且 `MaskClosable` 才关闭; 按下在工具栏空白处不关闭。
- **切换与回调顺序**: 组内切换先更新新图预览位图与变换复位, 再触发组 `OnChange(current, prev)`, 再触发组 / 单图 `OnTransform(..., prev|next)`; 关闭时先复位组开关 / 当前索引并归还焦点, 再触发 `OnTransform(..., close)` 与 `OnOpenChange(false)`。
- **模态行为**: 覆盖层铺满 Body 并拦截下层鼠标 / 滚轮; 不自动创建独立窗口; 窗口最小化时隐藏覆盖层、还原后用无动画路径重新显示; 预览打开的窗口被销毁时静默清理会话与组状态, 不回调(窗口正在销毁)。
- **悬停与光标**: 缩略图悬停时眼睛罩走 `xui.Hover`(150ms 过渡); 预览层控制钮悬停显示白底高亮, 指针只在可用的控制钮 / 拖拽时为手型, 其余为系统箭头。

### 23.7 落地批次

1. **批次 A(缩略图核心)**: 三种来源解码与 fallback / alt 空态 / 失败态; 尺寸自动推导与 `autoH` 随宽度回写; Contain / Cover / Fill; 圆角 CPU 位图; 占位 4 形态与 loading / progress; `OnLoad` / `OnError` 与全部运行时 `Set*`. → 已完成
2. **批次 B(预览层)**: 宿主窗口懒创建单实例覆盖层、遮罩 / 淡入淡出 / 键盘钩子 / 焦点暂存 / 尺寸与最小化恢复; 缩放(按钮 / 键盘 / 滚轮 / 双击)、旋转 / 翻转 / 复位、拖拽夹紧; 工具栏与全部 `ImageTransformAction` 回调. → 已完成
3. **批次 C(多图组与配置)**: `ImageGroup` 登记 / 切换 / 计数 / 左右箭头 / `OnChange / OnOpenChange / OnTransform`、单图覆盖组配置、程序化 `Preview / Close / Next / Prev`、图片销毁自动移出并关预览. → 已完成
4. **批次 D(演示与验收)**: demo 基础2 新增「图片(Image)」卡(尺寸 / 适配 / 占位与失败 / 预览组与自定义预览图 / 单图选项 / 运行时换图与开关预览); 单测与临时项目安装编译验收. → 已完成
5. **不搬**: IMG13 / IMG14 / IMG15 与 23.3 其余项。

### 23.8 实现前探针验证

- **纯逻辑单测**(`components/image_test.go`): `TestImagePreviewFitSize`(小图不放大 / 大图按适配区缩小 / 竖图受高度限制 / 零尺寸); `TestImagePreviewDisplayRectAndPan`(居中 / 2x 显示矩形 / 视口留白内可拖与越界夹紧); `TestImagePreviewScaleAbout`(中心缩放 / 光标锚点公式 / 上下限不变); `TestImagePreviewTransformActions`(动作名 / 工具栏固定 6+1 个按钮 / 末项复位); `TestImagePreviewConfigOptions`(默认值与全部选项 / 夹紧 / resetScale); `TestImageOptionsAndGroup`(选项字段 / 单图覆盖组配置 / nil 保护); `TestImageRoundCoverage`(直角 / 圆角 / 抗锯齿); `TestImageRenderBitmapFit`(Fill / Contain / Cover / 圆角 / nil 源图位图); `TestImageRotateFlipPixels`(90 / 180 / 270 像素映射、水平 / 垂直翻转、旋转 + 翻转组合); `TestImagePreviewToolbarLayout`(胶囊与按钮矩形 / 7 动作加宽); `TestImagePreviewHitGeometry`(关闭钮 / 箭头禁用 / 工具栏按钮可用性 / 复位默认禁用·变换后可用 / scale=1 可拖与 movable=false 禁用 / 图片命中 / 单图无箭头); `TestImagePreviewOrientationKey`(旋转归一化与翻转位).
- **实机(demo 基础2, 150% DPI, 亮色)**: 缩略图只给宽 / 只给高 / 圆角显示正常; 失败面板图标与"图片加载失败"文案分层清晰; Spinner 旋转 / Progress 65% 进度条 / Skeleton 脉冲 / 失败兜底四种态可见; 点击预览组打开 1/3, 左右箭头与 `→` 键切换到 3/3(计数 / 箭头禁用态 / 状态标签 / `OnChange` 同步); 工具栏放大 / 旋转后按钮位置保持不动(复位钮常驻, 默认禁用、变换后可用)、旋转 + 翻转后图形方向正确、默认倍率下拖动小图可在视口内移动停留、放大后拖拽跟手且无残影、工具栏快速连点每一步都生效; ESC 关闭并还原页面焦点; 程序化「程序打开第 2 张 / 关闭组预览」与单图预览关闭 / 返回页面正常.
- **回归**: `go test ./...` / `go vet ./...` / `go build ./...` 全绿; 临时项目单装 `image` 与 `add --all` 后 `go build ./ui` 通过.

### 23.9 验收要点

- IMG1–IMG12 全部落地项按 23.8 核验通过; IMG13–IMG15 不搬项没有以别名或隐藏字段偷偷存在。
- 缩略图: 来源三种都能显示, 失败 / 空态 / 占位文案与图标不重叠; 单边尺寸按比例推导, 运行时换图按新比例重算自动尺寸且不破坏容器布局; 圆角在亮暗主题、不同尺寸与三种 Fit 下边缘平滑; 不接收键盘焦点、点击只在可预览且已加载时生效.
- 预览层: 覆盖 Body(不压阴影带)、拦截鼠标 / 滚轮、键盘优先于底层对话框并在关闭后注销; 遮罩 / 关闭钮 / ESC / 遮罩点击四条关闭路径都走同一关闭回调且只触发一次; 淡入淡出不闪白、不残影; 窗口缩放重排正常.
- 变换: 缩放锚点正确、上下限禁用、缩放 / 旋转 / 翻转 / 平移组合后图像方向与比例正确; 拖拽在任意倍率可用且始终夹在边界内(小图留在视口内, 大图不露白); 复位与双击语义一致; `ImageTransformAction` 动作与回调时机齐全.
- 组: 组内切换只遍历可预览图片并保留原组下标; 首尾箭头禁用不回绕; 单图配置覆盖组配置; 图片销毁后组计数与预览状态同步; 程序化 `Preview / Close / Next / Prev` 与点击行为一致.
- `registry.json` 新增 `image`(`files: ["image.go", "imagepreview.go", "group.go", "cursor.go"]`, `deps: []`), 逐组件单独安装 + `go build ./ui` 通过; demo 基础2 补「图片(Image)」对照卡; `go test ./...` / `go vet ./...` / `go build ./...` 全绿.
