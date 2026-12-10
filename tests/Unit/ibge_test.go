package unit_test

import (
	"regexp"
	"strings"
	"testing"

	br "github.com/hyz-is/arandu-br"
	"github.com/hyz-is/arandu-br/ibge"
)

// slugShape is what every slug is: lower case ASCII letters and digits in
// words joined by single hyphens.
var slugShape = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

func TestSlugWritesANameAsAnAddress(t *testing.T) {
	t.Parallel()

	for name, want := range map[string]string{
		"São José dos Campos":    "sao-jose-dos-campos",
		"Santa Bárbara d'Oeste":  "santa-barbara-doeste",
		"Santa Bárbara D’Oeste":  "santa-barbara-doeste",
		"Embu-Guaçu":             "embu-guacu",
		"Sant'Ana do Livramento": "santana-do-livramento",
		"Olhos-d'Água":           "olhos-dagua",
		"Brasília":               "brasilia",
		"  Sorocaba, SP  ":       "sorocaba-sp",
		"MOGI DAS CRUZES":        "mogi-das-cruzes",
		"Xangri-lá":              "xangri-la",
		"Itaú de Minas":          "itau-de-minas",
		"Várzea Paulista!!":      "varzea-paulista",
		"--":                     "",
		"":                       "",
	} {
		if got := ibge.Slug(name); got != want {
			t.Errorf("Slug(%q) = %q, want %q", name, got, want)
		}
	}
}

func FuzzSlug(f *testing.F) {
	for _, seed := range []string{"São José dos Campos", "Santa Bárbara d'Oeste", "Embu-Guaçu", "a--b", " ", "ÿ'Ñ-9"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, name string) {
		got := ibge.Slug(name)
		if got != "" && !slugShape.MatchString(got) {
			t.Fatalf("Slug(%q) = %q, which is not a slug", name, got)
		}
		if again := ibge.Slug(got); again != got {
			t.Fatalf("Slug(Slug(%q)) = %q, want %q", name, again, got)
		}
	})
}

// TestTheListIsTheWholeCountry holds the embedded list to what IBGE publishes
// and to the promises the package makes about it, row by row.
func TestTheListIsTheWholeCountry(t *testing.T) {
	t.Parallel()

	states := ibge.States()
	if len(states) != 27 {
		t.Fatalf("%d states, want 27", len(states))
	}
	codeOf := map[br.UF]string{}
	for _, s := range states {
		if !s.UF.Valid() || s.Name != s.UF.Label() || len(s.Code) != 2 || s.Region.Label() == "" {
			t.Errorf("state %+v does not agree with br.UF or has no region", s)
		}
		codeOf[s.UF] = s.Code
	}
	for _, uf := range br.UFValues() {
		if _, ok := ibge.StateOf(uf); !ok {
			t.Errorf("StateOf(%s) finds nothing", uf)
		}
	}

	all := ibge.Municipalities()
	// 5,570 until Boa Esperança do Norte (MT) was installed in 2025.
	if len(all) != 5571 {
		t.Errorf("%d municipalities, want the 5571 IBGE lists", len(all))
	}
	addresses := map[string]bool{}
	perUF := map[br.UF]int{}
	previous := ""
	for _, m := range all {
		if len(m.Code) != 7 || m.Code[:2] != codeOf[m.UF] {
			t.Errorf("%s %s: the code does not start with the code of %s", m.Code, m.Name, m.UF)
		}
		if m.Code <= previous {
			t.Errorf("%s comes after %s: the list is not in the order of the codes", m.Code, previous)
		}
		previous = m.Code
		if m.Slug != ibge.Slug(m.Name) || !slugShape.MatchString(m.Slug) {
			t.Errorf("%s %q: stored slug %q, Slug gives %q", m.Code, m.Name, m.Slug, ibge.Slug(m.Name))
		}
		if want := m.Slug + "-" + strings.ToLower(string(m.UF)); m.SlugUF != want {
			t.Errorf("%s: SlugUF %q, want %q", m.Code, m.SlugUF, want)
		}
		if addresses[m.SlugUF] {
			t.Errorf("two municipalities have the address %s", m.SlugUF)
		}
		addresses[m.SlugUF] = true
		perUF[m.UF]++

		if got, ok := ibge.ByCode(m.Code); !ok || got != m {
			t.Errorf("ByCode(%s) = %+v, %v", m.Code, got, ok)
		}
		if got, ok := ibge.BySlug(m.SlugUF); !ok || got != m {
			t.Errorf("BySlug(%s) = %+v, %v", m.SlugUF, got, ok)
		}
		if got, ok := ibge.Find(m.UF, m.Name); !ok || got != m {
			t.Errorf("Find(%s, %q) = %+v, %v", m.UF, m.Name, got, ok)
		}
	}
	for _, uf := range br.UFValues() {
		in := ibge.MunicipalitiesIn(uf)
		if len(in) != perUF[uf] || len(in) == 0 {
			t.Errorf("MunicipalitiesIn(%s) has %d, the list has %d", uf, len(in), perUF[uf])
		}
		for i := 1; i < len(in); i++ {
			if in[i-1].Slug >= in[i].Slug {
				t.Errorf("MunicipalitiesIn(%s): %s before %s", uf, in[i-1].Slug, in[i].Slug)
			}
		}
	}
	if n := len(ibge.MunicipalitiesIn(br.UFSP)); n != 645 {
		t.Errorf("São Paulo has %d municipalities, want 645", n)
	}
	if ibge.Source() != "https://servicodados.ibge.gov.br/api/v1/localidades/municipios" || ibge.Retrieved() == "" {
		t.Errorf("source %q retrieved %q", ibge.Source(), ibge.Retrieved())
	}
}

