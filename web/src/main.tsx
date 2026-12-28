import { AnalyticsChoice, track } from "./analytics";
import { createRoot } from "react-dom/client";
import { useEffect, useState } from "react";
import {
  ArrowRight,
  ArrowUpRight,
  BookOpen,
  Box,
  Cable,
  ChevronRight,
  Download,
  Menu,
  X,
} from "lucide-react";
import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogTitle,
  DialogDescription,
} from "@/components/ui/dialog";
import { Artwork } from "./Artwork";
import { Snippet } from "./Snippet";
import { Dashboard } from "./Dashboard";
import { authConfig, signIn, signOut, type Identity, restore } from "./session";
import "./style.css";

import { Downloads, repo } from "./Downloads";

function Github() {
  return (
    <svg
      viewBox="0 0 24 24"
      fill="currentColor"
      className="size-5"
      aria-hidden="true"
    >
      <path d="M12 .5A12 12 0 0 0 8.2 23.9c.6.1.8-.26.8-.58v-2.1c-3.34.72-4.04-1.42-4.04-1.42-.54-1.4-1.33-1.76-1.33-1.76-1.09-.75.08-.74.08-.74 1.2.09 1.84 1.24 1.84 1.24 1.07 1.84 2.8 1.3 3.49 1 .11-.78.42-1.31.76-1.61-2.66-.3-5.47-1.33-5.47-5.93 0-1.3.47-2.39 1.24-3.23-.13-.3-.54-1.54.11-3.2 0 0 1-.32 3.3 1.24a11.4 11.4 0 0 1 6 0c2.29-1.56 3.3-1.24 3.3-1.24.65 1.66.24 2.9.12 3.2a4.65 4.65 0 0 1 1.23 3.23c0 4.61-2.81 5.62-5.49 5.92.43.38.82 1.1.82 2.23v3.17c0 .32.21.7.82.58A12 12 0 0 0 12 .5Z" />
    </svg>
  );
}
function Google() {
  return (
    <svg viewBox="0 0 24 24" className="size-5" aria-hidden="true">
      <path
        fill="#4285f4"
        d="M22.56 12.25q0-1.13-.2-2.25H12v4.26h5.92a5.1 5.1 0 0 1-2.19 3.36v2.76h3.55c2.08-1.92 3.28-4.74 3.28-8.13"
      />
      <path
        fill="#34a853"
        d="M12 23c2.97 0 5.46-.98 7.28-2.62l-3.55-2.76C12 20 7.24 18.24 5.8 14.1H2.13v2.84A11 11 0 0 0 12 23"
      />
      <path
        fill="#fbbc05"
        d="M5.8 14.1a6.7 6.7 0 0 1 0-4.2V7.06H2.13a11 11 0 0 0 0 9.88z"
      />
      <path
        fill="#ea4335"
        d="M5.8 9.9c1.45-4.24 6.66-6.18 10.4-2.8l3.16-3.15C14.02-1.08 5.5.65 2.13 7.06Z"
      />
    </svg>
  );
}

const steps = [
  [
    Cable,
    "Connect your machine",
    "Create a connection and run the Ghost CLI with your one-time key.",
  ],
  [
    Box,
    "Tag your image",
    "Add your registry address and username to the local Docker image tag.",
  ],
  [
    Download,
    "Pull from anywhere",
    "Log in on your remote server and run docker pull with the new tag.",
  ],
] as const;

function Landing({
  open,
  docs,
  host,
}: {
  open: () => void;
  docs: () => void;
  host: string;
}) {
  const ref = host + "/alper/alpine:v1";
  return (
    <>
      <section className="hero">
        <div className="wrap hero-inner">
          <div className="intro">
            <div className="badge">
              <i /> Temporary Docker registry
            </div>
            <h1>
              Pull local images
              <br />
              from <em>anywhere.</em>
            </h1>
            <p>
              Turn your laptop into a private Docker registry. Pull images on
              any server through a secure tunnel, without pushing to the cloud.
            </p>
            <div className="actions">
              <Button size="lg" onClick={open}>
                Go to application <ArrowRight className="size-[18px]" />
              </Button>
              <Button variant="outline" size="lg" onClick={docs}>
                <Download className="size-[18px]" /> Get CLI
              </Button>
            </div>
            <Snippet value={"docker pull " + ref}>
              <b>$</b> docker pull {ref}
            </Snippet>
          </div>
          <Artwork />
        </div>
      </section>
      <section id="how-it-works" className="wrap steps">
        <h2>How it works</h2>
        <div className="stepgrid">
          {steps.map(([Icon, title, desc], i) => (
            <article key={title}>
              <div className="step-head">
                <div>
                  <Icon size={23} strokeWidth={1.85} />
                </div>
                <span>0{i + 1}</span>
              </div>
              <h3>{title}</h3>
              <p>{desc}</p>
            </article>
          ))}
        </div>
      </section>
    </>
  );
}

