import type { Metadata } from 'next';
import Layout from '@/components/Layout';
import { FinalComprendrePage } from '@/components/lassez-final/FinalComprendrePage';

export const metadata: Metadata = {
  title: "Comprendre | L'Assez",
  description: "Des fiches courtes et sourcées pour suivre les mécanismes publics, budgétaires et sociaux.",
  alternates: {
    canonical: 'https://lassez.fr/comprendre',
  },
};

export default function ComprendrePage() {
  return (
    <Layout>
      <FinalComprendrePage embedded defaultArticleHref="/enquetes" />
    </Layout>
  );
}
