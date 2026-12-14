import type { MessageInitShape } from '@bufbuild/protobuf';
import { timestampFromDate } from '@bufbuild/protobuf/wkt';
import { Code, ConnectError, createRouterTransport } from '@connectrpc/connect';
import { fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { beforeEach, describe, expect, it } from 'vitest';
import { memoryLocation } from 'wouter/memory-location';

import { App } from '../../app/App';
import { AuthService, UserRole } from '../../gen/forgenet/v1/auth_pb';
import { MailService } from '../../gen/forgenet/v1/mail_pb';
import {
  TelemetryService,
  type GetTelemetryStatusResponseSchema,
} from '../../gen/forgenet/v1/telemetry_pb';
import { sessionInterceptors, type TransportFactory } from '../../lib/api/client';

type Status = MessageInitShape<typeof GetTelemetryStatusResponseSchema>;

const endpoint = 'https://telemetrie.exemple.org/v1/ping';
const installId = '3f6c0b0e9a1d4c2f8e5b7a6d1c0e9f42';

const off: Status = {
  enabled: false,
  message: { schema: 1, id: '', version: '0.17.0', arch: 'arm64' },
  endpoint,
};
const on: Status = {
  enabled: true,
  message: { schema: 1, id: installId, version: '0.17.0', arch: 'arm64' },
  endpoint,
  enabledAt: timestampFromDate(new Date(2026, 11, 14, 11, 30)),
};

interface Options {
  role?: UserRole;
  status?: Status;
  forgotten?: boolean;
  loadError?: ConnectError;
  changeError?: ConnectError;
}

function renderSettings({
  role = UserRole.ADMIN,
  status = off,
  forgotten = true,
  loadError,
  changeError,
}: Options = {}) {
  const calls = { load: 0, enable: 0, disable: 0 };
  const factory: TransportFactory = (session) =>
    createRouterTransport(
      ({ service }) => {
        service(AuthService, {
          getCurrentUser: () => ({
            user: { id: 'u1', username: 'ana', email: 'ana@forgenet.test', role },
          }),
        });
        service(MailService, { getMailStatus: () => ({}) });
        service(TelemetryService, {
          getTelemetryStatus: () => {
            calls.load++;
            if (loadError && calls.load === 1) {
              throw loadError;
            }
            return status;
          },
          enableTelemetry: () => {
            calls.enable++;
            if (changeError) {
              throw changeError;
            }
            return { status: on };
          },
          disableTelemetry: () => {
            calls.disable++;
            if (changeError) {
              throw changeError;
            }
            return { status: off, forgotten };
          },
        });
      },
      { transport: { interceptors: sessionInterceptors(session) } }
    );
  sessionStorage.setItem(
    'forgenet.session',
    JSON.stringify({ token: 'jeton', expiresAt: Date.now() + 3_600_000 })
  );
  render(
    <App transportFactory={factory} locationHook={memoryLocation({ path: '/reglages' }).hook} />
  );
  return calls;
}

const findSection = () => screen.findByRole('region', { name: 'Statistiques d’usage' });
const enableButton = { name: 'Activer les statistiques' };
const disableButton = { name: 'Désactiver les statistiques' };

describe('TelemetrySection', () => {
  beforeEach(() => sessionStorage.clear());

  it('montre le message exact et son destinataire avant l’activation', async () => {
    const calls = renderSettings();
    const section = await findSection();
    await within(section).findByRole('button', enableButton);

    const message = within(section).getByRole('figure', { name: /Le message exact/ });
    expect(message).toHaveTextContent(`POST ${endpoint}`);
    // Les vraies valeurs du serveur, et pas de faux identifiant.
    expect(message).toHaveTextContent(
      '{ "schema": 1, "id": tiré au hasard à l’activation, "version": "0.17.0", "arch": "arm64" }'
    );
    expect(section).toHaveTextContent('L’adresse IP n’est jamais enregistrée');
    expect(within(section).getByRole('link', { name: /ADR-0017/ })).toHaveAttribute(
      'href',
      'https://github.com/forgelab-dev/lfa-forgenet/blob/main/docs/decisions/0017-telemetrie-opt-in.md'
    );
    expect(calls.enable).toBe(0);
  });

  it('active, montre le message avec son identifiant et garde le focus', async () => {
    const calls = renderSettings();
    const section = await findSection();
    fireEvent.click(await within(section).findByRole('button', enableButton));

    const disable = await within(section).findByRole('button', disableButton);
    expect(calls.enable).toBe(1);
    const message = within(section).getByRole('figure', { name: /Le message exact/ });
    expect(JSON.parse(within(message).getByRole('code').textContent)).toEqual({
      schema: 1,
      id: installId,
      version: '0.17.0',
      arch: 'arm64',
    });
    expect(within(section).getByText('14 décembre 2026 à 11:30')).toBeInTheDocument();
    expect(within(section).getByText(/Aucun pour l’instant/)).toBeInTheDocument();
    await waitFor(() => expect(disable).toHaveFocus());
  });

  it('donne la date du dernier envoi réussi', async () => {
    renderSettings({
      status: { ...on, lastSentAt: timestampFromDate(new Date(2026, 11, 15, 12, 5)) },
    });
    const section = await findSection();
    expect(await within(section).findByText('15 décembre 2026 à 12:05')).toBeInTheDocument();
    expect(within(section).queryByText(/Aucun pour l’instant/)).toBeNull();
  });

  it('désactive en un clic et confirme la demande d’effacement', async () => {
    const calls = renderSettings({ status: on });
    const section = await findSection();
    fireEvent.click(await within(section).findByRole('button', disableButton));

    expect(await within(section).findByText(/a reçu la demande d’effacement/)).toBeInTheDocument();
    expect(calls.disable).toBe(1);
    expect(within(section).getByRole('button', enableButton)).toBeInTheDocument();
    expect(section).not.toHaveTextContent(installId);
  });

  it('dit quand l’effacement n’est pas confirmé, la désactivation valant quand même', async () => {
    renderSettings({ status: on, forgotten: false });
    const section = await findSection();
    fireEvent.click(await within(section).findByRole('button', disableButton));

    expect(await within(section).findByText(/après 90 jours sans message/)).toBeInTheDocument();
    expect(within(section).getByRole('button', enableButton)).toBeInTheDocument();
  });

  it('ignore le second clic d’un double-clic, qui annulerait le premier', async () => {
    const calls = renderSettings({ status: on });
    const section = await findSection();
    fireEvent.click(await within(section).findByRole('button', disableButton), { detail: 1 });
    fireEvent.click(await within(section).findByRole('button', enableButton), { detail: 2 });

    expect(calls).toMatchObject({ disable: 1, enable: 0 });
  });

  it('garde l’état affiché quand le serveur refuse le changement', async () => {
    renderSettings({
      status: on,
      changeError: new ConnectError('connexion perdue', Code.Unavailable),
    });
    const section = await findSection();
    fireEvent.click(await within(section).findByRole('button', disableButton));

    expect(await within(section).findByRole('alert')).toHaveTextContent('ne répond pas');
    expect(within(section).getByRole('button', disableButton)).toBeEnabled();
    expect(section).toHaveTextContent(installId);
  });

  it('propose de réessayer quand l’état ne se charge pas', async () => {
    const calls = renderSettings({ loadError: new ConnectError('panne', Code.Unavailable) });
    const section = await findSection();
    const alert = await within(section).findByRole('alert');
    fireEvent.click(within(alert).getByRole('button', { name: 'Réessayer' }));

    expect(await within(section).findByRole('button', enableButton)).toBeInTheDocument();
    expect(calls.load).toBe(2);
  });

  it('reste fermée aux membres, sans appel au serveur', async () => {
    const calls = renderSettings({ role: UserRole.MEMBER });
    await screen.findByText('Les réglages du serveur sont réservés aux administrateurs.');
    expect(screen.queryByRole('region', { name: 'Statistiques d’usage' })).toBeNull();
    expect(calls.load).toBe(0);
  });
});
