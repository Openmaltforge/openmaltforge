package server

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Les fichiers exportés vont dans le dossier Téléchargements, sans remplacer ni sortir du dossier.
func TestTelecharge(t *testing.T) {
	d := t.TempDir()
	Telechargements = d
	defer func() { Telechargements = "" }()
	s := &Server{}
	env := func(nom string, entete bool) int {
		r := httptest.NewRequest(http.MethodPost, "/api/telecharge?nom="+nom, strings.NewReader("abc"))
		if entete {
			r.Header.Set("X-OpenMaltForge", "1")
		}
		w := httptest.NewRecorder()
		s.telecharge(w, r)
		return w.Code
	}
	if c := env("a.pdf", false); c == 200 {
		t.Fatal("écriture acceptée sans l'en-tête X-OpenMaltForge")
	}
	for _, n := range []string{"a.pdf", "a.pdf", "..%2F..%2Fx.xml", ""} {
		if c := env(n, true); c != 200 {
			t.Fatalf("%q : code %d", n, c)
		}
	}
	for _, n := range []string{"a.pdf", "a (1).pdf", "_.._x.xml", "fichier"} {
		if b, err := os.ReadFile(filepath.Join(d, n)); err != nil || string(b) != "abc" {
			t.Errorf("%s : %v", n, err)
		}
	}
	Telechargements = ""
	if c := env("b.pdf", true); c != http.StatusNotFound {
		t.Errorf("sans fenêtre WebKit : code %d", c)
	}
}
