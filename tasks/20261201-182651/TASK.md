# Remove all unused functions

- STATUS: CLOSED
- PRIORITY: 100
- TAGS: improvement

Remove all unused functions.
cutterui.go:135:6: unreachable func: NewFontInMemory
cutterui.go:151:15: unreachable func: Font.GetSpaceSize
cutterui.go:186:6: unreachable func: WrapMonospace2
cutterui.go:199:6: unreachable func: WordWrapMonospaceWhitespace
cutterui.go:246:6: unreachable func: DrawTextXY
cutterui.go:306:6: unreachable func: CutBottom
cutterui.go:315:6: unreachable func: CutVertical
cutterui.go:319:6: unreachable func: CutHorizontal
cutterui.go:331:6: unreachable func: PadEx
cutterui.go:339:6: unreachable func: Margin
cutterui.go:342:6: unreachable func: MarginEx
cutterui.go:410:6: unreachable func: DrawMultiColoredBoundedText
cutterui.go:535:6: unreachable func: TextBox2
cutterui.go:567:6: unreachable func: NewScrollFilter
cutterui.go:607:6: unreachable func: NewTreeScroll
cutterui.go:635:6: unreachable func: DrawScrollFilter
cutterui.go:688:6: unreachable func: DrawScroll
cutterui.go:823:6: unreachable func: EndDirtyRectangleEx
cutterui.go:1141:6: unreachable func: MoveCursorVariable
cutterui.go:1181:6: unreachable func: MoveCursorWrapVariable
cutterui.go:1195:6: unreachable func: VariableScrollFilterInput
cutterui.go:1230:6: unreachable func: DrawVariableScroll
cutterui.go:1302:6: unreachable func: VariableScrollInput
cutterui.go:1433:6: unreachable func: DrawGridScroll
cutterui.go:1493:6: unreachable func: DrawTreeScroll
cutterui.go:1628:6: unreachable func: DrawScrollingText
cutterui.go:1739:6: unreachable func: ActionStr
cutterui.go:1810:18: unreachable func: Input.CheckAndConsume
cutterui.go:2172:6: unreachable func: NewSingleLineEditor3
cutterui.go:2187:6: unreachable func: NewSingleLineEditor2
cutterui.go:2621:28: unreachable func: SingleLineEditor.InputEx
cutterui.go:2711:6: unreachable func: ClampMin
cutterui.go:2717:6: unreachable func: ClampMax
cutterui.go:2735:6: unreachable func: Abs
cutterui.go:2749:6: unreachable func: RecToVec
cutterui.go:2752:6: unreachable func: GetRecCenter
main.go:760:6: unreachable func: ReadFolderRecursive