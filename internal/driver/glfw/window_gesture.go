//go:build !wasm && !test_web_driver

package glfw

import (
	"math"

	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/internal/build"
)

// Declare conformity to the desktop specific features
var _ desktop.Window = (*window)(nil)

// bounds is where a window is and its size, in screen coordinates.
type bounds struct {
	x, y, width, height int
}

// gesture is the window following the pointer, from where both were when the button went down.
type gesture struct {
	edge               desktop.WindowEdge // zero, it is being moved
	pointerX, pointerY int
	start              bounds
}

func (w *window) Position() (x, y int) {
	return w.xpos, w.ypos
}

func (w *window) RequestAspectRatio(width, height int) {
	w.aspectWidth, w.aspectHeight = width, height

	if v := w.view(); v != nil {
		v.SetAspectRatio(width, height)
	}
}

func (w *window) RequestNoFocus() {
	w.noFocus = true
}

func (w *window) StartMove() {
	w.startGesture(0)
}

func (w *window) StartResize(edge desktop.WindowEdge) {
	w.startGesture(edge)
}

func (w *window) startGesture(edge desktop.WindowEdge) {
	if build.IsWayland || w.view() == nil || w.fullScreen { // Wayland does not let a window choose its place
		return
	}

	x, y := w.viewport.GetPos()
	width, height := w.viewport.GetSize()
	w.gesture = &gesture{edge: edge, pointerX: w.pressedX, pointerY: w.pressedY, start: bounds{x, y, width, height}}
}

// rememberPress keeps where a gesture would start: by the time it does, the pointer has already moved.
func (w *window) rememberPress() {
	if w.view() == nil {
		return
	}

	x, y := w.viewport.GetPos()
	w.pressedX, w.pressedY = x+int(math.Floor(w.newMousePosX)), y+int(math.Floor(w.newMousePosY))
}

// pointerOnScreen is where the pointer is. The system only tells it from the corner of the window, which may be moving
// while we ask: in that case, ask again.
func (w *window) pointerOnScreen() (x, y int) {
	left, top := w.viewport.GetPos()

	for i := 0; ; i++ {
		px, py := w.viewport.GetCursorPos()
		l, t := w.viewport.GetPos()

		if (l == left && t == top) || i == 3 {
			return l + int(math.Floor(px)), t + int(math.Floor(py))
		}

		left, top = l, t
	}
}

// followPointer moves or resizes the window if there is a gesture. It returns false if there is not.
func (w *window) followPointer() bool {
	g := w.gesture
	if g == nil {
		return false
	}

	x, y := w.pointerOnScreen()
	minWidth, minHeight := w.minSizeOnScreen()
	next := g.start.follow(g.edge, x-g.pointerX, y-g.pointerY, w.aspectWidth, w.aspectHeight, minWidth, minHeight)

	if left, top := w.viewport.GetPos(); left != next.x || top != next.y {
		w.viewport.SetPos(next.x, next.y)
		w.xpos, w.ypos = next.x, next.y
	}
	if width, height := w.viewport.GetSize(); width != next.width || height != next.height {
		w.viewport.SetSize(next.width, next.height)
		w.processResized(next.width, next.height)
	}

	return true
}

// follow returns the bounds after the pointer moved by dx and dy: the whole window without an edge, or just that edge. The
// opposite one stays in place, and the size is never less than the minimum. With an aspect ratio, a side also changes the
// other dimension, and a corner follows whichever of the two asks for more.
func (b bounds) follow(edge desktop.WindowEdge, dx, dy, aspectWidth, aspectHeight, minWidth, minHeight int) bounds {
	if edge == 0 {
		b.x += dx
		b.y += dy

		return b
	}

	width, height := b.width, b.height

	switch {
	case edge&desktop.EdgeLeft != 0:
		width -= dx
	case edge&desktop.EdgeRight != 0:
		width += dx
	}

	switch {
	case edge&desktop.EdgeTop != 0:
		height -= dy
	case edge&desktop.EdgeBottom != 0:
		height += dy
	}

	width, height = max(width, minWidth), max(height, minHeight)

	if aspectWidth > 0 && aspectHeight > 0 {
		ratio := float64(aspectWidth) / float64(aspectHeight)

		sideways := edge&(desktop.EdgeLeft|desktop.EdgeRight) != 0
		upright := edge&(desktop.EdgeTop|desktop.EdgeBottom) != 0

		if sideways && upright {
			sideways = float64(width) >= float64(height)*ratio
		}

		if !sideways {
			width = int(math.Round(float64(height) * ratio))
		}

		// The minimum may have another proportion.
		width = max(width, minWidth, int(math.Ceil(float64(minHeight)*ratio)))
		height = int(math.Round(float64(width) / ratio))
	}

	if edge&desktop.EdgeLeft != 0 {
		b.x += b.width - width
	}

	if edge&desktop.EdgeTop != 0 {
		b.y += b.height - height
	}

	b.width, b.height = width, height

	return b
}
