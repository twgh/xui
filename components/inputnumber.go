package ui

import (
	"math"
	"math/big"
	"strconv"
	"strings"

	"github.com/twgh/xcgui/wapi"
	"github.com/twgh/xcgui/xc"
	"github.com/twgh/xcgui/xcc"
	"github.com/twgh/xui"
	"github.com/twgh/xui/icons"
)

// InputNumber 的附加件几何(逻辑像素):
//   - 默认形态: 右侧 20 宽上下箭头列, 上下各半高 12(列高 24, 与 Input 步进按钮同高);
//   - 拨轮形态: 左 − / 右 + 各 24×24(距左右内缘 inputEdge=6);
//   - 图标: 上下箭头 12(chevron), 拨轮 16(plus / minus)。
const (
	inputNumberCtrlW   int32 = 20 // 右侧上下箭头列宽
	inputNumberBtnSz   int32 = 24 // 拨轮按钮边长 / 箭头列高
	inputNumberGlyphSz int32 = 12 // 上下箭头图标边长
	inputNumberSpinSz  int32 = 16 // 拨轮 +/− 图标边长
	inputNumberSmH     int32 = 28 // sm 档高度
)

// InputNumberMode 展示形态(对应 antd mode).
type InputNumberMode int

const (
	// InputNumberModeInput 默认形态: 右侧上下箭头列.
	InputNumberModeInput InputNumberMode = iota
	// InputNumberModeSpinner 拨轮形态: 左侧 − 按钮、右侧 + 按钮.
	InputNumberModeSpinner
)

// InputNumberStepType 步进方向(对应 antd onStep 的 type).
type InputNumberStepType int

const (
	InputNumberStepUp InputNumberStepType = iota
	InputNumberStepDown
)

func (t InputNumberStepType) String() string {
	if t == InputNumberStepDown {
		return "down"
	}
	return "up"
}

// InputNumberEmitter 步进来源(对应 antd onStep 的 emitter).
type InputNumberEmitter int

const (
	InputNumberEmitterHandler  InputNumberEmitter = iota // 点击上下箭头 / 拨轮按钮
	InputNumberEmitterKeyboard                           // ↑/↓ 键
	InputNumberEmitterWheel                              // 鼠标滚轮
)

func (e InputNumberEmitter) String() string {
	switch e {
	case InputNumberEmitterKeyboard:
		return "keyboard"
	case InputNumberEmitterWheel:
		return "wheel"
	default:
		return "handler"
	}
}

// InputNumberStepInfo 步进回调附带信息(对应 antd onStep 的 info).
type InputNumberStepInfo struct {
	Offset  float64 // 本次步进量(正数; Shift 时 10×step)
	Type    InputNumberStepType
	Emitter InputNumberEmitter
}

// InputNumberFormatInfo formatter 的附带信息(对应 antd formatter 的 info).
type InputNumberFormatInfo struct {
	UserTyping bool   // 本次格式化是否发生在键入过程中
	Input      string // 当前输入框原始文本
}

// InputNumberCursor Focus 的光标落点(对应 antd focus({cursor})).
type InputNumberCursor int

const (
	InputNumberCursorEnd   InputNumberCursor = iota // 默认: 光标到末尾
	InputNumberCursorStart                          // 光标到开头
	InputNumberCursorAll                            // 全选
)

// ===== 定点十进制 =====

// decNum 是定点十进制数: value = v / 10^scale.
// InputNumber 的解析 / 加减 / 夹取 / 取整全部走它而不经过 float64 —— 步长 0.1 不会写出
// "1.2000000000000002" 这种尾巴, stringMode 的 1e-14 步长连步也不会丢精度。
// 所有运算都返回新值, 不就地修改原值; 零值 (v=nil) 等价于 0。
type decNum struct {
	v     *big.Int
	scale int
}

var (
	decZero = decNum{}
	decTen  = big.NewInt(10)
)

func decPow10(n int) *big.Int {
	if n <= 0 {
		return big.NewInt(1)
	}
	return new(big.Int).Exp(decTen, big.NewInt(int64(n)), nil)
}

func decFromInt(n int64) decNum {
	if n == 0 {
		return decZero
	}
	return decNum{v: big.NewInt(n)}
}

// decFromFloat 把 float64 按最短十进制表示转成 decNum; NaN / Inf 返回 false.
func decFromFloat(f float64) (decNum, bool) {
	if math.IsNaN(f) || math.IsInf(f, 0) {
		return decZero, false
	}
	return parseDec(strconv.FormatFloat(f, 'f', -1, 64))
}

// parseDec 解析十进制字符串(可选正负号、数字、最多一个小数点; 允许 ".5" / "1.").
func parseDec(s string) (decNum, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return decZero, false
	}
	neg := false
	switch s[0] {
	case '+':
		s = s[1:]
	case '-':
		neg = true
		s = s[1:]
	}
	if s == "" || strings.Count(s, ".") > 1 {
		return decZero, false
	}
	intPart, fracPart := s, ""
	if k := strings.IndexByte(s, '.'); k >= 0 {
		intPart, fracPart = s[:k], s[k+1:]
	}
	digits := intPart + fracPart
	if digits == "" {
		return decZero, false
	}
	for i := 0; i < len(digits); i++ {
		if digits[i] < '0' || digits[i] > '9' {
			return decZero, false
		}
	}
	iv, ok := new(big.Int).SetString(digits, 10)
	if !ok {
		return decZero, false
	}
	if neg {
		iv.Neg(iv)
	}
	d := decNum{v: iv, scale: len(fracPart)}
	d.normalize()
	return d, true
}

func (d *decNum) normalize() {
	if d.v == nil || d.v.Sign() == 0 {
		d.v = nil
		d.scale = 0
		return
	}
	for d.scale > 0 {
		rem := new(big.Int)
		q, _ := new(big.Int).QuoRem(d.v, decTen, rem)
		if rem.Sign() != 0 {
			break
		}
		d.v = q
		d.scale--
	}
}

func (d decNum) intVal() *big.Int {
	if d.v == nil {
		return new(big.Int)
	}
	return new(big.Int).Set(d.v)
}

func (d decNum) clone() decNum {
	return decNum{v: d.intVal(), scale: d.scale}
}

func (d decNum) isZero() bool { return d.v == nil || d.v.Sign() == 0 }

func (d decNum) sign() int {
	if d.v == nil {
		return 0
	}
	return d.v.Sign()
}

func (d decNum) neg() decNum {
	if d.isZero() {
		return decZero
	}
	return decNum{v: new(big.Int).Neg(d.v), scale: d.scale}
}

