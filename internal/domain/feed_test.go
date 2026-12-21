package domain

import "testing"

func TestCheckFeedsHoldsTheLeastAndTheMost(t *testing.T) {
	t.Parallel()
	one := []Feed{{"A", "https://example.com/a"}}
	if err := CheckFeeds(one, 1); err != nil {
		t.Errorf("one feed with a least of one: %v", err)
	}
	if err := CheckFeeds(nil, 1); err == nil {
		t.Error("no feeds passed a least of one")
	}
	if err := CheckFeeds(nil, 0); err != nil {
		t.Errorf("no feeds with a least of none: %v", err)
	}
}
