import Dayjs from 'dayjs';
import { ArrivalData, Direction, upcomingArrivals, useArrivals, useDisruptions } from './ArrivalsData';

interface Props {
  title: string;
  line: string;
  stationCode: string;
  maxCount?: number;
  direction?: Direction;
}

// How old arrivals can be before we say so
const STALE_AFTER = 1000 * 60 * 3; // 3 minutes

const TFLArrivals = ({ title, line, stationCode, direction, maxCount = 5 }: Props) => {
  const arrivals = useArrivals(stationCode, direction);
  const disruptions = useDisruptions(line);

  return (
    <div className='flex flex-col flex-1 px-16 py-32'>
      <div className='text-2xl mb-4'>
        { title }
      </div>
      { arrivals.data ? <ArrivalsContent data={arrivals.data} maxCount={maxCount} /> : <LoadingMessage /> }
      { arrivals.updatedAt ? <StaleMessage updatedAt={arrivals.updatedAt} /> : null }
      { disruptions.data ? <DisruptionContent count={disruptions.data.length} /> : null }
    </div>
  );
};

const LoadingMessage = () => <div>Loading...</div>;

const StaleMessage = ({ updatedAt }: { updatedAt: number }) => {
  if (Date.now() - updatedAt < STALE_AFTER) return null;
  return <div className='text-xs'>Updated at { Dayjs(updatedAt).format('HH:mm') }</div>;
};

const ArrivalsContent = ({ data, maxCount }: { data: ArrivalData[]; maxCount: number }) => {
  const upcoming = upcomingArrivals(data, Dayjs(), maxCount);

  if (upcoming.length === 0) {
    return <div>No arrivals</div>;
  }

  return (
    <table className=''>
      <tbody>
        { upcoming.map((arrival) => <ArrivalRow key={arrival.id} arrival={arrival} />) }
      </tbody>
    </table>
  );
}

const ArrivalRow = ({ arrival }: { arrival: ArrivalData }) => {
  const minutesUntil = arrival.expectedArrival.diff(Dayjs(), 'minutes');
  const timeIndicator = minutesUntil < 60 ? (
    <div className='text-xs font-bold'>
      { minutesUntil } minute{ minutesUntil === 1 ? '' : 's' }
    </div>
  ) : null;

  return (
    <tr className='flex'>
      <td>{ arrival.expectedArrival.format('HH:mm') }</td>
      <td className='pl-4 pb-2 w-full'>
        { formatName(arrival.destination) }<br/>
        { timeIndicator }
      </td>
      <td>
      </td>
    </tr>
  );
};

const DisruptionContent = ({ count }: { count: number }) => {
  if (count === 0) return null;

  return (
    <div className='mt-4'>
      <div className='p-2 border-2'>
        There { count === 1 ? 'is' : 'are' } { count } disruption{ count === 1 ? '' : 's' } on this line
      </div>
    </div>
  );
};

const formatName = (name: string) => name.replace(' Rail Station', '');

export default TFLArrivals;
