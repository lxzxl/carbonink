package app

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestShellTransitionsWired(t *testing.T) {
	t.Setenv("CARBONINK_TEST_DB", fixtureDB(t))
	ui := nsgotest.Start(t, Root, nsgotest.Size(1280, 820),
		nsgotest.Environment(core.Environment{Locale: "en-US"}))
	ui.WaitFor("id:nav:dashboard", 5*time.Second)

	nav := ui.Find("id:nav:dashboard")
	if nav.Style.Transition.Duration != durMicro {
		t.Fatalf("nav transition duration = %v, want %v", nav.Style.Transition.Duration, durMicro)
	}
	cmd := ui.Find("id:topbar-command")
	if cmd.Style.Transition.Duration != durMicro {
		t.Fatalf("command trigger transition duration = %v, want %v", cmd.Style.Transition.Duration, durMicro)
	}
	mcp := ui.Find("id:sidebar-mcp-status")
	if mcp.Style.Transition.Duration != durState {
		t.Fatalf("mcp status transition duration = %v, want %v", mcp.Style.Transition.Duration, durState)
	}
}

func TestDashboardAnimationRunsOncePerPeriodKeyAndRespectsReduceMotion(t *testing.T) {
	for _, reduce := range []bool{false, true} {
		name := "normal"
		if reduce {
			name = "reduce_motion"
		}
		t.Run(name, func(t *testing.T) {
			t.Setenv("CARBONINK_TEST_DB", fixtureDB(t))
			ui := nsgotest.Start(t, Root, nsgotest.Size(1280, 820),
				nsgotest.Environment(core.Environment{
					Locale:       "en-US",
					ReduceMotion: reduce,
				}))
			ui.WaitFor("id:nav:dashboard", 5*time.Second)
			ui.Press("id:nav:dashboard")
			ui.WaitFor("id:dashboard-total", 5*time.Second)

			hasTotal := func() bool {
				for _, child := range ui.Find("id:dashboard-total").Children {
					if child.Text == "120.00" {
						return true
					}
				}
				return false
			}
			ui.WaitUntil(3*time.Second, hasTotal)

			// Navigate away and back without mutating data; Dashboard must
			// settle directly at the final figure without re-animating.
			ui.Press("id:nav:activities")
			ui.WaitFor("id:activities-table", 3*time.Second)
			ui.Press("id:nav:dashboard")
			ui.WaitFor("id:dashboard-total", 3*time.Second)
			if !hasTotal() {
				t.Fatalf("expected settled dashboard-total 120.00 on revisit")
			}
			bar := ui.Find("id:dashboard-trend-2025-01").Children[0].Children[0]
			if bar.Animated.Has(nsgotest.PropScaleY) {
				t.Fatalf("expected bar ScaleY animation not to replay when revisiting unchanged dashboard")
			}
		})
	}
}

func TestOnboardingStepTransitionsUnderReduceMotion(t *testing.T) {
	dbPath := emptyOnboardDB(t)
	t.Setenv("CARBONINK_TEST_DB", dbPath)
	ui := nsgotest.Start(t, Root, nsgotest.Size(1280, 820),
		nsgotest.Environment(core.Environment{
			Locale:       "en-US",
			ReduceMotion: true,
		}))

	ui.WaitFor("id:onboarding-org-zh", 5*time.Second)
	ui.Type("id:onboarding-org-zh", "青山制造")
	ui.Press("id:onboarding-next")
	ui.WaitFor("id:onboarding-year", 2*time.Second)

	ui.Press("id:onboarding-back")
	ui.WaitFor("id:onboarding-org-zh", 2*time.Second)
}
