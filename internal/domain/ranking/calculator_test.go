package ranking

import "testing"

func TestCalculateUsesBayesianAverage(t *testing.T) {
	result := Calculate(9, 3, 7, 10)
	if result.Score != 7.46 {
		t.Fatalf("expected score 7.46, got %.2f", result.Score)
	}
	if result.Tier != "new" {
		t.Fatalf("expected new tier, got %s", result.Tier)
	}
}

func TestCalculateAssignsDiamondForEstablishedProfile(t *testing.T) {
	result := Calculate(9.2, 50, 7, 10)
	if result.Tier != "diamond" {
		t.Fatalf("expected diamond tier, got %s", result.Tier)
	}
}
