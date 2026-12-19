import React from 'react';
import type { Metadata } from 'next';
import Layout from '@/components/Layout';
import { SiteHomePage } from '@/components/site/SiteHomePage';
import { getContentClient } from '@/lib/provider';
import type { Post, Revelation } from '@/lib/types';

export const dynamic = 'force-dynamic';

export const metadata: Metadata = {
  title: {
    default: "L'Assez | Média indépendant : Enquêtes, Récit, Réel",
    template: "%s | L'Assez",
  },
  description:
    "Journalisme d'enquête, récits documentés et décryptages indépendants. 0 % milliardaire, 0 % publicité, 100 % lecteurs.",
  keywords: [
    "L'Assez",
    "l'Assez media",
    "journalisme d'enquête",
    "média indépendant",
    "enquêtes",
    "actualité politique",
  ],
  alternates: {
    canonical: 'https://lassez.fr',
  },
};

export default async function Home() {
  const content = await getContentClient();

  const [postsRes, revRes] = await Promise.all([
    content.find({
      collection: 'posts',
      where: { _status: { equals: 'published' } },
      limit: 16,
      depth: 1,
      sort: '-publishedAt',
    }),
    content.find({
      collection: 'revelations',
      where: { _status: { equals: 'published' } },
      limit: 5,
      depth: 1,
      sort: '-createdAt',
    }),
  ]);

  const posts = (postsRes.docs || []) as Post[];
  const revelations = (revRes.docs || []) as Revelation[];

  return (
    <Layout>
      <SiteHomePage posts={posts} revelations={revelations} />
    </Layout>
  );
}
