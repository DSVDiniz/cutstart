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
	"bufio"
	"bytes"
	_ "embed"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"

	flock "github.com/gofrs/flock"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type ProgramTheme struct {
	Version          int // increase version number to fuck everything up for the user
	Default          BoxTextTheme
	DefaultFileColor FileTypeColor
	FileTypeColors   map[string]FileTypeColor

	ScrollTheme         ScrollTheme
	ScrollChar          BoxTextTheme
	ScrollCharHighlight BoxTextTheme

	HelpScrollTheme   ScrollTheme
	HelpItem          BoxTextTheme
	HelpItemHighlight BoxTextTheme
	HelpHintText      rl.Color
	HelpHintBg        rl.Color

	HelpTitleTheme TitleTheme
}

var THEME = ProgramTheme{
	Version: 1,
	Default: BoxTextTheme{
		Thickness: 1,
		Text:      rl.White,
		Border:    rl.White,
		Bg:        rl.Black,
	},
	DefaultFileColor: FileTypeColor{rl.White, rl.Black, rl.Black, rl.White},
	FileTypeColors: map[string]FileTypeColor{
		ProgramTypeStr(LINUX_EXECUTABLE):         {rl.White, rl.Black, rl.White, rl.DarkGray},
		ProgramTypeStr(LINUX_FLATPAK_PROGRAM):    {rl.Orange, rl.Black, rl.White, DarkOrange},
		ProgramTypeStr(LINUX_SNAP_PROGRAM):       {rl.Red, rl.Black, rl.White, DarkRed},
		ProgramTypeStr(LINUX_DESKTOP_EXECUTABLE): {rl.Purple, rl.Black, rl.White, rl.DarkPurple},

		ProgramTypeStr(WINDOWS_EXECUTABLE):    {rl.White, rl.Black, rl.White, rl.DarkGray},
		ProgramTypeStr(WINDOWS_SHORTCUT):      {rl.Orange, rl.Black, rl.White, DarkOrange},
		ProgramTypeStr(WINDOWS_UWP):           {rl.Red, rl.Black, rl.White, DarkRed},
		ProgramTypeStr(WINDOWS_UWP_WITH_PATH): {rl.Purple, rl.Black, rl.White, rl.DarkPurple},
	},

	ScrollTheme:         NewDefaultScrollTheme(),
	ScrollChar:          BoxTextTheme{1, rl.Blue, rl.Blank, rl.Blank},
	ScrollCharHighlight: BoxTextTheme{1, rl.Red, rl.Blank, rl.Blank},

	HelpScrollTheme:   NewDefaultScrollTheme(),
	HelpItem:          BoxTextTheme{1, rl.White, rl.Blank, rl.Blank},
	HelpItemHighlight: BoxTextTheme{1, rl.Black, rl.Blank, rl.Gray},
	HelpHintText:      rl.DarkGray,
	HelpHintBg:        rl.Blank,

	HelpTitleTheme: TitleTheme{1, rl.White, rl.Red, rl.Red, rl.Black},
}

type FileTypeColor struct {
	Text            rl.Color
	Bg              rl.Color
	HighlightedText rl.Color
	HighlightedBg   rl.Color
}

type ProgramType int

const (
	//don't change this to iota, values are being written into cache file
	//linux
	LINUX_EXECUTABLE         ProgramType = 0
	LINUX_FLATPAK_PROGRAM    ProgramType = 1
	LINUX_SNAP_PROGRAM       ProgramType = 2
	LINUX_DESKTOP_EXECUTABLE ProgramType = 3

	//windows
	WINDOWS_EXECUTABLE    ProgramType = 4
	WINDOWS_SHORTCUT      ProgramType = 5
	WINDOWS_UWP           ProgramType = 6
	WINDOWS_UWP_WITH_PATH ProgramType = 7
	_PROGRAMTYPE_LAST     ProgramType = iota //except this case
)

func ProgramTypeStr(itemType ProgramType) string {
	strings := map[ProgramType]string{
		LINUX_EXECUTABLE:         "LINUX_EXECUTABLE",
		LINUX_FLATPAK_PROGRAM:    "LINUX_FLATPAK_PROGRAM",
		LINUX_SNAP_PROGRAM:       "LINUX_SNAP_PROGRAM",
		LINUX_DESKTOP_EXECUTABLE: "LINUX_DESKTOP_EXECUTABLE",
		WINDOWS_EXECUTABLE:       "WINDOWS_EXECUTABLE",
		WINDOWS_SHORTCUT:         "WINDOWS_SHORTCUT",
		WINDOWS_UWP:              "WINDOWS_UWP",
		WINDOWS_UWP_WITH_PATH:    "WINDOWS_UWP_WITH_PATH",
	}
	if len(strings) != int(_PROGRAMTYPE_LAST) {
		panic("ProgramTypeStr needs to be updated")
	}
	return strings[itemType]
}

var execErr *exec.Error
var pathErr *os.PathError

type Program struct {
	Name string
	Path string
	Type ProgramType
}

func NewProgram(name, path string, _type ProgramType) Program {
	p := Program{
		Name: name,
		Path: path,
		Type: _type,
	}
	return p
}

var LOG *Logger

