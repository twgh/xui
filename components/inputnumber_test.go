package ui

import (
	"math"
	"strings"
	"testing"

	"github.com/twgh/xcgui/xc"
	"github.com/twgh/xui/icons"
)

// newInputNumberForTest 构造不带元素句柄的 InputNumber: 数值状态机全部不依赖元素,
// 只有绘制 / 原生 Edit 同步 / 焦点相关方法做了 Input==nil 保护.
func newInputNumberForTest(opts ...InputNumberOption) *InputNumber {
	n := &InputNumber{}
	n.initDefaults()
	for _, o := range opts {
		if o != nil {
			o(n)
		}
	}
	n.finalizeConfig()
	if n.initTextSet {
		n.setValueStringInternal(n.initText)
	} else if n.initValueSet {
		n.applyValue(n.initValue, n.initHas, false, false)
	}
	n.updateOutOfRange()
	return n
}

func TestInputNumberDecParseFormat(t *testing.T) {
	// 解析: 允许 .5 / 1. / 正负号; 尾零归一
	for _, c := range []struct {
		in, trim string
		scale    int
	}{
		{"1.20", "1.2", 1},
		{"-0.050", "-0.05", 2},
		{".5", "0.5", 1},
		{"1.", "1", 0},
		{"+2.500", "2.5", 1},
		{"000", "0", 0},
	} {
		d, ok := parseDec(c.in)
		if !ok {
			t.Fatalf("parseDec(%q) 失败", c.in)
		}
		if got := d.formatTrim(); got != c.trim {
			t.Errorf("parseDec(%q).formatTrim = %q, want %q", c.in, got, c.trim)
		}
		if got := d.decimalPlaces(); got != c.scale {
			t.Errorf("parseDec(%q).decimalPlaces = %d, want %d", c.in, got, c.scale)
		}
	}
	for _, bad := range []string{"", "-", "+", ".", "1.2.3", "abc", "1e3"} {
		if _, ok := parseDec(bad); ok {
			t.Errorf("parseDec(%q) 应失败", bad)
		}
	}

	// 四舍五入(半数远离零)
	rounds := []struct {
		in   string
		prec int
		want string
	}{
		{"1.25", 1, "1.3"},
		{"-1.25", 1, "-1.3"},
		{"1.24", 1, "1.2"},
		{"2.5", 0, "3"},
		{"-2.5", 0, "-3"},
		{"-0.05", 1, "-0.1"},
		{"1.2", 3, "1.2"},
	}
	for _, c := range rounds {
		d, _ := parseDec(c.in)
		if got := d.round(c.prec).formatTrim(); got != c.want {
			t.Errorf("round(%s, %d) = %s, want %s", c.in, c.prec, got, c.want)
		}
	}

	// 定点加减 / 乘 10 无浮点尾巴
	a, _ := parseDec("0.1")
	b, _ := parseDec("0.2")
	if got := a.add(b).formatTrim(); got != "0.3" {
		t.Errorf("0.1 + 0.2 = %s, want 0.3", got)
	}
	if got := a.mulInt(10).formatTrim(); got != "1" {
		t.Errorf("0.1 × 10 = %s, want 1", got)
	}
	c, _ := parseDec("1.2")
	if got := c.sub(c); !got.isZero() {
		t.Errorf("1.2 - 1.2 = %s, want 0", got.formatTrim())
	}

	// 固定小数位保留尾零
	v, _ := parseDec("1.2")
	if got := v.formatFixed(2); got != "1.20" {
		t.Errorf("1.2 formatFixed(2) = %q, want 1.20", got)
	}
	one := decFromInt(1)
	if got := one.formatFixed(1); got != "1.0" {
		t.Errorf("1 formatFixed(1) = %q, want 1.0", got)
	}

	// float64 转换: 合法值按最短十进制; NaN / Inf 拒绝
	if d, ok := decFromFloat(1.2); !ok || d.formatTrim() != "1.2" {
		t.Errorf("decFromFloat(1.2) = %q, %v", d.formatTrim(), ok)
	}
	if _, ok := decFromFloat(math.NaN()); ok {
		t.Error("decFromFloat(NaN) 应失败")
	}
	if _, ok := decFromFloat(math.Inf(1)); ok {
		t.Error("decFromFloat(+Inf) 应失败")
	}
}

