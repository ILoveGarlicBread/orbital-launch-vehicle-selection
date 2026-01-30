package mcdm

import (
	"math"
	"sort"
)

// Rocket represents a candidate for launch
type Rocket struct {
	Name        string
	Cost        float64 // USD (Minimize this)
	Reliability float64 // 0.0-1.0 (Maximize this)
	Score       float64 // The final TOPSIS score (0 to 1)
}

// Weights represents how important each criteria is to the user
type Weights struct {
	Cost        float64
	Reliability float64
}

// RunTOPSIS ranks the rockets based on the weights provided
func RunTOPSIS(rockets []Rocket, w Weights) []Rocket {
	count := len(rockets)
	if count == 0 {
		return rockets
	}

	// 1. Vector Normalization
	// We need to calculate the square root of the sum of squares for each column
	var sumSqCost, sumSqRel float64
	for _, r := range rockets {
		sumSqCost += r.Cost * r.Cost
		sumSqRel += r.Reliability * r.Reliability
	}
	normCost := math.Sqrt(sumSqCost)
	normRel := math.Sqrt(sumSqRel)

	// 2. Calculate Weighted Normalized Matrix
	// We store these temporarily to find Ideal Best/Worst
	weightedCosts := make([]float64, count)
	weightedRels := make([]float64, count)

	for i, r := range rockets {
		weightedCosts[i] = (r.Cost / normCost) * w.Cost
		weightedRels[i] = (r.Reliability / normRel) * w.Reliability
	}

	// 3. Determine Ideal Best and Ideal Worst
	// Cost is "Non-Beneficial" (Lower is better)
	// Reliability is "Beneficial" (Higher is better)
	idealBestCost := min(weightedCosts)      // We want low cost
	idealWorstCost := max(weightedCosts)     // We don't want high cost

	idealBestRel := max(weightedRels)        // We want high reliability
	idealWorstRel := min(weightedRels)       // We don't want low reliability

	// 4. Calculate Euclidean Distances to Ideal Best (S+) and Worst (S-)
	for i := range rockets {
		// Distance to Best
		distBest := math.Sqrt(
			math.Pow(weightedCosts[i]-idealBestCost, 2) + 
			math.Pow(weightedRels[i]-idealBestRel, 2),
		)
		
		// Distance to Worst
		distWorst := math.Sqrt(
			math.Pow(weightedCosts[i]-idealWorstCost, 2) + 
			math.Pow(weightedRels[i]-idealWorstRel, 2),
		)

		// 5. Calculate Performance Score
		// Score = S- / (S+ + S-)
		if distBest+distWorst == 0 {
			rockets[i].Score = 0
		} else {
			rockets[i].Score = distWorst / (distBest + distWorst)
		}
	}

	// 6. Sort by Score (Descending)
	sort.Slice(rockets, func(i, j int) bool {
		return rockets[i].Score > rockets[j].Score
	})

	return rockets
}

// Helper functions for min/max of a slice
func min(v []float64) float64 {
	m := v[0]
	for _, e := range v {
		if e < m { m = e }
	}
	return m
}

func max(v []float64) float64 {
	m := v[0]
	for _, e := range v {
		if e > m { m = e }
	}
	return m
}