func main() {
	lockPath, err := GetLockFilePath()
	if err != nil {
		panic(err)
	}
	lock := flock.New(lockPath)

	locked, err := lock.TryLock()
	if err != nil {
		panic(err)
	}
	if !locked {
		fmt.Println("Another instance is already running.")
		os.Exit(1)
	}
	defer lock.Unlock()

	config_path, err = GetProgramConfigFolder()
	if err != nil {
		panic(err)
	}
	cache_file_path = filepath.Join(config_path, "cache.dat")
	_, err = os.Lstat(cache_file_path)
	if err != nil {
		f, err := os.Create(cache_file_path)
		if err != nil {
			panic(err)
		}
		f.Close()
	}
	logPath := filepath.Join(config_path, "log.log")
	LOG, err = NewLogger(logPath, INFO, true)
	if err != nil {
		LOG.Panic("%v", err)
	}
	if err := InitTheme(config_path, &THEME); err != nil {
		LOG.Warn("Failed to init theme: %v", err)
	}
	hasCache, cachedPrograms, err := LoadCachedPrograms()
	if err != nil {
		LOG.Panic("%v", err)
	}

	var mutexPrograms sync.Mutex
	programs := make([]Program, 0)
	if len(cachedPrograms) > 0 {
		programs = cachedPrograms
	}
	go func() {
		writeCache := false
		currentPrograms, err := GetPrograms()
		if err != nil {
			LOG.Panic("%v", err)
		}
		if hasCache {
			writeCache = !slices.Equal(cachedPrograms, currentPrograms)
		} else {
			writeCache = true
		}
		if writeCache {
			mutexPrograms.Lock()
			programs = currentPrograms
			mutexPrograms.Unlock()
			if err := writeProgramsCache(cache_file_path, currentPrograms); err != nil {
				LOG.Panic("%v", err)
			}
		}
		currentPrograms = nil
		runtime.GC()
		debug.FreeOSMemory()
	}()

	const font_size = 18
	const line_spacing = 2
	const codepointSize = 224

	const max_chars = 50
	const width = font_size * max_chars
	const max_displayed_items = 20

	go MonitorMemory()
	rl.SetTraceLogLevel(rl.LogNone)
	configFlags := rl.FlagWindowTopmost
	configFlags |= rl.FlagWindowUndecorated
	configFlags |= rl.FlagWindowTopmost
	rl.SetConfigFlags(uint32(configFlags))
	rl.InitWindow(width, int32(font_size+line_spacing), "cutstart")
	rl.SetTargetFPS(60)
	defer rl.CloseWindow()

	SHADER = rl.LoadShaderFromMemory(shaderVs, shaderFs)
	RESOLUTIONLOC = rl.GetShaderLocation(SHADER, "resolution")
	TIMELOC = rl.GetShaderLocation(SHADER, "time")
	COLORLOC = rl.GetShaderLocation(SHADER, "uColor")

	LockKeyboard()
	defer UnlockKeyboard()
	rl.SetWindowFocused()

	//font := NewFontInMemory(embeddedFont, font_size, codepointSize)
	//TASK(20261201-131503): GetSystemFont has no windows support
	sysFont, err := GetSystemFont()
	if err != nil {
		LOG.Panic("%v", err)
	}
	font := NewFont(sysFont, font_size, codepointSize)
	font.IsMonospace = true
	defer rl.UnloadFont(font.Font)

	height := int(font.LineSize())
	maxHeight := ((font.LineSize()) * float32(max_displayed_items)) + font.Em(1)
	{
		monitor := rl.GetCurrentMonitor()
		monitorHeight := float32(rl.GetMonitorHeight(monitor))
		monitorWidth := float32(rl.GetMonitorWidth(monitor))
		monitorPos := rl.GetMonitorPosition(monitor)
		monitorPos.X += (monitorWidth - width) / 2
		monitorPos.Y += (monitorHeight - maxHeight) / 2
		rl.SetWindowPosition(int(monitorPos.X), int(monitorPos.Y))
		rl.SetWindowSize(width, height)
	}

	textInput := NewSingleLineEditor()
	input := NewInput()

	filtered := make([]Program, 0, len(programs))
	scroll := NewScroll[Program](font.Size + font.LineSpacing)
	scroll.PaddingX = font.WhiteSpaceWidth

	helpScroll := NewScroll[Hotkey](font.Size + font.LineSpacing)
	helpScroll.PaddingX = font.WhiteSpaceWidth

	screenData := &ScreenData{}
	exit := rl.WindowShouldClose()
	showFps := false
	showHelp := false
	screen := rl.Rectangle{}
	prevAmountPrograms := -1
	numPrograms := ""
	helpHintText := fmt.Sprintf("%v for help", KeyComboToStr(HELP_HOTKEY.KeyCombo))
	for !exit {
		dt := rl.GetFrameTime()
		exit = rl.WindowShouldClose()
		screen.Width = float32(rl.GetScreenWidth())
		screen.Height = float32(rl.GetScreenHeight())
		UpdateScreenResize(screenData, screen.Width, screen.Height)

		UpdateInput(input)

		rl.BeginDrawing()
		rl.ClearBackground(rl.Black)

		remainder := screen

		//TASK(20261127-212741): even when we actually try to show FPS, window size cuts it off
		if showFps {
			DrawDebugInfo(font, &remainder)
		}

		inputBounds := CutTop(&remainder, font.LineSize())

		DrawBoxEx2(inputBounds, THEME.Default)
		textInputPost := rl.Vector2{
			inputBounds.X + font.WhiteSpaceWidth,
			inputBounds.Y + (inputBounds.Height-font.Size)/2,
		}
		DrawSLE(font, textInput, textInputPost, true, dt)
		mutexPrograms.Lock()
		currentPrograms := programs
		mutexPrograms.Unlock()
		amountPrograms := len(currentPrograms)
		if len(textInput.Text) > 0 {
			amountPrograms = len(filtered)
		}
		if amountPrograms != prevAmountPrograms {
			prevAmountPrograms = amountPrograms
			numPrograms = strconv.Itoa(amountPrograms)
		}
		numWidth := MeasureText(font, numPrograms).X + font.WhiteSpaceWidth
		numBounds := CutRight(&inputBounds, numWidth)
		DrawBoundedText(font, numPrograms, numBounds, TEXT_RIGHT, THEME.Default.Text, rl.Blank)
		DrawBoundedText(font, helpHintText, inputBounds, TEXT_RIGHT, THEME.HelpHintText, THEME.HelpHintBg)
		DrawBoxEx2(remainder, THEME.Default)
		if showHelp {
			helpTitleBounds := CutTop(&remainder, font.LineSize())
			DrawTitle(font, "Help", helpTitleBounds, THEME.HelpTitleTheme, dt)
			DrawScrollEx(font, remainder, &helpScroll, ALL_HOTKEYS, nil, THEME.HelpScrollTheme, dt,
				func(itemBounds rl.Rectangle, index int, item Hotkey, selected bool, highlighted bool) {
					t := THEME.HelpItem
					if highlighted {
						t = THEME.HelpItemHighlight
					}
					rl.DrawRectangleRec(itemBounds, t.Bg)
					width := MeasureText(font, item.Name).X + font.Em(1)
					nameBounds := CutLeft(&itemBounds, width)
					DrawBoundedText(font, item.Name, nameBounds, TEXT_LEFT, t.Text, t.Bg)
					combo := KeyComboToStr(item.KeyCombo)
					width = MeasureText(font, combo).X + font.Em(1)
					commandBounds := CutRight(&itemBounds, width)
					DrawBoundedText(font, combo, commandBounds, TEXT_RIGHT, t.Text, t.Bg)
				},
			)
		} else if len(filtered) > 0 {
			DrawScrollEx(font, remainder, &scroll, filtered, nil, THEME.HelpScrollTheme, dt,
				func(itemBounds rl.Rectangle, index int, item Program, selected bool, highlighted bool) {

					t := getItemTheme(item.Type, highlighted)
					rl.DrawRectangleRec(itemBounds, t.Bg)
					nameWidth := MeasureText(font, item.Name).X + font.Em(1)
					nameBounds := CutLeft(&itemBounds, nameWidth)

					styles := make([]TextColorStyle, 0, len(textInput.Text))
					k := 0
					for _, r := range textInput.Text {
						for k < len(item.Name) {
							r2 := rune(item.Name[k])
							if r == r2 {
								s := TextColorStyle{THEME.ScrollChar.Text, THEME.ScrollChar.Bg, k, 1}
								if highlighted {
									s = TextColorStyle{THEME.ScrollCharHighlight.Text, THEME.ScrollCharHighlight.Bg, k, 1}
								}
								styles = append(styles, s)
								k++
								break
							}
							k++
						}
					}
					defaultStyle := TextColorStyle{t.Text, t.Bg, 0, 0}
					DrawMultiColoredBoundedText2(font, item.Name, nameBounds, TEXT_LEFT, defaultStyle, styles)

					pathWidth := MeasureText(font, item.Path).X + font.Em(1)
					textColor := t.Text
					if !highlighted {
						textColor = DimRGB(t.Text, 0.75)
					}
					if pathWidth > itemBounds.Width {
						DrawMiddleTruncateText(font, itemBounds, item.Path, textColor)
					} else {
						DrawBoundedText(font, item.Path, itemBounds, TEXT_RIGHT, textColor, rl.Blank)
					}
				},
			)
		}
		rl.DrawRectangleLinesEx(remainder, THEME.Default.Thickness, THEME.Default.Border)

		rl.EndDrawing()

		result := textInput.Input(input, DEFAULT_SLE_KEYBINDINGS)
		switch result {
		case SLE_R_ACCEPT:
			if len(filtered) > 0 {
				//TASK(20261127-212803): flatpak programs still have trouble opening this way, user needs to run them with a terminal
				program := GetHighlightedScrollItem(scroll, filtered)
				err := RunProgram(program, false)
				if err != nil {
					LOG.Panic("%v", err)
				}
				exit = true
			}
		case SLE_R_HAD_CHAR_INPUT:
			in := string(textInput.Text)
			if len(in) == 0 {
				filtered = make([]Program, 0, len(currentPrograms))
			} else {
				filtered, _ = Fuzzy_filter_func(in, currentPrograms)
			}
			if !showHelp {
				resizeWindow(font, width, max_displayed_items, len(filtered))
			}
			scroll.Dirty = true
			scroll.Cursor = 0
			scroll.OffsetY = 0
		case SLE_R_QUIT:
			if showHelp {
				showHelp = false
				resizeWindow(font, width, max_displayed_items, len(filtered))
				scroll.Dirty = true
			} else {
				exit = true
			}
		}
		if showHelp {
			ScrollInput(input, remainder, &helpScroll, ALL_HOTKEYS, nil, nil)
		} else {
			ScrollInput(input, remainder, &scroll, filtered, nil, nil)
		}
		action := input.CheckActionEx(PROGRAM_KEYBINDINGS, true)
		switch action {
		case OPEN_WITH_TERMINAL:
			if !showHelp && len(filtered) > 0 {
				program := GetHighlightedScrollItem(scroll, filtered)
				err := RunProgram(program, true)
				if err != nil {
					LOG.Panic("%v", err)
				}
				exit = true
			}
		case TOGGLE_HELP:
			showHelp = !showHelp
			if showHelp {
				rl.SetWindowSize(width, int(maxHeight))
				helpScroll.Dirty = true
			} else {
				resizeWindow(font, width, max_displayed_items, len(filtered))
				scroll.Dirty = true
			}
		}
	}
}

