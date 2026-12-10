//go:build ignore

// generate writes localities.json from IBGE's public localities API and the
// seat of every municipality from IBGE's Localidades do Brasil.
//
//	go generate ./ibge
//	go run generate.go -o localities.json -retrieved 2026-12-09
//
// It is not compiled into the package: the build constraint keeps it out of
// every build, and only go run reads it. It checks what it read before it
// writes anything -- twenty-seven units with the names br.UF.Label holds,
// seven-digit codes that start with the code of their unit, an address that
// no two municipalities share, and one seat inside Brazil for every
// municipality -- so a change at the source is an error here and not a quiet
// change of every city page that reads the list.
//
// The seats come from the attribute table (the .dbf) of the shapefile of
// Localidades do Brasil 2022: the rows whose category is Cidade (Sede
// Municipal, Capital Estadual, Capital Federal), and the state district of
// Fernando de Noronha, which is the one municipality without a Cidade row.
// Their LAT_LOCALI and LONG_LOCAL are decimal degrees in SIRGAS 2000 with four
// decimal places, and are written as they are read.
package main

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"slices"
	"strconv"
	"strings"
	"time"

	br "github.com/hyz-is/arandu-br"
	"github.com/hyz-is/arandu-br/ibge"
)

const (
	statesURL         = "https://servicodados.ibge.gov.br/api/v1/localidades/estados"
	municipalitiesURL = "https://servicodados.ibge.gov.br/api/v1/localidades/municipios"
	seatsURL          = "https://geoftp.ibge.gov.br/organizacao_do_territorio/estrutura_territorial/localidades/Localidades_do_Brasil/2022/Localidades_Brasil_shp.zip"
)

type apiUF struct {
	ID     int    `json:"id"`
	Sigla  string `json:"sigla"`
	Nome   string `json:"nome"`
	Regiao struct {
		Sigla string `json:"sigla"`
	} `json:"regiao"`
}

type apiMunicipality struct {
	ID           int    `json:"id"`
	Nome         string `json:"nome"`
	Microrregiao *struct {
		Mesorregiao *struct {
			UF *apiUF `json:"UF"`
		} `json:"mesorregiao"`
	} `json:"microrregiao"`
	RegiaoImediata *struct {
		RegiaoIntermediaria *struct {
			UF *apiUF `json:"UF"`
		} `json:"regiao-intermediaria"`
	} `json:"regiao-imediata"`
}

// uf is the unit of a municipality. The immediate region is read first: a
// municipality created after the microregions were retired has none.
func (m apiMunicipality) uf() string {
	if r := m.RegiaoImediata; r != nil && r.RegiaoIntermediaria != nil && r.RegiaoIntermediaria.UF != nil {
		return r.RegiaoIntermediaria.UF.Sigla
	}
	if r := m.Microrregiao; r != nil && r.Mesorregiao != nil && r.Mesorregiao.UF != nil {
		return r.Mesorregiao.UF.Sigla
	}
	return ""
}

type output struct {
	Source         string              `json:"source"`
	SeatSource     string              `json:"seat_source"`
	Retrieved      string              `json:"retrieved"`
	States         []ibge.State        `json:"states"`
	Municipalities []ibge.Municipality `json:"municipalities"`
}

func main() {
	out := flag.String("o", "localities.json", "the file to write")
	retrieved := flag.String("retrieved", time.Now().Format(time.DateOnly), "the day the source is read, 2006-01-02")
	flag.Parse()

	if err := run(*out, *retrieved); err != nil {
		fmt.Fprintln(os.Stderr, "generate:", err)
		os.Exit(1)
	}
}

