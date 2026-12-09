export default function Home() {
  return (
    <div className="flex flex-1 flex-col items-center justify-center bg-zinc-950 px-6 py-16 text-zinc-100">
      <main className="flex w-full max-w-4xl flex-col gap-8">
        <header className="flex flex-col gap-3">
          <span className="w-fit rounded-full border border-emerald-500/30 bg-emerald-500/10 px-3 py-1 font-mono text-xs text-emerald-300">
            Next.js 16.5 • Guardline Dashboard
          </span>
          <h1 className="text-3xl font-semibold tracking-tight sm:text-4xl">
            PR-Speed Security Audit &amp; Self-Healing
          </h1>
          <p className="max-w-2xl text-base text-zinc-400">
            Unified security loop across local CLI/IDE, GitHub PR checks, and production posture.
            Policy changes are strictly Git-managed via{" "}
            <code className="rounded bg-zinc-800 px-1.5 py-0.5 font-mono text-sm text-zinc-200">
              guardline.yml
            </code>
            .
          </p>
        </header>

        <section className="grid gap-4 sm:grid-cols-2">
          <div className="rounded-xl border border-zinc-800 bg-zinc-900/60 p-5">
            <h2 className="font-medium text-zinc-100">PR Review &amp; Findings</h2>
            <p className="mt-1.5 text-sm text-zinc-400">
              Track open findings by fingerprint, tier latency (T0–T3), and verified auto-fix confidence.
            </p>
          </div>
          <div className="rounded-xl border border-zinc-800 bg-zinc-900/60 p-5">
            <h2 className="font-medium text-zinc-100">Read-Only Policy Simulator</h2>
            <p className="mt-1.5 text-sm text-zinc-400">
              Inspect active base-branch policy rules and dry-run changes before opening a GitHub PR.
            </p>
          </div>
        </section>
      </main>
    </div>
  );
}