var HELP_HOTKEY = Hotkey{KeyBind{TOGGLE_HELP, rl.KeyF5}, "Toggle Help"}
var PROGRAM_KEYBINDINGS = []Hotkey{
	HELP_HOTKEY,
	{KeyBind{OPEN_WITH_TERMINAL, MOD_CTRL | rl.KeyEnter}, "Open With Terminal"},
}

var ALL_HOTKEYS = GetProgramHotkeys()

func GetProgramHotkeys() []Hotkey {
	hotkeys := make([]Hotkey, 0, len(DEFAULT_SLE_KEYBINDINGS)+len(PROGRAM_KEYBINDINGS))
	hotkeys = append(hotkeys, PROGRAM_KEYBINDINGS...)
	hotkeys = append(hotkeys, DEFAULT_SLE_KEYBINDINGS...)
	return hotkeys
}

var cache_file_path string
var config_path string

func LoadCachedPrograms() (_hasCache bool, _cachedPrograms []Program, err error) {
	cachedPrograms := make([]Program, 0)

	cache_file_path = filepath.Join(config_path, "cache.dat")
	f, err := os.Open(cache_file_path)
	if err != nil {
		return false, cachedPrograms, nil
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil || info.Size() == 0 {
		return false, cachedPrograms, nil
	}

	scanner := bufio.NewScanner(f)
	i := 0
	for scanner.Scan() {
		line := scanner.Text()
		i++
		if len(line) == 0 {
			continue
		}
		name, rest, ok1 := strings.Cut(line, "\t")
		path, typeStr, ok2 := strings.Cut(rest, "\t")
		if !ok1 || !ok2 || strings.ContainsRune(typeStr, '\t') {
			return false, nil, fmt.Errorf("malformed cache file! line:%d \n%v", i-1, line)
		}
		num, err := strconv.Atoi(typeStr)
		if err != nil {
			break
		}
		cachedPrograms = append(cachedPrograms, Program{
			Name: name,
			Path: path,
			Type: ProgramType(num),
		})
	}
	if err := scanner.Err(); err != nil {
		return false, nil, err
	}
	return true, cachedPrograms, nil
}

func writeProgramsCache(cachePath string, programs []Program) error {
	var sb strings.Builder
	for _, p := range programs {
		line := fmt.Sprintf("%s\t%s\t%d\n", p.Name, p.Path, p.Type)
		sb.WriteString(line)
	}
	data := []byte(sb.String())

	tmpPath := filepath.Join(os.TempDir(), "cache_cutstart.tmp")
	if err := os.WriteFile(tmpPath, data, 0644); err != nil {
		return err
	}

	if err := os.Rename(tmpPath, cachePath); err != nil {
		stagePath := cachePath + ".tmp"
		if err := os.WriteFile(stagePath, data, 0644); err != nil {
			_ = os.Remove(tmpPath)
			return err
		}
		if err := os.Rename(stagePath, cachePath); err != nil {
			_ = os.Remove(stagePath)
			_ = os.Remove(tmpPath)
			return err
		}
		_ = os.Remove(tmpPath)
	}
	return nil
}

func DrawMiddleTruncateText(font Font, bounds rl.Rectangle, text string, textColor rl.Color) {
	threeDotsWidth := 5 * (font.CharacterWidth + font.Spacing) //this is a hack
	maxChars := int(Ceil((bounds.Width - threeDotsWidth) / (font.CharacterWidth + font.Spacing)))
	if maxChars < len(text) {
		top := Min(int(Ceil(maxChars/2)), len(text)-1)
		bottom := Min(int(Floor(maxChars/2)), len(text)-1)
		textStart := text[:bottom]
		textEnd := text[len(text)-1-top:]
		middleTruncation := fmt.Sprintf("%s...%s", textStart, textEnd)
		pos := rl.Vector2{bounds.X, bounds.Y}
		DrawText(font, pos, middleTruncation, textColor)
	}
}

var Fuzzy_filter_func = func(query string, items []Program) ([]Program, []int) {
	if len(query) == 0 {
		return items, nil
	}

	prep := PrepareQuery(query)
	if len(prep.Normalized) == 0 {
		return items, nil
	}

	type matchItem struct {
		item  Program
		index int
		score int
	}

	matches := make([]matchItem, 0, len(items))
	for i, it := range items {
		label := it.Name
		res := ScoreItemFuzzy(label, it.Name, prep, true)
		if res.Score > 0 {
			matches = append(matches, matchItem{
				item:  it,
				index: i,
				score: res.Score,
			})
		}
	}

	slices.SortStableFunc(matches, func(a, b matchItem) int {
		if a.score != b.score {
			return b.score - a.score
		}
		return a.index - b.index
	})

	filtered := make([]Program, len(matches))
	indexes := make([]int, len(matches))
	for i, m := range matches {
		filtered[i] = m.item
		indexes[i] = m.index
	}
	return filtered, indexes
}

func getItemTheme(itemType ProgramType, highlighted bool) BoxTextTheme {
	t := THEME.DefaultFileColor
	key := ProgramTypeStr(itemType)
	typecolor, ok := THEME.FileTypeColors[key]
	if ok {
		t = typecolor
	}
	if highlighted {
		return BoxTextTheme{1, t.HighlightedText, rl.Blank, t.HighlightedBg}
	} else {
		return BoxTextTheme{1, t.Text, rl.Blank, t.Bg}
	}
}

const (
	OPEN_WITH_TERMINAL Action = iota + LAST_ACTION
	TOGGLE_HELP
)

func resizeWindow(font Font, width, maxDisplayedItems, filteredLen int) {
	switch runtime.GOOS {
	case "windows":
		//this doesn't work on windows, why?
	case "linux":
		itemAmount := Min(filteredLen, maxDisplayedItems)
		height := font.LineSize()
		if itemAmount > 0 {
			height = (font.LineSize() * float32(itemAmount+1)) + font.Em(1)
		}
		rl.SetWindowSize(width, int(height))
	}
}

// there has to be a better way to do this shit
func OpenTerminal(path, command string) error {
	type Terminal struct {
		Name    string
		Workdir []string
		ExecCmd []string
	}

	terminals := []Terminal{}
	t := os.Getenv("TERMINAL")
	if t != "" {
		terminals = append(terminals, Terminal{Name: t, ExecCmd: []string{"-e", "bash", "--rcfile"}})
	}

	defaultTerminals := []Terminal{
		{"xdg-terminal", nil, []string{"-e", "bash", "--rcfile"}},
		{"x-terminal-emulator", nil, []string{"-e", "bash", "--rcfile"}},
		{"i3-sensible-terminal", nil, []string{"-e", "bash", "--rcfile"}},
		{"gnome-terminal", []string{"--working-directory", path}, []string{"--", "bash", "--rcfile"}},
		{"konsole", []string{"--workdir", path}, []string{"-e", "bash", "--rcfile"}},
		{"xfce4-terminal", []string{"--working-directory", path}, []string{"-x", "bash", "--rcfile"}},
		{"alacritty", nil, []string{"-e", "bash", "--rcfile"}},
		{"kitty", nil, []string{"bash", "--rcfile"}},
		{"lxterminal", []string{"--working-directory", path}, []string{"-e", "bash", "--rcfile"}},
		{"tilix", []string{"--working-directory", path}, []string{"-e", "bash", "--rcfile"}},
		{"terminator", []string{"--working-directory", path}, []string{"-x", "bash", "--rcfile"}},
	}

	terminals = append(terminals, defaultTerminals...)

	var rcPath string
	if command != "" {
		rcFile, err := os.CreateTemp("", "cutstart-rc-*")
		if err != nil {
			return fmt.Errorf("failed to create terminal init script: %w", err)
		}
		rcPath = rcFile.Name()
		escapedCmd := strings.ReplaceAll(command, "'", "'\\''")
		escapedPath := strings.ReplaceAll(rcPath, "'", "'\\''")
		rcContent := fmt.Sprintf("rm -f '%s'\n[ -f ~/.bashrc ] && source ~/.bashrc\nhistory -s '%s'\nprintf '%%s%%s\\n' \"${PS1@P}\" '%s'\n%s\n",
			escapedPath, escapedCmd, escapedCmd, command)
		_, err = rcFile.WriteString(rcContent)
		if err != nil {
			rcFile.Close()
			_ = os.Remove(rcPath)
			return fmt.Errorf("failed to write terminal init script: %w", err)
		}
		rcFile.Close()
	}

	var lastErr error

	for _, t := range terminals {
		_, err := exec.LookPath(t.Name)
		if err != nil {
			continue
		}

		args := append([]string{}, t.Workdir...)
		if rcPath != "" {
			args = append(args, t.ExecCmd...)
			args = append(args, rcPath)
		}

		cmd := exec.Command(t.Name, args...)
		cmd.Dir = path
		configureCmd(cmd)
		err = cmd.Start()
		if err == nil {
			if cmd.Process != nil {
				_ = cmd.Process.Release()
			}
			return nil
		} else {
			lastErr = err
		}
	}

	if rcPath != "" {
		_ = os.Remove(rcPath)
	}

	if lastErr != nil {
		return fmt.Errorf("failed to open terminal: %w", lastErr)
	}

	return fmt.Errorf("no terminal emulator found")
}

type ScreenData struct {
	HasResized      bool
	PrevFrameScreen rl.Vector2
}

func UpdateScreenResize(s *ScreenData, width, height float32) {
	s.HasResized = s.PrevFrameScreen.X != width || s.PrevFrameScreen.Y != height
	if s.HasResized {
		s.PrevFrameScreen.X = width
		s.PrevFrameScreen.Y = height
	}
}

type File struct {
	FileInfo     fs.FileInfo
	DisplayName  string
	Path         string
	Ext          string
	IsExecutable bool
	IsSymlink    bool
}

func parseDesktopProgramFile(path string) (*Program, error) {
	const nameField = "Name="
	const execField = "Exec="
	bytes, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	name := ""
	exec := ""
	wholeFileStr := string(bytes)
	lines := strings.Split(wholeFileStr, "\n")
	for _, l := range lines {
		index := strings.Index(l, nameField)
		if index != -1 {
			nameStartIndex := index + len(nameField)
			name = l[nameStartIndex:]
		}
		index = strings.Index(l, execField)
		if index != -1 {
			execStartIndex := index + len(execField)
			exec = l[execStartIndex:]
		}
	}
	if len(exec) == 0 {
		return nil, fmt.Errorf("malformed desktop file, no name")
	}
	if len(name) == 0 {
		return nil, fmt.Errorf("malformed desktop file, no exec")
	}
	return &Program{
		Name: name,
		Path: exec,
		Type: LINUX_DESKTOP_EXECUTABLE,
	}, nil
}

func addToProgramsSet(p Program, programsSet map[string]Program) {
	old, ok := programsSet[p.Name]
	if ok {
		if old.Path != p.Path {
			LOG.Info("duplicate program (%v) with different path old:%v new:%v", p.Name, old.Path, p.Path)
		}
	} else {
		programsSet[p.Name] = p
	}
}

func GetPrograms() ([]Program, error) {
	switch runtime.GOOS {
	case "windows":
		return GetPrograms_Windows()
	case "linux":
		return GetPrograms_Linux()
	case "darwin":
		return nil, fmt.Errorf("unsupported OS: %v", runtime.GOOS)
	default:
		return nil, fmt.Errorf("unsupported OS: %v", runtime.GOOS)
	}
}
func scanDesktopPrograms(dirPath string, programsSet map[string]Program, label string) {
	dir, err := ExpandHome(dirPath)
	if err != nil {
		LOG.Error("couldn't find %s at: %v", label, err)
		return
	}
	err = filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".desktop") {
			return nil
		}
		program, err := parseDesktopProgramFile(path)
		if err != nil {
			LOG.Warn("couldn't parse %s %v, reason: %v", label, path, err)
			return nil
		}
		addToProgramsSet(*program, programsSet)
		return nil
	})
	if err != nil {
		LOG.Error("couldn't find %s at: %v", label, err)
	}
}

