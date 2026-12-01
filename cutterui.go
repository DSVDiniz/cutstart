// Copyright (C) 2026  Davi Silva Valério Diniz <davi.diniz101@gmail.com>
//
// This program is free software; you can redistribute it and/or modify
// it under the terms of the GNU General Public License as published by
// the Free Software Foundation; either version 2 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU General Public License for more details.
//
// You should have received a copy of the GNU General Public License along
// with this program; if not, see <https://www.gnu.org/licenses/>.
package main

import (
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	rl "github.com/gen2brain/raylib-go/raylib"
)

const SCROLLING_TITLE_SPEED = 100
const SCROLLING_TEXT_INITIAL_WAIT = 3

var DarkRed = rl.Color{117, 0, 44, 255}
var DarkDarkRed = rl.Color{117 - 20, 0, 44 - 20, 255}
var DarkYellow = rl.Color{153, 149, 0, 255}
var DarkOrange = rl.Color{255 - 20, 161 - 20, 0, 255}
var COLORS = []rl.Color{
	rl.LightGray, rl.Gray, rl.DarkGray, rl.Yellow, rl.Gold,
	rl.Orange, rl.Pink, rl.Red, rl.Maroon, rl.Green, rl.Lime,
	rl.DarkGreen, rl.SkyBlue, rl.Blue, rl.DarkBlue, rl.Purple,
	rl.Violet, rl.DarkPurple, rl.Beige, rl.Brown, rl.DarkBrown,
	rl.White, rl.Black, rl.Blank, rl.Magenta, rl.RayWhite, DarkRed,
	DarkYellow, DarkOrange,
}

var Alloc uint64
var TotalAlloc uint64
var Sys uint64
var NumGC uint32

func MonitorMemory() {
	for {
		var m runtime.MemStats
		runtime.ReadMemStats(&m)
		Alloc = m.Alloc / 1024 / 1024
		TotalAlloc = m.TotalAlloc / 1024 / 1024
		Sys = m.Sys / 1024 / 1024
		NumGC = m.NumGC
		time.Sleep(5 * time.Second)
	}
}

func DrawDebugInfo(font Font, bounds *rl.Rectangle) {
	const padding = 10
	statusBarText := fmt.Sprintf("FPS: %d FrameTime:%.2fms Alloc: %vMiB TotalAlloc: %vMiB Sys: %vMiB NumGC: %v", rl.GetFPS(), rl.GetFrameTime()*1000, Alloc, TotalAlloc, Sys, NumGC)
	//statusBarText += fmt.Sprintf(" U.LayerIndex: %d U.Layers: %d", uiInput.User.LayerIndex, uiInput.User.Layers)
	text, lines := WrapMonospaceSlow(
		[]rune(statusBarText),
		font.CharacterWidth, font.Spacing, bounds.Width-padding*2,
	)
	fpsInfoArea := CutTop(bounds, font.Padding*float32(lines))
	rl.DrawRectangleRec(fpsInfoArea, rl.Black)
	rl.DrawRectangleLinesEx(fpsInfoArea, 1, rl.White)
	textPos := rl.Vector2{
		fpsInfoArea.X + padding,
		fpsInfoArea.Y + (fpsInfoArea.Height-(font.Size*float32(lines)))/2,
	}
	DrawText(font, textPos, string(text), rl.White)
}

func GetSystemFont() (string, error) {
	cmd := exec.Command("fc-match", "--format=%{file}\n", "monospace")
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("error running fc-match: %s", err)
	}
	fontPath := strings.TrimSpace(string(out))
	return fontPath, nil
}

func GenerateExtendedChars(amount int64) []rune {
	extendedChars := make([]rune, amount)
	for i := 0; i < len(extendedChars); i++ {
		extendedChars[i] = rune(i + 32) //skipping 32 control characters
	}
	return extendedChars
}

type Font struct {
	Font              rl.Font
	Resolution        int32
	Size              float32
	Spacing           float32
	LineSpacing       float32
	WhiteSpaceWidth   float32
	Padding           float32
	CharacterWidth    float32
	IsMonospace       bool
	MeasuredTextCache map[string]rl.Vector2
}

func NewFont(fontPath string, font_size float32, codepointSize int64) Font {
	font_resolution := int32(font_size * 3)
	font_spacing := font_size * 0.05
	if font_size <= 14 {
		fmt.Printf("raylib does not render very small ttf fonts - yours is %f, bitmap fonts are better in this case\n", font_size)
		font_spacing = 0
	}
	line_spacing := font_size * 0.25
	font := NewFontEx(fontPath, font_resolution, font_size, font_spacing, line_spacing, codepointSize)
	return font
}
func NewFontEx(fontPath string, font_resolution int32, font_size, font_spacing, line_spacing float32, codepointSize int64) Font {
	rlFont := rl.LoadFontEx(fontPath, font_resolution, GenerateExtendedChars(codepointSize))
	font := Font{rlFont, font_resolution, font_size, font_spacing, line_spacing, 0, 0, 0, false, make(map[string]rl.Vector2, 0)}
	font.WhiteSpaceWidth = rl.MeasureTextEx(font.Font, " ", font.Size, font.Spacing).X
	font.Padding = font.Size * 1.5
	font.CharacterWidth = rl.MeasureTextEx(font.Font, "A", font.Size, font.Spacing).X
	rl.SetTextureFilter(font.Font.Texture, rl.FilterBilinear)
	return font
}
func (f Font) Em(x float32) float32 {
	return f.Size * x
}
func (f Font) LineSize() float32 {
	return f.Size + f.LineSpacing
}

// goes char by char, looks for "\n"
func WrapMonospaceSlow(
	str []rune,
	charWidth, spacing, maxWidth float32,
) (_result []rune, _lines int) {
	maxChars := int(Ceil(maxWidth / (charWidth + spacing)))
	_result = make([]rune, 0)
	count := 0
	_lines = 0
	for _, r := range str {
		_result = append(_result, r)
		if r == '\n' {
			_lines++
			count = 0
		} else {
			count++
		}
		if count >= maxChars {
			_result = append(_result, '\n')
			_lines++
			count = 0
		}
	}
	return _result, _lines + 1
}

func DrawText(font Font, pos rl.Vector2, text string, color rl.Color) {
	rl.DrawTextEx(font.Font, text, pos, font.Size, font.Spacing, color)
}
func MeasureText(font Font, text string) rl.Vector2 {
	if font.IsMonospace {
		return rl.Vector2{float32(utf8.RuneCountInString(text)) * (font.CharacterWidth + font.Spacing), font.Size}
	} else {
		dim, ok := font.MeasuredTextCache[text]
		if ok {
			return dim
		} else {
			dim = rl.MeasureTextEx(font.Font, text, font.Size, font.Spacing)
			font.MeasuredTextCache[text] = dim
			return dim
		}
	}
}
func DrawBox(bounds rl.Rectangle, thickness float32, background, border rl.Color) {
	rl.DrawRectangleRec(bounds, background)
	rl.DrawRectangleLinesEx(bounds, thickness, border)
}
func DrawBoxEx(bounds rl.Rectangle, theme BoxTheme) {
	rl.DrawRectangleRec(bounds, theme.Bg)
	rl.DrawRectangleLinesEx(bounds, theme.Thickness, theme.Border)
}
func DrawBoxEx2(bounds rl.Rectangle, theme BoxTextTheme) {
	rl.DrawRectangleRec(bounds, theme.Bg)
	rl.DrawRectangleLinesEx(bounds, theme.Thickness, theme.Border)
}

func CutRight(r *rl.Rectangle, width float32) rl.Rectangle {
	w := min(r.Width, width)
	right := rl.Rectangle{
		r.X + r.Width - w, r.Y,
		w, r.Height,
	}
	r.Width -= w
	return right
}
func CutLeft(r *rl.Rectangle, width float32) rl.Rectangle {
	w := min(r.Width, width)
	left := rl.Rectangle{
		r.X, r.Y,
		w, r.Height,
	}
	r.Width -= w
	r.X += w
	return left
}
func CutTop(r *rl.Rectangle, height float32) rl.Rectangle {
	h := min(r.Height, height)
	top := rl.Rectangle{
		r.X, r.Y,
		r.Width, h,
	}
	r.Height -= h
	r.Y += h
	return top
}
func Pad(r rl.Rectangle, pad float32) rl.Rectangle {
	return rl.Rectangle{
		r.X + pad,
		r.Y + pad,
		r.Width - pad*2,
		r.Height - pad*2,
	}
}
func BeginScissorMode(rec rl.Rectangle) {
	rl.BeginScissorMode(int32(rec.X), int32(rec.Y), int32(rec.Width), int32(rec.Height))
}

type TextJustify int

const (
	TEXT_CENTER TextJustify = iota
	TEXT_RIGHT
	TEXT_LEFT
)

type BoxTextTheme struct {
	Thickness float32
	Text      rl.Color
	Border    rl.Color
	Bg        rl.Color
}
type BoxTheme struct {
	Thickness float32
	Border    rl.Color
	Bg        rl.Color
}