func (d decNum) add(o decNum) decNum {
	a, b := d.clone(), o.clone()
	if a.scale < b.scale {
		a.v.Mul(a.intVal(), decPow10(b.scale-a.scale))
		a.scale = b.scale
	} else if b.scale < a.scale {
		b.v.Mul(b.intVal(), decPow10(a.scale-b.scale))
		b.scale = a.scale
	}
	r := decNum{v: new(big.Int).Add(a.intVal(), b.intVal()), scale: a.scale}
	r.normalize()
	return r
}

func (d decNum) sub(o decNum) decNum { return d.add(o.neg()) }

func (d decNum) mulInt(k int64) decNum {
	if d.isZero() || k == 0 {
		return decZero
	}
	r := decNum{v: new(big.Int).Mul(d.v, big.NewInt(k)), scale: d.scale}
	r.normalize()
	return r
}

func (d decNum) cmp(o decNum) int {
	a, b := d.clone(), o.clone()
	if a.scale < b.scale {
		a.v.Mul(a.intVal(), decPow10(b.scale-a.scale))
		a.scale = b.scale
	} else if b.scale < a.scale {
		b.v.Mul(b.intVal(), decPow10(a.scale-b.scale))
		b.scale = a.scale
	}
	return a.intVal().Cmp(b.intVal())
}

func (d decNum) equal(o decNum) bool {
	a, b := d.clone(), o.clone()
	a.normalize()
	b.normalize()
	if a.isZero() && b.isZero() {
		return true
	}
	if a.isZero() != b.isZero() || a.scale != b.scale {
		return false
	}
	return a.intVal().Cmp(b.intVal()) == 0
}

// round 四舍五入到 prec 位小数(半数远离零), 返回规范化结果。
func (d decNum) round(prec int) decNum {
	if prec < 0 {
		prec = 0
	}
	if d.isZero() {
		return decZero
	}
	if d.scale <= prec {
		r := decNum{v: new(big.Int).Mul(d.intVal(), decPow10(prec-d.scale)), scale: prec}
		r.normalize()
		return r
	}
	div := decPow10(d.scale - prec)
	q, rem := new(big.Int).QuoRem(d.intVal(), div, new(big.Int))
	rem.Abs(rem)
	rem.Mul(rem, big.NewInt(2))
	if rem.Cmp(div) >= 0 {
		if d.sign() < 0 {
			q.Sub(q, big.NewInt(1))
		} else {
			q.Add(q, big.NewInt(1))
		}
	}
	r := decNum{v: q, scale: prec}
	r.normalize()
	return r
}

// formatFixed 按固定小数位输出(保留尾零).
func (d decNum) formatFixed(prec int) string {
	if prec < 0 {
		prec = 0
	}
	r := d.round(prec)
	v := r.intVal()
	if prec > r.scale {
		v.Mul(v, decPow10(prec-r.scale))
	}
	neg := v.Sign() < 0
	digits := new(big.Int).Abs(v).String()
	if prec > 0 {
		if len(digits) <= prec {
			digits = strings.Repeat("0", prec-len(digits)+1) + digits
		}
		digits = digits[:len(digits)-prec] + "." + digits[len(digits)-prec:]
	}
	if neg {
		return "-" + digits
	}
	return digits
}

// formatTrim 输出规范十进制字符串(去掉小数尾零; 零为 "0").
func (d decNum) formatTrim() string {
	r := d.clone()
	r.normalize()
	if r.isZero() {
		return "0"
	}
	neg := r.v.Sign() < 0
	digits := new(big.Int).Abs(r.v).String()
	if r.scale > 0 {
		if len(digits) <= r.scale {
			digits = strings.Repeat("0", r.scale-len(digits)+1) + digits
		}
		digits = digits[:len(digits)-r.scale] + "." + digits[len(digits)-r.scale:]
	}
	if neg {
		return "-" + digits
	}
	return digits
}

func (d decNum) float64() float64 {
	f, _ := strconv.ParseFloat(d.formatTrim(), 64)
	return f
}

// decimalPlaces 返回规范化后的小数位数(1.20 → 1, 1 → 0).
func (d decNum) decimalPlaces() int {
	r := d.clone()
	r.normalize()
	return r.scale
}

// ===== InputNumber =====

// InputNumber 数字输入框, 对齐 antd InputNumber 的交互语义:
//   - 值域 min/max、步进 step、精度 precision; step 只作用于步进, 不吸附手输值;
//   - 高精度 stringMode(内部定点十进制, 不经过 float64);
//   - formatter / parser / decimalSeparator; 键入过程只解析不重写文本;
//   - 清除 allowClear、失焦提交 changeOnBlur、滚轮 changeOnWheel、键盘 ↑↓ / Enter;
//   - 默认右侧上下箭头列, 拨轮形态左 − 右 +; 到边界置灰不响应;
//   - 受控值超范围 / 动态改界不夹取不回调, 以错误样式标出 OutOfRange;
//   - Field 集成(FieldValue / SetFieldState / FieldDisabled)。
//
// 载体是 Input(原生 Edit + 自绘壳体): Input 负责壳体 / 焦点环 / 校验环 / 文字 /
// 前后缀 / 清除钮, 本组件通过 Input.number 钩子接管数字附加件的占位、绘制与动作。
type InputNumber struct {
	*Input

	// 数值配置(全部走 decNum).
	min, max, step decNum
	hasMin, hasMax bool
	precision      int // -1 = 自动(值的小数位与 step 的小数位取大)
	stringMode     bool
	decimalSep     string
	formatter      func(value string, info InputNumberFormatInfo) string
	parser         func(text string) string

	// 展示 / 行为配置.
	mode             InputNumberMode
	controls         bool
	upIcon, downIcon string
	iconSet          bool
	keyboard         bool
	changeOnWheel    bool
	changeOnBlur     bool
	allowClear       bool
	size             SelectSize
	placeholder      string
	prefix, suffix   string
	leadingIcon      string
	userInvalid      bool
	initDisabled     bool
	initReadOnly     bool

	// 初始值(构造选项先记下, Input 建好后统一落位).
	initValue    decNum
	initHas      bool
	initValueSet bool
	initText     string
	initTextSet  bool

	// 运行状态.
	value      decNum
	hasValue   bool
	text       string // 当前输入框文本镜像(不依赖元素句柄, 纯逻辑单测可直接驱动)
	lastValid  decNum
	hasLast    bool
	outOfRange bool
	setting    bool // 正在程序化写文本, 屏蔽 Edit_Changed
	wheelAcc   float64

	// 回调.
	onChanges       []func(v float64, hasValue bool)
	onChangeStrings []func(v string, hasValue bool)
	onSteps         []func(v float64, info InputNumberStepInfo)
	onStepStrings   []func(v string, info InputNumberStepInfo)
	onClearFns      []func()
	onEnterFns      []func()
	onFocusFns      []func()
	onBlurFns       []func()
}

