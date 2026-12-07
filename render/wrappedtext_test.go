package render

import (
	"image"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tronbyt/gg"
)

func TestWrappedTextWithBounds(t *testing.T) {
	text := &WrappedText{Content: "AB CD."}
	require.NoError(t, text.Init(nil))

	// Sufficient space to fit on single line
	im := PaintWidget(text, image.Rect(0, 0, 25, 8), 0)
	require.NoError(t, checkImage([]string{
		"....." + "........" + "....." + ".......",
		".ww.." + "www....." + ".ww.." + "www....",
		"w..w." + "w..w...." + "w..w." + "w..w...",
		"w..w." + "www....." + "w...." + "w..w...",
		"wwww." + "w..w...." + "w...." + "w..w...",
		"w..w." + "w..w...." + "w..w." + "w..w...",
		"w..w." + "www....." + ".ww.." + "www..w.",
		"....." + "........" + "....." + ".......",
	}, im))

	// Reduce avaialable width and it wraps
	im = PaintWidget(text, image.Rect(0, 0, 21, 16), 0)
	require.NoError(t, checkImage([]string{
		"....." + ".......",
		".ww.." + "www....",
		"w..w." + "w..w...",
		"w..w." + "www....",
		"wwww." + "w..w...",
		"w..w." + "w..w...",
		"w..w." + "www....",
		"....." + ".......",
		"....." + ".......",
		".ww.." + "www....",
		"w..w." + "w..w...",
		"w...." + "w..w...",
		"w...." + "w..w...",
		"w..w." + "w..w...",
		".ww.." + "www..w.",
		"....." + ".......",
	}, im))

	// Overflow is cut off
	im = PaintWidget(text, image.Rect(0, 0, 7, 12), 0)
	require.NoError(t, checkImage([]string{
		"....." + "..",
		".ww.." + "ww",
		"w..w." + "w.",
		"w..w." + "ww",
		"wwww." + "w.",
		"w..w." + "w.",
		"w..w." + "ww",
		"....." + "..",
		"....." + "..",
		".ww.." + "ww",
		"w..w." + "w.",
		"w...." + "w.",
	}, im))
}

func TestWrappedTextWithsize(t *testing.T) {
	// Weight and Height parameters override the bounds
	text := &WrappedText{Content: "AB CD.", Width: 7, Height: 12}
	require.NoError(t, text.Init(nil))
	im := PaintWidget(text, image.Rect(0, 0, 40, 40), 0)
	require.NoError(t, checkImage([]string{
		"....." + "..",
		".ww.." + "ww",
		"w..w." + "w.",
		"w..w." + "ww",
		"wwww." + "w.",
		"w..w." + "w.",
		"w..w." + "ww",
		"....." + "..",
		"....." + "..",
		".ww.." + "ww",
		"w..w." + "w.",
		"w...." + "w.",
	}, im))

	// Height can be overridden separately
	text = &WrappedText{Content: "AB CD.", Height: 12}
	require.NoError(t, text.Init(nil))
	im = PaintWidget(text, image.Rect(0, 0, 9, 40), 0)
	require.NoError(t, checkImage([]string{
		"....." + "....",
		".ww.." + "www.",
		"w..w." + "w..w",
		"w..w." + "www.",
		"wwww." + "w..w",
		"w..w." + "w..w",
		"w..w." + "www.",
		"....." + "....",
		"....." + "....",
		".ww.." + "www.",
		"w..w." + "w..w",
		"w...." + "w..w",
	}, im))

	// Ditto for Width
	text = &WrappedText{Content: "AB CD.", Width: 3}
	require.NoError(t, text.Init(nil))
	im = PaintWidget(text, image.Rect(0, 0, 9, 5), 0)
	require.NoError(t, checkImage([]string{
		"...",
		".ww",
		"w..",
		"w..",
		"www",
	}, im))
}

