package aligo

import (
	"encoding/json"
	"testing"
)

func TestFlexInt(t *testing.T) {
	tests := []struct {
		name    string
		give    string
		want    flexInt
		wantErr bool
	}{
		{name: "number", give: `42`, want: 42},
		{name: "negative", give: `-99`, want: -99},
		{name: "string", give: `"7"`, want: 7},
		{name: "decimal string truncates", give: `"6.5"`, want: 6},
		{name: "empty string", give: `""`, want: 0},
		{name: "null", give: `null`, want: 0},
		{name: "garbage", give: `"abc"`, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got flexInt
			err := json.Unmarshal([]byte(tt.give), &got)
			if gotErr := err != nil; gotErr != tt.wantErr {
				t.Fatalf("Unmarshal(%s) error = %v, want error %t", tt.give, err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("Unmarshal(%s) = %d, want %d", tt.give, got, tt.want)
			}
		})
	}
}

func TestFlexString(t *testing.T) {
	tests := []struct {
		name string
		give string
		want flexString
	}{
		{name: "string", give: `"abc"`, want: "abc"},
		{name: "number", give: `421403920`, want: "421403920"},
		{name: "null", give: `null`, want: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got flexString
			if err := json.Unmarshal([]byte(tt.give), &got); err != nil {
				t.Fatalf("Unmarshal(%s) error = %v", tt.give, err)
			}
			if got != tt.want {
				t.Errorf("Unmarshal(%s) = %q, want %q", tt.give, got, tt.want)
			}
		})
	}
}
