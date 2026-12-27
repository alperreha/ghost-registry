import { Download, ArrowUpRight } from "lucide-react";

export const repo = "https://github.com/alperreha/ghost-registry";
export const releases = repo + "/releases/latest";

export function Downloads() {
  return (
    <div className="grid gap-3 rounded-xl border bg-emerald-50/30 p-4 text-sm">
      {[
        ["macOS", "darwin", "Intel", "Apple Silicon"],
        ["Linux", "linux", "AMD64", "ARM64"],
        ["Windows", "windows", "AMD64", "ARM64"],
      ].map(([label, os, x64, arm]) => (
        <div key={os} className="flex flex-wrap items-center gap-x-4 gap-y-2">
          <strong className="mr-auto">{label}</strong>
          {[
            [x64, "amd64"],
            [arm, "arm64"],
          ].map(([title, arch]) => (
            <a
              key={arch}
              className="inline-flex items-center gap-1 font-medium text-emerald-800 hover:underline"
              href={
                releases +
                "/download/ghost_" +
                os +
                "_" +
                arch +
                (os === "windows" ? ".zip" : ".tar.gz")
              }
              aria-label={"Download for " + label + " " + title}
              rel="noreferrer"
              target="_blank"
            >
              <Download size={14} />
              {title}
            </a>
          ))}
        </div>
      ))}
      <div className="flex flex-wrap justify-between gap-2 border-t pt-3">
        <a
          className="inline-flex items-center gap-1 hover:underline"
          href={releases}
          target="_blank"
          rel="noreferrer"
        >
          Latest release <ArrowUpRight size={14} />
        </a>
        <a
          className="hover:underline"
          href={releases + "/download/SHA256SUMS"}
          rel="noreferrer"
          target="_blank"
        >
          SHA256SUMS
        </a>
      </div>
    </div>
  );
}