func DrawBoundedText(
	font Font,
	text string,
	bounds rl.Rectangle,
	textJustify TextJustify,
	textColor, bg rl.Color,
) {
	lines := strings.Split(text, "\n")
	height := font.Size
	if len(lines) > 1 {
		height = float32(len(lines)) * (font.Size + font.LineSpacing)
	}
	pos := rl.Vector2{}
	pos.Y = bounds.Y + (bounds.Height-height)/2
	for _, l := range lines {
		dim := MeasureText(font, l)
		switch textJustify {
		case TEXT_CENTER:
			pos.X = bounds.X + (bounds.Width-dim.X)/2
		case TEXT_RIGHT:
			pos.X = bounds.X + bounds.Width - dim.X
		case TEXT_LEFT:
			pos.X = bounds.X + font.Spacing
		}
		rl.DrawRectangleRec(rl.Rectangle{pos.X, pos.Y, dim.X, dim.Y}, bg)
		DrawText(font, pos, l, textColor)
		pos.Y += font.Size + font.LineSpacing
	}
}

type TextColorStyle struct {
	Text         rl.Color
	Bg           rl.Color
	Index, Range int
}

func DrawMultiColoredBoundedText2(
	font Font,
	text string,
	bounds rl.Rectangle,
	textJustify TextJustify,
	defaultStyle TextColorStyle,
	styles []TextColorStyle,
) {
	lines := strings.Split(text, "\n")
	height := font.Size
	if len(lines) > 1 {
		height = float32(len(lines)) * (font.Size + font.LineSpacing)
	}

	strIndex := 0
	styleIndex := 0
	linePos := rl.Vector2{}
	linePos.Y = bounds.Y + (bounds.Height-height)/2
	for _, l := range lines {
		dim := MeasureText(font, l)
		switch textJustify {
		case TEXT_CENTER:
			linePos.X = bounds.X + (bounds.Width-dim.X)/2
		case TEXT_RIGHT:
			linePos.X = bounds.X + bounds.Width - dim.X
		case TEXT_LEFT:
			linePos.X = bounds.X + font.Spacing
		}
		charPos := rl.Vector2{linePos.X, linePos.Y}
		if len(styles) > 0 {
			for i := range l {
				s := styles[styleIndex]
				if strIndex >= s.Index+s.Range && styleIndex < len(styles)-1 {
					styleIndex++
					s = styles[styleIndex]
				}
				chosenStyle := defaultStyle
				if strIndex >= s.Index && strIndex < s.Index+s.Range {
					chosenStyle = s
				}
				charBgRec := rl.Rectangle{charPos.X, charPos.Y, font.CharacterWidth, dim.Y}
				rl.DrawRectangleRec(charBgRec, chosenStyle.Bg)
				rl.DrawTextEx(font.Font, string(l[i]), charPos, font.Size, font.Spacing, chosenStyle.Text)
				strIndex++
				charPos.X += font.CharacterWidth
			}
		} else {
			rl.DrawRectangleRec(rl.Rectangle{linePos.X, linePos.Y, dim.X, dim.Y}, defaultStyle.Bg)
			DrawText(font, linePos, l, defaultStyle.Text)
		}

		linePos.Y += font.Size + font.LineSpacing
		strIndex++
	}
}
func DrawTextBox(
	font Font,
	text string,
	bounds rl.Rectangle,
	textJustify TextJustify,
	theme BoxTextTheme,
) {
	dim := MeasureText(font, text)
	DrawBox(bounds, theme.Thickness, theme.Bg, theme.Border)
	pos := rl.Vector2{}
	switch textJustify {
	case TEXT_CENTER:
		pos.X = bounds.X + (bounds.Width-dim.X)/2
		pos.Y = bounds.Y + (bounds.Height-dim.Y)/2
	case TEXT_RIGHT:
		pos.X = bounds.X + bounds.Width - dim.X
		pos.Y = bounds.Y + (bounds.Height-dim.Y)/2
	case TEXT_LEFT:
		pos.X = bounds.X + (font.Spacing * 2)
		pos.Y = bounds.Y + (bounds.Height-dim.Y)/2
	}
	DrawText(font, pos, text, theme.Text)
}

type ScrollFilter[T comparable] struct {
	SLE         *SingleLineEditor
	IsFiltering bool
	Items       []T
	Cursor      int
}

// use the constructor functions because there's a bunch of fields that need default values
// and go doesn't have default values
type Scroll[T comparable] struct {
	Cursor              int
	OffsetY             int
	PaddingX            float32
	GapY                float32
	TotalItems          int
	ItemHeight          float32
	MaxDisplayableItems int

	//specific for tree scroll
	TreeTabSize float32

	//specific for filter
	FilterSLE           *SingleLineEditor
	PreviousFilterValue string
	FilterInputActive   bool
	FilterItems         []T
	FilterIndexes       []int
	FilterCursor        int

	//mouse input only
	Hitboxes []rl.Rectangle

	DirtyRectangle
}

func NewScroll[T comparable](itemHeight float32) Scroll[T] {
	return Scroll[T]{
		ItemHeight: itemHeight,
	}
}

func GetPuck(
	scrollBar rl.Rectangle,
	offsetY int,
	maxDisplayableRows int,
	totalRows int,
	maxColumns int,
	minSize float32,
) rl.Rectangle {
	if totalRows == 0 || maxColumns == 0 {
		return scrollBar
	}
	maxOffset := totalRows - maxDisplayableRows
	puckHeight := Max((float32(maxDisplayableRows)/float32(totalRows))*scrollBar.Height, minSize)
	var puckOffset float32
	if maxOffset > 0 {
		puckOffset = float32(offsetY) / float32(maxOffset) * (scrollBar.Height - puckHeight)
	}
	puckOffset = Max(0, Min(puckOffset, scrollBar.Height-puckHeight))
	return rl.Rectangle{scrollBar.X, scrollBar.Y + puckOffset, scrollBar.Width, puckHeight}
}

func IsFilterActive[T comparable](s Scroll[T]) bool {
	return s.FilterSLE != nil && (s.FilterInputActive || len(s.FilterSLE.Text) > 0)
}

type ScrollTheme struct {
	BoxTheme
	Puck               rl.Color
	PuckThickness      float32
	MinPuckSize        float32
	CursorPuck         rl.Color
	SelectedCursorPuck rl.Color
	MinCursorPuckSize  float32
	Filter             BoxTextTheme
	SLE                SingleLineEditorTheme
}

func NewDefaultScrollTheme() ScrollTheme {
	return ScrollTheme{
		BoxTheme:           BoxTheme{1, rl.White, rl.Black},
		Puck:               rl.Red,
		PuckThickness:      8,
		MinPuckSize:        10,
		CursorPuck:         rl.Blue,
		SelectedCursorPuck: rl.Yellow,
		MinCursorPuckSize:  5,
		Filter:             BoxTextTheme{1, rl.Yellow, rl.Yellow, rl.Black},
		SLE:                SingleLineEditorTheme{rl.Yellow, rl.White, rl.Blue},
	}
}

