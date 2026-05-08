"use client";

import { useEffect } from "react";

export default function GlobalError({
  error,
  reset,
}: {
  error: Error & { digest?: string };
  reset: () => void;
}) {
  useEffect(() => {
    if (typeof console !== "undefined") console.error("[helard]", error);
  }, [error]);

  return (
    <main className="mx-auto max-w-2xl px-6 py-16">
      <p className="meta mb-3">ERROR</p>
      <h1 className="text-[28px] tracking-tight mb-3">
        Something went sideways.
      </h1>
      <p className="text-ink-soft text-[15px] mb-6 leading-relaxed">
        Your run state is preserved in localStorage. You can reload the app or
        report this with the message below.
      </p>
      <pre className="prose mb-6">
        {error?.message ?? "Unknown error"}
        {error?.digest ? `\n\ndigest: ${error.digest}` : ""}
      </pre>
      <div className="flex gap-3">
        <button className="btn-solid" onClick={() => reset()}>
          Try again
        </button>
        <a className="btn-dotted" href="/app/plan">
          Back to plan
        </a>
      </div>
    </main>
  );
}
