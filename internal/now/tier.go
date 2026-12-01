package now

import "time"

// TierFor classifies a metadata mtime relative to now. A zero mtime (nothing
// could be statted) is cold. Ages equal to a threshold fall in the colder tier.
func TierFor(mtime, now time.Time, th Thresholds) Tier {
	if mtime.IsZero() {
		return TierCold
	}
	age := now.Sub(mtime)
	switch {
	case age < th.Hot:
		return TierHot
	case age < th.Warm:
		return TierWarm
	case age < th.Cool:
		return TierCool
	default:
		return TierCold
	}
}
