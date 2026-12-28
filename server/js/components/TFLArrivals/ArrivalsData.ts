import Dayjs from 'dayjs';
import { useCallback } from 'react';
import { usePolling } from '../../usePolling';

const BASE_URL = "https://api.tfl.gov.uk"
const REFRESH_INTERVAL = 1000 * 60 * 1; // 1 minute

export type Direction = 'inbound' | 'outbound';

export interface ArrivalData {
  id: string;
  destination: string;
  expectedArrival: Dayjs.Dayjs;
}

// The API types from the TFL API
export interface TFLArrivalPrediction {
  id: string;
  direction: Direction;
  destinationName: string;
  expectedArrival: string;
};

interface TFLDisruptionReport {
  description: string;
}

// Errors from the API are also JSON, so the status has to be checked
export const fetchJSON = async <T>(path: string): Promise<T> => {
  const response = await fetch(`${BASE_URL}${path}`);
  if (!response.ok) throw new Error(`Unexpected status ${response.status} from ${path}`);
  return await response.json();
};

export const processArrivals = (predictions: TFLArrivalPrediction[], direction?: Direction): ArrivalData[] =>
  predictions
    .filter((prediction) => !direction || prediction.direction === direction)
    .map((prediction) => ({
      id: prediction.id,
      destination: prediction.destinationName,
      expectedArrival: Dayjs(prediction.expectedArrival),
    }))
    .sort((a, b) => a.expectedArrival.diff(b.expectedArrival));

// Leave out anything less than one minute away
export const upcomingArrivals = (arrivals: ArrivalData[], now: Dayjs.Dayjs, maxCount: number) =>
  arrivals
    .filter((arrival) => arrival.expectedArrival.diff(now, 'minutes') >= 1)
    .slice(0, maxCount);

export const useArrivals = (stationCode: string, direction?: Direction) => {
  const fetchData = useCallback(
    async () => processArrivals(await fetchJSON(`/StopPoint/${stationCode}/Arrivals`), direction),
    [stationCode, direction]
  );
  return usePolling(fetchData, REFRESH_INTERVAL);
};

export const useDisruptions = (line: string) => {
  const fetchData = useCallback(
    () => fetchJSON<TFLDisruptionReport[]>(`/Line/${line}/Disruption`),
    [line]
  );
  return usePolling(fetchData, REFRESH_INTERVAL);
};
