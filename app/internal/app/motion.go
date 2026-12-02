package app

import (
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"
)

// Motion tokens for CarbonInk ("The Ledger"): crisp deceleration with zero
// bounce or overshoot, aligned to NSGo's native control rhythm (120 ms buttons,
// 180 ms dialogs) and faster exits than entrances (~0.7x).
const (
	durRowHover = 90 * time.Millisecond
	durMicro    = 120 * time.Millisecond
	durState    = 150 * time.Millisecond
	durPanelIn  = 200 * time.Millisecond
	durPanelOut = 140 * time.Millisecond
	durData     = 340 * time.Millisecond
	durPulse    = 1900 * time.Millisecond
)

var (
	// easeOutLedger decelerates quickly with zero overshoot, keeping an
	// accounting ledger calm and responsive.
	easeOutLedger = core.Curve{X1: 0.16, Y1: 1, X2: 0.3, Y2: 1}
	easeInOutSine = core.Curve{X1: 0.37, Y1: 0, X2: 0.63, Y2: 1}

	// rowHoverTransition softens high-density list row hover/selection changes
	// without dragging behind fast pointer sweeps.
	rowHoverTransition = core.Transition{
		Duration:   durRowHover,
		Easing:     easeOutLedger,
		Properties: core.TransitionBackground,
	}

	// microTransition aligns custom buttons, nav items, chips, and pickers
	// with NSGo's 120 ms native control feel.
	microTransition = core.Transition{
		Duration:   durMicro,
		Easing:     easeOutLedger,
		Properties: core.TransitionBackground | core.TransitionBorder,
	}

	// stateTransition smooths status dots, segmented pills, and selection bars.
	stateTransition = core.Transition{
		Duration:   durState,
		Easing:     easeOutLedger,
		Properties: core.TransitionBackground | core.TransitionBorder,
	}

	// progressLayoutTransition smooths progress bar width changes when discrete
	// batch steps complete.
	progressLayoutTransition = core.Transition{
		Duration:   durPanelIn,
		Easing:     easeOutLedger,
		Properties: core.TransitionLayout,
	}
)

// enterFadeSpec returns a subtle entrance MotionSpec (opacity 0 -> 1 with an
// optional micro vertical offset in points) and zero overshoot.
func enterFadeSpec(dur time.Duration, offsetY float64) core.MotionSpec {
	tracks := []core.MotionTrack{
		{Channel: core.MotionOpacity, Stops: core.Stops(0, 1)},
	}
	if offsetY != 0 {
		tracks = append(tracks, core.MotionTrack{
			Channel: core.MotionTranslateY,
			Stops:   core.Stops(offsetY, 0),
		})
	}
	return core.MotionSpec{
		Tracks: tracks,
		Timing: core.KeyframeTiming{
			Duration:   dur,
			Easing:     core.BezierEasing(easeOutLedger),
			Iterations: 1,
		},
	}
}

// enterSlideXSpec returns a directional horizontal step transition (e.g.
// onboarding wizard steps) keeping displacement subtle (10-12 pt).
func enterSlideXSpec(dur time.Duration, offsetX float64) core.MotionSpec {
	tracks := []core.MotionTrack{
		{Channel: core.MotionOpacity, Stops: core.Stops(0, 1)},
	}
	if offsetX != 0 {
		tracks = append(tracks, core.MotionTrack{
			Channel: core.MotionTranslateX,
			Stops:   core.Stops(offsetX, 0),
		})
	}
	return core.MotionSpec{
		Tracks: tracks,
		Timing: core.KeyframeTiming{
			Duration:   dur,
			Easing:     core.BezierEasing(easeOutLedger),
			Iterations: 1,
		},
	}
}

// enterFadeView wraps node in a flex-filling view that plays an enter-only
// fade (with optional vertical micro-settlement) once on mount. Under Reduced
// Motion it renders the node directly at rest.
func enterFadeView(cx *core.Scope, dur time.Duration, offsetY float64, node core.Node) core.Node {
	if ui.ReduceMotion(cx) {
		return node
	}
	spec := enterFadeSpec(dur, offsetY)
	motion := core.NewMotion(cx, &spec)
	return core.View{
		Style: core.Style{
			FlexGrow:   1,
			FlexShrink: 1,
			MinHeight:  core.Pt(0),
			MinWidth:   core.Pt(0),
			Animated:   motion.Style(),
		},
		Children: []core.Node{node},
	}
}

// enterFadeBlock wraps a content-sized node (such as a Settings section or
// drawer body) in an enter-only fade without forcing FlexGrow: 1.
func enterFadeBlock(cx *core.Scope, dur time.Duration, offsetY float64, node core.Node) core.Node {
	if ui.ReduceMotion(cx) {
		return node
	}
	spec := enterFadeSpec(dur, offsetY)
	motion := core.NewMotion(cx, &spec)
	return core.View{
		Style: core.Style{
			Animated: motion.Style(),
		},
		Children: []core.Node{node},
	}
}

// animateLayoutIfAllowed runs a layout animation unless the platform requests
// reduced motion.
func animateLayoutIfAllowed(cx *core.Scope, dur time.Duration) {
	if ui.ReduceMotion(cx) {
		return
	}
	cx.AnimateLayout(core.LayoutAnimation{
		Update: &core.LayoutTransition{
			Curve:    core.LayoutEaseOut,
			Duration: dur,
		},
		Create: &core.LayoutTransition{
			Curve:    core.LayoutEaseOut,
			Duration: dur,
			Property: core.LayoutOpacity,
		},
		Delete: &core.LayoutTransition{
			Curve:    core.LayoutEaseIn,
			Duration: durPanelOut,
			Property: core.LayoutOpacity,
		},
	})
}