func TestInputNumberRangeStepPrecision(t *testing.T) {
	// 默认 step 0.1 → 值 3 显示 "3.0"(step 小数位决定展示精度)
	n := newInputNumberForTest(
		WithInputNumberMin(0), WithInputNumberMax(10), WithInputNumberStep(0.1),
		WithInputNumberValue(3),
	)
	if v, ok := n.Value(); !ok || v != 3 {
		t.Fatalf("初始值 = %v, %v", v, ok)
	}
	if n.text != "3.0" {
		t.Fatalf("初始展示 = %q, want 3.0", n.text)
	}

	var changes []float64
	var infos []InputNumberStepInfo
	n.OnChange(func(v float64, has bool) {
		if has {
			changes = append(changes, v)
		}
	})
	n.OnStep(func(v float64, info InputNumberStepInfo) { infos = append(infos, info) })

	n.stepBy(true, InputNumberEmitterHandler, false)
	if v, _ := n.Value(); v != 3.1 {
		t.Fatalf("+0.1 后 = %v, want 3.1", v)
	}
	if len(changes) != 1 || changes[0] != 3.1 {
		t.Fatalf("OnChange = %v, want [3.1]", changes)
	}
	if len(infos) != 1 || infos[0].Offset != 0.1 || infos[0].Type != InputNumberStepUp || infos[0].Emitter != InputNumberEmitterHandler {
		t.Fatalf("OnStep info = %+v", infos)
	}
	// Shift 步进 = 10× step
	n.stepBy(true, InputNumberEmitterKeyboard, true)
	if v, _ := n.Value(); v != 4.1 {
		t.Fatalf("Shift +1 后 = %v, want 4.1", v)
	}
	if infos[len(infos)-1].Offset != 1 || infos[len(infos)-1].Emitter != InputNumberEmitterKeyboard {
		t.Fatalf("Shift OnStep = %+v", infos[len(infos)-1])
	}

	// 边界: 到 max 不再步进也不回调; 往下可以
	n.SetValue(10)
	before := len(changes)
	stepsBefore := len(infos)
	n.stepBy(true, InputNumberEmitterHandler, false)
	if v, _ := n.Value(); v != 10 || len(changes) != before || len(infos) != stepsBefore {
		t.Fatalf("max 边界不应步进: v=%v changes=%d steps=%d", v, len(changes), len(infos))
	}
	n.stepBy(false, InputNumberEmitterWheel, false)
	if v, _ := n.Value(); v != 9.9 {
		t.Fatalf("max 下步 = %v, want 9.9", v)
	}
	if infos[len(infos)-1].Type != InputNumberStepDown || infos[len(infos)-1].Emitter != InputNumberEmitterWheel {
		t.Fatalf("down OnStep = %+v", infos[len(infos)-1])
	}

	// step 只作用于步进: 手输 33(min 0 step 10)提交后不吸附到 30
	s := newInputNumberForTest(WithInputNumberMin(0), WithInputNumberStep(10))
	var sv []float64
	s.OnChange(func(v float64, has bool) { sv = append(sv, v) })
	s.onTextChanged("33")
	s.commit()
	if v, _ := s.Value(); v != 33 {
		t.Fatalf("手输 33 提交后 = %v, want 33(不吸附刻度)", v)
	}
	if s.text != "33" {
		t.Fatalf("展示 = %q, want 33", s.text)
	}

	// 精度: 显式 precision 固定小数位; 键入中不取整, 提交取整
	p := newInputNumberForTest(WithInputNumberPrecision(2), WithInputNumberValue(1))
	if p.text != "1.00" {
		t.Fatalf("precision 2 展示 = %q, want 1.00", p.text)
	}
	var pv []float64
	p.OnChange(func(v float64, has bool) { pv = append(pv, v) })
	p.onTextChanged("1.234")
	if len(pv) != 1 || pv[0] != 1.234 {
		t.Fatalf("键入 1.234 应即时回调原值, got %v", pv)
	}
	p.commit()
	if v, _ := p.Value(); v != 1.23 || p.text != "1.23" {
		t.Fatalf("提交后 = %v / %q, want 1.23 / 1.23", v, p.text)
	}
	if len(pv) != 2 || pv[1] != 1.23 {
		t.Fatalf("提交取整应回调 1.23, got %v", pv)
	}
	// 四舍五入 1.25 → 1.3(precision 1)
	p2 := newInputNumberForTest(WithInputNumberPrecision(1))
	p2.onTextChanged("1.25")
	p2.commit()
	if v, _ := p2.Value(); v != 1.3 {
		t.Fatalf("1.25 提交 = %v, want 1.3", v)
	}

	// 提交夹取: 输入 99 超范围时不回调不夹取, 提交夹到 10 并回调
	c := newInputNumberForTest(WithInputNumberMin(0), WithInputNumberMax(10))
	var cv []float64
	c.OnChange(func(v float64, has bool) {
		if has {
			cv = append(cv, v)
		}
	})
	c.onTextChanged("99")
	if len(cv) != 0 {
		t.Fatalf("超范围键入不应回调, got %v", cv)
	}
	if c.HasValue() {
		t.Fatal("超范围键入不应更新值")
	}
	c.commit()
	if v, _ := c.Value(); v != 10 || c.text != "10" {
		t.Fatalf("提交夹取 = %v / %q, want 10 / 10", v, c.text)
	}
	if len(cv) != 1 || cv[0] != 10 {
		t.Fatalf("提交夹取回调 = %v, want [10]", cv)
	}
}

