export interface DepartmentMeta {
  code: string;
  name: string;
  slug: string;
  region: string;
  inPrep: string;
}

export const REGION_ORDER = [
  'Île-de-France',
  'Auvergne-Rhône-Alpes',
  'Bourgogne-Franche-Comté',
  'Bretagne',
  'Centre-Val de Loire',
  'Corse',
  'Grand Est',
  'Hauts-de-France',
  'Normandie',
  'Nouvelle-Aquitaine',
  'Occitanie',
  'Pays de la Loire',
  "Provence-Alpes-Côte d'Azur",
  'Outre-mer',
] as const;

export const ALL_DEPARTMENTS: readonly DepartmentMeta[] = [
  { code: '01', name: 'Ain', slug: '01-ain', region: 'Auvergne-Rhône-Alpes', inPrep: "dans l'Ain" },
  { code: '02', name: 'Aisne', slug: '02-aisne', region: 'Hauts-de-France', inPrep: "dans l'Aisne" },
  { code: '03', name: 'Allier', slug: '03-allier', region: 'Auvergne-Rhône-Alpes', inPrep: "dans l'Allier" },
  { code: '04', name: 'Alpes-de-Haute-Provence', slug: '04-alpes-de-haute-provence', region: "Provence-Alpes-Côte d'Azur", inPrep: 'dans les Alpes-de-Haute-Provence' },
  { code: '05', name: 'Hautes-Alpes', slug: '05-hautes-alpes', region: "Provence-Alpes-Côte d'Azur", inPrep: 'dans les Hautes-Alpes' },
  { code: '06', name: 'Alpes-Maritimes', slug: '06-alpes-maritimes', region: "Provence-Alpes-Côte d'Azur", inPrep: 'dans les Alpes-Maritimes' },
  { code: '07', name: 'Ardèche', slug: '07-ardeche', region: 'Auvergne-Rhône-Alpes', inPrep: 'en Ardèche' },
  { code: '08', name: 'Ardennes', slug: '08-ardennes', region: 'Grand Est', inPrep: 'dans les Ardennes' },
  { code: '09', name: 'Ariège', slug: '09-ariege', region: 'Occitanie', inPrep: 'en Ariège' },
  { code: '10', name: 'Aube', slug: '10-aube', region: 'Grand Est', inPrep: "dans l'Aube" },
  { code: '11', name: 'Aude', slug: '11-aude', region: 'Occitanie', inPrep: "dans l'Aude" },
  { code: '12', name: 'Aveyron', slug: '12-aveyron', region: 'Occitanie', inPrep: "dans l'Aveyron" },
  { code: '13', name: 'Bouches-du-Rhône', slug: '13-bouches-du-rhone', region: "Provence-Alpes-Côte d'Azur", inPrep: 'dans les Bouches-du-Rhône' },
  { code: '14', name: 'Calvados', slug: '14-calvados', region: 'Normandie', inPrep: 'dans le Calvados' },
  { code: '15', name: 'Cantal', slug: '15-cantal', region: 'Auvergne-Rhône-Alpes', inPrep: 'dans le Cantal' },
  { code: '16', name: 'Charente', slug: '16-charente', region: 'Nouvelle-Aquitaine', inPrep: 'en Charente' },
  { code: '17', name: 'Charente-Maritime', slug: '17-charente-maritime', region: 'Nouvelle-Aquitaine', inPrep: 'en Charente-Maritime' },
  { code: '18', name: 'Cher', slug: '18-cher', region: 'Centre-Val de Loire', inPrep: 'dans le Cher' },
  { code: '19', name: 'Corrèze', slug: '19-correze', region: 'Nouvelle-Aquitaine', inPrep: 'en Corrèze' },
  { code: '2A', name: 'Corse-du-Sud', slug: '2a-corse-du-sud', region: 'Corse', inPrep: 'en Corse-du-Sud' },
  { code: '2B', name: 'Haute-Corse', slug: '2b-haute-corse', region: 'Corse', inPrep: 'en Haute-Corse' },
  { code: '21', name: "Côte-d'Or", slug: '21-cote-d-or', region: 'Bourgogne-Franche-Comté', inPrep: "en Côte-d'Or" },
  { code: '22', name: "Côtes-d'Armor", slug: '22-cotes-d-armor', region: 'Bretagne', inPrep: "dans les Côtes-d'Armor" },
  { code: '23', name: 'Creuse', slug: '23-creuse', region: 'Nouvelle-Aquitaine', inPrep: 'en Creuse' },
  { code: '24', name: 'Dordogne', slug: '24-dordogne', region: 'Nouvelle-Aquitaine', inPrep: 'en Dordogne' },
  { code: '25', name: 'Doubs', slug: '25-doubs', region: 'Bourgogne-Franche-Comté', inPrep: 'dans le Doubs' },
  { code: '26', name: 'Drôme', slug: '26-drome', region: 'Auvergne-Rhône-Alpes', inPrep: 'dans la Drôme' },
  { code: '27', name: 'Eure', slug: '27-eure', region: 'Normandie', inPrep: "dans l'Eure" },
  { code: '28', name: 'Eure-et-Loir', slug: '28-eure-et-loir', region: 'Centre-Val de Loire', inPrep: 'en Eure-et-Loir' },
  { code: '29', name: 'Finistère', slug: '29-finistere', region: 'Bretagne', inPrep: 'dans le Finistère' },
  { code: '30', name: 'Gard', slug: '30-gard', region: 'Occitanie', inPrep: 'dans le Gard' },
  { code: '31', name: 'Haute-Garonne', slug: '31-haute-garonne', region: 'Occitanie', inPrep: 'en Haute-Garonne' },
  { code: '32', name: 'Gers', slug: '32-gers', region: 'Occitanie', inPrep: 'dans le Gers' },
  { code: '33', name: 'Gironde', slug: '33-gironde', region: 'Nouvelle-Aquitaine', inPrep: 'en Gironde' },
  { code: '34', name: 'Hérault', slug: '34-herault', region: 'Occitanie', inPrep: "dans l'Hérault" },
  { code: '35', name: 'Ille-et-Vilaine', slug: '35-ille-et-vilaine', region: 'Bretagne', inPrep: 'en Ille-et-Vilaine' },
  { code: '36', name: 'Indre', slug: '36-indre', region: 'Centre-Val de Loire', inPrep: "dans l'Indre" },
  { code: '37', name: 'Indre-et-Loire', slug: '37-indre-et-loire', region: 'Centre-Val de Loire', inPrep: 'en Indre-et-Loire' },
  { code: '38', name: 'Isère', slug: '38-isere', region: 'Auvergne-Rhône-Alpes', inPrep: 'en Isère' },
  { code: '39', name: 'Jura', slug: '39-jura', region: 'Bourgogne-Franche-Comté', inPrep: 'dans le Jura' },
  { code: '40', name: 'Landes', slug: '40-landes', region: 'Nouvelle-Aquitaine', inPrep: 'dans les Landes' },
  { code: '41', name: 'Loir-et-Cher', slug: '41-loir-et-cher', region: 'Centre-Val de Loire', inPrep: 'en Loir-et-Cher' },
  { code: '42', name: 'Loire', slug: '42-loire', region: 'Auvergne-Rhône-Alpes', inPrep: 'dans la Loire' },
  { code: '43', name: 'Haute-Loire', slug: '43-haute-loire', region: 'Auvergne-Rhône-Alpes', inPrep: 'en Haute-Loire' },
  { code: '44', name: 'Loire-Atlantique', slug: '44-loire-atlantique', region: 'Pays de la Loire', inPrep: 'en Loire-Atlantique' },
  { code: '45', name: 'Loiret', slug: '45-loiret', region: 'Centre-Val de Loire', inPrep: 'dans le Loiret' },
  { code: '46', name: 'Lot', slug: '46-lot', region: 'Occitanie', inPrep: 'dans le Lot' },
  { code: '47', name: 'Lot-et-Garonne', slug: '47-lot-et-garonne', region: 'Nouvelle-Aquitaine', inPrep: 'en Lot-et-Garonne' },
  { code: '48', name: 'Lozère', slug: '48-lozere', region: 'Occitanie', inPrep: 'en Lozère' },
  { code: '49', name: 'Maine-et-Loire', slug: '49-maine-et-loire', region: 'Pays de la Loire', inPrep: 'en Maine-et-Loire' },
  { code: '50', name: 'Manche', slug: '50-manche', region: 'Normandie', inPrep: 'dans la Manche' },
  { code: '51', name: 'Marne', slug: '51-marne', region: 'Grand Est', inPrep: 'dans la Marne' },
  { code: '52', name: 'Haute-Marne', slug: '52-haute-marne', region: 'Grand Est', inPrep: 'en Haute-Marne' },
  { code: '53', name: 'Mayenne', slug: '53-mayenne', region: 'Pays de la Loire', inPrep: 'en Mayenne' },
  { code: '54', name: 'Meurthe-et-Moselle', slug: '54-meurthe-et-moselle', region: 'Grand Est', inPrep: 'en Meurthe-et-Moselle' },
  { code: '55', name: 'Meuse', slug: '55-meuse', region: 'Grand Est', inPrep: 'dans la Meuse' },
  { code: '56', name: 'Morbihan', slug: '56-morbihan', region: 'Bretagne', inPrep: 'dans le Morbihan' },
  { code: '57', name: 'Moselle', slug: '57-moselle', region: 'Grand Est', inPrep: 'en Moselle' },
  { code: '58', name: 'Nièvre', slug: '58-nievre', region: 'Bourgogne-Franche-Comté', inPrep: 'dans la Nièvre' },
  { code: '59', name: 'Nord', slug: '59-nord', region: 'Hauts-de-France', inPrep: 'dans le Nord' },
  { code: '60', name: 'Oise', slug: '60-oise', region: 'Hauts-de-France', inPrep: "dans l'Oise" },
  { code: '61', name: 'Orne', slug: '61-orne', region: 'Normandie', inPrep: "dans l'Orne" },
  { code: '62', name: 'Pas-de-Calais', slug: '62-pas-de-calais', region: 'Hauts-de-France', inPrep: 'dans le Pas-de-Calais' },
  { code: '63', name: 'Puy-de-Dôme', slug: '63-puy-de-dome', region: 'Auvergne-Rhône-Alpes', inPrep: 'dans le Puy-de-Dôme' },
  { code: '64', name: 'Pyrénées-Atlantiques', slug: '64-pyrenees-atlantiques', region: 'Nouvelle-Aquitaine', inPrep: 'dans les Pyrénées-Atlantiques' },
  { code: '65', name: 'Hautes-Pyrénées', slug: '65-hautes-pyrenees', region: 'Occitanie', inPrep: 'dans les Hautes-Pyrénées' },
  { code: '66', name: 'Pyrénées-Orientales', slug: '66-pyrenees-orientales', region: 'Occitanie', inPrep: 'dans les Pyrénées-Orientales' },
  { code: '67', name: 'Bas-Rhin', slug: '67-bas-rhin', region: 'Grand Est', inPrep: 'dans le Bas-Rhin' },
  { code: '68', name: 'Haut-Rhin', slug: '68-haut-rhin', region: 'Grand Est', inPrep: 'dans le Haut-Rhin' },
  { code: '69', name: 'Rhône', slug: '69-rhone', region: 'Auvergne-Rhône-Alpes', inPrep: 'dans le Rhône' },
  { code: '70', name: 'Haute-Saône', slug: '70-haute-saone', region: 'Bourgogne-Franche-Comté', inPrep: 'en Haute-Saône' },
  { code: '71', name: 'Saône-et-Loire', slug: '71-saone-et-loire', region: 'Bourgogne-Franche-Comté', inPrep: 'en Saône-et-Loire' },
  { code: '72', name: 'Sarthe', slug: '72-sarthe', region: 'Pays de la Loire', inPrep: 'en Sarthe' },
  { code: '73', name: 'Savoie', slug: '73-savoie', region: 'Auvergne-Rhône-Alpes', inPrep: 'en Savoie' },
  { code: '74', name: 'Haute-Savoie', slug: '74-haute-savoie', region: 'Auvergne-Rhône-Alpes', inPrep: 'en Haute-Savoie' },
  { code: '75', name: 'Paris', slug: '75-paris', region: 'Île-de-France', inPrep: 'à Paris' },
  { code: '76', name: 'Seine-Maritime', slug: '76-seine-maritime', region: 'Normandie', inPrep: 'en Seine-Maritime' },
  { code: '77', name: 'Seine-et-Marne', slug: '77-seine-et-marne', region: 'Île-de-France', inPrep: 'en Seine-et-Marne' },
  { code: '78', name: 'Yvelines', slug: '78-yvelines', region: 'Île-de-France', inPrep: 'dans les Yvelines' },
  { code: '79', name: 'Deux-Sèvres', slug: '79-deux-sevres', region: 'Nouvelle-Aquitaine', inPrep: 'dans les Deux-Sèvres' },
  { code: '80', name: 'Somme', slug: '80-somme', region: 'Hauts-de-France', inPrep: 'dans la Somme' },
  { code: '81', name: 'Tarn', slug: '81-tarn', region: 'Occitanie', inPrep: 'dans le Tarn' },
  { code: '82', name: 'Tarn-et-Garonne', slug: '82-tarn-et-garonne', region: 'Occitanie', inPrep: 'en Tarn-et-Garonne' },
  { code: '83', name: 'Var', slug: '83-var', region: "Provence-Alpes-Côte d'Azur", inPrep: 'dans le Var' },
  { code: '84', name: 'Vaucluse', slug: '84-vaucluse', region: "Provence-Alpes-Côte d'Azur", inPrep: 'dans le Vaucluse' },
  { code: '85', name: 'Vendée', slug: '85-vendee', region: 'Pays de la Loire', inPrep: 'en Vendée' },
  { code: '86', name: 'Vienne', slug: '86-vienne', region: 'Nouvelle-Aquitaine', inPrep: 'dans la Vienne' },
  { code: '87', name: 'Haute-Vienne', slug: '87-haute-vienne', region: 'Nouvelle-Aquitaine', inPrep: 'en Haute-Vienne' },
  { code: '88', name: 'Vosges', slug: '88-vosges', region: 'Grand Est', inPrep: 'dans les Vosges' },
  { code: '89', name: 'Yonne', slug: '89-yonne', region: 'Bourgogne-Franche-Comté', inPrep: "dans l'Yonne" },
  { code: '90', name: 'Territoire de Belfort', slug: '90-territoire-de-belfort', region: 'Bourgogne-Franche-Comté', inPrep: 'dans le Territoire de Belfort' },
  { code: '91', name: 'Essonne', slug: '91-essonne', region: 'Île-de-France', inPrep: "dans l'Essonne" },
  { code: '92', name: 'Hauts-de-Seine', slug: '92-hauts-de-seine', region: 'Île-de-France', inPrep: 'dans les Hauts-de-Seine' },
  { code: '93', name: 'Seine-Saint-Denis', slug: '93-seine-saint-denis', region: 'Île-de-France', inPrep: 'en Seine-Saint-Denis' },
  { code: '94', name: 'Val-de-Marne', slug: '94-val-de-marne', region: 'Île-de-France', inPrep: 'dans le Val-de-Marne' },
  { code: '95', name: "Val-d'Oise", slug: '95-val-d-oise', region: 'Île-de-France', inPrep: "dans le Val-d'Oise" },
  { code: '971', name: 'Guadeloupe', slug: '971-guadeloupe', region: 'Outre-mer', inPrep: 'en Guadeloupe' },
  { code: '972', name: 'Martinique', slug: '972-martinique', region: 'Outre-mer', inPrep: 'en Martinique' },
  { code: '973', name: 'Guyane', slug: '973-guyane', region: 'Outre-mer', inPrep: 'en Guyane' },
  { code: '974', name: 'La Réunion', slug: '974-la-reunion', region: 'Outre-mer', inPrep: 'à La Réunion' },
  { code: '975', name: 'Saint-Pierre-et-Miquelon', slug: '975-saint-pierre-et-miquelon', region: 'Outre-mer', inPrep: 'à Saint-Pierre-et-Miquelon' },
  { code: '976', name: 'Mayotte', slug: '976-mayotte', region: 'Outre-mer', inPrep: 'à Mayotte' },
  { code: '988', name: 'Nouvelle-Calédonie', slug: '988-nouvelle-caledonie', region: 'Outre-mer', inPrep: 'en Nouvelle-Calédonie' },
];

