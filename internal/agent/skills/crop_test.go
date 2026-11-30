package skills

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func TestCropRectAbsolute(t *testing.T) {
	r := CropRect(CropSpec{X: 100, Y: 200, W: 300, H: 400}, 1000, 1000)
	if r.Min.X != 100 || r.Min.Y != 200 || r.Dx() != 300 || r.Dy() != 400 {
		t.Fatalf("绝对裁剪: got %+v", r)
	}
}

func TestCropRectClamp(t *testing.T) {
	// 超出右/下边界应夹紧。
	r := CropRect(CropSpec{X: 900, Y: 900, W: 400, H: 400}, 1000, 1000)
	if r.Max.X != 1000 || r.Max.Y != 1000 {
		t.Fatalf("边界夹紧: got %+v", r)
	}
	// 负起点夹紧到 0。
	r = CropRect(CropSpec{X: -50, Y: -50, W: 200, H: 200}, 1000, 1000)
	if r.Min.X != 0 || r.Min.Y != 0 {
		t.Fatalf("负起点夹紧: got %+v", r)
	}
}

func TestCropRectPercent(t *testing.T) {
	// 中央 50%×50%。
	r := CropRect(CropSpec{
		PX: 25, PY: 25, PW: 50, PH: 50,
		HasPX: true, HasPY: true, HasPW: true, HasPH: true,
	}, 1000, 2000)
	if r.Min.X != 250 || r.Min.Y != 500 || r.Dx() != 500 || r.Dy() != 1000 {
		t.Fatalf("百分比裁剪: got %+v", r)
	}
}

func TestCropRectAnchor(t *testing.T) {
	// 右下角钉住、200×200、inset 100。
	r := CropRect(CropSpec{Pos: "br", W: 200, H: 200, Inset: 100}, 1000, 2000)
	if r.Max.X != 900 || r.Max.Y != 1900 || r.Dx() != 200 {
		t.Fatalf("锚点裁剪 br: got %+v", r)
	}
	// 顶部居中。
	r = CropRect(CropSpec{Pos: "tc", W: 400, H: 100, Inset: 50}, 1000, 2000)
	if r.Min.X != 300 || r.Min.Y != 50 {
		t.Fatalf("锚点裁剪 tc: got %+v", r)
	}
}

func TestCropRectAspect(t *testing.T) {
	// 1000×1000 取 1:1 → 整张。
	r := CropRect(CropSpec{AR: "1:1"}, 1000, 1000)
	if r.Dx() != 1000 || r.Dy() != 1000 {
		t.Fatalf("1:1 方形: got %+v", r)
	}
	// 1920×1080 取 1:1 → 1080×1080 居中，x=(1920-1080)/2=420。
	r = CropRect(CropSpec{AR: "1:1"}, 1920, 1080)
	if r.Dx() != 1080 || r.Dy() != 1080 || r.Min.X != 420 || r.Min.Y != 0 {
		t.Fatalf("1:1 居中裁: got %+v", r)
	}
	// 1000×2000 取 9:16 → 宽1000 高≈1778，居中 y=(2000-1778)/2。
	r = CropRect(CropSpec{AR: "9:16"}, 1000, 2000)
	arVal := 9.0 / 16.0
	wantH := int(float64(1000)/arVal + 0.5)
	if r.Dx() != 1000 || r.Dy() != wantH {
		t.Fatalf("9:16 竖裁: got %+v wantH=%d", r, wantH)
	}
	// gravity=tl 时贴左上。
	r = CropRect(CropSpec{AR: "1:1", Gravity: "tl"}, 1920, 1080)
	if r.Min.X != 0 || r.Min.Y != 0 {
		t.Fatalf("gravity tl: got %+v", r)
	}
}

func TestParseAspect(t *testing.T) {
	for _, s := range []string{"1:1", "16:9", "9:16", "4:3", "16：9"} {
		if _, ok := parseAspect(s); !ok {
			t.Errorf("parseAspect(%q) 应成功", s)
		}
	}
	for _, s := range []string{"", "abc", "1:0", "3"} {
		if _, ok := parseAspect(s); ok {
			t.Errorf("parseAspect(%q) 应失败", s)
		}
	}
}

func TestCropImageE2E(t *testing.T) {
	wd := t.TempDir()
	src := filepath.Join(wd, "src.png")
	// 造一张 400×300 的图：左半红、右半绿，裁剪右半应得到纯绿。
	img := image.NewRGBA(image.Rect(0, 0, 400, 300))
	for y := 0; y < 300; y++ {
		for x := 0; x < 400; x++ {
			if x < 200 {
				img.Set(x, y, color.RGBA{255, 0, 0, 255})
			} else {
				img.Set(x, y, color.RGBA{0, 255, 0, 255})
			}
		}
	}
	f, _ := os.Create(src)
	_ = png.Encode(f, img)
	f.Close()

	dst := filepath.Join(wd, "cropped.png")
	_, err := CropImage(src, dst, CropSpec{X: 200, Y: 0, W: 200, H: 300})
	if err != nil {
		t.Fatalf("裁剪失败: %v", err)
	}
	out, err := LoadImage(dst)
	if err != nil {
		t.Fatalf("读取裁剪产物失败: %v", err)
	}
	if out.Bounds().Dx() != 200 || out.Bounds().Dy() != 300 {
		t.Fatalf("裁剪尺寸错误: %+v", out.Bounds())
	}
	c := out.RGBAAt(10, 10)
	if c.R != 0 || c.G != 255 {
		t.Fatalf("裁剪内容错误：期望绿色，得到 %+v", c)
	}
}
