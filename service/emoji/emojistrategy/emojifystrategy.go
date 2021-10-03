package emojistrategy

// Emojifier adds emoji to text
type EmojifyStrategy interface {
	Emojify(input string, stringMap map[string][]string) (output string)
}
