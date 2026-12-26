import { Code, ConnectError } from '@connectrpc/connect';
import { useCallback, useEffect, useRef, useState } from 'react';

import { useSession } from '../../features/auth/session';
import { describeError } from '../api/errors';
import { ECONOMY_INTERVAL_MS, POLL_TIMEOUT_MS } from './economy';
import { SocketClosed } from './socket';
import type { LiveStatus } from './useLive';

/** Une relève : lire ce qui a changé depuis la précédente, puis rendre la main. */
export type PolledLoad = (signal: AbortSignal, token: string) => Promise<void>;

const TIMEOUT_ERROR = 'pas de réponse du serveur';

/**
 * Relit les mesures à intervalle espacé au lieu de tenir un flux ouvert
 * (mode économe, #181). La relève ne tourne que si la page est visible, et
 * `refresh` la lance tout de suite. Une relève déjà en cours n'est jamais
 * doublée : un second clic sur « Actualiser » sur une connexion lente ne
 * lance rien de plus. Une relève qui dépasse `timeoutMs` est abandonnée et
 * comptée comme ratée, pour qu'elle ne bloque jamais les suivantes.
 */
export function usePolled(
  load: PolledLoad,
  enabled: boolean,
  intervalMs = ECONOMY_INTERVAL_MS,
  timeoutMs = POLL_TIMEOUT_MS
): { status: LiveStatus; refresh: () => void } {
  const { token, expire } = useSession();
  const [at, setAt] = useState<number>();
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string>();
  const [visible, setVisible] = useState(() => !document.hidden);
  // Change à chaque demande d'actualisation : relance l'effet tout de suite.
  const [tick, setTick] = useState(0);
  const running = useRef(false);
  const session = useRef({ token, expire });
  useEffect(() => {
    session.current = { token, expire };
  });

  useEffect(() => {
    const onChange = () => setVisible(!document.hidden);
    document.addEventListener('visibilitychange', onChange);
    return () => document.removeEventListener('visibilitychange', onChange);
  }, []);

  useEffect(() => {
    if (!enabled || !visible) return;
    const abort = new AbortController();
    const { signal } = abort;
    let timer: ReturnType<typeof setTimeout> | undefined;

    const once = async () => {
      if (running.current || signal.aborted) return;
      const current = session.current.token();
      if (!current) {
        session.current.expire();
        return;
      }
      running.current = true;
      setLoading(true);
      // Un signal par relève, coupé par le délai ou par la fin de l'effet. Un
      // minuteur plutôt qu'AbortSignal.timeout : il se retire dès la fin de la
      // relève, et les tests le pilotent avec de faux minuteurs.
      const step = new AbortController();
      const stop = () => step.abort();
      signal.addEventListener('abort', stop, { once: true });
      const limit = setTimeout(stop, timeoutMs);
      try {
        await load(step.signal, current);
        if (signal.aborted) return;
        // readSocket se résout sur une annulation : une relève coupée par le
        // délai finit sans erreur, mais sans données.
        if (step.signal.aborted) {
          setError(TIMEOUT_ERROR);
        } else {
          setAt(Date.now());
          setError(undefined);
        }
      } catch (err) {
        if (signal.aborted) return;
        if (step.signal.aborted) {
          // Coupée par le délai : la relève suivante reste prévue.
          setError(TIMEOUT_ERROR);
        } else if (err instanceof SocketClosed && err.end === 'unauthorized') {
          session.current.expire();
          return;
        } else if (
          !(err instanceof SocketClosed) &&
          ConnectError.from(err).code === Code.Unauthenticated
        ) {
          return; // l'intercepteur de session a déjà fermé la session
        } else {
          // Les chiffres déjà là restent affichés, avec leur heure.
          setError(err instanceof SocketClosed ? 'serveur injoignable' : describeError(err));
        }
      } finally {
        clearTimeout(limit);
        signal.removeEventListener('abort', stop);
        running.current = false;
        if (!signal.aborted) setLoading(false);
      }
      if (!signal.aborted) timer = setTimeout(() => void once(), intervalMs);
    };
    void once();
    return () => {
      abort.abort();
      clearTimeout(timer);
      running.current = false;
    };
  }, [load, enabled, visible, intervalMs, timeoutMs, tick]);

  const refresh = useCallback(() => {
    if (!running.current) setTick((t) => t + 1);
  }, []);

  const status: LiveStatus = !visible
    ? { state: 'paused' }
    : { state: 'economy', at, loading, error };
  return { status, refresh };
}
