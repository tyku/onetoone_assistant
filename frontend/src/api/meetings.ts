import { invoke } from "./wails";

export type Meeting = { id: string; date: string };

export type ProcessRating = {
  title: string;
  metricKey: string;
  question: string;
  min: number;
  max: number;
  score: number | null;
};

const service = "oneonone/internal/meetings/adapters/wails.MeetingService";

export function startMeeting(employeeId: string) {
  return invoke<Meeting>(`${service}.StartMeeting`, employeeId);
}

export function getProcessRating(meetingId: string) {
  return invoke<ProcessRating>(`${service}.GetProcessRating`, meetingId);
}

export function rateMetric(meetingId: string, metricKey: string, score: number) {
  return invoke<void>(`${service}.RateMetric`, meetingId, metricKey, score);
}
