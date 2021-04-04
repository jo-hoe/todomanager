package emojistrategy

// Emojifier adds emoji to text
type EmojifyStrategy interface {
	Emojify(input string) (output string)
}
