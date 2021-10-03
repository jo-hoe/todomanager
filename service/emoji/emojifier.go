package emoji

import (
	"github.com/jo-hoe/todomanager/service/emoji/emojistrategy"
)

// Emojifier adds emoji to text
type Emojifier struct {
	emojiMap  map[string][]string
	stringMap map[string]string
	strategy  emojistrategy.EmojifyStrategy
}

// NewEmojifier initializes Emojifier
func NewEmojifier(emojiMap map[string][]string, strategy emojistrategy.EmojifyStrategy) *Emojifier {
	return &Emojifier{
		emojiMap:  emojiMap,
		strategy:  strategy,
		stringMap: nil,
	}
}

// HasEmoji returns true if text contains an emoji, false otherwise
func (emojifier *Emojifier) hasEmoji(text string) bool {
	for _, char := range text {
		if _, contains := emojifier.emojiMap[string(char)]; contains {
			return true
		}
	}
	return false
}

// Emojify insert an emoji if text not already containing one
func (emojifier *Emojifier) Emojify(text string) string {
	if !emojifier.hasEmoji(text) {
		return emojifier.strategy.Emojify(text, emojifier.getStringMap())
	}
	return text
}

// getStringMap returns a map containing emojies for words.
// Key is the word, Vaule is the emoji
// This function initializes the map if it has not been build already.
func (emojifier *Emojifier) getStringMap() map[string]string {
	if emojifier.stringMap == nil {
		emojifier.stringMap = make(map[string]string)
		for key, values := range emojifier.emojiMap {
			for _, word := range values {
				if _, contains := emojifier.stringMap[word]; !contains {
					emojifier.stringMap[word] = key
				}
			}
		}
	}
	return emojifier.stringMap
}
