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
//go:build linux || darwin || freebsd || netbsd || openbsd

package main

/*
#cgo LDFLAGS: -lX11
#include <X11/Xlib.h>
#include <time.h>

extern Display* glfwGetX11Display(void);

static Display* x11_dpy = NULL;

static int grab_keyboard_x11(Window win) {
	x11_dpy = glfwGetX11Display();
	if (!x11_dpy || !win) {
		return -1;
	}
	for (int i = 0; i < 1000; i++) {
		if (XGrabKeyboard(x11_dpy, win, False, GrabModeAsync, GrabModeAsync, CurrentTime) == GrabSuccess) {
			XSetInputFocus(x11_dpy, win, RevertToParent, CurrentTime);
			XFlush(x11_dpy);
			return 0;
		}
		struct timespec ts = { .tv_sec = 0, .tv_nsec = 1000000 };
		nanosleep(&ts, NULL);
	}
	return -1;
}

static void ungrab_keyboard_x11(void) {
	if (x11_dpy) {
		XUngrabKeyboard(x11_dpy, CurrentTime);
		XFlush(x11_dpy);
		x11_dpy = NULL;
	}
}
*/
import "C"
import (
	"os/exec"
	"syscall"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func LockKeyboard() {
	handle := rl.GetWindowHandle()
	if handle == nil {
		return
	}
	win := *(*C.Window)(handle)
	if win == 0 {
		return
	}
	C.grab_keyboard_x11(win)
}

func UnlockKeyboard() {
	C.ungrab_keyboard_x11()
}

func configureCmd(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Setsid: true,
	}
}
func hideCmdWindow(cmd *exec.Cmd) {
	//not needed in linux
}
