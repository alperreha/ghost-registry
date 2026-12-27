import { useState, type ReactNode } from "react";
import { Check, Copy, Eye, EyeOff } from "lucide-react";
export function Snippet({
  value,
  children,
  secret = false,
}: {
  value: string;
  children?: ReactNode;
  secret?: boolean;
}) {
  const [visible, reveal] = useState(false);
  const [status, set] = useState("");
  async function copy() {
    try {
      await navigator.clipboard.writeText(value);
      set("Copied");
    } catch {
      set(secret ? "Reveal and copy manually" : "Select and copy manually");
    }
    setTimeout(() => set(""), 1800);
  }
  return (
    <div className="snippet">
      <code className="mr-auto">
        {secret && !visible ? "••••••••••••••••" : (children ?? value)}
      </code>
      {secret && (
        <button
          aria-label={visible ? "Hide credential" : "Show credential"}
          onClick={() => reveal(!visible)}
        >
          {visible ? <EyeOff /> : <Eye />}
        </button>
      )}
      <button title="Copy" aria-label="Copy to clipboard" onClick={copy}>
        {status === "Copied" ? <Check /> : <Copy />}
      </button>
      {status && <span role="status">{status}</span>}
    </div>
  );
}
