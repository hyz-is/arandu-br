package ibge

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"sync"

	br "github.com/hyz-is/arandu-br"
)

//go:generate go run generate.go -o localities.json

// localitiesJSON is the list IBGE publishes, as generate.go wrote it.
//
//go:embed localities.json
var localitiesJSON []byte

// Municipality is one of the municipalities IBGE lists, the Federal District
// included as Brasília.
type Municipality struct {
	// Code is the seven-digit IBGE code, 3552205 for Sorocaba. Its first two
	// digits are the code of the state.
	Code string `json:"code"`
	// Name is the name as IBGE writes it, accents and apostrophes included:
	// Santa Bárbara d'Oeste.
	Name string `json:"name"`
	// UF is the federative unit the municipality is in.
	UF br.UF `json:"uf"`
	// Slug is the name as an address, santa-barbara-doeste. It is unique in
	// its unit and not across the country: Bom Jesus is in five of them.
	Slug string `json:"slug"`
	// SlugUF is the slug followed by the unit, santa-barbara-doeste-sp, which
	// is unique across the country.
	SlugUF string `json:"slug_uf"`
	// Latitude is the latitude of the seat of the municipality, the city
	// that carries its name, in decimal degrees (SIRGAS 2000, four decimal
	// places, about eleven metres): -23.4784 for Sorocaba. It is negative
	// south of the Equator.
	Latitude float64 `json:"latitude"`
	// Longitude is the longitude of the seat in decimal degrees, negative
	// west of Greenwich: -47.4239 for Sorocaba.
	Longitude float64 `json:"longitude"`
}

// Label is the name followed by the unit, Sorocaba, SP: how a page names a
// municipality where the same name may be in another unit.
func (m Municipality) Label() string { return m.Name + ", " + string(m.UF) }

// Region is one of the five major regions IBGE divides the country into,
// stored as the abbreviation IBGE writes.
type Region string

// The five regions.
const (
	RegionNorth       Region = "N"
	RegionNortheast   Region = "NE"
	RegionSoutheast   Region = "SE"
	RegionSouth       Region = "S"
	RegionCentralWest Region = "CO"
)

// Label is the name of the region, Sudeste for SE, or "" for a value outside
// the five.
func (r Region) Label() string {
	switch r {
	case RegionNorth:
		return "Norte"
	case RegionNortheast:
		return "Nordeste"
	case RegionSoutheast:
		return "Sudeste"
	case RegionSouth:
		return "Sul"
	case RegionCentralWest:
		return "Centro-Oeste"
	}
	return ""
}

// State is one of the twenty-seven federative units as IBGE lists it.
type State struct {
	// Code is the two-digit IBGE code, 35 for São Paulo.
	Code string `json:"code"`
	// UF is the two-letter code.
	UF br.UF `json:"uf"`
	// Name is the name IBGE writes, which is br.UF.Label.
	Name string `json:"name"`
	// Region is the major region the unit is in.
	Region Region `json:"region"`
}

// localities is the embedded file, read once and indexed.
type localities struct {
	Source         string         `json:"source"`
	SeatSource     string         `json:"seat_source"`
	Retrieved      string         `json:"retrieved"`
	States         []State        `json:"states"`
	Municipalities []Municipality `json:"municipalities"`

	byCode   map[string]int
	bySlugUF map[string]int
	byName   map[string][]int
	byUF     map[br.UF][]int
	states   map[br.UF]int
	seats    []radians
}

// load reads the embedded list the first time it is asked for. A list that
// does not read is a package that was released broken, and the tests are what
// keep that from happening, so it panics rather than answering as if the
// country had no municipality.
var load = sync.OnceValue(func() *localities {
	l := new(localities)
	if err := json.Unmarshal(localitiesJSON, l); err != nil {
		panic(fmt.Sprintf("ibge: the embedded localities.json does not read: %v", err))
	}
	l.byCode = make(map[string]int, len(l.Municipalities))
	l.bySlugUF = make(map[string]int, len(l.Municipalities))
	l.byName = make(map[string][]int, len(l.Municipalities))
	l.byUF = make(map[br.UF][]int, len(l.States))
	l.states = make(map[br.UF]int, len(l.States))
	for i, s := range l.States {
		l.states[s.UF] = i
	}
	for i, m := range l.Municipalities {
		l.byCode[m.Code] = i
		l.bySlugUF[m.SlugUF] = i
		l.byName[m.Slug] = append(l.byName[m.Slug], i)
		l.byUF[m.UF] = append(l.byUF[m.UF], i)
	}
	l.seats = make([]radians, len(l.Municipalities))
	for i, m := range l.Municipalities {
		l.seats[i] = toRadians(m.Latitude, m.Longitude)
	}
	for _, list := range l.byUF {
		slices.SortFunc(list, func(a, b int) int {
			return strings.Compare(l.Municipalities[a].Slug, l.Municipalities[b].Slug)
		})
	}
	return l
})

