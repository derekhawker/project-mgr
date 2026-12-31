package ui

import (
	"fmt"
	"testing"

	"github.com/go-gui-org/go-gui/gui"
)

func secondSidebarTestWindow(t *testing.T, state *appState, width int) *gui.Window {
	t.Helper()
	w := gui.NewTestWindow(t, gui.WindowCfg{
		State: state, Width: width, Height: 720,
		OnInit: func(w *gui.Window) { w.SetView(ticketView) },
	})
	w.SetSvgParser(featureSVGParser{})
	w.TestRender(nil)
	return w
}

func secondSidebarTestNode(t *testing.T, layout *gui.Layout, w *gui.Window, id string) *gui.Layout {
	t.Helper()
	ids := w.ResolveID(id)
	if len(ids) == 0 {
		t.Fatalf("%s missing: %v", id, w.EffectiveIDs())
	}
	node, ok := layout.FindByID(ids[0])
	if !ok || node == nil || node.Shape == nil {
		t.Fatalf("%s layout missing", id)
	}
	return node
}

func TestSharedSecondSidebarGeometryAcrossDestinations(t *testing.T) {
	for _, width := range []int{1100, 760} {
		t.Run(fmt.Sprintf("width_%d", width), func(t *testing.T) {
			state := navigationTestState(t)
			w := secondSidebarTestWindow(t, state, width)
			layout := w.TestRender(nil)
			rail := secondSidebarTestNode(t, layout, w, "app-navigation-rail")
			railRight := rail.Shape.X + rail.Shape.Width

			// Capture the shared frame from the Tickets destination.
			ticketsSidebar := secondSidebarTestNode(t, layout, w, "ticket-sidebar")
			sharedX := ticketsSidebar.Shape.X
			sharedBottom := ticketsSidebar.Shape.Y + ticketsSidebar.Shape.Height
			ticketsContent := secondSidebarTestNode(t, layout, w, "recent-tickets-page")
			sharedRight := ticketsContent.Shape.X + ticketsContent.Shape.Width
			expectedLeft := railRight + secondSidebarInset
			if sharedX < expectedLeft-0.5 || sharedX > expectedLeft+4.5 {
				t.Fatalf("width %d shared sidebar x=%.1f, want near rail right + %.0f (%.1f)",
					width, sharedX, secondSidebarInset, expectedLeft)
			}
			if sharedRight > float32(width)-secondSidebarInset+0.5 ||
				sharedRight < float32(width)-secondSidebarInset-4.5 {
				t.Fatalf("width %d shared content right=%.1f, want near window right - %.0f",
					width, sharedRight, secondSidebarInset)
			}
			if sharedBottom > float32(720)-secondSidebarInset+0.5 ||
				sharedBottom < float32(720)-secondSidebarInset-4.5 {
				t.Fatalf("width %d shared bottom=%.1f, want near window bottom - %.0f",
					width, sharedBottom, secondSidebarInset)
			}

			checkSurface := func(id string, fixedWidth bool, fill gui.Color, requireBottom bool) *gui.Layout {
				t.Helper()
				node := secondSidebarTestNode(t, layout, w, id)
				shape := node.Shape
				if shape.X < sharedX-0.5 || shape.X > sharedX+0.5 {
					t.Fatalf("width %d %s x=%.1f, want shared left %.1f", width, id, shape.X, sharedX)
				}
				if fixedWidth && (shape.Width < secondSidebarWidth-0.5 || shape.Width > secondSidebarWidth+0.5) {
					t.Fatalf("width %d %s width=%.1f, want %.1f", width, id, shape.Width, secondSidebarWidth)
				}
				if shape.Padding.Left != 0 || shape.Padding.Right != 0 ||
					shape.Padding.Top != 0 || shape.Padding.Bottom != 0 {
					t.Fatalf("width %d %s padding=%+v, want zero outer padding on full-bleed pane", width, id, shape.Padding)
				}
				if requireBottom {
					if got := shape.Y + shape.Height; got < sharedBottom-0.5 || got > sharedBottom+0.5 {
						t.Fatalf("width %d %s bottom=%.1f, want shared bottom %.1f", width, id, got, sharedBottom)
					}
				}
				wantBorder := torOSDivider
				if fill.Eq(torOSSidebar) || fill.Eq(torOSSidebarSeam) {
					wantBorder = torOSSidebarSeam
				}
				if shape.SizeBorder != torOSDividerWidth || !shape.ColorBorder.Eq(wantBorder) || shape.Radius > 2.01 {
					t.Fatalf("width %d %s should carry the framed 2px border %+v with capped radius: width=%g border=%+v radius=%.1f",
						width, id, wantBorder, shape.SizeBorder, shape.ColorBorder, shape.Radius)
				}
				if !shape.Color.Eq(fill) {
					t.Fatalf("width %d %s fill=%+v, want %+v", width, id, shape.Color, fill)
				}
				if shape.X < 0 || shape.X+shape.Width > float32(width)+0.5 {
					t.Fatalf("width %d %s overflows window horizontally: x=%.1f right=%.1f",
						width, id, shape.X, shape.X+shape.Width)
				}
				return node
			}
			checkColumn := func(id string, fill gui.Color) *gui.Layout {
				t.Helper()
				node := secondSidebarTestNode(t, layout, w, id)
				shape := node.Shape
				if shape.X < sharedX-0.5 || shape.X > sharedX+0.5 {
					t.Fatalf("width %d %s x=%.1f, want shared left %.1f", width, id, shape.X, sharedX)
				}
				if shape.Width < secondSidebarWidth-0.5 || shape.Width > secondSidebarWidth+0.5 {
					t.Fatalf("width %d %s width=%.1f, want %.1f", width, id, shape.Width, secondSidebarWidth)
				}
				if shape.Padding.Left != 0 || shape.Padding.Right != 0 || shape.Padding.Top != 0 || shape.Padding.Bottom != 0 {
					t.Fatalf("width %d %s padding=%+v, want no extra outer inset", width, id, shape.Padding)
				}
				if got := shape.Y + shape.Height; got < sharedBottom-0.5 || got > sharedBottom+0.5 {
					t.Fatalf("width %d %s bottom=%.1f, want shared bottom %.1f", width, id, got, sharedBottom)
				}
				if shape.ColorBorder.A != 0 || shape.Radius > 2.01 {
					t.Fatalf("width %d %s should be borderless with capped radius: border=%+v radius=%.1f",
						width, id, shape.ColorBorder, shape.Radius)
				}
				if !shape.Color.Eq(fill) {
					t.Fatalf("width %d %s fill=%+v, want %+v", width, id, shape.Color, fill)
				}
				return node
			}
			checkContent := func(id string, sidebar *gui.Layout) {
				t.Helper()
				node := secondSidebarTestNode(t, layout, w, id)
				shape := node.Shape
				wantX := sidebar.Shape.X + sidebar.Shape.Width + secondSidebarGap
				if shape.X < wantX-0.5 || shape.X > wantX+0.5 {
					t.Fatalf("width %d %s x=%.1f, want sidebar right + gap %.1f", width, id, shape.X, wantX)
				}
				if got := shape.X + shape.Width; got < sharedRight-0.5 || got > sharedRight+0.5 {
					t.Fatalf("width %d %s right=%.1f, want shared right %.1f", width, id, got, sharedRight)
				}
				if got := shape.Y + shape.Height; got < sharedBottom-0.5 || got > sharedBottom+0.5 {
					t.Fatalf("width %d %s bottom=%.1f, want shared bottom %.1f", width, id, got, sharedBottom)
				}
				if shape.Width <= 0 {
					t.Fatalf("width %d %s collapsed at narrow width", width, id)
				}
			}

			// Default Tickets destination with the full ticket sidebar: the
			// outer darker-grey seam column has no extra inset, so its stacked
			// full-bleed pane wrappers share the exact pane edges and scrollable
			// content insets of other second sidebars.
			ticketsColumn := checkColumn("ticket-sidebar", torOSSidebarSeam)
			checkContent("recent-tickets-page", ticketsColumn)
			quickPanel := checkSurface("quick-requests-rail", true, torOSSidebar, false)
			ticketsPanel := checkSurface("ticket-sidebar-tickets", true, torOSSidebar, true)
			if quickPanel.Shape.X != ticketsColumn.Shape.X || ticketsPanel.Shape.X != ticketsColumn.Shape.X {
				t.Fatalf("width %d stacked ticket panels should align flush with the sidebar column", width)
			}
			if quickPanel.Shape.Width != ticketsColumn.Shape.Width || ticketsPanel.Shape.Width != ticketsColumn.Shape.Width {
				t.Fatalf("width %d stacked ticket panels should span the full sidebar column width", width)
			}
			ticketContent := secondSidebarTestNode(t, layout, w, "recent-tickets")
			ticketContentLeft := ticketContent.Shape.X

			// Workspaces destination uses the same outer frame and single-pane
			// panel treatment, filling the space beside the rail.
			state.showWorkspaces = true
			state.showTicketsDestination = false
			layout = w.TestRender(nil)
			workspaces := checkSurface("workspaces-page", false, torOSPage, true)
			if got := workspaces.Shape.X + workspaces.Shape.Width; got < sharedRight-0.5 || got > sharedRight+0.5 {
				t.Fatalf("width %d workspaces page right=%.1f, want shared right %.1f", width, got, sharedRight)
			}
			if workspaces.Shape.Width <= secondSidebarWidth {
				t.Fatalf("width %d workspaces single pane should fill available width: %.1f", width, workspaces.Shape.Width)
			}

			// Pull Requests destination uses the same fixed sidebar and gap,
			// and its content starts at the same inset as the Tickets panels.
			state.showWorkspaces = false
			state.showPullRequests = true
			layout = w.TestRender(nil)
			prSidebar := checkSurface("pr-workspace-pane", true, torOSSidebar, true)
			checkContent("pr-list-pane", prSidebar)
			prList := secondSidebarTestNode(t, layout, w, "pr-workspace-list")
			if ticketContentLeft != prList.Shape.X {
				t.Fatalf("width %d ticket sidebar content x=%.1f, want Pull Requests pane content x=%.1f",
					width, ticketContentLeft, prList.Shape.X)
			}

			state.showPullRequests = false
		})
	}
}
