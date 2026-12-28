import Dayjs from 'dayjs';
import { useEffect, useState } from 'react';

// Returns the current time, and renders again at the given interval
export const useCurrentTime = (interval: number) => {
  const [currentTime, setCurrentTime] = useState(() => Dayjs());

  useEffect(() => {
    const timer = setInterval(() => setCurrentTime(Dayjs()), interval);
    return () => clearInterval(timer);
  }, [interval]);

  return currentTime;
};