const DEPT_BY_CODE = new Map<string, DepartmentMeta>(
  ALL_DEPARTMENTS.map((d) => [d.code.toUpperCase(), d])
);
const DEPT_BY_SLUG = new Map<string, DepartmentMeta>(
  ALL_DEPARTMENTS.map((d) => [d.slug.toLowerCase(), d])
);

export function getDepartmentByCode(code?: string | null): DepartmentMeta | undefined {
  if (!code) return undefined;
  return DEPT_BY_CODE.get(code.trim().toUpperCase());
}

export function getDepartmentBySlug(slug?: string | null): DepartmentMeta | undefined {
  if (!slug) return undefined;
  const clean = slug.trim().toLowerCase();
  return DEPT_BY_SLUG.get(clean) || DEPT_BY_CODE.get(clean.toUpperCase());
}

export function getDepartmentsGroupedByRegion(
  presentCodes?: Set<string>
): Array<{ region: string; departments: DepartmentMeta[] }> {
  const byRegion = new Map<string, DepartmentMeta[]>();
  for (const r of REGION_ORDER) {
    byRegion.set(r, []);
  }
  for (const dept of ALL_DEPARTMENTS) {
    if (presentCodes && presentCodes.size > 0 && !presentCodes.has(dept.code.toUpperCase())) {
      continue;
    }
    const list = byRegion.get(dept.region);
    if (list) list.push(dept);
  }
  return REGION_ORDER.map((region) => ({
    region,
    departments: (byRegion.get(region) || []).slice(),
  })).filter((g) => g.departments.length > 0);
}

