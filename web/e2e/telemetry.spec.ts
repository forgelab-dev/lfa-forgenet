import { expect, test, type Page } from '@playwright/test';

/**
 * Les statistiques d'usage (#109, ADR-0017) sur le vrai serveur : éteintes
 * par défaut, lisibles avant l'accord, et retirées en un clic. Le point de
 * collecte est un port fermé de cette machine (e2e/server.ts) : rien ne sort.
 */

const env = (name: string): string => {
  const value = process.env[name];
  if (!value) throw new Error(`${name} absent : le globalSetup (e2e/server.ts) n'a pas tourné`);
  return value;
};

// Sans l'animation d'entrée, les captures montrent la page posée.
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

test('lire le message, activer les statistiques puis les retirer', async ({ page }, testInfo) => {
  const shot = (name: string) =>
    page.screenshot({ path: testInfo.outputPath(`${name}.png`), fullPage: true });

  await logIn(page);
  await page
    .getByRole('navigation', { name: 'Navigation principale' })
    .getByRole('link', { name: 'Réglages' })
    .click();

  // Éteintes par défaut : le message et son destinataire se lisent d'abord.
  const section = page.getByRole('region', { name: 'Statistiques d’usage' });
  const enable = section.getByRole('button', { name: 'Activer les statistiques' });
  const disable = section.getByRole('button', { name: 'Désactiver les statistiques' });
  const message = section.getByRole('figure', { name: /Le message exact/ });
  await expect(enable).toBeVisible();
  await expect(message).toContainText('https://127.0.0.1:1/v1/ping');
  await expect(message).toContainText('tiré au hasard à l’activation');
  await shot('1-desactivees');

  // L'activation tire un identifiant, et le réglage survit au rechargement.
  await enable.click();
  await expect(disable).toBeVisible();
  const json = message.locator('code');
  const sent = JSON.parse((await json.textContent()) ?? '') as Record<string, unknown>;
  expect(Object.keys(sent)).toEqual(['schema', 'id', 'version', 'arch']);
  expect(sent.id).toMatch(/^[0-9a-f]{32}$/);
  await page.reload();
  await expect(disable).toBeVisible();
  await expect(json).toContainText(String(sent.id));
  await shot('2-activees');

  // Le retrait vaut tout de suite, même sans réponse du point de collecte.
  await disable.click();
  await expect(section.getByText(/après 90 jours sans message/)).toBeVisible();
  await expect(enable).toBeFocused();
  await shot('3-retirees');
  await page.reload();
  await expect(enable).toBeVisible();
  await expect(section).not.toContainText(String(sent.id));

  // Réactiver tire un nouvel identifiant, sans lien avec l'ancien.
  await enable.click();
  await expect(disable).toBeVisible();
  const again = JSON.parse((await json.textContent()) ?? '') as Record<string, unknown>;
  expect(again.id).toMatch(/^[0-9a-f]{32}$/);
  expect(again.id).not.toBe(sent.id);
  await disable.click();
  await expect(enable).toBeVisible();
});

test('la section tient sur un téléphone, message compris', async ({ page }, testInfo) => {
  await page.setViewportSize({ width: 360, height: 780 });
  await page.goto('/reglages');
  await page.getByLabel('Identifiant').fill(env('FORGENET_E2E_USER'));
  await page.getByLabel('Mot de passe', { exact: true }).fill(env('FORGENET_E2E_PASSWORD'));
  await page.getByRole('button', { name: 'Se connecter' }).click();
  const section = page.getByRole('region', { name: 'Statistiques d’usage' });
  await section.getByRole('button', { name: 'Activer les statistiques' }).click();
  await expect(section.getByRole('button', { name: 'Désactiver les statistiques' })).toBeVisible();

  const overflow = await page.evaluate(
    () => document.documentElement.scrollWidth - document.documentElement.clientWidth
  );
  expect(overflow).toBe(0);
  // La confirmation se lit sans remonter la page.
  await expect(section.getByText(/Statistiques activées/)).toBeInViewport();
  await page.screenshot({ path: testInfo.outputPath('telephone-ecran.png') });
  await page.evaluate(() => window.scrollTo(0, 0));
  await page.screenshot({ path: testInfo.outputPath('telephone.png'), fullPage: true });
  await section.getByRole('button', { name: 'Désactiver les statistiques' }).click();
  await expect(section.getByRole('button', { name: 'Activer les statistiques' })).toBeVisible();
});
