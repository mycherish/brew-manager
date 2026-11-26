package main

import (
	"reflect"
	"testing"
)

func TestParseSearchResultsSkipsHeadersAndEmptyLines(t *testing.T) {
	t.Parallel()

	got := parseSearchResults(`
==> Formulae
redis

==> Casks
google-chrome
`)
	want := []string{"redis", "google-chrome"}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("parseSearchResults() = %#v, want %#v", got, want)
	}
}

func TestShortID(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		id   string
		want string
	}{
		{name: "short", id: "abc123", want: "abc123"},
		{name: "long", id: "1234567890abcdef", want: "1234567890ab"},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := shortID(tt.id); got != tt.want {
				t.Fatalf("shortID(%q) = %q, want %q", tt.id, got, tt.want)
			}
		})
	}
}
