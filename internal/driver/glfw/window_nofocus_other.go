//go:build ((wayland && !x11) || (!linux && !freebsd && !openbsd && !netbsd)) && !wasm && !test_web_driver

package glfw

// refuseFocus is only implemented for X11: elsewhere the window does not take the keyboard when shown, but it does when clicked.
func (w *window) refuseFocus() {
}