func DrawScrollEx[T comparable](
	font Font,
	bounds rl.Rectangle,
	s *Scroll[T],
	allItems []T,
	selectedIndexes map[int]struct{},
	theme ScrollTheme,
	dt float32,
	drawItem func(itemBounds rl.Rectangle, index int, item T, selected, highlighted bool),
) {
	const (
		label_text = "Filter: "
	)

	if rerender, textureBounds := StartDirtyRectangle(&s.DirtyRectangle, bounds); rerender {
		items := allItems
		if len(items) == 0 {
			rl.EndTextureMode() //StartDirtyRectangle does a rl.StartTextureMode()
			return
		}
		if s.FilterSLE != nil && len(s.FilterSLE.Text) > 0 {
			items = s.FilterItems
		}
		if IsFilterActive(*s) {
			filterBounds := CutTop(&textureBounds, font.Size)
			labelBounds := CutLeft(&filterBounds, MeasureText(font, label_text).X)
			DrawTextBox(font, label_text, labelBounds, TEXT_LEFT, theme.Filter)
			DrawBox(filterBounds, theme.Filter.Thickness, theme.Filter.Bg, theme.Filter.Border)
			filterLabelPos := rl.Vector2{filterBounds.X + font.WhiteSpaceWidth, filterBounds.Y}
			BeginScissorMode(filterBounds)
			DrawSLEEx(font, s.FilterSLE, filterLabelPos, theme.SLE, s.FilterInputActive, dt)
			rl.EndScissorMode()
		}
		s.MaxDisplayableItems = int(Floor(textureBounds.Height / (s.ItemHeight + s.GapY)))
		yRemainder := (textureBounds.Height - (s.ItemHeight+s.GapY)*float32(s.MaxDisplayableItems)) / 2
		s.TotalItems = len(items)
		if s.MaxDisplayableItems < s.TotalItems {
			scrollBar := CutRight(&textureBounds, theme.PuckThickness)
			scrollBar.Height -= 1 // todo: this is a hack, try to find out why I need this
			DrawBoxEx(scrollBar, theme.BoxTheme)
			maxHorizontalItems := 1
			puckOffset := float32(s.Cursor*maxHorizontalItems) / float32(s.TotalItems) * (scrollBar.Height - theme.MinCursorPuckSize)
			puckRec := GetPuck(scrollBar, s.OffsetY, s.MaxDisplayableItems, s.TotalItems, maxHorizontalItems, theme.MinPuckSize)
			rl.DrawRectangleRec(Pad(puckRec, theme.Thickness), theme.Puck)

			for i := range items {
				_, selected := selectedIndexes[i]
				if selected {
					selectedPuckOffset := float32(i*maxHorizontalItems) / float32(s.TotalItems) * (scrollBar.Height - theme.MinCursorPuckSize)
					selectedCursorRec := rl.Rectangle{
						scrollBar.X,
						scrollBar.Y + selectedPuckOffset,
						scrollBar.Width,
						theme.MinCursorPuckSize,
					}
					rl.DrawRectangleRec(Pad(selectedCursorRec, theme.Thickness), theme.SelectedCursorPuck)
				}
			}
			cursorRec := rl.Rectangle{
				scrollBar.X,
				scrollBar.Y + puckOffset,
				scrollBar.Width,
				theme.MinCursorPuckSize,
			}
			rl.DrawRectangleRec(Pad(cursorRec, theme.Thickness), theme.CursorPuck)
		}
		cursor := GetCursor(s)
		BeginScissorMode(textureBounds)
		max := Min(s.OffsetY+s.MaxDisplayableItems-1, len(items)-1)
		s.Hitboxes = make([]rl.Rectangle, max+1)
		for i := s.OffsetY; i <= max; i++ {
			item := items[i]
			rec := rl.Rectangle{
				textureBounds.X + theme.Thickness + s.PaddingX,
				textureBounds.Y + yRemainder + theme.Thickness + (s.ItemHeight+s.GapY)*float32(i-s.OffsetY),
				textureBounds.Width - theme.Thickness*2 - s.PaddingX*2,
				s.ItemHeight,
			}
			hitbox := rl.Rectangle{rec.X + bounds.X, rec.Y + bounds.Y, rec.Width, rec.Height}
			s.Hitboxes[i-s.OffsetY] = hitbox
			_, selected := selectedIndexes[i]
			drawItem(rec, i, item, selected, i == cursor)
		}
		rl.EndScissorMode()
	}
	EndDirtyRectangle(&s.DirtyRectangle, bounds)
}

type DirtyRectangle struct {
	Dirty      bool
	PrevBounds rl.Rectangle
	Texture    rl.RenderTexture2D
}

func StartDirtyRectangle(d *DirtyRectangle, bounds rl.Rectangle) (_rerender bool, _textureBounds rl.Rectangle) {
	textureBounds := rl.Rectangle{0, 0, bounds.Width, bounds.Height}
	if !RectangleEquals(d.PrevBounds, bounds) {
		d.Dirty = true
		d.PrevBounds = bounds
		if d.Texture.ID > 0 {
			rl.UnloadRenderTexture(d.Texture)
		}
		d.Texture = rl.LoadRenderTexture(int32(bounds.Width), int32(bounds.Height))
		rl.BeginTextureMode(d.Texture)
		rl.ClearBackground(rl.Blank)
		return true, textureBounds
	} else if d.Dirty {
		rl.BeginTextureMode(d.Texture)
		rl.ClearBackground(rl.Blank)
		return true, textureBounds
	}
	return false, textureBounds
}
func EndDirtyRectangle(d *DirtyRectangle, bounds rl.Rectangle) {
	if d.Dirty {
		rl.EndTextureMode()
		d.Dirty = false
	}
	rec := rl.Rectangle{0, 0, bounds.Width, -bounds.Height}
	pos := rl.Vector2{bounds.X, bounds.Y}
	rl.DrawTextureRec(d.Texture.Texture, rec, pos, rl.White)
}

var SCROLL_KEYBINDINGS = []KeyBind{
	{SCROLL_SELECT_CURSOR_UP, MOD_SHIFT | rl.KeyUp},
	{SCROLL_SELECT_CURSOR_DOWN, MOD_SHIFT | rl.KeyDown},
	{SCROLL_CURSOR_DOWN, rl.KeyDown},
	{SCROLL_SELECT_PAGE_DOWN, MOD_SHIFT | rl.KeyPageDown},
	{SCROLL_CURSOR_PAGE_DOWN, rl.KeyPageDown},
	{SCROLL_SELECT_PAGE_UP, MOD_SHIFT | rl.KeyPageUp},
	{SCROLL_CURSOR_PAGE_UP, rl.KeyPageUp},
	{SCROLL_SELECT_HOME, MOD_SHIFT | rl.KeyHome},
	{SCROLL_CURSOR_HOME, rl.KeyHome},
	{SCROLL_SELECT_END, MOD_SHIFT | rl.KeyEnd},
	{SCROLL_CURSOR_END, rl.KeyEnd},
	{SCROLL_CURSOR_UP, rl.KeyUp},
	{SCROLL_SELECT_ALL, MOD_CTRL | rl.KeyA},
	{SCROLL_SELECT, rl.KeySpace},
	{SCROLL_FILTER, MOD_CTRL | rl.KeyF},
	{SCROLL_CANCEL, rl.KeyEscape},
}

func GetCursor[T comparable](s *Scroll[T]) int {
	if IsFilterActive(*s) {
		return s.FilterCursor
	}
	return s.Cursor
}
func SetCursor[T comparable](s *Scroll[T], new int) {
	if IsFilterActive(*s) {
		s.FilterCursor = new
		return
	}
	s.Cursor = new
}
func GetHighlightedScrollItem[T comparable](s Scroll[T], allItems []T) T {
	var item T
	if IsFilterActive(s) {
		if len(s.FilterItems) > 0 {
			item = s.FilterItems[s.FilterCursor]
		}
		return item
	}
	if len(allItems) > 0 {
		item = allItems[s.Cursor]
	}
	return item
}
func CenterCursor[T comparable](s *Scroll[T]) {
	max := s.MaxDisplayableItems + 1
	cursor := s.Cursor
	if IsFilterActive(*s) {
		cursor = s.FilterCursor
	}
	if cursor < s.OffsetY {
		s.OffsetY = Max(0, cursor-(max/2))
	} else if cursor > s.OffsetY+s.MaxDisplayableItems-1 {
		t := Max(s.TotalItems-s.MaxDisplayableItems-1, 0)
		s.OffsetY = Min(cursor-(max/2), t)
	}
}

