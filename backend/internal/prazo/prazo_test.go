package prazo

import "testing"

func TestPrazoSimples(t *testing.T) {
	// Disponibilizado seg 02/03/2026; publicação ter 03; contagem
	// qua 04, qui 05, sex 06, seg 09, ter 10.
	r, err := Calcular("2026-03-02", 5, nil)
	if err != nil {
		t.Fatal(err)
	}
	if r.Publicacao != "2026-03-03" || r.Vencimento != "2026-03-10" {
		t.Fatalf("inesperado: %+v", r)
	}
	if len(r.DiasContados) != 5 {
		t.Fatalf("dias contados: %v", r.DiasContados)
	}
}

func TestPrazoRecessoForense(t *testing.T) {
	// Disponibilizado sex 18/12/2026: recesso 20/12–20/01 suspende;
	// publicação qui 21/01/2027, contagem sex 22, seg 25, ter 26,
	// qua 27, qui 28.
	r, err := Calcular("2026-12-18", 5, nil)
	if err != nil {
		t.Fatal(err)
	}
	if r.Publicacao != "2027-01-21" || r.Vencimento != "2027-01-28" {
		t.Fatalf("inesperado: %+v", r)
	}
}

func TestPrazoFeriadoLocal(t *testing.T) {
	r, err := Calcular("2026-03-02", 5, []string{"2026-03-05"})
	if err != nil {
		t.Fatal(err)
	}
	if r.Vencimento != "2026-03-11" {
		t.Fatalf("feriado local deveria empurrar: %+v", r)
	}
}

func TestPrazoInvalido(t *testing.T) {
	if _, err := Calcular("02/03/2026", 5, nil); err == nil {
		t.Fatal("data fora do formato deveria errar")
	}
	if _, err := Calcular("2026-03-02", 0, nil); err == nil {
		t.Fatal("dias=0 deveria errar")
	}
}
