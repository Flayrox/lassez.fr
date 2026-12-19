'use client';

import Sidebar from './Sidebar';
import { SiteHeader, type LatestActuItem } from './site/SiteHeader';
import { SiteFooter } from './site/SiteFooter';
import { useUI } from './UIProvider';
import { useSettings } from './SettingsProvider';
import type { Category } from '@/lib/types';
import { usePathname, useSearchParams } from 'next/navigation';

function checkIsPreview(
  pathname: string | null,
  searchParams: ReturnType<typeof useSearchParams>
) {
  if (!pathname) return false;
  if (pathname.startsWith('/preview')) return true;
  if (searchParams?.has('preview_token')) return true;
  if (searchParams?.has('preview_id')) return true;
  return false;
}

export function HeaderWrapper({
  categories = [],
  latestActus = [],
}: {
  categories?: Category[];
  latestActus?: LatestActuItem[];
}) {
  const { headerVisible } = useUI();
  const settings = useSettings();
  const pathname = usePathname();
  const searchParams = useSearchParams();

  if (checkIsPreview(pathname, searchParams)) return null;
  if (pathname?.startsWith('/templates')) return null;
  if (!headerVisible || settings.displaySettings?.showHeader === false) return null;

  return <SiteHeader categories={categories} latestActus={latestActus} />;
}

export function SidebarWrapper() {
  const { isSidebarOpen, setIsSidebarOpen, headerVisible } = useUI();
  const settings = useSettings();
  const pathname = usePathname();
  const searchParams = useSearchParams();

  if (checkIsPreview(pathname, searchParams)) return null;
  if (pathname?.startsWith('/templates')) return null;
  if (!headerVisible || settings.displaySettings?.showHeader === false) return null;

  return <Sidebar isOpen={isSidebarOpen} setIsOpen={setIsSidebarOpen} />;
}

export function FooterWrapper({
  categories = [],
}: {
  categories?: Category[];
}) {
  const { footerVisible } = useUI();
  const settings = useSettings();
  const pathname = usePathname();
  const searchParams = useSearchParams();

  if (checkIsPreview(pathname, searchParams)) return null;
  if (pathname?.startsWith('/templates')) return null;
  if (!footerVisible || settings.displaySettings?.showFooter === false) return null;

  return <SiteFooter categories={categories} />;
}
