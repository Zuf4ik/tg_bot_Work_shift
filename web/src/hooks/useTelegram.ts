
import { useEffect } from 'react';
import { telegram, hasTelegramSession } from '../api';

export function useTelegram() {
  const params = new URLSearchParams(
    window.location.search,
  );

  const preview =
    !hasTelegramSession &&
    params.get('demo') === '1';

  useEffect(() => {
    telegram?.ready();
    telegram?.expand();
  }, []);

  return {
    preview,
    authorized: hasTelegramSession,
    canAccess: hasTelegramSession || preview,
  };
}