func TestWrappedTextLineSpacing(t *testing.T) {
	// Single pixel line space
	text := &WrappedText{Content: "AB CD.", LineSpacing: 1}
	require.NoError(t, text.Init(nil))
	im := PaintWidget(text, image.Rect(0, 0, 21, 16), 0)
	require.NoError(t, checkImage([]string{
		"....." + ".......",
		".ww.." + "www....",
		"w..w." + "w..w...",
		"w..w." + "www....",
		"wwww." + "w..w...",
		"w..w." + "w..w...",
		"w..w." + "www....",
		"....." + ".......",
		"....." + ".......",
		"....." + ".......",
		".ww.." + "www....",
		"w..w." + "w..w...",
		"w...." + "w..w...",
		"w...." + "w..w...",
		"w..w." + "w..w...",
		".ww.." + "www..w.",
	}, im))

	// Add another one
	text = &WrappedText{Content: "AB CD.", LineSpacing: 2}
	require.NoError(t, text.Init(nil))
	im = PaintWidget(text, image.Rect(0, 0, 21, 16), 0)
	require.NoError(t, checkImage([]string{
		"....." + ".......",
		".ww.." + "www....",
		"w..w." + "w..w...",
		"w..w." + "www....",
		"wwww." + "w..w...",
		"w..w." + "w..w...",
		"w..w." + "www....",
		"....." + ".......",
		"....." + ".......",
		"....." + ".......",
		"....." + ".......",
		".ww.." + "www....",
		"w..w." + "w..w...",
		"w...." + "w..w...",
		"w...." + "w..w...",
		"w..w." + "w..w...",
	}, im))
}

func TestWrappedTextAlignment(t *testing.T) {
	// Default to left align.
	text := &WrappedText{Content: "AB CD."}
	require.NoError(t, text.Init(nil))
	im := PaintWidget(text, image.Rect(0, 0, 21, 16), 0)
	require.NoError(t, checkImage([]string{
		"......." + ".....",
		".ww..ww" + "w....",
		"w..w.w." + ".w...",
		"w..w.ww" + "w....",
		"wwww.w." + ".w...",
		"w..w.w." + ".w...",
		"w..w.ww" + "w....",
		"......." + ".....",
		"......." + ".....",
		".ww..ww" + "w....",
		"w..w.w." + ".w...",
		"w....w." + ".w...",
		"w....w." + ".w...",
		"w..w.w." + ".w...",
		".ww..ww" + "w..w.",
		"......." + ".....",
	}, im))

	// Right alignment.
	text = &WrappedText{Content: "AB CD.", Align: "right"}
	require.NoError(t, text.Init(nil))
	im = PaintWidget(text, image.Rect(0, 0, 21, 16), 0)
	require.NoError(t, checkImage([]string{
		"......." + ".....",
		"...ww.." + "www..",
		"..w..w." + "w..w.",
		"..w..w." + "www..",
		"..wwww." + "w..w.",
		"..w..w." + "w..w.",
		"..w..w." + "www..",
		"......." + ".....",
		"......." + ".....",
		".ww..ww" + "w....",
		"w..w.w." + ".w...",
		"w....w." + ".w...",
		"w....w." + ".w...",
		"w..w.w." + ".w...",
		".ww..ww" + "w..w.",
		"......." + ".....",
	}, im))

	// Center alignment.
	text = &WrappedText{Content: "AB CD.", Align: "center"}
	require.NoError(t, text.Init(nil))
	im = PaintWidget(text, image.Rect(0, 0, 21, 16), 0)
	require.NoError(t, checkImage([]string{
		"......." + ".....",
		"..ww..w" + "ww...",
		".w..w.w" + "..w..",
		".w..w.w" + "ww...",
		".wwww.w" + "..w..",
		".w..w.w" + "..w..",
		".w..w.w" + "ww...",
		"......." + ".....",
		"......." + ".....",
		".ww..ww" + "w....",
		"w..w.w." + ".w...",
		"w....w." + ".w...",
		"w....w." + ".w...",
		"w..w.w." + ".w...",
		".ww..ww" + "w..w.",
		"......." + ".....",
	}, im))
}

func TestWrappedTextMissingFont(t *testing.T) {
	text := &WrappedText{Content: "AB CD.", Font: "missing"}
	require.Error(t, text.Init(nil))
}

