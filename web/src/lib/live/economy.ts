import { useCallback, useSyncExternalStore } from 'react';

/**
 * Mode économe (#181) : plus de direct, des mesures relues toutes les minutes
 * et sur demande. C'est un choix de ce navigateur, pas du compte : on l'active
 * sur le téléphone en données mobiles, pas forcément au bureau. Il est gardé
 * d'une visite à l'autre et suivi entre les onglets.
 */
export const ECONOMY_KEY = 'forgenet:mode-econome';

/** Rythme de la relève en mode économe. */
export const ECONOMY_INTERVAL_MS = 60_000;

/**
 * Délai d'une relève : au-delà, elle est abandonnée et comptée comme ratée. Sur
 * une liaison vraiment mauvaise, un flux peut s'ouvrir puis rester muet, ou un
 * appel ne jamais répondre ; sans délai, « Actualiser » ne ferait plus rien.
 */
export const POLL_TIMEOUT_MS = 30_000;

const listeners = new Set<() => void>();
// Repli quand le stockage du navigateur est refusé.
let memory: boolean | undefined;

function read(): boolean {
  try {
    return localStorage.getItem(ECONOMY_KEY) === '1';
  } catch {
    return false; // stockage refusé (navigation privée stricte) : le direct reste
  }
}

function subscribe(listener: () => void): () => void {
  listeners.add(listener);
  const onStorage = (event: StorageEvent) => {
    if (event.key === ECONOMY_KEY) listener();
  };
  window.addEventListener('storage', onStorage);
  return () => {
    listeners.delete(listener);
    window.removeEventListener('storage', onStorage);
  };
}

/** Active ou coupe le mode économe pour ce navigateur. */
export function setEconomy(on: boolean): void {
  try {
    if (on) localStorage.setItem(ECONOMY_KEY, '1');
    else localStorage.removeItem(ECONOMY_KEY);
  } catch {
    // Sans stockage, le choix vaut pour cette page seulement.
    memory = on;
  }
  for (const listener of listeners) listener();
}

function snapshot(): boolean {
  return memory ?? read();
}

export function useEconomy(): [boolean, (on: boolean) => void] {
  const on = useSyncExternalStore(subscribe, snapshot, () => false);
  const set = useCallback((value: boolean) => setEconomy(value), []);
  return [on, set];
}
