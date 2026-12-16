import { readFile, writeFile } from 'node:fs/promises';
import { join } from 'node:path';
import { promisify } from 'node:util';
import { constants, gzip } from 'node:zlib';
import tailwindcss from '@tailwindcss/vite';
import react from '@vitejs/plugin-react';
import type { Plugin } from 'vite';
import { defineConfig } from 'vitest/config';

// Serveur ForgeNet local (port HTTP par défaut de forgenet-server).
const api = 'http://127.0.0.1:8080';

/**
 * Place à côté de chaque fichier JavaScript et CSS sa copie gzip, que le
 * serveur ForgeNet envoie aux navigateurs qui l'acceptent
 * (internal/transport/http/dashboard.go). Les polices woff2 sont déjà
 * compressées.
 */
function gzipAssets(): Plugin {
  return {
    name: 'forgenet:gzip-assets',
    apply: 'build',
    async writeBundle({ dir }, bundle) {
      if (!dir) return;
      const names = Object.keys(bundle).filter((name) => /\.(js|css)$/.test(name));
      await Promise.all(
        names.map(async (name) => {
          const file = join(dir, name);
          const level = constants.Z_BEST_COMPRESSION;
          await writeFile(`${file}.gz`, await promisify(gzip)(await readFile(file), { level }));
        })
      );
    },
  };
}

export default defineConfig({
  plugins: [react(), tailwindcss(), gzipAssets()],
  server: {
    // Le dashboard et l'API partagent une origine (ADR-0006) : en développement,
    // Vite relaie les appels Connect et les flux WebSocket vers le serveur.
    proxy: {
      '^/forgenet\\.v1\\.': { target: api, changeOrigin: true },
      '/ws/': {
        target: api,
        ws: true,
        changeOrigin: true,
        // Le serveur refuse une origine différente de son hôte (ADR-0005) :
        // la poignée de main relayée porte celle du serveur, comme en production.
        configure: (proxy) => {
          proxy.on('proxyReqWs', (proxyReq) => proxyReq.setHeader('Origin', api));
        },
      },
    },
  },
  test: {
    environment: 'jsdom',
    setupFiles: ['./src/test/setup.ts'],
    include: ['src/**/*.test.{ts,tsx}'],
  },
});
