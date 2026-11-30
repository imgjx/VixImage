package skills

import (
	"image/color"
	"testing"
)

func TestNormFont(t *testing.T) {
	cases := map[string]string{
		"": "sans", "sans": "sans", "黑体": "sans", "HEI": "sans", "noto-sans": "sans",
		"serif": "serif", "宋体": "serif", "song": "serif", "明朝": "serif", "楷体": "serif",
		"mono": "mono", "等宽": "mono", "monospace": "mono", "code": "mono",
		"sansen": "sansen", "dejavu": "sansen", "西文": "sansen",
		"serifen": "serifen", "times": "serifen", "西文衬线": "serifen",
		"unknown-xyz": "sans", // 未知回退默认
	}
	for in, want := range cases {
		if got := normFont(in); got != want {
			t.Errorf("normFont(%q)=%q 期望 %q", in, got, want)
		}
	}
}

func TestFaceForAllFonts(t *testing.T) {
	families := []string{"sans", "serif", "mono", "sansen", "serifen"}
	for _, fam := range families {
		for _, weight := range []string{"regular", "bold"} {
			face, err := faceFor(48, weight, false, fam)
			if err != nil || face == nil {
				t.Errorf("faceFor(%s,%s) 构建失败: %v", fam, weight, err)
				continue
			}
			face.Close()
		}
	}
}

// TestMonoBoolCompatibility：旧的 mono=true 且未指定 font 时仍应走等宽（含中文）。
func TestMonoBoolCompatibility(t *testing.T) {
	face, err := faceFor(40, "regular", true, "")
	if err != nil || face == nil {
		t.Fatalf("mono 兼容失败: %v", err)
	}
	face.Close()
}

// TestCJKFontRendersGlyph：验证所选 CJK 字体确实有中文字形（MeasureString 宽度 > 0）。
func TestCJKFontRendersGlyph(t *testing.T) {
	loadFonts()
	for _, fam := range []string{"sans", "serif", "mono"} {
		face, err := faceFor(64, "regular", false, fam)
		if err != nil {
			t.Fatalf("%s face 构建失败: %v", fam, err)
		}
		// 用 DrawText 画一段中文，检查画布上是否有非透明像素（即字形真实存在）。
		c := NewCanvas(400, 120)
		c.DrawText(TextOptions{Text: "中文测试", X: 10, Y: 10, Size: 64, Font: fam, Color: color.RGBA{255, 255, 255, 255}})
		nonEmpty := 0
		for y := 0; y < 120; y++ {
			for x := 0; x < 400; x++ {
				if c.Img.RGBAAt(x, y).A > 0 {
					nonEmpty++
				}
			}
		}
		face.Close()
		if nonEmpty == 0 {
			t.Errorf("%s 字体未渲染出中文字形（全透明）", fam)
		}
	}
}