export function getSiblingDepartments(code: string): DepartmentMeta[] {
  const dept = getDepartmentByCode(code);
  if (!dept) return [];
  return ALL_DEPARTMENTS.filter((d) => d.region === dept.region && d.code !== dept.code);
}

export function slugifyText(text: string): string {
  return text
    .normalize('NFD')
    .replace(/[\u0300-\u036f]/g, '')
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, '-')
    .replace(/^-+|-+$/g, '');
}

export function buildCommuneSlug(ville: string, insee5: string): string {
  const base = slugifyText(ville) || 'commune';
  return `${base}-${insee5.trim().toLowerCase()}`;
}

export function extractInsee5FromCommuneSlug(slug: string): string | null {
  const clean = slug.trim().toLowerCase();
  const m = clean.match(/-([0-9]{5}|2[ab][0-9]{3})$/);
  if (m) return m[1].toUpperCase();
  if (/^([0-9]{5}|2[ab][0-9]{3})$/.test(clean)) return clean.toUpperCase();
  return null;
}

export function buildDeptHref(electionSlug: string, deptCode: string): string {
  const dept = getDepartmentByCode(deptCode);
  const seg = dept ? dept.slug : deptCode.trim().toLowerCase();
  return `/elections/${electionSlug}/${seg}`;
}

