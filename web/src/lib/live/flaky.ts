import { useEffect, useRef, useState } from 'react';

import type { LiveStatus } from './useLive';

/** Coupures qui font proposer le mode économe, et la fenêtre où on les compte. */
export const FLAKY_DROPS = 3;
export const FLAKY_WINDOW_MS = 10 * 60_000;

const DISMISSED_KEY = 'forgenet:mode-econome-propose';

/**
 * Vrai quand la liaison en direct s'est coupée `FLAKY_DROPS` fois en
 * `FLAKY_WINDOW_MS` : le dashboard propose alors le mode économe, sans jamais
 * l'imposer. Un refus vaut pour la session de l'onglet.
 */
export function useFlakyLink(state: LiveStatus['state']): {
  flaky: boolean;
  dismiss: () => void;
} {
  const drops = useRef<number[]>([]);
  const previous = useRef(state);
  const [flaky, setFlaky] = useState(false);
  const [dismissed, setDismissed] = useState(() => {
    try {
      return sessionStorage.getItem(DISMISSED_KEY) === '1';
    } catch {
      return false;
    }
  });

  useEffect(() => {
    const was = previous.current;
    previous.current = state;
    if (state !== 'reconnecting' || was === 'reconnecting') return;
    const now = Date.now();
    drops.current = [...drops.current.filter((t) => now - t < FLAKY_WINDOW_MS), now];
    if (drops.current.length >= FLAKY_DROPS) setFlaky(true);
  }, [state]);

  const dismiss = () => {
    setDismissed(true);
    try {
      sessionStorage.setItem(DISMISSED_KEY, '1');
    } catch {
      // Sans stockage, le refus vaut jusqu'au prochain chargement.
    }
  };

  return { flaky: flaky && !dismissed, dismiss };
}
