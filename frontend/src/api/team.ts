export type Team = { id: string; name: string };
export type Member = { id: string; name: string; position: string; teamId: string };
export type Directory = { teams: Team[]; members: Member[] };

const runtimeURL = "/wails/runtime.js";
const service = "oneonone/internal/team/adapters/wails.Service";

async function invoke<T>(method: string, ...args: string[]): Promise<T> {
  const { Call } = await import(/* @vite-ignore */ runtimeURL);
  return Call.ByName(`${service}.${method}`, ...args);
}

export function listDirectory() {
  return invoke<Directory>("List");
}

export function addTeam(name: string) {
  return invoke<Team>("AddTeam", name);
}

export function addMember(name: string, position: string, teamId: string) {
  return invoke<Member>("AddMember", name, position, teamId);
}
