package render

import (
	"image"
	"image/color"
	"strings"

	"github.com/tronbyt/gg"
	"github.com/tronbyt/pixlet/tools/i18n"
	"go.starlark.net/starlark"
	"golang.org/x/image/font"
	"golang.org/x/text/unicode/bidi"
)

const (
	AlignLeft   = "left"
	AlignCenter = "center"
	AlignRight  = "right"
)

// WrappedText draws multi-line text.
//
// The optional `width` and `height` parameters limit the drawing
// area. If not set, WrappedText will use as much vertical and
// horizontal space as possible to fit the text.
//
// Alignment of the text is controlled by passing one of the following `align` values:
// - `"left"`: align text to the left
// - `"center"`: align text in the center
// - `"right"`: align text to the right
//
// Example:
//
//	render.WrappedText(
//	    content="this is a multi-line text string",
//	    width=50,
//	    color="#fa0",
//	)
type WrappedText struct {
	// The text string to draw
	Content string `starlark:"content,required"`
	// Desired font face
	Font string
	// Limits height of the area on which text may be drawn
	Height int
	// Limits width of the area on which text may be drawn
	Width int
	// Controls spacing between lines
	LineSpacing int
	// Desired font color
	Color color.Color
	// Text alignment
	Align string
	// If true, long words that exceed the width will be broken to fit
	WordBreak bool

	face font.Face
}

func (tw *WrappedText) Init(thread *starlark.Thread) error {
	if tw.Font == "" {
		tw.Font = getDefaultFont(thread)
	}

	face, err := GetFont(tw.Font)
	if err != nil {
		return err
	}

	tw.face = face

	if tw.Align == "" {
		switch i18n.BaseDirection(tw.Content) {
		case bidi.LeftToRight:
			tw.Align = AlignLeft
		case bidi.RightToLeft:
			tw.Align = AlignRight
		}
	}

	return nil
}

func (tw *WrappedText) PaintBounds(bounds image.Rectangle, frameIdx int) image.Rectangle {
	// The bounds provided by user or parent widget
	width := tw.Width
	if width == 0 {
		width = bounds.Dx()
	}
	var height int
	linespace := float64(tw.LineSpacing)
	if linespace <= 0 {
		linespace = 0
	}
	// Compute size of multi line string
	//
	// NOTE: Can't use dc.MeasureMultilineString() here. It only
	// deals with texts that have actual \n in them.
	dc := gg.NewContext(width, 0)
	dc.SetFontFace(tw.face)
	w := 0.0
	h := 0.0
	for _, line := range wrapContent(dc, tw.face, tw.Content, float64(width), tw.WordBreak) {
		lw, lh := dc.MeasureString(line)
		if lw > w {
			w = lw
		}
		h += lh + linespace
	}

	// Size of drawing context
	if tw.Width != 0 {
		width = tw.Width
	} else if int(w) < bounds.Dx() {
		width = int(w)
	} else {
		width = bounds.Dx()
	}

	if tw.Height != 0 {
		height = tw.Height
	} else if int(h) < bounds.Dy() {
		height = int(h)
	} else {
		height = bounds.Dy()
	}

	return image.Rect(0, 0, width, height)
}

func (tw *WrappedText) Paint(dc *gg.Context, bounds image.Rectangle, frameIdx int) {
	// Text alignment
	align := gg.AlignLeft
	switch tw.Align {
	case AlignCenter:
		align = gg.AlignCenter
	case AlignRight:
		align = gg.AlignRight
	}

	width := tw.PaintBounds(bounds, frameIdx).Dx()

	metrics := tw.face.Metrics()
	descent := metrics.Descent.Floor()

	dc.SetFontFace(tw.face)
	if tw.Color != nil {
		dc.SetColor(tw.Color)
	} else {
		dc.SetColor(DefaultFontColor)
	}

	lines := wrapContent(dc, tw.face, tw.Content, float64(width), tw.WordBreak)
	for i, line := range lines {
		lines[i] = i18n.VisualBidiString(line)
	}

	drawStringWrapped(
		dc, lines,
		0, float64(-descent),
		0, 0,
		float64(width),
		(float64(tw.LineSpacing)+dc.FontHeight())/dc.FontHeight(),
		align,
	)
}

func (tw *WrappedText) FrameCount(bounds image.Rectangle) int {
	return 1
}

// drawStringWrapped is a modified version of gg.Context.DrawStringWrapped that works with pre-wrapped lines.
// This allows for bidi text processing to occur before drawing.
func drawStringWrapped(dc *gg.Context, lines []string, x, y, ax, ay, width, lineSpacing float64, align gg.Align) {
	fontHeight := dc.FontHeight()

	// sync h formula with MeasureMultilineString
	h := float64(len(lines)) * fontHeight * lineSpacing
	h -= (lineSpacing - 1) * fontHeight

	x -= ax * width
	y -= ay * h
	switch align {
	case gg.AlignLeft:
		ax = 0
	case gg.AlignCenter:
		ax = 0.5
		x += width / 2
	case gg.AlignRight:
		ax = 1
		x += width
	}
	ay = 1
	for _, line := range lines {
		dc.DrawStringAnchored(line, x, y, ax, ay)
		y += fontHeight * lineSpacing
	}
}

// trimLines trims leading and trailing whitespace from each line of text.
//
// gg's WordWrap splits each line into alternating runs and assumes they
// go word, space, word, space. It measures only the word slots. A line
// that starts with whitespace shifts the pairs by one, so gg measures the
// spaces and appends each word unmeasured, and the line wraps one word
// late (it can overflow the width by a whole word). gg trims leading and
// trailing whitespace from every line after wrapping anyway, so trimming
// first changes nothing visible except fixing the wrap.
//
// Lines that are only whitespace are left as they are: gg turns them into
// a blank line, whereas an empty line is dropped, and apps may use " " as
// a spacer.
func trimLines(text string) string {
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		if trimmed := strings.TrimSpace(line); trimmed != "" {
			lines[i] = trimmed
		}
	}
	return strings.Join(lines, "\n")
}

func wrapContent(dc *gg.Context, face font.Face, text string, width float64, wordBreak bool) []string {
	lines := dc.WordWrap(trimLines(text), width)
	if !wordBreak {
		return lines
	}

	var newLines []string
	for _, line := range lines {
		lineWidth, _ := dc.MeasureString(line)
		if lineWidth <= width {
			newLines = append(newLines, line)
			continue
		}

		// Force break the line
		var sb strings.Builder
		currentWidth := 0.0

		for _, r := range line {
			advance, ok := face.GlyphAdvance(r)
			if !ok {
				// This is unlikely with BDF fonts which have a glyph for every rune.
				// Treat as zero-width if it happens.
				advance = 0
			}
			rw := float64(advance >> 6)

			if sb.Len() > 0 && currentWidth+rw > width {
				newLines = append(newLines, sb.String())
				sb.Reset()
				currentWidth = 0.0
			}
			sb.WriteRune(r)
			currentWidth += rw

			if sb.Len() == 1 && currentWidth > width {
				newLines = append(newLines, sb.String())
				sb.Reset()
				currentWidth = 0.0
			}
		}
		if sb.Len() > 0 {
			newLines = append(newLines, sb.String())
		}
	}
	return newLines
}
