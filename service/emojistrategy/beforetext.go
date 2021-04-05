package emojistrategy

import "strings"

// BeforeText adds emoji before whole text
type BeforeText struct{}

func (strategy *BeforeText) Emojify(input string, stringMap map[string]string) string {
	// tokenize string
	words := strings.Fields(input)

	var stringBuilder strings.Builder
	for _, word := range words {
		if value, contains := stringMap[word]; contains {
			stringBuilder.WriteString(value)
		}
	}

	// only add whitespace emoji was added
	if stringBuilder.Len() > 0 {
		stringBuilder.WriteString(" ")
	}
	stringBuilder.WriteString(input)
	return stringBuilder.String()
}