func TestTheLookupsFindTheKnownPlaces(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		code, name, slug, slugUF string
		uf                       br.UF
		lat, lon                 float64
	}{
		{"3552205", "Sorocaba", "sorocaba", "sorocaba-sp", br.UFSP, -23.4784, -47.4239},
		{"3549904", "São José dos Campos", "sao-jose-dos-campos", "sao-jose-dos-campos-sp", br.UFSP, -23.1849, -45.8786},
		{"3545803", "Santa Bárbara d'Oeste", "santa-barbara-doeste", "santa-barbara-doeste-sp", br.UFSP, -22.7546, -47.4274},
		{"3515103", "Embu-Guaçu", "embu-guacu", "embu-guacu-sp", br.UFSP, -23.8274, -46.8145},
		{"3550308", "São Paulo", "sao-paulo", "sao-paulo-sp", br.UFSP, -23.5548, -46.579},
		{"5300108", "Brasília", "brasilia", "brasilia-df", br.UFDF, -15.7843, -47.9081},
	} {
		m, ok := ibge.ByCode(tc.code)
		want := ibge.Municipality{
			Code: tc.code, Name: tc.name, UF: tc.uf, Slug: tc.slug, SlugUF: tc.slugUF,
			Latitude: tc.lat, Longitude: tc.lon,
		}
		if !ok || m != want {
			t.Errorf("ByCode(%s) = %+v, %v; want %+v", tc.code, m, ok, want)
		}
		if m.Label() != tc.name+", "+string(tc.uf) {
			t.Errorf("Label = %q", m.Label())
		}
	}

	if m, ok := ibge.Find(br.UFSP, "embu guacu"); !ok || m.Code != "3515103" {
		t.Errorf("Find(SP, embu guacu) = %+v, %v", m, ok)
	}
	if m, ok := ibge.Find(br.UFSP, "SANTA BARBARA D'OESTE"); !ok || m.Code != "3545803" {
		t.Errorf("Find(SP, SANTA BARBARA D'OESTE) = %+v, %v", m, ok)
	}
	if _, ok := ibge.Find(br.UFRJ, "Sorocaba"); ok {
		t.Error("Find(RJ, Sorocaba) found a municipality")
	}
	for _, missing := range []string{"", "0000000", "355220", "Sorocaba"} {
		if _, ok := ibge.ByCode(missing); ok {
			t.Errorf("ByCode(%q) found a municipality", missing)
		}
	}
	for _, missing := range []string{"", "sorocaba", "Sorocaba-SP", "sorocaba-rj", "sorocaba-sp/"} {
		if _, ok := ibge.BySlug(missing); ok {
			t.Errorf("BySlug(%q) found a municipality", missing)
		}
	}
	if _, ok := ibge.StateOf("XX"); ok {
		t.Error("StateOf(XX) found a state")
	}
	if got := ibge.MunicipalitiesIn("XX"); got != nil {
		t.Errorf("MunicipalitiesIn(XX) = %d rows", len(got))
	}
	if s, _ := ibge.StateOf(br.UFSP); s.Code != "35" || s.Region != ibge.RegionSoutheast || s.Region.Label() != "Sudeste" {
		t.Errorf("StateOf(SP) = %+v", s)
	}

	bomJesus := ibge.Lookup("Bom Jesus")
	if len(bomJesus) < 2 {
		t.Errorf("Lookup(Bom Jesus) = %d, want one per unit that has one", len(bomJesus))
	}
	for _, m := range bomJesus {
		if m.Name != "Bom Jesus" {
			t.Errorf("Lookup(Bom Jesus) gave %s", m.Label())
		}
	}
	if got := ibge.Lookup("nowhere at all"); got != nil {
		t.Errorf("Lookup(nowhere at all) = %+v", got)
	}
}

