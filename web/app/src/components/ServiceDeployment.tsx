import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { api, post } from "../api/client";
import { useSummary } from "../api/hooks";
import { useToast } from "./Toast";

type Plan = {
  revision: string;
  changed: boolean;
  enabled: boolean;
  changes: Record<string, string>;
};
const url = "/api/users/deployment";

export default function ServiceDeployment({ email }: { email: string }) {
  const qc = useQueryClient();
  const toast = useToast();
  const summary = useSummary();
  const preview = useQuery({
    queryKey: ["deployment", email],
    queryFn: () => api<Plan>(url + "?email=" + encodeURIComponent(email)),
    retry: false,
  });
  const plan = preview.data;
  const apply = useMutation({
    mutationFn: (revision: string) => post<Plan>(url, { email, revision }),
    onSuccess: () =>
      toast.show("Xray configuration applied. Test the connection before delivery.", "ok"),
    onSettled: async () => {
      await qc.invalidateQueries({ queryKey: ["deployment", email] });
      void qc.invalidateQueries({ queryKey: ["summary"] });
      void qc.invalidateQueries({ queryKey: ["usage"] });
    },
  });
  if (preview.isError)
    return (
      <div role="alert" className="panel mb-4 p-4 text-sm">
        {preview.error.message}{" "}
        <button className="btn" onClick={() => void preview.refetch()}>
          Refresh
        </button>
      </div>
    );
  if (!plan)
    return (
      <p role="status" className="mb-4 text-sm">
        Checking Xray configuration…
      </p>
    );
  const submit = () => {
    if (
      window.confirm(
        "Apply only " +
          email +
          " on both shared listeners? Restarting Xray briefly interrupts all sessions.",
      )
    )
      apply.mutate(plan.revision);
  };
  return (
    <section className="panel mb-4 space-y-2 p-4 text-sm">
      <h3 className="font-semibold">
        Shared Xray listeners · {plan.changed ? "Pending" : "Configuration in sync"}
      </h3>
      {Object.entries(plan.changes).map(([name, change]) => (
        <div key={name} className="flex items-center justify-between">
          <span className="font-mono text-xs">{name}</span>
          <span>{change}</span>
        </div>
      ))}
      {plan.changed && (
        <>
          <p className="text-muted dark:text-muted-dark text-xs">
            Only this account will change. Restarting Xray briefly interrupts all sessions. Other
            protocol adapters run separately.
          </p>
          <button
            className="btn"
            disabled={!summary.data?.allow_apply || apply.isPending || preview.isFetching}
            onClick={submit}
          >
            {apply.isPending
              ? "Applying…"
              : !summary.data?.allow_apply
                ? "Deployment disabled"
                : plan.enabled
                  ? "Apply this user"
                  : "Revoke on both listeners"}
          </button>
        </>
      )}
      {apply.isError && (
        <p className="text-bad" role="alert">
          {apply.error.message}
        </p>
      )}
    </section>
  );
}
