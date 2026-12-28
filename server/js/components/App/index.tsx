import config from '../../config';
import Calendar from '../Calendar';
import Clock from '../Clock';
import ErrorBoundary from '../ErrorBoundary';
import TFLArrivals from '../TFLArrivals';
import Weather from '../Weather';
import WestHam from '../WestHam';

const App = () => {
  return (
    <div className='h-full w-full bg-black text-white relative'>
      <div className='fixed top-0 w-full flex'>
        <div className='w-1/2'>
          <ErrorBoundary>
            <Clock />
          </ErrorBoundary>
        </div>
        <div className='w-1/2'>
          <ErrorBoundary>
            <Weather latitude={config.latitude} longitude={config.longitude} />
          </ErrorBoundary>
        </div>
      </div>
      <div className='fixed bottom-0 w-full'>
        {config.calendarEnabled ? (
          <ErrorBoundary>
            <Calendar />
          </ErrorBoundary>
        ) : null}
        <ErrorBoundary>
          <WestHam />
        </ErrorBoundary>
        <div className='flex'>
          {config.stations.map((station, i) => (
            <ErrorBoundary key={i}>
              <TFLArrivals {...station} />
            </ErrorBoundary>
          ))}
        </div>
      </div>
    </div>
  );
}

export default App;