func TestSearchListsWhatACityFieldSuggests(t *testing.T) {
	t.Parallel()

	first := func(query string) string {
		got := ibge.Search(query, 10)
		if len(got) == 0 {
			return ""
		}
		return got[0].SlugUF
	}
	for query, want := range map[string]string{
		"Sorocaba, SP":         "sorocaba-sp",
		"sorocaba":             "sorocaba-sp",
		"SAO JOSE DOS CAMPOS":  "sao-jose-dos-campos-sp",
		"santa barbara doeste": "santa-barbara-doeste-sp",
		"embu guaçu":           "embu-guacu-sp",
		"brasília df":          "brasilia-df",
	} {
		if got := first(query); got != want {
			t.Errorf("Search(%q) starts with %q, want %q", query, got, want)
		}
	}

	// The unit named in the query comes before the same name elsewhere.
	if got := first("bom jesus rs"); got != "bom-jesus-rs" {
		t.Errorf("Search(bom jesus rs) starts with %q", got)
	}

	saoJose := ibge.Search("sao jose", 50)
	if len(saoJose) != 50 {
		t.Fatalf("Search(sao jose, 50) = %d rows", len(saoJose))
	}
	for _, m := range saoJose {
		if !strings.HasPrefix(m.Slug, "sao-jose") {
			t.Errorf("Search(sao jose) lists %s before every name that starts with it", m.Label())
		}
	}

	found := false
	for _, m := range ibge.Search("guacu", 100) {
		found = found || m.SlugUF == "embu-guacu-sp"
	}
	if !found {
		t.Error("Search(guacu) does not list Embu-Guaçu, whose second word starts with it")
	}

	for _, empty := range []string{"", "  ", "'", "-"} {
		if got := ibge.Search(empty, 10); got != nil {
			t.Errorf("Search(%q) = %d rows, want none", empty, len(got))
		}
	}
	if got := ibge.Search("sorocaba", 0); got != nil {
		t.Errorf("Search with limit 0 = %d rows", len(got))
	}
	if got := ibge.Search("zzzzzz", 10); len(got) != 0 {
		t.Errorf("Search(zzzzzz) = %+v", got)
	}
}

func TestTheListsReturnedAreCopies(t *testing.T) {
	t.Parallel()

	all := ibge.Municipalities()
	all[0].Name = "changed"
	if ibge.Municipalities()[0].Name == "changed" {
		t.Error("Municipalities returns the package's own slice")
	}
	in := ibge.MunicipalitiesIn(br.UFSP)
	in[0].Name = "changed"
	if ibge.MunicipalitiesIn(br.UFSP)[0].Name == "changed" {
		t.Error("MunicipalitiesIn returns the package's own slice")
	}
	states := ibge.States()
	states[0].Name = "changed"
	if ibge.States()[0].Name == "changed" {
		t.Error("States returns the package's own slice")
	}
}

func TestRegionLabels(t *testing.T) {
	t.Parallel()

	for region, want := range map[ibge.Region]string{
		ibge.RegionNorth: "Norte", ibge.RegionNortheast: "Nordeste", ibge.RegionSoutheast: "Sudeste",
		ibge.RegionSouth: "Sul", ibge.RegionCentralWest: "Centro-Oeste", "X": "",
	} {
		if got := region.Label(); got != want {
			t.Errorf("Region(%q).Label() = %q, want %q", region, got, want)
		}
	}
}

func BenchmarkSearch(b *testing.B) {
	ibge.Municipalities()
	for b.Loop() {
		ibge.Search("sao jose", 10)
	}
}