// InputNumberOption 数字输入框配置项.
type InputNumberOption func(*InputNumber)

// WithInputNumberValue 设置初始数值(程序化, 不回调).
func WithInputNumberValue(v float64) InputNumberOption {
	return func(n *InputNumber) {
		if d, ok := decFromFloat(v); ok {
			n.initValue, n.initHas, n.initValueSet = d, true, true
			n.initTextSet = false
		}
	}
}

// WithInputNumberValueString 用十进制字符串设置初始值(高精度; 空串 = 无值).
func WithInputNumberValueString(s string) InputNumberOption {
	return func(n *InputNumber) {
		n.initText, n.initTextSet = s, true
		n.initValueSet = false
	}
}

// WithInputNumberMin 设置最小值.
func WithInputNumberMin(v float64) InputNumberOption {
	return func(n *InputNumber) {
		if d, ok := decFromFloat(v); ok {
			n.min, n.hasMin = d, true
		}
	}
}

// WithInputNumberMax 设置最大值.
func WithInputNumberMax(v float64) InputNumberOption {
	return func(n *InputNumber) {
		if d, ok := decFromFloat(v); ok {
			n.max, n.hasMax = d, true
		}
	}
}

// WithInputNumberStep 设置步进量(<=0 忽略; 默认 1).
func WithInputNumberStep(v float64) InputNumberOption {
	return func(n *InputNumber) {
		if d, ok := decFromFloat(v); ok && d.sign() > 0 {
			n.step = d
		}
	}
}

// WithInputNumberMinString 用十进制字符串设置最小值(高精度).
func WithInputNumberMinString(s string) InputNumberOption {
	return func(n *InputNumber) {
		if d, ok := parseDec(s); ok {
			n.min, n.hasMin = d, true
		}
	}
}

// WithInputNumberMaxString 用十进制字符串设置最大值(高精度).
func WithInputNumberMaxString(s string) InputNumberOption {
	return func(n *InputNumber) {
		if d, ok := parseDec(s); ok {
			n.max, n.hasMax = d, true
		}
	}
}

// WithInputNumberStepString 用十进制字符串设置步进量(高精度; <=0 忽略).
func WithInputNumberStepString(s string) InputNumberOption {
	return func(n *InputNumber) {
		if d, ok := parseDec(s); ok && d.sign() > 0 {
			n.step = d
		}
	}
}

// WithInputNumberPrecision 固定小数位数(>=0); 传 -1 恢复自动(值的小数位与 step 小数位取大).
func WithInputNumberPrecision(p int) InputNumberOption {
	return func(n *InputNumber) {
		if p >= -1 {
			n.precision = p
		}
	}
}

// WithInputNumberStringMode 开启高精度字符值模式(不传默认开). 值字符串接口
// (ValueString / SetValueString / OnChangeString / OnStepString) 恒可用, 本开关只标记语义。
func WithInputNumberStringMode(on ...bool) InputNumberOption {
	v := true
	if len(on) > 0 {
		v = on[0]
	}
	return func(n *InputNumber) { n.stringMode = v }
}

// WithInputNumberFormatter 自定义展示文本. value 是规范十进制字符串(保精度);
// 返回空串时展示为空。键入过程中不重写文本, 仅在提交 / 步进 / 失焦 / 程序化写入时应用。
func WithInputNumberFormatter(fn func(value string, info InputNumberFormatInfo) string) InputNumberOption {
	return func(n *InputNumber) { n.formatter = fn }
}

// WithInputNumberParser 把展示文本还原成十进制字符串(返回 "" 视为无法解析).
// 不配时默认剥掉货币符号 / 千分位逗号 / 空白, 保留数字 / 字母 / 正负号 / 小数点。
func WithInputNumberParser(fn func(text string) string) InputNumberOption {
	return func(n *InputNumber) { n.parser = fn }
}

// WithInputNumberDecimalSeparator 自定义小数点(默认 "."), 同时作用于展示与默认解析.
func WithInputNumberDecimalSeparator(sep string) InputNumberOption {
	return func(n *InputNumber) {
		if sep != "" {
			n.decimalSep = sep
		}
	}
}

// WithInputNumberControls 是否显示步进控件(默认开; 不传 = 开).
func WithInputNumberControls(on ...bool) InputNumberOption {
	v := true
	if len(on) > 0 {
		v = on[0]
	}
	return func(n *InputNumber) { n.controls = v }
}

// WithInputNumberControlIcons 覆盖步进控件图标(up / down, lucide path 或 icons 常量).
func WithInputNumberControlIcons(up, down string) InputNumberOption {
	return func(n *InputNumber) {
		if up != "" && down != "" {
			n.upIcon, n.downIcon, n.iconSet = up, down, true
		}
	}
}

// WithInputNumberMode 设置展示形态: 默认右侧上下箭头列 / 拨轮(左 − 右 +).
func WithInputNumberMode(m InputNumberMode) InputNumberOption {
	return func(n *InputNumber) { n.mode = m }
}

// WithInputNumberKeyboard 是否启用 ↑/↓ 步进(默认开; 不传 = 开). Enter 提交不受它影响.
func WithInputNumberKeyboard(on ...bool) InputNumberOption {
	v := true
	if len(on) > 0 {
		v = on[0]
	}
	return func(n *InputNumber) { n.keyboard = v }
}

// WithInputNumberChangeOnWheel 允许鼠标滚轮改值(默认关; 不传 = 开).
// 仅聚焦时生效, 未聚焦时滚轮交回外层滚动容器。
func WithInputNumberChangeOnWheel(on ...bool) InputNumberOption {
	v := true
	if len(on) > 0 {
		v = on[0]
	}
	return func(n *InputNumber) { n.changeOnWheel = v }
}

// WithInputNumberChangeOnBlur 失焦时是否提交(夹取 + 按精度格式化 + 必要时回调), 默认开.
func WithInputNumberChangeOnBlur(on ...bool) InputNumberOption {
	v := true
	if len(on) > 0 {
		v = on[0]
	}
	return func(n *InputNumber) { n.changeOnBlur = v }
}

// WithInputNumberClear 启用清除钮(对应 allowClear; 默认关, 不传 = 开).
// 有文本(含 "0")且悬停 / 聚焦时显示, 点击清空并触发 OnChange(false) 与 OnClear。
func WithInputNumberClear(on ...bool) InputNumberOption {
	v := true
	if len(on) > 0 {
		v = on[0]
	}
	return func(n *InputNumber) { n.allowClear = v }
}

