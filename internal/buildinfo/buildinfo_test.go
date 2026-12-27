package buildinfo

import (
	"sync"
	"testing"
)

func TestVersionAndUserAgents(t *testing.T) {
	orig := Version()
	t.Cleanup(func() { SetVersion(orig) })

	// Reset to empty falls back to defaultVersion.
	SetVersion("")
	if got := Version(); got != defaultVersion {
		t.Fatalf("Version() = %q, want %q", got, defaultVersion)
	}
	if got := CLIUserAgent(); got != "apinot-CLI/"+defaultVersion {
		t.Fatalf("CLIUserAgent() = %q, want %q", got, "apinot-CLI/"+defaultVersion)
	}
	if got := AlertUserAgent(); got != "apinot-AlertEngine/"+defaultVersion {
		t.Fatalf("AlertUserAgent() = %q, want %q", got, "apinot-AlertEngine/"+defaultVersion)
	}

	// Whitespace-only or bare "v" also falls back to defaultVersion.
	for _, raw := range []string{"   ", "v", "  v  "} {
		SetVersion(raw)
		if got := Version(); got != defaultVersion {
			t.Fatalf("SetVersion(%q) -> Version() = %q, want %q", raw, got, defaultVersion)
		}
	}

	// Release version propagation and leading-v normalization.
	cases := []struct {
		in   string
		want string
	}{
		{in: "0.1.4", want: "0.1.4"},
		{in: "v0.1.4", want: "0.1.4"},
		{in: "  v1.2.3-rc1  ", want: "1.2.3-rc1"},
	}
	for _, tc := range cases {
		SetVersion(tc.in)
		if got := Version(); got != tc.want {
			t.Fatalf("SetVersion(%q) -> Version() = %q, want %q", tc.in, got, tc.want)
		}
		if got := CLIUserAgent(); got != "apinot-CLI/"+tc.want {
			t.Fatalf("CLIUserAgent() = %q, want %q", got, "apinot-CLI/"+tc.want)
		}
		if got := AlertUserAgent(); got != "apinot-AlertEngine/"+tc.want {
			t.Fatalf("AlertUserAgent() = %q, want %q", got, "apinot-AlertEngine/"+tc.want)
		}
	}
}

func TestVersionConcurrentAccess(t *testing.T) {
	orig := Version()
	t.Cleanup(func() { SetVersion(orig) })

	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(2)
		go func() {
			defer wg.Done()
			for j := 0; j < 200; j++ {
				if j%2 == 0 {
					SetVersion("v0.1.4")
				} else {
					SetVersion("0.2.0")
				}
			}
		}()
		go func() {
			defer wg.Done()
			for j := 0; j < 200; j++ {
				_ = Version()
				_ = CLIUserAgent()
				_ = AlertUserAgent()
			}
		}()
	}
	wg.Wait()
}
