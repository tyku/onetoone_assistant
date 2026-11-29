import { invoke } from "./wails";

export type Team = { id: string; name: string };
export type Member = { id: string; name: string; position: string; teamId: string };
export type Directory = { teams: Team[]; members: Member[] };

const service = "oneonone/internal/team/adapters/wails.Service";

export function listDirectory() {
  return invoke<Directory>(`${service}.List`);
}

export function addTeam(name: string) {
  return invoke<Team>(`${service}.AddTeam`, name);
}

export function addMember(name: string, position: string, teamId: string) {
  return invoke<Member>(`${service}.AddMember`, name, position, teamId);
}