// WithInputNumberPlaceholder 设置占位文本.
func WithInputNumberPlaceholder(s string) InputNumberOption {
	return func(n *InputNumber) { n.placeholder = s }
}

// WithInputNumberPrefix 设置前置文字(与输入同字号 muted).
func WithInputNumberPrefix(s string) InputNumberOption {
	return func(n *InputNumber) { n.prefix = s }
}

// WithInputNumberSuffix 设置后置文字(与输入同字号 muted).
func WithInputNumberSuffix(s string) InputNumberOption {
	return func(n *InputNumber) { n.suffix = s }
}

// WithInputNumberLeadingIcon 设置前置图标(16px, lucide path 或 icons 常量).
func WithInputNumberLeadingIcon(icon string) InputNumberOption {
	return func(n *InputNumber) { n.leadingIcon = icon }
}

// WithInputNumberSize 设置尺寸档: SelectSizeDefault(32) / SelectSizeSm(28).
func WithInputNumberSize(s SelectSize) InputNumberOption {
	return func(n *InputNumber) { n.size = s }
}

// WithInputNumberInvalid 设置校验失败态(aria-invalid: destructive 边框 + 红环).
func WithInputNumberInvalid() InputNumberOption {
	return func(n *InputNumber) { n.userInvalid = true }
}

// WithInputNumberDisabled 禁用.
func WithInputNumberDisabled() InputNumberOption {
	return func(n *InputNumber) { n.initDisabled = true }
}

// WithInputNumberReadOnly 只读(可聚焦 / 可选可复制, 但键入 / 步进 / 清除都不生效).
func WithInputNumberReadOnly() InputNumberOption {
	return func(n *InputNumber) { n.initReadOnly = true }
}

// WithInputNumberOnChange 注册数值变化回调(用户键入 / 步进 / 提交 / 清除触发; 程序化不触发).
func WithInputNumberOnChange(fn func(v float64, hasValue bool)) InputNumberOption {
	return func(n *InputNumber) { n.OnChange(fn) }
}

// WithInputNumberOnChangeString 注册字符串数值变化回调(高精度).
func WithInputNumberOnChangeString(fn func(v string, hasValue bool)) InputNumberOption {
	return func(n *InputNumber) { n.OnChangeString(fn) }
}

// WithInputNumberOnStep 注册步进回调(箭头 / 拨轮 / ↑↓ / 滚轮).
func WithInputNumberOnStep(fn func(v float64, info InputNumberStepInfo)) InputNumberOption {
	return func(n *InputNumber) { n.OnStep(fn) }
}

// WithInputNumberOnStepString 注册字符串步进回调(高精度).
func WithInputNumberOnStepString(fn func(v string, info InputNumberStepInfo)) InputNumberOption {
	return func(n *InputNumber) { n.OnStepString(fn) }
}

// WithInputNumberOnClear 注册清除钮点击回调.
func WithInputNumberOnClear(fn func()) InputNumberOption {
	return func(n *InputNumber) { n.OnClear(fn) }
}

// WithInputNumberOnPressEnter 注册回车回调.
func WithInputNumberOnPressEnter(fn func()) InputNumberOption {
	return func(n *InputNumber) { n.OnPressEnter(fn) }
}

// WithInputNumberOnFocus 注册聚焦回调.
func WithInputNumberOnFocus(fn func()) InputNumberOption {
	return func(n *InputNumber) { n.OnFocus(fn) }
}

// WithInputNumberOnBlur 注册失焦回调.
func WithInputNumberOnBlur(fn func()) InputNumberOption {
	return func(n *InputNumber) { n.OnBlur(fn) }
}

func (n *InputNumber) initDefaults() {
	n.step = decFromInt(1)
	n.precision = -1
	n.decimalSep = "."
	n.mode = InputNumberModeInput
	n.controls = true
	n.keyboard = true
	n.changeOnBlur = true
	n.upIcon = icons.IconChevronUp
	n.downIcon = icons.IconChevronDown
}

// finalizeConfig 在全部选项执行完之后补齐依赖 mode 的默认值.
func (n *InputNumber) finalizeConfig() {
	if n.mode == InputNumberModeSpinner && !n.iconSet {
		n.upIcon, n.downIcon = icons.IconPlus, icons.IconMinus
	}
}

// NewInputNumber 创建数字输入框。cy 传 0 使用默认高度 32(SelectSizeSm 为 28).
func NewInputNumber(x, y, cx, cy int32, hParent int, opts ...InputNumberOption) *InputNumber {
	n := &InputNumber{}
	n.initDefaults()
	for _, o := range opts {
		if o != nil {
			o(n)
		}
	}
	n.finalizeConfig()
	if cy <= 0 {
		cy = 32
		if n.size == SelectSizeSm {
			cy = inputNumberSmH
		}
	}
	inOpts := []InputOption{WithPlaceholder(n.placeholder)}
	if n.leadingIcon != "" {
		inOpts = append(inOpts, WithLeadingIcon(n.leadingIcon))
	}
	if n.prefix != "" {
		inOpts = append(inOpts, WithPrefixText(n.prefix))
	}
	if n.suffix != "" {
		inOpts = append(inOpts, WithSuffixText(n.suffix))
	}
	if n.userInvalid {
		inOpts = append(inOpts, WithInputInvalid())
	}
	if n.initReadOnly {
		inOpts = append(inOpts, WithInputReadOnly())
	}
	if n.allowClear {
		inOpts = append(inOpts, WithClearButton())
	}
	in := NewInput(x, y, cx, cy, hParent, inOpts...)
	if in == nil {
		return nil
	}
	n.Input = in
	in.number = n
	if n.size == SelectSizeSm {
		in.radiusMode = 1
		in.padTop, in.padBot = 5, 3
	}
	in.syncPadding()
	if n.initDisabled {
		in.SetDisabled(true)
	}
	if n.initTextSet {
		n.setValueStringInternal(n.initText)
	} else if n.initValueSet {
		n.applyValue(n.initValue, n.initHas, false, false)
	}
	in.OnChange(func(text string) { n.onTextChanged(text) })
	in.onClearClick = func() { n.fireClear() }
	in.AddEvent_KeyDown(n.onKeyDown)
	in.AddEvent_SetFocus(func(hEle int, pbHandled *bool) int {
		n.onFocus()
		return 0
	})
	in.AddEvent_KillFocus(func(hEle int, pbHandled *bool) int {
		n.onBlur()
		return 0
	})
	in.AddEvent_MouseWheel(n.onWheel)
	in.EnableEvent_XE_MOUSEWHEEL(false)
	n.updateOutOfRange()
	in.Redraw(false)
	return n
}

// ===== 值 =====

