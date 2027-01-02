package ui

import "testing"

// 卡片间距的取值规则是纯字段逻辑(元素创建/下发放到 demo 视觉验收), 这里测选项语义。

func TestCardSpacingOption(t *testing.T) {
	// 未设置: default = 16, sm = 12
	def := &Card{}
	if got := WithCardSize(CardSizeDefault); got == nil {
		t.Fatal("WithCardSize 返回空选项")
	}
	WithCardSize(CardSizeSm)(def)
	if def.Size() != CardSizeSm {
		t.Fatalf("Size = %v, want CardSizeSm", def.Size())
	}
	if def.TitleSize() != 14 {
		t.Fatalf("sm 标题字号 = %d, want 14", def.TitleSize())
	}

	// WithCardSpacing 记下显式值, 由 NewCard 换算成 Padding(构造需要窗口, 这里只验选项本身)
	c := &Card{}
	WithCardSpacing(24)(c)
	if !c.spacingSet || c.spacing != 24 {
		t.Fatalf("spacing = %d (set=%v), want 24", c.spacing, c.spacingSet)
	}
	if got := c.Spacing(); got != 0 {
		t.Fatalf("未构造时 Spacing 读字段 = %d, want 0", got)
	}
	c.Padding = 32
	if got := c.Spacing(); got != 32 {
		t.Fatalf("Spacing 应回读 Padding, got %d", got)
	}
}

func TestCardFooterPaddingOption(t *testing.T) {
	f := &CardFooter{}
	WithCardFooterPadding(12)(f)
	if f.Padding != 12 {
		t.Fatalf("页脚内边距 = %d, want 12", f.Padding)
	}
}

func TestCardVariantAndFlags(t *testing.T) {
	c := &Card{variant: CardVariantOutlined}
	if c.Variant() != CardVariantOutlined {
		t.Fatalf("默认形态 = %v, want Outlined", c.Variant())
	}
	WithCardVariant(CardVariantInner)(c)
	if c.Variant() != CardVariantInner {
		t.Fatalf("WithCardVariant 后 = %v, want Inner", c.Variant())
	}
	WithCardHoverable()(c)
	if !c.Hoverable() {
		t.Fatal("WithCardHoverable 未生效")
	}
	WithCardLoading()(c)
	if !c.Loading() {
		t.Fatal("WithCardLoading 未生效")
	}
	var nilCard *Card
	if nilCard.Variant() != CardVariantOutlined || nilCard.Hoverable() || nilCard.Loading() {
		t.Fatal("nil 卡片应返回默认值")
	}
}

func TestCardActionCellBoundsAndHit(t *testing.T) {
	const width int32 = 100
	const n = 3
	prev := int32(0)
	for i := 0; i < n; i++ {
		l, r := cardActionCellBounds(i, n, 0, width)
		if l != prev {
			t.Fatalf("第 %d 格左边界 = %d, want %d(须与上一格右边界相接)", i, l, prev)
		}
		if r <= l {
			t.Fatalf("第 %d 格宽 = %d, 应为正", i, r-l)
		}
		for x := l; x < r; x++ {
			if got := cardActionCellAt(x, width, n); got != int32(i) {
				t.Fatalf("cardActionCellAt(%d) = %d, want %d", x, got, i)
			}
		}
		prev = r
	}
	if prev != width {
		t.Fatalf("最后一格右边界 = %d, want %d(须收齐右边缘)", prev, width)
	}
	// 非整除: width 10, 3 格 → [0,3) [3,6) [6,10)
	if l, r := cardActionCellBounds(2, 3, 0, 10); l != 6 || r != 10 {
		t.Fatalf("10/3 第 2 格 = [%d,%d), want [6,10)", l, r)
	}
	if cardActionCellAt(-1, width, n) != -1 || cardActionCellAt(width, width, n) != -1 {
		t.Fatal("越界坐标应返回 -1")
	}
	if cardActionCellAt(0, width, 0) != -1 {
		t.Fatal("0 项应返回 -1")
	}
}
