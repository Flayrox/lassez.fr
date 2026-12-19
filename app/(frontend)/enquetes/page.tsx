import type { Metadata } from 'next';
import Layout from '@/components/Layout';
import { SiteCategoryPage } from '@/components/site/SiteCategoryPage';
import { getContentClient } from '@/lib/provider';
import type { Category, Post } from '@/lib/types';

export const dynamic = 'force-dynamic';

export const metadata: Metadata = {
  title: "Enquêtes | L'Assez",
  description: "Accédez à l'ensemble des enquêtes, dossiers et articles publiés par L'Assez.",
  alternates: {
    canonical: 'https://lassez.fr/enquetes',
  },
};

export default async function EnquetesPage() {
  const content = await getContentClient();

  const [catsRes, postsRes] = await Promise.all([
    content.find({ collection: 'categories', limit: 50 }),
    content.find({
      collection: 'posts',
      where: { _status: { equals: 'published' } },
      limit: 12,
      depth: 1,
      sort: '-publishedAt',
    }),
  ]);

  return (
    <Layout>
      <SiteCategoryPage
        activeSlug="enquetes"
        title="Enquêtes"
        description="Tous les articles, reportages et dossiers publiés par la rédaction de L’Assez."
        categories={(catsRes.docs || []) as Category[]}
        initialPosts={(postsRes.docs || []) as Post[]}
        totalDocs={postsRes.totalDocs || 0}
        categoryFilterId={null}
      />
    </Layout>
  );
}
