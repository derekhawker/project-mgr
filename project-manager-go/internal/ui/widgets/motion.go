package widgets

import (
	"time"

	"github.com/go-gui-org/go-gui/gui"
)

const (
	AppPopoverMotionNamespace = "app.motion.popover"
	AppModalMotionNamespace   = "app.motion.modal"
	AppChevronMotionNamespace = "app.motion.chevron"

	AppPopoverOpenDuration = 140 * time.Millisecond
	AppModalOpenDuration   = 180 * time.Millisecond
	AppChevronDuration     = 160 * time.Millisecond

	AppPopoverOpenScale float32 = 0.96
	AppModalOpenScale   float32 = 0.96

	// AppSubtreeOpacityDepthCap keeps the recursive opacity pass bounded even
	// if a malformed tree is deeper than any real control hierarchy.
	AppSubtreeOpacityDepthCap = 64
)

// AppMotionState is one animated 0..1 progress value. A pointer to it lives in
// the window's state map so tween callbacks and TransformFn can read the live
// value without extra allocation.
type AppMotionState struct {
	value       float32
	open        bool
	initialized bool
}

func AppMotionFor(win *gui.Window, namespace, key string) *AppMotionState {
	if win == nil {
		return &AppMotionState{value: 1}
	}
	states := gui.StateMap[string, *AppMotionState](win, namespace, 128)
	if state, ok := states.Get(key); ok && state != nil {
		return state
	}
	state := &AppMotionState{}
	states.Set(key, state)
	return state
}

func AppMotionKey(win *gui.Window, leaf string) string {
	if leaf == "" || win == nil {
		return leaf
	}
	if id := win.EffID(leaf); id != "" {
		return id
	}
	return leaf
}

func AppMotionAnimID(prefix, key string) string {
	return prefix + key
}

func AppStartMotionTween(win *gui.Window, animID string, state *AppMotionState, from, to float32, duration time.Duration) {
	if win == nil || state == nil {
		return
	}
	win.AnimationRemove(animID)
	tween := gui.NewTweenAnimation(animID, from, to, func(value float32, _ *gui.Window) {
		state.value = value
	})
	tween.Duration = duration
	win.AnimationAdd(tween)
}

func AppMotionScale(progress, start float32) float32 {
	progress = AppClampUnit(progress)
	return start + (1-start)*progress
}

func AppClampUnit(value float32) float32 {
	switch {
	case value < 0:
		return 0
	case value > 1:
		return 1
	default:
		return value
	}
}

// AppApplySubtreeOpacity scales the opacity of a shaped layout and every
// descendant. Go GUI applies Shape.Opacity per shape rather than inheriting it
// through the tree, so fading a group has to multiply each painted shape.
func AppApplySubtreeOpacity(layout *gui.Layout, alpha float32) {
	alpha = AppClampUnit(alpha)
	var walk func(*gui.Layout, int)
	walk = func(node *gui.Layout, depth int) {
		if node == nil || depth > AppSubtreeOpacityDepthCap {
			return
		}
		if shape := node.Shape; shape != nil {
			shape.Opacity *= alpha
		}
		for index := range node.Children {
			walk(&node.Children[index], depth+1)
		}
	}
	walk(layout, 0)
}

// AppChevronIcon renders a menu-button chevron that rotates smoothly between
// its closed and open angles. opensUp menus start at 180° (pointing up) and
// settle at 0° (pointing down) once open; below menus use the reverse.
func AppChevronIcon(win *gui.Window, key string, size float32, color gui.Color, opensUp, open bool) gui.View {
	closedAngle, openAngle := float32(0), float32(180)
	if opensUp {
		closedAngle, openAngle = 180, 0
	}
	if win == nil {
		angle := closedAngle
		if open {
			angle = openAngle
		}
		return gui.Column(gui.ContainerCfg{
			Sizing: gui.FitFit, Padding: gui.NoPadding, SizeBorder: gui.NoBorder,
			Transform: gui.Rotate(angle),
			Content:   []gui.View{AppIcon("chevron", size, color)},
		})
	}
	state := AppMotionFor(win, AppChevronMotionNamespace, key)
	target := float32(0)
	if open {
		target = 1
	}
	if !state.initialized {
		state.initialized = true
		state.open = open
		state.value = target
	} else if state.open != open {
		state.open = open
		AppStartMotionTween(win, AppMotionAnimID("app-chevron-", key),
			state, state.value, target, AppChevronDuration)
	}
	angle := func() float32 {
		return closedAngle + (openAngle-closedAngle)*state.value
	}
	return gui.Column(gui.ContainerCfg{
		Sizing: gui.FitFit, Padding: gui.NoPadding, SizeBorder: gui.NoBorder,
		Transform:   gui.Rotate(angle()),
		TransformFn: func() gui.Transform { return gui.Rotate(angle()) },
		Content:     []gui.View{AppIcon("chevron", size, color)},
	})
}
