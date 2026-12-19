'use client';

import React, { useState, useEffect } from 'react';
import { usePathname } from 'next/navigation';
import { useSettings } from './SettingsProvider';
import { LassezStandaloneLogo } from './lassez-final/LassezRibbonLogo';
import { LassezApostropheWalker } from './lassez-final/LassezSigneEnMarche';

export default function CommunicationLayer() {
  const pathname = usePathname();
  const settings = useSettings();
  const [showPopup, setShowPopup] = useState(false);

  const communication = settings.communication;
  const isMaintenanceActive = communication?.maintenanceMode === true;
  const maintenanceMessage =
    communication?.maintenanceMessage ||
    'Une opération de maintenance est en cours. L’Assez revient très bientôt.';
  const popupEnabled = communication?.popupEnabled === true;
  const popupTitle = communication?.popupTitle || '';
  const popupText = communication?.popupText || '';
  const popupLinkUrl = communication?.popupLinkUrl || '';
  const popupLinkLabel = communication?.popupLinkLabel || '';

  useEffect(() => {
    if (popupEnabled) {
      const hasSeenPopup = sessionStorage.getItem('lassez_popup_seen');
      if (!hasSeenPopup) {
        const timer = setTimeout(() => setShowPopup(true), 2000);
        return () => clearTimeout(timer);
      }
    }
  }, [popupEnabled]);

  const closePopup = () => {
    setShowPopup(false);
    sessionStorage.setItem('lassez_popup_seen', 'true');
  };

  const isAdminPage =
    pathname?.startsWith('/templates') || pathname?.startsWith('/admin');

  return (
    <>
      {isMaintenanceActive && !isAdminPage && (
        <div className="fixed inset-0 z-[9999] bg-[#FAF9F6] text-[#0B0B0D] flex flex-col justify-between p-6 sm:p-10 font-body">
          <div className="max-w-[1100px] w-full mx-auto">
            <LassezStandaloneLogo height={28} />
          </div>

          <div className="max-w-[780px] w-full mx-auto space-y-6">
            <span className="inline-block bg-[#0B0B0D] text-[#FAF9F6] px-3 py-1 text-xs font-bold uppercase tracking-[0.06em]">
              Maintenance en cours
            </span>
            <h1 className="font-display font-black text-4xl sm:text-5xl leading-[1.02] tracking-[-0.03em]">
              Nous mettons à jour L’Assez
            </h1>
            <p className="text-base sm:text-lg leading-relaxed text-[#45454B]">
              {maintenanceMessage}
            </p>
            <div className="pt-2">
              <LassezApostropheWalker size={96} mode="push" />
            </div>
          </div>

          <div className="max-w-[1100px] w-full mx-auto border-t border-[#0B0B0D]/15 pt-4 flex flex-wrap items-center justify-between gap-2 text-xs text-[#45454B]">
            <span className="font-display font-bold uppercase tracking-[0.04em] text-[#0B0B0D]">
              L’avenir est antifasciste.
            </span>
            <a
              href="mailto:redaction@lassez.fr"
              className="font-semibold hover:text-[#FF1E00]"
            >
              redaction@lassez.fr
            </a>
          </div>
        </div>
      )}

      {showPopup && !isMaintenanceActive && (
        <div className="fixed inset-0 z-[9998] flex items-center justify-center p-4 bg-[#0B0B0D]/60">
          <div
            className="bg-[#FAF9F6] text-[#0B0B0D] p-7 max-w-sm w-full relative border-t-4 border-[#FF1E00] shadow-2xl"
            style={{
              clipPath:
                'polygon(0 0, calc(100% - 20px) 0, 100% 20px, 100% 100%, 0 100%)',
            }}
          >
            <button
              type="button"
              onClick={closePopup}
              aria-label="Fermer"
              className="absolute top-4 right-5 text-[#45454B] hover:text-[#FF1E00] font-bold text-lg cursor-pointer"
            >
              ✕
            </button>

            <div className="space-y-4">
              <span className="inline-block text-xs font-bold uppercase tracking-[0.08em] text-[#FF1E00]">
                Message de la rédaction
              </span>
              <h2 className="font-display font-black text-2xl leading-tight tracking-[-0.025em]">
                {popupTitle}
              </h2>
              <p className="text-sm text-[#45454B] leading-relaxed">
                {popupText}
              </p>
              <div className="pt-2 flex flex-col gap-2">
                {popupLinkUrl && (
                  <a
                    href={popupLinkUrl}
                    onClick={closePopup}
                    className="w-full py-3 bg-[#0B0B0D] hover:bg-[#FF1E00] text-[#FAF9F6] text-xs font-bold uppercase tracking-[0.06em] text-center transition-[background-color] duration-150"
                    style={{
                      clipPath:
                        'polygon(8px 0, 100% 0, calc(100% - 8px) 100%, 0 100%)',
                    }}
                  >
                    {popupLinkLabel || 'Découvrir'}
                  </a>
                )}
                <button
                  type="button"
                  onClick={closePopup}
                  className="w-full py-2 text-xs font-semibold text-[#45454B] hover:text-[#0B0B0D] cursor-pointer"
                >
                  Fermer
                </button>
              </div>
            </div>
          </div>
        </div>
      )}
    </>
  );
}
