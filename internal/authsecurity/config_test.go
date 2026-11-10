package authsecurity

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestLoginLimiterBoundedAndReclaimsExpiredBuckets(t *testing.T) {
	limiter := NewLoginLimiter(3)
	for index := 0; index < maxLoginBuckets; index++ {
		if !limiter.Allow("127.0.0.1", fmt.Sprintf("user-%d", index)) {
			t.Fatal("unexpected rejection below capacity")
		}
	}
	if limiter.Allow("127.0.0.1", "overflow") {
		t.Fatal("limiter exceeded bounded bucket capacity")
	}
	if limiter.Allow(strings.Repeat("x", 65), "user") || limiter.Allow("127.0.0.1", strings.Repeat("x", 255)) {
		t.Fatal("oversized bucket keys must be rejected")
	}
	for key := range limiter.buckets {
		limiter.buckets[key] = []time.Time{time.Now().Add(-2 * time.Minute)}
	}
	limiter.nextCleanup = time.Time{}
	if !limiter.Allow("127.0.0.1", "new-user") || len(limiter.buckets) != 1 {
		t.Fatal("expired bucket capacity was not reclaimed")
	}
}

func TestRegistrationModeFromEnv(t *testing.T) {
	t.Setenv("REGISTRATION_MODE", "")
	if got := RegistrationModeFromEnv("production"); got != RegistrationInvite {
		t.Fatalf("prod default want invite, got %q", got)
	}
	if got := RegistrationModeFromEnv("auth_test"); got != RegistrationOpen {
		t.Fatalf("auth_test default want open, got %q", got)
	}
	t.Setenv("REGISTRATION_MODE", "closed")
	if got := RegistrationModeFromEnv("auth_test"); got != RegistrationClosed {
		t.Fatalf("explicit closed want closed, got %q", got)
	}
}

func TestLoginLimiter(t *testing.T) {
	l := NewLoginLimiter(3)
	ip, user := "127.0.0.1", "dev@example.com"
	for i := 0; i < 3; i++ {
		if !l.Allow(ip, user) {
			t.Fatalf("attempt %d should allow", i+1)
		}
	}
	if l.Allow(ip, user) {
		t.Fatal("4th attempt should block")
	}
}
