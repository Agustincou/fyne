package desktop

// Window describes desktop specific window features
//
// Since: 2.8
type Window interface {
	// RequestFullScreenSecondary asks for a window to fullscreen on a non-primary monitor.
	// When there is only one screen it will fullscreen on the primary monitor.
	RequestFullScreenSecondary()

	// RequestAlwaysOnTop asks for the window to remain above other windows, call before [Show].
	// This is subject to support on the current system and with the caveat that the window manager
	// may decide that other windows or panels remain above this one.
	RequestAlwaysOnTop()

	// RequestPosition asks the operating to position this window at the x, y coordinate
	// of the native system. These values may be scaled and so not necessarily pixel values.
	// This request may be ignored (for example Linux Wayland).
	// There is no contract of what these values represent and on multiple monitors may be greater
	// than the coordinates of the current monitor.
	RequestPosition(x, y int)

	// Position returns where the window is, in the same coordinates as [RequestPosition].
	// It is zero where the system does not tell (for example Linux Wayland).
	Position() (x, y int)

	// RequestAspectRatio asks for the content of the window to keep this proportion when it is resized.
	RequestAspectRatio(width, height int)

	// RequestNoFocus asks that the window never takes the keyboard, neither when it is shown nor when it is clicked.
	// Call before [Show].
	RequestNoFocus()

	// StartMove makes the window follow the pointer until the mouse button is released.
	// It is meant for windows without a border: call it while a button is down, for example from [fyne.Draggable].
	StartMove()

	// StartResize makes an edge of the window follow the pointer until the mouse button is released.
	// Call it like [StartMove]. It keeps the aspect ratio, if there is one, and the opposite edge stays in place.
	StartResize(edge WindowEdge)
}

// WindowEdge is the side of a window, or the corner if it combines two of them.
type WindowEdge int

const (
	// EdgeLeft is the left side of a window.
	EdgeLeft WindowEdge = 1 << iota
	// EdgeRight is the right side of a window.
	EdgeRight
	// EdgeTop is the top of a window.
	EdgeTop
	// EdgeBottom is the bottom of a window.
	EdgeBottom
)