// Value 返回当前数值与是否有值(空输入 / 清除后 hasValue = false).
// 高精度场景请用 ValueString(本方法转 float64 可能丢精度)。
func (n *InputNumber) Value() (float64, bool) {
	if n == nil || !n.hasValue {
		return 0, false
	}
	return n.value.float64(), true
}

// ValueString 返回规范十进制字符串(去尾零; 空值为 ""), 高精度不丢位.
func (n *InputNumber) ValueString() string {
	if n == nil || !n.hasValue {
		return ""
	}
	return n.value.formatTrim()
}

// HasValue 返回当前是否有值.
func (n *InputNumber) HasValue() bool { return n != nil && n.hasValue }

// StringMode 返回是否开启了高精度字符值模式.
func (n *InputNumber) StringMode() bool { return n != nil && n.stringMode }

// Precision 返回精度配置(-1 = 自动).
func (n *InputNumber) Precision() int {
	if n == nil {
		return -1
	}
	return n.precision
}

// OutOfRange 返回当前值是否超出 min / max(受控值越界 / 动态改界时以错误样式展示).
func (n *InputNumber) OutOfRange() bool { return n != nil && n.outOfRange }

// Min 返回最小值与是否设置了最小值.
func (n *InputNumber) Min() (float64, bool) {
	if n == nil || !n.hasMin {
		return 0, false
	}
	return n.min.float64(), true
}

// Max 返回最大值与是否设置了最大值.
func (n *InputNumber) Max() (float64, bool) {
	if n == nil || !n.hasMax {
		return 0, false
	}
	return n.max.float64(), true
}

// Step 返回步进量(默认 1).
func (n *InputNumber) Step() float64 {
	if n == nil {
		return 1
	}
	return n.step.float64()
}

// SetValue 程序化设置数值(不夹取、不回调). 超出 min/max 时保持原值并标超范围.
func (n *InputNumber) SetValue(v float64) *InputNumber {
	if n == nil {
		return n
	}
	if d, ok := decFromFloat(v); ok {
		n.applyValue(d, true, false, false)
	}
	return n
}

// SetValueString 用十进制字符串程序化设值(空串 = 清空; 不夹取、不回调).
func (n *InputNumber) SetValueString(s string) *InputNumber {
	if n == nil {
		return n
	}
	n.setValueStringInternal(s)
	return n
}

func (n *InputNumber) setValueStringInternal(s string) {
	s = strings.TrimSpace(s)
	if s == "" {
		n.applyValue(decZero, false, false, false)
		return
	}
	t := s
	if n.decimalSep != "" && n.decimalSep != "." {
		t = strings.ReplaceAll(t, n.decimalSep, ".")
	}
	d, ok := parseDec(t)
	if !ok {
		if d2, ok2 := n.parseInput(s); ok2 {
			d = d2
		} else {
			return
		}
	}
	n.applyValue(d, true, false, false)
}

// Clear 程序化清空(不回调).
func (n *InputNumber) Clear() *InputNumber {
	if n == nil {
		return n
	}
	n.applyValue(decZero, false, false, false)
	return n
}

// SetMin 动态改最小值(不回调; 当前值越界时标 OutOfRange 并以错误样式展示).
func (n *InputNumber) SetMin(v float64) *InputNumber {
	if n == nil {
		return n
	}
	if d, ok := decFromFloat(v); ok {
		n.min, n.hasMin = d, true
		n.updateOutOfRange()
		if n.Input != nil {
			n.Input.Redraw(false)
		}
	}
	return n
}

// SetMax 动态改最大值(不回调; 当前值越界时标 OutOfRange 并以错误样式展示).
func (n *InputNumber) SetMax(v float64) *InputNumber {
	if n == nil {
		return n
	}
	if d, ok := decFromFloat(v); ok {
		n.max, n.hasMax = d, true
		n.updateOutOfRange()
		if n.Input != nil {
			n.Input.Redraw(false)
		}
	}
	return n
}

// SetStep 动态改步进量(<=0 忽略). 精度未显式配置时展示小数位可能随 step 变化。
func (n *InputNumber) SetStep(v float64) *InputNumber {
	if n == nil || v <= 0 {
		return n
	}
	if d, ok := decFromFloat(v); ok && d.sign() > 0 {
		n.step = d
		if n.hasValue {
			n.writeDisplay()
		}
		if n.Input != nil {
			n.Input.Redraw(false)
		}
	}
	return n
}

// applyValue 写入值并同步展示 / 超范围 / 重绘, 返回值是否变化.
// typing=true 时不重写文本(键入过程中保留用户原文); fire=true 且值变化时触发 OnChange.
func (n *InputNumber) applyValue(d decNum, has bool, typing bool, fire bool) bool {
	oldHas, oldVal := n.hasValue, n.value
	changed := oldHas != has || (has && !oldVal.equal(d))
	if has {
		n.value, n.hasValue = d, true
		n.lastValid, n.hasLast = d, true
	} else {
		n.value, n.hasValue = decZero, false
	}
	n.updateOutOfRange()
	if !typing {
		n.writeDisplay()
	}
	if n.Input != nil {
		n.Input.Redraw(false)
	}
	if fire && changed {
		n.fireChange()
	}
	return changed
}

func (n *InputNumber) updateOutOfRange() {
	n.outOfRange = n.hasValue && n.outOfRangeDec(n.value)
	n.syncInvalid()
}

func (n *InputNumber) outOfRangeDec(d decNum) bool {
	return (n.hasMin && d.cmp(n.min) < 0) || (n.hasMax && d.cmp(n.max) > 0)
}

func (n *InputNumber) syncInvalid() {
	if n.Input == nil {
		return
	}
	want := n.userInvalid || n.outOfRange
	if n.Input.invalid != want {
		n.Input.invalid = want
		n.Input.Redraw(false)
	}
}

func (n *InputNumber) fireChange() {
	v, has, s := 0.0, n.hasValue, ""
	if has {
		v = n.value.float64()
		s = n.value.formatTrim()
	}
	for _, fn := range n.onChanges {
		fn(v, has)
	}
	for _, fn := range n.onChangeStrings {
		fn(s, has)
	}
}

func (n *InputNumber) fireClear() {
	for _, fn := range n.onClearFns {
		fn()
	}
}

// effPrecision 返回展示 / 取整用的小数位数: 显式 precision 优先, 否则取「值的小数位」与
// 「step 的小数位」较大者(对齐 antd 的 getPrecision: 1 配 step 0.1 显示 "1.0")。
func (n *InputNumber) effPrecision(v decNum) int {
	if n.precision >= 0 {
		return n.precision
	}
	p := v.decimalPlaces()
	if sp := n.step.decimalPlaces(); sp > p {
		p = sp
	}
	return p
}