export function buildCommuneHref(
  electionSlug: string,
  deptCode: string,
  ville: string,
  insee5: string
): string {
  const dept = getDepartmentByCode(deptCode);
  const deptSeg = dept ? dept.slug : deptCode.trim().toLowerCase();
  return `/elections/${electionSlug}/${deptSeg}/${buildCommuneSlug(ville, insee5)}`;
}

export interface NuanceMeta {
  code: string;
  label: string;
  shortLabel: string;
  family: string;
  color: string;
}

const NUANCE_MAP: Record<string, NuanceMeta> = {
  LFI: { code: 'LFI', label: 'La France insoumise', shortLabel: 'LFI', family: 'Gauche', color: '#C81700' },
  LUG: { code: 'LUG', label: 'Union de la gauche', shortLabel: 'UG', family: 'Gauche', color: '#E11D48' },
  LSOC: { code: 'LSOC', label: 'Parti socialiste', shortLabel: 'PS', family: 'Gauche', color: '#E11D48' },
  LCOM: { code: 'LCOM', label: 'Parti communiste', shortLabel: 'PCF', family: 'Gauche', color: '#B91C1C' },
  LDVG: { code: 'LDVG', label: 'Divers gauche', shortLabel: 'DVG', family: 'Gauche', color: '#E11D48' },
  LEXG: { code: 'LEXG', label: 'Extrême gauche', shortLabel: 'EXG', family: 'Gauche', color: '#991B1B' },
  LVEC: { code: 'LVEC', label: 'Les Écologistes', shortLabel: 'Écolos', family: 'Écologie', color: '#15803D' },
  LECO: { code: 'LECO', label: 'Écologiste', shortLabel: 'Éco.', family: 'Écologie', color: '#15803D' },
  LUC: { code: 'LUC', label: 'Union du centre', shortLabel: 'UC', family: 'Centre', color: '#D97706' },
  LDVC: { code: 'LDVC', label: 'Divers centre', shortLabel: 'DVC', family: 'Centre', color: '#D97706' },
  LUDI: { code: 'LUDI', label: 'Union des démocrates et indépendants', shortLabel: 'UDI', family: 'Centre', color: '#D97706' },
  LLR: { code: 'LLR', label: 'Les Républicains', shortLabel: 'LR', family: 'Droite', color: '#1D4ED8' },
  LUD: { code: 'LUD', label: 'Union de la droite', shortLabel: 'UD', family: 'Droite', color: '#1D4ED8' },
  LDVD: { code: 'LDVD', label: 'Divers droite', shortLabel: 'DVD', family: 'Droite', color: '#1D4ED8' },
  LRN: { code: 'LRN', label: 'Rassemblement national', shortLabel: 'RN', family: 'Extrême droite', color: '#1E293B' },
  LUDR: { code: 'LUDR', label: 'Union des droites (UDR)', shortLabel: 'UDR', family: 'Extrême droite', color: '#1E293B' },
  LUXD: { code: 'LUXD', label: "Union de l'extrême droite", shortLabel: 'UXD', family: 'Extrême droite', color: '#1E293B' },
  LEXD: { code: 'LEXD', label: 'Extrême droite', shortLabel: 'EXD', family: 'Extrême droite', color: '#1E293B' },
  LREG: { code: 'LREG', label: 'Régionaliste', shortLabel: 'Rég.', family: 'Régionaliste', color: '#7C3AED' },
  LDIV: { code: 'LDIV', label: 'Divers / sans étiquette', shortLabel: 'DIV', family: 'Divers', color: '#6B7280' },
};

