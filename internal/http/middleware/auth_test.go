package middleware

import "testing"

func TestBearerToken(t *testing.T) {
	token, err := bearerToken("Bearer abc.def.ghi")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if token != "abc.def.ghi" {
		t.Fatalf("unexpected token: %s", token)
	}
}

func TestBearerTokenRejectsMalformedHeader(t *testing.T) {
	cases := []string{"", "Bearer", "Basic abc", "Bearer a b"}
	for _, value := range cases {
		if _, err := bearerToken(value); err == nil {
			t.Fatalf("expected error for %q", value)
		}
	}
}