func GetPrograms_Linux() ([]Program, error) {
	programsSet := make(map[string]Program)

	//path
	{
		seenDirs := make(map[string]struct{})
		for _, p := range strings.Split(os.Getenv("PATH"), ":") {
			if p == "" {
				continue
			}
			dir, err := ExpandHome(p)
			if err != nil {
				LOG.Error("error while trying to get all executables from path: %v", err)
				continue
			}
			if resolved, err := filepath.EvalSymlinks(dir); err == nil {
				dir = resolved
			}
			if _, seen := seenDirs[dir]; seen {
				continue
			}
			seenDirs[dir] = struct{}{}

			entries, err := os.ReadDir(dir)
			if err != nil {
				LOG.Error("error while trying to get all executables from path: %v", err)
				continue
			}
			for _, entry := range entries {
				if entry.IsDir() {
					continue
				}
				info, err := entry.Info()
				if err != nil || info.Mode()&0111 == 0 {
					continue
				}
				fpath := filepath.Join(dir, entry.Name())
				if entry.Type()&os.ModeSymlink != 0 {
					resolved, err := filepath.EvalSymlinks(fpath)
					if err != nil {
						LOG.Warn("invalid symlink on %v", fpath)
						continue
					}
					fpath = resolved
				}
				addToProgramsSet(NewProgram(entry.Name(), fpath, LINUX_EXECUTABLE), programsSet)
			}
		}
	}

	//desktop files
	for _, p := range []string{"~/.local/share/applications/", "/usr/share/applications/"} {
		scanDesktopPrograms(p, programsSet, "desktop file")
	}

	//snap
	for _, p := range []string{"/var/lib/snapd/desktop/applications/"} {
		scanDesktopPrograms(p, programsSet, "snap desktop file")
	}

	//flatpak
	{
		args := []string{"list"}
		cmd := exec.Command("flatpak", args...)
		var stdout, stderr bytes.Buffer
		cmd.Stdout = &stdout
		cmd.Stderr = &stderr
		attempted := cmd.String()
		err := cmd.Run()
		if err != nil {
			msg := fmt.Errorf("error when attempting command: {%v} - output: {%v} - stderr: {%v}", attempted, err, stderr.String())
			LOG.Error("couldn't get flatpak programs: %v", msg)
		} else {
			lines := strings.Split(stdout.String(), "\n")
			for _, line := range lines {
				lineTrimmed := strings.TrimSpace(line)
				fields := strings.Split(lineTrimmed, "\t")
				if len(fields) < 2 {
					continue
				}
				p := NewProgram(fields[0], fields[1], LINUX_FLATPAK_PROGRAM)
				addToProgramsSet(p, programsSet)
			}
		}
	}
	programs := make([]Program, 0, len(programsSet))
	for _, p := range programsSet {
		programs = append(programs, p)
	}
	slices.SortFunc(programs, func(a, b Program) int {
		return strings.Compare(a.Name, b.Name)
	})
	return programs, nil
}

