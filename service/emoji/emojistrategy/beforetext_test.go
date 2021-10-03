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
		name     string
		strategy *BeforeText
		args     args
		want     string
	}{
		{
			name:     "empty case",
			strategy: &BeforeText{},
			args: args{
				input:     "",
				stringMap: dummyStringMap(),
			},
			want: "",
		}, {
			name:     "default case",
			strategy: &BeforeText{},
			args: args{
				input:     "my heart will go on",
				stringMap: dummyStringMap(),
			},
			want: "❤ my heart will go on",
		}, {
			name:     "case sensitiv case",
			strategy: &BeforeText{},
			args: args{
				input:     "my Heart will go on",
				stringMap: dummyStringMap(),
			},
			want: "❤ my Heart will go on",
		}, {
			name:     "two findings",
			strategy: &BeforeText{},
			args: args{
				input:     "my heart in banana",
				stringMap: dummyStringMap(),
			},
			want: "❤🍌 my heart in banana",
		}, {
			name:     "duplicate findings",
			strategy: &BeforeText{},
			args: args{
				input:     "heart my heart",
				stringMap: dummyStringMap(),
			},
			want: "❤❤ heart my heart",
		}, {
			name:     "not matches",
			strategy: &BeforeText{},
			args: args{
				input:     "Kroxldyphivc is hard to spell",
				stringMap: dummyStringMap(),
			},
			want: "Kroxldyphivc is hard to spell",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.strategy.Emojify(tt.args.input, tt.args.stringMap); got != tt.want {
				t.Errorf("BeforeText.Emojify() = %v, want %v", got, tt.want)
			}
		})
	}
}
