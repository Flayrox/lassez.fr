import type { Metadata } from 'next';
import Layout from '@/components/Layout';
import { FinalSoutenirPage } from '@/components/lassez-final/FinalSoutenirPage';

export const metadata: Metadata = {
  title: "Soutenir L'Assez",
  description: "Financez un journal indépendant sans publicité ni actionnaire.",
  alternates: {
    canonical: 'https://lassez.fr/soutenir',
  },
};

export default function SoutenirPage() {
  return (
    <Layout>
      <FinalSoutenirPage embedded homeHref="/" />
    </Layout>
  );
}
