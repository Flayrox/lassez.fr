'use client';

import React, { useEffect } from 'react';
import { usePathname } from 'next/navigation';
import { useUI } from './UIProvider';

interface LayoutProps {
  children: React.ReactNode;
}

const Layout: React.FC<LayoutProps> = ({ children }) => {
  const { setHeaderVisible, setFooterVisible } = useUI();
  const pathname = usePathname();
  const isPreview = Boolean(pathname?.startsWith('/preview'));

  useEffect(() => {
    setHeaderVisible(!isPreview);
    setFooterVisible(!isPreview);
  }, [isPreview, setHeaderVisible, setFooterVisible]);

  return (
    <main id="contenu-principal" className="flex-1 w-full">
      {children}
    </main>
  );
};

export default Layout;