func TestWrappedTextWordBreak(t *testing.T) {
	// A long word that definitely doesn't fit in 10 pixels.
	// Default font is usually around 5-6 pixels wide per char.
	content := "LONGLONGWORD"
	width := 10

	// Case 1: WordBreak = false (default)
	text := &WrappedText{Content: content, Width: width}
	require.NoError(t, text.Init(nil))

	bounds := text.PaintBounds(image.Rect(0, 0, 100, 100), 0)
	// Should be single line height (e.g. 8 or similar)
	singleLineHeight := bounds.Dy()

	// Case 2: WordBreak = true
	text2 := &WrappedText{Content: content, Width: width, WordBreak: true}
	require.NoError(t, text2.Init(nil))

	bounds2 := text2.PaintBounds(image.Rect(0, 0, 100, 100), 0)

	// Should be multiple lines, so height should be significantly larger.
	assert.Greater(t, bounds2.Dy(), singleLineHeight, "WordBreak should wrap text and increase height")
}

// wrapLines returns the lines WrappedText draws for text in the given font
// and width.
func wrapLines(t *testing.T, fontName, text string, width int, wordBreak bool) []string {
	t.Helper()
	face, err := GetFont(fontName)
	require.NoError(t, err)
	dc := gg.NewContext(width, 0)
	dc.SetFontFace(face)
	return wrapContent(dc, face, text, float64(width), wordBreak)
}

func assertLinesFit(t *testing.T, fontName string, lines []string, width int) {
	t.Helper()
	face, err := GetFont(fontName)
	require.NoError(t, err)
	dc := gg.NewContext(width, 0)
	dc.SetFontFace(face)
	for _, line := range lines {
		w, _ := dc.MeasureString(line)
		assert.LessOrEqual(t, w, float64(width), "line %q is wider than %d", line, width)
	}
}

func TestWrappedTextLeadingSpace(t *testing.T) {
	want := []string{"Pearl Harbor Remembrance", "Day"}
	require.Equal(t, want, wrapLines(t, "tb-8", "Pearl Harbor Remembrance Day", 128, false))

	// A leading space must not change where the text wraps.
	lines := wrapLines(t, "tb-8", " Pearl Harbor Remembrance Day", 128, false)
	assert.Equal(t, want, lines)
	assertLinesFit(t, "tb-8", lines, 128)

	// Same for a leading space after a newline.
	lines = wrapLines(t, "tb-8", "Today\n Pearl Harbor Remembrance Day", 128, false)
	assert.Equal(t, []string{"Today", "Pearl Harbor Remembrance", "Day"}, lines)
	assertLinesFit(t, "tb-8", lines, 128)

	// And the widget is as tall as the clean text.
	clean := &WrappedText{Content: "Pearl Harbor Remembrance Day", Font: "tb-8"}
	require.NoError(t, clean.Init(nil))
	padded := &WrappedText{Content: " Pearl Harbor Remembrance Day", Font: "tb-8"}
	require.NoError(t, padded.Init(nil))
	bounds := image.Rect(0, 0, 128, 64)
	assert.Equal(t, clean.PaintBounds(bounds, 0), padded.PaintBounds(bounds, 0))
}

func TestWrappedTextTrailingSpaceAndCleanText(t *testing.T) {
	want := []string{"Pearl Harbor Remembrance", "Day"}
	assert.Equal(t, want, wrapLines(t, "tb-8", "Pearl Harbor Remembrance Day ", 128, false))
	assert.Equal(t, want, wrapLines(t, "tb-8", "Pearl Harbor Remembrance Day", 128, false))
	assert.Equal(t, []string{"AB CD."}, wrapLines(t, "tb-8", "AB CD.", 64, false))
}

func TestWrappedTextWhitespaceOnlyLine(t *testing.T) {
	// A whitespace-only line is kept as a blank line; an empty line is dropped.
	assert.Equal(t, []string{"a", "", "b"}, wrapLines(t, "tb-8", "a\n \nb", 64, false))
	assert.Equal(t, []string{"a", "", "b"}, wrapLines(t, "tb-8", "a\n   \nb", 64, false))
	assert.Equal(t, []string{"a", "b"}, wrapLines(t, "tb-8", "a\n\nb", 64, false))
}

func TestWrappedTextWordBreakLeadingSpace(t *testing.T) {
	want := wrapLines(t, "tb-8", "Pearl Harbor Remembrance Day", 50, true)
	lines := wrapLines(t, "tb-8", " Pearl Harbor Remembrance Day", 50, true)
	assert.Equal(t, want, lines)
	assertLinesFit(t, "tb-8", lines, 50)
}
