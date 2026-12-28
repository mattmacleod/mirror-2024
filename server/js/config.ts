// Settings that the server adds to the page. See getUIConfig in server/ui.go,
// and config/config.go for how to change them for each mirror.
interface Config {
  env: string;
  calendarEnabled: boolean;
  latitude: number;
  longitude: number;
  stations: {
    title: string;
    line: string;
    stationCode: string;
    direction?: 'inbound' | 'outbound';
  }[];
}

declare global {
  interface Window {
    config: Config;
  }
}

export default window.config;
