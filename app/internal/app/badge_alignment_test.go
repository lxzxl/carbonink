package app

import (
	"context"
	"math"
	"testing"
	"time"

	"app.carbonink.desktop/internal/inbound"
	"app.carbonink.desktop/internal/store"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"github.com/nsgo-dev/nsgo/ui"
)

// TestAppBadgeCentersInRowAndShrinkWrapsInColumn proves appBadge honors a
// Row's vertical cross-axis alignment (both center and start) while keeping the
// capsule shrink-wrapped inside a Column.
func TestAppBadgeCentersInRowAndShrinkWrapsInColumn(t *testing.T) {
	root := func(cx *core.Scope) core.Node {
		return core.View{
			Style: core.Style{Padding: core.All(16), Gap: 12},
			Children: []core.Node{
				core.View{
					TestID: "centered-row",
					Style: core.Style{
						Direction:  core.Row,
						AlignItems: core.AlignCenter,
						Gap:        8,
						Height:     core.Pt(40),
						Width:      core.Pt(300),
					},
					Children: []core.Node{
						core.Text{Content: "Supplier disclosures", Style: core.Style{FontSize: typeBody, FlexGrow: 1}},
						appBadge{Text: "1", Variant: ui.BadgeDanger, TestID: "centered-badge"},
					},
				},
				core.View{
					TestID: "start-row",
					Style: core.Style{
						Direction:  core.Row,
						AlignItems: core.AlignStart,
						Gap:        8,
						Height:     core.Pt(40),
						Width:      core.Pt(300),
					},
					Children: []core.Node{
						core.Text{Content: "Blocker", Style: core.Style{FontSize: typeBody, FlexGrow: 1}},
						appBadge{Text: "Warn", Variant: ui.BadgeWarn, TestID: "start-badge"},
					},
				},
				core.View{
					TestID: "badge-col",
					Style:  core.Style{Width: core.Pt(300)},
					Children: []core.Node{
						appBadge{Text: "Scope 1", Variant: ui.BadgeNeutral, TestID: "col-badge"},
					},
				},
			},
		}
	}

	appUI := nsgotest.Start(t, root, nsgotest.Size(400, 300),
		nsgotest.Idiom(core.IdiomDesktop),
		nsgotest.Environment(core.Environment{Locale: "en-US"}))

	centeredRow := appUI.WaitFor("id:centered-row", 2*time.Second)
	centeredBadge := appUI.WaitFor("id:centered-badge", 2*time.Second)
	if len(centeredBadge.Children) != 1 {
		t.Fatalf("centered-badge child count = %d, want 1", len(centeredBadge.Children))
	}
	centeredPill := centeredBadge.Children[0]
	rowBounds := centeredRow.Bounds()
	badgeBounds := centeredBadge.Bounds()
	pillBounds := centeredPill.Bounds()
	rowMidY := rowBounds.Origin.Y + rowBounds.Size.Height/2
	badgeMidY := badgeBounds.Origin.Y + badgeBounds.Size.Height/2
	pillMidY := pillBounds.Origin.Y + pillBounds.Size.Height/2
	if diff := math.Abs(float64(badgeMidY - rowMidY)); diff > 1.0 {
		t.Errorf("centered-badge midY = %.2f, row midY = %.2f (diff %.2f > 1.0)", badgeMidY, rowMidY, diff)
	}
	if diff := math.Abs(float64(pillMidY - rowMidY)); diff > 1.0 {
		t.Errorf("centered-badge pill midY = %.2f, row midY = %.2f (diff %.2f > 1.0)", pillMidY, rowMidY, diff)
	}

	startRow := appUI.WaitFor("id:start-row", 2*time.Second)
	startBadge := appUI.WaitFor("id:start-badge", 2*time.Second)
	if len(startBadge.Children) != 1 {
		t.Fatalf("start-badge child count = %d, want 1", len(startBadge.Children))
	}
	startPill := startBadge.Children[0]
	if diff := math.Abs(float64(startPill.Bounds().Origin.Y - startRow.Bounds().Origin.Y)); diff > 1.0 {
		t.Errorf("start-badge pill Y = %.2f, start-row Y = %.2f (diff %.2f > 1.0)",
			startPill.Bounds().Origin.Y, startRow.Bounds().Origin.Y, diff)
	}

	colBadge := appUI.WaitFor("id:col-badge", 2*time.Second)
	if len(colBadge.Children) != 1 {
		t.Fatalf("col-badge child count = %d, want 1", len(colBadge.Children))
	}
	colPill := colBadge.Children[0]
	if w := colPill.Bounds().Size.Width; w >= 150 {
		t.Errorf("col-badge pill width = %.2f, want < 150 (shrink-wrapped inside 300 pt column)", w)
	}
}

