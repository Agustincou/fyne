//go:build !no_glfw && !mobile && !wasm && !test_web_driver

package glfw

import (
	"testing"

	"fyne.io/fyne/v2/driver/desktop"

	"github.com/stretchr/testify/assert"
)

func TestBounds_Follow(t *testing.T) {
	const topLeft, bottomRight = desktop.EdgeTop | desktop.EdgeLeft, desktop.EdgeBottom | desktop.EdgeRight

	start := bounds{x: 100, y: 200, width: 240, height: 360}

	for name, tt := range map[string]struct {
		edge   desktop.WindowEdge
		dx, dy int
		free   bool // without an aspect ratio
		want   bounds
	}{
		"move":                           {0, -300, 7, false, bounds{-200, 207, 240, 360}},
		"right, height goes along":       {desktop.EdgeRight, 60, 500, false, bounds{100, 200, 300, 450}},
		"left, right edge stays":         {desktop.EdgeLeft, -60, 0, false, bounds{40, 200, 300, 450}},
		"bottom, width goes along":       {desktop.EdgeBottom, 500, -60, false, bounds{100, 200, 200, 300}},
		"top, bottom edge stays":         {desktop.EdgeTop, 0, 60, false, bounds{100, 260, 200, 300}},
		"corner, the widest wins":        {bottomRight, 60, 15, false, bounds{100, 200, 300, 450}},
		"corner, the tallest wins":       {bottomRight, 10, 90, false, bounds{100, 200, 300, 450}},
		"corner, the opposite one stays": {topLeft, -60, -90, false, bounds{40, 110, 300, 450}},
		"never under the minimum":        {topLeft, 900, 900, false, bounds{220, 380, 120, 180}},
		"free":                           {bottomRight, 60, -10, true, bounds{100, 200, 300, 350}},
	} {
		t.Run(name, func(t *testing.T) {
			ratioWidth, ratioHeight := 2, 3
			if tt.free {
				ratioWidth, ratioHeight = 0, 0
			}

			assert.Equal(t, tt.want, start.follow(tt.edge, tt.dx, tt.dy, ratioWidth, ratioHeight, 120, 180))
		})
	}
}
