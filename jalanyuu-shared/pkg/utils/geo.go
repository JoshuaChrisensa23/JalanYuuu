package utils

import "math"

const earthRadiusKm = 6371.0

// HaversineKm calculates the great-circle distance in kilometers between two coordinates.
func HaversineKm(lat1, lng1, lat2, lng2 float64) float64 {
	dLat := degToRad(lat2 - lat1)
	dLng := degToRad(lng2 - lng1)

	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(degToRad(lat1))*math.Cos(degToRad(lat2))*
			math.Sin(dLng/2)*math.Sin(dLng/2)

	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
	return math.Round(earthRadiusKm*c*100) / 100
}

// EstimateTravelMinutes estimates travel time in minutes assuming an average speed of 35 km/h.
func EstimateTravelMinutes(distanceKm float64) int {
	if distanceKm <= 0 {
		return 1
	}
	mins := int(math.Ceil((distanceKm / 35.0) * 60.0))
	if mins < 1 {
		return 1
	}
	return mins
}

func degToRad(deg float64) float64 {
	return deg * math.Pi / 180.0
}
