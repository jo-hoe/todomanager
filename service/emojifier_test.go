package service

import (
	"testing"
)

// MockStrategy adds emoji to text
type MockStrategy struct{}

func (mock *MockStrategy) Emojify(input string, stringMap map[string]string) (output string) {
	return input + "mock"
}

func createEmojifier() (service *Emojifier) {
	emojis := []string{"heart", "love"}
	emojiMap := make(map[string][]string)
	emojiMap["❤"] = emojis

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
	if !service.hasEmoji(test) {
		t.Errorf("Did not find emoji in: " + test)
	}

	test = "hello ❤"
	if !service.hasEmoji(test) {
		t.Errorf("Did not find emoji in: " + test)
	}

	test = "hello"
	if service.hasEmoji(test) {
		t.Errorf("Did find emoji in: " + test)
	}
}

func TestEmojifier_Emojify(t *testing.T) {
	service := createEmojifier()

	input := "heart"
	output := service.Emojify(input)
	if output == input {
		t.Errorf("emoji was not inserted")
	}

	input = "heart"
	output = service.Emojify(input + "y")
	if output == input {
		t.Errorf("emoji was insert but should not have been")
	}

	input = "❤ heart"
	output = service.Emojify(input)
	if output != input {
		t.Errorf("another emoji was insert but should not have been")
	}
}

func TestEmojifier_getStringMap(t *testing.T) {
	service := createEmojifier()

	stringMap := service.getStringMap()
	if stringMap == nil {
		t.Errorf("string map was not generated")
	}
	if _, contains := stringMap["heart"]; !contains {
		t.Errorf("string does not contain 'heart'")
		if stringMap["heart"] != "❤" {
			t.Errorf("'heart' is mapped to '" + stringMap["heart"] + "'")
		}
	}
	if _, contains := stringMap["love"]; !contains {
		t.Errorf("string does not contain 'love'")
		if stringMap["love"] != "❤" {
			t.Errorf("'love' is mapped to '" + stringMap["love"] + "'")
		}
	}
}
