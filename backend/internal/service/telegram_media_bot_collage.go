package service

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"os"

	xdraw "golang.org/x/image/draw"
)

type tgCollageTile struct {
	Label      string
	ImagePath  string
	ImageBytes []byte
	IsVideo    bool
	Duration   int
}

const (
	tgCollageGap    = 12
	tgCollageBorder = 2
)

var (
	tgColBg        = color.RGBA{R: 15, G: 23, B: 42, A: 255} // slate-900
	tgColTileEmpty = color.RGBA{R: 26, G: 36, B: 58, A: 255} // muted slate
	tgColTileVidLo = color.RGBA{R: 12, G: 18, B: 32, A: 255} // deep slate
	tgColTileVidHi = color.RGBA{R: 30, G: 41, B: 59, A: 255} // slate-800
	tgColBorder    = color.RGBA{R: 51, G: 65, B: 85, A: 255} // slate-700
	tgColMuted     = color.RGBA{R: 148, G: 163, B: 184, A: 255}
	tgColBadgeBg   = color.RGBA{R: 9, G: 13, B: 22, A: 215}
	tgColBadgeRing = color.RGBA{R: 255, G: 255, B: 255, A: 72}
	tgColWhite     = color.RGBA{R: 255, G: 255, B: 255, A: 255}
	tgColPlayBg    = color.RGBA{R: 9, G: 13, B: 22, A: 185}
)

// Minimal 5x7 bitmap glyphs for crisp index badges and video tags without external font files.
var tgGlyphs5x7 = map[rune][7]uint8{
	'0': {0x0E, 0x11, 0x13, 0x15, 0x19, 0x11, 0x0E},
	'1': {0x04, 0x0C, 0x04, 0x04, 0x04, 0x04, 0x0E},
	'2': {0x0E, 0x11, 0x01, 0x06, 0x08, 0x10, 0x1F},
	'3': {0x1E, 0x01, 0x01, 0x0E, 0x01, 0x01, 0x1E},
	'4': {0x02, 0x06, 0x0A, 0x12, 0x1F, 0x02, 0x02},
	'5': {0x1F, 0x10, 0x1E, 0x01, 0x01, 0x11, 0x0E},
	'6': {0x06, 0x08, 0x10, 0x1E, 0x11, 0x11, 0x0E},
	'7': {0x1F, 0x01, 0x02, 0x04, 0x08, 0x08, 0x08},
	'8': {0x0E, 0x11, 0x11, 0x0E, 0x11, 0x11, 0x0E},
	'9': {0x0E, 0x11, 0x11, 0x0F, 0x01, 0x02, 0x0C},
	'V': {0x11, 0x11, 0x11, 0x11, 0x11, 0x0A, 0x04},
	'I': {0x0E, 0x04, 0x04, 0x04, 0x04, 0x04, 0x0E},
	'D': {0x1E, 0x11, 0x11, 0x11, 0x11, 0x11, 0x1E},
	'S': {0x0F, 0x10, 0x10, 0x0E, 0x01, 0x01, 0x1E},
	'?': {0x0E, 0x11, 0x01, 0x02, 0x04, 0x00, 0x04},
	'#': {0x0A, 0x0A, 0x1F, 0x0A, 0x1F, 0x0A, 0x0A},
	'-': {0x00, 0x00, 0x00, 0x1F, 0x00, 0x00, 0x00},
	' ': {0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00},
}

func tgCollageGrid(count int) (cols, rows, tileSize int) {
	switch {
	case count <= 1:
		return 1, 1, 560
	case count == 2:
		return 2, 1, 380
	case count == 3:
		return 3, 1, 360
	case count == 4:
		return 2, 2, 380
	case count <= 6:
		return 3, 2, 360
	default:
		if count > 9 {
			count = 9
		}
		return 3, (count + 2) / 3, 320
	}
}

