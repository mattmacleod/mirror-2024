import { WeatherApiResponse } from '@openmeteo/sdk/weather-api-response';
import { fetchWeatherApi } from 'openmeteo';
import Dayjs from 'dayjs';
import { useCallback } from 'react';
import { usePolling } from '../../usePolling';

// Data structure for the weather data we want to use
export interface WeatherData {
  current: {
    temperature: number;
    isDay: boolean;
    weatherCode: number;
  };
  hourly: {
    time: Dayjs.Dayjs;
    temperature: number;
    precipitationProbability: number;
    weatherCode: number;
  }[];
  daily: {
    time: Dayjs.Dayjs;
    weatherCode: number;
    maxTemperature: number;
    minTemperature: number;
  }[];
}

// Base API URL for the OpenMeteo API
const API_URL = 'https://api.open-meteo.com/v1/forecast';

const REFRESH_INTERVAL = 1000 * 60 * 10; // 10 minutes

// Fetch weather data from the OpenMeteo API
const doFetch = async (latitude: number, longitude: number) => {
  const params = {
    "latitude": latitude,
    "longitude": longitude,
    "current": ["temperature_2m", "is_day", "weather_code"],
    "hourly": ["temperature_2m", "precipitation_probability", "weather_code"],
    "daily": ["weather_code", "temperature_2m_max", "temperature_2m_min"],
    "timezone": "Europe/London",
    "forecast_days": 4
  };

  return processWeatherData((await fetchWeatherApi(API_URL, params))[0]);
};

// Process the weather data into our own data structure
export const processWeatherData = (response: WeatherApiResponse): WeatherData => {
  const currentResponse = response.current()!;
  const hourlyResponse = response.hourly()!;
  const dailyResponse = response.daily()!;

  // Days are not always 24 hours long, so count calendar days instead of adding
  // the interval. The first is midnight today.
  const firstHour = Dayjs(Number(hourlyResponse.time()) * 1000);
  const firstDay = Dayjs(Number(dailyResponse.time()) * 1000);
  const hourlyTimes = Array.from(hourlyResponse.variables(0)!.valuesArray()!, (_, i) => firstHour.add(i, 'hour'));
  const dailyTimes = Array.from(dailyResponse.variables(0)!.valuesArray()!, (_, i) => firstDay.add(i, 'day'));

  const hourly = hourlyTimes.map((time, i) => ({
    time,
    temperature: hourlyResponse.variables(0)!.valuesArray()![i],
    precipitationProbability: hourlyResponse.variables(1)!.valuesArray()![i],
    weatherCode: hourlyResponse.variables(2)!.valuesArray()![i],
  }));

  const current = {
    temperature: currentResponse.variables(0)!.value(),
    isDay: currentResponse.variables(1)!.value() === 1,
    weatherCode: currentResponse.variables(2)!.value(),
  };

  const daily = dailyTimes.map((time, i) => ({
    time,
    weatherCode: dailyResponse.variables(0)!.valuesArray()![i],
    maxTemperature: dailyResponse.variables(1)!.valuesArray()![i],
    minTemperature: dailyResponse.variables(2)!.valuesArray()![i],
  }));

  return { current, hourly, daily };
};

// React hook to fetch and process the data periodically
export const useWeatherData = (latitude: number, longitude: number) => {
  const fetchData = useCallback(() => doFetch(latitude, longitude), [latitude, longitude]);
  return usePolling(fetchData, REFRESH_INTERVAL).data;
};