func GetPrograms_Windows() ([]Program, error) {
	programs := make([]Program, 0)
	programsSet := make(map[string]Program, 0)

	//PATH
	{
		pathVar := os.Getenv("PATH")
		listPaths := filepath.SplitList(pathVar)
		for _, dir := range listPaths {
			files, err := os.ReadDir(dir)
			if err != nil {
				continue
			}
			for _, f := range files {
				if f.IsDir() {
					continue
				}

				ext := strings.ToLower(filepath.Ext(f.Name()))
				switch ext {
				case ".exe", ".cmd", ".bat", ".com":
					name := strings.TrimSuffix(f.Name(), ext)
					p := Program{
						Name: name,
						Path: filepath.Join(dir, name),
						Type: WINDOWS_EXECUTABLE,
					}
					addToProgramsSet(p, programsSet)
				}
			}
		}
	}

	//startmenu
	{
		appDataPath := filepath.Join(os.Getenv("APPDATA"), "Microsoft", "Windows", "Start Menu", "Programs")
		programDataPath := filepath.Join(os.Getenv("PROGRAMDATA"), "Microsoft", "Windows", "Start Menu", "Programs")
		dirs := []string{appDataPath, programDataPath}
		for _, root := range dirs {
			filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
				if err != nil || info == nil {
					return nil
				}

				shouldAdd := !info.IsDir()
				shouldAdd = shouldAdd && strings.EqualFold(filepath.Ext(path), ".lnk")
				if shouldAdd {
					name := strings.TrimSuffix(info.Name(), ".lnk")
					p := Program{
						Name: name,
						Path: path,
						Type: WINDOWS_SHORTCUT,
					}
					addToProgramsSet(p, programsSet)
				}
				return nil
			})
		}
	}

	//UWP apps
	{
		args := []string{
			"-NoProfile",
			"-Command",
			"Get-StartApps",
		}
		cmd := exec.Command("powershell", args...)
		hideCmdWindow(cmd)
		out, err := cmd.Output()
		if err != nil {
			LOG.Error("couldn't get UWP apps, reason:%v", err)
		} else {
			trimmedOut := strings.TrimSpace(string(out))
			splitLines := strings.Split(trimmedOut, "\n")
			for i, l := range splitLines {
				if i == 0 || i == 1 { //skipping headers
					continue
				}
				fields := strings.Split(strings.Trim(l, "\""), "\",\"")
				if len(fields) == 2 {
					name := fields[0]
					path := fields[1]
					_type := WINDOWS_UWP
					if len(path) > 0 && path[0] == 'C' {
						_type = WINDOWS_UWP_WITH_PATH
					}
					p := Program{
						Name: name,
						Path: path,
						Type: _type,
					}
					addToProgramsSet(p, programsSet)
				}
			}
		}
	}

	programs = make([]Program, 0, len(programsSet))
	for _, p := range programsSet {
		programs = append(programs, p)
	}
	slices.SortFunc(programs, func(a, b Program) int {
		return strings.Compare(a.Name, b.Name)
	})
	return programs, nil
}