// renderTGCollage builds a numbered JPEG contact sheet suitable for Telegram sendPhoto/editMessageMedia.
func renderTGCollage(tiles []tgCollageTile) ([]byte, error) {
	if len(tiles) == 0 {
		return nil, fmt.Errorf("empty collage")
	}
	if len(tiles) > 9 {
		tiles = tiles[:9]
	}
	cols, rows, tileSize := tgCollageGrid(len(tiles))
	width := tgCollageGap + cols*(tileSize+tgCollageGap)
	height := tgCollageGap + rows*(tileSize+tgCollageGap)
	canvas := image.NewRGBA(image.Rect(0, 0, width, height))
	draw.Draw(canvas, canvas.Bounds(), image.NewUniform(tgColBg), image.Point{}, draw.Src)

	for i := 0; i < cols*rows; i++ {
		c := i % cols
		r := i / cols
		x0 := tgCollageGap + c*(tileSize+tgCollageGap)
		y0 := tgCollageGap + r*(tileSize+tgCollageGap)
		rect := image.Rect(x0, y0, x0+tileSize, y0+tileSize)
		if i >= len(tiles) {
			draw.Draw(canvas, rect, image.NewUniform(tgColBg), image.Point{}, draw.Src)
			continue
		}
		drawTGCollageTile(canvas, rect, tiles[i], i+1)
	}

	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, canvas, &jpeg.Options{Quality: 84}); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func drawTGCollageTile(dst *image.RGBA, rect image.Rectangle, tile tgCollageTile, index int) {
	inner := rect.Inset(tgCollageBorder)
	draw.Draw(dst, rect, image.NewUniform(tgColBorder), image.Point{}, draw.Src)

	if tile.IsVideo {
		drawVerticalGradient(dst, inner, tgColTileVidHi, tgColTileVidLo)
		drawPlayButton(dst, inner)
		tag := "VID"
		if tile.Duration > 0 {
			tag = fmt.Sprintf("VID %dS", tile.Duration)
		}
		drawPillLabel(dst, inner.Min.X+14, inner.Max.Y-14-30, tag, 2, 10, 8)
	} else if img := decodeTGCollageImage(tile); img != nil {
		draw.Draw(dst, inner, image.NewUniform(tgColTileEmpty), image.Point{}, draw.Src)
		drawCoverScaled(dst, inner, img)
	} else {
		draw.Draw(dst, inner, image.NewUniform(tgColTileEmpty), image.Point{}, draw.Src)
		drawEmptyFrameGlyph(dst, inner)
	}

	label := tile.Label
	if label == "" {
		label = fmt.Sprintf("%d", index)
	}
	scale := 4
	if len(label) >= 3 {
		scale = 3
	}
	drawPillLabel(dst, inner.Min.X+12, inner.Min.Y+12, label, scale, 12, 9)
}

func decodeTGCollageImage(tile tgCollageTile) image.Image {
	if len(tile.ImageBytes) > 0 {
		cfg, _, err := image.DecodeConfig(bytes.NewReader(tile.ImageBytes))
		if err != nil || cfg.Width <= 0 || cfg.Height <= 0 || int64(cfg.Width)*int64(cfg.Height) > imageStudioMaxThumbPixels {
			return nil
		}
		img, _, err := image.Decode(bytes.NewReader(tile.ImageBytes))
		if err != nil {
			return nil
		}
		return img
	}
	if tile.ImagePath == "" {
		return nil
	}
	cf, err := os.Open(tile.ImagePath)
	if err != nil {
		return nil
	}
	cfg, _, cfgErr := image.DecodeConfig(cf)
	_ = cf.Close()
	if cfgErr != nil || cfg.Width <= 0 || cfg.Height <= 0 || int64(cfg.Width)*int64(cfg.Height) > imageStudioMaxThumbPixels {
		return nil
	}
	f, err := os.Open(tile.ImagePath)
	if err != nil {
		return nil
	}
	defer func() { _ = f.Close() }()
	img, _, err := image.Decode(f)
	if err != nil {
		return nil
	}
	return img
}

