import React, { Suspense } from 'react';
import type { Metadata } from 'next';
import Layout from '@/components/Layout';
import { SiteSearchPage } from '@/components/site/SiteSearchPage';
import { getContentClient } from '@/lib/provider';
import type { Category } from '@/lib/types';

export const dynamic = 'force-dynamic';

export const metadata: Metadata = {
  title: "Recherche | L'Assez",
  description: "Recherchez un article, une enquête ou une thématique sur L'Assez.",
  robots: {
    index: false,
    follow: false,
  },
};

export default async function SearchPage() {
  let categories: Category[] = [];
  try {
    const content = await getContentClient();
    const res = await content.find({ collection: 'categories', limit: 50 });
    categories = (res.docs || []) as Category[];
  } catch {
    categories = [];
  }

  return (
    <Layout>
      <Suspense fallback={null}>
        <SiteSearchPage categories={categories} />
      </Suspense>
    </Layout>
  );
}
