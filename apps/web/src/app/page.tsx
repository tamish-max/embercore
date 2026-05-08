export default function Home() {
  return (
    <main className="min-h-screen">
      <Nav />
      <Hero />
      <Pinboard />
      <Loop />
      <OpenSource />
      <Waitlist />
      <Footer />
    </main>
  );
}

function Nav() {
  return (
    <header className="mx-auto flex max-w-6xl items-center justify-between px-6 pt-6">
      <div className="flex items-center gap-3">
        <div className="h-7 w-7 rounded-full bg-ink" />
        <span className="text-[15px] tracking-tight">helard</span>
        <span className="meta ml-2">v0 · sketch</span>
      </div>
      <nav className="flex items-center gap-2">
        <a href="#how" className="btn-dotted">
          How it works
        </a>
        <a href="#oss" className="btn-dotted">
          Open source
        </a>
        <a href="#try" className="btn-solid">
          Try it →
        </a>
      </nav>
    </header>
  );
}

function Hero() {
  return (
    <section className="mx-auto max-w-6xl px-6 pt-24 pb-20">
      <p className="meta mb-6">For solo founders · Plan-first · MIT</p>
      <h1 className="text-[64px] leading-[1.02] tracking-[-0.02em] max-w-4xl">
        Marketing for people who&nbsp;<em className="italic font-normal text-ink-soft">hate</em>
        &nbsp;marketing.
      </h1>
      <p className="mt-8 max-w-xl text-[18px] leading-relaxed text-ink-soft">
        helard plans your launch before it lets you write a single post. You get a sprint, the
        artifacts, and a clear next step. No dashboards. No fluff.
      </p>
      <div className="mt-10 flex flex-wrap items-center gap-3">
        <a href="#try" className="btn-solid">
          Try it with your own key
        </a>
        <a href="#oss" className="btn-dotted">
          Read the source
        </a>
        <span className="meta ml-2">BYOK · localStorage · zero signup</span>
      </div>
    </section>
  );
}

function Pinboard() {
  const cards: Array<{
    label: string;
    title: string;
    body: string;
    r?: number;
    dark?: boolean;
    span?: string;
  }> = [
    {
      label: 'Sprint 01 · Research',
      title: 'Who actually wants this?',
      body: '3 ICPs ranked by reachability. Sources cited. You pick one — the rest of the plan re-shapes around your choice.',
      r: -1.2,
      span: 'md:col-span-2',
    },
    {
      label: 'Sprint 01 · Positioning',
      title: 'One promise, plain words.',
      body: "A tagline you'd actually say out loud. A 90-word value prop. Three risks called out before you ship.",
      r: 0.6,
    },
    {
      label: 'Sprint 02 · Drafts',
      title: 'Posts you can copy-paste tonight.',
      body: 'Landing copy. X thread. LinkedIn. Reddit. Cold email. A demo script. Each one regenerable per-section.',
      dark: true,
      r: -0.4,
      span: 'md:col-span-2',
    },
    {
      label: 'Sprint 02 · Calendar',
      title: 'Two weeks of hooks.',
      body: 'Titles and hooks for every day. Not 50 fluffy ideas — the few you can actually ship.',
      r: 1.0,
    },
    {
      label: 'Always-on',
      title: 'Plan-first by design.',
      body: 'The Drafts tab is locked until your plan is approved. The architecture refuses to let you skip the thinking.',
      r: -0.6,
    },
    {
      label: 'Hand-off',
      title: 'Copy → paste → ship.',
      body: "v1 doesn't post for you. We give you the words, you put them in the world. Fewer surprises, more trust.",
      r: 0.3,
    },
  ];

  return (
    <section id="how" className="mx-auto max-w-6xl px-6 py-16">
      <div className="mb-10 flex items-end justify-between">
        <div>
          <p className="meta mb-3">The board</p>
          <h2 className="text-[40px] leading-tight tracking-[-0.01em] max-w-2xl">
            What a launch looks like in helard.
          </h2>
        </div>
        <p className="hidden md:block text-sm text-ink-soft max-w-xs">
          Each tile is an artifact the agents produce. Pinned, not generated — you curate, the
          agents do the typing.
        </p>
      </div>
      <div className="grid grid-cols-1 md:grid-cols-3 gap-5">
        {cards.map((c, i) => (
          <article
            key={i}
            className={`pin ${c.dark ? 'card-dark' : 'card'} ${c.span ?? ''}`}
            style={{ ['--r' as string]: `${c.r ?? 0}deg` }}
          >
            <p className={`meta mb-4 ${c.dark ? '!text-[#A8A6A0]' : ''}`}>{c.label}</p>
            <h3 className="text-[22px] leading-snug tracking-[-0.01em] mb-3">{c.title}</h3>
            <p
              className={`text-[15px] leading-relaxed ${c.dark ? 'text-[#D9D6CF]' : 'text-ink-soft'}`}
            >
              {c.body}
            </p>
          </article>
        ))}
      </div>
    </section>
  );
}

