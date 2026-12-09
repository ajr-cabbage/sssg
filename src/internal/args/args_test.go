package args

import (
	"slices"
	"testing"
)

func TestBoolParse(t *testing.T) {
	type testCase struct {
		name           string
		testArgs       []string
		positionalArgs []string
		value          bool
		errNotNil      bool
	}
	tests := []testCase{
		{"empty args", []string{}, []string{}, false, false},
		{"true bool", []string{"--verbose"}, []string{}, true, false},
		{"true explicit", []string{"--verbose=true"}, []string{}, true, false},
		{"false bool", []string{"--verbose=false"}, []string{}, false, false},
		{"true with args", []string{"first", "--verbose", "second"}, []string{"first", "second"}, true, false},
		{"false default args", []string{"first", "second"}, []string{"first", "second"}, false, false},
		{"bad flag", []string{"--no-good"}, []string{}, false, true},
		{"bad value", []string{"--verbose=8"}, []string{}, false, true},
		{"empty flag", []string{"--"}, []string{}, false, true},
		{"bad flag", []string{"--no-good"}, []string{}, false, true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			parser := NewParser()
			parser.Bool("verbose", false)
			args, err := parser.Parse(test.testArgs)
			if slices.Compare(args, test.positionalArgs) != 0 && len(args) != 0 {
				t.Errorf("Got %v, want %v", args, test.positionalArgs)
			}
			if val, _ := parser.GetValue("verbose"); val != test.value {
				t.Errorf("Flag value: %v, Expected: %v", val, test.value)
			}
			if (err != nil) != test.errNotNil {
				t.Errorf("Error state: %t, Expected: %t", (err != nil), test.errNotNil)
			}
		})
	}

}
