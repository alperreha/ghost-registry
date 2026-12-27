import { useEffect, useState } from "react";
import type { Analytics } from "firebase/analytics";
import { Button } from "@/components/ui/button";
import { firebaseApp, type Config } from "./session";

type EventName =
  | "login"
  | "sign_up"
  | "connection_created"
  | "connection_revoked"
  | "images_listed";
type SDK = typeof import("firebase/analytics");
let current: { sdk: SDK; client: Analytics } | undefined;
let enabled = false;

// Keep the event schema closed. No UID, registry name, command, or secret.
export function track(event: EventName, method?: "Google" | "GitHub") {
  if (!enabled || !current) return;
  if (event === "login")
    current.sdk.logEvent(current.client, "login", { method });
  else if (event === "sign_up") current.sdk.logEvent(current.client, "sign_up");
  else current.sdk.logEvent(current.client, event);
}

function saved(key: string) {
  try {
    return localStorage.getItem(key);
  } catch {
    return null;
  }
}

export function AnalyticsChoice({ config }: { config: Config }) {
  const key = "analytics:" + config.firebase.projectId;
  const [choice, setChoice] = useState(() => saved(key));
  const [editing, edit] = useState(!choice);
  useEffect(() => {
    let stopped = false;
    async function enable() {
      const sdk = await import("firebase/analytics");
      if (!(await sdk.isSupported())) return;
      const app = await firebaseApp(config);
      if (stopped) return;
      const client = sdk.getAnalytics(app);
      current = { sdk, client };
      sdk.setAnalyticsCollectionEnabled(client, true);
      enabled = true;
    }
    if (choice === "yes")
      void enable().catch(() => console.warn("Analytics unavailable"));
    else {
      enabled = false;
      if (current)
        current.sdk.setAnalyticsCollectionEnabled(current.client, false);
    }
    return () => {
      stopped = true;
    };
  }, [choice, config]);
  function choose(value: string) {
    try {
      localStorage.setItem(key, value);
    } catch {
      /* Session-only consent. */
    }
    setChoice(value);
    edit(false);
  }
  return (
    <>
      <button onClick={() => edit(true)}>Analytics settings</button>
      {editing && (
        <aside
          aria-label="Analytics preferences"
          className="fixed z-30 bottom-4 left-4 right-4 mx-auto max-w-2xl flex flex-wrap items-center gap-3 rounded-xl border bg-white p-4 shadow-xl"
        >
          <p className="min-w-48 flex-1 text-sm">
            Allow Google Analytics cookies to measure visits and feature usage?
          </p>
          <Button size="sm" variant="outline" onClick={() => choose("no")}>
            Decline
          </Button>
          <Button size="sm" onClick={() => choose("yes")}>
            Allow
          </Button>
        </aside>
      )}
    </>
  );
}
