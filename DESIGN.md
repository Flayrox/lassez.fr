# DESIGN.md — L'Assez (« La Césure Rouge »)

## Concept Card
- **Idea:** L'Assez, c'est le moment où l'on trace un trait net pour dire stop : l'apostrophe-lame rouge (`#DC2620`) fend le grand masthead, cadence le `HeroCarousel`, déclassifie les brèves (`RedactReveal`) et clôt la page dans un footer monumental.
- **Metaphor:** Grand magazine d'investigation contemporain sur presse haute définition (*M Le Magazine* × *Blast* × *Obys* pour l'index vivant).
- **Signature:** Masthead presse 2 niveaux à forte autorité (`RedactReveal` en ruban noir + wordmark XXL + liens `.roll`) + `HeroCarousel` cinéma tendu + Index d'enquêtes plein cadre avec aperçu photo flottant suivi au curseur (`gsap.quickTo`) + ruptures chromatiques franches (champ sombre `FolderFaq` + champ vermillon *Soutenir*).
- **Emotion:** Tension éditoriale, sérieux d'enquête et énergie citoyenne dès la première seconde.
- **Motion verb:** *Trancher & Verrouiller* (`cubic-bezier(0.165, 0.84, 0.44, 1)` et GSAP `power3.out` / `expo.out`).
- **Screenshot:** L'index des enquêtes inversé en noir franc avec la vignette photo flottante au pointeur, ou la Une cinéma sous le grand masthead.

## Art Direction System
- **Palette:**
  - `--ground: #FAFAF8` (blanc galerie lumineux)
  - `--ink: #0B0B0D` (noir d'imprimerie franc)
  - `--muted: #52525B` (gris zinc AA > 7:1)
  - `--line: rgba(11, 11, 13, 0.14)`
  - `--surface: #F0F0EC`
  - `--accent: #C41E1A` / `#DC2620` (vermillon presse vif à vrai peps, contraste blanc assuré sur grand champ `#C41E1A`)
  - `--yellow-mark: #FDE047` (micro-accent slide *Comprendre* sur fond `#0B0B0D`)
- **Typography:**
  - Display : `Cabinet Grotesk` (`700`, `800`, `900`) — tracking négatif `-0.025em` à `-0.045em`
  - Corps & UI : `Switzer` (`400`, `500`, `600`) — corps `16px–17px`, `tabular-nums` pour les dates/compteurs
- **6 Distinct Layout Families (max 1× per page):**
  1. Full-bleed Cinema (`EditorialHeroCarousel`)
  2. Asymmetric 7/5 Pair (Enquête à la une + Fil des révélations)
  3. Full-width Interactive Index + Pointer Preview (`INDEX_INVESTIGATIONS`)
  4. Dark Field (`#0B0B0D`) + Paper Folder Drawer (`FolderFaq`)
  5. Color-Field Split (Lettre du jeudi `WaitlistInput` + Champ Vermillon `#C41E1A`)
  6. Monumental Footer Finale (`L’ASSEZ` XXL)