func run(path, retrieved string) error {
	if _, err := time.Parse(time.DateOnly, retrieved); err != nil {
		return fmt.Errorf("-retrieved %q: %w", retrieved, err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	var ufs []apiUF
	if err := fetch(ctx, statesURL, &ufs); err != nil {
		return err
	}
	var municipalities []apiMunicipality
	if err := fetch(ctx, municipalitiesURL, &municipalities); err != nil {
		return err
	}

	seats, err := fetchSeats(ctx)
	if err != nil {
		return err
	}

	doc := output{Source: municipalitiesURL, SeatSource: seatsURL, Retrieved: retrieved}

	codes := map[string]string{}
	for _, u := range ufs {
		uf, err := br.ParseUF(u.Sigla)
		if err != nil {
			return fmt.Errorf("state %d: %w", u.ID, err)
		}
		if u.Nome != uf.Label() {
			return fmt.Errorf("state %s is %q at IBGE and %q in br.UF.Label", uf, u.Nome, uf.Label())
		}
		region := ibge.Region(u.Regiao.Sigla)
		if region.Label() == "" {
			return fmt.Errorf("state %s: unknown region %q", uf, u.Regiao.Sigla)
		}
		code := strconv.Itoa(u.ID)
		if len(code) != 2 {
			return fmt.Errorf("state %s: code %q is not two digits", uf, code)
		}
		codes[u.Sigla] = code
		doc.States = append(doc.States, ibge.State{Code: code, UF: uf, Name: u.Nome, Region: region})
	}
	if len(doc.States) != len(br.UFValues()) {
		return fmt.Errorf("%d states, want %d", len(doc.States), len(br.UFValues()))
	}
	slices.SortFunc(doc.States, func(a, b ibge.State) int { return compare(a.Code, b.Code) })

	seen := map[string]string{}
	for _, m := range municipalities {
		code := strconv.Itoa(m.ID)
		uf := m.uf()
		if len(code) != 7 {
			return fmt.Errorf("municipality %q: code %q is not seven digits", m.Nome, code)
		}
		if codes[uf] == "" || code[:2] != codes[uf] {
			return fmt.Errorf("municipality %s %q: unit %q does not match its code", code, m.Nome, uf)
		}
		slug := ibge.Slug(m.Nome)
		if slug == "" {
			return fmt.Errorf("municipality %s %q has no slug", code, m.Nome)
		}
		slugUF := slug + "-" + string(bytes.ToLower([]byte(uf)))
		if other, taken := seen[slugUF]; taken {
			return fmt.Errorf("municipalities %s and %s share the address %s", other, code, slugUF)
		}
		seen[slugUF] = code
		at, found := seats[code]
		if !found {
			return fmt.Errorf("municipality %s %q has no seat in %s", code, m.Nome, seatsURL)
		}
		if at.name != m.Nome {
			fmt.Fprintf(os.Stderr, "note: %s is %q in the API and %q in the seats; the code joins them\n", code, m.Nome, at.name)
		}
		doc.Municipalities = append(doc.Municipalities, ibge.Municipality{
			Code: code, Name: m.Nome, UF: br.UF(uf), Slug: slug, SlugUF: slugUF,
			Latitude: at.lat, Longitude: at.lon,
		})
	}
	if len(doc.Municipalities) < 5000 {
		return fmt.Errorf("%d municipalities is not the whole country", len(doc.Municipalities))
	}
	slices.SortFunc(doc.Municipalities, func(a, b ibge.Municipality) int { return compare(a.Code, b.Code) })

	body, err := encode(doc)
	if err != nil {
		return err
	}
	if err := os.WriteFile(path, body, 0o644); err != nil {
		return err
	}
	fmt.Printf("%s: %d states, %d municipalities, retrieved %s\n", path, len(doc.States), len(doc.Municipalities), retrieved)
	return nil
}

// encode writes one state and one municipality per line, so a new release of
// the list reads as a diff of the lines that changed.
func encode(doc output) ([]byte, error) {
	var b bytes.Buffer
	line := func(v any) error {
		var one bytes.Buffer
		enc := json.NewEncoder(&one)
		enc.SetEscapeHTML(false)
		if err := enc.Encode(v); err != nil {
			return err
		}
		b.Write(bytes.TrimRight(one.Bytes(), "\n"))
		return nil
	}
	b.WriteString("{\n\"source\": ")
	if err := line(doc.Source); err != nil {
		return nil, err
	}
	b.WriteString(",\n\"seat_source\": ")
	if err := line(doc.SeatSource); err != nil {
		return nil, err
	}
	b.WriteString(",\n\"retrieved\": ")
	if err := line(doc.Retrieved); err != nil {
		return nil, err
	}
	b.WriteString(",\n\"states\": [\n")
	for i, s := range doc.States {
		if err := line(s); err != nil {
			return nil, err
		}
		if i < len(doc.States)-1 {
			b.WriteByte(',')
		}
		b.WriteByte('\n')
	}
	b.WriteString("],\n\"municipalities\": [\n")
	for i, m := range doc.Municipalities {
		if err := line(m); err != nil {
			return nil, err
		}
		if i < len(doc.Municipalities)-1 {
			b.WriteByte(',')
		}
		b.WriteByte('\n')
	}
	b.WriteString("]\n}\n")
	if !json.Valid(b.Bytes()) {
		return nil, errors.New("the file written is not valid JSON")
	}
	return b.Bytes(), nil
}

func compare(a, b string) int {
	if len(a) != len(b) {
		return len(a) - len(b)
	}
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}

func fetch(ctx context.Context, url string, into any) error {
	body, err := download(ctx, url, "application/json")
	if err != nil {
		return err
	}
	if err := json.Unmarshal(body, into); err != nil {
		return fmt.Errorf("%s: %w", url, err)
	}
	return nil
}

func download(ctx context.Context, url, accept string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", accept)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", url, err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: %s", url, res.Status)
	}
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", url, err)
	}
	return body, nil
}

