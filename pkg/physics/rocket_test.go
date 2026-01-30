package physics

import (
	"testing"
)

func TestCalculateAchievedDeltaV(t *testing.T) {
	// Test Case: Falcon 9 (Rough numbers)
	// Stage 1 only for simplicity
	isp := 300.0        // seconds
	dryMass := 25600.0  // kg
	fuelMass := 395700.0 // kg
	payload := 15600.0  // kg (Max to LEO)

	dV := CalculateAchievedDeltaV(isp, dryMass, fuelMass, payload)

	// Expected dV should be around 6000-7000 m/s for a single stage (roughly)
	if dV < 5000 || dV > 9000 {
		t.Errorf("Calculation seems wrong. Got: %f", dV)
	}
}

func TestRequiredDeltaV(t *testing.T) {
	// Test Case: Low Earth Orbit (400km)
	altitude := 400.0 // km
	
	required := RequiredDeltaV(altitude)

	// Physics check: LEO usually requires ~9.3 - 9.5 km/s total budget
	if required < 9000 || required > 10000 {
		t.Errorf("LEO Delta-V seems off. Got: %f", required)
	}
}
