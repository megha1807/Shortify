package shortcode

import "testing"

func TestGenerate(t *testing.T) {
	code, err := Generate(7)
	if err != nil {
		t.Fatalf("Generate returned error: %v", err)
	}
	if len(code) != 7 {
		t.Fatalf("expected length 7, got %d (%q)", len(code), code)
	}
	if !Valid(code) {
		t.Fatalf("generated code %q failed Valid()", code)
	}
}

func TestValidAndValidAlias(t *testing.T) {
	tests := []struct {
		input     string
		wantValid bool
		wantAlias bool
	}{
		{"abc", true, true},
		{"my-link_26", true, true},
		{"ab", false, false},
		{"has space", false, false},
		{"a/b", false, false},
		{"api", true, false},
		{"health", true, false},
		{"admin", true, false},
	}

	for _, tc := range tests {
		if got := Valid(tc.input); got != tc.wantValid {
			t.Errorf("Valid(%q) = %v, want %v", tc.input, got, tc.wantValid)
		}
		if got := ValidAlias(tc.input); got != tc.wantAlias {
			t.Errorf("ValidAlias(%q) = %v, want %v", tc.input, got, tc.wantAlias)
		}
	}
}
