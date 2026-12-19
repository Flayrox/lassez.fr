import { defineConfig } from 'astro/config';
import node from '@astrojs/node';
import react from '@astrojs/react';
import tailwindcss from '@tailwindcss/vite';

export default defineConfig({
  site: 'https://lassez.fr',
  output: 'server',
  adapter: node({
    mode: 'standalone',
  }),
  integrations: [react()],
  security: {
    checkOrigin: true,
  },
  vite: {
    plugins: [tailwindcss()],
    envDir: '../../',
  },
});
