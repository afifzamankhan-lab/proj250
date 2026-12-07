// Package attendance - Afif Zaman Khan (2023331020)
package attendance

import (
	"testing"
)

func TestSUSTOrdinanceClassification(t *testing.T) {
	if ClassifyStatus(85.0) != StatusCollegiate {
		t.Errorf("Expected >= 75%% to be Collegiate")
	}
	if ClassifyStatus(75.0) != StatusCollegiate {
		t.Errorf("Expected 75%% boundary to be Collegiate")
	}
	if ClassifyStatus(74.9) != StatusNonCollegiate {
		t.Errorf("Expected 74.9%% to be Non-Collegiate")
	}
	if ClassifyStatus(60.0) != StatusNonCollegiate {
		t.Errorf("Expected 60.0%% boundary to be Non-Collegiate")
	}
	if ClassifyStatus(59.9) != StatusDisCollegiate {
		t.Errorf("Expected < 60%% to be Dis-Collegiate")
	}
}

func TestSafeBunkCalculator(t *testing.T) {
	// 20 er moddhe 20 (100%) hole:
	// total + x <= 20 / 0.75 = 26.666 => x <= 6.666 => 6 ta miss
	bunks := ComputeSafeBunks(20, 20)
	if bunks != 6 {
		t.Errorf("Expected 6 safe bunks for 20/20, got %d", bunks)
	}

	// 6 ta miss er por check (20/26):
	// 20 / 26 = 76.9% >= 75%
	pctAfterBunks := (float64(20) / float64(26)) * 100
	if pctAfterBunks < 75.0 {
		t.Errorf("Bunk calculation failed, resulting percentage %.2f < 75%%", pctAfterBunks)
	}

	// 20 er moddhe 14 (70%) hole:
	// age thekei 75% er niche, tai miss korar jayga 0
	bunksBelow := ComputeSafeBunks(14, 20)
	if bunksBelow != 0 {
		t.Errorf("Expected 0 safe bunks for 14/20, got %d", bunksBelow)
	}

	// 14/20 hole tana koto class lagbe:
	// y >= (0.75*20 - 14) / 0.25 = (15 - 14) / 0.25 = 4 ta class
	needed := ComputeNeededClasses(14, 20)
	if needed != 4 {
		t.Errorf("Expected 4 consecutive classes needed for 14/20, got %d", needed)
	}

	// tana 4 ta class korar por check (18/24):
	// 18 / 24 = 75.0%
	recoveredPct := (float64(18) / float64(24)) * 100
	if recoveredPct < 75.0 {
		t.Errorf("Recovery calculation failed, resulting percentage %.2f < 75%%", recoveredPct)
	}
}
