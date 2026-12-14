import { timestampDate } from '@bufbuild/protobuf/wkt';
import { ArrowUpRight, ChartNoAxesColumn, CircleCheck, LoaderCircle } from 'lucide-react';
import { useCallback, useId, useRef, useState, type MouseEvent } from 'react';

import { Button } from '../../components/ui/Button';
import { RequestError } from '../../components/ui/RequestError';
import type { GetTelemetryStatusResponse } from '../../gen/forgenet/v1/telemetry_pb';
import { describeError } from '../../lib/api/errors';
import { useRequest } from '../../lib/useRequest';
import { useApi } from '../auth/session';
import { Row } from './Row';

/** La décision qui dit ce qui part, ce qui est gardé et pourquoi. */
const decisionUrl =
  'https://github.com/forgelab-dev/lfa-forgenet/blob/main/docs/decisions/0017-telemetrie-opt-in.md';

const dateTime = new Intl.DateTimeFormat('fr-FR', { dateStyle: 'long', timeStyle: 'short' });

/**
 * Statistiques d'usage opt-in (ADR-0017). Le message exact et son
 * destinataire se lisent avant l'activation. Activer et désactiver se font en
 * un clic, avec le même bouton neutre : refuser est aussi simple qu'accepter,
 * et la page ne pousse vers aucun des deux.
 */
export function TelemetrySection() {
  const api = useApi();
  const load = useCallback(
    (signal: AbortSignal) => api.telemetry.getTelemetryStatus({}, { signal }),
    [api]
  );
  const [request, retry] = useRequest(load);
  // Réponse d'une activation ou d'une désactivation : elle remplace l'état
  // chargé, sans recharger la page.
  const [changed, setChanged] = useState<GetTelemetryStatusResponse>();
  const [notice, setNotice] = useState<string>();
  const [error, setError] = useState<string>();
  const [pending, setPending] = useState(false);
  const toggleButton = useRef<HTMLButtonElement>(null);

  const status = changed ?? (request.status === 'success' ? request.data : undefined);

  async function toggle(event: MouseEvent) {
    // Les deux actions partagent la même place : le second clic d'un
    // double-clic annulerait la première, et réactiverait ce qu'on vient de
    // refuser.
    if (!status || event.detail > 1) {
      return;
    }
    setPending(true);
    setNotice(undefined);
    setError(undefined);
    try {
      if (status.enabled) {
        const res = await api.telemetry.disableTelemetry({});
        setChanged(res.status);
        setNotice(
          res.forgotten
            ? 'Statistiques désactivées : plus rien ne part. Le point de collecte a reçu la demande d’effacement de l’identifiant.'
            : 'Statistiques désactivées : plus rien ne part. Le point de collecte n’a pas confirmé l’effacement : l’identifiant y disparaîtra après 90 jours sans message.'
        );
      } else {
        const res = await api.telemetry.enableTelemetry({});
        setChanged(res.status);
        setNotice(
          'Statistiques activées. Merci : nous saurons qu’une installation de plus est active.'
        );
      }
    } catch (err) {
      setError(describeError(err));
    }
    setPending(false);
    // Un bouton désactivé pendant l'appel perd le focus : il y revient.
    requestAnimationFrame(() => toggleButton.current?.focus());
  }

  return (
    <section
      aria-labelledby="settings-telemetry"
      className="animate-rise rounded-lg border border-iron-800 bg-iron-900 px-5 py-5 sm:px-6"
    >
      <div className="flex flex-wrap items-baseline justify-between gap-x-4 gap-y-2">
        <h2 id="settings-telemetry" className="flex items-center gap-2 text-lg font-semibold">
          <ChartNoAxesColumn aria-hidden="true" className="size-5 text-gold-400" />
          Statistiques d’usage
        </h2>
        {status && (
          <p className="text-xs text-iron-300">{status.enabled ? 'Activées' : 'Désactivées'}</p>
        )}
      </div>
      <div className="mt-4">
        {request.status === 'loading' && (
          <div role="status" className="h-48 animate-pulse rounded-md bg-iron-850">
            <span className="sr-only">Chargement des statistiques d’usage…</span>
          </div>
        )}
        {request.status === 'error' && <RequestError error={request.error} onRetry={retry} />}
        {status && (
          <>
            <p className="max-w-prose text-pretty text-iron-300">
              {status.enabled
                ? 'Une fois par jour, ForgeNet envoie le message ci-dessous, et rien d’autre. Il nous dit combien d’installations sont actives, pas qui les fait tourner.'
                : 'Facultatif : une fois par jour, ForgeNet peut envoyer le message ci-dessous, et rien d’autre, pour que l’équipe sache combien d’installations sont actives. Sans votre accord, rien ne part.'}
            </p>
            <ExactMessage status={status} />
            {status.enabled && <Dates status={status} />}
            <Promises />
            {error && (
              <p
                role="alert"
                className="mt-5 rounded-md border border-danger-400/40 bg-danger-950 px-3 py-2.5 text-sm text-iron-100"
              >
                {error}
              </p>
            )}
            {/* Près du bouton : sur un téléphone, le haut de la section est hors
                de l'écran quand on clique. */}
            <p
              role="status"
              className="empty:hidden mt-5 flex items-start gap-2 rounded-md border border-ok-400/40 px-3 py-2.5 text-sm text-iron-100"
            >
              {notice && (
                <>
                  <CircleCheck aria-hidden="true" className="mt-0.5 size-4 shrink-0 text-ok-400" />
                  <span>{notice}</span>
                </>
              )}
            </p>
            <div className="mt-6 flex flex-wrap items-center gap-x-5 gap-y-2 border-t border-iron-800 pt-5">
              <Button
                ref={toggleButton}
                variant="quiet"
                onClick={(event) => void toggle(event)}
                disabled={pending}
              >
                {pending && <LoaderCircle aria-hidden="true" className="size-4 animate-spin" />}
                {status.enabled ? 'Désactiver les statistiques' : 'Activer les statistiques'}
              </Button>
              <a
                href={decisionUrl}
                target="_blank"
                rel="noreferrer"
                className="inline-flex min-h-11 items-center gap-1.5 text-sm font-medium text-gold-400 hover:text-gold-300"
              >
                Lire la décision complète (ADR-0017)
                <ArrowUpRight aria-hidden="true" className="size-4" />
                <span className="sr-only">(ouvre un nouvel onglet)</span>
              </a>
            </div>
          </>
        )}
      </div>
    </section>
  );
}