func drawCoverScaled(dst *image.RGBA, dstRect image.Rectangle, src image.Image) {
	sb := src.Bounds()
	sw, sh := sb.Dx(), sb.Dy()
	dw, dh := dstRect.Dx(), dstRect.Dy()
	if sw <= 0 || sh <= 0 || dw <= 0 || dh <= 0 {
		return
	}
	var crop image.Rectangle
	if int64(sw)*int64(dh) > int64(dw)*int64(sh) {
		cropW := max(1, int(int64(sh)*int64(dw)/int64(dh)))
		offX := sb.Min.X + (sw-cropW)/2
		crop = image.Rect(offX, sb.Min.Y, offX+cropW, sb.Max.Y)
	} else {
		cropH := max(1, int(int64(sw)*int64(dh)/int64(dw)))
		offY := sb.Min.Y + (sh-cropH)/2
		crop = image.Rect(sb.Min.X, offY, sb.Max.X, offY+cropH)
	}
	xdraw.BiLinear.Scale(dst, dstRect, src, crop, xdraw.Over, nil)
}

func drawVerticalGradient(dst *image.RGBA, rect image.Rectangle, top, bottom color.RGBA) {
	h := rect.Dy()
	if h <= 0 {
		return
	}
	for y := rect.Min.Y; y < rect.Max.Y; y++ {
		t := float64(y-rect.Min.Y) / float64(max(1, h-1))
		c := color.RGBA{
			R: uint8(float64(top.R) + t*(float64(bottom.R)-float64(top.R))),
			G: uint8(float64(top.G) + t*(float64(bottom.G)-float64(top.G))),
			B: uint8(float64(top.B) + t*(float64(bottom.B)-float64(top.B))),
			A: 255,
		}
		for x := rect.Min.X; x < rect.Max.X; x++ {
			dst.SetRGBA(x, y, c)
		}
	}
}

func blendPixel(dst *image.RGBA, x, y int, src color.RGBA) {
	if !image.Pt(x, y).In(dst.Bounds()) || src.A == 0 {
		return
	}
	if src.A == 255 {
		dst.SetRGBA(x, y, src)
		return
	}
	cur := dst.RGBAAt(x, y)
	a := uint32(src.A)
	inv := 255 - a
	dst.SetRGBA(x, y, color.RGBA{
		R: uint8((uint32(src.R)*a + uint32(cur.R)*inv) / 255),
		G: uint8((uint32(src.G)*a + uint32(cur.G)*inv) / 255),
		B: uint8((uint32(src.B)*a + uint32(cur.B)*inv) / 255),
		A: 255,
	})
}

func drawRoundedRect(dst *image.RGBA, rect image.Rectangle, radius int, fill, border color.RGBA) {
	if radius > rect.Dx()/2 {
		radius = rect.Dx() / 2
	}
	if radius > rect.Dy()/2 {
		radius = rect.Dy() / 2
	}
	for y := rect.Min.Y; y < rect.Max.Y; y++ {
		for x := rect.Min.X; x < rect.Max.X; x++ {
			dx, dy := 0, 0
			if x < rect.Min.X+radius {
				dx = rect.Min.X + radius - x
			} else if x >= rect.Max.X-radius {
				dx = x - (rect.Max.X - radius - 1)
			}
			if y < rect.Min.Y+radius {
				dy = rect.Min.Y + radius - y
			} else if y >= rect.Max.Y-radius {
				dy = y - (rect.Max.Y - radius - 1)
			}
			dist2 := dx*dx + dy*dy
			if dist2 > radius*radius {
				continue
			}
			isEdge := (dx == 0 && (y == rect.Min.Y || y == rect.Max.Y-1)) ||
				(dy == 0 && (x == rect.Min.X || x == rect.Max.X-1)) ||
				(dx > 0 && dy > 0 && dist2 > (radius-1)*(radius-1))
			blendPixel(dst, x, y, fill)
			if isEdge && border.A > 0 {
				blendPixel(dst, x, y, border)
			}
		}
	}
}

