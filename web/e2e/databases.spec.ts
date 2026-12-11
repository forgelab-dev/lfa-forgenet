import { execFile } from 'node:child_process';
import { promisify } from 'node:util';

import { expect, test, type Page } from '@playwright/test';

/**
 * Relier une application à une base, puis la délier (#123), sur le vrai
 * serveur et un vrai démon Docker : la fausse base « base » du catalogue
 * d'essai déclare un port tcp, l'application est le template « secret ».
 * Docker dit lui-même si le service est entré sur le réseau de la base et y
 * résout son adresse, puis s'il en est sorti.
 */

const run = promisify(execFile);

const env = (name: string): string => {
  const value = process.env[name];
  if (!value) throw new Error(`${name} absent : le globalSetup (e2e/server.ts) n'a pas tourné`);
  return value;
};

test.use({ baseURL: process.env.FORGENET_E2E_URL });

async function logIn(page: Page): Promise<void> {
  await page.goto('/');
  await expect(page.getByRole('heading', { name: 'Connexion' })).toBeVisible();
  await page.getByLabel('Identifiant').fill(env('FORGENET_E2E_USER'));
  await page.getByLabel('Mot de passe', { exact: true }).fill(env('FORGENET_E2E_PASSWORD'));
  await page.getByRole('button', { name: 'Se connecter' }).click();
  await expect(page.getByRole('navigation', { name: 'Navigation principale' })).toBeVisible();
}

/** Installe un template du catalogue d'essai et attend que sa stack soit saine. */
async function install(page: Page, template: string, name: string, project: string) {
  await page.goto(`/marketplace/${template}`);
  await page.getByLabel('Nom de l’application').fill(project);
  await page.getByRole('button', { name: `Installer ${name}` }).click();
  // Le premier « Réussi » est le badge ; le second, la dernière étape de la frise.
  await expect(
    page.getByRole('region', { name: project }).getByText('Réussi', { exact: true }).first()
  ).toBeVisible({ timeout: 150_000 });
}

/** Noms des conteneurs branchés sur le réseau interne d'une base. */
async function onNetwork(database: string): Promise<string[]> {
  const { stdout } = await run('docker', [
    'network',
    'inspect',
    `forgenet-svc-${database}`,
    '--format',
    '{{range .Containers}}{{.Name}} {{end}}',
  ]);
  return stdout.trim().split(/\s+/).filter(Boolean);
}

/**
 * Vrai si le conteneur résout ce nom par le DNS de Docker : l'alias de la base
 * n'existe que sur son réseau interne, la réponse prouve donc la liaison.
 */
async function resolves(name: string, host: string): Promise<boolean> {
  return run('docker', ['exec', name, 'nslookup', host]).then(
    () => true,
    () => false
  );
}

/** Le conteneur d'un service d'une application déployée par ForgeNet. */
async function container(project: string, service: string): Promise<string> {
  const { stdout } = await run('docker', [
    'ps',
    '--filter',
    `label=com.docker.compose.project=forgenet-${project}`,
    '--filter',
    `label=com.docker.compose.service=${service}`,
    '--format',
    '{{.Names}}',
  ]);
  const name = stdout.trim();
  expect(name, `conteneur ${service} du projet ${project}`).not.toBe('');
  return name;
}

test('relier une application à une base, puis la délier', async ({ page }, testInfo) => {
  test.setTimeout(400_000);
  // e2e-db-<id> et e2e-app-<id> : sans le nom du test du Marketplace
  // (e2e-<id>) en sous-chaîne, pour que chacun retrouve ses propres lignes.
  const database = env('FORGENET_E2E_PROJECT').replace(/^e2e-/, 'e2e-db-');
  const app = env('FORGENET_E2E_PROJECT').replace(/^e2e-/, 'e2e-app-');
  const host = `db.${database}.forgenet.internal`;
  const address = `${host}:5432`;
  const shot = (name: string) =>
    page.screenshot({ path: testInfo.outputPath(`${name}.png`), fullPage: true });

  await logIn(page);
  await install(page, 'base', 'Base de bout en bout', database);
  await install(page, 'secret', 'Secret de bout en bout', app);
  const appContainer = await container(app, 'app');

  // La page, depuis la navigation : la base, son adresse, aucune liaison.
  await page
    .getByRole('navigation', { name: 'Navigation principale' })
    .getByRole('link', { name: 'Bases de données' })
    .click();
  const item = page.getByRole('list', { name: 'Bases installées' }).getByRole('listitem', {
    name: database,
  });
  await expect(item.getByText(address, { exact: true })).toBeVisible();
  await expect(item.getByText('Aucune application reliée')).toBeVisible();
  // L'application n'est pas une base : elle n'a pas sa propre entrée.
  await expect(page.getByRole('listitem', { name: app, exact: true })).toHaveCount(0);
  expect(await onNetwork(database)).not.toContain(appContainer);
  expect(await resolves(appContainer, host)).toBe(false);
  await shot('liaison-1-base');

  // Relier le service app de l'application.
  await item.getByRole('button', { name: 'Relier une application' }).click();
  await item.getByLabel('Application', { exact: true }).selectOption(app);
  await item.getByLabel('Service', { exact: true }).fill('app');
  await shot('liaison-2-formulaire');
  await item.getByRole('button', { name: 'Relier', exact: true }).click();
  await expect(
    item.getByText(`${app} / app joint maintenant la base à l’adresse ${address}.`)
  ).toBeVisible();
  expect(await onNetwork(database)).toContain(appContainer);
  expect(await resolves(appContainer, host)).toBe(true);
  await shot('liaison-3-reliee');

  // La liaison est gardée par le serveur : elle revient après rechargement.
  await page.reload();
  const linked = item.getByRole('list', { name: `Applications reliées à ${database}` });
  await expect(linked.getByText(`${app} / app`)).toBeVisible();

  // Un service qui n'existe pas est refusé par le serveur, sous le formulaire.
  await item.getByRole('button', { name: 'Relier une application' }).click();
  await item.getByLabel('Application', { exact: true }).selectOption(app);
  await item.getByLabel('Service', { exact: true }).fill('absent');
  await item.getByRole('button', { name: 'Relier', exact: true }).click();
  await expect(item.getByRole('alert')).toContainText('absent');
  await shot('liaison-4-service-absent');
  await item.getByRole('button', { name: 'Annuler' }).click();

  // Délier, après confirmation : le service quitte le réseau de la base.
  await linked.getByRole('button', { name: `Délier ${app} / app` }).click();
  await item
    .getByRole('group', { name: `Délier ${app} / app` })
    .getByRole('button', { name: 'Confirmer' })
    .click();
  await expect(item.getByText('Aucune application reliée')).toBeVisible();
  expect(await onNetwork(database)).not.toContain(appContainer);
  expect(await resolves(appContainer, host)).toBe(false);
  await shot('liaison-5-deliee');
});
