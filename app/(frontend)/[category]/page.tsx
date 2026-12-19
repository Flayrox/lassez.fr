import type { Metadata } from 'next';
import { notFound } from 'next/navigation';
import Layout from '@/components/Layout';
import { SiteCategoryPage } from '@/components/site/SiteCategoryPage';
import { getContentClient } from '@/lib/provider';
import { formatCategoryLabel } from '@/lib/site-helpers';
import type { Category, Post } from '@/lib/types';

export const dynamic = 'force-dynamic';

type Props = {
  params: Promise<{ category: string }>;
};

export async function generateMetadata({ params }: Props): Promise<Metadata> {
  const { category } = await params;
  const label = formatCategoryLabel(category);
  return {
    title: `${label} | L'Assez`,
    description: `Tous les articles et dossiers de la rubrique ${label} sur L'Assez.`,
    alternates: {
      canonical: `https://lassez.fr/${category}`,
    },
  };
}

export default async function CategoryPage({ params }: Props) {
  const { category } = await params;
  const content = await getContentClient();

  const allCatsRes = await content.find({
    collection: 'categories',
    limit: 50,
  });
  const categories = (allCatsRes.docs || []) as Category[];
  const initialCategory =
    categories.find((c) => c.slug.toLowerCase() === category.toLowerCase()) ??
    null;

  if (!initialCategory) notFound();

  const postsRes = await content.find({
    collection: 'posts',
    where: {
      _status: { equals: 'published' },
      categories: { equals: initialCategory.id },
    },
    limit: 10,
    depth: 1,
    sort: '-publishedAt',
  });

  const label = formatCategoryLabel(initialCategory.slug, initialCategory.name);

  return (
    <Layout>
      <SiteCategoryPage
        activeSlug={initialCategory.slug}
        title={label}
        description={
          initialCategory.description ||
          `Enquêtes, reportages et analyses publiés dans la rubrique ${label}.`
        }
        categories={categories}
        initialPosts={(postsRes.docs || []) as Post[]}
        totalDocs={postsRes.totalDocs || 0}
        categoryFilterId={initialCategory.id}
      />
    </Layout>
  );
}