func ScrollInput[T comparable](
	input *Input,
	bounds rl.Rectangle,
	s *Scroll[T],
	allItems []T,
	selectedIndexes *map[int]struct{},
	filterFunc func(query string, items []T) (_filteredItems []T, _indexes []int),
) {
	if s.FilterSLE != nil && s.FilterInputActive {
		sleResult := s.FilterSLE.Input(input, DEFAULT_SLE_KEYBINDINGS)
		switch sleResult {
		case SLE_R_HAD_CHAR_INPUT:
			s.Dirty = true
			fallthrough
		case SLE_R_NO_INPUT:
			//user still has control over some scroll input here
			if len(s.FilterSLE.Text) > 0 && s.PreviousFilterValue != string(s.FilterSLE.Text) {
				s.PreviousFilterValue = string(s.FilterSLE.Text)
				s.FilterItems, s.FilterIndexes = filterFunc(string(s.FilterSLE.Text), allItems)
				max := len(s.FilterItems) - s.MaxDisplayableItems - 1
				if max < 0 {
					s.FilterCursor = 0
				} else {
					s.FilterCursor = Clamp(s.FilterCursor, 0, len(s.FilterItems)-s.MaxDisplayableItems-1)
				}
			}
		case SLE_R_HAD_INPUT:
			s.Dirty = true
		case SLE_R_ACCEPT:
			s.Dirty = true
			//accept the filter, let user have full control over scroll
			s.FilterInputActive = false
		case SLE_R_QUIT:
			s.Dirty = true
			//we cancel out of the filtering, showing all files
			if len(s.FilterIndexes) > 0 { //go to the file that the filter cursor was on
				itemIndex := s.FilterIndexes[s.FilterCursor]
				s.Cursor = itemIndex
			}
			s.FilterInputActive = false
			s.FilterSLE.Reset()
			s.FilterItems = nil
			s.FilterIndexes = nil
			CenterCursor(s)
		}
		return
	}
	items := allItems
	if s.FilterSLE != nil && len(s.FilterSLE.Text) > 0 {
		items = s.FilterItems
	}
	action := input.CheckAction(SCROLL_KEYBINDINGS, true)
	mousePos := rl.GetMousePosition()
	if rl.CheckCollisionPointRec(mousePos, bounds) {
		wheelY := rl.GetMouseWheelMove()
		if wheelY > 0 {
			s.OffsetY = Clamp(s.OffsetY-1, 0, len(allItems))
			s.Dirty = true
			return
		} else if wheelY < 0 {
			s.OffsetY = Clamp(s.OffsetY+1, 0, len(allItems))
			s.Dirty = true
			return
		}
		if rl.IsMouseButtonPressed(rl.MouseLeftButton) {
			for i, h := range s.Hitboxes {
				if rl.CheckCollisionPointRec(mousePos, h) {
					SetCursor(s, s.OffsetY+i)
					s.Dirty = true
					return
				}
			}
		}
	}
	cursor := GetCursor(s)
	switch action {
	case SCROLL_SELECT_CURSOR_UP:
		if selectedIndexes != nil {
			(*selectedIndexes)[cursor] = struct{}{}
		}
		newPos := Clamp(cursor-1, 0, len(items)-1)
		SetCursor(s, newPos)
		if selectedIndexes != nil {
			(*selectedIndexes)[newPos] = struct{}{}
		}
	case SCROLL_SELECT_CURSOR_DOWN:
		if selectedIndexes != nil {
			(*selectedIndexes)[cursor] = struct{}{}
		}
		newPos := Clamp(cursor+1, 0, len(items)-1)
		SetCursor(s, newPos)
		if selectedIndexes != nil {
			(*selectedIndexes)[newPos] = struct{}{}
		}
	case SCROLL_SELECT_PAGE_DOWN:
		amount := s.MaxDisplayableItems - 1
		newPos := Clamp(cursor+amount, 0, len(items)-1)
		if selectedIndexes != nil {
			for i := cursor; i <= newPos; i++ {
				(*selectedIndexes)[i] = struct{}{}
			}
		}
		SetCursor(s, newPos)
	case SCROLL_SELECT_PAGE_UP:
		amount := s.MaxDisplayableItems - 1
		newPos := Clamp(cursor-amount, 0, len(items)-1)
		if selectedIndexes != nil {
			for i := cursor; i >= newPos; i-- {
				(*selectedIndexes)[i] = struct{}{}
			}
		}
		SetCursor(s, newPos)
	case SCROLL_SELECT_HOME:
		if selectedIndexes != nil {
			for i := cursor; i >= 0; i-- {
				(*selectedIndexes)[i] = struct{}{}
			}
		}
		SetCursor(s, 0)
		s.OffsetY = 0
	case SCROLL_SELECT_END:
		if selectedIndexes != nil {
			for i := cursor; i < len(items); i++ {
				(*selectedIndexes)[i] = struct{}{}
			}
		}
		SetCursor(s, len(items)-1)
		s.OffsetY = Max(len(items)-s.MaxDisplayableItems, 0)
	case SCROLL_SELECT:
		if selectedIndexes != nil {
			if _, ok := (*selectedIndexes)[cursor]; ok {
				delete((*selectedIndexes), cursor)
			} else {
				(*selectedIndexes)[cursor] = struct{}{}
			}
		}
	case SCROLL_SELECT_ALL:
		if selectedIndexes != nil {
			for i := range items {
				(*selectedIndexes)[i] = struct{}{}
			}
		}
	case SCROLL_CURSOR_UP:
		newPos := NotShitMod(cursor-1, len(items))
		SetCursor(s, newPos)
	case SCROLL_CURSOR_DOWN:
		newPos := NotShitMod(cursor+1, len(items))
		SetCursor(s, newPos)
	case SCROLL_CURSOR_PAGE_UP:
		amount := s.MaxDisplayableItems - 1
		newPos := Clamp(cursor-amount, 0, len(items)-1)
		SetCursor(s, newPos)
	case SCROLL_CURSOR_PAGE_DOWN:
		amount := s.MaxDisplayableItems - 1
		newPos := Clamp(cursor+amount, 0, len(items)-1)
		SetCursor(s, newPos)
	case SCROLL_CURSOR_HOME:
		SetCursor(s, 0)
		s.OffsetY = 0
	case SCROLL_CURSOR_END:
		SetCursor(s, len(items)-1)
		s.OffsetY = Max(len(items)-s.MaxDisplayableItems, 0)
	case SCROLL_FILTER:
		s.FilterInputActive = !s.FilterInputActive
		if s.FilterSLE != nil && len(s.FilterSLE.Text) == 0 {
			s.FilterCursor = 0
		}
		s.Dirty = true
		if IsFilterActive(*s) {
			s.PreviousFilterValue = string(s.FilterSLE.Text)
			s.FilterItems, s.FilterIndexes = filterFunc(string(s.FilterSLE.Text), allItems)
			max := len(s.FilterItems) - s.MaxDisplayableItems - 1
			if max < 0 {
				s.FilterCursor = 0
			} else {
				s.FilterCursor = Clamp(s.FilterCursor, 0, len(s.FilterItems)-s.MaxDisplayableItems-1)
			}
		} else {
			s.FilterItems = allItems
		}
	case SCROLL_CANCEL:
		if s.FilterSLE != nil && len(s.FilterSLE.Text) > 0 {
			if len(s.FilterIndexes) > 0 {
				itemIndex := s.FilterIndexes[s.FilterCursor]
				s.Cursor = itemIndex
				CenterCursor(s)
			}
			s.FilterInputActive = false
			s.FilterSLE.Reset()
			s.FilterItems = nil
		} else {
			if selectedIndexes != nil {
				if len((*selectedIndexes)) == 0 {
					input.Keys[rl.KeyEscape] = true
				} else {
					(*selectedIndexes) = make(map[int]struct{})
				}
			}
		}
	}
	if action != NONE {
		cursor := GetCursor(s)
		s.Dirty = true
		if cursor < s.OffsetY {
			s.OffsetY = cursor
		} else if cursor > s.OffsetY+s.MaxDisplayableItems-1 {
			s.OffsetY = cursor - s.MaxDisplayableItems + 1
		}
	}
}

var SCROLL_UNSELECTABLE_KEYBINDINGS = []KeyBind{
	{SCROLL_CURSOR_DOWN, rl.KeyDown},
	{SCROLL_CURSOR_PAGE_DOWN, rl.KeyPageDown},
	{SCROLL_CURSOR_PAGE_UP, rl.KeyPageUp},
	{SCROLL_CURSOR_HOME, rl.KeyHome},
	{SCROLL_CURSOR_END, rl.KeyEnd},
	{SCROLL_CURSOR_UP, rl.KeyUp},
	{SCROLL_FILTER, MOD_CTRL | rl.KeyF},
	{SCROLL_CANCEL, rl.KeyEscape},
}

type VariableScroll[T interface {
	VariableScrollItem
	comparable
}] struct {
	Cursor     int
	Velocity   float32
	GapY       float32
	PaddingX   float32
	PaddingY   float32
	FullHeight float32
	OffsetY    float32

	PuckThickness float32

	FilterSLE           *SingleLineEditor
	PreviousFilterValue string
	IsFiltering         bool
	FilterItems         []T
	FilterIndexes       []int
	FilterCursor        int

	Hitboxes []rl.Rectangle

	DirtyRectangle
}

type VariableScrollItem interface {
	GetHeight() float32
}

type GridScroll[T interface {
	VariableScrollItem
	comparable
}] struct {
	Cursor              int
	OffsetY             int
	GapX                float32
	GapY                float32
	TotalItems          int
	MaxDisplayableItems int
	MaxHorizontalItems  int
	Selected_amount     int
	Filter              *ScrollFilter[T]

	PuckThickness float32

	DirtyRectangle
}

type ScrollingTextDirection uint8

const (
	RIGHT_TO_LEFT ScrollingTextDirection = iota
	LEFT_TO_RIGHT
)

type ScrollingTextData struct {
	Pos         rl.Vector2
	Text        string
	Speed       float32
	Direction   ScrollingTextDirection
	InitialWait float32
}

type Action int

const (
	NONE Action = iota
	QUIT
	CLICK
	CANCEL

	SCROLL_CURSOR_DOWN
	SCROLL_CURSOR_PAGE_DOWN
	SCROLL_CURSOR_PAGE_UP
	SCROLL_CURSOR_HOME
	SCROLL_CURSOR_END
	SCROLL_CURSOR_UP
	SCROLL_FILTER
	SCROLL_CANCEL
	SCROLL_SELECT_CURSOR_UP
	SCROLL_SELECT_CURSOR_DOWN
	SCROLL_SELECT_PAGE_DOWN
	SCROLL_SELECT_PAGE_UP
	SCROLL_SELECT_HOME
	SCROLL_SELECT_END
	SCROLL_SELECT
	SCROLL_SELECT_ALL

	SLE_LEFT
	SLE_RIGHT
	SLE_LEFT_WORD
	SLE_RIGHT_WORD
	SLE_LINE_START
	SLE_LINE_END
	SLE_DOC_START
	SLE_DOC_END

	SLE_DELETE_RIGHT      //undo: until action changes
	SLE_DELETE_WORD_RIGHT //undo: each removal
	SLE_DELETE_RIGHT_ALL  //undo: each removal
	SLE_DELETE_LEFT       //undo: until action changes
	SLE_DELETE_WORD_LEFT  //undo: each removal
	SLE_DELETE_LEFT_ALL   //undo: each removal
	SLE_CUT               //undo: each removal
	SLE_COPY
	SLE_PASTE
	SLE_CYCLE_CASES

	SLE_SELECT_LEFT
	SLE_SELECT_RIGHT
	SLE_SELECT_LEFT_WORD
	SLE_SELECT_RIGHT_WORD
	SLE_SELECT_LINE_START
	SLE_SELECT_DOC_START
	SLE_SELECT_LINE_END
	SLE_SELECT_DOC_END
	SLE_SELECT_ALL

	SLE_UNDO
	SLE_REDO
	SLE_ACCEPT_FILTER
	SLE_AUTOCOMPLETE
	SLE_QUIT

	LAST_ACTION
)

