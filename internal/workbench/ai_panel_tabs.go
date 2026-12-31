package workbench

import (
	"slices"
	"strings"

	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
)

// The assistant's tab strip: every conversation the user opened is a tab, like
// the terminal tabs on the left. A new conversation adds a tab; closing one
// removes only that tab and its transcript stays reachable in history.
var (
	hitAITab      = tree.Sub(aiPanelHits, tree.Name("ai-tab"))
	hitAITabClose = tree.Sub(aiPanelHits, tree.Name("ai-tab-close"))
)

// aiTabs returns the open conversations, always including the selected one.
func (ai *aiState) aiTabs() []*aiConversation {
	if len(ai.tabs) == 0 && ai.selected != nil {
		ai.tabs = []*aiConversation{ai.selected}
	}
	return ai.tabs
}

// aiOpenTab makes c visible in the strip and selects it.
func (state *State) aiOpenTab(c *aiConversation) {
	if c == nil {
		return
	}
	ai := &state.ai
	if !slices.Contains(ai.tabs, c) {
		ai.tabs = append(ai.tabs, c)
	}
	state.aiSwitchConversation(c)
}

func (state *State) aiSelectTab(index int) {
	tabs := state.ai.aiTabs()
	if index < 0 || index >= len(tabs) {
		return
	}
	state.aiSwitchConversation(tabs[index])
}

// aiCloseTab removes one tab. Closing the selected tab selects its neighbour,
// or starts a fresh empty conversation when no tabs remain.
func (state *State) aiCloseTab(c *aiConversation) {
	ai := &state.ai
	index := slices.Index(ai.tabs, c)
	if index < 0 {
		return
	}
	ai.tabs = slices.Delete(ai.tabs, index, index+1)
	if c != ai.selected {
		return
	}
	if len(ai.tabs) == 0 {
		state.aiNewConversation()
		return
	}
	next := ai.tabs[min(index, len(ai.tabs)-1)]
	state.aiSwitchConversation(next)
}

func (ai *aiState) isAITab(c *aiConversation) bool {
	return c != nil && slices.Contains(ai.tabs, c)
}

// aiTabTitle names a tab after its conversation, its draft when it has no
// transcript yet, or the new-conversation label when it is empty.
func (state *State) aiTabTitle(c *aiConversation) string {
	if c == nil {
		return ""
	}
	if title := strings.TrimSpace(c.convTitle); title != "" {
		return title
	}
	if title := strings.TrimSpace(strings.SplitN(c.input.String(), "\n", 2)[0]); title != "" {
		return title
	}
	return state.messages.AIPanel.NewConversation
}

// declareAITabStrip declares the tab list at the left of the assistant's title
// row, leaving the trailing room for the panel's icon buttons.
func (state *State) declareAITabStrip() {
	ai, pal, m := &state.ai, state.pal, state.messages.AIPanel
	var canvas *gfx.Canvas
	if ui.Canvas() != nil {
		canvas = ui.Canvas()
	}
	ui.Row().Grow(1).Shrink(1).Gap(3).Items(ui.Center).Children(func() {
		for index, c := range ai.aiTabs() {
			tabID, closeID := hitAITab.At(index), hitAITabClose.At(index)
			title := state.aiTabTitle(c)
			active := c == ai.selected
			hovered := canvas != nil && (canvas.Hovered() == tabID || canvas.Hovered() == closeID)
			foreground := pal.muted
			if active || hovered {
				foreground = pal.text
			}
			fill := pal.tab
			if hovered {
				fill = pal.tabHover
			}
			edge := pal.line
			if active {
				fill = tabFill(pal, pal.tab, "", true)
				edge = tabBorderColor(pal, "", true)
			}
			ui.Row().Height(24).Shrink(1).MinWidth(56).PadSides(6, 3, 6, 3).Items(ui.Center).
				Radius(radius.item).Border(1, edge).Background(fill).
				HitWith(tabID, title, gfx.HitOptions{Role: gfx.RoleTab, Selected: active}).Children(func() {
				if c.busy() {
					ui.Slot().Size(6, 6).Shrink(0).MarginSides(0, 4, 0, 0).Radius(3).Background(pal.accent)
				}
				ui.Text(title).FontSize(metrics.FontSizeS).Weight(gfx.WeightMedium).
					Color(foreground).LineHeight(18).Ellipsis().Grow(1).Basis(0)
				closeFill := gfx.Color{}
				if hovered && canvas != nil && canvas.Hovered() == closeID {
					closeFill = pal.line
					if active {
						closeFill = pal.tabCloseHot
					}
				}
				ui.Row().Size(18, 18).Shrink(0).Center().Radius(radius.item).Background(closeFill).
					HitWith(closeID, m.Close, gfx.HitOptions{Role: gfx.RoleButton, SkipFocus: true}).Children(func() {
					ui.Icon(lucideIcons[iconClose]).Size(12, 12).Color(foreground)
				})
			})
		}
	})
}

// aiPanelTabClick consumes a click on a tab or its close button during the
// title row's event-pass paint.
func (state *State) aiPanelTabClick(canvas *gfx.Canvas) bool {
	if canvas == nil {
		return false
	}
	for index, c := range state.ai.aiTabs() {
		if canvas.Clicked(hitAITabClose.At(index)) {
			state.after(func() { state.aiCloseTab(c) })
			return true
		}
		if canvas.Clicked(hitAITab.At(index)) {
			state.after(func() { state.aiSelectTab(index) })
			return true
		}
	}
	return false
}
