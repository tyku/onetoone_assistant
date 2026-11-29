import { useEffect, useState, type FormEvent } from "react";
import { addMember, addTeam, listDirectory, type Directory, type Member } from "../../api/team";
import { EmployeeMeeting } from "../meetings/EmployeeMeeting";

type Form = "team" | "member";

export function Workspace() {
  const [directory, setDirectory] = useState<Directory>();
  const [selectedId, setSelectedId] = useState("");
  const [form, setForm] = useState<Form>();
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState("");

  async function load() {
    setLoading(true);
    setError("");
    try {
      setDirectory(await listDirectory());
    } catch {
      setError("Не удалось загрузить команды и сотрудников.");
    } finally {
      setLoading(false);
    }
  }

  useEffect(() => { void load(); }, []);

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!directory || saving) return;
    const values = new FormData(event.currentTarget);
    const name = String(values.get("name") ?? "").trim();
    if (!name) {
      setError(form === "team" ? "Укажи название команды." : "Укажи имя сотрудника.");
      return;
    }

    setSaving(true);
    setError("");
    try {
      if (form === "team") {
        const team = await addTeam(name);
        setDirectory({ ...directory, teams: [...directory.teams, team] });
      } else {
        const member = await addMember(name, String(values.get("position") ?? ""), String(values.get("teamId") ?? ""));
        setDirectory({ ...directory, members: [...directory.members, member] });
        setSelectedId(member.id);
      }
      setForm(undefined);
    } catch {
      setError("Не удалось сохранить данные. Попробуй ещё раз.");
    } finally {
      setSaving(false);
    }
  }

  const selected = directory?.members.find((member) => member.id === selectedId);
  const selectedTeam = directory?.teams.find((team) => team.id === selected?.teamId);
  const unassigned = directory?.members.filter((member) => !member.teamId) ?? [];

  function branch(id: string, name: string, members: Member[]) {
    return (
      <details key={id} open>
        <summary>{name}</summary>
        {members.map((member) => (
          <button
            key={member.id}
            type="button"
            aria-current={member.id === selectedId ? "true" : undefined}
            onClick={() => setSelectedId(member.id)}
          >
            {member.name}
          </button>
        ))}
      </details>
    );
  }

  return (
    <div className="workspace">
      <aside className="sidebar" aria-label="Команды и сотрудники">
        <button type="button" disabled={!directory || saving} onClick={() => { setForm("team"); setError(""); }}>
          Добавить команду
        </button>
        <button type="button" disabled={!directory || saving} onClick={() => { setForm("member"); setError(""); }}>
          Добавить сотрудника
        </button>
        {form && (
          <form key={form} onSubmit={submit}>
            <fieldset disabled={saving}>
              <label>
                {form === "team" ? "Название команды" : "Имя сотрудника"}
                <input name="name" required autoFocus />
              </label>
              {form === "member" && (
                <>
                  <label>Должность<input name="position" /></label>
                  <label>
                    Команда
                    <select name="teamId" defaultValue="">
                      <option value="">Без команды</option>
                      {directory?.teams.map((team) => <option key={team.id} value={team.id}>{team.name}</option>)}
                    </select>
                  </label>
                </>
              )}
              <div className="form-actions">
                <button type="submit">Сохранить</button>
                <button type="button" onClick={() => { setForm(undefined); setError(""); }}>Отмена</button>
              </div>
            </fieldset>
          </form>
        )}
        {error && <p role="alert">{error}</p>}
        {!directory && !loading && <button type="button" onClick={load}>Повторить загрузку</button>}
        <nav aria-label="Дерево команд">
          {directory?.teams.map((team) => branch(team.id, team.name, directory.members.filter((member) => member.teamId === team.id)))}
          {unassigned.length > 0 && branch("", "Без команды", unassigned)}
        </nav>
      </aside>
      <main>
        <h1>{selected?.name ?? "Встречи 1:1"}</h1>
        {selected ? (
          <>
            <p>{[selected.position, selectedTeam?.name ?? "Без команды"].filter(Boolean).join(" · ")}</p>
            <EmployeeMeeting key={selected.id} employeeId={selected.id} />
          </>
        ) : (
          <p>{loading ? "Загрузка…" : directory?.members.length ? "Выбери сотрудника слева." : "Добавь сотрудника, чтобы открыть профиль."}</p>
        )}
      </main>
    </div>
  );
}
