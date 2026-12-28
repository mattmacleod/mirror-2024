import { usePolling } from '../../usePolling';

// Dates are YYYY-MM-DD, and times are HH:mm. The server has already converted
// them to UK time, so avoid converting them again.
export interface CalendarEvent {
  title: string;
  startDate: string;
  endDate: string; // Inclusive
  startTime?: string;
  endTime?: string;
  allDay: boolean;
  multiDay: boolean;
}

export interface CalendarData {
  today: string;
  events: CalendarEvent[];
}

const API_URL = '/api/v1/calendar';

// The server caches the calendar, so this mostly keeps today's events current.
const REFRESH_INTERVAL = 1000 * 60 * 1; // 1 minute

const fetchCalendar = async (): Promise<CalendarData> => {
  const response = await fetch(API_URL);
  if (!response.ok) throw new Error(`Unexpected status ${response.status} from ${API_URL}`);
  return await response.json();
};

export const useCalendar = () => usePolling(fetchCalendar, REFRESH_INTERVAL).data;
