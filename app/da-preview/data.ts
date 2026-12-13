export interface ArticleItem {
  id: string;
  title: string;
  excerpt: string;
  category: string;
  date: string;
  readTime: string;
  sourcesCount: number;
  image: string;
  author: string;
  body: string[];
  quote: string;
  quoteSource: string;
}

export const HERO_ARTICLES: ArticleItem[] = [
  {
    id: 'subventions-vertes',
    title: 'Subventions vertes : comment trois cabinets privés orientent 420 millions d’argent public',
    excerpt:
      'Pendant six mois, L’Assez a croisé 1 400 délibérations régionales. Des annexes internes montrent que les mêmes acteurs rédigent les critères et conseillent les lauréats.',
    category: 'Enquête',
    date: '12/12/2026',
    readTime: '8 min',
    sourcesCount: 14,
    image: '/da-preview/img/ministry-duotone.jpg',
    author: 'Rédaction L’Assez',
    body: [
      'Tout commence par une ligne discrète dans un compte rendu de commission permanente voté un vendredi soir d’octobre. Sur le papier, il s’agit d’une simple mission d’assistance à maîtrise d’ouvrage pour accompagner la rénovation thermique de trente-deux lycées.',
      'En remontant les cahiers des charges obtenus via quatorze demandes CADA, notre rédaction a constaté que 45 % des points de notation technique reposaient sur une grille propriétaire utilisée par un seul groupement de conseil.',
      'Entre 2023 et 2026, les montants consacrés à ces études préparatoires ont bondi de 38 %, tandis que les services internes des collectivités perdaient près d’un cinquième de leurs ingénieurs titulaires.',
    ],
    quote:
      'On nous a transmis un cahier des charges tellement verrouillé qu’une seule coalition pouvait y répondre.',
    quoteSource: 'Un élu membre de commission d’appel d’offres, entendu par L’Assez',
  },
  {
    id: 'loi-securite',
    title: 'Loi Sécurité : les trois notes internes qui contredisent la version du ministère',
    excerpt:
      'Deux semaines avant le vote en commission, les juristes de la place Beauvau alertaient sur 78 % de faux positifs et le risque constitutionnel du dispositif.',
    category: 'Révélation',
    date: '10/12/2026',
    readTime: '7 min',
    sourcesCount: 9,
    image: '/da-preview/img/paris-defense.jpg',
    author: 'Cellule Investigation',
    body: [
      'Le discours officiel assurait que l’expérimentation de captation automatisée dans les transports avait réduit de moitié les incidents graves. Les tableaux internes que nous publions racontent une tout autre réalité.',
      'Sur les onze mois évalués, 78 % des alertes déclenchées par le logiciel étaient des faux positifs (bagages oubliés, mouvements de foule à l’heure de pointe), mobilisant des patrouilles loin des zones sensibles.',
      'Dans sa note du 14 octobre, la direction des libertés publiques recommandait explicitement de ne pas pérenniser le texte sans audit indépendant. Ce document n’a pas été transmis aux députés.',
    ],
    quote:
      'Les chiffres cités à la tribune ne figurent dans aucune des annexes techniques validées par nos services.',
    quoteSource: 'Un haut fonctionnaire ayant participé à l’évaluation',
  },
  {
    id: 'eau-potable',
    title: 'Eau potable : 312 communes passées sous gestion privée en quatre ans',
    excerpt:
      'Notre cartographie ouverte montre comment les petites régies municipales, étranglées par le coût des analyses de pesticides, cèdent leurs réseaux.',
    category: 'Territoires',
    date: '08/12/2026',
    readTime: '6 min',
    sourcesCount: 18,
    image: '/da-preview/img/hero-collage.jpg',
    author: 'Pôle Données',
    body: [
      'Alors que les arrêtés sécheresse se multiplient dès le mois de mai, une transformation silencieuse redessine la carte de l’eau potable en France : les petites régies publiques cèdent leurs réseaux à des groupes privés.',
      'Notre base ouverte croise les contrats de délégation et les relevés ARS. Dans les deux années suivant la privatisation, la facture médiane grimpe de 19 % sans baisse mesurable des fuites.',
      'Pourtant, plusieurs intercommunalités qui ont mutualisé une régie départementale démontrent qu’une gestion publique transparente reste moins chère et mieux entretenue.',
    ],
    quote:
      'Quand une commune perd la maîtrise de son eau, elle ne retrouve jamais les clés avant trente ans.',
    quoteSource: 'Maire d’une commune d’Occitanie',
  },
];

