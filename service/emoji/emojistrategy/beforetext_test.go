package emojistrategy

import "testing"

func dummyStringMap() map[string][]string {
	result := make(map[string][]string)

	result["heart"] = []string{"❤", "🍅"}
	result["banana"] = []string{"🍌"}
	return result
}

func TestBeforeText_Emojify(t *testing.T) {
	type args struct {
		input     string
		stringMap map[string][]string
	}
	tests := []struct {
		name          string
		strategy      *BeforeText
		args          args
		output        string
		wasEmojiAdded int
	}{
		{
			name:     "empty case",
			strategy: &BeforeText{},
			args: args{
				input:     "",
				stringMap: dummyStringMap(),
			},
			output:        "",
			wasEmojiAdded: 0,
		}, {
			name:     "default case",
			strategy: &BeforeText{},
			args: args{
				input:     "my heart will go on",
				stringMap: dummyStringMap(),
			},
			output:        "❤ my heart will go on",
			wasEmojiAdded: 1,
		}, {
			name:     "case sensitiv case",
			strategy: &BeforeText{},
			args: args{
				input:     "my Heart will go on",
				stringMap: dummyStringMap(),
			},
			output:        "❤ my Heart will go on",
			wasEmojiAdded: 1,
		}, {
			name:     "two findings",
			strategy: &BeforeText{},
			args: args{
				input:     "my heart in banana",
				stringMap: dummyStringMap(),
			},
			output:        "❤🍌 my heart in banana",
			wasEmojiAdded: 2,
		}, {
			name:     "duplicate findings",
			strategy: &BeforeText{},
			args: args{
				input:     "heart my heart",
				stringMap: dummyStringMap(),
			},
			output:        "❤❤ heart my heart",
			wasEmojiAdded: 2,
		}, {
			name:     "not matches",
			strategy: &BeforeText{},
			args: args{
				input:     "Kroxldyphivc is hard to spell",
				stringMap: dummyStringMap(),
			},
			output:        "Kroxldyphivc is hard to spell",
			wasEmojiAdded: 0,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, got1 := tt.strategy.Emojify(tt.args.input, tt.args.stringMap)
			if got != tt.output {
				t.Errorf("BeforeText.Emojify() got = %v, want %v", got, tt.output)
			}
			if got1 != tt.wasEmojiAdded {
				t.Errorf("BeforeText.Emojify() got1 = %v, want %v", got1, tt.wasEmojiAdded)
			}
		})
	}
}
