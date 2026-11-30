package skills

import (
	"image"
	"image/color"
	"os"
	"strings"
	"sync"

	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

// ---------------------------------------------------------------------------
// 多字体系统（Multi-Font）
//
// 可选字体族（font 字段，大小写/中英文别名不敏感）：
//   sans            黑体（默认）— Noto Sans CJK SC
//   serif / song    宋体/明朝体 — Noto Serif CJK SC
//   mono            等宽（含中文）— Noto Sans Mono CJK SC
//   sansen          西文无衬线 — DejaVu Sans（含中文时自动回退黑体）
//   serifen         西文衬线 — DejaVu Serif（含中文时自动回退宋体）
//
// 全部走 CJK 字体集合时，中英混排都安全；纯西文字体若遇中文自动回退到对应
// CJK 字体，避免方块乱码。未知字体名一律回退 sans（字段值容错，不报错）。
// ---------------------------------------------------------------------------

var (
	fontOnce sync.Once

	sansReg     *opentype.Collection
	sansBold    *opentype.Collection
	serifReg    *opentype.Collection
	serifBold   *opentype.Collection
	enSansReg   *opentype.Font
	enSansBold  *opentype.Font
	enSerifReg  *opentype.Font
	enSerifBold *opentype.Font

	singleReg  *opentype.Font
	singleBold *opentype.Font
)

// TTC 子字体索引：Noto Sans CJK 的 SC=2、Mono CJK SC=7；Noto Serif CJK 的 SC=2。
const (
	scIndex      = 2
	monoSCIndex  = 7
	serifSCIndex = 2
)

var sansBoldFontPaths = []string{
	"/usr/share/fonts/opentype/noto/NotoSansCJK-Bold.ttc",
	"/usr/share/fonts/opentype/noto/NotoSansCJKsc-Bold.otf",
	"/usr/share/fonts/truetype/noto/NotoSansCJKsc-Bold.otf",
	"/usr/share/fonts/truetype/wqy/wqy-zenhei.ttc",
	"/usr/share/fonts/opentype/noto/NotoSansCJK-Regular.ttc",
	"/System/Library/Fonts/PingFang.ttc",
}

var sansRegFontPaths = []string{
	"/usr/share/fonts/opentype/noto/NotoSansCJK-Regular.ttc",
	"/usr/share/fonts/truetype/noto/NotoSansCJKsc-Regular.otf",
	"/usr/share/fonts/truetype/wqy/wqy-zenhei.ttc",
	"/usr/share/fonts/opentype/noto/NotoSansCJK-Bold.ttc",
	"/System/Library/Fonts/PingFang.ttc",
}

var serifBoldFontPaths = []string{
	"/usr/share/fonts/opentype/noto/NotoSerifCJK-Bold.ttc",
	"/usr/share/fonts/truetype/noto/NotoSerifCJKsc-Bold.otf",
	"/usr/share/fonts/opentype/noto/NotoSansCJK-Bold.ttc", // 回退黑体
}

var serifRegFontPaths = []string{
	"/usr/share/fonts/opentype/noto/NotoSerifCJK-Regular.ttc",
	"/usr/share/fonts/truetype/noto/NotoSerifCJKsc-Regular.otf",
	"/usr/share/fonts/opentype/noto/NotoSansCJK-Regular.ttc", // 回退黑体
}

var enSansRegPaths = []string{
	"/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf",
	"/usr/share/fonts/truetype/liberation/LiberationSans-Regular.ttf",
}
var enSansBoldPaths = []string{
	"/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf",
	"/usr/share/fonts/truetype/liberation/LiberationSans-Bold.ttf",
}
var enSerifRegPaths = []string{
	"/usr/share/fonts/truetype/dejavu/DejaVuSerif.ttf",
	"/usr/share/fonts/opentype/urw-base35/NimbusRoman-Regular.otf",
}
var enSerifBoldPaths = []string{
	"/usr/share/fonts/truetype/dejavu/DejaVuSerif-Bold.ttf",
	"/usr/share/fonts/opentype/urw-base35/NimbusRoman-Bold.otf",
}

// normFont 把字体名归一成字体族标识。
func normFont(name string) string {
	key := strings.ToLower(strings.TrimSpace(name))
	key = strings.NewReplacer("-", "", "_", "", " ", "").Replace(key)
	switch key {
	case "", "sans", "hei", "黑体", "无衬线", "default", "regular", "notosans", "黑":
		return "sans"
	case "serif", "song", "宋体", "明朝", "明体", "ming", "kai", "楷体", "楷", "衬线", "notoserif", "宋":
		return "serif"
	case "mono", "monospace", "等宽", "等宽体", "code", "代码", "notomono":
		return "mono"
	case "sansen", "dejavu", "dejavusans", "西文", "西文黑体", "arial":
		return "sansen"
	case "serifen", "dejavuserif", "times", "西文衬线", "georgia":
		return "serifen"
	}
	return "sans" // 未知字体回退默认，不报错。
}

// loadCollection/loadSingleFont 加载第一份可用的字体文件。
func loadCollection(paths []string) *opentype.Collection {
	for _, p := range paths {
		b, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		if col, err := opentype.ParseCollection(b); err == nil {
			return col
		}
	}
	return nil
}

func loadSingleFont(paths []string) *opentype.Font {
	for _, p := range paths {
		b, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		if f, err := opentype.Parse(b); err == nil {
			return f
		}
	}
	return nil
}

func loadFonts() {
	fontOnce.Do(func() {
		sansBold = loadCollection(sansBoldFontPaths)
		sansReg = loadCollection(sansRegFontPaths)
		serifBold = loadCollection(serifBoldFontPaths)
		serifReg = loadCollection(serifRegFontPaths)
		enSansReg = loadSingleFont(enSansRegPaths)
		enSansBold = loadSingleFont(enSansBoldPaths)
		enSerifReg = loadSingleFont(enSerifRegPaths)
		enSerifBold = loadSingleFont(enSerifBoldPaths)
		singleBold = loadSingleFont(sansBoldFontPaths)
		singleReg = loadSingleFont(sansRegFontPaths)
	})
}

// faceFromCollection 按首选索引取 TTC 子字体，失败时遍历全部子字体兜底。
func faceFromCollection(col *opentype.Collection, index int, opts *opentype.FaceOptions) (font.Face, bool) {
	if col == nil {
		return nil, false
	}
	if f, err := col.Font(index); err == nil {
		if face, e := opentype.NewFace(f, opts); e == nil {
			return face, true
		}
	}
	for i := 0; i < col.NumFonts(); i++ {
		if f, err := col.Font(i); err == nil {
			if face, e := opentype.NewFace(f, opts); e == nil {
				return face, true
			}
		}
	}
	return nil, false
}

// faceFor 按字体族/字重/斜体构建字体 face。
// mono 布尔参数兼容旧字段：未显式指定 font 且 mono=true 时等同 "mono"。
func faceFor(size int, weight string, mono bool, fontName string) (font.Face, error) {
	loadFonts()
	fam := normFont(fontName)
	if mono && strings.TrimSpace(fontName) == "" {
		fam = "mono"
	}
	opts := &opentype.FaceOptions{Size: float64(size), DPI: 72, Hinting: font.HintingFull}
	bold := weight == "bold"

	var col *opentype.Collection
	var idx int
	var single *opentype.Font
	switch fam {
	case "serif":
		col, idx = serifReg, serifSCIndex
		if bold {
			col = serifBold
		}
	case "mono":
		col, idx = sansReg, monoSCIndex
		if bold {
			col = sansBold
		}
	case "sansen":
		single = enSansReg
		if bold {
			single = enSansBold
		}
	case "serifen":
		single = enSerifReg
		if bold {
			single = enSerifBold
		}
	default: // sans
		col, idx = sansReg, scIndex
		if bold {
			col = sansBold
		}
	}
	if col != nil {
		if face, ok := faceFromCollection(col, idx, opts); ok {
			return face, nil
		}
	}
	// 字体族缺失时的回退：西文族→CJK 对应族→任意可用单字体。
	if single == nil {
		if fam == "serifen" || fam == "serif" {
			single = loadSingleFont(serifRegFontPaths)
		}
		if single == nil {
			single = singleReg
		}
		if single == nil {
			single = singleBold
		}
	}
	if single != nil {
		return opentype.NewFace(single, opts)
	}
	return nil, errNoFont
}

type fontError string

func (e fontError) Error() string { return string(e) }

const errNoFont = fontError("no usable CJK font found on this system")

// ---------------------------------------------------------------------------
// 文字绘制
// ---------------------------------------------------------------------------

// TextOptions describes a text run to render.
type TextOptions struct {
	Text        string
	X, Y        int
	Size        int
	Color       color.RGBA
	Weight      string
	Mono        bool
	Font        string // 字体族：sans/serif/mono/sansen/serifen（空=sans）
	Anchor      string // "la" (left-ascender), "ma", "ra"
	Spacing     int
	LineHeight  float64
	GlowColor   color.RGBA
	GlowSize    int
	StrokeColor color.RGBA
	StrokeW     int
	Shadow      bool
	ShadowBlur  int
	// Italic 斜体字：渲染后对文字层做斜切变换。
	Italic bool
	// MaxWidth 自动折行宽度（像素）。>0 时把超出该宽度的文本按字测量折成多行，
	// 避免长段落被画布右边界裁切。已有的 \n 手动换行会保留。0=不折行。
	MaxWidth int
}

// DrawText renders text (multi-line supported) onto the canvas.
func (c *Canvas) DrawText(opt TextOptions) {
	if opt.Text == "" {
		return
	}
	if opt.Size <= 0 {
		opt.Size = 30
	}
	if opt.LineHeight <= 0 {
		opt.LineHeight = 1.28
	}
	if opt.Anchor == "" {
		opt.Anchor = "la"
	}
	// 纯西文字体（sansen/serifen）不含中文字形：文本含非 ASCII 时自动回退到
	// 对应 CJK 字体族（西文衬线→宋体，其余→黑体），杜绝方块乱码。
	fam := normFont(opt.Font)
	if hasNonASCII(opt.Text) && (fam == "sansen" || fam == "serifen") {
		if fam == "serifen" {
			opt.Font = "serif"
		} else {
			opt.Font = "sans"
		}
	}
	// mono 布尔兼容：仅当未指定 font 时作为等宽意图；指定 font 时以 font 为准。
	mono := opt.Mono && strings.TrimSpace(opt.Font) == ""
	face, err := faceFor(opt.Size, opt.Weight, mono, opt.Font)
	if err != nil {
		return
	}
	defer face.Close()

	measure := func(s string) int {
		d := &font.Drawer{Face: face}
		return d.MeasureString(s).Ceil()
	}

	lines := splitLines(opt.Text)
	if opt.MaxWidth > 0 {
		lines = wrapLines(lines, measure, opt.MaxWidth, opt.Spacing)
	}
	lh := int(float64(opt.Size) * opt.LineHeight)

	// The rendered layer is padded, so its origin must be shifted back by the
	// padding to keep the anchor point exact.
	pad := opt.GlowSize + opt.StrokeW + opt.ShadowBlur + 4
	textWidth := 0
	for _, ln := range lines {
		w := measure(ln)
		if opt.Spacing > 0 {
			w += opt.Spacing * maxInt(len([]rune(ln))-1, 0)
		}
		if w > textWidth {
			textWidth = w
		}
	}
	originX := opt.X - pad
	switch opt.Anchor[0] {
	case 'm':
		originX = opt.X - textWidth/2 - pad
	case 'r':
		originX = opt.X - textWidth - pad
	}

	// shadow
	if opt.Shadow {
		blur := opt.ShadowBlur
		if blur <= 0 {
			blur = 12
		}
		sh := c.renderTextLayer(lines, face, opt, lh, measure, color.RGBA{0, 0, 0, 190})
		sh = blurRGBA(sh, blur)
		c.DrawLayer(sh, originX, opt.Y-pad)
	}

	// glow — rendered as a bright halo around the glyphs. The blurred layer's
	// alpha is heavily diluted, so it is boosted before compositing.
	if opt.GlowSize > 0 {
		gl := c.renderTextLayer(lines, face, opt, lh, measure, color.RGBA{
			opt.GlowColor.R, opt.GlowColor.G, opt.GlowColor.B, 255,
		})
		gl = blurRGBA(gl, opt.GlowSize)
		boostAlpha(gl, 2.2)
		c.DrawLayer(gl, originX, opt.Y-pad)
	}

	// stroke
	if opt.StrokeW > 0 {
		for _, d := range [][2]int{{-opt.StrokeW, 0}, {opt.StrokeW, 0}, {0, -opt.StrokeW}, {0, opt.StrokeW},
			{-opt.StrokeW, -opt.StrokeW}, {opt.StrokeW, -opt.StrokeW}, {-opt.StrokeW, opt.StrokeW}, {opt.StrokeW, opt.StrokeW}} {
			st := c.renderTextLayer(lines, face, opt, lh, measure, opt.StrokeColor)
			c.DrawLayer(st, originX+d[0], opt.Y-pad+d[1])
		}
	}

	// main fill
	main := c.renderTextLayer(lines, face, opt, lh, measure, opt.Color)
	c.DrawLayer(main, originX, opt.Y-pad)
}

// renderTextLayer draws the text into its own transparent layer so that
// blur/glow effects can be applied without touching the canvas.
func (c *Canvas) renderTextLayer(lines []string, face font.Face, opt TextOptions, lh int,
	measure func(string) int, col color.RGBA) *image.RGBA {
	// compute bounds
	maxW := 0
	for _, ln := range lines {
		w := measure(ln)
		if opt.Spacing > 0 {
			w += opt.Spacing * maxInt(len([]rune(ln))-1, 0)
		}
		if w > maxW {
			maxW = w
		}
	}
	pad := opt.GlowSize + opt.StrokeW + opt.ShadowBlur + 4
	lw := maxW + pad*2
	lh2 := lh*len(lines) + pad*2
	if lw < 1 {
		lw = 1
	}
	if lh2 < 1 {
		lh2 = 1
	}
	layer := image.NewRGBA(image.Rect(0, 0, lw, lh2))
	d := &font.Drawer{Dst: layer, Src: image.NewUniform(col), Face: face}

	for i, ln := range lines {
		w := measure(ln)
		if opt.Spacing > 0 {
			w += opt.Spacing * maxInt(len([]rune(ln))-1, 0)
		}
		// Align within the layer; the layer itself is then positioned on the
		// canvas according to the anchor (see textOrigin).
		x := pad
		switch opt.Anchor[0] {
		case 'm':
			x = pad + (maxW-w)/2
		case 'r':
			x = pad + (maxW - w)
		}
		y := pad + i*lh
		if opt.Spacing > 0 {
			for _, ch := range []rune(ln) {
				d.Dot = fixed.P(x, y+opt.Size*4/5)
				d.DrawString(string(ch))
				adv := d.MeasureString(string(ch)).Ceil()
				x += adv + opt.Spacing
			}
		} else {
			d.Dot = fixed.P(x, y+opt.Size*4/5)
			d.DrawString(ln)
		}
	}
	// 斜体字：对整层做斜切（各效果层统一处理，阴影/辉光随字斜）。
	if opt.Italic {
		layer = shearLayer(layer, 0.20)
	}
	return layer
}

// hasNonASCII reports whether the string contains characters outside ASCII.
func hasNonASCII(s string) bool {
	for _, r := range s {
		if r > 127 {
			return true
		}
	}
	return false
}

// wrapLines 把每一行按 maxW 像素折成多行。逐 rune 测量，中文按字断行、
// 中英文混排都安全；已有的 \n 手动换行（splitLines 的结果）保持不变。
// 目的：LLM 给出的长段落即使没手动折行，也不会被画布右边界裁掉。
func wrapLines(lines []string, measure func(string) int, maxW, spacing int) []string {
	if maxW <= 0 {
		return lines
	}
	out := make([]string, 0, len(lines))
	for _, ln := range lines {
		if ln == "" {
			out = append(out, "")
			continue
		}
		cur, width := "", 0
		for _, ch := range []rune(ln) {
			cw := measure(string(ch))
			if spacing > 0 {
				cw += spacing
			}
			if width+cw > maxW && cur != "" {
				out = append(out, cur)
				cur, width = "", 0
			}
			cur += string(ch)
			width += cw
		}
		if cur != "" {
			out = append(out, cur)
		}
	}
	if len(out) == 0 {
		out = append(out, "")
	}
	return out
}

// splitLines splits text on "\n" into lines.
func splitLines(s string) []string {
	out := []string{}
	cur := ""
	for _, r := range s {
		if r == '\n' {
			out = append(out, cur)
			cur = ""
			continue
		}
		cur += string(r)
	}
	out = append(out, cur)
	return out
}
