import type { Auth } from "firebase/auth";
import type { FirebaseOptions } from "firebase/app";
export type Config = {
  demo: boolean;
  environment: "demo" | "dev" | "prod";
  firebase: FirebaseOptions;
  origin: string;
};
export type Identity = { token: () => Promise<string> };
let auth: Auth | undefined;
export async function authConfig(): Promise<Config> {
  const r = await fetch("/api/config");
  if (!r.ok) throw Error("Cannot read configuration");
  return r.json();
}
export async function firebaseApp(c: Config) {
  const { initializeApp } = await import("firebase/app");
  return initializeApp(c.firebase);
}
async function init(c: Config) {
  const [app, sdk] = await Promise.all([
    firebaseApp(c),
    import("firebase/auth"),
  ]);
  auth ??= sdk.getAuth(app);
  return { sdk, instance: auth };
}
function demo() {
  sessionStorage.setItem("demo", "1");
  return { token: async () => "local-demo" };
}
export async function restore(c: Config) {
  if (c.demo) return sessionStorage.getItem("demo") ? demo() : undefined;
  const { instance } = await init(c);
  await instance.authStateReady();
  const user = instance.currentUser;
  return user ? { token: () => user.getIdToken() } : undefined;
}
export async function signIn(c: Config, method: string) {
  if (method === "demo" && c.demo) return demo();
  const { sdk, instance } = await init(c);
  const provider =
    method === "Google"
      ? new sdk.GoogleAuthProvider()
      : new sdk.GithubAuthProvider();
  const { user } = await sdk.signInWithPopup(instance, provider);
  return { token: () => user.getIdToken() };
}
export async function signOut() {
  sessionStorage.removeItem("demo");
  if (auth) await auth.signOut();
}