func TestInputNumberTypingBlur(t *testing.T) {
	n := newInputNumberForTest(WithInputNumberMin(1), WithInputNumberMax(10))
	var vals []string
	n.OnChangeString(func(v string, has bool) {
		if has {
			vals = append(vals, v)
		} else {
			vals = append(vals, "<empty>")
		}
	})

	n.onTextChanged("5")
	if v, _ := n.Value(); v != 5 || len(vals) != 1 || vals[0] != "5" {
		t.Fatalf("键入 5: v=%v vals=%v", v, vals)
	}
	// "5." 解析为 5, 与当前值相同 → 不重复回调
	n.onTextChanged("5.")
	if len(vals) != 1 {
		t.Fatalf("5. 不应重复回调: %v", vals)
	}
	// 非法文本不改值不回调
	n.onTextChanged("abc")
	if v, _ := n.Value(); v != 5 || len(vals) != 1 {
		t.Fatalf("非法文本不应改值: v=%v vals=%v", v, vals)
	}
	// 超范围键入不改值不回调
	n.onTextChanged("99")
	if v, _ := n.Value(); v != 5 || len(vals) != 1 {
		t.Fatalf("超范围键入不应改值: v=%v vals=%v", v, vals)
	}
	// 失焦: 非法文本回退到最近有效值 5
	n.text = "abc"
	n.onBlur()
	if n.text != "5" || len(vals) != 1 {
		t.Fatalf("非法文本失焦回退: text=%q vals=%v", n.text, vals)
	}

	// 清空文本 → 回调空值
	n.onTextChanged("")
	if n.HasValue() || len(vals) != 2 || vals[1] != "<empty>" {
		t.Fatalf("清空文本: has=%v vals=%v", n.HasValue(), vals)
	}

	// changeOnBlur=false: 失焦不提交不改写
	nb := newInputNumberForTest(WithInputNumberMin(0), WithInputNumberMax(10), WithInputNumberChangeOnBlur(false))
	nb.onTextChanged("99")
	nb.onBlur()
	if nb.HasValue() || nb.text != "99" {
		t.Fatalf("changeOnBlur=false 不应提交: has=%v text=%q", nb.HasValue(), nb.text)
	}

	// Enter 提交 + OnPressEnter
	ne := newInputNumberForTest(WithInputNumberMin(0), WithInputNumberMax(10))
	entered := 0
	ne.OnPressEnter(func() { entered++ })
	ne.onTextChanged("99")
	ne.onKeyDown(0, 0x0D, 0, nil)
	if v, _ := ne.Value(); v != 10 || entered != 1 {
		t.Fatalf("Enter 提交: v=%v entered=%d", v, entered)
	}

	// 键盘开关: keyboard=false 时 ↑↓ 不步进, Enter 仍提交
	nk := newInputNumberForTest(WithInputNumberKeyboard(false), WithInputNumberValue(3))
	nk.onKeyDown(0, 0x26, 0, nil)
	if v, _ := nk.Value(); v != 3 {
		t.Fatalf("keyboard=false 不应步进: v=%v", v)
	}
	nk.onKeyDown(0, 0x28, 0, nil)
	if v, _ := nk.Value(); v != 3 {
		t.Fatalf("keyboard=false 不应步进: v=%v", v)
	}
}

