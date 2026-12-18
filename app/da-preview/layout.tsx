import type { Metadata } from 'next';
import './da.css';

export const metadata: Metadata = {
  title: "L'Assez — Direction Artistique & Design System",
  description: "Prototype interactif de la nouvelle identité visuelle, du logo et du package UI de L'Assez.",
  icons: {
    icon: [{ url: '/da-preview/favicon-mascot.svg', type: 'image/svg+xml' }],
  },
};

export default function DaPreviewLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  return (
    <html lang="fr">
      <body>{children}</body>
    </html>
  );
}
