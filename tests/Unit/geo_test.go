package unit_test

import (
	"math"
	"slices"
	"testing"

	"github.com/hyz-is/arandu-br/ibge"
)

// TestEverySeatIsInBrazil holds the coordinates the list carries to the
// country: every municipality has a seat, inside the box Brazil fits in, and
// no two municipalities share one, so Nearest has one answer at every seat.
func TestEverySeatIsInBrazil(t *testing.T) {
	t.Parallel()

	seen := map[[2]float64]string{}
	for _, m := range ibge.Municipalities() {
		if m.Latitude < -34 || m.Latitude > 6 || m.Longitude < -74.5 || m.Longitude > -28.5 {
			t.Errorf("%s %s: seat at %v, %v is outside Brazil", m.Code, m.Label(), m.Latitude, m.Longitude)
		}
		// Four decimal places, as IBGE publishes them.
		if r := math.Round(m.Latitude*1e4) / 1e4; r != m.Latitude {
			t.Errorf("%s: latitude %v has more than four decimal places", m.Code, m.Latitude)
		}
		if r := math.Round(m.Longitude*1e4) / 1e4; r != m.Longitude {
			t.Errorf("%s: longitude %v has more than four decimal places", m.Code, m.Longitude)
		}
		at := [2]float64{m.Latitude, m.Longitude}
		if other, twice := seen[at]; twice {
			t.Errorf("%s and %s have their seat at the same point", other, m.Code)
		}
		seen[at] = m.Code
	}
	if ibge.SeatSource() != "https://geoftp.ibge.gov.br/organizacao_do_territorio/estrutura_territorial/localidades/Localidades_do_Brasil/2022/Localidades_Brasil_shp.zip" {
		t.Errorf("seat source %q", ibge.SeatSource())
	}
}

func TestEverySeatIsNearestToItself(t *testing.T) {
	t.Parallel()

	for _, m := range ibge.Municipalities() {
		if got, ok := ibge.Nearest(m.Latitude, m.Longitude); !ok || got.Code != m.Code {
			t.Errorf("Nearest(seat of %s) = %s, %v", m.Label(), got.Label(), ok)
		}
	}
}

func TestDistanceKm(t *testing.T) {
	t.Parallel()

	saoPaulo, _ := ibge.ByCode("3550308")
	rio, _ := ibge.ByCode("3304557")
	if d := ibge.DistanceKm(saoPaulo.Latitude, saoPaulo.Longitude, rio.Latitude, rio.Longitude); d < 345 || d > 360 {
		t.Errorf("São Paulo to Rio de Janeiro = %.1f km, want about 352", d)
	}
	if d, back := saoPaulo.DistanceKm(rio.Latitude, rio.Longitude), rio.DistanceKm(saoPaulo.Latitude, saoPaulo.Longitude); d != back {
		t.Errorf("the distance is %.6f one way and %.6f the other", d, back)
	}
	if d := saoPaulo.DistanceKm(saoPaulo.Latitude, saoPaulo.Longitude); d != 0 {
		t.Errorf("a seat is %.6f km from itself", d)
	}

	// One degree of a meridian is 111.2 km on the sphere of the mean radius.
	if d := ibge.DistanceKm(0, 0, 1, 0); math.Abs(d-111.195) > 0.01 {
		t.Errorf("one degree of latitude = %.3f km", d)
	}
	// Antipodes are half the circumference apart, and no further.
	if d := ibge.DistanceKm(0, 0, 0, 180); math.Abs(d-math.Pi*6371.0088) > 0.001 {
		t.Errorf("antipodes = %.3f km", d)
	}
}

func TestNearestFindsTheMunicipalityOfAPoint(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name     string
		lat, lon float64
		code     string
	}{
		{"Sorocaba airport", -23.4780, -47.4900, "3552205"},
		{"central Sorocaba", -23.5015, -47.4581, "3552205"},
		{"north Sorocaba", -23.4339, -47.4253, "3552205"},
		{"Praça da Sé, São Paulo", -23.5480, -46.6360, "3550308"},
		{"Guarulhos airport", -23.4356, -46.4731, "3518800"},
		{"Esplanada dos Ministérios, Brasília", -15.7990, -47.8640, "5300108"},
		{"Fernando de Noronha", -3.8500, -32.4200, "2605459"},
	} {
		m, ok := ibge.Nearest(tc.lat, tc.lon)
		if !ok || m.Code != tc.code {
			t.Errorf("Nearest(%s) = %s %s, %v; want %s", tc.name, m.Code, m.Label(), ok, tc.code)
		}
	}

	// A point anywhere on Earth has a nearest seat; the distance says whether
	// it is in Brazil.
	if m, ok := ibge.Nearest(-34.6037, -58.3816); !ok || m.DistanceKm(-34.6037, -58.3816) < 300 {
		t.Errorf("Nearest(Buenos Aires) = %s, %v, %.0f km", m.Label(), ok, m.DistanceKm(-34.6037, -58.3816))
	}

	for _, p := range [][2]float64{
		{math.NaN(), -47}, {-23, math.NaN()}, {91, -47}, {-90.5, -47}, {-23, 181}, {-23, -180.1},
		{math.Inf(1), 0}, {0, math.Inf(-1)},
	} {
		if m, ok := ibge.Nearest(p[0], p[1]); ok {
			t.Errorf("Nearest(%v, %v) = %s, want none", p[0], p[1], m.Label())
		}
		if got := ibge.Near(p[0], p[1], 3); got != nil {
			t.Errorf("Near(%v, %v) = %d rows, want none", p[0], p[1], len(got))
		}
	}
}