func TestInputNumberStringMode(t *testing.T) {
	n := newInputNumberForTest(
		WithInputNumberStringMode(),
		WithInputNumberMinString("0"),
		WithInputNumberMaxString("10"),
		WithInputNumberStepString("0.00000000000001"),
		WithInputNumberValueString("1"),
	)
	if !n.StringMode() {
		t.Fatal("StringMode 应为 true")
	}
	if got := n.ValueString(); got != "1" {
		t.Fatalf("ValueString = %q, want 1", got)
	}
	if n.text != "1.00000000000000" {
		t.Fatalf("高精度展示 = %q, want 1.00000000000000", n.text)
	}
	var last string
	n.OnChangeString(func(v string, has bool) { last = v })
	for i := 0; i < 100; i++ {
		n.stepBy(true, InputNumberEmitterKeyboard, false)
	}
	if got := n.ValueString(); got != "1.000000000001" {
		t.Fatalf("连步 100 次 1e-14 = %q, want 1.000000000001", got)
	}
	if last != "1.000000000001" {
		t.Fatalf("OnChangeString 最后一次 = %q", last)
	}
	if f, _ := n.Value(); f < 1.0000000000009 || f > 1.0000000000011 {
		t.Fatalf("float64 近似 = %v", f)
	}
	// 上界夹取(字符串 max)
	n.SetValueString("9.99999999999999")
	n.stepBy(true, InputNumberEmitterHandler, false)
	if got := n.ValueString(); got != "10" {
		t.Fatalf("夹到 max = %q, want 10", got)
	}
	// 超出 max 的受控值不夹取, 标 OutOfRange
	n.SetValueString("12.5")
	if got := n.ValueString(); got != "12.5" || !n.OutOfRange() {
		t.Fatalf("超范围受控值: %q out=%v", got, n.OutOfRange())
	}
}