var ACTION_STR = []string{"NONE", "QUIT", "CLICK", "CANCEL", "SCROLL_CURSOR_DOWN", "SCROLL_CURSOR_PAGE_DOWN", "SCROLL_CURSOR_PAGE_UP", "SCROLL_CURSOR_HOME", "SCROLL_CURSOR_END", "SCROLL_CURSOR_UP", "SCROLL_FILTER", "SCROLL_CANCEL", "SCROLL_SELECT_CURSOR_UP", "SCROLL_SELECT_CURSOR_DOWN", "SCROLL_SELECT_PAGE_DOWN", "SCROLL_SELECT_PAGE_UP", "SCROLL_SELECT_HOME", "SCROLL_SELECT_END", "SCROLL_SELECT", "SCROLL_SELECT_ALL", "SLE_LEFT", "SLE_RIGHT", "SLE_LEFT_WORD", "SLE_RIGHT_WORD", "SLE_LINE_START", "SLE_LINE_END", "SLE_DOC_START", "SLE_DOC_END", "SLE_DELETE_RIGHT", "SLE_DELETE_WORD_RIGHT", "SLE_DELETE_RIGHT_ALL", "SLE_DELETE_LEFT", "SLE_DELETE_WORD_LEFT", "SLE_DELETE_LEFT_ALL", "SLE_CUT", "SLE_COPY", "SLE_PASTE", "SLE_CYCLE_CASES", "SLE_SELECT_LEFT", "SLE_SELECT_RIGHT", "SLE_SELECT_LEFT_WORD", "SLE_SELECT_RIGHT_WORD", "SLE_SELECT_LINE_START", "SLE_SELECT_DOC_START", "SLE_SELECT_LINE_END", "SLE_SELECT_DOC_END", "SLE_SELECT_ALL", "SLE_UNDO", "SLE_REDO", "SLE_ACCEPT_FILTER", "SLE_AUTOCOMPLETE", "SLE_QUIT", "LAST_ACTION"}

type Input struct {
	Keys     map[int32]bool
	MousePos rl.Vector2
}

func NewInput() *Input {
	return &Input{
		Keys: make(map[int32]bool, 0),
	}
}

const (
	KEY_MASK  int32 = (1 << 27) - 1
	MOD_SUPER int32 = 1 << 27
	MOD_SHIFT int32 = 1 << 28
	MOD_CTRL  int32 = 1 << 29
	MOD_ALT   int32 = 1 << 30
)

func DecodeKeyCombo(keyCombo int32) (ctrl, shift, alt, super bool, key int32) {
	return keyCombo&MOD_CTRL == MOD_CTRL,
		keyCombo&MOD_SHIFT == MOD_SHIFT,
		keyCombo&MOD_ALT == MOD_ALT,
		keyCombo&MOD_SUPER == MOD_SUPER,
		keyCombo & KEY_MASK
}

func KeyComboToStr(keycombo int32) string {
	ctrl, shift, alt, super, key := DecodeKeyCombo(keycombo)
	var sb strings.Builder
	if ctrl {
		sb.WriteString("CTRL + ")
	}
	if shift {
		sb.WriteString("SHIFT + ")
	}
	if alt {
		sb.WriteString("ALT + ")
	}
	if super {
		sb.WriteString("SUPER + ")
	}
	sb.WriteString(KEYS_STR[key])
	return sb.String()
}

func UpdateInput(in *Input) {
	in.MousePos = rl.GetMousePosition()
	mods := int32(0)
	if rl.IsKeyDown(rl.KeyLeftShift) || rl.IsKeyDown(rl.KeyRightShift) {
		mods |= MOD_SHIFT
	}
	if rl.IsKeyDown(rl.KeyLeftControl) || rl.IsKeyDown(rl.KeyRightControl) {
		mods |= MOD_CTRL
	}
	if rl.IsKeyDown(rl.KeyLeftAlt) || rl.IsKeyDown(rl.KeyRightAlt) {
		mods |= MOD_ALT
	}
	if rl.IsKeyDown(rl.KeyLeftSuper) || rl.IsKeyDown(rl.KeyRightSuper) {
		mods |= MOD_SUPER
	}
	for _, key := range KEYS {
		mapKey := mods | key
		in.Keys[mapKey] = IsKeyPressedOrHeld(key)
	}

}

func (in *Input) CheckAction(keybinds []KeyBind, consume bool) Action {
	inp := NONE
	for _, bind := range keybinds {
		if consume {
			if in.Keys[bind.KeyCombo] {
				in.Keys[bind.KeyCombo] = false
				inp = bind.Action
				break
			}
		} else {
			if in.Keys[bind.KeyCombo] {
				inp = bind.Action
				break
			}
		}
	}
	return inp
}

func (in *Input) CheckActionEx(keybinds []Hotkey, consume bool) Action {
	inp := NONE
	for _, bind := range keybinds {
		if consume {
			if in.Keys[bind.KeyCombo] {
				in.Keys[bind.KeyCombo] = false
				inp = bind.Action
				break
			}
		} else {
			if in.Keys[bind.KeyCombo] {
				inp = bind.Action
				break
			}
		}
	}
	return inp
}

func IsKeyPressedOrHeld(key int32) bool {
	return rl.IsKeyPressed(key) || rl.IsKeyPressedRepeat(key)
}

type Hotkey struct {
	KeyBind
	Name string
}

type KeyBind struct {
	Action   Action
	KeyCombo int32
}

var KEYS = []int32{
	rl.KeySpace,
	rl.KeyEscape,
	rl.KeyEnter,
	rl.KeyTab,
	rl.KeyBackspace,
	rl.KeyInsert,
	rl.KeyDelete,
	rl.KeyRight,
	rl.KeyLeft,
	rl.KeyDown,
	rl.KeyUp,
	rl.KeyPageUp,
	rl.KeyPageDown,
	rl.KeyHome,
	rl.KeyEnd,
	rl.KeyCapsLock,
	rl.KeyScrollLock,
	rl.KeyNumLock,
	rl.KeyPrintScreen,
	rl.KeyPause,
	rl.KeyF1,
	rl.KeyF2,
	rl.KeyF3,
	rl.KeyF4,
	rl.KeyF5,
	rl.KeyF6,
	rl.KeyF7,
	rl.KeyF8,
	rl.KeyF9,
	rl.KeyF10,
	rl.KeyF11,
	rl.KeyF12,
	rl.KeyLeftShift,
	rl.KeyLeftControl,
	rl.KeyLeftAlt,
	rl.KeyLeftSuper,
	rl.KeyRightShift,
	rl.KeyRightControl,
	rl.KeyRightAlt,
	rl.KeyRightSuper,
	rl.KeyKbMenu,
	rl.KeyLeftBracket,
	rl.KeyBackSlash,
	rl.KeyRightBracket,
	rl.KeyGrave,
	rl.KeyKp0,
	rl.KeyKp1,
	rl.KeyKp2,
	rl.KeyKp3,
	rl.KeyKp4,
	rl.KeyKp5,
	rl.KeyKp6,
	rl.KeyKp7,
	rl.KeyKp8,
	rl.KeyKp9,
	rl.KeyKpDecimal,
	rl.KeyKpDivide,
	rl.KeyKpMultiply,
	rl.KeyKpSubtract,
	rl.KeyKpAdd,
	rl.KeyKpEnter,
	rl.KeyKpEqual,
	rl.KeyApostrophe,
	rl.KeyComma,
	rl.KeyMinus,
	rl.KeyPeriod,
	rl.KeySlash,
	rl.KeyZero,
	rl.KeyOne,
	rl.KeyTwo,
	rl.KeyThree,
	rl.KeyFour,
	rl.KeyFive,
	rl.KeySix,
	rl.KeySeven,
	rl.KeyEight,
	rl.KeyNine,
	rl.KeySemicolon,
	rl.KeyEqual,
	rl.KeyA,
	rl.KeyB,
	rl.KeyC,
	rl.KeyD,
	rl.KeyE,
	rl.KeyF,
	rl.KeyG,
	rl.KeyH,
	rl.KeyI,
	rl.KeyJ,
	rl.KeyK,
	rl.KeyL,
	rl.KeyM,
	rl.KeyN,
	rl.KeyO,
	rl.KeyP,
	rl.KeyQ,
	rl.KeyR,
	rl.KeyS,
	rl.KeyT,
	rl.KeyU,
	rl.KeyV,
	rl.KeyW,
	rl.KeyX,
	rl.KeyY,
	rl.KeyZ,
	rl.KeyBack,
	rl.KeyMenu,
	rl.KeyVolumeUp,
	rl.KeyVolumeDown,
}

