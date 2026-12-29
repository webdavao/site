import { fileURLToPath } from 'node:url';
import tailwindcss from '@tailwindcss/vite';
import { tanstackRouter } from '@tanstack/router-plugin/vite';
import react from '@vitejs/plugin-react';
import { nodeStreamStubs, pbssr } from '@nedpals/pbssr/vite';
import { defineConfig } from 'vitest/config';

const target = process.env.PBSSR_DEV_API_TARGET ?? 'http://127.0.0.1:8090';

export default defineConfig({
  plugins: [
    tanstackRouter({
      target: 'react',
      autoCodeSplitting: true,
      routesDirectory: './src/routes',
      generatedRouteTree: './src/routeTree.gen.ts',
      routeFileIgnorePattern: '\\.(test|spec)\\.tsx?$|routeTree\\.gen\\.ts$',
    }),
    react(),
    tailwindcss(),
    pbssr({
      ssr: {
        clientStubs: {
          ...nodeStreamStubs({
            reason: 'TanStack Router SSR must use the Web renderer.',
          }),
        },
      },
      email: true,
    }),
  ],
  resolve: {
    alias: { '@': fileURLToPath(new URL('./src', import.meta.url)) },
  },
  server: {
    proxy: {
      '/api': target,
      '/_': target,
      '/events.atom': target,
      '/events.ics': target,
      '^/events/[^/]+/event\\.(?:openajang\\.json|ics)(?:\\?|$)': target,
      '/newsletter.atom': target,
    },
  },
  test: {
    environment: 'jsdom',
    include: ['src/**/*.test.{ts,tsx}'],
    passWithNoTests: true,
    globals: false,
  },
});
