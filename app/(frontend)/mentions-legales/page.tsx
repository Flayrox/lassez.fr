import type { Metadata } from 'next';
import Layout from '@/components/Layout';
import { getLegalData } from '@/lib/get-pages-data';
import RichTextRenderer from '@/components/RichTextRenderer';

export async function generateMetadata(): Promise<Metadata> {
  const data = await getLegalData();
  return {
    title: `${data.title} | L'Assez`,
    description: 'Informations légales, hébergement et politique de confidentialité de L’Assez.',
    alternates: {
      canonical: 'https://lassez.fr/mentions-legales',
    },
  };
}

export default async function MentionsLegalesPage() {
  const data = await getLegalData();

  return (
    <Layout>
      <div className="max-w-[920px] mx-auto px-5 sm:px-8 pt-10 pb-20 space-y-10">
        <header className="space-y-3 border-b border-[#0B0B0D]/15 pb-8">
          <p className="text-xs font-bold uppercase tracking-[0.08em] text-[#FF1E00]">
            Informations légales
          </p>
          <h1 className="font-display font-black text-4xl sm:text-5xl leading-[0.98] tracking-[-0.035em] text-[#0B0B0D]">
            {data.title}
          </h1>
          {data.lastUpdated && (
            <p className="text-xs font-semibold text-[#45454B]">
              {data.lastUpdated}
            </p>
          )}
        </header>

        <div className="divide-y divide-[#0B0B0D]/15 border-b border-[#0B0B0D]/15">
          {data.sections &&
            data.sections.map((section, i) => (
              <section key={i} className="py-8 space-y-4">
                <div className="flex items-baseline gap-3">
                  <span className="font-display font-black text-sm text-[#FF1E00] tabular-nums">
                    {(i + 1).toString().padStart(2, '0')}
                  </span>
                  <h2 className="font-display font-black text-2xl tracking-[-0.02em] text-[#0B0B0D]">
                    {section.title}
                  </h2>
                </div>
                <div className="lassez-prose">
                  <RichTextRenderer data={section.content} />
                </div>
                {section.highlightBox && (
                  <div className="bg-[#EDEBE4] border-l-4 border-[#FF1E00] p-4 text-sm">
                    <RichTextRenderer data={section.highlightBox} />
                  </div>
                )}
              </section>
            ))}
        </div>
      </div>
    </Layout>
  );
}
