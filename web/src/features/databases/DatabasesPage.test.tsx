import { timestampFromMs } from '@bufbuild/protobuf/wkt';
import { Code, ConnectError, createRouterTransport } from '@connectrpc/connect';
import { fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { beforeEach, describe, expect, it } from 'vitest';
import { memoryLocation } from 'wouter/memory-location';

import { App } from '../../app/App';
import { AuthService, UserRole } from '../../gen/forgenet/v1/auth_pb';
import { DeploymentService, DeploymentState } from '../../gen/forgenet/v1/deploy_pb';
import { MarketplaceService } from '../../gen/forgenet/v1/marketplace_pb';
import {
  ServiceLinkService,
  type AddServiceLinkRequest,
} from '../../gen/forgenet/v1/servicelink_pb';
import { sessionInterceptors, type TransportFactory } from '../../lib/api/client';

interface Options {
  role?: UserRole;
  /** Aucune base installée : seule l'application boutique tourne. */
  noDatabase?: boolean;
  /** Erreur renvoyée par AddServiceLink, à la place d'une liaison. */
  addError?: ConnectError;
}

const at = (day: number) => timestampFromMs(Date.UTC(2026, 11, day, 12));
const icon = '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 1 1"></svg>';

/**
 * Faux serveur : une base PostgreSQL « pg » reliée à vitrine/web, et deux
 * applications, boutique et vitrine. Gitea (« forge ») a un port http mais pas
 * de port tcp : ce n'est pas une base.
 */
function fakeServer({ role = UserRole.ADMIN, noDatabase = false, addError }: Options = {}) {
  const deployments = [
    { id: 'd1', projectId: 'pg', template: 'postgres', createdAt: at(1) },
    { id: 'd2', projectId: 'forge', template: 'gitea', createdAt: at(2) },
    { id: 'd3', projectId: 'boutique', template: '', createdAt: at(3) },
    { id: 'd4', projectId: 'vitrine', template: '', createdAt: at(4) },
  ]
    .filter((d) => !noDatabase || d.projectId === 'boutique')
    .map((d) => ({ ...d, state: DeploymentState.SUCCESS }));
  const links = noDatabase
    ? []
    : [
        {
          id: 'lnk_1',
          databaseProjectId: 'pg',
          appProjectId: 'vitrine',
          appService: 'web',
          addresses: ['postgres.pg.forgenet.internal:5432'],
          createdBy: 'user:u1',
          createdAt: at(5),
        },
      ];
  const calls: { added: AddServiceLinkRequest[]; removed: string[]; listed: number } = {
    added: [],
    removed: [],
    listed: 0,
  };

  const factory: TransportFactory = (session) =>
    createRouterTransport(
      ({ service }) => {
        service(AuthService, {
          getCurrentUser() {
            return { user: { id: 'u1', username: 'mike', email: 'mike@forgenet.test', role } };
          },
          logout() {
            return {};
          },
        });
        service(DeploymentService, {
          listDeployments() {
            return { deployments };
          },
          listStacks() {
            return {
              stacks: deployments.map((d) => ({
                projectId: d.projectId,
                containers: 1,
                running: 1,
              })),
            };
          },
        });
        service(MarketplaceService, {
          listTemplates() {
            return {
              templates: [
                {
                  id: 'postgres',
                  name: 'PostgreSQL',
                  version: '18.7',
                  iconSvg: icon,
                  ports: [{ service: 'postgres', port: 5432, protocol: 'tcp' }],
                },
                {
                  id: 'gitea',
                  name: 'Gitea',
                  iconSvg: icon,
                  ports: [{ service: 'gitea', port: 3000, protocol: 'http' }],
                },
              ],
            };
          },
        });
        service(ServiceLinkService, {
          listServiceLinks() {
            calls.listed++;
            return { links };
          },
          addServiceLink(req) {
            calls.added.push(req);
            if (addError) throw addError;
            return {
              link: {
                id: 'lnk_2',
                databaseProjectId: req.databaseProjectId,
                appProjectId: req.appProjectId,
                appService: req.appService,
                addresses: ['postgres.pg.forgenet.internal:5432'],
                createdBy: 'user:u1',
                createdAt: at(6),
              },
            };
          },
          removeServiceLink(req) {
            calls.removed.push(req.linkId);
            return {};
          },
        });
      },
      { transport: { interceptors: sessionInterceptors(session) } }
    );
  return { factory, calls };
}

function renderDatabases(server: ReturnType<typeof fakeServer>) {
  sessionStorage.setItem(
    'forgenet.session',
    JSON.stringify({ token: 'jeton', expiresAt: Date.now() + 3_600_000 })
  );
  const location = memoryLocation({ path: '/bases-de-donnees' });
  render(<App transportFactory={server.factory} locationHook={location.hook} />);
}

async function database(name: string) {
  const list = await screen.findByRole('list', { name: 'Bases installées' });
  return within(list).getByRole('listitem', { name });
}

describe('DatabasesPage', () => {
  beforeEach(() => sessionStorage.clear());

  it('montre chaque base, son adresse et ses applications reliées', async () => {
    renderDatabases(fakeServer());

    const pg = await database('pg');
    expect(within(pg).getByText('PostgreSQL 18.7')).toBeInTheDocument();
    expect(within(pg).getByText('postgres.pg.forgenet.internal:5432')).toBeInTheDocument();
    const linked = within(pg).getByRole('list', { name: 'Applications reliées à pg' });
    expect(within(linked).getByText('vitrine / web')).toBeInTheDocument();
    // Gitea n'a pas de port tcp, et boutique est une application.
    expect(screen.getByRole('heading', { level: 2, name: '1 base installée' })).toBeInTheDocument();
    expect(screen.queryByRole('listitem', { name: 'forge' })).not.toBeInTheDocument();
  });

  it('relie le service choisi et l’ajoute à la liste', async () => {
    const server = fakeServer();
    renderDatabases(server);

    const pg = await database('pg');
    fireEvent.click(within(pg).getByRole('button', { name: 'Relier une application' }));
    const app = within(pg).getByLabelText('Application');
    // La base ne se propose pas à elle-même.
    expect(within(app).queryByRole('option', { name: 'pg' })).not.toBeInTheDocument();
    fireEvent.change(app, { target: { value: 'boutique' } });
    fireEvent.change(within(pg).getByLabelText('Service'), { target: { value: ' api ' } });
    fireEvent.click(within(pg).getByRole('button', { name: 'Relier' }));

    expect(
      await within(pg).findByText(
        'boutique / api joint maintenant la base à l’adresse postgres.pg.forgenet.internal:5432.'
      )
    ).toBeInTheDocument();
    expect(server.calls.added).toHaveLength(1);
    expect(server.calls.added[0]).toMatchObject({
      databaseProjectId: 'pg',
      appProjectId: 'boutique',
      appService: 'api',
    });
    const linked = within(pg).getByRole('list', { name: 'Applications reliées à pg' });
    expect(
      within(linked)
        .getAllByRole('listitem')
        .map((li) => li.firstChild?.textContent)
    ).toEqual([
      expect.stringContaining('boutique / api'),
      expect.stringContaining('vitrine / web'),
    ]);
  });

  it('refuse un formulaire incomplet sans appeler le serveur', async () => {
    const server = fakeServer();
    renderDatabases(server);

    const pg = await database('pg');
    fireEvent.click(within(pg).getByRole('button', { name: 'Relier une application' }));
    fireEvent.click(within(pg).getByRole('button', { name: 'Relier' }));

    expect(within(pg).getByText('Choisissez l’application à relier.')).toBeInTheDocument();
    expect(within(pg).getByText('Saisissez le service du fichier Compose.')).toBeInTheDocument();
    expect(within(pg).getByLabelText('Service')).toHaveAttribute('aria-invalid', 'true');
    expect(server.calls.added).toHaveLength(0);
  });

  it('dit clairement que la réserve d’adresses de Docker est épuisée', async () => {
    renderDatabases(
      fakeServer({
        addError: new ConnectError(
          "la réserve d'adresses de Docker est épuisée : retirez des applications inutilisées, ou élargissez default-address-pools dans /etc/docker/daemon.json",
          Code.ResourceExhausted
        ),
      })
    );

    const pg = await database('pg');
    fireEvent.click(within(pg).getByRole('button', { name: 'Relier une application' }));
    fireEvent.change(within(pg).getByLabelText('Application'), { target: { value: 'boutique' } });
    fireEvent.change(within(pg).getByLabelText('Service'), { target: { value: 'api' } });
    fireEvent.click(within(pg).getByRole('button', { name: 'Relier' }));

    expect(await within(pg).findByRole('alert')).toHaveTextContent(
      /^La réserve d'adresses de Docker est épuisée : .*daemon\.json\.$/
    );
    // Le formulaire reste ouvert pour réessayer.
    expect(within(pg).getByRole('button', { name: 'Relier' })).toBeEnabled();
  });

  it('délie après confirmation', async () => {
    const server = fakeServer();
    renderDatabases(server);

    const pg = await database('pg');
    fireEvent.click(within(pg).getByRole('button', { name: 'Délier vitrine / web' }));
    const confirm = within(pg).getByRole('group', { name: 'Délier vitrine / web' });
    fireEvent.click(within(confirm).getByRole('button', { name: 'Confirmer' }));

    await waitFor(() =>
      expect(
        within(pg).queryByRole('list', { name: 'Applications reliées à pg' })
      ).not.toBeInTheDocument()
    );
    expect(server.calls.removed).toEqual(['lnk_1']);
    expect(within(pg).getByText('Aucune application reliée')).toBeInTheDocument();
  });

  it('renvoie vers le Marketplace quand aucune base n’est installée', async () => {
    renderDatabases(fakeServer({ noDatabase: true }));

    expect(
      await screen.findByRole('heading', { level: 2, name: 'Aucune base' })
    ).toBeInTheDocument();
    expect(screen.getByRole('link', { name: 'Ouvrir le Marketplace' })).toHaveAttribute(
      'href',
      '/marketplace'
    );
  });

  it('réserve la page aux administrateurs', async () => {
    const server = fakeServer({ role: UserRole.MEMBER });
    renderDatabases(server);

    expect(await screen.findByText('Réservé aux administrateurs')).toBeInTheDocument();
    expect(server.calls.listed).toBe(0);
  });
});
