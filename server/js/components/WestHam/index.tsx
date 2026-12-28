import { Match, toUKTime, useNextHomeMatch } from './WestHamData';

const DAYS_NOTICE = 7;

// Warns about West Ham home matches, which make Stratford station very busy.
// Shows nothing unless there is one in the next week.
const WestHam = () => {
  const match = useNextHomeMatch();
  if (!match) return null;

  const today = toUKTime();
  if (match.kickOff.isSame(today, 'day')) return <MatchToday match={match} />;
  if (match.kickOff.isBefore(today.add(DAYS_NOTICE, 'day'))) return <MatchSoon match={match} />;
  return null;
};

const MatchToday = ({ match }: { match: Match }) => {
  const { kickOff, arrivingFrom, leavingFrom, leavingUntil } = match;

  return (
    <div className='mx-16 mt-8 p-6 bg-white text-black font-bold'>
      <div className='text-4xl'>West Ham at home today</div>
      <div className='text-2xl mt-2'>
        {match.timeConfirmed ? `${kickOff.format('HH:mm')} v ${match.opponent}` : `v ${match.opponent}, time to be confirmed`}
      </div>
      <div className='text-xl mt-2'>
        {match.timeConfirmed
          ? `Avoid Stratford ${arrivingFrom.format('HH:mm')}–${kickOff.format('HH:mm')} and ${leavingFrom.format('HH:mm')}–${leavingUntil.format('HH:mm')}`
          : 'Stratford will be very busy'}
      </div>
    </div>
  );
};

const MatchSoon = ({ match }: { match: Match }) => (
  <div className='mx-16 mt-8 px-4 py-2 border-2 text-lg'>
    <span className='font-bold'>West Ham at home {match.kickOff.format('ddd D MMM')}</span>
    {match.timeConfirmed ? `, ${match.kickOff.format('HH:mm')}` : ''} v {match.opponent}
  </div>
);

export default WestHam;
