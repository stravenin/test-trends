package normalizer

import "testing"

func TestNormalizeQuery(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "trims lowercases and collapses spaces",
			in:   " IPhone   17 ",
			want: "iphone 17",
		},
		{
			name: "empty after trim",
			in:   "   ",
			want: "",
		},
		{
			name: "keeps single internal spaces",
			in:   "  Go   Backend  ",
			want: "go backend",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := NormalizeQuery(tt.in)
			if got != tt.want {
				t.Fatalf("NormalizeQuery(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}