func RunProgram(program Program, terminal bool) error {
	switch runtime.GOOS {
	case "windows":
		return RunProgram_Windows(program, terminal)
	case "linux":
		return RunProgram_Linux(program, terminal)
	case "darwin":
		return fmt.Errorf("unsupported OS: %v", runtime.GOOS)
	default:
		return fmt.Errorf("unsupported OS: %v", runtime.GOOS)
	}
}
func RunProgram_Linux(p Program, terminal bool) error {
	if terminal {
		home, err := ExpandHome("~")
		if err != nil {
			return err
		}
		var cmd string
		switch p.Type {
		case LINUX_EXECUTABLE:
			cmd = p.Path
		case LINUX_DESKTOP_EXECUTABLE:
			cmd = p.Path
		case LINUX_SNAP_PROGRAM:
			cmd = p.Path
		case LINUX_FLATPAK_PROGRAM:
			cmd = strings.Join([]string{"flatpak", "run", p.Path}, " ")
		default:
			return fmt.Errorf("i don't know how to run this %v", p)
		}
		err = OpenTerminal(home, cmd)
		if err != nil {
			return err
		}
	} else {
		var cmd *exec.Cmd
		switch p.Type {
		case LINUX_EXECUTABLE:
			cmd = exec.Command("sh", "-c", p.Name)
		case LINUX_DESKTOP_EXECUTABLE:
			cmd = exec.Command("sh", "-c", p.Path)
		case LINUX_FLATPAK_PROGRAM:
			cmd = exec.Command("sh", "-c", "flatpak", "run", p.Path)
		case LINUX_SNAP_PROGRAM:
			cmd = exec.Command("sh", "-c", "snap", "run", p.Name)
		default:
			return fmt.Errorf("i don't know how to run this %v", p)
		}
		configureCmd(cmd)
		err := cmd.Start()
		//TASK(20261127-212808): don't print the error here, show an actual error dialog box (linux)
		switch {
		case errors.As(err, &execErr):
			LOG.Error("couldn't open %v reason: %v", p.Name, err)
		case errors.As(err, &pathErr):
			errno, ok := pathErr.Err.(syscall.Errno)
			if ok {
				switch errno {
				case syscall.ENOENT:
					LOG.Error("couldn't open %v, file not found", p.Name)
				case syscall.EACCES:
					LOG.Error("couldn't open %v, permission denied", p.Name)
				case syscall.ENOEXEC:
					LOG.Error("couldn't open %v, invalid executable", p.Name)
				case syscall.ENOMEM:
					LOG.Error("couldn't open %v, out of memory", p.Name)
				case syscall.EAGAIN:
					LOG.Error("couldn't open %v, resource temporarily unavailable", p.Name)
				case syscall.EMFILE:
					LOG.Error("couldn't open %v, too many open files (process)", p.Name)
				case syscall.ENFILE:
					LOG.Error("couldn't open %v, too many open files (system)", p.Name)
				}
			}
		}
		_ = cmd.Process.Release()
	}
	return nil
}

