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

func TestPersistentTicketSidebarGeometryAcrossDestinations(t *testing.T) {
	for _, width := range []int{1100, 760} {
		t.Run(fmt.Sprintf("width_%d", width), func(t *testing.T) {
			state := navigationTestState(t)
			state.quickRequests.loaded = true
			state.repositoryState.loaded = true
			w := secondSidebarTestWindow(t, state, width)
			layout := w.TestRender(nil)

			ticketsSidebar := secondSidebarTestNode(t, layout, w, "ticket-sidebar")
			if ticketsSidebar.Shape.X < 0 || ticketsSidebar.Shape.X > 1.5 {
				t.Fatalf("width %d ticket sidebar x=%.1f, want left edge of the window", width, ticketsSidebar.Shape.X)
			}
			if ticketsSidebar.Shape.Width != secondSidebarWidth {
				t.Fatalf("width %d ticket sidebar width=%.1f, want %.1f", width, ticketsSidebar.Shape.Width, secondSidebarWidth)
			}
			sharedRight := ticketsSidebar.Shape.X + ticketsSidebar.Shape.Width + secondSidebarGap
			sharedBottom := ticketsSidebar.Shape.Y + ticketsSidebar.Shape.Height
			if padding := ticketsSidebar.Shape.Padding; padding.Top != 0 || padding.Right != 0 ||
				padding.Bottom != 0 || padding.Left != 0 {
				t.Fatalf("width %d ticket sidebar outer padding=%+v, want zero", width, padding)
			}
			checkPane := func(id string) *gui.Layout {
				t.Helper()
				node := secondSidebarTestNode(t, layout, w, id)
				shape := node.Shape
				if shape.X != ticketsSidebar.Shape.X || shape.Width != secondSidebarWidth {
					t.Fatalf("width %d %s x=%.1f width=%.1f, want flush sidebar column x=%.1f width=%.1f",
						width, id, shape.X, shape.Width, ticketsSidebar.Shape.X, secondSidebarWidth)
				}
				if shape.Padding.Left != 0 || shape.Padding.Right != 0 ||
					shape.Padding.Top != 0 || shape.Padding.Bottom != 0 {
					t.Fatalf("width %d %s padding=%+v, want zero outer padding", width, id, shape.Padding)
				}
				return node
			}

			top := checkPane("ticket-sidebar-top")
			middle := checkPane("ticket-sidebar-tickets")
			bottom := checkPane("ticket-sidebar-destinations")
			if top.Shape.Y+top.Shape.Height >= middle.Shape.Y {
				t.Fatalf("width %d top pane bottom=%.1f should precede middle y=%.1f",
					width, top.Shape.Y+top.Shape.Height, middle.Shape.Y)
			}
			if middle.Shape.Y+middle.Shape.Height >= bottom.Shape.Y {
				t.Fatalf("width %d middle pane bottom=%.1f should precede destinations y=%.1f",
					width, middle.Shape.Y+middle.Shape.Height, bottom.Shape.Y)
			}
			if got := bottom.Shape.Y + bottom.Shape.Height; got < sharedBottom-0.5 || got > sharedBottom+0.5 {
				t.Fatalf("width %d destinations bottom=%.1f, want shared bottom %.1f", width, got, sharedBottom)
			}
			if middle.Shape.Height <= 40 {
				t.Fatalf("width %d middle pane height=%.1f, want it to fill the sidebar height", width, middle.Shape.Height)
			}

			content := secondSidebarTestNode(t, layout, w, "recent-tickets-page")
			if content.Shape.X < sharedRight-0.5 || content.Shape.X > sharedRight+4.5 {
				t.Fatalf("width %d content x=%.1f, want sidebar right + small frame inset %.1f", width, content.Shape.X, sharedRight)
			}
			if got := content.Shape.X + content.Shape.Width; got < float32(width)-4.5 || got > float32(width)+0.5 {
				t.Fatalf("width %d content right=%.1f, want near window width %d", width, got, width)
			}
			if got := content.Shape.Y + content.Shape.Height; got < float32(720)-4.5 || got > float32(720)+0.5 {
				t.Fatalf("width %d content bottom=%.1f, want near window height 720", width, got)
			}

			// QRs mode swaps the middle pane without stacking or resizing.
			state.sidebarMode = sidebarModeQrs
			layout = w.TestRender(nil)
			if len(w.ResolveID("ticket-sidebar-tickets")) != 0 {
				t.Fatalf("width %d QRs mode should hide the Tickets pane", width)
			}
			qrPane := checkPane("quick-requests-rail")
			if qrPane.Shape.Y <= top.Shape.Y+top.Shape.Height-0.5 || qrPane.Shape.Y+qrPane.Shape.Height >= bottom.Shape.Y+0.5 {
				t.Fatalf("width %d QR pane should fill between top and destinations: qr y=%.1f bottom=%.1f top bottom=%.1f dest y=%.1f",
					width, qrPane.Shape.Y, qrPane.Shape.Y+qrPane.Shape.Height, top.Shape.Y+top.Shape.Height, bottom.Shape.Y)
			}

			state.sidebarMode = sidebarModeTickets
			// Workspaces destination uses the shared single-pane treatment in
			// the right content column while the ticket sidebar stays fixed.
			state.showWorkspaces = true
			state.showTicketsDestination = false
			layout = w.TestRender(nil)
			workspaces := secondSidebarTestNode(t, layout, w, "workspaces-page")
			if workspaces.Shape.X < sharedRight-0.5 || workspaces.Shape.X > sharedRight+4.5 {
				t.Fatalf("width %d workspaces page x=%.1f, want near %.1f", width, workspaces.Shape.X, sharedRight)
			}
			if got := workspaces.Shape.X + workspaces.Shape.Width; got < float32(width)-4.5 || got > float32(width)+0.5 {
				t.Fatalf("width %d workspaces page right=%.1f, want near %d", width, got, width)
			}
			if workspaces.Shape.Width <= secondSidebarWidth {
				t.Fatalf("width %d workspaces single pane should fill remaining width: %.1f", width, workspaces.Shape.Width)
			}
			if got := workspaces.Shape.Y + workspaces.Shape.Height; got < float32(720)-4.5 || got > float32(720)+0.5 {
				t.Fatalf("width %d workspaces page bottom=%.1f, want near 720", width, got)
			}
			if !workspaces.Shape.Color.Eq(torOSPage) {
				t.Fatalf("width %d workspaces page fill=%+v, want %+v", width, workspaces.Shape.Color, torOSPage)
			}

			// Pull Requests tab keeps its own 280px browser sidebar inside the
			// right content column, beside the persistent ticket sidebar.
			state.showWorkspaces = true
			state.showPullRequests = true
			state.pullRequests.initialized = true
			state.pullRequests.scope = "recent"
			state.pullRequests.filters = defaultPullRequestFilters()
			state.pullRequests.authors = map[string]bool{}
			layout = w.TestRender(nil)
			prSidebar := secondSidebarTestNode(t, layout, w, "pr-workspace-pane")
			if prSidebar.Shape.Width != secondSidebarWidth {
				t.Fatalf("width %d PR sidebar width=%.1f, want %.1f", width, prSidebar.Shape.Width, secondSidebarWidth)
			}
			if prSidebar.Shape.X < sharedRight-0.5 || prSidebar.Shape.X > sharedRight+4.5 {
				t.Fatalf("width %d PR sidebar x=%.1f, want near content column start %.1f", width, prSidebar.Shape.X, sharedRight)
			}
			prList := secondSidebarTestNode(t, layout, w, "pr-list-pane")
			if prList.Shape.X < prSidebar.Shape.X+prSidebar.Shape.Width-0.5 {
				t.Fatalf("width %d PR list x=%.1f overlaps PR sidebar right=%.1f",
					width, prList.Shape.X, prSidebar.Shape.X+prSidebar.Shape.Width)
			}
			if got := prList.Shape.X + prList.Shape.Width; got < float32(width)-4.5 || got > float32(width)+0.5 {
				t.Fatalf("width %d PR list right=%.1f, want near %d", width, got, width)
			}
			if got := prList.Shape.Y + prList.Shape.Height; got < float32(720)-4.5 || got > float32(720)+0.5 {
				t.Fatalf("width %d PR list bottom=%.1f, want near 720", width, got)
			}
		})
	}
}
