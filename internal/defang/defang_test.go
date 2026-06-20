package defang

import "testing"

// Happy paths — standard, well-formed inputs.
func TestDefang_Happy(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		wantType string
		want     string
	}{
		// IPv4
		{"ipv4 standard", "1.1.1.1", "ip", "1[.]1[.]1[.]1"},
		{"ipv4 google dns", "8.8.8.8", "ip", "8[.]8[.]8[.]8"},
		{"ipv4 loopback", "127.0.0.1", "ip", "127[.]0[.]0[.]1"},
		{"ipv4 private class A", "10.0.0.1", "ip", "10[.]0[.]0[.]1"},
		{"ipv4 private class B", "172.16.0.1", "ip", "172[.]16[.]0[.]1"},
		{"ipv4 private class C", "192.168.1.100", "ip", "192[.]168[.]1[.]100"},
		{"ipv4 boundary min", "0.0.0.0", "ip", "0[.]0[.]0[.]0"},
		{"ipv4 boundary max", "255.255.255.255", "ip", "255[.]255[.]255[.]255"},

		// HTTPS URLs
		{"https bare", "https://example.com", "url", "hxxps://example[.]com"},
		{"https with path", "https://evil.example.com/path", "url", "hxxps://evil[.]example[.]com/path"},
		{"https with subdomain", "https://sub.evil.example.com", "url", "hxxps://sub[.]evil[.]example[.]com"},
		{"https with port", "https://example.com:8080/path", "url", "hxxps://example[.]com:8080/path"},
		{"https with query", "https://example.com/search?q=test", "url", "hxxps://example[.]com/search?q=test"},
		{"https with fragment", "https://example.com/page#section", "url", "hxxps://example[.]com/page#section"},

		// HTTP URLs
		{"http bare", "http://example.com", "url", "hxxp://example[.]com"},
		{"http with path", "http://example.com/index.html", "url", "hxxp://example[.]com/index.html"},
		{"http with subdomain", "http://www.example.com", "url", "hxxp://www[.]example[.]com"},

		// Bare domains (no scheme)
		{"bare domain", "example.com", "url", "example[.]com"},
		{"bare subdomain", "sub.example.com", "url", "sub[.]example[.]com"},
		{"bare domain with path", "example.com/path/file", "url", "example[.]com/path/file"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r, err := Defang(tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if r.Type != tc.wantType {
				t.Errorf("Type = %q, want %q", r.Type, tc.wantType)
			}
			if r.Defanged != tc.want {
				t.Errorf("Defanged = %q, want %q", r.Defanged, tc.want)
			}
			if r.Input != tc.input {
				t.Errorf("Input not preserved: got %q, want %q", r.Input, tc.input)
			}
		})
	}
}

// Unhappy / edge-case paths — unusual inputs, falls-through, boundary behaviors.
func TestDefang_Unhappy(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		wantType string
		want     string
	}{
		// IP pattern edge cases
		// \d{1,3} matches 256 (3 digits) — we check format, not value range
		{"ip out-of-range octet", "256.1.1.1", "ip", "256[.]1[.]1[.]1"},
		{"ip max out-of-range", "999.999.999.999", "ip", "999[.]999[.]999[.]999"},
		{"ip with leading zeros", "01.001.0001.1", "url", "01[.]001[.]0001[.]1"}, // 0001 is 4 digits, fails pattern → url
		{"ip three octets", "1.2.3", "url", "1[.]2[.]3"},
		{"ip five octets", "1.2.3.4.5", "url", "1[.]2[.]3[.]4[.]5"},
		{"ip with port", "192.168.1.1:8080", "url", "192[.]168[.]1[.]1:8080"},
		{"ip with path cidr", "10.0.0.0/24", "url", "10[.]0[.]0[.]0/24"},
		{"ip with trailing dot", "1.1.1.1.", "url", "1[.]1[.]1[.]1[.]"},

		// URL edge cases
		// url.Parse normalizes scheme to lowercase
		{"uppercase scheme", "HTTPS://evil.example.com", "url", "hxxps://evil[.]example[.]com"},
		{"mixed case scheme", "Http://example.com", "url", "hxxp://example[.]com"},
		// Unknown schemes pass through unchanged
		{"ftp scheme", "ftp://files.example.com/pub", "url", "ftp://files[.]example[.]com/pub"},
		{"sftp scheme", "sftp://host.example.com", "url", "sftp://host[.]example[.]com"},
		// Host dots only — path and query dots are preserved
		{"url path dots preserved", "https://example.com/api/v1.0/data", "url", "hxxps://example[.]com/api/v1.0/data"},
		{"url query dots preserved", "https://example.com/p?v=1.2.3", "url", "hxxps://example[.]com/p?v=1.2.3"},
		{"url fragment dots preserved", "https://example.com/page#s.1", "url", "hxxps://example[.]com/page#s.1"},
		// Auth info preserved; only host gets dot-replaced
		{"url with auth", "https://user:pass@example.com/path", "url", "hxxps://user:pass@example[.]com/path"},
		// IP as URL host — whole string detected as url (has scheme), host dots replaced
		{"url with ip host", "https://1.2.3.4/path", "url", "hxxps://1[.]2[.]3[.]4/path"},
		// No dots in host — nothing to replace
		{"url localhost", "https://localhost/path", "url", "hxxps://localhost/path"},
		{"url localhost with port", "https://localhost:8080", "url", "hxxps://localhost:8080"},
		// Scheme already defanged — not in switch, passes through; host dots still replaced
		{"already defanged scheme", "hxxps://evil.example.com", "url", "hxxps://evil[.]example[.]com"},
		{"already defanged http", "hxxp://example.com", "url", "hxxp://example[.]com"},

		// Bare domain edge cases
		{"bare domain path dots", "example.com/path/file.txt", "url", "example[.]com/path/file.txt"},
		{"bare domain with query", "example.com/search?q=1.2.3", "url", "example[.]com/search?q=1.2.3"},
		{"bare domain no dots", "localhost", "url", "localhost"},
		{"bare ip-like three octets", "1.2.3", "url", "1[.]2[.]3"},

		// Degenerate inputs
		{"empty string", "", "url", ""},
		{"single dot", ".", "url", "[.]"},
		{"multiple dots", "...", "url", "[.][.][.]"},
		{"dot separated numbers not ip", "1.2", "url", "1[.]2"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r, err := Defang(tc.input)
			if err != nil {
				t.Fatalf("unexpected error for %q: %v", tc.input, err)
			}
			if r.Type != tc.wantType {
				t.Errorf("Type = %q, want %q", r.Type, tc.wantType)
			}
			if r.Defanged != tc.want {
				t.Errorf("Defanged = %q, want %q", r.Defanged, tc.want)
			}
		})
	}
}

// Input field must always equal the original unmodified input.
func TestDefang_InputPreserved(t *testing.T) {
	inputs := []string{
		"1.1.1.1",
		"https://evil.example.com/path?q=1#frag",
		"example.com",
		"",
		"HTTPS://UPPER.CASE.COM",
	}
	for _, in := range inputs {
		r, err := Defang(in)
		if err != nil {
			t.Fatalf("Defang(%q) error: %v", in, err)
		}
		if r.Input != in {
			t.Errorf("Input not preserved: got %q, want %q", r.Input, in)
		}
	}
}