function Loop() {
  const steps = [
    { n: '01', t: 'Brief', d: "Two minutes. What it is, who it's for, what done looks like." },
    {
      n: '02',
      t: 'Plan',
      d: 'Research → ICP → positioning → sprint. Approve at four checkpoints.',
    },
    { n: '03', t: 'Draft', d: 'The artifacts unlock once the plan is approved. Edit per section.' },
    { n: '04', t: 'Ship', d: 'Copy to clipboard, post yourself, come back with what worked.' },
  ];
  return (
    <section className="mx-auto max-w-6xl px-6 py-20">
      <p className="meta mb-3">The loop</p>
      <h2 className="text-[40px] leading-tight tracking-[-0.01em] mb-12 max-w-2xl">
        Four steps. Nothing skipped.
      </h2>
      <ol className="grid grid-cols-1 md:grid-cols-4 gap-5">
        {steps.map((s) => (
          <li key={s.n} className="card">
            <p className="meta mb-6">{s.n}</p>
            <h3 className="text-[22px] tracking-tight mb-2">{s.t}</h3>
            <p className="text-[14px] text-ink-soft leading-relaxed">{s.d}</p>
          </li>
        ))}
      </ol>
    </section>
  );
}

function OpenSource() {
  return (
    <section id="oss" className="mx-auto max-w-6xl px-6 py-20">
      <div className="card-dark p-10 md:p-14">
        <p className="meta mb-4 !text-[#A8A6A0]">Open source · MIT</p>
        <h2 className="text-[40px] leading-tight tracking-[-0.01em] max-w-2xl">
          Run it on your laptop. Read every prompt.
        </h2>
        <p className="mt-6 max-w-xl text-[16px] leading-relaxed text-[#D9D6CF]">
          Clone the repo, paste your Anthropic key, run{' '}
          <code className="font-mono text-[#F6F4EF]">pnpm dev</code>. Or drop the MCP server into
          Claude Desktop, Cursor, or Copilot CLI — same engine, no UI.
        </p>
        <div className="mt-8 flex flex-wrap gap-3">
          <a className="btn-solid !bg-bg !text-ink" href="#">
            ★ Star on GitHub
          </a>
          <a className="btn-dotted !border-bg !text-bg" href="#">
            MCP install →
          </a>
        </div>
      </div>
    </section>
  );
}

function Waitlist() {
  return (
    <section id="try" className="mx-auto max-w-6xl px-6 py-20">
      <div className="grid grid-cols-1 md:grid-cols-2 gap-10 items-end">
        <div>
          <p className="meta mb-3">Hosted, later</p>
          <h2 className="text-[40px] leading-tight tracking-[-0.01em] max-w-md">
            Don&apos;t want to self-host?
          </h2>
          <p className="mt-5 text-ink-soft max-w-md text-[16px] leading-relaxed">
            We&apos;re building a managed version with pooled credits and shared workspaces. Drop
            your email — we&apos;ll write only when it&apos;s ready.
          </p>
        </div>
        <form className="card flex gap-3 items-center" action="#">
          <input
            type="email"
            required
            placeholder="you@startup.com"
            className="flex-1 bg-transparent outline-none text-[16px] placeholder:text-muted px-2 py-2"
          />
          <button className="btn-solid">Notify me</button>
        </form>
      </div>
    </section>
  );
}

function Footer() {
  return (
    <footer className="mx-auto max-w-6xl px-6 py-16">
      <div className="divider mb-8" />
      <div className="flex flex-wrap items-center justify-between gap-4">
        <p className="meta">helard · MIT · made by people who hate marketing too</p>
        <p className="meta">v0 sketch · 2026</p>
      </div>
    </footer>
  );
}
