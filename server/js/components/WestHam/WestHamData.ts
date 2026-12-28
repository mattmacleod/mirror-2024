import Dayjs from 'dayjs';
import timezone from 'dayjs/plugin/timezone';
import utc from 'dayjs/plugin/utc';
import { usePolling } from '../../usePolling';

Dayjs.extend(utc);
Dayjs.extend(timezone);

// All times are in UK time, whatever the browser is set to
export interface Match {
  opponent: string;
  kickOff: Dayjs.Dayjs;
  timeConfirmed: boolean;

  // Estimates of when Stratford is busy
  arrivingFrom: Dayjs.Dayjs;
  leavingFrom: Dayjs.Dayjs;
  leavingUntil: Dayjs.Dayjs;
}

const API_URL = '/api/v1/west-ham';

// The server caches the fixtures, so this mostly keeps what we show current
const REFRESH_INTERVAL = 1000 * 60 * 1; // 1 minute

export const toUKTime = (time?: string) => Dayjs(time).tz('Europe/London');

// Returns null if there is no match
const fetchNextHomeMatch = async (): Promise<Match | null> => {
  const response = await fetch(API_URL);
  if (!response.ok) throw new Error(`Unexpected status ${response.status} from ${API_URL}`);

  const match = (await response.json()).nextHomeMatch;
  if (!match) return null;

  return {
    opponent: match.opponent,
    kickOff: toUKTime(match.kickOff),
    timeConfirmed: match.timeConfirmed,
    arrivingFrom: toUKTime(match.arrivingFrom),
    leavingFrom: toUKTime(match.leavingFrom),
    leavingUntil: toUKTime(match.leavingUntil),
  };
};

export const useNextHomeMatch = () => usePolling(fetchNextHomeMatch, REFRESH_INTERVAL).data;
