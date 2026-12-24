import { expect, test, type CDPSession, type Page } from '@playwright/test';

/**
 * Mode économe (#181) sur le vrai serveur : le volume échangé par l'écran
 * Surveillance en direct puis en mode économe, le choix gardé au rechargement,
 * une coupure qui laisse les chiffres et leur heure, et un geste qui ne part
 * pas deux fois sur une connexion lente.
 *
 * La mesure dure 30 s par mode dans la CI. Pour la mesure de la pull request,
 * sur dix minutes : FORGENET_E2E_MESURE_S=600 npm run e2e -- economy
 */

const env = (name: string): string => {
  const value = process.env[name];
  if (!value) throw new Error(`${name} absent : le globalSetup (e2e/server.ts) n'a pas tourné`);
  return value;
};

const MEASURE_S = Number(process.env.FORGENET_E2E_MESURE_S ?? 30);

test.use({
  baseURL: process.env.FORGENET_E2E_URL,
  contextOptions: { reducedMotion: 'reduce' },
});

async function logIn(page: Page): Promise<void> {
  await page.goto('/');
  await expect(page.getByRole('heading', { name: 'Connexion' })).toBeVisible();
  await page.getByLabel('Identifiant').fill(env('FORGENET_E2E_USER'));
  await page.getByLabel('Mot de passe', { exact: true }).fill(env('FORGENET_E2E_PASSWORD'));
  await page.getByRole('button', { name: 'Se connecter' }).click();
  await expect(page.getByRole('navigation', { name: 'Navigation principale' })).toBeVisible();
}

/**
 * Compte les octets reçus par la page : réponses HTTP (taille sur le réseau)
 * et messages WebSocket. Les deux passent par le protocole de Chrome, comme
 * dans l'onglet Réseau des outils de développement.
 */
async function meter(cdp: CDPSession): Promise<{ take: () => number }> {
  let bytes = 0;
  await cdp.send('Network.enable');
  cdp.on('Network.loadingFinished', (e) => (bytes += e.encodedDataLength));
  cdp.on('Network.webSocketFrameReceived', (e) => (bytes += e.response.payloadData.length));
  cdp.on('Network.webSocketFrameSent', (e) => (bytes += e.response.payloadData.length));
  return {
    take: () => {
      const n = bytes;
      bytes = 0;
      return n;
    },
  };
}

/** La pastille d'état de la liaison, pas un texte qui dirait la même chose. */
const badge = (page: Page, text: string) =>
  page.getByRole('status').filter({ hasText: new RegExp(`^${text}`) });

const ko = (bytes: number) => `${(bytes / 1024).toFixed(1)} Ko`;

test('mode économe : moins de données, chiffres datés, choix gardé', async ({ page }, testInfo) => {
  test.setTimeout(MEASURE_S * 2_000 + 120_000);
  const cdp = await page.context().newCDPSession(page);
  const counter = await meter(cdp);

  await logIn(page);
  await page.goto('/surveillance');
  await expect(badge(page, 'En direct')).toBeVisible();
  const toggle = page.getByRole('switch', { name: 'Mode économe' });
  await expect(toggle).not.toBeChecked();

  // En direct.
  counter.take();
  await page.waitForTimeout(MEASURE_S * 1000);
  const live = counter.take();

  // En mode économe : la première relève part tout de suite, puis une par minute.
  await toggle.click();
  await expect(toggle).toBeChecked();
  await expect(page.getByText(/^chiffres de \d+ h \d{2}$/)).toBeVisible();
  counter.take();
  await page.waitForTimeout(MEASURE_S * 1000);
  const economy = counter.take();

  const report = `Écran Surveillance, ${MEASURE_S} s : en direct ${ko(live)}, en mode économe ${ko(economy)}`;
  testInfo.annotations.push({ type: 'mesure', description: report });
  console.log(report);
  expect(economy).toBeLessThan(live / 2);
  await page.screenshot({ path: testInfo.outputPath('mode-econome.png'), fullPage: true });

  // Le choix est gardé d'une visite à l'autre.
  await page.reload();
  await expect(page.getByRole('switch', { name: 'Mode économe' })).toBeChecked();
  await expect(page.getByText(/actifs? · relevés une fois par minute/)).toBeVisible();

  // Connexion coupée : les chiffres restent, avec leur heure, et l'échec se voit.
  await expect(page.getByText(/^chiffres de \d+ h \d{2}$/)).toBeVisible();
  await page.context().setOffline(true);
  await page.getByRole('button', { name: 'Actualiser' }).click();
  await expect(badge(page, 'Relève ratée')).toBeVisible();
  await expect(page.getByText(/^chiffres de \d+ h \d{2}$/)).toBeVisible();
  await page.screenshot({ path: testInfo.outputPath('releve-ratee.png'), fullPage: true });

  await page.context().setOffline(false);
  await page.getByRole('button', { name: 'Actualiser' }).click();
  await expect(badge(page, 'Mode économe')).toBeVisible();

  // Retour au direct, pour les tests suivants.
  await page.getByRole('switch', { name: 'Mode économe' }).click();
  await expect(badge(page, 'En direct')).toBeVisible();
});

test('sur une connexion lente, un geste ne part pas deux fois', async ({ page }) => {
  await logIn(page);
  await page.goto('/equipe');
  const cdp = await page.context().newCDPSession(page);
  await cdp.send('Network.enable');
  // Environ une connexion 3G lente : 400 ms de latence, 50 Ko/s.
  await cdp.send('Network.emulateNetworkConditions', {
    offline: false,
    latency: 400,
    downloadThroughput: 50 * 1024,
    uploadThroughput: 50 * 1024,
  });

  const invites: string[] = [];
  page.on('request', (r) => {
    if (r.url().includes('InviteMember')) invites.push(r.url());
  });
  const form = page.getByRole('form', { name: 'Inviter un membre' });
  await form.getByLabel('Nom d’utilisateur').fill('lent-double');
  await form.getByLabel('Adresse e-mail').fill('lent-double@forgenet.test');
  const submit = form.getByRole('button', { name: /invitation|lien d’invitation/ });
  await submit.dblclick();
  // Le geste montre qu'il est en cours.
  await expect(form.getByRole('button', { name: 'Invitation…' })).toBeDisabled();
  await expect(page.getByText('lent-double', { exact: false }).first()).toBeVisible({
    timeout: 30_000,
  });
  expect(invites).toHaveLength(1);
});
