export type Turn = { kind: "high" | "low"; time: number };

export type AlertSettings = {
  high: boolean;
  low: boolean;
  leads: readonly number[]; // minutes
  overnight: boolean;
  timeZone: string;
  quiet: { from: string; to: string }; // "HH:MM"
};

export type Alert = { id: string; kind: Turn["kind"]; time: number; lead: number; at: string };

export type Pulse = { start: number; end?: number; weak?: boolean };

export type Pattern = { maxInterval: number; minDuration?: number; sustained: number }; // milliseconds

export type PulseState =
  | { state: "collecting" }
  | { state: "not-met" }
  | { state: "building"; since: number; metAt: number }
  | { state: "met"; since: number };

export type PulseStatus = PulseState & { interval: number | null; duration: number | null };