func drawPillLabel(dst *image.RGBA, x, y int, text string, scale, padX, padY int) {
	runes := []rune(text)
	if len(runes) == 0 {
		return
	}
	glyphW := 5 * scale
	glyphH := 7 * scale
	gap := scale
	textW := len(runes)*glyphW + (len(runes)-1)*gap
	pillW := textW + padX*2
	pillH := glyphH + padY*2
	if pillW < pillH {
		padX += (pillH - pillW) / 2
		pillW = pillH
	}
	rect := image.Rect(x, y, x+pillW, y+pillH)
	drawRoundedRect(dst, rect, pillH/2, tgColBadgeBg, tgColBadgeRing)

	curX := x + padX
	curY := y + padY
	for _, r := range runes {
		g, ok := tgGlyphs5x7[r]
		if !ok {
			g = tgGlyphs5x7['?']
		}
		for row := 0; row < 7; row++ {
			bits := g[row]
			for col := 0; col < 5; col++ {
				if bits&(1<<(4-col)) == 0 {
					continue
				}
				px := curX + col*scale
				py := curY + row*scale
				draw.Draw(dst, image.Rect(px, py, px+scale, py+scale), image.NewUniform(tgColWhite), image.Point{}, draw.Src)
			}
		}
		curX += glyphW + gap
	}
}

func drawPlayButton(dst *image.RGBA, rect image.Rectangle) {
	cx := (rect.Min.X + rect.Max.X) / 2
	cy := (rect.Min.Y + rect.Max.Y) / 2
	radius := max(26, min(rect.Dx(), rect.Dy())/7)
	for y := cy - radius; y <= cy+radius; y++ {
		for x := cx - radius; x <= cx+radius; x++ {
			dx, dy := x-cx, y-cy
			d2 := dx*dx + dy*dy
			if d2 > radius*radius {
				continue
			}
			blendPixel(dst, x, y, tgColPlayBg)
			if d2 >= (radius-2)*(radius-2) {
				blendPixel(dst, x, y, tgColBadgeRing)
			}
		}
	}
	// Right-pointing play triangle centered with slight optical right shift.
	triH := radius
	triW := int(float64(radius) * 0.88)
	leftX := cx - triW/2 + radius/8
	for x := 0; x < triW; x++ {
		frac := 1.0 - float64(x)/float64(max(1, triW-1))
		half := int(frac * float64(triH) * 0.55)
		for y := cy - half; y <= cy+half; y++ {
			dst.SetRGBA(leftX+x, y, tgColWhite)
		}
	}
}

func drawEmptyFrameGlyph(dst *image.RGBA, rect image.Rectangle) {
	cx := (rect.Min.X + rect.Max.X) / 2
	cy := (rect.Min.Y + rect.Max.Y) / 2
	w := max(48, min(rect.Dx(), rect.Dy())/4)
	h := w * 3 / 4
	frame := image.Rect(cx-w/2, cy-h/2, cx+w/2, cy+h/2)
	drawRoundedRect(dst, frame, 10, color.RGBA{R: 38, G: 50, B: 74, A: 255}, tgColMuted)
	// Simple mountain silhouette inside the placeholder frame.
	baseY := frame.Max.Y - 6
	peak1X, peak1Y := frame.Min.X+w*2/5, frame.Min.Y+h*2/5
	for y := peak1Y; y <= baseY; y++ {
		span := (y - peak1Y) * (w / 3) / max(1, baseY-peak1Y)
		for x := peak1X - span; x <= peak1X+span; x++ {
			if x > frame.Min.X+3 && x < frame.Max.X-3 {
				dst.SetRGBA(x, y, color.RGBA{R: 71, G: 85, B: 105, A: 255})
			}
		}
	}
}
