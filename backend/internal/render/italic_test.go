package render

import (
	"testing"

	"golang.org/x/image/font/opentype"
)

// Regression tests for the export font selection bug: the raster renderer read
// only axes.wght and never looked at fontStyle, so italic runs drew upright and
// fontWeight was ignored. These pin the selection rules without needing a real
// italic font file: the bundled Liberation Sans regular and bold stand in as two
// distinct faces.

func TestParseFontFileName(t *testing.T) {
	cases := []struct {
		base    string
		family  string
		weight  int
		italic  bool
	}{
		{"NotoSansArabic", "NotoSansArabic", 400, false},
		{"NotoSansHebrew-700", "NotoSansHebrew", 700, false},
		{"Plus-Jakarta-Sans-800", "Plus-Jakarta-Sans", 800, false},
		{"Fraunces-Italic", "Fraunces", 400, true},
		{"Fraunces-Italic-700", "Fraunces", 700, true},
		{"Fraunces-700-Italic", "Fraunces-700", 400, true},
		{"Caveat-Italic-400", "Caveat", 400, true},
	}
	for _, c := range cases {
		family, weight, italic := parseFontFileName(c.base)
		if family != c.family || weight != c.weight || italic != c.italic {
			t.Errorf("parseFontFileName(%q) = (%q,%d,%v), want (%q,%d,%v)",
				c.base, family, weight, italic, c.family, c.weight, c.italic)
		}
	}
}

func TestRunWeightPrefersAxesThenFontWeight(t *testing.T) {
	cases := []struct {
		name  string
		style map[string]any
		want  int
	}{
		{"fontWeight only", map[string]any{"fontWeight": 700.0}, 700},
		{"axes wins over fontWeight", map[string]any{"fontWeight": 700.0, "axes": map[string]any{"wght": 500.0}}, 500},
		{"neither set", map[string]any{"fontFamily": "Fraunces"}, 0},
	}
	for _, c := range cases {
		if got := runWeight(c.style); got != c.want {
			t.Errorf("%s: runWeight = %d, want %d", c.name, got, c.want)
		}
	}
}

func TestRunItalicReadsEditorAndAxisForms(t *testing.T) {
	cases := []struct {
		name  string
		style map[string]any
		want  bool
	}{
		{"editor Italic", map[string]any{"fontStyle": "Italic"}, true},
		{"lowercase italic", map[string]any{"fontStyle": "italic"}, true},
		{"Bold Italic", map[string]any{"fontStyle": "Bold Italic"}, true},
		{"oblique", map[string]any{"fontStyle": "Oblique"}, true},
		{"italic flag", map[string]any{"italic": true}, true},
		{"ital axis 1", map[string]any{"axes": map[string]any{"ital": 1.0}}, true},
		{"Regular", map[string]any{"fontStyle": "Regular"}, false},
		{"normal", map[string]any{"fontStyle": "normal"}, false},
		{"empty", map[string]any{}, false},
	}
	for _, c := range cases {
		if got := runItalic(c.style); got != c.want {
			t.Errorf("%s: runItalic = %v, want %v", c.name, got, c.want)
		}
	}
}

func TestItalicFaceSelectionFallsBackToUpright(t *testing.T) {
	upright, err := opentype.Parse(fallbackTTF)
	if err != nil {
		t.Fatal(err)
	}
	slanted, err := opentype.Parse(fallbackBoldTTF)
	if err != nil {
		t.Fatal(err)
	}
	fam := "ItalicTestFamily"
	fontMu.Lock()
	fontReg[fontKey{normFamily(fam), 400, false}] = upright
	fontReg[fontKey{normFamily(fam), 400, true}] = slanted
	fontMu.Unlock()
	defer func() {
		fontMu.Lock()
		delete(fontReg, fontKey{normFamily(fam), 400, false})
		delete(fontReg, fontKey{normFamily(fam), 400, true})
		fontMu.Unlock()
	}()

	if got := lookupFontStyle(fam, 400, true); got != slanted {
		t.Errorf("italic request should use the italic face")
	}
	if got := lookupFontStyle(fam, 400, false); got != upright {
		t.Errorf("upright request should use the upright face")
	}

	// A family with only an upright face: an italic request draws upright.
	solo := "ItalicTestUprightOnly"
	fontMu.Lock()
	fontReg[fontKey{normFamily(solo), 400, false}] = upright
	fontMu.Unlock()
	defer func() {
		fontMu.Lock()
		delete(fontReg, fontKey{normFamily(solo), 400, false})
		fontMu.Unlock()
	}()
	if got := lookupFontStyle(solo, 400, true); got != upright {
		t.Errorf("italic request with no italic face should fall back to the upright face")
	}

	// A family with nothing registered stays nil so the caller can fall back and note it.
	if got := lookupFontStyle("ItalicTestMissing", 400, true); got != nil {
		t.Errorf("unregistered family should return nil")
	}
}