function App() {
  const [dialog, show] = useState("");
  const [identity, setIdentity] = useState<Identity>();
  const [home, setHome] = useState(location.hash !== "#app");
  const [config, configure] =
    useState<Awaited<ReturnType<typeof authConfig>>>();
  const [error, setError] = useState("");
  const [busy, wait] = useState(false);
  const [menu, toggle] = useState(false);
  const host = config
    ? new URL(config.origin).host
    : "ghost-registry.yazgan.xyz";
  useEffect(() => {
    const hash = () => setHome(location.hash !== "#app");
    window.addEventListener("hashchange", hash);
    authConfig()
      .then(async (c) => {
        configure(c);
        if (location.hash === "#app") {
          const saved = await restore(c);
          if (saved) setIdentity(saved);
          else show("login");
        }
      })
      .catch(() =>
        setError(
          "Cannot reach the Ghost Registry server. Check your connection and refresh.",
        ),
      );
    return () => window.removeEventListener("hashchange", hash);
  }, []);
  function open() {
    toggle(false);
    if (identity) {
      location.hash = "app";
      return;
    }
    show("login");
  }
  function docs() {
    toggle(false);
    show("docs");
  }
  async function login(method: string) {
    if (!config) return;
    setError("");
    wait(true);
    try {
      setIdentity(await signIn(config, method));
      if (method === "GitHub" || method === "Google") track("login", method);
      show("");
      location.hash = "app";
    } catch (e) {
      setError(e instanceof Error ? e.message : "Sign-in failed. Try again.");
    } finally {
      wait(false);
    }
  }
  const inApp = !home && identity && config;
  return (
    <>
      <header>
        <div className="wrap top">
          <a className="brand" href="#" onClick={() => toggle(false)}>
            <img src="/ghost.svg" alt="" />
            Ghost Registry
            {config?.environment === "dev" && (
              <span className="text-xs tracking-normal text-emerald-700">
                DEV
              </span>
            )}
          </a>
          <nav className={menu ? "open" : ""}>
            {!inApp && (
              <a href="#how-it-works" onClick={() => toggle(false)}>
                How it works
              </a>
            )}
            <button onClick={docs}>CLI docs</button>
            <a href={repo} target="_blank" rel="noreferrer">
              <Github /> GitHub <ArrowUpRight size={14} />
            </a>
          </nav>
          {inApp ? (
            <Button
              variant="outline"
              onClick={async () => {
                await signOut();
                setIdentity(undefined);
                location.hash = "";
              }}
            >
              Sign out
            </Button>
          ) : (
            <Button onClick={open}>
              {identity ? "Dashboard" : "Sign in"} <ArrowUpRight />
            </Button>
          )}
          <button
            className="mobile"
            aria-label="Toggle navigation"
            onClick={() => toggle(!menu)}
          >
            {menu ? <X /> : <Menu />}
          </button>
        </div>
      </header>
      <main>
        {inApp ? (
          <Dashboard identity={identity} origin={config.origin} docs={docs} />
        ) : (
          <Landing open={open} docs={docs} host={host} />
        )}
      </main>
      <footer>
        <div className="wrap flex flex-wrap items-center justify-between gap-3">
          <span>© Ghost Registry</span>
          {config && !config.demo && config.firebase.measurementId && (
            <AnalyticsChoice config={config} />
          )}
          <a href={repo} className="flex items-center gap-2">
            <Github /> Source code
          </a>
        </div>
      </footer>
      <Dialog
        open={!!dialog}
        onOpenChange={(v) => {
          if (!v) {
            show("");
            if (config) setError("");
          }
        }}
      >
        {dialog === "login" ? (
          <DialogContent className="text-center">
            <img width={45} className="mx-auto" src="/ghost.svg" alt="" />
            <DialogTitle>Sign in to Ghost Registry</DialogTitle>
            <DialogDescription>
              Connect your machine and manage access to your Docker images.
            </DialogDescription>
            {["Google", "GitHub"].map((m) => (
              <Button
                disabled={busy || !config || config.demo}
                key={m}
                size="lg"
                variant="outline"
                onClick={() => login(m)}
              >
                {m === "Google" ? <Google /> : <Github />}Continue with {m}
              </Button>
            ))}
            {config?.demo && (
              <Button disabled={busy} onClick={() => login("demo")}>
                Use local demo
              </Button>
            )}
            {error && <p role="alert">{error}</p>}
          </DialogContent>
        ) : (
          <DialogContent className="max-w-xl">
            <DialogTitle className="flex items-center gap-3">
              <BookOpen />
              CLI quickstart
            </DialogTitle>
            <DialogDescription>
              Download Ghost for your laptop and start Docker. The remote server
              only needs Docker.
            </DialogDescription>
            <Downloads />
            <p>
              Verify the archive against SHA256SUMS. Extract the executable into
              a directory on your PATH and check the version.
            </p>
            <Snippet value="ghost --version" />
            <p>
              Create a connection and paste the one-time key at the prompt.
              Replace <code>alper</code> with your username.
            </p>
            <Snippet
              value={
                "ghost connect --server " +
                (config?.origin ?? "https://" + host) +
                " --user alper"
              }
            />
            <Snippet
              value={"docker tag alpine:v1 " + host + "/alper/alpine:v1"}
            />
            <p>
              On the remote machine, enter the separate Docker password when
              prompted.
            </p>
            <Snippet value={"docker login " + host + " -u alper"} />
            <Snippet value={"docker pull " + host + "/alper/alpine:v1"} />
            <p>
              Use <code>--list-all</code> to see other tags without sharing
              them. Enable temporary uploads with <code>--allow-push</code>.
              Ctrl+C ends the session.
            </p>
            <a
              className="inline-flex items-center gap-1 font-semibold"
              href={repo + "#install-ghost-cli"}
              target="_blank"
              rel="noreferrer"
            >
              Read the setup guide <ChevronRight size={16} />
            </a>
          </DialogContent>
        )}
      </Dialog>
    </>
  );
}
createRoot(document.getElementById("root")!).render(<App />);
