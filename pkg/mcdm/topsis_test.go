package mcdm

import (
	"testing"
)

func TestRunTOPSIS(t *testing.T) {
	// Setup: Define two competing rockets
	candidates := []Rocket{
		{Name: "CheapSat", Cost: 1000.0, Reliability: 0.80}, // Cheap but risky
		{Name: "SafeSat", Cost: 5000.0, Reliability: 0.99},  // Expensive but safe
	}

	// Case 1: User is a broke student (Weights Cost heavily)
	cheapWeights := Weights{Cost: 0.9, Reliability: 0.1}
	results1 := RunTOPSIS(append([]Rocket(nil), candidates...), cheapWeights)

	if results1[0].Name != "CheapSat" {
		t.Errorf("Expected CheapSat to win for budget user, got %s", results1[0].Name)
	}

	// Case 2: User is NASA (Weights Reliability heavily)
	safeWeights := Weights{Cost: 0.1, Reliability: 0.9}
	results2 := RunTOPSIS(append([]Rocket(nil), candidates...), safeWeights)

	if results2[0].Name != "SafeSat" {
		t.Errorf("Expected SafeSat to win for NASA user, got %s", results2[0].Name)
	}
}
