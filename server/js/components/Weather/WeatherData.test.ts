import { WeatherApiResponse } from '@openmeteo/sdk/weather-api-response';
import { expect, test } from 'vitest';
import { processWeatherData } from './WeatherData';

// A response that starts at midnight, with the same values for every variable
const response = (midnight: string, days: number) => {
  const section = (count: number) => ({
    time: () => BigInt(Date.parse(midnight) / 1000),
    variables: () => ({ value: () => 1, valuesArray: () => new Float32Array(count) }),
  });
  return {
    current: () => section(1),
    hourly: () => section(days * 24),
    daily: () => section(days),
  } as unknown as WeatherApiResponse;
};

const format = (midnight: string) => {
  const { hourly, daily } = processWeatherData(response(midnight, 4));
  return {
    hours: hourly.slice(0, 3).map((h) => h.time.format('HH:mm')),
    days: daily.map((d) => d.time.format('ddd D HH:mm')),
  };
};

test('winter', () => {
  expect(format('2026-12-28T00:00:00Z')).toEqual({
    hours: ['00:00', '01:00', '02:00'],
    days: ['Mon 28 00:00', 'Tue 29 00:00', 'Wed 30 00:00', 'Thu 31 00:00'],
  });
});

test('British Summer Time', () => {
  expect(format('2026-06-30T23:00:00Z')).toEqual({
    hours: ['00:00', '01:00', '02:00'],
    days: ['Wed 1 00:00', 'Thu 2 00:00', 'Fri 3 00:00', 'Sat 4 00:00'],
  });
});

test('the days are right when the clocks change', () => {
  expect(format('2026-10-23T23:00:00Z').days).toEqual(['Sat 24 00:00', 'Sun 25 00:00', 'Mon 26 00:00', 'Tue 27 00:00']);
  expect(format('2026-03-28T00:00:00Z').days).toEqual(['Sat 28 00:00', 'Sun 29 00:00', 'Mon 30 00:00', 'Tue 31 00:00']);
});
