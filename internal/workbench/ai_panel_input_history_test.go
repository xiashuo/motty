package workbench

import (
	"testing"

	"github.com/vivaui/viva/gfx"
)

// Up in the composer recalls the prompts the user sent, most recent first;
// Down steps forward and restores the draft that was there before recall.
func TestAIComposerUpDownRecallsPromptHistory(t *testing.T) {
	state, _ := panelState(t, quietModel{})
	state.ai.rememberPrompt("first prompt")
	state.ai.rememberPrompt("second prompt")
	state.ai.rememberPrompt("second prompt") // consecutive duplicates collapse
	if got := len(state.ai.promptHistory); got != 2 {
		t.Fatalf("got %d history entries, want 2", got)
	}
	state.ai.input.Insert("live draft")
	key := func(k gfx.Key) {
		t.Helper()
		result, handled := state.aiPanelKeyGesture(gfx.KeyEvent{Target: hitAIInput, Key: k})
		if !handled || !result.Handled {
			t.Fatalf("key %v was not consumed by the composer", k)
		}
	}
	key(gfx.KeyUp)
	if got := state.ai.input.String(); got != "second prompt" {
		t.Fatalf("first Up gave %q, want the most recent prompt", got)
	}
	key(gfx.KeyUp)
	if got := state.ai.input.String(); got != "first prompt" {
		t.Fatalf("second Up gave %q, want the older prompt", got)
	}
	key(gfx.KeyUp)
	if got := state.ai.input.String(); got != "first prompt" {
		t.Fatalf("Up past the oldest gave %q, want it to stay", got)
	}
	key(gfx.KeyDown)
	if got := state.ai.input.String(); got != "second prompt" {
		t.Fatalf("Down gave %q, want the newer prompt", got)
	}
	key(gfx.KeyDown)
	if got := state.ai.input.String(); got != "live draft" {
		t.Fatalf("Down past the newest gave %q, want the original draft", got)
	}
	if state.ai.historyActive {
		t.Fatal("recall did not end when stepping back to the draft")
	}
}

// A multi-line draft keeps Up for moving between its lines until the caret is
// on the first line.
func TestAIComposerUpKeepsMultilineCaretMovement(t *testing.T) {
	state, _ := panelState(t, quietModel{})
	state.ai.rememberPrompt("an older prompt")
	state.ai.input.Insert("line one\nline two")
	if result, handled := state.aiPanelKeyGesture(gfx.KeyEvent{Target: hitAIInput, Key: gfx.KeyUp}); !handled || !result.Handled {
		t.Fatal("Up on the second line was not handled")
	}
	if state.ai.historyActive || state.ai.input.String() != "line one\nline two" {
		t.Fatal("Up on the second line should move the caret, not recall history")
	}
	state.ai.input.MoveTo(len([]rune("line one")), false)
	if result, handled := state.aiPanelKeyGesture(gfx.KeyEvent{Target: hitAIInput, Key: gfx.KeyUp}); !handled || !result.Handled {
		t.Fatal("Up on the first line was not handled")
	}
	if got := state.ai.input.String(); got != "an older prompt" {
		t.Fatalf("Up on the first line gave %q, want the recalled prompt", got)
	}
}
