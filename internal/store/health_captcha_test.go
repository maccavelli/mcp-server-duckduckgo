package store

import (
	"testing"
)

// RecordCAPTCHA must blacklist the UA that was served the challenge, so
// the next GetUA for that provider rotates away from it (MADR 0013,
// the BlacklistUA wiring row).
func TestRecordCAPTCHABlacklistsChallengedUA(t *testing.T) {
	s, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	s.SeedUAPool()

	provider := "duckduckgo.com"
	challenged := s.GetUA(provider)
	if challenged == "" {
		t.Fatal("no UA selected")
	}

	s.RecordCAPTCHA(provider, challenged)

	if !s.isBlacklisted(challenged) {
		t.Fatal("the challenged UA was not blacklisted")
	}
	next := s.GetUA(provider)
	if next == challenged {
		t.Fatalf("GetUA returned the blacklisted UA again: %q", next)
	}
}

// An empty UA (none known for the challenge) skips the blacklist and
// still records the health event.
func TestRecordCAPTCHAEmptyUA(t *testing.T) {
	s, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	s.RecordCAPTCHA("never-seen.example", "")
	if h := s.GetHealth("never-seen.example"); h.CaptchaCount != 1 {
		t.Fatalf("captcha count %d", h.CaptchaCount)
	}
}
