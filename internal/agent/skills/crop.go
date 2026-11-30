package skills

import (
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"os"
	"strconv"
	"strings"

	_ "image/gif"  // 注册 GIF 解码
	_ "image/jpeg" // 注册 JPEG 解码
)

// ---------------------------------------------------------------------------
// 图片裁剪（Crop）
//
// 从一张图片中裁出指定区域，生成新图。四种定位方式（可组合，优先级从高到低）：
//   1) 宽高比 ar：按目标比例取最大居中矩形（如 1:1 / 16:9 / 9:16），gravity 决定锚点；
//   2) 百分比 px/py/pw/ph：相对源图宽高的 0~100（或 0~1）；
//   3) 九宫格锚点 pos + 偏移 ox/oy：把裁剪框钉到源图对应锚点；
//   4) 绝对像素 x/y/w/h（默认行为，完全向后兼容）。
//
// 裁剪框超出源图的部分会被夹紧到边界；w/h 省略时取「从落点到边缘」的剩余尺寸。
// ---------------------------------------------------------------------------

// CropSpec 描述一次裁剪的取景意图。
type CropSpec struct {
	// 绝对像素（左上原点）。
	X, Y, W, H int

	// 宽高比裁剪：如 "1:1" "16:9" "4:3" "9:16"。设置后忽略 w/h，取最大内接矩形。
	AR string
	// gravity 是宽高比裁剪时的锚点（center/tl/tc/tr/ml/mc/mr/bl/bc/br），默认 center。
	Gravity string

	// 九宫格锚点（复用 position.go 的别名体系）。
	Pos    string
	OX, OY int
	Inset  int

	// 百分比坐标（0~100 或 0~1）。
	PX, PY, PW, PH float64
	HasPX, HasPY   bool
	HasPW, HasPH   bool
}

// CropRect 把裁剪意图换算成源图上的绝对像素矩形，并夹紧到边界。
// srcW/srcH 为源图尺寸。返回的矩形一定落在 [0,0,srcW,srcH] 内且宽高 ≥1。
func CropRect(c CropSpec, srcW, srcH int) image.Rectangle {
	if srcW < 1 || srcH < 1 {
		return image.Rectangle{}
	}

	// 先按「绝对/百分比/锚点」求一个基础框 (x,y,w,h)。
	x, y, w, h := c.X, c.Y, c.W, c.H

	// 百分比尺寸/坐标。
	if c.HasPW {
		w = pctVal(c.PW, float64(srcW))
	}
	if c.HasPH {
		h = pctVal(c.PH, float64(srcH))
	}
	if c.HasPX {
		x = pctVal(c.PX, float64(srcW))
	}
	if c.HasPY {
		y = pctVal(c.PY, float64(srcH))
	}

	// 九宫格锚点：锚点只用于裁剪框定位（与 position.go 语义一致）。
	if a := normAnchor(c.Pos); a != "" {
		pos := ResolvePosition(PositionSpec{Pos: c.Pos, OX: c.OX, OY: c.OY, Inset: c.Inset},
			x, y, w, h, srcW, srcH)
		x, y, w, h = pos.X, pos.Y, pos.W, pos.H
	} else {
		x += c.OX
		y += c.OY
	}

	// 宽高比：取满足 ar 的最大内接矩形，再按 gravity 在源图内定位。
	if ar, ok := parseAspect(c.AR); ok {
		cw, ch := fitAspectRect(srcW, srcH, ar)
		g := normAnchor(c.Gravity)
		if g == "" {
			g = "mc"
		}
		switch g[1] { // 水平分量
		case 'l':
			x = 0
		case 'c':
			x = (srcW - cw) / 2
		case 'r':
			x = srcW - cw
		}
		switch g[0] { // 垂直分量
		case 't':
			y = 0
		case 'm':
			y = (srcH - ch) / 2
		case 'b':
			y = srcH - ch
		}
		w, h = cw, ch
	}

	// w/h 省略：取从落点到边缘的剩余尺寸（至少 1）。
	if w <= 0 {
		w = srcW - x
	}
	if h <= 0 {
		h = srcH - y
	}

	// 夹紧到源图边界。
	if x < 0 {
		x = 0
	}
	if y < 0 {
		y = 0
	}
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	if x+w > srcW {
		w = srcW - x
	}
	if y+h > srcH {
		h = srcH - y
	}
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	return image.Rect(x, y, x+w, y+h)
}

// parseAspect 解析 "w:h" 形式的宽高比，返回 w/h 浮点数。
func parseAspect(s string) (float64, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, false
	}
	parts := strings.Split(strings.ReplaceAll(s, "：", ":"), ":")
	if len(parts) != 2 {
		return 0, false
	}
	w, e1 := strconv.ParseFloat(strings.TrimSpace(parts[0]), 64)
	h, e2 := strconv.ParseFloat(strings.TrimSpace(parts[1]), 64)
	if e1 != nil || e2 != nil || w <= 0 || h <= 0 {
		return 0, false
	}
	return w / h, true
}

// fitAspectRect 在 srcW×srcH 内取满足 ar=w/h 的最大内接矩形尺寸。
func fitAspectRect(srcW, srcH int, ar float64) (int, int) {
	if float64(srcW)/float64(srcH) > ar {
		// 源图更宽 → 以高为准，裁宽度。
		h := srcH
		w := int(float64(h)*ar + 0.5)
		if w > srcW {
			w = srcW
		}
		return w, h
	}
	// 源图更高 → 以宽为准，裁高度。
	w := srcW
	h := int(float64(w)/ar + 0.5)
	if h > srcH {
		h = srcH
	}
	return w, h
}

// CropImage 从 srcPath 读取图片，按 spec 裁剪，写到 dstPath，返回产物路径。
// 输出始终为 PNG（无损，便于后续作为图层无损合成）。
func CropImage(srcPath, dstPath string, spec CropSpec) (string, error) {
	src, err := LoadImage(srcPath)
	if err != nil {
		return "", fmt.Errorf("读取源图失败: %w", err)
	}
	b := src.Bounds()
	rect := CropRect(spec, b.Dx(), b.Dy())

	cropped := image.NewRGBA(image.Rect(0, 0, rect.Dx(), rect.Dy()))
	draw.Draw(cropped, cropped.Bounds(), src, rect.Min, draw.Src)

	f, err := os.Create(dstPath)
	if err != nil {
		return "", fmt.Errorf("创建裁剪产物失败: %w", err)
	}
	defer f.Close()
	if err := png.Encode(f, cropped); err != nil {
		return "", fmt.Errorf("编码裁剪产物失败: %w", err)
	}
	return dstPath, nil
}