func TestInputNumberFormatParser(t *testing.T) {
	// formatter 展示 / parser 还原; 键入中不重写文本, 失焦才格式化
	n := newInputNumberForTest(
		WithInputNumberValue(1000),
		WithInputNumberFormatter(func(value string, info InputNumberFormatInfo) string {
			return "$ " + value
		}),
		WithInputNumberParser(func(text string) string {
			return strings.TrimSpace(strings.TrimPrefix(text, "$ "))
		}),
	)
	if n.text != "$ 1000" {
		t.Fatalf("初始格式化 = %q, want $ 1000", n.text)
	}
	var got float64
	n.OnChange(func(v float64, has bool) { got = v })
	n.onTextChanged("$ 2000")
	if got != 2000 {
		t.Fatalf("parser 还原 = %v, want 2000", got)
	}
	if n.text != "$ 2000" {
		t.Fatalf("键入中不应重写文本: %q", n.text)
	}
	n.onBlur()
	if n.text != "$ 2000" {
		t.Fatalf("失焦后格式化 = %q, want $ 2000", n.text)
	}

	// 默认解析: 剥掉货币符号 / 千分位 / 空白, 保留字母让解析失败
	d := newInputNumberForTest(WithInputNumberValue(1))
	d.onTextChanged("$ 1,234 ")
	if v, _ := d.Value(); v != 1234 {
		t.Fatalf("默认解析千分位 = %v, want 1234", v)
	}
	d.onTextChanged("12abc")
	if v, _ := d.Value(); v != 1234 {
		t.Fatalf("字母应解析失败: v=%v", v)
	}

	// decimalSeparator: 展示与解析都用 ","
	s := newInputNumberForTest(
		WithInputNumberDecimalSeparator(","), WithInputNumberStep(0.5),
		WithInputNumberPrecision(2), WithInputNumberValue(1.5),
	)
	if s.text != "1,50" {
		t.Fatalf("小数分隔符展示 = %q, want 1,50", s.text)
	}
	s.onTextChanged("2,5")
	if v, _ := s.Value(); v != 2.5 {
		t.Fatalf("逗号解析 = %v, want 2.5", v)
	}
	s.commit()
	if s.text != "2,50" {
		t.Fatalf("提交后展示 = %q, want 2,50", s.text)
	}

	// formatter 不处理键入: 键入后失焦才变回格式化文本
	f := newInputNumberForTest(
		WithInputNumberValue(1),
		WithInputNumberFormatter(func(value string, info InputNumberFormatInfo) string {
			return "[" + value + "]"
		}),
	)
	if f.text != "[1]" {
		t.Fatalf("初始 = %q", f.text)
	}
	f.onTextChanged("2")
	if f.text != "2" {
		t.Fatalf("键入中应保留原文: %q", f.text)
	}
	f.onBlur()
	if f.text != "[2]" {
		t.Fatalf("失焦格式化 = %q, want [2]", f.text)
	}
}

func TestInputNumberClearWheel(t *testing.T) {
	// 值为 0 也可以清除; 回调顺序 OnChange(false) → OnClear; 程序化 Clear 不回调
	n := newInputNumberForTest(WithInputNumberClear(), WithInputNumberValue(0))
	if n.text != "0" {
		t.Fatalf("0 值展示 = %q, want 0", n.text)
	}
	var order []string
	n.OnChange(func(v float64, has bool) {
		if has {
			order = append(order, "change-true")
		} else {
			order = append(order, "change-false")
		}
	})
	n.OnChangeString(func(v string, has bool) {
		if !has && v == "" {
			order = append(order, "change-string-empty")
		}
	})
	n.OnClear(func() { order = append(order, "clear") })
	// 模拟 Input.activate(partClear): 清空文本 → emitChange → onClearClick
	n.onTextChanged("")
	n.fireClear()
	want := "change-false,change-string-empty,clear"
	if got := strings.Join(order, ","); got != want {
		t.Fatalf("清除回调顺序 = %s, want %s", got, want)
	}
	if n.HasValue() {
		t.Fatal("清除后应无值")
	}
	// 程序化 Clear 不回调
	n.SetValue(5)
	order = order[:0]
	n.Clear()
	if n.HasValue() || len(order) != 0 {
		t.Fatalf("程序化 Clear 不应回调: has=%v order=%v", n.HasValue(), order)
	}

	// 滚轮: 累加满 120 走一步, 反向先清零累计
	w := newInputNumberForTest(WithInputNumberChangeOnWheel(), WithInputNumberValue(1))
	var emitters []InputNumberEmitter
	w.OnStep(func(v float64, info InputNumberStepInfo) { emitters = append(emitters, info.Emitter) })
	if w.applyWheelDelta(60) {
		t.Fatal("60 增量不应步进")
	}
	if v, _ := w.Value(); v != 1 {
		t.Fatalf("未满一档不应改值: %v", v)
	}
	if !w.applyWheelDelta(60) {
		t.Fatal("再 60 应满一档步进")
	}
	if v, _ := w.Value(); v != 2 {
		t.Fatalf("滚轮上滚 = %v, want 2", v)
	}
	if len(emitters) != 1 || emitters[0] != InputNumberEmitterWheel {
		t.Fatalf("emitter = %v, want wheel", emitters)
	}
	// 反向先清零: 先 +60 再 -60 不步进
	w.applyWheelDelta(60)
	if w.applyWheelDelta(-60) {
		t.Fatal("反向滚动应清零累计, 不步进")
	}
	if w.applyWheelDelta(-120) != true {
		t.Fatal("-120 应下步一档")
	}
	if v, _ := w.Value(); v != 1 {
		t.Fatalf("滚轮下滚 = %v, want 1", v)
	}
}

