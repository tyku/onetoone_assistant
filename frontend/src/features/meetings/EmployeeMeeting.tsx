import { useState } from "react";
import {
  getProcessRating, rateMetric, startMeeting, type Meeting, type ProcessRating,
} from "../../api/meetings";

export function EmployeeMeeting({ employeeId }: { employeeId: string }) {
  const [meeting, setMeeting] = useState<Meeting>();
  const [process, setProcess] = useState<ProcessRating>();
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");

  async function createDraft() {
    if (busy) return;
    setBusy(true);
    setError("");
    try {
      setMeeting(await startMeeting(employeeId));
    } catch {
      setError("Не удалось создать черновик. Попробуй ещё раз.");
    } finally {
      setBusy(false);
    }
  }

  async function openInterview() {
    if (!meeting || busy) return;
    setBusy(true);
    setError("");
    try {
      setProcess(await getProcessRating(meeting.id));
    } catch {
      setError("Не удалось открыть интервью. Попробуй ещё раз.");
    } finally {
      setBusy(false);
    }
  }

  async function saveScore(score: number) {
    if (!meeting || !process || busy) return;
    setBusy(true);
    setError("");
    try {
      await rateMetric(meeting.id, process.metricKey, score);
      setProcess({ ...process, score });
    } catch {
      setError("Не удалось записать оценку. Попробуй ещё раз.");
    } finally {
      setBusy(false);
    }
  }

  return (
    <section className="employee-meeting" aria-busy={busy}>
      {process ? (
        <>
          <h2>{process.title}</h2>
          <fieldset className="meeting-rating" disabled={busy}>
            <legend>{process.question}</legend>
            {Array.from({ length: process.max - process.min + 1 }, (_, i) => process.min + i).map((score) => (
              <button key={score} type="button" aria-pressed={process.score === score} onClick={() => void saveScore(score)}>
                {score}
              </button>
            ))}
          </fieldset>
          <button type="button" className="meeting-secondary" disabled={busy} onClick={() => { setProcess(undefined); setError(""); }}>
            К подготовке
          </button>
        </>
      ) : meeting ? (
        <>
          <h2>Подготовка к интервью</h2>
          <p><time dateTime={meeting.date}>{meeting.date.split("-").reverse().join(".")}</time></p>
          <button type="button" className="meeting-primary" disabled={busy} onClick={() => void openInterview()}>
            Начать интервью
          </button>
        </>
      ) : (
        <button type="button" className="meeting-primary" disabled={busy} onClick={() => void createDraft()}>
          Новое интервью
        </button>
      )}
      {error && <p role="alert">{error}</p>}
    </section>
  );
}