// Source is the address the list was read from.
func Source() string { return load().Source }

// SeatSource is the address the latitude and longitude of the seats were read
// from: the shapefile of IBGE's Localidades do Brasil 2022.
func SeatSource() string { return load().SeatSource }

// Retrieved is the day the list was read from Source and SeatSource, as
// 2006-01-02.
func Retrieved() string { return load().Retrieved }

// Municipalities lists every municipality, in the order of their codes. It
// returns a new slice every time; changing it changes nothing here.
func Municipalities() []Municipality { return slices.Clone(load().Municipalities) }

// MunicipalitiesIn lists the municipalities of a unit in the order of their
// slugs, which is alphabetical with the accents taken off. It is empty for a
// code outside the twenty-seven.
func MunicipalitiesIn(uf br.UF) []Municipality {
	l := load()
	return l.pick(l.byUF[uf])
}

// States lists the twenty-seven units in the order of their IBGE codes, from
// Rondônia (11) to the Federal District (53).
func States() []State { return slices.Clone(load().States) }

// StateOf is the unit with the two-letter code uf.
func StateOf(uf br.UF) (State, bool) {
	l := load()
	i, ok := l.states[uf]
	if !ok {
		return State{}, false
	}
	return l.States[i], true
}

// ByCode is the municipality with the seven-digit IBGE code, written bare:
// 3552205.
func ByCode(code string) (Municipality, bool) {
	l := load()
	i, ok := l.byCode[code]
	if !ok {
		return Municipality{}, false
	}
	return l.Municipalities[i], true
}

// BySlug is the municipality whose SlugUF is slugUF, sorocaba-sp. It reads
// the slug exactly as it is stored: an address that differs from it by a
// capital or an accent is a different address, and the page answers that
// with a redirect or a 404, not with this function.
func BySlug(slugUF string) (Municipality, bool) {
	l := load()
	i, ok := l.bySlugUF[slugUF]
	if !ok {
		return Municipality{}, false
	}
	return l.Municipalities[i], true
}

// Find is the municipality called name in the unit uf, the name compared by
// its Slug: "Santa Barbara D'Oeste", "santa barbara doeste" and
// "Santa Bárbara d'Oeste" in SP are the same place.
func Find(uf br.UF, name string) (Municipality, bool) {
	l := load()
	for _, i := range l.byName[Slug(name)] {
		if l.Municipalities[i].UF == uf {
			return l.Municipalities[i], true
		}
	}
	return Municipality{}, false
}

// Lookup lists every municipality called name, in any unit, compared by its
// Slug and in the order of their codes: Lookup("bom jesus") gives five.
func Lookup(name string) []Municipality {
	l := load()
	return l.pick(l.byName[Slug(name)])
}

// Search lists at most limit municipalities for what a person typed into a
// city field, compared by its Slug, so accents, capitals, apostrophes and
// hyphens do not matter. A query that ends in a unit, "sorocaba sp" or
// "Sorocaba, SP", is looked for with that unit first.
//
// The results come in four groups, and alphabetically by slug, then by unit,
// inside each: the name with its unit, the exact name, the names that start
// with the query, and the names with a word that starts with it. A blank
// query, or a limit below one, lists nothing.
func Search(query string, limit int) []Municipality {
	key := Slug(query)
	if key == "" || limit < 1 {
		return nil
	}
	l := load()

	var exactUF, exact, prefix, word []int
	if i, ok := l.bySlugUF[key]; ok {
		exactUF = append(exactUF, i)
	}
	for i, m := range l.Municipalities {
		switch {
		case len(exactUF) > 0 && exactUF[0] == i:
		case m.Slug == key:
			exact = append(exact, i)
		case strings.HasPrefix(m.Slug, key):
			prefix = append(prefix, i)
		case strings.Contains(m.Slug, "-"+key):
			word = append(word, i)
		}
	}

	out := make([]Municipality, 0, min(limit, len(exactUF)+len(exact)+len(prefix)+len(word)))
	for _, group := range [][]int{exactUF, exact, prefix, word} {
		slices.SortFunc(group, l.alphabetical)
		for _, i := range group {
			if len(out) == limit {
				return out
			}
			out = append(out, l.Municipalities[i])
		}
	}
	return out
}

// alphabetical orders two municipalities by slug, then by unit.
func (l *localities) alphabetical(a, b int) int {
	ma, mb := l.Municipalities[a], l.Municipalities[b]
	if c := strings.Compare(ma.Slug, mb.Slug); c != 0 {
		return c
	}
	return strings.Compare(string(ma.UF), string(mb.UF))
}

// pick copies the municipalities at the given positions.
func (l *localities) pick(positions []int) []Municipality {
	if len(positions) == 0 {
		return nil
	}
	out := make([]Municipality, len(positions))
	for n, i := range positions {
		out[n] = l.Municipalities[i]
	}
	return out
}