func RunProgram_Windows(p Program, terminal bool) error {
	var cmd *exec.Cmd
	switch p.Type {
	case WINDOWS_EXECUTABLE:
		if terminal {
			cmd = exec.Command("cmd", "/C", "start", "cmd", "/K", p.Path)
		} else {
			cmd = exec.Command(p.Path)
		}
	case WINDOWS_SHORTCUT:
		cmd = exec.Command("cmd", "/C", "start", "", p.Path)
	case WINDOWS_UWP:
		cmd = exec.Command("explorer.exe", "shell:AppsFolder\\"+p.Path)
	case WINDOWS_UWP_WITH_PATH:
		cmd = exec.Command("explorer.exe", "shell:AppsFolder\\"+p.Path)
	default:
		return fmt.Errorf("i don't know how to run this %v", p)
	}
	configureCmd(cmd)
	err := cmd.Start()
	//TASK(20261127-212809): don't print the error here, show an actual error dialog box (windows)
	switch {
	case errors.As(err, &execErr):
		LOG.Error("couldn't open %v reason: %v", p.Name, err)
	case errors.As(err, &pathErr):
		errno, ok := pathErr.Err.(syscall.Errno)
		if ok {
			switch errno {
			case syscall.ENOENT:
				LOG.Error("couldn't open %v, file not found", p.Name)
			case syscall.EACCES:
				LOG.Error("couldn't open %v, permission denied", p.Name)
			case syscall.ENOEXEC:
				LOG.Error("couldn't open %v, invalid executable", p.Name)
			case syscall.ENOMEM:
				LOG.Error("couldn't open %v, out of memory", p.Name)
			case syscall.EAGAIN:
				LOG.Error("couldn't open %v, resource temporarily unavailable", p.Name)
			case syscall.EMFILE:
				LOG.Error("couldn't open %v, too many open files (process)", p.Name)
			case syscall.ENFILE:
				LOG.Error("couldn't open %v, too many open files (system)", p.Name)
			}
		}
	}
	_ = cmd.Process.Release()
	return nil
}