export function getNuanceMeta(code?: string | null): NuanceMeta {
  const clean = (code || '').trim().toUpperCase();
  if (clean && NUANCE_MAP[clean]) return NUANCE_MAP[clean];
  return {
    code: clean || 'LDIV',
    label: clean ? clean : 'Sans nuance officielle',
    shortLabel: clean ? clean : 'NC',
    family: 'Divers',
    color: '#6B7280',
  };
}

const PRESERVED_ACRONYMS = new Set([
  'LFI', 'PS', 'PCF', 'RN', 'LR', 'EELV', 'NFP', 'UDR', 'MODEM', 'LO', 'NPA', 'PRG', 'UDI', 'DVC', 'DVG', 'DVD', 'LUG', 'LUD',
]);

function toTitleWord(word: string, isFirst: boolean): string {
  const upper = word.toUpperCase();
  if (PRESERVED_ACRONYMS.has(upper)) return upper;
  const lower = word.toLowerCase();
  const smallWords = new Set(['de', 'du', 'des', 'la', 'le', 'les', 'et', 'en', 'au', 'aux', 'pour', 'par', 'sur', 'avec', 'dans', 'à', 'a', 'ou', 'un', 'une', 'd', 'l']);
  if (!isFirst && smallWords.has(lower)) return lower;
  return lower.charAt(0).toUpperCase() + lower.slice(1);
}

