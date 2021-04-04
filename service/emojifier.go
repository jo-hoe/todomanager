package service

import (
	"../service/emojistrategy"
)

// Emojifier adds emoji to text
type Emojifier struct {
	emojiMap map[string][]string
	strategy emojistrategy.EmojifyStrategy
}

// NewEmojifier initializes Emojifier
func NewEmojifier(emojiMap map[string][]string, strategy emojistrategy.EmojifyStrategy) *Emojifier {
	return &Emojifier{
		emojiMap: emojiMap,
		strategy: strategy,
	}
}

// HasEmoji returns true if text contains an emoji, false otherwise
func (emojifier *Emojifier) HasEmoji(text string) bool {
	for _, char := range text {
		if _, contains := emojifier.emojiMap[string(char)]; contains {
			return true
		}
	}
	return false
}

// Emojify insert an emoji if text not already containing one
func (emojifier *Emojifier) Emojify(text string) string {
	if !emojifier.HasEmoji(text) {
		return emojifier.strategy.Emojify(text)
	}
	return text
}
