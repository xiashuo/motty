package workbench

import (
	"testing"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/headless"
)

// The assistant's title row is a tab strip: each new conversation gets its own
// tab, clicking a tab switches to that conversation, and closing a tab keeps
// the others intact.
func TestAITabStripCreatesSwitchesAndClosesTabs(t *testing.T) {
	state, _ := panelState(t, quietModel{})
	state.setAIPanelOpen(true)
	var invalidator app.Invalidator
	view, err := headless.Open(state.WindowConfig(app.Config{
		Title: "Motty", Width: 1400, Height: 900, Tree: Tree(),
		Paint: state.Paint, OnKey: state.Key, OnShortcut: state.Shortcut,
		OnPointer: state.Pointer, OnScroll: state.Scroll, OnResize: state.Resize,
		Invalidator: &invalidator,
	}), nil, headless.Options{Scale: 1})
	if err != nil {
		t.Fatal(err)
	}
	defer view.Close()
	if err := view.Rest(); err != nil {
		t.Fatal(err)
	}
	click := func(id gfx.ID) {
		t.Helper()
		hit, ok := detachedHitByID(view, id)
		if !ok || hit.Bounds.Width <= 0 || hit.Bounds.Height <= 0 {
			t.Fatalf("no laid-out control for %v", id)
		}
		if err := view.Click(hit.Bounds.X+hit.Bounds.Width/2, hit.Bounds.Y+hit.Bounds.Height/2); err != nil {
			t.Fatal(err)
		}
		if err := view.Rest(); err != nil {
			t.Fatal(err)
		}
	}
	first := state.ai.selected
	first.convTitle = "first chat"
	if _, ok := detachedHitByID(view, hitAITab.At(0)); !ok {
		t.Fatal("the assistant has no tab for its initial conversation")
	}
	click(hitAINew)
	if got := len(state.ai.aiTabs()); got != 2 {
		t.Fatalf("New made %d tabs, want 2", got)
	}
	second := state.ai.selected
	if second == first {
		t.Fatal("New did not select a fresh conversation")
	}
	second.convTitle = "second chat"
	click(hitAITab.At(0))
	if state.ai.selected != first {
		t.Fatal("clicking the first tab did not switch to the first conversation")
	}
	click(hitAITabClose.At(0))
	if got := state.ai.aiTabs(); len(got) != 1 || got[0] != second {
		t.Fatalf("closing the first tab left %d tabs, want only the second", len(got))
	}
	if state.ai.selected != second {
		t.Fatal("closing the active tab did not select the remaining one")
	}
	click(hitAITabClose.At(0))
	if got := len(state.ai.aiTabs()); got != 1 {
		t.Fatalf("closing the last tab left %d tabs, want one fresh tab", got)
	}
	if state.ai.selected == second {
		t.Fatal("closing the last tab did not start a fresh conversation")
	}
}
