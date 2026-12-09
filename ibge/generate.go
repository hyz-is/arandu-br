//go:build ignore

// generate writes localities.json from IBGE's public localities API.
//
//	go generate ./ibge
//	go run generate.go -o localities.json -retrieved 2026-12-09
//
// It is not compiled into the package: the build constraint keeps it out of
// every build, and only go run reads it. It checks what it read before it
// writes anything -- twenty-seven units with the names br.UF.Label holds,
// seven-digit codes that start with the code of their unit, and an address
// that no two municipalities share -- so a change at the source is an error
// here and not a quiet change of every city page that reads the list.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"slices"
	"strconv"
	"time"

	br "github.com/hyz-is/arandu-br"
	"github.com/hyz-is/arandu-br/ibge"
)

const (
	statesURL         = "https://servicodados.ibge.gov.br/api/v1/localidades/estados"
	municipalitiesURL = "https://servicodados.ibge.gov.br/api/v1/localidades/municipios"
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

	doc := output{Source: municipalitiesURL, Retrieved: retrieved}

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
		doc.Municipalities = append(doc.Municipalities, ibge.Municipality{
			Code: code, Name: m.Nome, UF: br.UF(uf), Slug: slug, SlugUF: slugUF,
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
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("%s: %w", url, err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("%s: %s", url, res.Status)
	}
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return fmt.Errorf("%s: %w", url, err)
	}
	if err := json.Unmarshal(body, into); err != nil {
		return fmt.Errorf("%s: %w", url, err)
	}
	return nil
}
