package nodes

import (
	"strings"
	"testing"
)

func TestNeedsFormatRewrite(t *testing.T) {
	cases := []struct {
		name     string
		taxonomy string
		body     string
		want     bool
	}{
		{
			name:     "neutral tribune opener blocked",
			taxonomy: "ALERTE",
			body:     "Dans une tribune publiée par Le Monde, les auteurs alertent sur les universités.",
			want:     true,
		},
		{
			name:     "neutral interview opener blocked",
			taxonomy: "FLASH",
			body:     "Dans un entretien à France Inter, le ministre minimise la menace.",
			want:     true,
		},
		{
			name:     "neutral communique opener blocked",
			taxonomy: "INFO",
			body:     "Dans un communiqué publié ce matin, le ministère ne répond pas sur le fond.",
			want:     true,
		},
		{
			name:     "selon les auteurs blocked",
			taxonomy: "ALERTE",
			body:     "Selon les auteurs, les établissements dépendent de financements révocables.",
			want:     true,
		},
		{
			name:     "valid alerte accepted",
			taxonomy: "ALERTE",
			body:     "🔴 ALERTE INFO !\n\n🚨 LFI VISÉE : MÉLENCHON EXIGE DES COMPTES À NUÑEZ.",
			want:     false,
		},
		{
			name:     "valid flash accepted",
			taxonomy: "FLASH",
			body:     "🚨🇫🇷 FLASH | Le parquet ouvre une enquête après les menaces visant LFI.",
			want:     false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := needsFormatRewrite(tc.taxonomy, tc.body); got != tc.want {
				t.Fatalf("needsFormatRewrite(%q, %q) = %v, want %v", tc.taxonomy, tc.body, got, tc.want)
			}
		})
	}
}

func TestNeedsFormatRewriteExtended(t *testing.T) {
	cases := []struct {
		name     string
		taxonomy string
		body     string
		want     bool
	}{
		{
			name:     "neutral opener after valid alerte header blocked",
			taxonomy: "ALERTE",
			body:     "🔴 ALERTE INFO !\n\nSelon un article publié par Le Monde, la situation inquiète les observateurs.",
			want:     true,
		},
		{
			name:     "neutral opener in body paragraph after header and title blocked",
			taxonomy: "ALERTE",
			body:     "🔴 ALERTE INFO !\n\n🚨 SÉCURITÉ : UN PROJET D'ATTAQUE CONTRE LFI.\n\nSelon Sud Ouest, deux jeunes hommes de 17 et 18 ans ont été écroués.",
			want:     true,
		},
		{
			name:     "bland wikipedia closing blocked",
			taxonomy: "ALERTE",
			body:     "🔴 ALERTE INFO !\n\n🚨 SÉCURITÉ : UN PROJET D'ATTAQUE CONTRE LFI.\n\nLe gouvernement minimise les faits.\n\nCette situation souligne une divergence d'appréciation entre LFI et le ministère.",
			want:     true,
		},
		{
			name:     "decryptage missing header blocked",
			taxonomy: "DECRYPTAGE",
			body:     "Les géants pétroliers déclarent des pertes en France tout en touchant des subventions.",
			want:     true,
		},
		{
			name:     "decryptage valid accepted",
			taxonomy: "DECRYPTAGE",
			body:     "🔎 DÉCRYPTAGE\n\nTotalEnergies multiplie ses bénéfices par quatre pendant l'inflation.",
			want:     false,
		},
		{
			name:     "citation missing marker blocked",
			taxonomy: "CITATION",
			body:     "Jordan Bardella a déclaré hier sur CNews que les jeunes rentraient trop tard sur le marché du travail.",
			want:     true,
		},
		{
			name:     "citation valid accepted",
			taxonomy: "CITATION",
			body:     "⚡️🇫🇷 CITATION - « Les jeunes rentrent trop tard sur le marché du travail », Jordan Bardella.",
			want:     false,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := needsFormatRewrite(tc.taxonomy, tc.body); got != tc.want {
				t.Fatalf("needsFormatRewrite(%q, %q) = %v, want %v", tc.taxonomy, tc.body, got, tc.want)
			}
		})
	}
}

func TestStripMarkdownFences(t *testing.T) {
	in := "```json\n{\"headline\":\"ok\",\"body\":\"test\"}\n```"
	want := `{"headline":"ok","body":"test"}`
	if got := stripMarkdownFences(in); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestHasStackedSourceLists(t *testing.T) {
	cases := []struct {
		name string
		body string
		want bool
	}{
		{
			name: "multi-outlet parentheses rejected",
			body: "🔴 ALERTE INFO !\n\nUn projet d'attentat visait le siège de LFI (Le Monde, Libération).",
			want: true,
		},
		{
			name: "three separate outlet credits rejected",
			body: "🔴 ALERTE INFO !\n\nFait grave (Libération). Réaction vive (TF1 Info). Démenti du parquet (Le JDD).",
			want: true,
		},
		{
			name: "single outlet credit accepted",
			body: "🔴 ALERTE INFO !\n\nDeux suspects mis en examen après le projet visant le siège de LFI (RFI).",
			want: false,
		},
		{
			name: "single le figaro accepted without false double hit",
			body: "🔴 ALERTE INFO !\n\nLa plainte a été classée sans suite par le parquet (Le Figaro).",
			want: false,
		},
		{
			name: "single le jdd accepted without false double hit",
			body: "🔴 ALERTE INFO !\n\nLe parquet antiterroriste dément cette piste (Le JDD).",
			want: false,
		},
		{
			name: "natural inline mention accepted",
			body: "🚨🇫🇷 FLASH | Interrogé sur France Inter, le ministre minimise la menace (RFI).",
			want: false,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := hasStackedSourceLists(tc.body); got != tc.want {
				t.Fatalf("hasStackedSourceLists(%q) = %v, want %v", tc.body, got, tc.want)
			}
		})
	}
}

func TestSanitizeAITics(t *testing.T) {
	in := "🚨 ALERTE — Le ministre se tait – aucune explication — face aux faits."
	got := sanitizeAITics(in)
	if strings.ContainsRune(got, '—') || strings.ContainsRune(got, '–') {
		t.Fatalf("long dash still present: %q", got)
	}
	want := "🚨 ALERTE, Le ministre se tait, aucune explication, face aux faits."
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	multiline := "🔴 ALERTE INFO !\n\nUn projet sérieux — mais un silence total — au ministère.\nDeuxième ligne intacte."
	mgot := sanitizeAITics(multiline)
	if !strings.Contains(mgot, "\n\n") || strings.ContainsRune(mgot, '—') {
		t.Fatalf("multiline corrupted or dash left: %q", mgot)
	}
}
