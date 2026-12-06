package web

import (
	"regexp"
	"testing"
)

// 6.14.31 : js/fonts_meta.js (toujours chargé) reprend la liste de js/fonts_seed.js (chargé au besoin) sans le contenu
// des polices : mêmes polices, même ordre, mêmes familles (f) et versions (v).
func TestFontsMeta(t *testing.T) {
	seed, err := FS.ReadFile("js/fonts_seed.js")
	if err != nil {
		t.Fatal(err)
	}
	meta, err := FS.ReadFile("js/fonts_meta.js")
	if err != nil {
		t.Fatal(err)
	}
	kv := regexp.MustCompile(`([fv]):\s*(?:"([^"]*)"|'([^']*)'|(\d+))`)
	list := func(re *regexp.Regexp, b []byte) []string {
		var out []string
		for _, m := range re.FindAllSubmatch(b, -1) {
			s := string(m[1]) + string(m[2])
			for _, p := range kv.FindAllSubmatch(m[3], -1) {
				s += "|" + string(p[1]) + "=" + string(p[2]) + string(p[3]) + string(p[4])
			}
			out = append(out, s)
		}
		return out
	}
	// fonts_seed.js : {n:"…",f:"…",d:"data:…",v:5} ; fonts_meta.js : { n: '…', f: '…', v: 5 }
	a := list(regexp.MustCompile(`\{n:"([^"]*)"()((?:,[a-z]:(?:"[^"]*"|\d+))*)\}`), regexp.MustCompile(`,d:"data:[^"]*"`).ReplaceAll(seed, nil))
	b := list(regexp.MustCompile(`\{ n: '([^']*)'()((?:, [a-z]: (?:'[^']*'|\d+))*) \}`), meta)
	if len(a) == 0 || len(a) != len(b) {
		t.Fatalf("%d polices dans fonts_seed.js, %d dans fonts_meta.js", len(a), len(b))
	}
	for i := range a {
		if a[i] != b[i] {
			t.Errorf("police %d : %q dans fonts_seed.js, %q dans fonts_meta.js", i, a[i], b[i])
		}
	}
}
