package ibge

import (
	"cmp"
	"math"
	"slices"
)

// earthRadiusKm is the mean radius of the Earth, the radius of the sphere
// DistanceKm measures on.
const earthRadiusKm = 6371.0088

// radians is a seat in radians, with the cosine of its latitude, which every
// distance from it multiplies by.
type radians struct {
	lat, lon, cosLat float64
}

func toRadians(lat, lon float64) radians {
	latRad, lonRad := lat*math.Pi/180, lon*math.Pi/180
	return radians{lat: latRad, lon: lonRad, cosLat: math.Cos(latRad)}
}

// haversine is the squared half chord between two points, the quantity the
// haversine formula turns into a distance. It grows with the distance, so it
// orders points as the distance does without the inverse sine.
func haversine(a, b radians) float64 {
	sinLat := math.Sin((b.lat - a.lat) / 2)
	sinLon := math.Sin((b.lon - a.lon) / 2)
	return sinLat*sinLat + a.cosLat*b.cosLat*sinLon*sinLon
}

// kilometres turns a haversine into the distance on the Earth's surface.
func kilometres(h float64) float64 {
	return 2 * earthRadiusKm * math.Asin(math.Sqrt(min(1, max(0, h))))
}

// DistanceKm is the distance in kilometres between two points given in decimal
// degrees, along the surface of a sphere of the Earth's mean radius
// (6,371.0088 km), by the haversine formula. It differs from the distance on
// the ellipsoid by less than half a percent, which is far below the size of a
// municipality. It is the straight line, not the road.
//
//	ibge.DistanceKm(-23.5548, -46.5790, -22.9111, -43.2057) // São Paulo to Rio de Janeiro, about 352 km
func DistanceKm(fromLat, fromLon, toLat, toLon float64) float64 {
	return kilometres(haversine(toRadians(fromLat, fromLon), toRadians(toLat, toLon)))
}

// DistanceKm is the distance in kilometres from the seat of m to a point given
// in decimal degrees, as the package's DistanceKm measures it.
func (m Municipality) DistanceKm(lat, lon float64) float64 {
	return DistanceKm(m.Latitude, m.Longitude, lat, lon)
}

// validPoint reports whether lat and lon are a point on the Earth: finite, the
// latitude within ±90 and the longitude within ±180.
func validPoint(lat, lon float64) bool {
	return lat >= -90 && lat <= 90 && lon >= -180 && lon <= 180
}

// Nearest is the municipality whose seat is closest to a point given in
// decimal degrees, the visitor's location for instance. It is false only for a
// point that is not on the Earth: a NaN, a latitude beyond ±90 or a longitude
// beyond ±180.
//
// It measures to the seats, not to the borders, so a point near the edge of a
// large municipality may be closer to a neighbour's seat. It answers for any
// point, Buenos Aires included; a caller that wants Brazil checks the
// distance with m.DistanceKm. Two seats at the same distance go to the lower
// code.
//
//	m, ok := ibge.Nearest(-23.4780, -47.4900) // Sorocaba, SP
func Nearest(lat, lon float64) (Municipality, bool) {
	list := Near(lat, lon, 1)
	if len(list) == 0 {
		return Municipality{}, false
	}
	return list[0], true
}

// Near lists at most n municipalities by the distance of their seats from a
// point given in decimal degrees, the nearest first and the lower code first
// between two at the same distance. It is empty for a point that is not on
// the Earth or an n below one.
func Near(lat, lon float64, n int) []Municipality {
	if n < 1 || !validPoint(lat, lon) {
		return nil
	}
	l := load()
	return l.pick(l.nearest(toRadians(lat, lon), n, -1))
}

// Neighbors lists the n municipalities whose seats are closest to the seat of
// the municipality with the seven-digit code, the nearest first and in any
// unit: the neighbours of a city on a state border cross it. The municipality
// itself is not in the list. It is empty for a code IBGE does not list or an n
// below one.
//
//	ibge.Neighbors("3550308", 8) // the eight seats nearest to São Paulo's, Guarulhos among them
func Neighbors(code string, n int) []Municipality {
	l := load()
	i, ok := l.byCode[code]
	if !ok || n < 1 {
		return nil
	}
	return l.pick(l.nearest(l.seats[i], n, i))
}

// nearest is the positions of the n seats closest to from, skipping the
// position skip, the nearest first and the lower position (the lower code)
// first between two at the same distance.
func (l *localities) nearest(from radians, n, skip int) []int {
	type candidate struct {
		h float64
		i int
	}
	closer := func(a, b candidate) int {
		if c := cmp.Compare(a.h, b.h); c != 0 {
			return c
		}
		return cmp.Compare(a.i, b.i)
	}

	n = min(n, len(l.seats))
	if n > 64 {
		// A long list is sorted whole; keeping it in order as it grows
		// would move most of it on every insertion.
		all := make([]candidate, 0, len(l.seats))
		for i, at := range l.seats {
			if i != skip {
				all = append(all, candidate{h: haversine(from, at), i: i})
			}
		}
		slices.SortFunc(all, closer)
		out := make([]int, min(n, len(all)))
		for k := range out {
			out[k] = all[k].i
		}
		return out
	}

	best := make([]candidate, 0, n+1)
	for i, at := range l.seats {
		if i == skip {
			continue
		}
		next := candidate{h: haversine(from, at), i: i}
		if len(best) == n && closer(next, best[n-1]) >= 0 {
			continue
		}
		where, _ := slices.BinarySearchFunc(best, next, closer)
		best = slices.Insert(best, where, next)
		if len(best) > n {
			best = best[:n]
		}
	}

	out := make([]int, len(best))
	for k, c := range best {
		out[k] = c.i
	}
	return out
}
