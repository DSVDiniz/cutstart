del cutstart.exe 2>nul
go build -ldflags="-H windowsgui" -o cutstart.exe main.go cutterui.go windows_stuff.go set.go
cutstart.exe