var KEYS_STR = []string{
	rl.KeySpace:        "Space",
	rl.KeyEscape:       "Escape",
	rl.KeyEnter:        "Enter",
	rl.KeyTab:          "Tab",
	rl.KeyBackspace:    "Backspace",
	rl.KeyInsert:       "Insert",
	rl.KeyDelete:       "Delete",
	rl.KeyRight:        "Right",
	rl.KeyLeft:         "Left",
	rl.KeyDown:         "Down",
	rl.KeyUp:           "Up",
	rl.KeyPageUp:       "PageUp",
	rl.KeyPageDown:     "PageDown",
	rl.KeyHome:         "Home",
	rl.KeyEnd:          "End",
	rl.KeyCapsLock:     "CapsLock",
	rl.KeyScrollLock:   "ScrollLock",
	rl.KeyNumLock:      "NumLock",
	rl.KeyPrintScreen:  "PrintScreen",
	rl.KeyPause:        "Pause",
	rl.KeyF1:           "F1",
	rl.KeyF2:           "F2",
	rl.KeyF3:           "F3",
	rl.KeyF4:           "F4",
	rl.KeyF5:           "F5",
	rl.KeyF6:           "F6",
	rl.KeyF7:           "F7",
	rl.KeyF8:           "F8",
	rl.KeyF9:           "F9",
	rl.KeyF10:          "F10",
	rl.KeyF11:          "F11",
	rl.KeyF12:          "F12",
	rl.KeyLeftShift:    "LeftShift",
	rl.KeyLeftControl:  "LeftControl",
	rl.KeyLeftAlt:      "LeftAlt",
	rl.KeyLeftSuper:    "LeftSuper",
	rl.KeyRightShift:   "RightShift",
	rl.KeyRightControl: "RightControl",
	rl.KeyRightAlt:     "RightAlt",
	rl.KeyRightSuper:   "RightSuper",
	rl.KeyKbMenu:       "KbMenu",
	rl.KeyLeftBracket:  "LeftBracket",
	rl.KeyBackSlash:    "BackSlash",
	rl.KeyRightBracket: "RightBracket",
	rl.KeyGrave:        "Grave",
	rl.KeyKp0:          "Kp0",
	rl.KeyKp1:          "Kp1",
	rl.KeyKp2:          "Kp2",
	rl.KeyKp3:          "Kp3",
	rl.KeyKp4:          "Kp4",
	rl.KeyKp5:          "Kp5",
	rl.KeyKp6:          "Kp6",
	rl.KeyKp7:          "Kp7",
	rl.KeyKp8:          "Kp8",
	rl.KeyKp9:          "Kp9",
	rl.KeyKpDecimal:    "KpDecimal",
	rl.KeyKpDivide:     "KpDivide",
	rl.KeyKpMultiply:   "KpMultiply",
	rl.KeyKpSubtract:   "KpSubtract",
	rl.KeyKpAdd:        "KpAdd",
	rl.KeyKpEnter:      "KpEnter",
	rl.KeyKpEqual:      "KpEqual",
	rl.KeyApostrophe:   "Apostrophe",
	rl.KeyComma:        "Comma",
	rl.KeyMinus:        "Minus",
	rl.KeyPeriod:       "Period",
	rl.KeySlash:        "Slash",
	rl.KeyZero:         "Zero",
	rl.KeyOne:          "One",
	rl.KeyTwo:          "Two",
	rl.KeyThree:        "Three",
	rl.KeyFour:         "Four",
	rl.KeyFive:         "Five",
	rl.KeySix:          "Six",
	rl.KeySeven:        "Seven",
	rl.KeyEight:        "Eight",
	rl.KeyNine:         "Nine",
	rl.KeySemicolon:    "Semicolon",
	rl.KeyEqual:        "Equal",
	rl.KeyA:            "A",
	rl.KeyB:            "B",
	rl.KeyC:            "C",
	rl.KeyD:            "D",
	rl.KeyE:            "E",
	rl.KeyF:            "F",
	rl.KeyG:            "G",
	rl.KeyH:            "H",
	rl.KeyI:            "I",
	rl.KeyJ:            "J",
	rl.KeyK:            "K",
	rl.KeyL:            "L",
	rl.KeyM:            "M",
	rl.KeyN:            "N",
	rl.KeyO:            "O",
	rl.KeyP:            "P",
	rl.KeyQ:            "Q",
	rl.KeyR:            "R",
	rl.KeyS:            "S",
	rl.KeyT:            "T",
	rl.KeyU:            "U",
	rl.KeyV:            "V",
	rl.KeyW:            "W",
	rl.KeyX:            "X",
	rl.KeyY:            "Y",
	rl.KeyZ:            "Z",
	rl.KeyBack:         "Back",
	rl.KeyMenu:         "Menu",
	rl.KeyVolumeUp:     "VolumeUp",
	rl.KeyVolumeDown:   "VolumeDown",
}

type SLEState struct {
	Cursor    int
	Text      []rune
	Selection int
}

type SingleLineEditor struct {
	SLEState
	OnClipboardCopy  func(in string)
	OnClipboardPaste func() string
	WordBreaks       []rune
	EnclosersOpen    []rune
	EnclosersClose   []rune
	BlinkTimer       float32
	ShowCursor       bool

	History[SLEState]
}

type History[T any] struct {
	State []T
	Index int
}

func (s *History[T]) Append(n T) {
	if s.State == nil {
		s.State = make([]T, 0)
	}
	if len(s.State) == 0 || s.Index == len(s.State)-1 {
		s.State = append(s.State, n)
		s.Index += 1
		return
	}
	s.State = append(s.State[:s.Index], n)
	s.Index += 1
}
func (s *History[T]) Redo() bool {
	if s.Index+1 < len(s.State) {
		s.Index += 1
		return true
	}
	return false
}
func (s *History[T]) Undo() bool {
	if s.Index-1 >= 0 {
		s.Index -= 1
		return true
	}
	return false
}
func (s *History[T]) Current() T {
	return s.State[s.Index]
}

func NewSingleLineEditor4(
	text []rune,
	onClipboardCopy func(in string),
	onClipboardPaste func() string,
	wordBreaks []rune,
	enclosersOpen []rune,
	enclosersClose []rune,
) *SingleLineEditor {
	sle := &SingleLineEditor{
		SLEState: SLEState{
			Cursor:    0,
			Text:      make([]rune, len(text)),
			Selection: 0,
		},
		OnClipboardCopy:  onClipboardCopy,
		OnClipboardPaste: onClipboardPaste,
		WordBreaks:       wordBreaks,
		EnclosersOpen:    enclosersOpen,
		EnclosersClose:   enclosersClose,
	}
	sle.Text = text
	sle.Cursor = len(text)
	return sle
}
func NewSingleLineEditor() *SingleLineEditor {
	return NewSingleLineEditor4(
		[]rune{},
		rl.SetClipboardText,
		rl.GetClipboardText,
		WORD_BREAKS,
		ENCLOSERS_OPEN,
		ENCLOSERS_CLOSE,
	)
}

var WORD_BREAKS = []rune(" ~!@#$%^&*()-=+[{]}\\|;:'\",.<>?/`")

var ENCLOSERS_OPEN = []rune("{[\"'`(")
var ENCLOSERS_CLOSE = []rune("}]\"'`)")

func (s *SingleLineEditor) isWordBreak(r rune) bool {
	for _, w := range s.WordBreaks {
		if r == w {
			return true
		}
	}
	return false
}

func (s *SingleLineEditor) isEncloser(r rune) (rune, bool) {
	for i, w := range s.EnclosersOpen {
		if r == w {
			return s.EnclosersClose[i], true
		}
	}
	return ' ', false
}

