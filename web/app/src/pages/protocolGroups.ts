import { builtins, loadProfiles } from "./protocolDrafts";
export type Group = { id: string; name: string; ids: string[] };
const all: string[] = builtins.map((p) => p[0]);
const presets: Group[] = [
  { id: "full", name: "Full subscription", ids: all },
  {
    id: "mobile",
    name: "Mobile access",
    ids: builtins.filter((p) => p[3] === "Mobile").map((p) => p[0]),
  },
  {
    id: "direct-native",
    name: "Direct · sing-box",
    ids: ["hy2-bbr", "tuic", "hy2", "ws", "trojan", "vision", "grpc", "vmess", "anytls", "ss2022"],
  },
];

export const removedKey = "zeroone.protocols.removed-builtins.v1";
export function readRemoved(): string[] {
  try {
    const data: unknown = JSON.parse(localStorage.getItem(removedKey) ?? "[]");
    if (!Array.isArray(data)) return [];
    return [
      ...new Set(data.filter((id): id is string => typeof id === "string" && all.includes(id))),
    ];
  } catch {
    return [];
  }
}
export function visibleCatalog(removed: string[]) {
  const active = builtins.filter(([id]) => !removed.includes(id));
  const groups = presets.map((g) => ({ ...g, ids: g.ids.filter((id) => !removed.includes(id)) }));
  return { active, groups };
}
export function assignmentCatalog() {
  const { active, groups } = visibleCatalog(readRemoved());
  const profiles = [
    ...loadProfiles().map(({ id, label }) => ({ id, label })),
    ...active.map(([id, label]) => ({ id, label })),
  ];
  return {
    profiles,
    groups: [...groups.filter((g) => g.ids.length), ...loadDrafts(profiles.map((p) => p.id))],
  };
}
export function presetDependencies(id: string) {
  return presets.filter((group) => group.ids.includes(id));
}
export const storage = "zeroone.protocol-drafts.v1";
export function loadDrafts(keys: string[]): Group[] {
  try {
    const data: Group[] = JSON.parse(localStorage.getItem(storage) ?? "[]");
    if (!Array.isArray(data)) return [];
    return data
      .filter(
        (g) =>
          g &&
          typeof g.name === "string" &&
          Array.isArray(g.ids) &&
          g.ids.length > 0 &&
          g.ids.every((id) => keys.includes(id)) &&
          new Set(g.ids).size === g.ids.length,
      )
      .map((g) => ({ ...g, id: g.id ?? "legacy-" + g.name }));
  } catch {
    return [];
  }
}

export type Assignment = { groups: string[]; profiles: string[] };
const prefix = "zeroone.protocols.assignments.v1.";
export function assignmentKey(email: string) {
  return prefix + email;
}
export function readAssignment(email: string): Assignment {
  const raw = localStorage.getItem(assignmentKey(email));
  if (!raw) return { groups: [], profiles: [] };
  const value = JSON.parse(raw);
  if (
    ![value.groups, value.profiles].every(
      (a) => Array.isArray(a) && a.every((id) => typeof id === "string"),
    )
  )
    throw new Error("Invalid protocol assignment");
  return value;
}
export function assignedUsers(kind: keyof Assignment, id: string) {
  const users: string[] = [];
  for (const key of Object.keys(localStorage)) {
    if (!key.startsWith(prefix)) continue;
    const email = key.slice(prefix.length);
    if (readAssignment(email)[kind].includes(id)) users.push(email);
  }
  return users;
}
export function canDelete(kind: keyof Assignment, id: string) {
  try {
    const users = assignedUsers(kind, id);
    if (!users.length) return true;
    window.alert("Remove the assignment first in Users → Connect for " + users.join(", ") + ".");
  } catch {
    window.alert("Unable to verify assignments in this browser.");
  }
  return false;
}
