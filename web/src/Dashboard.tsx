import { track } from "./analytics";
import { useState, useEffect, useCallback, useRef } from "react";
import {
  ArrowRight,
  Plus,
  RefreshCw,
  ShieldCheck,
  Terminal,
} from "lucide-react";
import { Button } from "@/components/ui/button";
import { Snippet } from "./Snippet";
import type { Identity } from "./session";

type Connection = {
  id: string;
  username: string;
  online: boolean;
  expires: number;
};
type Profile = {
  user: { username: string; admin: boolean; uid: string };
  connection: Connection | null;
};
type Secrets = { key: string; password: string; connection: Connection };
type Inventory = { images: string[]; other?: string[]; push: boolean };

export function Dashboard({
  identity,
  origin,
  docs,
}: {
  identity: Identity;
  origin: string;
  docs: () => void;
}) {
  const [profile, setProfile] = useState<Profile>();
  const [secrets, setSecrets] = useState<Secrets>();
  const [inventory, setInventory] = useState<Inventory>();
  const [admin, setAdmin] = useState<Connection[]>();
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const [username, setUsername] = useState("");
  const sequence = useRef(0);
  const host = new URL(origin).host;
  const api = useCallback(
    async <T,>(path: string, method = "GET", body?: object): Promise<T> => {
      const res = await fetch("/api/" + path, {
        method,
        headers: {
          Authorization: "Bearer " + (await identity.token()),
          "Content-Type": "application/json",
        },
        body: body ? JSON.stringify(body) : undefined,
      });
      if (!res.ok) throw Error((await res.json()).error ?? "Request failed");
      return res.headers.get("content-type")?.includes("application/json")
        ? res.json()
        : (undefined as T);
    },
    [identity],
  );
  const refresh = useCallback(async () => {
    const seq = ++sequence.current;
    const data = await api<Profile>("me");
    if (seq !== sequence.current) return;
    setProfile(data);
    setSecrets((old) =>
      old?.connection.id === data.connection?.id ? old : undefined,
    );
    if (!data.connection?.online) setInventory(undefined);
  }, [api]);
  useEffect(() => {
    setInventory(undefined);
  }, [profile?.connection?.id]);
  const sessionId = profile?.connection?.id;
  const online = profile?.connection?.online;
  useEffect(() => {
    const poll = () => {
      if (!document.hidden) refresh().catch((e) => setError(e.message));
    };
    poll();
    document.addEventListener("visibilitychange", poll);
    return () => document.removeEventListener("visibilitychange", poll);
  }, [refresh]);
  useEffect(() => {
    if (!sessionId) return;
    // Limit billable reads, especially in idle and background tabs.
    const start = Date.now();
    let timer: number;
    function schedule() {
      timer = window.setTimeout(
        () => {
          if (!document.hidden) refresh().catch((e) => setError(e.message));
          schedule();
        },
        !online && Date.now() - start < 60000 ? 5000 : 30000,
      );
    }
    schedule();
    return () => window.clearTimeout(timer);
  }, [refresh, sessionId, online]);
  async function action(fn: () => Promise<void>) {
    setBusy(true);
    setError("");
    try {
      await fn();
      await refresh();
    } catch (e) {
      setError(e instanceof Error ? e.message : "Request failed");
    } finally {
      setBusy(false);
    }
  }
  const c = profile?.connection;
  const name = profile?.user.username;
  const ref = host + "/" + name + "/alpine:v1";
  function create() {
    action(async () => {
      const result = await api<Secrets>("connections", "POST");
      ++sequence.current;
      setSecrets(result);
      track("connection_created");
      setProfile((prev) => prev && { ...prev, connection: result.connection });
    });
  }
  function revoke(conn: Connection) {
    if (
      !confirm(
        "Revoke " + conn.username + "’s connection and stop all transfers?",
      )
    )
      return;
    action(async () => {
      await api("connections/" + conn.id, "DELETE");
      track("connection_revoked");
      if (admin) setAdmin(await api("admin/connections"));
    });
  }
  return (
    <div className="wrap dashboard">
      <div className="row">
        <h2>{admin ? "Active connections" : "Your registry"}</h2>
        <div className="flex flex-wrap gap-2">
          {profile?.user.admin && (
            <Button
              variant="outline"
              disabled={busy}
              onClick={() =>
                action(async () =>
                  setAdmin(admin ? undefined : await api("admin/connections")),
                )
              }
            >
              <ShieldCheck />
              {admin ? "My registry" : "Admin"}
            </Button>
          )}
          <Button variant="outline" onClick={docs}>
            <Terminal /> CLI docs
          </Button>
        </div>
      </div>
      {error && <p role="alert">{error}</p>}
      {!profile ? (
        <p>{error ? "Retrying…" : "Loading…"}</p>
      ) : admin ? (
        <section className="panel">
          <div className="row">
            <h3>
              {admin.length} open {admin.length === 1 ? "session" : "sessions"}
            </h3>
            <Button
              disabled={busy}
              onClick={() =>
                action(async () => setAdmin(await api("admin/connections")))
              }
            >
              <RefreshCw /> Refresh
            </Button>
          </div>
          {admin.map((item) => (
            <div className="row border-t pt-4" key={item.id}>
              <strong>{item.username}</strong>
              <span>
                {item.online ? "Online" : "Waiting"} · Expires{" "}
                {new Date(item.expires * 1000).toLocaleTimeString()}
              </span>
              <Button
                disabled={busy}
                variant="destructive"
                onClick={() => revoke(item)}
              >
                Revoke
              </Button>
            </div>
          ))}
        </section>
      ) : !name ? (
        <form
          className="panel"
          onSubmit={(e) => {
            e.preventDefault();
            action(async () => {
              await api("account", "POST", { username });
              track("sign_up");
            });
          }}
        >
          <h3>Choose your username</h3>
          <p>
            Use 3–30 lowercase letters, numbers or hyphens. Your permanent
            registry prefix will be{" "}
            <code>
              {host}/{username || "username"}/
            </code>
          </p>
          <input
            required
            aria-label="Username"
            placeholder="alper"
            autoComplete="username"
            pattern="[a-z][a-z0-9\-]{1,28}[a-z0-9]"
            value={username}
            onChange={(e) => setUsername(e.target.value)}
            className="rounded-lg border p-3"
          />
          <Button disabled={busy} className="justify-self-start">
            Create account <ArrowRight />
          </Button>
        </form>
      ) : (
        <>
          <section className="panel">
            <div className="row">
              <div>
                <h3>
                  {host}/{name}
                </h3>
                <p>
                  {c
                    ? "Expires " + new Date(c.expires * 1000).toLocaleString()
                    : "Share your tagged images through a temporary connection."}
                </p>
              </div>
              {c ? (
                <div className="flex flex-wrap items-center gap-3">
                  <span className="badge">
                    <i />
                    {c.online ? "Connected" : "Waiting for CLI"}
                  </span>
                  <Button
                    disabled={busy}
                    variant="destructive"
                    onClick={() => revoke(c)}
                  >
                    Revoke
                  </Button>
                </div>
              ) : (
                <Button disabled={busy} onClick={create}>
                  <Plus />
                  Create connection
                </Button>
              )}
            </div>
          </section>
          {c && (
            <>
              {!secrets && (
                <p>
                  Credentials are only shown once. If you lost them, revoke this
                  session and create a new connection.
                </p>
              )}
              <div className="columns-wrap">
                <section className="panel">
                  <h3>1. On your laptop</h3>
                  <p>
                    <button className="underline" onClick={docs}>
                      Download the CLI
                    </button>
                    . Run this command and keep the terminal open.
                  </p>
                  <Snippet
                    value={
                      "ghost connect --server " + origin + " --user " + name
                    }
                  />
                  {secrets && !c.online && (
                    <>
                      <strong>One-time CLI key</strong>
                      <Snippet secret value={secrets.key} />
                    </>
                  )}
                  <p>
                    In another terminal, tag a local image. Replace alpine:v1
                    with your image.
                  </p>
                  <Snippet value={"docker tag alpine:v1 " + ref} />
                </section>
                <section className="panel">
                  <h3>2. On your remote server</h3>
                  <p>
                    Log in as {name} and paste your temporary Docker password
                    when prompted.
                  </p>
                  <Snippet value={"docker login " + host + " -u " + name} />
                  {secrets && (
                    <>
                      <strong>Docker password · copy before leaving</strong>
                      <Snippet secret value={secrets.password} />
                    </>
                  )}
                  <p>Once the CLI is connected, pull the image.</p>
                  <Snippet value={"docker pull " + ref} />
                </section>
              </div>
              <section className="panel">
                <div className="row">
                  <h3>Available images</h3>
                  <Button
                    disabled={busy}
                    onClick={() =>
                      action(async () => {
                        setInventory(await api("images"));
                        track("images_listed");
                      })
                    }
                  >
                    <RefreshCw />
                    {inventory ? "Refresh images" : "Check setup & list images"}
                  </Button>
                </div>
                {inventory && (
                  <>
                    <p>
                      Push is{" "}
                      {inventory.push ? "enabled for this session" : "disabled"}
                      .{" "}
                      {inventory.images.length === 0
                        ? "No shared images found. Tag an image with your registry prefix."
                        : ""}
                    </p>
                    {inventory.images.map((image) => (
                      <Snippet key={image} value={"docker pull " + image} />
                    ))}
                    {inventory.other && (
                      <details>
                        <summary>Other local tags · private</summary>
                        {inventory.other.map((image) => (
                          <p key={image}>
                            <code>{image}</code>
                          </p>
                        ))}
                      </details>
                    )}
                  </>
                )}
              </section>
            </>
          )}
        </>
      )}
    </div>
  );
}
