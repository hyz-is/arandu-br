package unit_test

import (
	"testing"

	br "github.com/hyz-is/arandu-br"
)

// TestEveryUnitHasItsPreposition: each of the twenty-seven units reads with
// the preposition Portuguese gives it, and a code outside the set has none.
func TestEveryUnitHasItsPreposition(t *testing.T) {
	want := map[br.UF]string{
		br.UFAC: "do Acre", br.UFAL: "de Alagoas", br.UFAP: "do Amapá", br.UFAM: "do Amazonas",
		br.UFBA: "da Bahia", br.UFCE: "do Ceará", br.UFDF: "do Distrito Federal",
		br.UFES: "do Espírito Santo", br.UFGO: "de Goiás", br.UFMA: "do Maranhão",
		br.UFMT: "do Mato Grosso", br.UFMS: "do Mato Grosso do Sul", br.UFMG: "de Minas Gerais",
		br.UFPA: "do Pará", br.UFPB: "da Paraíba", br.UFPR: "do Paraná", br.UFPE: "de Pernambuco",
		br.UFPI: "do Piauí", br.UFRJ: "do Rio de Janeiro", br.UFRN: "do Rio Grande do Norte",
		br.UFRS: "do Rio Grande do Sul", br.UFRO: "de Rondônia", br.UFRR: "de Roraima",
		br.UFSC: "de Santa Catarina", br.UFSP: "de São Paulo", br.UFSE: "de Sergipe",
		br.UFTO: "do Tocantins",
	}
	if len(want) != len(br.UFValues()) {
		t.Fatalf("the table lists %d units, the set %d", len(want), len(br.UFValues()))
	}
	for _, uf := range br.UFValues() {
		if got := uf.Of(); got != want[uf] {
			t.Errorf("%s.Of() = %q, want %q", uf, got, want[uf])
		}
	}
	if got := br.UF("XX").Of(); got != "" {
		t.Errorf(`UF("XX").Of() = %q, want ""`, got)
	}
}
