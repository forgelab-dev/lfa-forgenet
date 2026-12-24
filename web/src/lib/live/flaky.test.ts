import { act, renderHook } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';

import { FLAKY_WINDOW_MS, useFlakyLink } from './flaky';
import type { LiveStatus } from './useLive';

type State = LiveStatus['state'];

function drop(rerender: (p: { state: State }) => void) {
  rerender({ state: 'reconnecting' });
  rerender({ state: 'live' });
}

afterEach(() => {
  vi.useRealTimers();
  sessionStorage.clear();
});

describe('useFlakyLink', () => {
  it('propose le mode économe à la troisième coupure en dix minutes', () => {
    const { result, rerender } = renderHook(({ state }) => useFlakyLink(state), {
      initialProps: { state: 'live' as State },
    });
    drop(rerender);
    drop(rerender);
    expect(result.current.flaky).toBe(false);
    drop(rerender);
    expect(result.current.flaky).toBe(true);
  });

  it('oublie les coupures plus vieilles que la fenêtre', () => {
    vi.useFakeTimers();
    const { result, rerender } = renderHook(({ state }) => useFlakyLink(state), {
      initialProps: { state: 'live' as State },
    });
    drop(rerender);
    drop(rerender);
    vi.advanceTimersByTime(FLAKY_WINDOW_MS + 1);
    drop(rerender);
    expect(result.current.flaky).toBe(false);
  });

  it('un refus vaut pour la session de l’onglet', () => {
    const { result, rerender } = renderHook(({ state }) => useFlakyLink(state), {
      initialProps: { state: 'live' as State },
    });
    drop(rerender);
    drop(rerender);
    drop(rerender);
    act(() => result.current.dismiss());
    expect(result.current.flaky).toBe(false);
    expect(renderHook(() => useFlakyLink('live')).result.current.flaky).toBe(false);
    expect(sessionStorage.getItem('forgenet:mode-econome-propose')).toBe('1');
  });

  it('une coupure qui dure ne compte qu’une fois', () => {
    const { result, rerender } = renderHook(({ state }) => useFlakyLink(state), {
      initialProps: { state: 'live' as State },
    });
    for (let i = 0; i < 5; i++) rerender({ state: 'reconnecting' });
    expect(result.current.flaky).toBe(false);
  });
});
