export interface CountdownResult {
  hours: number;
  minutes: number;
  seconds: number;
  totalSeconds: number;
  expired: boolean;
}

export class CountdownTimer {
  private targetDate: Date;
  private intervalId: number | null = null;
  private callback: (result: CountdownResult) => void;

  constructor(
    targetDate: Date | string,
    callback: (result: CountdownResult) => void
  ) {
    this.targetDate =
      typeof targetDate === "string" ? new Date(targetDate) : targetDate;
    this.callback = callback;
  }

  start(): void {
    this.update();
    this.intervalId = window.setInterval(() => {
      this.update();
    }, 1000);
  }

  stop(): void {
    if (this.intervalId !== null) {
      clearInterval(this.intervalId);
      this.intervalId = null;
    }
  }

  private update(): void {
    const now = new Date();
    const diff = this.targetDate.getTime() - now.getTime();
    const totalSeconds = Math.floor(diff / 1000);
    const expired = totalSeconds <= 0;

    const result: CountdownResult = {
      hours: expired ? 0 : Math.floor(totalSeconds / 3600),
      minutes: expired ? 0 : Math.floor((totalSeconds % 3600) / 60),
      seconds: expired ? 0 : totalSeconds % 60,
      totalSeconds,
      expired,
    };

    this.callback(result);

    if (expired) {
      this.stop();
    }
  }

  getCurrent(): CountdownResult {
    const now = new Date();
    const diff = this.targetDate.getTime() - now.getTime();
    const totalSeconds = Math.floor(diff / 1000);
    const expired = totalSeconds <= 0;

    return {
      hours: expired ? 0 : Math.floor(totalSeconds / 3600),
      minutes: expired ? 0 : Math.floor((totalSeconds % 3600) / 60),
      seconds: expired ? 0 : totalSeconds % 60,
      totalSeconds,
      expired,
    };
  }
}
