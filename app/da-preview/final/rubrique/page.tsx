import type { Metadata } from 'next';
import { FinalRubriquePage } from '@/components/lassez-final/FinalRubriquePage';

export const metadata: Metadata = {
  title: 'Rubriques · L’Assez',
  description:
    'Enquêtes, reportages, entretiens et analyses classés par rubrique sur L’Assez.',
};

export default async function RubriqueRoute({
  searchParams,
}: {
  searchParams: Promise<{ cat?: string }>;
}) {
  const { cat } = await searchParams;
  return <FinalRubriquePage initialSlug={cat} />;
}
