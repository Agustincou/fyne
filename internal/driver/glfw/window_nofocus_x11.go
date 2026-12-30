//go:build (x11 || !wayland) && (linux || freebsd || openbsd || netbsd) && !wasm && !test_web_driver

package glfw

/*
#cgo pkg-config: x11
#include <X11/Xlib.h>
#include <X11/Xutil.h>

// fyne_refuse_focus tells the window manager that this window does not want the keyboard (ICCCM 4.1.7, "No Input").
static void fyne_refuse_focus(void *display, unsigned long window) {
	XWMHints *hints = XGetWMHints((Display *)display, window);
	if (hints == NULL) {
		hints = XAllocWMHints();
	}
	if (hints == NULL) {
		return;
	}

	hints->flags |= InputHint;
	hints->input = False;
	XSetWMHints((Display *)display, window, hints);
	XFree(hints);
}
*/
import "C"

import (
	"unsafe"

	"fyne.io/fyne/v2/internal/build"

	"github.com/go-gl/glfw/v3.4/glfw"
)

func (w *window) refuseFocus() {
	if build.IsWayland {
		return
	}

	C.fyne_refuse_focus(unsafe.Pointer(glfw.GetX11Display()), C.ulong(w.viewport.GetX11Window()))
}
