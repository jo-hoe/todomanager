package emojistrategy

import "strings"

// BeforeText adds emoji before whole text
type BeforeText struct{}

func (strategy *BeforeText) Emojify(input string, stringMap map[string][]string) (output string, insertedEmojis int) {
	insertedEmojis = 0
	// tokenize string
	words := strings.Fields(input)

	var stringBuilder strings.Builder
	for _, word := range words {
		if value, contains := stringMap[strings.ToLower(word)]; contains {
			// inset the first found value (random could be considered as well)
			stringBuilder.WriteString(value[0])
			insertedEmojis++
		}
	}

	// only add whitespace emoji was added
	if stringBuilder.Len() > 0 {
		stringBuilder.WriteString(" ")
	}
	stringBuilder.WriteString(input)
	return stringBuilder.String(), insertedEmojis
}
