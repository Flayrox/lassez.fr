export interface WireDossier {
  slug: string;
  label: string;
  shortLabel: string;
  description: string;
  terms: string[];
}

export const WIRE_DOSSIERS: WireDossier[] = [
  {
    slug: 'presidentielle-2027',
    label: 'Présidentielle 2027',
    shortLabel: 'Présidentielle 2027',
    description:
      'Suivi en continu de la campagne, des candidatures, des parrainages, des alliances et des sondages pour la présidentielle 2027.',
    terms: [
      'présidentielle 2027',
      'élection présidentielle',
      'candidature 2027',
      'parrainages',
      'mélenchon',
      'bardella',
      'marine le pen',
    ],
  },
  {
    slug: 'palestine',
    label: 'Palestine & Gaza',
    shortLabel: 'Palestine',
    description:
      'Génocide à Gaza, Cisjordanie, droit international, mobilisations et complicité occidentale.',
    terms: [
      'palestine',
      'gaza',
      'israël',
      'cisjordanie',
      'netanyahou',
      'tsahal',
      'rafah',
      'flottille',
    ],
  },
  {
    slug: 'cuba',
    label: 'Cuba',
    shortLabel: 'Cuba',
    description:
      'Siège économique et pétrolier contre Cuba, agressions américaines, guerre informationnelle et solidarité internationale.',
    terms: ['cuba', 'la havane', 'cubain', 'guantanamo'],
  },
  {
    slug: 'iran',
    label: 'Iran',
    shortLabel: 'Iran',
    description:
      'Menaces de guerre et escalades américano-israéliennes contre l’Iran, diplomatie et conséquences régionales.',
    terms: ['iran', 'téhéran', 'iranien'],
  },
  {
    slug: 'extreme-droite',
    label: 'Extrême droite',
    shortLabel: 'Extrême droite',
    description:
      'Rassemblement national, sphère Bolloré, réseaux identitaires, racisme structurel et banalisation médiatique.',
    terms: [
      'extrême droite',
      'rassemblement national',
      'bardella',
      'marine le pen',
      'zemmour',
      'bolloré',
      'cnews',
      'racisme',
      'identitaire',
    ],
  },
  {
    slug: 'police-repression',
    label: 'Police & répression',
    shortLabel: 'Police & répression',
    description:
      'Violences policières, maintien de l’ordre, interpellations et répression des mouvements sociaux et étudiants.',
    terms: [
      'violences policières',
      'répression',
      'préfecture de police',
      'maintien de l’ordre',
      'maintien de l\'ordre',
      'nuñez',
      'brav',
      'lbd',
      'interpellation',
    ],
  },
  {
    slug: 'luttes-sociales',
    label: 'Luttes sociales',
    shortLabel: 'Luttes sociales',
    description:
      'Grèves, salaires, syndicats, services publics, santé, retraites et batailles budgétaires.',
    terms: [
      'grève',
      'cgt',
      'syndicat',
      'smic',
      'salaires',
      'retraites',
      'pouvoir d’achat',
      'pouvoir d\'achat',
      'hôpital',
      'budget 2027',
      'licenciement',
    ],
  },
];

const DOSSIER_BY_SLUG = new Map(WIRE_DOSSIERS.map((d) => [d.slug, d]));

export function getWireDossierBySlug(slug?: string | null): WireDossier | null {
  if (!slug) return null;
  return DOSSIER_BY_SLUG.get(String(slug).trim().toLowerCase()) ?? null;
}
