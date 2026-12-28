import { Component, ReactNode } from 'react';

const RETRY_INTERVAL = 1000 * 60 * 1; // 1 minute

// Contains a crash to one widget, so that it doesn't blank the whole mirror.
// Nobody can reload the page, so this tries the widget again after a while.
class ErrorBoundary extends Component<{ children: ReactNode }, { failed: boolean }> {
  state = { failed: false };
  timer?: ReturnType<typeof setTimeout>;

  static getDerivedStateFromError() {
    return { failed: true };
  }

  componentDidCatch() {
    clearTimeout(this.timer);
    this.timer = setTimeout(() => this.setState({ failed: false }), RETRY_INTERVAL);
  }

  componentWillUnmount() {
    clearTimeout(this.timer);
  }

  render() {
    return this.state.failed ? <div className='p-16'>Unavailable</div> : this.props.children;
  }
}

export default ErrorBoundary;
