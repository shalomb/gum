package now

import (
	"testing"
	"time"
)

func TestTierFor(t *testing.T) {
	now := time.Date(2025, 6, 1, 12, 0, 0, 0, time.UTC)
	th := DefaultThresholds
	cases := []struct {
		name string
		age  time.Duration
		want Tier
	}{
		{"just now", 0, TierHot},
		{"inside hot", 47 * time.Hour, TierHot},
		{"hot boundary is warm", 48 * time.Hour, TierWarm},
		{"inside warm", 100 * time.Hour, TierWarm},
		{"warm boundary is cool", 336 * time.Hour, TierCool},
		{"inside cool", 1000 * time.Hour, TierCool},
		{"cool boundary is cold", 2160 * time.Hour, TierCold},
		{"ancient", 10000 * time.Hour, TierCold},
		{"future mtime counts as hot", -time.Hour, TierHot},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := TierFor(now.Add(-c.age), now, th); got != c.want {
				t.Fatalf("age %v: got %s want %s", c.age, got, c.want)
			}
		})
	}
}

func TestTierForZeroMtimeIsCold(t *testing.T) {
	if got := TierFor(time.Time{}, time.Now(), DefaultThresholds); got != TierCold {
		t.Fatalf("got %s want cold", got)
	}
}