/**
 * Le message tel qu'il part, requête comprise. Les valeurs viennent du
 * serveur, qui le construit ; avant l'activation, l'identifiant n'existe pas
 * encore, et la page le dit au lieu d'en montrer un faux.
 */
function ExactMessage({ status }: { status: GetTelemetryStatusResponse }) {
  const captionId = useId();
  const { message } = status;
  if (!message) {
    return null;
  }
  return (
    <figure aria-labelledby={captionId} className="mt-4">
      <figcaption id={captionId} className="text-xs text-iron-300">
        {status.enabled ? 'Le message exact, chaque jour' : 'Le message exact, si vous activez'}
      </figcaption>
      <div className="mt-1.5 rounded-md bg-iron-950 font-mono text-xs leading-relaxed text-iron-100">
        <p className="border-b border-iron-800 px-3 py-2.5 break-all">
          <span className="text-iron-300">POST</span> {status.endpoint}
        </p>
        {/* Le texte se replie au lieu de défiler : tout le message se lit
            d'un coup d'œil, même sur un téléphone. */}
        <pre className="px-3 py-2.5 wrap-anywhere whitespace-pre-wrap">
          <code>
            {`{\n  "schema": ${message.schema},\n  "id": `}
            {message.id ? (
              JSON.stringify(message.id)
            ) : (
              <span className="text-iron-300 italic">tiré au hasard à l’activation</span>
            )}
            {`,\n  "version": ${JSON.stringify(message.version)},\n  "arch": ${JSON.stringify(message.arch)}\n}`}
          </code>
        </pre>
      </div>
    </figure>
  );
}

function Dates({ status }: { status: GetTelemetryStatusResponse }) {
  return (
    <dl className="mt-5 grid gap-x-8 gap-y-3 text-sm sm:grid-cols-2">
      {status.enabledAt && (
        <Row label="Activées le" value={dateTime.format(timestampDate(status.enabledAt))} />
      )}
      <Row
        label="Dernier envoi réussi"
        value={
          status.lastSentAt
            ? dateTime.format(timestampDate(status.lastSentAt))
            : 'Aucun pour l’instant. Le premier part dans l’heure qui suit l’activation ; s’il échoue, ForgeNet réessaie le lendemain.'
        }
      />
    </dl>
  );
}

function Promises() {
  return (
    <ul className="mt-5 grid max-w-prose gap-2 text-sm text-pretty text-iron-300">
      <li>
        <strong className="font-semibold text-iron-100">
          L’adresse IP n’est jamais enregistrée.
        </strong>{' '}
        Le point de collecte la voit le temps de la connexion, comme tout site web, sans l’écrire.
      </li>
      <li>
        <strong className="font-semibold text-iron-100">L’identifiant ne dérive de rien</strong> :
        ni machine, ni domaine, ni compte. Désactiver l’efface de ce serveur et demande son
        effacement au point de collecte.
      </li>
      <li>
        <strong className="font-semibold text-iron-100">Ne partent jamais</strong> : votre domaine,
        vos comptes, vos applications, les journaux, les métriques et la configuration.
      </li>
    </ul>
  );
}