// seat is where a municipality's seat is, and the name it has in the file.
type seat struct {
	name     string
	lat, lon float64
}

// seatCategories are the values of CT_LOCALID that mark a municipality's seat.
var seatCategories = map[string]bool{
	"Cidade": true,
	"Distrito Estadual de Fernando de Noronha": true,
}

// fetchSeats reads the seat of every municipality from the shapefile of
// Localidades do Brasil, keyed by the seven-digit code. A municipality whose
// rows disagree, or whose seat is outside Brazil, is an error.
func fetchSeats(ctx context.Context) (map[string]seat, error) {
	archive, err := download(ctx, seatsURL, "application/zip")
	if err != nil {
		return nil, err
	}
	sum := sha256.Sum256(archive)
	fmt.Fprintf(os.Stderr, "seats: %s, %d bytes, sha256 %s\n", seatsURL, len(archive), hex.EncodeToString(sum[:]))

	files, err := zip.NewReader(bytes.NewReader(archive), int64(len(archive)))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", seatsURL, err)
	}
	var table []byte
	for _, f := range files.File {
		if !strings.EqualFold(path.Ext(f.Name), ".dbf") {
			continue
		}
		r, err := f.Open()
		if err != nil {
			return nil, fmt.Errorf("%s %s: %w", seatsURL, f.Name, err)
		}
		table, err = io.ReadAll(r)
		r.Close()
		if err != nil {
			return nil, fmt.Errorf("%s %s: %w", seatsURL, f.Name, err)
		}
		break
	}
	if table == nil {
		return nil, fmt.Errorf("%s holds no .dbf", seatsURL)
	}

	rows, err := readDBF(table)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", seatsURL, err)
	}
	seats := map[string]seat{}
	for _, row := range rows {
		if !seatCategories[row["CT_LOCALID"]] {
			continue
		}
		code := row["CD_MUN"]
		lat, errLat := strconv.ParseFloat(row["LAT_LOCALI"], 64)
		lon, errLon := strconv.ParseFloat(row["LONG_LOCAL"], 64)
		if errLat != nil || errLon != nil {
			return nil, fmt.Errorf("seat of %s %q: latitude %q, longitude %q do not read", code, row["NM_MUN"], row["LAT_LOCALI"], row["LONG_LOCAL"])
		}
		if lat < -34 || lat > 6 || lon < -74.5 || lon > -28.5 {
			return nil, fmt.Errorf("seat of %s %q at %v, %v is outside Brazil", code, row["NM_MUN"], lat, lon)
		}
		next := seat{name: row["NM_MUN"], lat: lat, lon: lon}
		if known, twice := seats[code]; twice && known != next {
			return nil, fmt.Errorf("seat of %s %q is at %v, %v and at %v, %v", code, next.name, known.lat, known.lon, lat, lon)
		}
		seats[code] = next
	}
	return seats, nil
}

// readDBF reads a dBase III table, the attribute table of a shapefile, into
// one map per record from the field name to its value with the padding
// trimmed. Deleted records are skipped. The text is UTF-8, as the .cpg of
// Localidades do Brasil says.
func readDBF(b []byte) ([]map[string]string, error) {
	if len(b) < 32 {
		return nil, errors.New("the .dbf is shorter than its header")
	}
	count := int(binary.LittleEndian.Uint32(b[4:8]))
	headerLen := int(binary.LittleEndian.Uint16(b[8:10]))
	recordLen := int(binary.LittleEndian.Uint16(b[10:12]))

	type field struct {
		name   string
		length int
	}
	var fields []field
	width := 1 // the deletion flag
	for at := 32; ; at += 32 {
		if at >= len(b) {
			return nil, errors.New("the .dbf field list has no end")
		}
		if b[at] == 0x0D {
			break
		}
		if at+32 > len(b) {
			return nil, errors.New("the .dbf field list is cut short")
		}
		name, _, _ := bytes.Cut(b[at:at+11], []byte{0})
		length := int(b[at+16])
		fields = append(fields, field{name: string(name), length: length})
		width += length
	}
	if width != recordLen {
		return nil, fmt.Errorf("the .dbf fields add up to %d bytes and a record is %d", width, recordLen)
	}
	if headerLen+count*recordLen > len(b) {
		return nil, fmt.Errorf("the .dbf announces %d records and holds fewer", count)
	}

	rows := make([]map[string]string, 0, count)
	for i := range count {
		record := b[headerLen+i*recordLen : headerLen+(i+1)*recordLen]
		if record[0] == '*' {
			continue
		}
		row := make(map[string]string, len(fields))
		at := 1
		for _, f := range fields {
			row[f.name] = strings.TrimSpace(string(record[at : at+f.length]))
			at += f.length
		}
		rows = append(rows, row)
	}
	return rows, nil
}
