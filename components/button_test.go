package ui

import (
	"testing"

	"github.com/twgh/xui"
)

// 虚线按钮靠彩度区分"自定义彩色主色"与默认灰阶主色: 彩色主色悬停转主色,
// 灰阶主色(亮色近黑 / 暗色近白)悬停改用 ring 档, 否则会亮成一条纯白/纯黑线。
func TestColorSpread(t *testing.T) {
	cases := []struct {
		hex  string
		want int
	}{
		{"#e5e5e5", 0},
		{"#171717", 0},
		{"#000000", 0},
		{"#22c55e", 0xA3}, // g=197, b=94, r=34 → 163
		{"#2563eb", 0xc6}, // r=37, g=99, b=235 → 198
	}
	for _, c := range cases {
		if got := colorSpread(xui.Hex(c.hex)); got != c.want {
			t.Errorf("colorSpread(%s) = %d, want %d", c.hex, got, c.want)
		}
	}
	// 全透明色不应被当成彩色
	if got := colorSpread(xui.Hex("#22c55e").WithAlpha(0)); got != 0 {
		t.Errorf("colorSpread(transparent) = %d, want 0", got)
	}
}

// Height 是固定高行留按压空间的依据(行高 = Height() + 1), 数值必须与预设一致。
func TestButtonSizeHeight(t *testing.T) {
	cases := []struct {
		size ButtonSize
		want int32
	}{
		{ButtonSizeXs, 24},
		{ButtonSizeSm, 28},
		{ButtonSizeDefault, 32},
		{ButtonSizeLg, 36},
		{ButtonSizeIcon, 32},
		{ButtonSizeIconXs, 24},
		{ButtonSizeIconSm, 28},
		{ButtonSizeIconLg, 36},
		{ButtonSize(99), 32}, // 未知值按 Default
	}
	for _, c := range cases {
		if got := c.size.Height(); got != c.want {
			t.Errorf("ButtonSize(%d).Height() = %d, want %d", c.size, got, c.want)
		}
	}
}