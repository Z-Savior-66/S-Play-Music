import { defineConfig } from 'astro/config';
import react from '@astrojs/react';

export default defineConfig({
  site: 'https://splaymusic-landing.workers.dev',
  integrations: [react()],
  i18n: {
    defaultLocale: 'zh',
    locales: ['zh', 'zh-hant', 'en', 'ja', 'ko', 'fr', 'de', 'es', 'ru', 'pt', 'id', 'it', 'tr', 'vi', 'th', 'pl', 'nl'],
    // All locales live under a prefix; worker/index.js redirects / by cookie, then Accept-Language
    routing: { prefixDefaultLocale: true, redirectToDefaultLocale: false },
  },
});
