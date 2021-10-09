package emoji

import (
	_ "embed"
	"encoding/json"
	"log"

	"github.com/jo-hoe/todomanager/service/emoji/emojistrategy"
	"github.com/rivo/uniseg"
)

//go:embed emojisource.json
var emojisource string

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

// NewEmojifier initializes Emojifier
func NewDefaultEmojifier(strategy emojistrategy.EmojifyStrategy) *Emojifier {
	return &Emojifier{
		emojiMap:  createMapFromLocalFile(),
		strategy:  strategy,
		stringMap: nil,
	}
}

// HasEmoji returns true if text contains an emoji, false otherwise
func (emojifier *Emojifier) HasEmoji(text string) bool {
	graphemeIterator := uniseg.NewGraphemes(text)
	// looping over runes in string does not work since characters (emojis included may
	// contain more than one rune aka. codepoint. Refer to http://utf8everywhere.org/
	// for the whole story)
	for graphemeIterator.Next() {
		if _, contains := emojifier.getStringMap()[graphemeIterator.Str()]; contains {
			return true
		}
	}
	return false
}

// Emojify insert an emoji
func (emojifier *Emojifier) Emojify(text string) (output string, insertedEmojis int) {
	return emojifier.strategy.Emojify(text, emojifier.emojiMap)
}

// getStringMap returns a map containing words for emojis.
// Key is the emoji, Vaule is the word
// This function initializes the map if it has not been build already.
func (emojifier *Emojifier) getStringMap() map[string]string {
	if emojifier.stringMap == nil {
		emojifier.stringMap = make(map[string]string)
		for word, values := range emojifier.emojiMap {
			for _, emoji := range values {
				if _, contains := emojifier.stringMap[emoji]; !contains {
					emojifier.stringMap[emoji] = word
				}
			}
		}
	}
	return emojifier.stringMap
}

// creates an emoji hashmap from a local file
func createMapFromLocalFile() map[string][]string {
	// Declared an empty map interface
	var result map[string][]string

	// Unmarshal or Decode the JSON to the interface.
	err := json.Unmarshal([]byte(emojisource), &result)
	if err != nil {
		log.Fatalf("Could not convert emoji JSON %v", err)
	}

	return result
}
