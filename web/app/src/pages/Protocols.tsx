import {
  readRemoved,
  removedKey,
  visibleCatalog,
  presetDependencies,
  assignedUsers,
  storage,
  loadDrafts,
  canDelete,
  type Group,
} from "./protocolGroups";
import { useSummary } from "../api/hooks";
import { Link } from "wouter";
import { useState } from "react";
import ProtocolDetails from "./ProtocolDetails";
import snapshot from "./protocolDetails.json";
import AddProtocol from "./AddProtocol";
import {
  builtins,
  loadProfiles,
  profileStorage,
  routeOf,
  type ProtocolDraft,
  type CatalogRow,
} from "./protocolDrafts";
import { useSearchParams } from "wouter";
import {
  Undo2,
  ChevronRight,
  Check,
  ChevronDown,
  ChevronUp,
  Plus,
  Search,
  Trash2,
  X,
} from "lucide-react";
import PageHeader from "../components/PageHeader";
import { useToast } from "../components/Toast";

type Key = string;
type DeletedProfile = {
  id: Key;
  label: string;
  custom?: ProtocolDraft;
  index: number;
  selected: Key[];
  initial: Key[];
  editing: string;
};
const muted = "text-muted dark:text-muted-dark";
export default function Protocols() {
  const [history, setHistory] = useState<DeletedProfile[]>([]);
  const [deleteError, setDeleteError] = useState<{ id: string; message: string } | null>(null);
  const latest = history.at(-1);
  const [local, setLocal] = useState(loadProfiles);
  const [removed, setRemoved] = useState(readRemoved);
  const { active, groups: presets } = visibleCatalog(removed);
  const all = presets[0].ids;
  const profiles: readonly CatalogRow[] = [
    ...local.map((p): CatalogRow => [p.id, p.label, p.port, routeOf(p.template)]),
    ...active,
  ];
  const [drafts, setDrafts] = useState(() => loadDrafts(profiles.map(([id]) => id)));
  const catalog: Record<
    string,
    {
      protocol: string;
      address: string;
      settings: Record<string, string>;
      transport: string;
      network: string;
    }
  > = { ...snapshot };
  for (const p of local) {
    const { protocol, transport, network } = snapshot[p.template];
    catalog[p.id] = { protocol, transport, network, address: p.address, settings: p.settings };
  }
  const [selected, setSelected] = useState<Key[]>(all);
  const [initial, setInitial] = useState<Key[]>(all);
  const [editing, setEditing] = useState("");
  const [name, setName] = useState("");
  const [query, setQuery] = useState("");
  const [filter, setFilter] = useState("All");
  const toast = useToast();
  const [params, setParams] = useSearchParams();
  const focused = profiles.find((p) => p[0] === params.get("profile"));
  const editingProfile = local.find((p) => p.id === params.get("edit"));
  const adding = params.get("add") === "1";
  function showEditor(id?: string) {
    const next = new URLSearchParams(params);
    next.delete("profile");
    next.delete("edit");
    next.delete("add");
    if (id) next.set("edit", id);
    else next.set("add", "1");
    setParams(next, { replace: true });
  }
  function inspect(id?: Key) {
    setDeleteError(null);
    const next = new URLSearchParams(params);
    next.delete("add");
    next.delete("edit");
    if (id) next.set("profile", id);
    else next.delete("profile");
    setParams(next, { replace: true });
  }
  function saveProfiles(rows: ProtocolDraft[]) {
    try {
      localStorage.setItem(profileStorage, JSON.stringify(rows));
      setLocal(rows);
      return true;
    } catch {
      return false;
    }
  }
  function saveProfile(p: ProtocolDraft, select: boolean) {
    if (!catalogUnchanged()) return false;
    if (
      !saveProfiles(
        editingProfile ? local.map((row) => (row.id === p.id ? p : row)) : [p, ...local],
      )
    )
      return false;
    if (select) setSelected((keys) => [...keys, p.id]);
    setQuery("");
    setFilter("All");
    inspect();
    toast.show(
      select
        ? "Protocol saved locally and selected. Save the group to keep its membership."
        : "Protocol saved in this browser.",
      "ok",
    );
    return true;
  }
  function catalogUnchanged(
    report: (message: string) => void = (message) => toast.show(message, "bad"),
  ) {
    try {
      if (
        JSON.stringify(readRemoved()) === JSON.stringify(removed) &&
        JSON.stringify(loadProfiles()) === JSON.stringify(local) &&
        JSON.stringify(loadDrafts(profiles.map(([id]) => id))) === JSON.stringify(drafts)
      )
        return true;
    } catch {
      report("Unable to verify browser storage.");
      return false;
    }
    report("Another tab changed the catalog. Refresh before continuing.");
    return false;
  }
  function updateRemoved(next: string[]) {
    try {
      localStorage.setItem(removedKey, JSON.stringify(next));
      setRemoved(next);
      return true;
    } catch {
      return false;
    }
  }

  function deleteProtocol(id: Key) {
    function report(message: string) {
      if (focused?.[0] === id) setDeleteError({ id, message });
      else toast.show(message, "warn");
    }
    if (!catalogUnchanged(report)) return;
    const index = local.findIndex((p) => p.id === id);
    const custom = local[index];
    const label = profiles.find((p) => p[0] === id)?.[1];
    if (!label) return;
    try {
      const users = assignedUsers("profiles", id);
      if (users.length)
        return report(
          "Remove this profile from " + users.join(", ") + " in Users → Connect first.",
        );
      const draftsUsing = drafts.filter((g) => g.ids.includes(id)).map((g) => g.name);
      if (draftsUsing.length)
        return report("Remove this profile from " + draftsUsing.join(", ") + " first.");
      const assigned = presetDependencies(id).filter((g) => assignedUsers("groups", g.id).length);
      if (assigned.length)
        return report(
          "Unassign " + assigned.map((g) => g.name).join(", ") + " in Users → Connect first.",
        );
    } catch {
      return report("Cannot verify local assignments.");
    }
    const saved = custom
      ? saveProfiles(local.filter((p) => p.id !== id))
      : updateRemoved([...removed, id]);
    if (!saved) return report("Could not update local storage.");
    setHistory((rows) => [...rows, { id, label, custom, index, selected, initial, editing }]);
    setSelected((keys) => keys.filter((key) => key !== id));
    setInitial((keys) => keys.filter((key) => key !== id));
    if (focused?.[0] === id) inspect();
  }

  function restoreProtocol(id: Key, undo = false) {
    if (!catalogUnchanged()) return;
    const entry = history.find((item) => item.id === id);
    const custom = entry?.custom;
    const label = custom?.label ?? builtins.find(([key]) => key === id)?.[1];
    if (!label) return;
    if (custom) {
      if (local.some((p) => p.label.toLowerCase() === label.toLowerCase())) {
        toast.show("Rename the other profile called " + label + " before undoing.", "warn");
        return;
      }
      const rows = [...local];
      rows.splice(entry.index, 0, custom);
      if (!saveProfiles(rows)) return toast.show("Could not restore the profile.", "bad");
    } else {
      const next = removed.filter((key) => key !== id);
      try {
        const assigned = presetDependencies(id).filter((g) => assignedUsers("groups", g.id).length);
        if (
          assigned.length &&
          !window.confirm(
            "Restore " +
              label +
              " to assigned local presets including " +
              assigned.map((g) => g.name).join(", ") +
              "?",
          )
        )
          return;
      } catch {
        return toast.show("Cannot verify local assignments.", "bad");
      }
      if (!updateRemoved(next)) return toast.show("Could not restore the profile.", "bad");
      if (!editing && !dirty) {
        const preset = presets.find((g) => g.ids.length && g.ids.join(",") === selected.join(","));
        if (preset) {
          const ids = visibleCatalog(next).groups.find((g) => g.id === preset.id)!.ids;
          setInitial(ids);
          setSelected(ids);
        }
      }
    }
    // Reapply the old ordering only when the operator has not changed the draft since deletion.
    if (
      entry &&
      editing === entry.editing &&
      entry.selected.filter((k) => k !== id).join(",") === selected.join(",") &&
      entry.initial.filter((k) => k !== id).join(",") === initial.join(",")
    ) {
      setSelected(entry.selected);
      setInitial(entry.initial);
    }
    setHistory((rows) => rows.filter((item) => item.id !== id));
    if (!undo) {
      setQuery("");
      setFilter("All");
      toast.show(label + " restored locally.", "ok");
    }
  }
  const groups = [...presets, ...drafts];
  const visible = profiles.filter(
    ([id, label, port, route]) =>
      (filter === "All" || filter === route) &&
      [
        label,
        port,
        route,
        catalog[id].transport,
        catalog[id].protocol,
        catalog[id].network,
        catalog[id].address,
        ...Object.values(catalog[id].settings),
      ]
        .join(" ")
        .toLowerCase()
        .includes(query.trim().toLowerCase()),
  );
  const browse = focused && !visible.some((p) => p[0] === focused[0]) ? profiles : visible;
  const index = browse.findIndex((p) => p === focused);
  const dirty = name !== editing || initial.join(",") !== selected.join(",");
  function open(g?: Group) {
    if (dirty && !window.confirm("Discard the current unsaved selection?")) return;
    const isDraft = g && drafts.includes(g);
    setName(isDraft ? g.name : "");
    setEditing(isDraft ? g.name : "");
    setSelected(g?.ids ?? []);
    setInitial(g?.ids ?? []);
    setQuery("");
    setFilter("All");
  }
  function store(next: Group[]) {
    if (!catalogUnchanged()) return false;
    try {
      localStorage.setItem(storage, JSON.stringify(next));
      setDrafts(next);
      return true;
    } catch {
      toast.show("Could not save drafts in this browser.", "bad");
      return false;
    }
  }
  function save() {
    const key = name.trim();
    if (!key || !selected.length) return;
    if (groups.some((g) => g.name !== editing && g.name.toLowerCase() === key.toLowerCase())) {
      toast.show("Choose a unique group name.", "bad");
      return;
    }
    const group = {
      id: drafts.find((g) => g.name === editing)?.id ?? crypto.randomUUID(),
      name: key,
      ids: selected,
    };
    if (store(editing ? drafts.map((g) => (g.name === editing ? group : g)) : [...drafts, group])) {
      setName(key);
      setEditing(key);
      setInitial(selected);
      toast.show("Draft saved in this browser.", "ok");
    }
  }
  function move(i: number, delta: number) {
    const ids = selected.slice();
    ids.splice(i + delta, 0, ...ids.splice(i, 1));
    setSelected(ids);
  }
  function toggle(id: Key) {
    setSelected(selected.includes(id) ? selected.filter((k) => k !== id) : [...selected, id]);
  }
  const summary = useSummary();
  const matchingGroup =
    groups.find((g) => g.name === editing) ||
    presets.find((g) => g.ids.length && g.ids.join(",") === selected.join(","));
  function remove() {
    if (!matchingGroup || !canDelete("groups", matchingGroup.id)) return;
    if (
      window.confirm("Delete this local draft?") &&
      store(drafts.filter((g) => g.name !== editing))
    ) {
      setEditing("");
      setName("");
      setSelected(all);
      setInitial(all);
    }
  }
  return (
    <>
      <PageHeader
        title="Protocols"
        subtitle={active.length + " templates · " + local.length + " custom profiles"}
        actions={
          <>
            <button className="btn" onClick={() => open()}>
              <Plus size={15} /> New group
            </button>
            <button className="btn btn-primary" onClick={() => showEditor()}>
              <Plus size={15} /> Add protocol
            </button>
          </>
        }
      />
      <div className="mb-4 flex flex-wrap items-center gap-2">
        {groups.map((g, i) => (
          <button
            key={g.name}
            disabled={!g.ids.length}
            className="btn"
            onClick={() => open(g)}
            title={i < 3 ? "Use this preset as a starting point" : "Open saved draft"}
          >
            {i >= 3 && <span className="text-accent text-xs">Draft</span>}
            {g.name}
            <span className={muted + " text-xs"}>{g.ids.length}</span>
          </button>
        ))}
      </div>
      {!!removed.length && (
        <details className="panel mb-4 px-4 py-3 text-sm">
          <summary className="cursor-pointer font-medium">
            Deleted profiles · {removed.length}
          </summary>
          <div className="panel-divide mt-2">
            {builtins
              .filter(([id]) => removed.includes(id))
              .map(([id, label]) => (
                <div key={id} className="flex items-center justify-between gap-2 py-2">
                  <span>{label}</span>
                  <button
                    className="btn"
                    aria-label={"Restore " + label}
                    onClick={() => restoreProtocol(id)}
                  >
                    Restore
                  </button>
                </div>
              ))}
          </div>
        </details>
      )}
      <div className="grid gap-4 lg:grid-cols-[minmax(0,1fr)_310px] xl:grid-cols-[minmax(0,1fr)_340px]">
        <section className="panel min-w-0 self-start">
          <div className="flex flex-wrap items-center gap-3 p-4">
            <label className="relative min-w-36 flex-1">
              <Search size={15} className={muted + " absolute top-2.5 left-3"} />
              <input
                className="input pl-9"
                placeholder="Find a profile or port"
                aria-label="Search profiles"
                value={query}
                onChange={(e) => setQuery(e.currentTarget.value)}
              />
            </label>
            <div className="flex gap-1">
              {["All", "Direct", "Mobile"].map((f) => (
                <button
                  className={
                    "rounded-md px-2 py-1.5 text-xs font-semibold " +
                    (f === filter ? "bg-accent/10 text-accent" : muted)
                  }
                  key={f}
                  onClick={() => setFilter(f)}
                >
                  {f}
                </button>
              ))}
            </div>
          </div>
          <div className={"flex items-center justify-between px-4 pb-2 text-xs " + muted}>
            <span>{visible.length} profiles · Click a name for details</span>
            <button
              disabled={!visible.length}
              onClick={() => setSelected([...new Set([...selected, ...visible.map((p) => p[0])])])}
            >
              Select visible
            </button>
          </div>
          <div className="panel-divide">
            {visible.map(([id, label, port, route]) => (
              <div
                key={id}
                className="hover:bg-bg dark:hover:bg-bg-dark flex items-center gap-3 px-4 text-sm"
              >
                <input
                  type="checkbox"
                  aria-label={"Select " + label}
                  className="accent-accent h-4 w-4 shrink-0 cursor-pointer"
                  checked={selected.includes(id)}
                  onChange={() => toggle(id)}
                />
                <button
                  aria-label={"View " + label + " details"}
                  aria-haspopup="dialog"
                  onClick={() => inspect(id)}
                  className="group flex min-w-0 flex-1 cursor-pointer items-center gap-2 py-2.5 text-left sm:gap-3"
                >
                  <span className="min-w-0 flex-1">
                    <span className="group-hover:text-accent font-medium break-all">{label}</span>
                    {id.startsWith("local-") && (
                      <span className="text-accent ml-1 text-xs">Local</span>
                    )}
                    <span className={muted + " mt-0.5 block text-xs"}>
                      {catalog[id].transport}
                      {catalog[id].transport !== catalog[id].network
                        ? " · " + catalog[id].network
                        : ""}
                      {catalog[id].protocol === "Shadowsocks 2022" ? " · AEAD" : " · TLS"}
                    </span>
                  </span>
                  <span className={muted + " hidden text-xs sm:block"}>{route}</span>
                  <span className="w-10 text-right font-mono text-xs">{port}</span>
                  <span className="text-accent flex items-center text-xs font-medium">
                    <span className="hidden xl:inline">Details</span>
                    <ChevronRight size={15} />
                  </span>
                </button>
                <button
                  type="button"
                  aria-label={"Delete " + label}
                  title={"Delete " + label}
                  className="text-bad dark:text-bad-dark hover:bg-bad/10 shrink-0 cursor-pointer rounded-md p-2"
                  onClick={() => deleteProtocol(id)}
                >
                  <Trash2 size={16} />
                </button>
              </div>
            ))}
            {!visible.length && <p className={muted + " p-5 text-sm"}>No matching profiles.</p>}
          </div>
        </section>
        <section className="panel min-w-0 self-start p-4 lg:sticky lg:top-0">
          <div className="flex items-center justify-between">
            <h2 className="text-sm font-semibold">{editing ? "Edit draft" : "Group draft"}</h2>
            {editing && (
              <button aria-label="Delete draft" onClick={remove}>
                <Trash2 size={15} />
              </button>
            )}
          </div>
          <p className={muted + " my-2 text-xs"}>
            Saved in this browser only. Customer subscriptions stay unchanged.
          </p>
          <input
            className="input"
            placeholder="Group name"
            aria-label="Group name"
            maxLength={40}
            value={name}
            onChange={(e) => setName(e.currentTarget.value)}
          />
          <div className="mt-4 mb-2 flex justify-between text-xs">
            <strong>Subscription order · {selected.length}</strong>
            <button className={muted} disabled={!selected.length} onClick={() => setSelected([])}>
              Clear
            </button>
          </div>
          <div className="max-h-80 overflow-y-auto">
            {selected.map((id, i) => {
              const label = profiles.find((p) => p[0] === id)![1];
              return (
                <div key={id} className="flex items-center gap-1 py-1 text-xs">
                  <span className={muted + " w-5 tabular-nums"}>{i + 1}</span>
                  <button
                    className="hover:text-accent min-w-0 flex-1 text-left break-all"
                    aria-haspopup="dialog"
                    onClick={() => inspect(id)}
                  >
                    {label}
                  </button>
                  <button
                    className="p-1 disabled:opacity-25"
                    disabled={i === 0}
                    aria-label={"Move up " + label}
                    onClick={() => move(i, -1)}
                  >
                    <ChevronUp size={14} />
                  </button>
                  <button
                    className="p-1 disabled:opacity-25"
                    disabled={i === selected.length - 1}
                    aria-label={"Move down " + label}
                    onClick={() => move(i, 1)}
                  >
                    <ChevronDown size={14} />
                  </button>
                  <button className="p-1" aria-label={"Remove " + label} onClick={() => toggle(id)}>
                    <X size={13} />
                  </button>
                </div>
              );
            })}
            {!selected.length && (
              <p className={muted + " py-5 text-xs"}>Select profiles from the catalog.</p>
            )}
          </div>
          <button
            className="btn btn-primary mt-4 w-full justify-center"
            disabled={!name.trim() || !selected.length}
            onClick={save}
          >
            <Check size={14} />
            {editing ? "Update draft" : "Save draft"}
          </button>
          {matchingGroup && !dirty && (
            <details className="mt-3 text-sm">
              <summary className="cursor-pointer font-medium">Assign to user</summary>
              <p className={muted + " mt-2 text-xs"}>
                Review {matchingGroup.name} in the user’s Connect tab.
              </p>
              <div className="mt-2 flex flex-wrap gap-2">
                {summary.data?.user_items.map((u) => (
                  <Link
                    key={u.email}
                    className="btn"
                    href={
                      "/users?" + new URLSearchParams({ user: u.email, group: matchingGroup.id })
                    }
                  >
                    {u.email}
                  </Link>
                ))}
              </div>
            </details>
          )}
        </section>
      </div>
      {latest && (
        <div
          data-undo-bar=""
          className="fixed bottom-14 left-1/2 z-[60] flex w-max max-w-[94vw] -translate-x-1/2 items-center gap-3 rounded-xl bg-slate-900 px-4 py-3 text-sm text-white shadow-xl dark:bg-slate-700"
        >
          <span role="status" className="line-clamp-2 min-w-0 break-words">
            {latest.label} deleted{history.length > 1 ? " · " + history.length + " deletions" : ""}
          </span>
          <button
            type="button"
            className="flex shrink-0 items-center gap-1 rounded-md bg-white px-3 py-1.5 font-semibold text-slate-900 hover:bg-slate-100"
            onClick={() => restoreProtocol(latest.id, true)}
          >
            <Undo2 size={15} />
            Undo
          </button>
          <button
            type="button"
            aria-label="Dismiss undo"
            className="shrink-0 rounded p-1 hover:bg-white/10"
            onClick={() => setHistory((items) => items.slice(0, -1))}
          >
            <X size={16} />
          </button>
        </div>
      )}
      {(adding || editingProfile) && (
        <AddProtocol
          existing={editingProfile}
          profiles={[...profiles, ...builtins.filter(([id]) => removed.includes(id))]}
          close={() => inspect(editingProfile?.id)}
          save={saveProfile}
        />
      )}
      {focused && !adding && !editingProfile && (
        <ProtocolDetails
          id={focused[0]}
          draft={local.find((p) => p.id === focused[0])}
          onEdit={() => showEditor(focused[0])}
          onDelete={() => deleteProtocol(focused[0])}
          deleteError={deleteError?.id === focused[0] ? deleteError.message : undefined}
          label={focused[1]}
          port={focused[2]}
          mobile={focused[3] === "Mobile"}
          groups={groups.filter((g) => g.ids.includes(focused[0])).map((g) => g.name)}
          position={index + 1}
          count={browse.length}
          step={(offset) => inspect(browse[(index + offset + browse.length) % browse.length][0])}
          close={() => inspect()}
        />
      )}
    </>
  );
}
