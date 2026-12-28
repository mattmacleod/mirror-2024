import { useCurrentTime } from '../../useCurrentTime';

const UPDATE_INTERVAL = 1000;

const Clock = () => {
  const currentTime = useCurrentTime(UPDATE_INTERVAL);

  return (
    <div className='p-16'>
      <div className='text-[110px] leading-none font-light'>
        <span>{currentTime.format('HH')}</span>
        <span className='-mx-4 relative -top-[10px]'>:</span>
        <span>{currentTime.format('mm')}</span>
        <span className='text-[30px] relative -top-[55px]'>{currentTime.format('ss')}</span>
      </div>
      <div className='text-2xl'>
        {currentTime.format('dddd Do MMMM')}
      </div>
    </div>
  );
};

export default Clock;