func TestNeighborsAreTheNearestSeats(t *testing.T) {
	t.Parallel()

	codes := func(list []ibge.Municipality) []string {
		out := make([]string, len(list))
		for i, m := range list {
			out[i] = m.Code
		}
		return out
	}

	saoPaulo := ibge.Neighbors("3550308", 5)
	if !slices.Contains(codes(saoPaulo), "3518800") {
		t.Errorf("Neighbors(São Paulo, 5) = %v, without Guarulhos", codes(saoPaulo))
	}
	if guarulhos := ibge.Neighbors("3518800", 1); len(guarulhos) != 1 || guarulhos[0].Code != "3550308" {
		t.Errorf("Neighbors(Guarulhos, 1) = %v, want São Paulo", codes(guarulhos))
	}
	if sorocaba := ibge.Neighbors("3552205", 3); len(sorocaba) != 3 || sorocaba[0].Code != "3557006" {
		t.Errorf("Neighbors(Sorocaba, 3) = %v, want Votorantim first", codes(sorocaba))
	}

	// Brasília's nearest seats are all in Goiás: the neighbours cross the
	// border of the unit.
	for _, m := range ibge.Neighbors("5300108", 5) {
		if m.UF != "GO" {
			t.Errorf("Neighbors(Brasília) lists %s", m.Label())
		}
	}

	// In order of distance, without the municipality itself, for any n.
	origin, _ := ibge.ByCode("3552205")
	for _, n := range []int{1, 8, 64, 65, 200, 6000} {
		list := ibge.Neighbors(origin.Code, n)
		if want := min(n, 5570); len(list) != want {
			t.Errorf("Neighbors(Sorocaba, %d) = %d rows, want %d", n, len(list), want)
		}
		last := 0.0
		for _, m := range list {
			if m.Code == origin.Code {
				t.Errorf("Neighbors(Sorocaba, %d) lists Sorocaba", n)
			}
			d := origin.DistanceKm(m.Latitude, m.Longitude)
			if d < last {
				t.Errorf("Neighbors(Sorocaba, %d): %s at %.3f km after one at %.3f km", n, m.Label(), d, last)
			}
			last = d
		}
	}
	if short, long := ibge.Neighbors(origin.Code, 64), ibge.Neighbors(origin.Code, 65); !slices.Equal(codes(short), codes(long[:64])) {
		t.Error("the 64 nearest and the first 64 of the 65 nearest differ")
	}

	for _, missing := range []string{"", "0000000", "Sorocaba"} {
		if got := ibge.Neighbors(missing, 5); got != nil {
			t.Errorf("Neighbors(%q) = %v", missing, codes(got))
		}
	}
	if got := ibge.Neighbors("3552205", 0); got != nil {
		t.Errorf("Neighbors(Sorocaba, 0) = %v", codes(got))
	}

	near := ibge.Near(origin.Latitude, origin.Longitude, 4)
	if len(near) != 4 || near[0].Code != origin.Code || !slices.Equal(codes(near[1:]), codes(ibge.Neighbors(origin.Code, 3))) {
		t.Errorf("Near(seat of Sorocaba, 4) = %v", codes(near))
	}
	if got := ibge.Near(origin.Latitude, origin.Longitude, 0); got != nil {
		t.Errorf("Near with n 0 = %v", codes(got))
	}
}

func BenchmarkNearest(b *testing.B) {
	ibge.Municipalities()
	for b.Loop() {
		ibge.Nearest(-23.4780, -47.4900)
	}
}

func BenchmarkNeighbors(b *testing.B) {
	ibge.Municipalities()
	for b.Loop() {
		ibge.Neighbors("3552205", 8)
	}
}

func FuzzNearest(f *testing.F) {
	for _, seed := range [][2]float64{{-23.478, -47.49}, {0, 0}, {90, 180}, {-90, -180}, {91, 0}, {math.NaN(), 0}} {
		f.Add(seed[0], seed[1])
	}
	f.Fuzz(func(t *testing.T, lat, lon float64) {
		onEarth := lat >= -90 && lat <= 90 && lon >= -180 && lon <= 180
		m, ok := ibge.Nearest(lat, lon)
		if ok != onEarth {
			t.Fatalf("Nearest(%v, %v) ok = %v, want %v", lat, lon, ok, onEarth)
		}
		if !ok {
			return
		}
		d := m.DistanceKm(lat, lon)
		if math.IsNaN(d) || d < 0 || d > math.Pi*6371.0088+1e-9 {
			t.Fatalf("Nearest(%v, %v) = %s at %v km", lat, lon, m.Label(), d)
		}
	})
}
