package workbench

import (
	"strings"
	"unicode/utf8"

	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/text"
)

// The composer recalls prompts the user sent, like a terminal recalls commands:
// Up walks from the most recent prompt backwards, Down walks forwards and
// restores the draft that was on screen when recall began.
const aiPromptHistoryLimit = 100

func (ai *aiState) rememberPrompt(question string) {
	question = strings.TrimSpace(question)
	if question == "" {
		return
	}
	if len(ai.promptHistory) > 0 && ai.promptHistory[0] == question {
		return
	}
	ai.promptHistory = append([]string{question}, ai.promptHistory...)
	if len(ai.promptHistory) > aiPromptHistoryLimit {
		ai.promptHistory = ai.promptHistory[:aiPromptHistoryLimit]
	}
}

func (state *State) dropPromptHistoryRecall() {
	ai := &state.ai
	ai.historyActive = false
	ai.historyIndex = 0
	ai.historyDraft = ""
}

func (ai *aiState) setPromptHistoryText(value string) {
	ai.input = text.Editor{}
	ai.input.Insert(value)
}

// aiPromptHistoryKey handles Up and Down in the composer. It returns false when
// the key belongs to the normal multi-line caret movement instead.
func (state *State) aiPromptHistoryKey(event gfx.KeyEvent) bool {
	ai := &state.ai
	if event.Key != gfx.KeyUp && event.Key != gfx.KeyDown {
		if ai.historyActive {
			state.dropPromptHistoryRecall()
		}
		return false
	}
	if event.Release || event.Modifiers != 0 {
		return false
	}
	if !ai.historyActive {
		if event.Key != gfx.KeyUp || len(ai.promptHistory) == 0 {
			return false
		}
		// A multi-line draft still uses Up to move between its lines; recall
		// takes over only on the first line.
		value := ai.input.String()
		caret := ai.input.Caret()
		if caret > utf8.RuneCountInString(value) {
			caret = utf8.RuneCountInString(value)
		}
		if strings.Contains(string([]rune(value)[:caret]), "\n") {
			return false
		}
		ai.historyDraft = value
		ai.historyActive = true
		ai.historyIndex = 0
		ai.setPromptHistoryText(ai.promptHistory[0])
		return true
	}
	if event.Key == gfx.KeyUp {
		if ai.historyIndex+1 < len(ai.promptHistory) {
			ai.historyIndex++
		}
		ai.setPromptHistoryText(ai.promptHistory[ai.historyIndex])
		return true
	}
	if ai.historyIndex > 0 {
		ai.historyIndex--
		ai.setPromptHistoryText(ai.promptHistory[ai.historyIndex])
		return true
	}
	ai.setPromptHistoryText(ai.historyDraft)
	state.dropPromptHistoryRecall()
	return true
}
