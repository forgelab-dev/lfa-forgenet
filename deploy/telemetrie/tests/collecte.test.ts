import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { after, before, beforeEach, test } from 'node:test';

import { Collecteur, ilYA } from './collecteur.ts';

interface Cas {
  name: string;
  method: string;
  body: unknown;
}

// Les mêmes exemples que le test Go du client (internal/telemetry).
const { accepted, refused } = JSON.parse(
  readFileSync(new URL('../../../testdata/telemetrie/messages.json', import.meta.url), 'utf8')
) as { accepted: Cas[]; refused: Cas[] };

const ID = '3f6c0b0e9a1d4c2f8e5b7a6d1c0e9f42';
const AUTRE = 'a'.repeat(32);
const installation = { id: ID, version: '0.17.0', arch: 'amd64' };
const message = { schema: 1, ...installation };
const ping = JSON.stringify(message);

let collecteur: Collecteur;
before(async () => {
  collecteur = await Collecteur.demarrer();
});
after(() => collecteur?.arreter());
beforeEach(() => collecteur.vider());

// node:sqlite rend des objets sans prototype.
const installations = () => collecteur.installations().map((i) => ({ ...i }));

for (const cas of accepted) {
  test(`accepté : ${cas.name}`, async () => {
    const r = await collecteur.envoyer({ method: cas.method, body: JSON.stringify(cas.body) });
    assert.equal(r.status, 204);
    assert.equal(r.body, '');
  });
}

for (const cas of refused) {
  test(`refusé : ${cas.name}`, async () => {
    collecteur.ajouter({ ...installation, first_seen: ilYA(3), last_seen: ilYA(3) });
    const avant = installations();
    const r = await collecteur.envoyer({ method: cas.method, body: JSON.stringify(cas.body) });
    assert.equal(r.status, 400);
    assert.deepEqual(installations(), avant, 'rien ne change en base');
  });
}

test("un premier message note l'installation, et rien d'autre", async () => {
  await collecteur.envoyer({ method: 'POST', body: ping });
  assert.deepEqual(installations(), [
    { id: ID, version: '0.17.0', arch: 'amd64', first_seen: ilYA(0), last_seen: ilYA(0) },
  ]);
});

test('le message suivant met à jour la version et garde la première date', async () => {
  collecteur.ajouter({
    ...installation,
    version: '0.16.0',
    first_seen: ilYA(40),
    last_seen: ilYA(1),
  });
  await collecteur.envoyer({ method: 'POST', body: ping });
  const [i, ...reste] = installations();
  assert.equal(reste.length, 0);
  assert.deepEqual([i?.version, i?.first_seen, i?.last_seen], ['0.17.0', ilYA(40), ilYA(0)]);
});

test("l'effacement supprime la ligne de cet identifiant, et lui seul", async () => {
  await collecteur.envoyer({ method: 'POST', body: ping });
  await collecteur.envoyer({ method: 'POST', body: JSON.stringify({ ...message, id: AUTRE }) });
  const r = await collecteur.envoyer({
    method: 'DELETE',
    body: JSON.stringify({ schema: 1, id: ID }),
  });
  assert.equal(r.status, 204);
  assert.deepEqual(
    installations().map((i) => i.id),
    [AUTRE]
  );
});

test('un identifiant silencieux depuis plus de 90 jours est effacé', async () => {
  collecteur.ajouter({
    ...installation,
    id: 'b'.repeat(32),
    first_seen: ilYA(200),
    last_seen: ilYA(91),
  });
  collecteur.ajouter({ ...installation, id: AUTRE, first_seen: ilYA(200), last_seen: ilYA(90) });
  await collecteur.envoyer({ method: 'POST', body: ping });
  assert.deepEqual(
    installations().map((i) => i.id),
    [ID, AUTRE]
  );
});

test('un message de plus de 1 Kio est refusé, annoncé ou non', async () => {
  const gros = JSON.stringify({ ...message, version: 'a'.repeat(2000) });
  const annonce = await collecteur.envoyer({ method: 'POST', body: gros });
  const morceaux = await collecteur.envoyer({
    method: 'POST',
    body: gros,
    headers: { 'Transfer-Encoding': 'chunked' },
  });
  assert.deepEqual([annonce.status, morceaux.status], [413, 413]);
  assert.deepEqual(installations(), []);
});

test('un corps vide ou illisible est refusé', async () => {
  for (const body of [undefined, '{', 'bonjour']) {
    assert.equal((await collecteur.envoyer({ method: 'POST', body })).status, 400, String(body));
  }
});

// Sans ce contrôle, n'importe quelle page web pourrait faire envoyer des
// messages par ses visiteurs : un navigateur n'envoie pas de JSON à un autre
// site sans son accord.
test("seul le JSON est accepté, et aucun autre site n'est autorisé", async () => {
  const r = await collecteur.envoyer({
    method: 'POST',
    body: ping,
    headers: { 'Content-Type': 'text/plain', Origin: 'https://exemple.org' },
  });
  assert.equal(r.status, 415);
  const preflight = await collecteur.envoyer({
    method: 'OPTIONS',
    headers: { Origin: 'https://exemple.org', 'Access-Control-Request-Method': 'POST' },
  });
  assert.equal(preflight.status, 405);
  assert.equal(preflight.headers['access-control-allow-origin'], undefined);
});

test('rien ne se lit depuis Internet', async () => {
  const r = await collecteur.envoyer({ method: 'GET' });
  assert.equal(r.status, 405);
  assert.equal(r.headers['allow'], 'POST, DELETE');
  assert.equal((await collecteur.envoyer({ method: 'GET', path: '/v1/chiffres' })).status, 404);
});

test("l'accueil mène à la décision qui explique la collecte", async () => {
  const r = await collecteur.envoyer({ method: 'GET', path: '/' });
  assert.equal(r.status, 302);
  assert.match(String(r.headers['location']), /0017-telemetrie-opt-in\.md$/);
});

test('les chiffres comptent les installations actives sur 30 jours', async () => {
  const i = { first_seen: ilYA(60), version: '0.17.0', arch: 'amd64' };
  collecteur.ajouter({ ...i, id: '1'.repeat(32), last_seen: ilYA(0) });
  collecteur.ajouter({ ...i, id: '2'.repeat(32), last_seen: ilYA(30), arch: 'arm64' });
  collecteur.ajouter({ ...i, id: '3'.repeat(32), last_seen: ilYA(5) });
  collecteur.ajouter({ ...i, id: '4'.repeat(32), last_seen: ilYA(31) });
  const sql = readFileSync(new URL('../chiffres.sql', import.meta.url), 'utf8');
  assert.deepEqual(
    collecteur.lire(sql).map((l) => ({ ...l })),
    [
      { version: 'toutes', arch: 'toutes', actives: 3 },
      { version: '0.17.0', arch: 'amd64', actives: 2 },
      { version: '0.17.0', arch: 'arm64', actives: 1 },
    ]
  );
});
