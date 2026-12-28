import Dayjs from 'dayjs';
import { afterEach, expect, test, vi } from 'vitest';
import { fetchJSON, processArrivals, TFLArrivalPrediction, upcomingArrivals } from './ArrivalsData';

const prediction = (id: string, expectedArrival: string, direction: 'inbound' | 'outbound' = 'inbound'): TFLArrivalPrediction =>
  ({ id, expectedArrival, direction, destinationName: 'Somewhere' });

afterEach(() => vi.unstubAllGlobals());

test('arrivals are sorted and filtered by direction', () => {
  const predictions = [
    prediction('late', '2026-07-01T12:10:00Z'),
    prediction('other', '2026-07-01T12:05:00Z', 'outbound'),
    prediction('early', '2026-07-01T12:01:00Z'),
  ];
  expect(processArrivals(predictions, 'inbound').map((a) => a.id)).toEqual(['early', 'late']);
  expect(processArrivals(predictions)).toHaveLength(3);
});

test('arrivals are shown in British Summer Time', () => {
  expect(processArrivals([prediction('a', '2026-07-01T12:00:00Z')])[0].expectedArrival.format('HH:mm')).toBe('13:00');
});

test('only arrivals at least a minute away are shown', () => {
  const arrivals = processArrivals([
    prediction('gone', '2026-07-01T11:59:00Z'),
    prediction('now', '2026-07-01T12:00:59Z'),
    prediction('soon', '2026-07-01T12:01:00Z'),
    prediction('later', '2026-07-01T12:05:00Z'),
    prediction('too many', '2026-07-01T12:06:00Z'),
  ]);
  expect(upcomingArrivals(arrivals, Dayjs('2026-07-01T12:00:00Z'), 2).map((a) => a.id)).toEqual(['soon', 'later']);
});

test('API errors are failures, even though they are JSON', async () => {
  vi.stubGlobal('fetch', async () => new Response('{"message": "not recognised"}', { status: 404 }));
  await expect(fetchJSON('/Line/wrong/Disruption')).rejects.toThrow('404');
});