export const INDEX_INVESTIGATIONS: ArticleItem[] = [
  ...HERO_ARTICLES,
  {
    id: 'presse-regionale',
    title: 'Presse locale : comment trois groupes industriels ont verrouillé 68 % des quotidiens',
    excerpt:
      'Rachats en cascade, plans de départs déguisés et mutualisation des rubriques nationales : cartographie d’une concentration accélérée.',
    category: 'Médias',
    date: '04/12/2026',
    readTime: '9 min',
    sourcesCount: 21,
    image: '/da-preview/img/paris-defense.jpg',
    author: 'Rédaction L’Assez',
    body: [
      'En six ans, la quasi-totalité des quotidiens départementaux de l’Ouest et du Sud-Est a changé de main au profit de holdings industrielles dont l’information n’est pas le cœur de métier.',
      'Nos entretiens avec quarante-trois journalistes locaux montrent comment les pages économiques et environnementales sont désormais relues depuis des desks centraux.',
      'Parallèlement, les aides publiques à la presse continuent d’être versées sans critère effectif d’indépendance rédactionnelle.',
    ],
    quote:
      'On ne nous interdit pas d’enquêter, on nous demande simplement de passer à autre chose dès qu’un gros annonceur appelle.',
    quoteSource: 'Un chef d’agence régionale ayant quitté son titre en 2025',
  },
  {
    id: 'taxe-fonciere',
    title: 'Budget 2027 : ce que cache l’amendement adopté après minuit sur la taxe foncière',
    excerpt:
      'Derrière une révision technique des valeurs locatives se cache un transfert de charge massif vers les petites communes périurbaines.',
    category: 'Finances',
    date: '01/12/2026',
    readTime: '5 min',
    sourcesCount: 7,
    image: '/da-preview/img/ministry-duotone.jpg',
    author: 'Pôle Données',
    body: [
      'Adopté en commission mixte paritaire à 00h42, l’article 14 bis modifie le calcul d’actualisation des bases foncières pour les locaux commerciaux et les pavillons récents.',
      'Nos simulations sur 2 800 communes montrent un écart pouvant atteindre +14 % dans les couronnes périurbaines dès l’automne 2027.',
      'L’ensemble du modèle de calcul et des fichiers communaux est mis en ligne en accès libre.',
    ],
    quote:
      'Le texte a été distribué vingt minutes avant le vote, sans étude d’impact chiffrée par strate de commune.',
    quoteSource: 'Une rapporteure spéciale au Sénat',
  },
];

export const BREVES_CLASSIFIED = [
  '412 marchés publics attribués sans mise en concurrence réelle entre 2023 et 2026',
  '78 % de faux positifs relevés dans les notes internes du ministère',
  '19 % de hausse moyenne sur les factures d’eau après délégation privée',
];

export const REVELATIONS_FEED = [
  {
    id: 'rev-1',
    time: '18h40',
    category: 'Budget',
    title: 'Taxe foncière : ce que cache l’amendement adopté après minuit',
  },
  {
    id: 'rev-2',
    time: '15h12',
    category: 'Justice',
    title: 'Quatre préfectures épinglées par la Cour des comptes sur les achats directs',
  },
  {
    id: 'rev-3',
    time: '11h05',
    category: 'Élections',
    title: 'Municipales 2026 : la carte des abstentions mise à jour commune par commune',
  },
  {
    id: 'rev-4',
    time: 'Hier',
    category: 'Médias',
    title: 'Presse régionale : trois groupes industriels concentrent désormais 68 % des titres',
  },
];

export const FOLDER_DOSSIERS = [
  {
    label: 'Pièce 01',
    question: 'Subventions vertes : que contient la délibération CP-2025-114 ?',
    answer:
      'Obtenue via la CADA, l’annexe technique de la page 18 attribue 45 points sur 100 à un référentiel propriétaire breveté par l’un des trois cabinets ayant rédigé le diagnostic préalable.',
  },
  {
    label: 'Pièce 02',
    question: 'Notes Beauvau : pourquoi les députés n’ont-ils pas reçu l’audit d’octobre ?',
    answer:
      'Le mémo de la direction des libertés publiques relevait que 78 % des alertes automatisées concernaient des bagages oubliés ou des heures de pointe, sans impact mesuré sur les incidents graves.',
  },
  {
    label: 'Pièce 03',
    question: 'Données ouvertes : comment vérifier nos chiffres sur l’eau potable ?',
    answer:
      'L’ensemble des 312 contrats analysés et des relevés de qualité ARS est téléchargeable en CSV ouvert dans la rubrique Comprendre, avec le script de croisement reproductible.',
  },
  {
    label: 'Méthode',
    question: 'Comment L’Assez vérifie et finance chaque enquête sans publicité ?',
    answer:
      'Aucun actionnaire industriel, aucune publicité programmatique. Chaque enquête est relue sur pièces primaires et financée à 100 % par les abonnements mensuels des lecteur·ices.',
  },
] as const;