var DEFAULT_SLE_KEYBINDINGS = []Hotkey{
	{KeyBind{SLE_DELETE_LEFT_ALL, MOD_CTRL | MOD_SHIFT | rl.KeyBackspace}, "Delete all to the left"},
	{KeyBind{SLE_DELETE_WORD_LEFT, MOD_CTRL | rl.KeyBackspace}, "Delete left word"},
	{KeyBind{SLE_DELETE_LEFT, rl.KeyBackspace}, "Delete left"},
	{KeyBind{SLE_DELETE_RIGHT_ALL, MOD_CTRL | MOD_SHIFT | rl.KeyDelete}, "Delete all to the right"},
	{KeyBind{SLE_DELETE_WORD_RIGHT, MOD_CTRL | rl.KeyDelete}, "Delete right word"},
	{KeyBind{SLE_DELETE_RIGHT, rl.KeyDelete}, "Delete right"},
	{KeyBind{SLE_COPY, MOD_CTRL | rl.KeyC}, "Copy"},
	{KeyBind{SLE_CUT, MOD_CTRL | rl.KeyX}, "Cut"},
	{KeyBind{SLE_PASTE, MOD_CTRL | rl.KeyV}, "Paste"},
	{KeyBind{SLE_SELECT_ALL, MOD_CTRL | rl.KeyA}, "Select all"},
	{KeyBind{SLE_SELECT_LEFT_WORD, MOD_CTRL | MOD_SHIFT | rl.KeyLeft}, "Select left by word"},
	{KeyBind{SLE_SELECT_LEFT, MOD_SHIFT | rl.KeyLeft}, "Select left"},
	{KeyBind{SLE_LEFT_WORD, MOD_CTRL | rl.KeyLeft}, "Move by word left"},
	{KeyBind{SLE_LEFT, rl.KeyLeft}, "Move left"},
	{KeyBind{SLE_SELECT_LINE_START, MOD_CTRL | MOD_SHIFT | rl.KeyHome}, "Select to line start"},
	{KeyBind{SLE_SELECT_DOC_START, MOD_SHIFT | rl.KeyHome}, "Select to doc start"},
	{KeyBind{SLE_DOC_START, MOD_CTRL | rl.KeyHome}, "Move to doc start"},
	{KeyBind{SLE_LINE_START, rl.KeyHome}, "Move to line start"},
	{KeyBind{SLE_SELECT_RIGHT_WORD, MOD_CTRL | MOD_SHIFT | rl.KeyRight}, "Select right by word"},
	{KeyBind{SLE_SELECT_RIGHT, MOD_SHIFT | rl.KeyRight}, "Select right"},
	{KeyBind{SLE_RIGHT_WORD, MOD_CTRL | rl.KeyRight}, "Move right by word"},
	{KeyBind{SLE_RIGHT, rl.KeyRight}, "Move right"},
	{KeyBind{SLE_SELECT_LINE_END, MOD_CTRL | MOD_SHIFT | rl.KeyEnd}, "Select to line end"},
	{KeyBind{SLE_SELECT_DOC_END, MOD_SHIFT | rl.KeyEnd}, "Select to doc end"},
	{KeyBind{SLE_DOC_END, MOD_CTRL | rl.KeyEnd}, "Move to doc end"},
	{KeyBind{SLE_LINE_END, rl.KeyEnd}, "Move to line end"},
	{KeyBind{SLE_UNDO, MOD_CTRL | rl.KeyZ}, "Undo"},
	{KeyBind{SLE_REDO, MOD_CTRL | rl.KeyY}, "Redo"},
	{KeyBind{SLE_QUIT, rl.KeyEscape}, "Quit/Cancel"},
	{KeyBind{SLE_ACCEPT_FILTER, rl.KeyEnter}, "Accept filter"},
	{KeyBind{SLE_AUTOCOMPLETE, rl.KeyTab}, "Autocomplete"},
}

func GetTextInput() []rune {
	textInput := make([]rune, 0)
	key := rl.GetCharPressed()
	for key > 0 {
		if key >= 32 && key <= 125 {
			textInput = append(textInput, rune(key))
		}
		key = rl.GetCharPressed()
	}
	return textInput
}

type SLEResult int

const (
	SLE_R_NO_INPUT SLEResult = iota
	SLE_R_HAD_INPUT
	SLE_R_HAD_CHAR_INPUT
	SLE_R_AUTOCOMPLETE
	SLE_R_ACCEPT
	SLE_R_QUIT
)

func (s *SingleLineEditor) Update(action Action, textInput []rune) SLEResult {
	if len(textInput) > 0 {
		twin, ok := s.isEncloser(textInput[0])
		if s.Selection != 0 && len(textInput) == 1 && ok {
			if s.Selection < 0 {
				temp := slices.Clone(s.Text[s.Cursor : s.Cursor-s.Selection])
				temp = slices.Insert(temp, 0, textInput...)
				temp = append(temp, []rune{twin}...)
				s.Text = slices.Delete(s.Text, s.Cursor, s.Cursor-s.Selection)
				s.Text = slices.Insert(s.Text, s.Cursor, temp...)
				s.Selection = len(temp) - 2
				s.Cursor += len(temp) - 1
				return SLE_R_HAD_CHAR_INPUT
			} else if s.Selection > 0 {
				temp := slices.Clone(s.Text[s.Cursor-s.Selection : s.Cursor])
				temp = slices.Insert(temp, 0, textInput...)
				temp = append(temp, []rune{twin}...)
				s.Text = slices.Delete(s.Text, s.Cursor-s.Selection, s.Cursor)
				s.Cursor = s.Cursor - s.Selection
				s.Text = slices.Insert(s.Text, s.Cursor, temp...)
				s.Selection = len(temp) - 2
				s.Cursor += len(temp) - 1
				return SLE_R_HAD_CHAR_INPUT
			}
		} else {
			if s.Selection < 0 {
				s.Text = slices.Delete(s.Text, s.Cursor, s.Cursor-s.Selection)
				s.Selection = 0
			} else if s.Selection > 0 {
				s.Text = slices.Delete(s.Text, s.Cursor-s.Selection, s.Cursor)
				s.Cursor = s.Cursor - s.Selection
				s.Selection = 0
			}
		}
		s.Text = slices.Insert(s.Text, s.Cursor, textInput...)
		//todo:check here if any word breaks were added, if yes, append to history
		s.Cursor += len(textInput)
		s.History.Append(s.SLEState)
		return SLE_R_HAD_CHAR_INPUT
	}
	hadInput := false
	if action != NONE {
		hadInput = true
	}
	switch action {
	case SLE_LEFT:
		if s.Cursor > 0 {
			if s.Selection > 0 {
				s.Cursor -= s.Selection
			} else if s.Selection < 0 {
				//nothing
			} else {
				s.Cursor--
			}
		}
		s.Selection = 0
	case SLE_RIGHT:
		if s.Cursor < len(s.Text) {
			if s.Selection < 0 {
				s.Cursor += -s.Selection
			} else if s.Selection > 0 {
				//nothing
			} else {
				s.Cursor++
			}
		}
		s.Selection = 0
	case SLE_LEFT_WORD:
		if s.Cursor > 0 {
			for s.Cursor > 0 && s.isWordBreak((s.Text)[s.Cursor-1]) {
				s.Cursor--
			}
			for s.Cursor > 0 && !s.isWordBreak((s.Text)[s.Cursor-1]) {
				s.Cursor--
			}
		}
		s.Selection = 0
	case SLE_RIGHT_WORD:
		if s.Cursor < len(s.Text) {
			for s.Cursor < len(s.Text) && s.isWordBreak((s.Text)[s.Cursor]) {
				s.Cursor++
			}
			for s.Cursor < len(s.Text) && !s.isWordBreak((s.Text)[s.Cursor]) {
				s.Cursor++
			}
		}
		s.Selection = 0
	case SLE_LINE_START:
		s.Cursor = 0
		s.Selection = 0
	case SLE_LINE_END:
		s.Cursor = len(s.Text)
		s.Selection = 0
	case SLE_DOC_START:
		s.Cursor = 0
		s.Selection = 0
	case SLE_DOC_END:
		s.Cursor = len(s.Text)
		s.Selection = 0
	case SLE_SELECT_LEFT:
		prevPos := s.Cursor
		if s.Cursor > 0 {
			if s.Selection > 0 {
				s.Cursor -= s.Selection
			} else {
				s.Cursor--
			}
		}
		if s.Selection == 0 {
			s.Selection = s.Cursor - prevPos
		} else {
			s.Selection -= prevPos - s.Cursor
		}
	case SLE_SELECT_RIGHT:
		prevPos := s.Cursor
		if s.Cursor < len(s.Text) {
			if s.Selection < 0 {
				s.Cursor += -s.Selection
			} else {
				s.Cursor++
			}
		}
		if s.Selection == 0 {
			s.Selection = s.Cursor - prevPos
		} else {
			s.Selection += s.Cursor - prevPos
		}
	case SLE_SELECT_LEFT_WORD:
		prevPos := s.Cursor
		if s.Cursor > 0 {
			for s.Cursor > 0 && s.isWordBreak((s.Text)[s.Cursor-1]) {
				s.Cursor--
			}
			for s.Cursor > 0 && !s.isWordBreak((s.Text)[s.Cursor-1]) {
				s.Cursor--
			}
		}
		if s.Selection == 0 {
			s.Selection = s.Cursor - prevPos
		} else {
			s.Selection -= prevPos - s.Cursor
		}
	case SLE_SELECT_RIGHT_WORD:
		prevPos := s.Cursor
		if s.Cursor < len(s.Text) {
			for s.Cursor < len(s.Text) && s.isWordBreak((s.Text)[s.Cursor]) {
				s.Cursor++
			}
			for s.Cursor < len(s.Text) && !s.isWordBreak((s.Text)[s.Cursor]) {
				s.Cursor++
			}
		}
		if s.Selection == 0 {
			s.Selection = s.Cursor - prevPos
		} else {
			s.Selection += s.Cursor - prevPos
		}
	case SLE_SELECT_LINE_START, SLE_SELECT_DOC_START:
		prevPos := s.Cursor
		s.Cursor = 0
		if s.Selection == 0 {
			s.Selection = s.Cursor - prevPos
		} else {
			s.Selection -= prevPos - s.Cursor
		}

	case SLE_SELECT_LINE_END, SLE_SELECT_DOC_END:
		prevPos := s.Cursor
		s.Cursor = len(s.Text)
		if s.Selection == 0 {
			s.Selection = s.Cursor - prevPos
		} else {
			s.Selection += s.Cursor - prevPos
		}
	case SLE_SELECT_ALL:
		s.Selection = len(s.Text)
		s.Cursor = len(s.Text)
	case SLE_DELETE_RIGHT:
		if s.Selection == 0 {
			if s.Cursor < len(s.Text) {
				s.Text = slices.Delete(s.Text, s.Cursor, s.Cursor+1)
			}
		} else {
			s.resetSelection()
		}
		s.History.Append(s.SLEState)
		return SLE_R_HAD_CHAR_INPUT
	case SLE_DELETE_WORD_RIGHT:
		if s.Selection == 0 {
			prevPos := s.Cursor
			if s.Cursor < len(s.Text) {
				for s.Cursor < len(s.Text) && s.isWordBreak(s.Text[s.Cursor]) {
					s.Cursor++
				}
				for s.Cursor < len(s.Text) && !s.isWordBreak(s.Text[s.Cursor]) {
					s.Cursor++
				}
			}
			s.Text = slices.Delete(s.Text, prevPos, s.Cursor)
			s.Cursor = prevPos
		} else {
			s.resetSelection()
		}
		s.History.Append(s.SLEState)
		return SLE_R_HAD_CHAR_INPUT
	case SLE_DELETE_RIGHT_ALL:
		if s.Selection == 0 {
			if s.Cursor < len(s.Text) {
				s.Text = slices.Delete(s.Text, s.Cursor, len(s.Text))
				s.Cursor = len(s.Text)
			}
		} else {
			s.resetSelection()
		}
		s.History.Append(s.SLEState)
		return SLE_R_HAD_CHAR_INPUT
	case SLE_DELETE_LEFT:
		if s.Selection == 0 {
			if s.Cursor > 0 {
				s.Text = slices.Delete(s.Text, s.Cursor-1, s.Cursor)
				s.Cursor--
			}
		} else {
			s.resetSelection()
		}
		s.History.Append(s.SLEState)
		return SLE_R_HAD_CHAR_INPUT
	case SLE_DELETE_WORD_LEFT:
		if s.Selection == 0 {
			prevPos := s.Cursor
			if s.Cursor > 0 {
				for s.Cursor > 0 && s.isWordBreak((s.Text)[s.Cursor-1]) {
					s.Cursor--
				}
				for s.Cursor > 0 && !s.isWordBreak((s.Text)[s.Cursor-1]) {
					s.Cursor--
				}
			}
			s.Text = slices.Delete(s.Text, s.Cursor, prevPos)
		} else {
			s.resetSelection()
		}
		s.History.Append(s.SLEState)
		return SLE_R_HAD_CHAR_INPUT
	case SLE_DELETE_LEFT_ALL:
		if s.Selection == 0 {
			if s.Cursor > 0 {
				s.Text = slices.Delete(s.Text, 0, s.Cursor)
				s.Cursor = 0
			}
		} else {
			s.resetSelection()
		}
		s.History.Append(s.SLEState)
		return SLE_R_HAD_CHAR_INPUT
	case SLE_CUT:
		if s.Selection == 0 {
			s.OnClipboardCopy(string(s.Text))
			s.Text = make([]rune, 0)
			s.Selection = 0
			s.Cursor = 0
		} else {
			if s.Selection < 0 {
				s.OnClipboardCopy(string((s.Text)[s.Cursor : s.Cursor-s.Selection]))
			} else if s.Selection > 0 {
				s.OnClipboardCopy(string((s.Text)[s.Cursor-s.Selection : s.Cursor]))
			}
			s.resetSelection()
		}
		s.History.Append(s.SLEState)
		return SLE_R_HAD_CHAR_INPUT
	case SLE_COPY:
		if s.Selection == 0 {
			s.OnClipboardCopy(string(s.Text))
		} else if s.Selection < 0 {
			s.OnClipboardCopy(string((s.Text)[s.Cursor : s.Cursor-s.Selection]))
		} else if s.Selection > 0 {
			s.OnClipboardCopy(string((s.Text)[s.Cursor-s.Selection : s.Cursor]))
		}
	case SLE_PASTE:
		s.resetSelection()
		text := []rune(strings.ReplaceAll(s.OnClipboardPaste(), "\n", " "))
		s.Text = slices.Insert(s.Text, s.Cursor, text...)
		s.Cursor += len(text)
		s.History.Append(s.SLEState)
	case SLE_CYCLE_CASES:
		fmt.Printf("Unimplemented: cycling through uppercase/lowercase/snake case/etc\n")
	case SLE_UNDO:
		if s.History.Undo() {
			s.SLEState = s.History.Current()
		}
	case SLE_REDO:
		if s.History.Redo() {
			s.SLEState = s.History.Current()
		}
	case SLE_ACCEPT_FILTER:
		return SLE_R_ACCEPT
	case SLE_QUIT:
		return SLE_R_QUIT
	case SLE_AUTOCOMPLETE:
		return SLE_R_AUTOCOMPLETE

	case NONE:
		return SLE_R_NO_INPUT
	default:
		println("SLE: action without implementation: %d", action)
	}
	if hadInput {
		return SLE_R_HAD_INPUT
	}
	return SLE_R_NO_INPUT
}