func (n *InputNumber) clampValue(d decNum) decNum {
	if n.hasMin && d.cmp(n.min) < 0 {
		d = n.min
	}
	if n.hasMax && d.cmp(n.max) > 0 {
		d = n.max
	}
	return d
}

// applyUserValue 把目标值夹取值域并按精度四舍五入(步进 / 提交共用).
func (n *InputNumber) applyUserValue(target decNum) decNum {
	v := n.clampValue(target)
	v = v.round(n.effPrecision(v))
	return n.clampValue(v)
}

func (n *InputNumber) formatDisplay(v decNum) string {
	if n.formatter != nil {
		return n.formatter(v.formatTrim(), InputNumberFormatInfo{UserTyping: false, Input: n.text})
	}
	prec := n.effPrecision(v)
	s := v.formatFixed(prec)
	if n.decimalSep != "" && n.decimalSep != "." {
		s = strings.Replace(s, ".", n.decimalSep, 1)
	}
	return s
}

func (n *InputNumber) writeDisplay() {
	s := ""
	if n.hasValue {
		s = n.formatDisplay(n.value)
	}
	n.setTextInternal(s)
}

func (n *InputNumber) setTextInternal(s string) {
	n.text = s
	if n.Input == nil {
		return
	}
	n.setting = true
	n.Input.SetText(s)
	n.Input.MoveEnd()
	n.setting = false
}