func TestInputNumberOptionsField(t *testing.T) {
	// 默认值
	d := newInputNumberForTest()
	if _, ok := d.Min(); ok {
		t.Fatal("默认不应有 min")
	}
	if _, ok := d.Max(); ok {
		t.Fatal("默认不应有 max")
	}
	if d.Step() != 1 || d.Precision() != -1 || d.StringMode() || d.OutOfRange() || d.Invalid() {
		t.Fatalf("默认配置异常: step=%v prec=%d", d.Step(), d.Precision())
	}
	if d.tailExtraW() != inputNumberCtrlW || d.headExtraW() != 0 {
		t.Fatalf("默认附加件宽: tail=%d head=%d", d.tailExtraW(), d.headExtraW())
	}
	// 拨轮默认图标换成 plus / minus; 自定义图标优先
	sp := newInputNumberForTest(WithInputNumberMode(InputNumberModeSpinner))
	if sp.headExtraW() != inputNumberBtnSz || sp.tailExtraW() != inputNumberBtnSz {
		t.Fatalf("拨轮附加件宽: head=%d tail=%d", sp.headExtraW(), sp.tailExtraW())
	}
	if sp.upIcon != icons.IconPlus || sp.downIcon != icons.IconMinus {
		t.Fatal("拨轮默认图标应为 plus / minus")
	}
	sp2 := newInputNumberForTest(WithInputNumberMode(InputNumberModeSpinner), WithInputNumberControlIcons(icons.IconArrowUp, icons.IconArrowDown))
	if sp2.upIcon != icons.IconArrowUp || sp2.downIcon != icons.IconArrowDown {
		t.Fatal("自定义图标应覆盖拨轮默认")
	}
	// controls=false 不占位
	noCtrl := newInputNumberForTest(WithInputNumberControls(false))
	if noCtrl.tailExtraW() != 0 || noCtrl.headExtraW() != 0 {
		t.Fatal("controls=false 不应占位")
	}

	// 程序化 SetValue / SetValueString 不回调, 超范围不夹取
	n := newInputNumberForTest(WithInputNumberMax(10))
	cb := 0
	n.OnChange(func(v float64, has bool) { cb++ })
	n.OnChangeString(func(v string, has bool) { cb++ })
	n.OnStep(func(v float64, info InputNumberStepInfo) { cb++ })
	n.SetValue(99)
	if v, _ := n.Value(); v != 99 || !n.OutOfRange() || cb != 0 {
		t.Fatalf("SetValue(99): v=%v out=%v cb=%d", v, n.OutOfRange(), cb)
	}
	// 动态改界不回调, 只重算超范围
	n.SetMax(100)
	if n.OutOfRange() || cb != 0 {
		t.Fatalf("SetMax(100) 后 out=%v cb=%d", n.OutOfRange(), cb)
	}
	n.SetMin(120)
	if !n.OutOfRange() || cb != 0 {
		t.Fatalf("SetMin(120) 后 out=%v cb=%d", n.OutOfRange(), cb)
	}
	n.SetValueString("12.50")
	if n.ValueString() != "12.5" || cb != 0 {
		t.Fatalf("SetValueString: %q cb=%d", n.ValueString(), cb)
	}
	// 步进在超范围值上会被夹回范围并回调
	sc := newInputNumberForTest(WithInputNumberMax(10), WithInputNumberValue(99))
	scb := 0
	sc.OnChange(func(v float64, has bool) { scb++ })
	sc.stepBy(false, InputNumberEmitterHandler, false)
	if v, _ := sc.Value(); v != 10 || scb == 0 || sc.OutOfRange() {
		t.Fatalf("超范围值下步应夹回 10: v=%v cb=%d out=%v", v, scb, sc.OutOfRange())
	}

	// Field 集成
	f := newInputNumberForTest(WithInputNumberValue(3))
	if f.FieldValue() != "3" || f.FieldDisabled() {
		t.Fatalf("FieldValue=%q FieldDisabled=%v", f.FieldValue(), f.FieldDisabled())
	}
	f.SetFieldState(true, true)
	if !f.Invalid() || !f.Disabled() || !f.FieldDisabled() {
		t.Fatalf("SetFieldState: invalid=%v disabled=%v", f.Invalid(), f.Disabled())
	}
	f.SetFieldState(false, false)
	if f.Invalid() || f.Disabled() {
		t.Fatal("SetFieldState 清除失败")
	}
	f.Clear()
	if f.FieldValue() != "" {
		t.Fatalf("清空后 FieldValue=%q", f.FieldValue())
	}

	// 初始选项: 后写的 ValueString 覆盖先前的 Value
	o := newInputNumberForTest(WithInputNumberValue(1), WithInputNumberValueString("2.5"))
	if o.ValueString() != "2.5" {
		t.Fatalf("初始值 = %q, want 2.5", o.ValueString())
	}
	// nil 接收者安全
	var nilNum *InputNumber
	if nilNum.ValueString() != "" || nilNum.Disabled() != true || nilNum.HasValue() {
		t.Fatal("nil 接收者行为异常")
	}
	nilNum.SetValue(1)
	nilNum.Clear()
	nilNum.OnChange(nil)
}

