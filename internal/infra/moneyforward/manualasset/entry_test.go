package manualasset

import (
	"testing"

	"github.com/mpyw/moneyforward-paypaysec-bridge-action/v3/internal/application/domain/assetname"
)

func TestEntryEntriedPrice(t *testing.T) {
	if got := (Entry{AcquisitionYen: 400000, HasAcquisition: true}).entriedPrice(); got != "400000" {
		t.Errorf("entriedPrice() = %q, want %q", got, "400000")
	}
	// Blank rather than "0": zero is a claim, absence is not.
	if got := (Entry{}).entriedPrice(); got != "" {
		t.Errorf("entriedPrice() with no known cost = %q, want empty", got)
	}
}

// TestMaxEntryNameLengthMatchesTheDomain ties the two places the limit is
// written down together. The domain cannot import this package to learn it, so
// the number is duplicated — this is what stops the copies from drifting.
func TestMaxEntryNameLengthMatchesTheDomain(t *testing.T) {
	if assetname.Limit != maxEntryNameLength {
		t.Errorf("assetname.Limit = %d but MoneyForward enforces %d", assetname.Limit, maxEntryNameLength)
	}
}