// parseInput 把输入框文本解析成十进制数. 配了 parser 时先用 parser(返回十进制字符串);
// 否则默认剥掉货币符号 / 千分位逗号 / 空白, 保留数字 / 字母 / 正负号 / 小数点(字母会让
// 解析失败, 不会静默吞掉), 并把自定义小数分隔符换成 "."。
func (n *InputNumber) parseInput(text string) (decNum, bool) {
	if n.parser != nil {
		s := strings.TrimSpace(n.parser(text))
		if s == "" {
			return decZero, false
		}
		return parseDec(s)
	}
	s := strings.TrimSpace(text)
	if s == "" {
		return decZero, false
	}
	sep := n.decimalSep
	if sep == "" {
		sep = "."
	}
	var b strings.Builder
	for _, r := range s {
		switch {
		case r >= '0' && r <= '9':
			b.WriteRune(r)
		case (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z'):
			b.WriteRune(r)
		case r == '+', r == '-', r == '.':
			b.WriteRune(r)
		case sep != "." && strings.ContainsRune(sep, r):
			b.WriteByte('.')
		}
	}
	out := b.String()
	if out == "" {
		return decZero, false
	}
	return parseDec(out)
}

// onTextChanged 响应原生 Edit 文本变化(键入 / 粘贴 / 删除 / 清除钮清空).
func (n *InputNumber) onTextChanged(text string) {
	if n == nil || n.setting {
		return
	}
	if n.Input != nil && n.Input.suppressChange {
		return
	}
	n.text = text
	if strings.TrimSpace(text) == "" {
		if n.hasValue {
			n.applyValue(decZero, false, true, true)
		}
		return
	}
	d, ok := n.parseInput(text)
	if !ok {
		return // 非法文本: 留在框里, 不改值不回调
	}
	// 超范围输入: 与 antd 一致, 输入过程中不夹取也不回调, 失焦 / 回车再夹回.
	if n.outOfRangeDec(d) {
		return
	}
	if n.hasValue && d.equal(n.value) {
		return
	}
	n.applyValue(d, true, true, true)
}

// commit 解析当前文本并提交: 夹取值域 → 按精度取整 → 必要时回调 → 重写展示.
func (n *InputNumber) commit() {
	if n == nil {
		return
	}
	if n.Input != nil && (!n.Input.IsEnable() || n.Input.readOnly) {
		return
	}
	if strings.TrimSpace(n.text) == "" {
		if n.hasValue {
			n.applyValue(decZero, false, false, true)
		} else {
			n.writeDisplay()
		}
		return
	}
	d, ok := n.parseInput(n.text)
	if !ok {
		// 非法文本: 回退到最近有效值(无值则清空).
		if n.hasValue {
			n.writeDisplay()
		} else {
			n.setTextInternal("")
		}
		return
	}
	v := n.applyUserValue(d)
	n.applyValue(v, true, false, true)
}

// stepBy 走一步(dir 由 up 决定). offset 默认 step, Shift 时 10×step.
func (n *InputNumber) stepBy(up bool, emitter InputNumberEmitter, shift bool) {
	if n == nil {
		return
	}
	if n.Input != nil && (!n.Input.IsEnable() || n.Input.readOnly) {
		return
	}
	offset := n.step
	if shift {
		offset = offset.mulInt(10)
	}
	cur := decZero
	if n.hasValue {
		cur = n.value
	}
	if up && n.hasMax && cur.cmp(n.max) >= 0 {
		return
	}
	if !up && n.hasMin && cur.cmp(n.min) <= 0 {
		return
	}
	target := cur.add(offset)
	if !up {
		target = cur.sub(offset)
	}
	v := n.applyUserValue(target)
	n.applyValue(v, true, false, true)
	info := InputNumberStepInfo{
		Offset:  offset.float64(),
		Type:    InputNumberStepUp,
		Emitter: emitter,
	}
	if !up {
		info.Type = InputNumberStepDown
	}
	fs := v.float64()
	s := v.formatTrim()
	for _, fn := range n.onSteps {
		fn(fs, info)
	}
	for _, fn := range n.onStepStrings {
		fn(s, info)
	}
}

// onControl 响应点击上下箭头 / 拨轮按钮(Input.activate 在 SetFocus 之后调用).
func (n *InputNumber) onControl(part inputPart) {
	if n == nil {
		return
	}
	shift := wapi.GetAsyncKeyState(xcc.VK_Shift) < 0
	n.stepBy(part == partStepUp, InputNumberEmitterHandler, shift)
}

func (n *InputNumber) onKeyDown(hEle int, wParam, lParam uintptr, pbHandled *bool) int {
	if n == nil {
		return 0
	}
	if n.Input != nil && !n.Input.IsEnable() {
		return 0
	}
	readOnly := n.Input != nil && n.Input.readOnly
	switch int(wParam) {
	case 0x26: // VK_UP
		if n.keyboard && !readOnly {
			n.stepBy(true, InputNumberEmitterKeyboard, wapi.GetAsyncKeyState(xcc.VK_Shift) < 0)
			if pbHandled != nil {
				*pbHandled = true
			}
		}
	case 0x28: // VK_DOWN
		if n.keyboard && !readOnly {
			n.stepBy(false, InputNumberEmitterKeyboard, wapi.GetAsyncKeyState(xcc.VK_Shift) < 0)
			if pbHandled != nil {
				*pbHandled = true
			}
		}
	case 0x0D: // VK_RETURN
		n.commit()
		for _, fn := range n.onEnterFns {
			fn()
		}
	}
	return 0
}

// applyWheelDelta 累加滚轮增量: 满 120(一格)走一步, 反向滚动先清零累计.
func (n *InputNumber) applyWheelDelta(delta int32) bool {
	if n == nil || delta == 0 {
		return false
	}
	if n.wheelAcc != 0 && (n.wheelAcc > 0) != (delta > 0) {
		n.wheelAcc = 0
	}
	n.wheelAcc += float64(delta)
	const wheelStep = 120.0
	stepped := false
	for math.Abs(n.wheelAcc) >= wheelStep {
		up := n.wheelAcc > 0
		n.stepBy(up, InputNumberEmitterWheel, false)
		if up {
			n.wheelAcc -= wheelStep
		} else {
			n.wheelAcc += wheelStep
		}
		stepped = true
	}
	return stepped
}

func (n *InputNumber) onWheel(hEle int, nFlags int, pPt *xc.POINT, pbHandled *bool) int {
	if n == nil || n.Input == nil || !n.changeOnWheel || !n.Input.IsEnable() || n.Input.readOnly {
		return 0
	}
	if !xui.StateOf(n.Input.Handle).Focused {
		return 0
	}
	delta := int32(int16(uint16(uint32(nFlags) >> 16)))
	if delta == 0 {
		return 0
	}
	n.applyWheelDelta(delta)
	if pbHandled != nil {
		*pbHandled = true
	}
	return 0
}

func (n *InputNumber) onFocus() {
	if n == nil {
		return
	}
	if n.Input != nil && n.changeOnWheel && n.Input.IsEnable() && !n.Input.readOnly {
		n.Input.EnableEvent_XE_MOUSEWHEEL(true)
	}
	for _, fn := range n.onFocusFns {
		fn()
	}
	if n.Input != nil {
		n.Input.Redraw(false)
	}
}

func (n *InputNumber) onBlur() {
	if n == nil {
		return
	}
	if n.Input != nil {
		n.Input.EnableEvent_XE_MOUSEWHEEL(false)
	}
	n.wheelAcc = 0
	canCommit := n.Input == nil || (n.Input.IsEnable() && !n.Input.readOnly)
	if n.changeOnBlur && canCommit {
		n.commit()
	}
	for _, fn := range n.onBlurFns {
		fn()
	}
	if n.Input != nil {
		n.Input.Redraw(false)
	}
}

// ===== 运行时配置 / 回调 =====

// SetInvalid 设置/清除用户校验失败态(不影响超范围错误态的独立判定).
func (n *InputNumber) SetInvalid(v bool) *InputNumber {
	if n == nil {
		return n
	}
	n.userInvalid = v
	n.syncInvalid()
	if n.Input != nil {
		n.Input.Redraw(false)
	}
	return n
}

// Invalid 返回是否处于用户校验失败态(不含 OutOfRange).
func (n *InputNumber) Invalid() bool { return n != nil && n.userInvalid }

// SetDisabled 禁用/启用.
func (n *InputNumber) SetDisabled(v bool) *InputNumber {
	if n == nil {
		return n
	}
	n.initDisabled = v
	if n.Input != nil {
		n.Input.SetDisabled(v)
		if v {
			n.Input.EnableEvent_XE_MOUSEWHEEL(false)
			n.wheelAcc = 0
			n.Input.setPressed(partNone)
			n.Input.setHover(partNone)
		}
		n.Input.Redraw(false)
	}
	return n
}

// Disabled 返回是否禁用.
func (n *InputNumber) Disabled() bool {
	if n == nil {
		return true
	}
	if n.Input == nil {
		return n.initDisabled
	}
	return n.Input.Disabled()
}

// SetReadOnly 设置/取消只读.
func (n *InputNumber) SetReadOnly(v bool) *InputNumber {
	if n == nil {
		return n
	}
	if n.Input != nil {
		n.Input.SetReadOnly(v)
		n.Input.Redraw(false)
	}
	return n
}

// ReadOnly 返回是否只读.
func (n *InputNumber) ReadOnly() bool { return n != nil && n.Input != nil && n.Input.readOnly }

// SetFieldState 实现 FieldControl: 由 Field 级联校验失败/禁用态.
func (n *InputNumber) SetFieldState(invalid, disabled bool) {
	n.SetInvalid(invalid)
	n.SetDisabled(disabled)
}

// FieldValue 实现 FieldValueProvider: 规范十进制字符串, 空值为 "".
func (n *InputNumber) FieldValue() string { return n.ValueString() }

// FieldDisabled 实现 FieldControl.
func (n *InputNumber) FieldDisabled() bool { return n == nil || n.Disabled() }

// Focus 把焦点放到输入框并按 cursor 摆放光标(默认到末尾); 禁用时不动作.
func (n *InputNumber) Focus(cursor ...InputNumberCursor) *InputNumber {
	if n == nil || n.Input == nil || !n.Input.IsEnable() {
		return n
	}
	c := InputNumberCursorEnd
	if len(cursor) > 0 {
		c = cursor[0]
	}
	xui.FocusElement(n.Input.Handle)
	switch c {
	case InputNumberCursorStart:
		xc.XEdit_SetSelect(n.Input.Handle, 0, 0, 0, 0)
	case InputNumberCursorAll:
		xc.XEdit_SelectAll(n.Input.Handle)
	default:
		n.Input.MoveEnd()
	}
	return n
}

// Blur 移除焦点(只在焦点位于本控件时归还宿主窗口).
func (n *InputNumber) Blur() *InputNumber {
	if n == nil || n.Input == nil {
		return n
	}
	hWin := xui.HostWindowOf(n.Input.Handle)
	if hWin == 0 {
		return n
	}
	if xc.XWnd_GetFocusEle(hWin) == n.Input.Handle {
		xc.XWnd_SetFocusEle(hWin, 0)
	}
	return n
}

// OnChange 注册数值变化回调(用户键入 / 步进 / 提交 / 清除触发; 程序化写入不触发).
func (n *InputNumber) OnChange(fn func(v float64, hasValue bool)) *InputNumber {
	if n != nil && fn != nil {
		n.onChanges = append(n.onChanges, fn)
	}
	return n
}

// OnChangeString 注册字符串数值变化回调(高精度).
func (n *InputNumber) OnChangeString(fn func(v string, hasValue bool)) *InputNumber {
	if n != nil && fn != nil {
		n.onChangeStrings = append(n.onChangeStrings, fn)
	}
	return n
}

// OnStep 注册步进回调(箭头 / 拨轮 / ↑↓ / 滚轮).
func (n *InputNumber) OnStep(fn func(v float64, info InputNumberStepInfo)) *InputNumber {
	if n != nil && fn != nil {
		n.onSteps = append(n.onSteps, fn)
	}
	return n
}

// OnStepString 注册字符串步进回调(高精度).
func (n *InputNumber) OnStepString(fn func(v string, info InputNumberStepInfo)) *InputNumber {
	if n != nil && fn != nil {
		n.onStepStrings = append(n.onStepStrings, fn)
	}
	return n
}

// OnClear 注册清除钮点击回调.
func (n *InputNumber) OnClear(fn func()) *InputNumber {
	if n != nil && fn != nil {
		n.onClearFns = append(n.onClearFns, fn)
	}
	return n
}

// OnPressEnter 注册回车回调.
func (n *InputNumber) OnPressEnter(fn func()) *InputNumber {
	if n != nil && fn != nil {
		n.onEnterFns = append(n.onEnterFns, fn)
	}
	return n
}

// OnFocus 注册聚焦回调.
func (n *InputNumber) OnFocus(fn func()) *InputNumber {
	if n != nil && fn != nil {
		n.onFocusFns = append(n.onFocusFns, fn)
	}
	return n
}

// OnBlur 注册失焦回调.
func (n *InputNumber) OnBlur(fn func()) *InputNumber {
	if n != nil && fn != nil {
		n.onBlurFns = append(n.onBlurFns, fn)
	}
	return n
}

// ===== 附加件钩子(由 Input 调用) =====

func (n *InputNumber) headExtraW() int32 {
	if n == nil || !n.controls || n.mode != InputNumberModeSpinner {
		return 0
	}
	return inputNumberBtnSz
}

func (n *InputNumber) tailExtraW() int32 {
	if n == nil || !n.controls {
		return 0
	}
	if n.mode == InputNumberModeSpinner {
		return inputNumberBtnSz
	}
	return inputNumberCtrlW
}

// inputNumberCtrlGeom 计算数字附加件在元素矩形里的按钮矩形(纯几何, 单测可验).
type inputNumberCtrlGeom struct {
	up, down       xc.RECT
	hasUp, hasDown bool
}

func inputNumberControlGeom(rc xc.RECT, mode InputNumberMode, controls bool) inputNumberCtrlGeom {
	if !controls {
		return inputNumberCtrlGeom{}
	}
	cy := rc.Top + (rc.Bottom-rc.Top)/2
	var g inputNumberCtrlGeom
	g.hasUp, g.hasDown = true, true
	if mode == InputNumberModeSpinner {
		g.up = xc.RECT{
			Left: rc.Right - inputEdge - inputNumberBtnSz, Top: cy - inputNumberBtnSz/2,
			Right: rc.Right - inputEdge, Bottom: cy + inputNumberBtnSz/2,
		}
		g.down = xc.RECT{
			Left: rc.Left + inputEdge, Top: cy - inputNumberBtnSz/2,
			Right: rc.Left + inputEdge + inputNumberBtnSz, Bottom: cy + inputNumberBtnSz/2,
		}
		return g
	}
	colR := rc.Right - inputEdge
	colL := colR - inputNumberCtrlW
	top := cy - inputNumberBtnSz/2
	half := inputNumberBtnSz / 2
	g.up = xc.RECT{Left: colL, Top: top, Right: colR, Bottom: top + half}
	g.down = xc.RECT{Left: colL, Top: top + half, Right: colR, Bottom: top + inputNumberBtnSz}
	return g
}

func (n *InputNumber) paintTail(p *xui.Painter, t *xui.Theme, st xui.State, rx, cy int32) int32 {
	if n == nil || !n.controls {
		return rx
	}
	g := inputNumberControlGeom(p.Rc, n.mode, true)
	if n.mode == InputNumberModeSpinner {
		n.paintCtrlButton(p, t, st, partStepUp, n.upIcon, g.up, inputNumberSpinSz, 5)
		return g.up.Left - inputGap
	}
	n.paintCtrlButton(p, t, st, partStepUp, n.upIcon, g.up, inputNumberGlyphSz, 3)
	n.paintCtrlButton(p, t, st, partStepDown, n.downIcon, g.down, inputNumberGlyphSz, 3)
	return g.up.Left - inputGap
}

func (n *InputNumber) paintHead(p *xui.Painter, t *xui.Theme, st xui.State, x, cy int32) int32 {
	if n == nil || !n.controls || n.mode != InputNumberModeSpinner {
		return x
	}
	g := inputNumberControlGeom(p.Rc, n.mode, true)
	n.paintCtrlButton(p, t, st, partStepDown, n.downIcon, g.down, inputNumberSpinSz, 5)
	return g.down.Right + inputTextGap
}

func (n *InputNumber) paintCtrlButton(p *xui.Painter, t *xui.Theme, st xui.State, part inputPart, icon string, rc xc.RECT, glyphSz, radius int32) {
	in := n.Input
	if in == nil {
		return
	}
	enabled := !st.Disabled && !in.readOnly && in.IsEnable()
	cur := decZero
	if n.hasValue {
		cur = n.value
	}
	dim := false
	if part == partStepUp {
		dim = n.hasMax && cur.cmp(n.max) >= 0
	} else {
		dim = n.hasMin && cur.cmp(n.min) <= 0
	}
	if enabled {
		// 命中区无条件登记(含到边界的 dim): 否则点击会落到底下的原生 Edit, 连点变成选字.
		in.parts = append(in.parts, inputPartRect{part: part, rc: rc, dim: dim})
	}
	base := t.MutedForeground
	if st.Disabled {
		base = base.ScaleAlpha(0.5)
	}
	hot := enabled && !dim && in.hover == part
	hv := xui.HoverItem(in.Handle, int32(part), hot)
	if hv > 0 {
		p.FillRound(&rc, t.Accent.ScaleAlpha(hv), radius)
	}
	c := xui.Fade(base, t.AccentForeground, hv)
	if dim {
		c = base.ScaleAlpha(0.4)
	}
	box := xc.RECT{
		Left:   rc.Left + (rc.Right-rc.Left-glyphSz)/2,
		Top:    rc.Top + (rc.Bottom-rc.Top-glyphSz)/2,
		Right:  0,
		Bottom: 0,
	}
	box.Right = box.Left + glyphSz
	box.Bottom = box.Top + glyphSz
	if enabled && !dim && in.pressed == part {
		box.Top += inputSink
		box.Bottom += inputSink
	}
	p.Icon(icon, &box, c, 2)
}