func TestInputNumberControlGeom(t *testing.T) {
	rc := xc.RECT{Left: 0, Top: 0, Right: 200, Bottom: 32}
	g := inputNumberControlGeom(rc, InputNumberModeInput, true)
	if !g.hasUp || !g.hasDown {
		t.Fatal("默认形态应有上下按钮")
	}
	if g.up != (xc.RECT{Left: 174, Top: 4, Right: 194, Bottom: 16}) {
		t.Errorf("up 矩形 = %+v", g.up)
	}
	if g.down != (xc.RECT{Left: 174, Top: 16, Right: 194, Bottom: 28}) {
		t.Errorf("down 矩形 = %+v", g.down)
	}
	sp := inputNumberControlGeom(rc, InputNumberModeSpinner, true)
	if sp.up != (xc.RECT{Left: 170, Top: 4, Right: 194, Bottom: 28}) {
		t.Errorf("拨轮 up 矩形 = %+v", sp.up)
	}
	if sp.down != (xc.RECT{Left: 6, Top: 4, Right: 30, Bottom: 28}) {
		t.Errorf("拨轮 down 矩形 = %+v", sp.down)
	}
	none := inputNumberControlGeom(rc, InputNumberModeInput, false)
	if none.hasUp || none.hasDown {
		t.Fatal("controls=false 不应有按钮矩形")
	}
}
