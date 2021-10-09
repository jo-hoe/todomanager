package emoji

import (
	"testing"
)

// MockStrategy adds emoji to text
type MockStrategy struct{}

func (mock *MockStrategy) Emojify(input string, stringMap map[string][]string) (output string, insertedEmojis int) {
	return input + "mock", 0
}

func createEmojifier() (service *Emojifier) {
	emojiMap := make(map[string][]string)
	heartEmojis := []string{"❤", "♥"}
	letterEmoji := []string{"Ⓜ️"}
	candleEmoji := []string{"🕯️"}
	emojiMap["heart"] = heartEmojis
	emojiMap["M"] = letterEmoji
	emojiMap["candle"] = candleEmoji

	service = NewEmojifier(emojiMap, &MockStrategy{})
	return service
}

func TestNewEmojifier(t *testing.T) {
	service := createEmojifier()

	if service == nil {
		t.Errorf("Could not create service")
	}
}

func TestEmojifier_HasEmoji(t *testing.T) {
	service := createEmojifier()

	test := "❤hello"
	if !service.HasEmoji(test) {
		t.Errorf("Did not find emoji in: " + test)
	}

	test = "hello ❤"
	if !service.HasEmoji(test) {
		t.Errorf("Did not find emoji in: " + test)
	}

	test = "🕯️"
	if !service.HasEmoji(test) {
		t.Errorf("Did not find emoji in: " + test)
	}

	test = "Ⓜ️ test the M"
	if !service.HasEmoji(test) {
		t.Errorf("Did not find emoji in: " + test)
	}

	test = "hello"
	if service.HasEmoji(test) {
		t.Errorf("Did find emoji in: " + test)
	}
}

func TestEmojifier_Emojify(t *testing.T) {
	service := createEmojifier()

	input := "heart"
	output, _ := service.Emojify(input)
	if output == input {
		t.Errorf("emoji was not inserted for 'heart'")
	}

	input = "Heart"
	output, _ = service.Emojify(input)
	if output == input {
		t.Errorf("emoji was not inserted for 'Heart'")
	}

	input = "heart"
	output, _ = service.Emojify(input + "y")
	if output == input {
		t.Errorf("emoji was insert but should not have been")
	}

	input = "❤ heart"
	output, _ = service.Emojify(input)
	if output == input {
		t.Errorf("no additional emoji has been inserted")
	}
}

func TestEmojifier_getStringMap(t *testing.T) {
	service := createEmojifier()

	stringMap := service.getStringMap()
	if stringMap == nil {
		t.Errorf("string map was not generated")
	}
	if _, contains := stringMap["❤"]; !contains {
		t.Errorf("string does not contain 'heart'")
		if stringMap["❤"] != "heart" {
			t.Errorf("'❤' is mapped to '" + stringMap["❤"] + "'")
		}
	}
	if _, contains := stringMap["♥"]; !contains {
		t.Errorf("string does not contain '♥'")
		if stringMap["♥"] != "love" {
			t.Errorf("'♥' is mapped to '" + stringMap["♥"] + "'")
		}
	}
}

func TestEmojifier_NewDefaultEmojifier(t *testing.T) {
	emojifier := NewDefaultEmojifier(&MockStrategy{})

	if len(emojifier.emojiMap) < 2 {
		t.Errorf("expected to find more than 2 items but found %d", len(emojifier.emojiMap))
	}
}

func TestEmojifier_NewDefaultEmojifier_StringMap(t *testing.T) {
	emojifier := NewDefaultEmojifier(&MockStrategy{})

	if len(emojifier.getStringMap()) < 2 {
		t.Errorf("expected to find more than 2 items but found %d", len(emojifier.emojiMap))
	}
}
