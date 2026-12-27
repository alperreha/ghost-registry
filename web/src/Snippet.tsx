import { useState, type ReactNode } from "react";
import { Check, Copy } from "lucide-react";
export function Snippet({
  value,
  children,
}: {
  value: string;
  children?: ReactNode;
}) {
  const [status, set] = useState("");
  async function copy() {
    try {
      await navigator.clipboard.writeText(value);
      set("Copied");
    } catch {
      set("Select and copy manually");
    }
    setTimeout(() => set(""), 1800);
  }
  return (
    <div className="snippet">
      <code>{children ?? value}</code>
      <button title="Copy" aria-label="Copy to clipboard" onClick={copy}>
        {status === "Copied" ? <Check /> : <Copy />}
      </button>
      {status && <span role="status">{status}</span>}
    </div>
  );
}
