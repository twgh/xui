package main

import (
	"bytes"
	_ "embed"
	"image"
	"image/color"
	_ "image/png"

	"github.com/twgh/xcgui/common"
	"github.com/twgh/xcgui/wapi"
)

// demoAvatarPNG 是演示头像; 用 embed 而不是运行时读 demo/assets, 这样
// `go run github.com/twgh/xui/demo@latest` 在任意工作目录下也能显示图片。
//
//go:embed assets/avatar.png
var demoAvatarPNG []byte

func demoAvatar() image.Image {
	img, _, err := image.Decode(bytes.NewReader(demoAvatarPNG))
	if err != nil {
		return nil
	}
	return img
}

// demoCover 生成一张 480×180 的横向渐变封面, 用来演示 Card.ImageData 的封面槽(不依赖额外资源)。
func demoCover() image.Image {
	const w, h = 480, 180
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			f := float64(x) / float64(w-1)
			g := float64(y) / float64(h-1)
			shade := 0.86 + 0.14*(1-g)
			r := uint8((125 + 42*f) * shade)
			gg := uint8((211 - 72*f) * shade)
			b := uint8((252 - 2*f) * shade)
			img.SetRGBA(x, y, color.RGBA{R: r, G: gg, B: b, A: 255})
		}
	}
	return img
}

// demoAppIcon 从 exe 的 APP 图标资源加载大图标: 任务栏 / Alt+Tab / 托盘共用。
// 资源由 winres/winres.json 经 `xc res make` 生成 .syso 编进程序, 不用运行时写临时文件。
// LR_SHARED 加载的图标归系统共享管理, 不应 DestroyIcon。
func demoAppIcon() uintptr {
	return wapi.LoadImageW(wapi.GetModuleHandleW(""), common.StrPtr("APP"),
		wapi.IMAGE_ICON, 0, 0, wapi.LR_SHARED|wapi.LR_DEFAULTSIZE)
}

// demoAppSmallIcon 加载任务栏预览窗口左上角的小图标(也会影响任务管理器)。
func demoAppSmallIcon() uintptr {
	return wapi.LoadImageW(wapi.GetModuleHandleW(""), common.StrPtr("APP"),
		wapi.IMAGE_ICON, 24, 24, wapi.LR_SHARED)
}

// demoImageSamples 缓存三张演示用示意图(480×300 横图 / 280×400 竖图 / 560×200 宽图)。
// 画上不对称色块与渐变, 方便肉眼确认预览里的旋转 / 翻转 / 缩放是否正确。
var demoImageSamples [3]image.Image

func demoImageSample(kind int) image.Image {
	if kind < 0 || kind > 2 {
		kind = 0
	}
	if img := demoImageSamples[kind]; img != nil {
		return img
	}
	var w, h int
	switch kind {
	case 0:
		w, h = 480, 300
	case 1:
		w, h = 280, 400
	default:
		w, h = 560, 200
	}
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		g := float64(y) / float64(h-1)
		for x := 0; x < w; x++ {
			f := float64(x) / float64(w-1)
			var r, gg, b float64
			switch kind {
			case 0: // 蓝 → 青 横向渐变
				r, gg, b = 60+40*(1-g), 120+70*f, 220-20*f
			case 1: // 绿 → 蓝 纵向渐变
				r, gg, b = 50+60*f, 170-60*g, 130+80*g
			default: // 紫 → 橙 横向渐变
				r, gg, b = 140+90*f, 80+60*f, 200-120*f
			}
			img.SetRGBA(x, y, color.RGBA{R: uint8(r), G: uint8(gg), B: uint8(b), A: 255})
		}
	}
	// 左上角色块 + 右下角圆: 方向标记(翻转 / 旋转 / 裁剪都能看出来)
	sq := w / 5
	if sq < 40 {
		sq = 40
	}
	for y := 0; y < sq && y < h; y++ {
		for x := 0; x < sq && x < w; x++ {
			img.SetRGBA(x, y, color.RGBA{R: 255, G: 196, B: 60, A: 255})
		}
	}
	cx, cy := w*4/5, h*3/4
	rad := h / 6
	if rad < 18 {
		rad = 18
	}
	for y := cy - rad; y <= cy+rad; y++ {
		for x := cx - rad; x <= cx+rad; x++ {
			if x < 0 || y < 0 || x >= w || y >= h {
				continue
			}
			dx, dy := x-cx, y-cy
			if dx*dx+dy*dy <= rad*rad {
				img.SetRGBA(x, y, color.RGBA{R: 250, G: 250, B: 250, A: 255})
			}
		}
	}
	demoImageSamples[kind] = img
	return img
}