// TestSidebarOverdueBadgeAligned proves the sidebar overdue disclosure badge
// sits vertically centered inside its 30 pt navigation row rather than pinned
// to the top edge.
func TestSidebarOverdueBadgeAligned(t *testing.T) {
	dbPath := fixtureDB(t)
	t.Setenv("CARBONINK_TEST_DB", dbPath)
	ctx := context.Background()

	seed, err := store.Open(ctx, dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer seed.Close()

	overdueSupplier, err := seed.CreateSupplier(ctx, "Overdue Supplier", "", "late@example.com")
	if err != nil {
		t.Fatal(err)
	}
	service := &inbound.Service{Store: seed}
	overdueID, _, err := service.CreateDraft(ctx, inbound.CreateRequest{
		SupplierID: overdueSupplier.ID, ReportingYear: 2025,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := service.ExportBlank(ctx, overdueID); err != nil {
		t.Fatal(err)
	}
	yesterday := time.Now().AddDate(0, 0, -1).Format("2006-01-02")
	if _, err := seed.DB().ExecContext(ctx,
		`UPDATE questionnaire SET due_date = ? WHERE id = ?`, yesterday, overdueID); err != nil {
		t.Fatal(err)
	}
	if err := seed.Close(); err != nil {
		t.Fatal(err)
	}

	appUI := nsgotest.Start(t, Root, nsgotest.Size(1280, 820),
		nsgotest.Environment(core.Environment{Locale: "en-US"}))

	row := appUI.WaitFor("id:nav:supplier-disclosures", 5*time.Second)
	badge := appUI.WaitFor("id:nav-badge:supplier-disclosures", 5*time.Second)
	if len(badge.Children) != 1 {
		t.Fatalf("nav-badge child count = %d, want 1", len(badge.Children))
	}
	pill := badge.Children[0]

	rowBounds := row.Bounds()
	badgeBounds := badge.Bounds()
	pillBounds := pill.Bounds()

	rowMidY := rowBounds.Origin.Y + rowBounds.Size.Height/2
	badgeMidY := badgeBounds.Origin.Y + badgeBounds.Size.Height/2
	pillMidY := pillBounds.Origin.Y + pillBounds.Size.Height/2

	if diff := math.Abs(float64(badgeMidY - rowMidY)); diff > 1.0 {
		t.Errorf("nav-badge midY = %.2f, nav row midY = %.2f (diff %.2f > 1.0)", badgeMidY, rowMidY, diff)
	}
	if diff := math.Abs(float64(pillMidY - rowMidY)); diff > 1.0 {
		t.Errorf("nav-badge pill midY = %.2f, nav row midY = %.2f (diff %.2f > 1.0)", pillMidY, rowMidY, diff)
	}
	if pillBounds.Origin.Y <= rowBounds.Origin.Y+1.0 {
		t.Errorf("nav-badge pill Y = %.2f, want > nav row Y + 1.0 (%.2f) so it is not top-pinned",
			pillBounds.Origin.Y, rowBounds.Origin.Y+1.0)
	}
}
