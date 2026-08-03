package ranking

import "math"

const (
	MinimumVisibleRatings = 5
	DefaultPriorWeight    = 10
)

type Result struct {
	Score float64
	Tier  string
}

// Calculate applies a Bayesian weighted average so a new profile with one
// perfect rating does not outrank a consistently well-rated established user.
func Calculate(userAverage float64, ratingsCount int, globalAverage float64, priorWeight int) Result {
	userAverage = clamp(userAverage, 0, 10)
	globalAverage = clamp(globalAverage, 0, 10)
	if ratingsCount < 0 {
		ratingsCount = 0
	}
	if priorWeight <= 0 {
		priorWeight = DefaultPriorWeight
	}

	weight := float64(ratingsCount)
	prior := float64(priorWeight)
	score := ((weight * userAverage) + (prior * globalAverage)) / (weight + prior)
	score = math.Round(score*100) / 100

	return Result{Score: score, Tier: tier(score, ratingsCount)}
}

func tier(score float64, ratingsCount int) string {
	if ratingsCount < MinimumVisibleRatings {
		return "new"
	}
	switch {
	case score < 6.5:
		return "bronze"
	case score < 7.5:
		return "silver"
	case score < 8.5:
		return "gold"
	default:
		return "diamond"
	}
}

func clamp(value, minimum, maximum float64) float64 {
	if value < minimum {
		return minimum
	}
	if value > maximum {
		return maximum
	}
	return value
}