function smartTitlePhrase(text: string): string {
  const trimmed = text.trim();
  if (!trimmed) return '';
  const letters = trimmed.replace(/[^A-Za-zÀ-ÖØ-öø-ÿ]/g, '');
  const upperCount = trimmed.replace(/[^A-ZÀ-ÖØ-Þ]/g, '').length;
  const isMostlyUpper = letters.length >= 4 && upperCount / letters.length > 0.7;
  if (!isMostlyUpper) return trimmed;
  return trimmed
    .split(/(\s+|-|'|’)/)
    .map((part, idx) => {
      if (!part || /^(\s+|-|'|’)$/.test(part)) return part;
      return toTitleWord(part, idx === 0);
    })
    .join('');
}

function normalizeCandidatePersonName(name: string): string {
  return name
    .trim()
    .split(/(\s+|-)/)
    .map((part) => {
      if (!part || /^(\s+|-)$/.test(part)) return part;
      const letters = part.replace(/[^A-Za-zÀ-ÖØ-öø-ÿ]/g, '');
      const isAllUpper = letters.length >= 2 && letters === letters.toUpperCase();
      if (!isAllUpper) return part;
      const lower = part.toLowerCase();
      if (lower === 'de' || lower === 'du' || lower === 'des' || lower === 'la' || lower === 'le') {
        return lower;
      }
      return lower.charAt(0).toUpperCase() + lower.slice(1);
    })
    .join('');
}

export function parseCandidateLabel(raw: string): { name: string; listName: string } {
  const clean = (raw || '').trim();
  if (!clean) return { name: 'Liste sans nom', listName: '' };
  const openIdx = clean.indexOf('(');
  if (openIdx > 0 && clean.endsWith(')')) {
    const rawName = clean.slice(0, openIdx).trim();
    const rawList = clean.slice(openIdx + 1, -1).trim();
    return {
      name: normalizeCandidatePersonName(rawName),
      listName: smartTitlePhrase(rawList),
    };
  }
  return { name: normalizeCandidatePersonName(clean), listName: '' };
}

export function formatPct(pct: number): string {
  const val = Number.isFinite(pct) ? pct : 0;
  return `${val.toLocaleString('fr-FR', { minimumFractionDigits: 2, maximumFractionDigits: 2 })} %`;
}

export function formatVotes(voix: number): string {
  const val = Number.isFinite(voix) ? Math.round(voix) : 0;
  return val.toLocaleString('fr-FR');
}

export const BLOCK_META: Record<string, { key: string; label: string; shortLabel: string; color: string }> = {
  left: { key: 'left', label: 'Gauche & Écologistes', shortLabel: 'Gauche & Écolos', color: '#E11D48' },
  center: { key: 'center', label: 'Centre', shortLabel: 'Centre', color: '#D97706' },
  right: { key: 'right', label: 'Droite', shortLabel: 'Droite', color: '#1D4ED8' },
  far_right: { key: 'far_right', label: 'Extrême droite', shortLabel: 'Extrême droite', color: '#1E293B' },
  other: { key: 'other', label: 'Divers & Régionalistes', shortLabel: 'Divers', color: '#6B7280' },
};

export function formatElectionTitlePhrase(label: string): string {
  const trimmed = (label || '').trim();
  if (!trimmed) return '';
  return trimmed.charAt(0).toLowerCase() + trimmed.slice(1);
}

function foldPersonKey(name: string): string {
  return name
    .normalize('NFD')
    .replace(/[\u0300-\u036f]/g, '')
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, ' ')
    .trim();
}

export function computeTour2Deltas(
  rounds: Array<{ tour: number; candidates: Array<{ rank: number; candidat: string; pct: number }> }>
): Map<number, number> {
  const out = new Map<number, number>();
  const r2 = rounds.find((r) => r.tour === 2);
  const r1 = rounds.find((r) => r.tour === 1);
  if (!r2 || !r1) return out;

  const t1ByFull = new Map<string, number>();
  const t1ByLast = new Map<string, number[]>();
  for (const c of r1.candidates) {
    const key = foldPersonKey(parseCandidateLabel(c.candidat).name);
    if (!key) continue;
    t1ByFull.set(key, c.pct);
    const parts = key.split(' ');
    const last = parts[parts.length - 1];
    if (last && last.length >= 3) {
      const list = t1ByLast.get(last) || [];
      list.push(c.pct);
      t1ByLast.set(last, list);
    }
  }

  for (const c of r2.candidates) {
    const key = foldPersonKey(parseCandidateLabel(c.candidat).name);
    if (!key) continue;
    let prev = t1ByFull.get(key);
    if (prev === undefined) {
      const parts = key.split(' ');
      const last = parts[parts.length - 1];
      const matches = last ? t1ByLast.get(last) : undefined;
      if (matches && matches.length === 1) {
        prev = matches[0];
      }
    }
    if (prev !== undefined) {
      out.set(c.rank, Math.round((c.pct - prev) * 100) / 100);
    }
  }
  return out;
}

export function formatDeltaPts(delta: number): string {
  const rounded = Math.round(delta * 100) / 100;
  const sign = rounded > 0 ? '+' : rounded < 0 ? '−' : '';
  const absStr = Math.abs(rounded).toLocaleString('fr-FR', {
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  });
  return `${sign}${absStr} pt${Math.abs(rounded) >= 2 ? 's' : ''}`;
}

export function formatPrimaryPostcode(codes?: string[]): string {
  if (!codes || codes.length === 0) return '';
  return String(codes[0] || '').trim();
}

export function formatPostcodesDisplay(codes?: string[]): string {
  if (!codes || codes.length === 0) return '';
  const clean = codes.map((c) => String(c || '').trim()).filter(Boolean);
  if (clean.length === 0) return '';
  if (clean.length <= 3) return clean.join(', ');
  return `${clean.slice(0, 3).join(', ')} (+${clean.length - 3})`;
}
