import { act, renderHook, waitFor } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';

import { usePolled } from './usePolled';

vi.mock('../../features/auth/session', () => ({
  useSession: () => ({ token: () => 'jeton', expire: vi.fn() }),
}));

/** Une relève qui ne finit que quand le test le décide. */
function deferredLoad() {
  const pending: (() => void)[] = [];
  const load = vi.fn(
    () =>
      new Promise<void>((resolve) => {
        pending.push(resolve);
      })
  );
  return { load, finish: () => pending.shift()?.() };
}

afterEach(() => {
  vi.useRealTimers();
});

describe('usePolled', () => {
  it('ne double jamais une relève en cours, même appelée directement', async () => {
    const { load, finish } = deferredLoad();
    const { result } = renderHook(() => usePolled(load, true, 60_000));
    await waitFor(() => expect(load).toHaveBeenCalledTimes(1));

    act(() => result.current.refresh());
    act(() => result.current.refresh());
    await act(() => new Promise((r) => setTimeout(r, 20)));
    expect(load).toHaveBeenCalledTimes(1);

    await act(async () => finish());
    await waitFor(() => expect(result.current.status).toMatchObject({ loading: false }));
    act(() => result.current.refresh());
    await waitFor(() => expect(load).toHaveBeenCalledTimes(2));
  });

  it('relit seule à chaque intervalle, et note l’heure de la relève', async () => {
    vi.useFakeTimers({ shouldAdvanceTime: true });
    const load = vi.fn(() => Promise.resolve());
    const { result } = renderHook(() => usePolled(load, true, 60_000));
    await waitFor(() => expect(result.current.status).toMatchObject({ state: 'economy' }));
    await waitFor(() => expect(load).toHaveBeenCalledTimes(1));
    await act(async () => vi.advanceTimersByTimeAsync(60_000));
    expect(load).toHaveBeenCalledTimes(2);
    const status = result.current.status;
    expect(status.state === 'economy' && status.at).toBeTypeOf('number');
  });

  it('garde l’heure de la dernière relève réussie après un échec', async () => {
    const load = vi.fn(() => Promise.resolve());
    const { result } = renderHook(() => usePolled(load, true, 60_000));
    await waitFor(() => expect(result.current.status).toMatchObject({ loading: false }));
    const s1 = result.current.status;
    const at = s1.state === 'economy' ? s1.at : undefined;
    expect(at).toBeDefined();

    load.mockImplementationOnce(() => Promise.reject(new Error('réseau coupé')));
    act(() => result.current.refresh());
    await waitFor(() => expect(result.current.status).toMatchObject({ error: expect.any(String) }));
    expect(result.current.status).toMatchObject({ state: 'economy', at });
  });

  it.each([
    // Comme readSocket : une annulation résout la promesse sans erreur.
    ['un flux muet', 'resolve'],
    // Comme un appel Connect : une annulation rejette la promesse.
    ['un appel sans réponse', 'reject'],
  ] as const)(
    'abandonne %s au bout du délai, au lieu de figer « Actualiser »',
    async (_, onAbort) => {
      vi.useFakeTimers({ shouldAdvanceTime: true });
      const load = vi.fn(
        (signal: AbortSignal) =>
          new Promise<void>((resolve, reject) => {
            signal.addEventListener('abort', () =>
              onAbort === 'resolve' ? resolve() : reject(new Error('annulé'))
            );
          })
      );
      const { result } = renderHook(() => usePolled(load, true, 60_000, 30_000));
      await waitFor(() => expect(result.current.status).toMatchObject({ loading: true }));

      await act(async () => vi.advanceTimersByTimeAsync(30_000));
      expect(result.current.status).toMatchObject({
        state: 'economy',
        loading: false,
        error: 'pas de réponse du serveur',
        at: undefined,
      });

      act(() => result.current.refresh());
      await waitFor(() => expect(load).toHaveBeenCalledTimes(2));
    }
  );

  it('garde la relève suivante prévue après un délai dépassé', async () => {
    vi.useFakeTimers({ shouldAdvanceTime: true });
    const load = vi.fn(
      (signal: AbortSignal) =>
        new Promise<void>((resolve) => signal.addEventListener('abort', () => resolve()))
    );
    renderHook(() => usePolled(load, true, 60_000, 30_000));
    await waitFor(() => expect(load).toHaveBeenCalledTimes(1));
    await act(async () => vi.advanceTimersByTimeAsync(30_000 + 60_000));
    expect(load).toHaveBeenCalledTimes(2);
  });

  it('ne relit rien quand il est coupé', async () => {
    const load = vi.fn(() => Promise.resolve());
    renderHook(() => usePolled(load, false, 60_000));
    await act(() => new Promise((r) => setTimeout(r, 20)));
    expect(load).not.toHaveBeenCalled();
  });
});
