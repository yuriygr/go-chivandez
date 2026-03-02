package chatbot

import (
	"testing"
)

func TestIsCommand(t *testing.T) {
	tests := []struct {
		username string
		text     string
		want     bool
	}{
		{"chivandez", "@chivandez погода", true},
		{"chivandez", "@chivandez  погода сегодня", true},
		{"chivandez", "@chivandezпогода", true},
		{"chivandez", "@chivandez", false},
		{"chivandez", "@chivandez!", false},
		{"chivandez", "привет @chivandez погода", false},
		{"chivandez", "@chivandez123", false},
		{"chivandez", "@chivandez ", false},
		{"chivandez", "@chivandez   ", false},
	}

	for _, tt := range tests {
		t.Run(tt.text, func(t *testing.T) {
			if got := IsCommand(tt.username, tt.text); got != tt.want {
				t.Errorf("IsCommand(%q, %q) = %v, want %v", tt.username, tt.text, got, tt.want)
			}
		})
	}
}

func TestNewCommandFromMessage(t *testing.T) {
	tests := []struct {
		name     string
		username string
		text     string
		wantCmd  string
		wantArgs []string
		wantErr  bool
	}{
		{
			"простая команда",
			"chivandez", "@chivandez погода",
			"погода", []string{}, false,
		},
		{
			"команда с аргументами",
			"chivandez", "@chivandez say Привет всем",
			"say", []string{"Привет", "всем"}, false,
		},
		{
			"несколько пробелов",
			"chivandez", "@chivandez   статус   онлайн",
			"статус", []string{"онлайн"}, false,
		},
		{
			"просто упоминание без команды",
			"chivandez", "@chivandez",
			"", nil, true,
		},
		{
			"не команда",
			"chivandez", "привет @chivandez погода",
			"", nil, true,
		},
		{
			"команда начинается с цифры",
			"chivandez", "@chivandez 123test",
			"", nil, true,
		},
		{
			"команда начинается с символа",
			"chivandez", "@chivandez !test",
			"", nil, true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NewCommandFromMessage(tt.username, tt.text)

			if (err != nil) != tt.wantErr {
				t.Errorf("want error = %v, got %v", tt.wantErr, err)
				return
			}

			if err != nil {
				return
			}

			if got.Name != tt.wantCmd {
				t.Errorf("Name = %q, want %q", got.Name, tt.wantCmd)
			}

			if len(got.Args) != len(tt.wantArgs) || !equalSlices(got.Args, tt.wantArgs) {
				t.Errorf("Args = %v, want %v", got.Args, tt.wantArgs)
			}
		})
	}
}


func equalSlices(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}