func GetLockFilePath() (string, error) {
	switch runtime.GOOS {
	case "windows":
		return GetLockFilePath_Windows()
	case "linux":
		return GetLockFilePath_Linux()
	case "darwin":
		return "", fmt.Errorf("darwin is not supported")
	default:
		return "", fmt.Errorf("OS is not supported %v", runtime.GOOS)
	}
}
func GetLockFilePath_Windows() (string, error) {
	configPath, err := GetProgramConfigFolder()
	if err != nil {
		return "", err
	}
	lockPath := filepath.Join(configPath, "cutstart.lock")
	if err := os.MkdirAll(filepath.Dir(lockPath), 0755); err != nil {
		return "", err
	}
	return lockPath, nil
}
func GetLockFilePath_Linux() (string, error) {
	return "/tmp/cutstart.lock", nil
}
func DimRGB(color rl.Color, factor float64) rl.Color {
	return rl.Color{
		uint8(float64(color.R) * factor),
		uint8(float64(color.G) * factor),
		uint8(float64(color.B) * factor),
		color.A,
	}
}

func GetProgramConfigFolder() (string, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		configDir, err = os.UserHomeDir()
		if err != nil {
			return "", err
		}
	}
	configPath := filepath.Join(configDir, "cutstart")
	err = os.MkdirAll(configPath, 0755)
	if err != nil {
		return "", err
	}
	return configPath, nil
}

//go:embed shaders/shader.vs
var shaderVs string

//go:embed shaders/shader.fs
var shaderFs string

var SHADER rl.Shader
var RESOLUTIONLOC int32
var TIMELOC int32
var COLORLOC int32
var COLOR2LOC int32

type TitleTheme struct {
	Thickness float32
	Text      rl.Color
	Border    rl.Color
	Bg1       rl.Color
	Bg2       rl.Color
}

func DrawTitle(font Font, title string, bounds rl.Rectangle, theme TitleTheme, dt float32) {
	rl.DrawRectangleLinesEx(bounds, theme.Thickness, theme.Border)
	DrawShadedBox(bounds, theme.Text, theme.Bg1, theme.Bg2, dt)
	DrawBoundedText(font, title, bounds, TEXT_CENTER, theme.Text, theme.Bg2)
}
func DrawShadedBox(bounds rl.Rectangle, text, color1, color2 rl.Color, dt float32) {
	rl.BeginShaderMode(SHADER)
	rl.DrawRectangleRec(Pad(bounds, 1), color1)
	rl.SetShaderValue(SHADER, RESOLUTIONLOC,
		[]float32{bounds.Width * 50, bounds.Height * 50},
		rl.ShaderUniformVec2,
	)
	rl.SetShaderValue(SHADER, TIMELOC,
		[]float32{float32(rl.GetTime())},
		rl.ShaderUniformFloat,
	)
	rl.SetShaderValue(SHADER, COLORLOC,
		[]float32{
			float32(color1.R) / 255,
			float32(color1.G) / 255,
			float32(color1.B) / 255,
		},
		rl.ShaderUniformVec3,
	)
	rl.SetShaderValue(SHADER, COLOR2LOC,
		[]float32{
			float32(color2.R) / 255,
			float32(color2.G) / 255,
			float32(color2.B) / 255,
		},
		rl.ShaderUniformVec3,
	)
	rl.EndShaderMode()
}
