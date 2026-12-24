package api

import "testing"

func TestETagMatchesCompressionSuffixes(t *testing.T) {
	cur := `"5143fbc4089fbb8d"`
	cases := []struct {
		name    string
		ifMatch string
		want    bool
	}{
		{"exact", `"5143fbc4089fbb8d"`, true},
		{"wildcard", `*`, true},
		{"zstd suffix", `"5143fbc4089fbb8d-zstd"`, true},
		{"gzip suffix", `"5143fbc4089fbb8d-gzip"`, true},
		{"br suffix", `"5143fbc4089fbb8d-br"`, true},
		{"deflate suffix", `"5143fbc4089fbb8d-deflate"`, true},
		{"weak prefix and zstd", `W/"5143fbc4089fbb8d-zstd"`, true},
		{"lowercase weak prefix", `w/"5143fbc4089fbb8d-gzip"`, true},
		{"comma list", `"deadbeef", "5143fbc4089fbb8d-zstd"`, true},
		{"real mismatch", `"0000000000000000"`, false},
		{"real mismatch with zstd", `"0000000000000000-zstd"`, false},
		{"empty", ``, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := etagMatches(tc.ifMatch, cur); got != tc.want {
				t.Fatalf("etagMatches(%q, %q) = %v, want %v", tc.ifMatch, cur, got, tc.want)
			}
		})
	}
}
