import { lazy, Suspense, useEffect, useState } from "react";
import { useQueryClient } from "@tanstack/react-query";
import { Route, Switch } from "wouter";
import Sidebar from "./components/Sidebar";
import Topbar from "./components/Topbar";
import { ToastProvider } from "./components/Toast";
import { useEventStream } from "./api/events";
import { useSummary } from "./api/hooks";
import { useMe } from "./api/auth";
import Overview from "./pages/Overview";
const Analytics = lazy(() => import("./pages/Analytics"));
const Protocols = lazy(() => import("./pages/Protocols"));
const Users = lazy(() => import("./pages/Users"));
const Rules = lazy(() => import("./pages/Rules"));
const RoutesPage = lazy(() => import("./pages/Routes"));
const Servers = lazy(() => import("./pages/Servers"));
const Tunnels = lazy(() => import("./pages/Tunnels"));
const Logs = lazy(() => import("./pages/Logs"));
const Snapshots = lazy(() => import("./pages/Snapshots"));
const XrayConfig = lazy(() => import("./pages/XrayConfig"));
const Plugins = lazy(() => import("./pages/Plugins"));
const Settings = lazy(() => import("./pages/Settings"));
import Login from "./pages/Login";

export default function App() {
  return (
    <ToastProvider>
      <AuthGate />
    </ToastProvider>
  );
}

function AuthGate() {
  const me = useMe();
  const qc = useQueryClient();

  useEffect(() => {
    const handler = () => qc.invalidateQueries({ queryKey: ["me"] });
    window.addEventListener("xray:auth-required", handler);
    return () => window.removeEventListener("xray:auth-required", handler);
  }, [qc]);

  // While the auth check is loading we show nothing rather than flashing
  // the login form on every reload of an already-authenticated session.
  if (me.isLoading) {
    return <div className="text-muted grid min-h-full place-items-center text-xs">Loading…</div>;
  }
  if (me.isError) {
    return (
      <div className="grid min-h-full place-items-center">
        <button className="btn" onClick={() => me.refetch()}>
          Retry session check
        </button>
      </div>
    );
  }
  const data = me.data;
  const authed =
    !!data && (data.auth === "session" || (data.auth === "token" && !data.bootstrap_needed));
  if (!authed) {
    // In bootstrap mode (no admins yet) the form switches to
    // "create the first admin" and posts to /api/admins; otherwise it
    // posts to /api/login. Either way the dashboard stays hidden until
    // a session cookie exists — never render <Inner /> for an
    // unauthenticated caller.
    return (
      <Login
        bootstrapNeeded={!!data?.bootstrap_needed}
        onLoggedIn={() => {
          qc.invalidateQueries({ queryKey: ["me"] });
        }}
      />
    );
  }
  return <Inner />;
}

function PageLoading() {
  const [slow, setSlow] = useState(false);
  useEffect(() => {
    const timer = setTimeout(() => setSlow(true), 10000);
    return () => clearTimeout(timer);
  }, []);
  return slow ? (
    <button className="btn" onClick={() => location.reload()}>
      Retry page download
    </button>
  ) : (
    <div className="text-muted p-6" role="status">
      Opening page…
    </div>
  );
}

function Inner() {
  const { data: summary } = useSummary();
  useEventStream();
  return (
    <div className="flex h-full">
      <Sidebar publicIP={summary?.public_ip} version={summary?.version} />
      <div className="flex min-w-0 flex-1 flex-col">
        <Topbar publicIP={summary?.public_ip} />
        <main className="flex-1 overflow-y-auto px-4 py-5 lg:px-6">
          <Suspense fallback={<PageLoading />}>
            <Switch>
              <Route path="/" component={Overview} />
              <Route path="/analytics" component={Analytics} />
              <Route path="/protocols" component={Protocols} />
              <Route path="/users" component={Users} />
              <Route path="/rules" component={Rules} />
              <Route path="/routes" component={RoutesPage} />
              <Route path="/servers" component={Servers} />
              <Route path="/tunnels" component={Tunnels} />
              <Route path="/logs" component={Logs} />
              <Route path="/snapshots" component={Snapshots} />
              <Route path="/xray-config" component={XrayConfig} />
              <Route path="/plugins" component={Plugins} />
              <Route path="/settings" component={Settings} />
            </Switch>
          </Suspense>
        </main>
      </div>
    </div>
  );
}
