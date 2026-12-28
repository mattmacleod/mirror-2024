import Dayjs from 'dayjs';
import { CalendarData, CalendarEvent, useCalendar } from './CalendarData';

const DAYS_AHEAD = 7;

// Limits that stop a busy week from pushing the calendar into the weather
const MAX_TODAY = 4;
const MAX_PER_DAY = 3;
const MAX_BARS = 2;

const Calendar = () => {
  const data = useCalendar();

  return (
    <div className='px-16'>
      {data ? <CalendarContent data={data} /> : <div>Loading...</div>}
    </div>
  );
};

const CalendarContent = ({ data }: { data: CalendarData }) => {
  const days = Array.from({ length: DAYS_AHEAD }, (_, i) =>
    Dayjs(data.today).add(i + 1, 'day').format('YYYY-MM-DD')
  );

  return (
    <div>
      <Today today={data.today} events={data.events.filter((event) => event.startDate <= data.today)} />
      <MultiDayBars days={days} events={data.events.filter((event) => event.multiDay)} />
      <div className='grid grid-cols-7 gap-2 mt-2'>
        {days.map((day) => (
          <DayBlock
            key={day}
            day={day}
            events={data.events.filter((event) => !event.multiDay && event.startDate === day)}
          />
        ))}
      </div>
    </div>
  );
};

const Today = ({ today, events }: { today: string; events: CalendarEvent[] }) => {
  // Put things happening at a particular time before all-day ones
  const sorted = [...events.filter((event) => !event.allDay), ...events.filter((event) => event.allDay)];
  const { shown, hidden } = limit(sorted, MAX_TODAY);

  return (
    <div className='mb-8'>
      <div className='text-2xl mb-4'>Today</div>
      {events.length === 0 ? <div className='text-2xl'>Nothing else on</div> : null}
      {shown.map((event, i) => (
        <div key={i} className='flex text-3xl leading-snug'>
          <div className='w-44 shrink-0'>{todayLabel(event, today)}</div>
          <div className='font-bold truncate'>{event.title}</div>
        </div>
      ))}
      <More count={hidden} />
    </div>
  );
};

const todayLabel = (event: CalendarEvent, today: string) => {
  if (event.endDate > today && (event.multiDay || event.startDate < today)) {
    return `to ${Dayjs(event.endDate).format('ddd D')}`;
  }
  if (event.allDay) return 'All day';
  return event.startDate < today ? `to ${event.endTime}` : event.startTime;
};

// Events lasting several days are drawn once, across the days they cover
const MultiDayBars = ({ days, events }: { days: string[]; events: CalendarEvent[] }) => {
  const upcoming = events.filter((event) => event.endDate >= days[0]);
  const { shown, hidden } = limit(upcoming, MAX_BARS);

  return (
    <div>
      <div className='grid grid-cols-7 gap-2'>
        {shown.map((event, i) => {
          const first = days.findIndex((day) => day >= event.startDate);
          const continues = event.endDate > days[days.length - 1];
          const last = continues ? days.length - 1 : days.indexOf(event.endDate);

          return (
            <div
              key={i}
              className='border-2 px-2 text-sm font-bold truncate'
              style={{ gridColumn: `${first + 1} / ${last + 2}` }}
            >
              {event.title}{continues ? ' →' : ''}
            </div>
          );
        })}
      </div>
      <More count={hidden} />
    </div>
  );
};

const DayBlock = ({ day, events }: { day: string; events: CalendarEvent[] }) => {
  const { shown, hidden } = limit(events, MAX_PER_DAY);

  return (
    <div className='border-t-2 pt-2 min-h-32 min-w-0'>
      <div className='text-lg mb-2'>{Dayjs(day).format('ddd D')}</div>
      {shown.map((event, i) => (
        <div key={i} className='text-sm leading-tight mb-2'>
          {event.startTime ? <div>{event.startTime}</div> : null}
          <div className='font-bold line-clamp-2 break-words'>{event.title}</div>
        </div>
      ))}
      <More count={hidden} />
    </div>
  );
};

const More = ({ count }: { count: number }) =>
  count > 0 ? <div className='text-sm'>+{count} more</div> : null;

const limit = (events: CalendarEvent[], max: number) => ({
  shown: events.slice(0, max),
  hidden: Math.max(events.length - max, 0),
});

export default Calendar;