func (s *SingleLineEditor) resetSelection() {
	if s.Selection < 0 {
		s.Text = slices.Delete(s.Text, s.Cursor, s.Cursor-s.Selection)
	} else {
		s.Text = slices.Delete(s.Text, s.Cursor-s.Selection, s.Cursor)
		s.Cursor = s.Cursor - s.Selection
	}
	s.Selection = 0
}

func (s *SingleLineEditor) Input(input *Input, hotkeys []Hotkey) SLEResult {
	textInput := GetTextInput()
	action := input.CheckActionEx(hotkeys, true)
	result := s.Update(action, textInput)
	if action != NONE {
		s.BlinkTimer = 1
	}
	return result
}

type SingleLineEditorTheme struct {
	Text      rl.Color
	Cursor    rl.Color
	Selection rl.Color
}

func NewDefaultSingleLineEditorTheme() SingleLineEditorTheme {
	return SingleLineEditorTheme{rl.White, rl.White, rl.Blue}
}

func DrawSLE(
	font Font,
	s *SingleLineEditor,
	pos rl.Vector2,
	showCursor bool,
	dt float32,
) {
	theme := NewDefaultSingleLineEditorTheme()
	DrawSLEEx(font, s, pos, theme, showCursor, dt)
}

func DrawSLEEx(
	font Font,
	s *SingleLineEditor,
	pos rl.Vector2,
	theme SingleLineEditorTheme,
	showCursor bool,
	dt float32,
) {
	if s == nil {
		return
	}
	if s.Selection != 0 {
		ini := s.Cursor
		end := s.Cursor - s.Selection
		if s.Selection > 0 {
			ini = s.Cursor - s.Selection
			end = s.Cursor
		}
		selectionOffset := MeasureText(font, string(s.Text[:ini])).X
		selectionWidth := MeasureText(font, string(s.Text[ini:end])).X
		selectionRec := rl.Rectangle{
			pos.X + selectionOffset, pos.Y,
			selectionWidth, font.Size,
		}
		rl.DrawRectangleRec(selectionRec, theme.Selection)
	}
	DrawText(font, pos, string(s.Text), theme.Text)
	cursorPosX := MeasureText(font, string(s.Text[:s.Cursor])).X
	rec := rl.Rectangle{pos.X + cursorPosX, pos.Y, 2, font.Size}
	s.BlinkTimer -= dt
	if s.BlinkTimer > 0.5 && showCursor {
		rl.DrawRectangleRec(rec, theme.Cursor)
	}
	if s.BlinkTimer < 0 {
		s.BlinkTimer = 1
	}
}

func (s *SingleLineEditor) Reset() {
	s.Cursor = 0
	s.Selection = 0
	s.Text = make([]rune, 0)
}

func NotShitMod[T ~int](a, b T) T {
	if b == 0 {
		return 0
	}
	return (a%b + b) % b
}
func Clamp[T int | uint | uint32 | uint64 | int32 | int64 | float32 | float64](val, min, max T) T {
	if val < min {
		return min
	}
	if val > max {
		return max
	}
	return val
}
func Min[T int | uint | uint32 | uint64 | int32 | int64 | float32 | float64](a, b T) T {
	if a < b {
		return a
	}
	return b
}
func Max[T int | uint | uint32 | uint64 | int32 | int64 | float32 | float64](a, b T) T {
	if a > b {
		return a
	}
	return b
}
func Ceil[T int | uint | uint32 | uint64 | int32 | int64 | float32 | float64](x T) T {
	return T(math.Ceil(float64(x)))
}
func Floor[T int | uint | uint32 | uint64 | int32 | int64 | float32 | float64](x T) T {
	return T(math.Floor(float64(x)))
}

func RectangleEquals(a, b rl.Rectangle) bool {
	return a.X == b.X && a.Y == b.Y && a.Width == b.Width && a.Height == b.Height
}

func ExpandHome(path string) (string, error) {
	if path == "~" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		return home, nil
	}

	if strings.HasPrefix(path, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		return filepath.Join(home, path[2:]), nil
	}

	return path, nil
}

////////////////////////////////////////////////////////////////////////////////////////////////////
//test suite
////////////////////////////////////////////////////////////////////////////////////////////////////
