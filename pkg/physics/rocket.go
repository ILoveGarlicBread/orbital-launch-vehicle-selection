package physics

import (
	"math"
)

// Constants
const (
	G0           = 9.81      // Standard gravity (m/s^2)
	EarthRadius  = 6371.0    // km
	Mu           = 398600.0  // Earth's standard gravitational parameter (km^3/s^2)
)

// CalculateAchievedDeltaV determines the velocity change capability of a rocket stage.
// isp: Specific Impulse (seconds) - Efficiency of the engine
// dryMass: Mass of the rocket without fuel (kg)
// fuelMass: Mass of the fuel (kg)
// payloadMass: Mass of the cargo (kg)
// Returns: Delta-V in meters/second
func CalculateAchievedDeltaV(isp, dryMass, fuelMass, payloadMass float64) float64 {
	// Total Mass at launch (Wet Mass + Payload)
	mInitial := dryMass + fuelMass + payloadMass
	
	// Total Mass at burnout (Dry Mass + Payload)
	mFinal := dryMass + payloadMass

	// The Rocket Equation: dV = Isp * g0 * ln(m0 / m1)
	return isp * G0 * math.Log(mInitial/mFinal)
}

// RequiredDeltaV calculates the approximate Delta-V needed to reach a circular orbit.
// This is a simplification combining launch losses (drag/gravity) + orbital velocity.
// altitudeKm: Target orbit height (e.g., 400 for ISS)
// Returns: Required Delta-V in meters/second
func RequiredDeltaV(altitudeKm float64) float64 {
	// 1. Calculate Orbital Velocity needed to stay in orbit
	// v = sqrt(mu / r)
	orbitRadius := EarthRadius + altitudeKm
	orbitalVelocityKmS := math.Sqrt(Mu / orbitRadius)
	
	// 2. Add "Losses" (Gravity Drag + Air Drag)
	// A rough rule of thumb for Earth launch is ~1.5 - 2.0 km/s lost to drag/gravity.
	// We will add 1.8 km/s (1800 m/s) as a safety margin.
	losses := 1.8 // km/s

	// Convert everything to m/s
	return (orbitalVelocityKmS + losses) * 1000
}
