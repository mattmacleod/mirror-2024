import { useEffect, useState } from 'react';

const RETRY_INTERVAL = 1000 * 60 * 1; // 1 minute
const TIMEOUT = 1000 * 30; // 30 seconds

interface PollingState<T> {
  data: T | null;
  updatedAt: number | null;
}

// Fetches data periodically. If a refresh fails, this keeps the previous data
// and tries again after a minute.
//
// fetchData must throw if it fails, and must not change on every render.
export const usePolling = <T>(fetchData: () => Promise<T>, interval: number): PollingState<T> => {
  const [state, setState] = useState<PollingState<T>>({ data: null, updatedAt: null });

  useEffect(() => {
    let stopped = false;
    let timer: ReturnType<typeof setTimeout>;

    const poll = async () => {
      let delay = interval;
      try {
        const data = await withTimeout(fetchData());
        if (stopped) return;
        setState({ data, updatedAt: Date.now() });
      } catch (error) {
        if (stopped) return;
        console.error('Failed to refresh data', error);
        delay = Math.min(interval, RETRY_INTERVAL);
        // Render again anyway, because what is shown can depend on the time
        setState((previous) => ({ ...previous }));
      }
      timer = setTimeout(poll, delay);
    };

    poll();

    return () => {
      stopped = true;
      clearTimeout(timer);
    };
  }, [fetchData, interval]);

  return state;
};

// Without this, a request that never finishes would stop all later ones
const withTimeout = <T>(promise: Promise<T>): Promise<T> => {
  let timer: ReturnType<typeof setTimeout>;
  const timeout = new Promise<never>((_, reject) => {
    timer = setTimeout(() => reject(new Error('Timed out')), TIMEOUT);
  });
  return Promise.race([promise, timeout]).finally(() => clearTimeout(timer));
};
