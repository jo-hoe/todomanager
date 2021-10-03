package emojistrategy

// Emojifier used to add emojis to text.
type EmojifyStrategy interface {
	// Analyses input text and creates an output text with emojis. insertedEmojis will return 
	// the number of inserted emoji
	Emojify(input string, stringMap map[string][]string) (output string, insertedEmojis int)
}
