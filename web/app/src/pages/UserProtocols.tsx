import { useState } from "react";
import { Link, useSearchParams } from "wouter";
import { Check } from "lucide-react";
import {
  assignmentKey,
  assignmentCatalog,
  readAssignment,
  type Assignment,
} from "./protocolGroups";
import { useToast } from "../components/Toast";

const muted = "text-muted dark:text-muted-dark";
function toggle(ids: string[], id: string) {
  return ids.includes(id) ? ids.filter((key) => key !== id) : [...ids, id];
}
export default function UserProtocols({ email }: { email: string }) {
  const [params, setParams] = useSearchParams();
  const toast = useToast();
  const [catalog] = useState(assignmentCatalog);
  const { groups, profiles } = catalog;
  const [saved, setSaved] = useState<Assignment | null>(() => {
    try {
      return readAssignment(email);
    } catch {
      return null;
    }
  });
  const [choice, setChoice] = useState<Assignment>(() => {
    const start = saved ?? { groups: [], profiles: [] };
    const candidate = groups.find((g) => g.id === params.get("group"));
    if (candidate && params.get("user") === email && !start.groups.includes(candidate.id))
      return { ...start, groups: [...start.groups, candidate.id] };
    return start;
  });
  const [error, setError] = useState("");
  if (!saved) return <p role="alert">Could not read local protocol assignments.</p>;
  const dirty = JSON.stringify(choice) !== JSON.stringify(saved);
  const orderedGroups = choice.groups.map((id) => groups.find((g) => g.id === id));
  const combined = orderedGroups.flatMap((g) => g?.ids ?? []).concat(choice.profiles);
  const unique = [...new Set(combined)];
  const missing =
    orderedGroups.includes(undefined) || unique.some((id) => !profiles.some((p) => p.id === id));
  function select(kind: keyof Assignment, id: string) {
    setChoice((prev) => ({ ...prev, [kind]: toggle(prev[kind], id) }));
    setError("");
  }
  function save() {
    try {
      if (JSON.stringify(readAssignment(email)) !== JSON.stringify(saved)) {
        setError("Another tab changed this assignment. Reload to review it.");
        return;
      }
      if (JSON.stringify(assignmentCatalog()) !== JSON.stringify(catalog)) {
        setError("The catalog changed. Reload before saving.");
        return;
      }
      if (
        !unique.length &&
        !window.confirm("Clear all local protocol assignments for " + email + "?")
      )
        return;
      localStorage.setItem(assignmentKey(email), JSON.stringify(choice));
      setSaved(choice);
      setError("");
      if (params.has("group")) {
        const next = new URLSearchParams(params);
        next.delete("group");
        setParams(next, { replace: true });
      }
      toast.show("Saved locally for " + email, "ok");
    } catch {
      setError("Could not save this assignment in browser storage.");
    }
  }
  return (
    <section className="panel mb-4 p-4 text-sm" aria-label="Protocol assignments">
      <div className="flex items-center justify-between gap-2">
        <h3 className="font-semibold">Protocol groups</h3>
        <Link className="text-accent text-xs font-medium" href="/protocols">
          Manage groups
        </Link>
      </div>
      <p className={muted + " mt-1 mb-3 text-xs"}>
        Draft for {email}. Saved in this browser only. Live subscriptions stay unchanged.
      </p>
      <div className="panel-divide">
        {groups.map((g) => (
          <label key={g.id} className="flex cursor-pointer items-center gap-2 py-2">
            <input
              type="checkbox"
              className="accent-accent h-4 w-4 shrink-0"
              aria-label={g.name}
              checked={choice.groups.includes(g.id)}
              onChange={() => select("groups", g.id)}
            />
            <span className="min-w-0 flex-1 break-words">{g.name}</span>
            <span className={muted + " text-xs"}>
              {g.ids.length} {g.ids.length === 1 ? "profile" : "profiles"}
            </span>
          </label>
        ))}
      </div>
      <details className="border-border dark:border-border-dark border-y py-2.5">
        <summary className="cursor-pointer font-medium">
          Individual profiles · {choice.profiles.length}
        </summary>
        <div className="mt-2 max-h-52 overflow-y-auto text-xs">
          {profiles.map((p) => (
            <label className="flex cursor-pointer items-center gap-2 py-1.5" key={p.id}>
              <input
                className="accent-accent h-4 w-4 shrink-0"
                type="checkbox"
                aria-label={"Include " + p.label}
                checked={choice.profiles.includes(p.id)}
                onChange={() => select("profiles", p.id)}
              />
              <span className="min-w-0 break-words">{p.label}</span>
            </label>
          ))}
        </div>
      </details>
      {(missing || error) && (
        <p role="alert" className="text-bad dark:text-bad-dark mt-2 text-xs">
          {error || "Some selections are unavailable. Clear and reselect them."}
        </p>
      )}
      <div className="mt-4 flex flex-wrap items-center gap-2">
        <button className="btn btn-primary" disabled={!dirty || missing} onClick={save}>
          <Check size={14} />
          Save assignments
        </button>
        <button
          className="btn"
          disabled={!choice.groups.length && !choice.profiles.length}
          onClick={() => setChoice({ groups: [], profiles: [] })}
        >
          Clear
        </button>
        {dirty && <span className={muted + " text-xs"}>Unsaved</span>}
      </div>
    </section>
  );
}
