package service

import (
	"testing"
)

// MockStrategy adds emoji to text
type MockStrategy struct{}

func (mock *MockStrategy) Emojify(input string) (output string) {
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
	if !service.HasEmoji(test) {
		t.Errorf("Did not find emoji in: " + test)
	}

	test = "hello ❤"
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
