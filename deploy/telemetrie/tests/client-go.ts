// Le vrai client de ForgeNet contre le vrai point de collecte : envoi, puis
// effacement. Lancé par « npm run test:client » ; demande Go.
import assert from 'node:assert/strict';
import { execFileSync, spawnSync } from 'node:child_process';
import { mkdtempSync, rmSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { after, before, test } from 'node:test';
import { fileURLToPath } from 'node:url';

import { Collecteur, ilYA } from './collecteur.ts';

const paquet = fileURLToPath(new URL('../../../internal/telemetry', import.meta.url));

let dossier: string;
let collecteur: Collecteur;
before(async () => {
  // Compilé à part : Go peut avoir des modules à télécharger, ce qu'il ne
  // pourrait plus faire en ne connaissant que le certificat de l'essai.
  dossier = mkdtempSync(join(tmpdir(), 'forgenet-client-'));
  execFileSync('go', ['test', '-c', '-o', join(dossier, 'client'), '.'], { cwd: paquet });
  collecteur = await Collecteur.demarrer();
});
after(async () => {
  await collecteur?.arreter();
  rmSync(dossier, { recursive: true, force: true });
});

function lancer(nom: string): void {
  const r = spawnSync(join(dossier, 'client'), ['-test.v', '-test.run', `^${nom}$`], {
    cwd: paquet,
    encoding: 'utf8',
    env: {
      ...process.env,
      FORGENET_TEST_COLLECTOR_URL: collecteur.url,
      SSL_CERT_FILE: collecteur.certificat,
    },
  });
  // Un test renommé ou sauté ne doit pas passer pour une réussite.
  assert.match(r.stdout, new RegExp(`--- PASS: ${nom} `), r.stdout + r.stderr);
}

test('le message de ForgeNet est noté, puis effacé à la désactivation', () => {
  lancer('TestRealCollector_Ping');
  const [i, ...reste] = collecteur.installations();
  assert.equal(reste.length, 0);
  assert.equal(i?.id, '3f6c0b0e9a1d4c2f8e5b7a6d1c0e9f42');
  assert.deepEqual([i?.first_seen, i?.last_seen], [ilYA(0), ilYA(0)]);

  lancer('TestRealCollector_Forget');
  assert.deepEqual(collecteur.installations(), []);
});
