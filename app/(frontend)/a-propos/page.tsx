import React from 'react';
import type { Metadata } from 'next';
import Layout from '@/components/Layout';
import { getAboutData } from '@/lib/get-pages-data';
import RichTextRenderer from '@/components/RichTextRenderer';
import { CesureButton } from '@/components/lassez-final/FinalButtons';

export async function generateMetadata(): Promise<Metadata> {
  const data = await getAboutData();
  return {
    title: `${data.title} | L'Assez`,
    description: "Découvrez la ligne éditoriale, le modèle indépendant et l'équipe derrière L'Assez.",
    alternates: {
      canonical: 'https://lassez.fr/a-propos',
    },
  };
}

export default async function AProposPage() {
  const data = await getAboutData();

  return (
    <Layout>
      <div className="max-w-[920px] mx-auto px-5 sm:px-8 pt-10 pb-20 space-y-12">
        <header className="space-y-4 border-b border-[#0B0B0D]/15 pb-8">
          <p className="text-xs font-bold uppercase tracking-[0.08em] text-[#FF1E00]">
            À propos
          </p>
          <h1 className="font-display font-black text-4xl sm:text-6xl leading-[0.96] tracking-[-0.035em] text-[#0B0B0D]">
            {data.title}
          </h1>
          <p className="text-base sm:text-lg leading-relaxed text-[#45454B]">
            0 % milliardaire, 0 % publicité, 100 % lecteurs. L’avenir est antifasciste.
          </p>
        </header>

        <article className="lassez-prose space-y-6">
          {data.introText && <p className="text-lg sm:text-xl leading-relaxed text-[#0B0B0D]">{data.introText}</p>}

          {data.manifestoSections &&
            data.manifestoSections.map((section: any, i: number) => (
              <section key={i} className="space-y-3 pt-4">
                <h2 className="font-display font-black text-2xl tracking-[-0.025em] border-l-2 border-[#FF1E00] pl-4">
                  {section.title}
                </h2>
                <RichTextRenderer data={section.content} />
              </section>
            ))}

          {data.quote && (
            <blockquote className="bg-[#EDEBE4] border-l-4 border-[#FF1E00] p-6 text-lg font-medium text-[#0B0B0D]">
              {data.quote}
            </blockquote>
          )}

          {(data.signature?.line1 || data.signature?.line2) && (
            <div className="pt-6 border-t border-[#0B0B0D]/15 text-sm font-semibold text-[#45454B]">
              {data.signature.line1 && <p>{data.signature.line1}</p>}
              {data.signature.line2 && <p>{data.signature.line2}</p>}
            </div>
          )}
        </article>

        <section className="bg-[#0B0B0D] text-[#FAF9F6] p-6 sm:p-8 flex flex-col sm:flex-row sm:items-center justify-between gap-4 border-l-4 border-[#FF1E00]">
          <div className="space-y-1">
            <p className="font-display font-black text-xl">Soutenir l’indépendance de L’Assez</p>
            <p className="text-sm text-white/75">Sans publicité ni groupe industriel, le journal vit grâce à ses lecteurs.</p>
          </div>
          <CesureButton label="Soutenir" href="/soutenir" onDark icon="arrow" compact className="shrink-0" />
        </section>
      </div>
    </Layout>
  );
}
