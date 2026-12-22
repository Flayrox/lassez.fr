package nodes

import "testing"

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
