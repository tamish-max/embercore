'use client';
/**
 * /setup — paste your Anthropic API key. Stored in browser localStorage only.
 */
import { useState } from 'react';

const STORAGE_KEY = 'embercore.anthropic_key';

export default function SetupPage() {
  const [key, setKey] = useState(() => {
    if (typeof window !== 'undefined') {
      return localStorage.getItem(STORAGE_KEY) ?? '';
    }
    return '';
  });
  const [saved, setSaved] = useState(false);

  function save() {
    localStorage.setItem(STORAGE_KEY, key.trim());
    setSaved(true);
    setTimeout(() => setSaved(false), 1500);
  }
  function clear() {
    localStorage.removeItem(STORAGE_KEY);
    setKey('');
  }

  return (
    <main className="mx-auto max-w-2xl px-6 py-16">
      <p className="meta mb-3">SETUP · BYOK</p>
      <h1 className="text-[36px] tracking-tight mb-3">Paste your Anthropic key.</h1>
      <p className="text-ink-soft text-[15px] mb-6 leading-relaxed">
        Stored in your browser&apos;s localStorage only. Sent to the local Embercore engine on every
        run, never written to disk by us. Clear it any time. Get a key at{' '}
        <a
          className="underline"
          href="https://console.anthropic.com/settings/keys"
          target="_blank"
          rel="noopener noreferrer"
        >
          console.anthropic.com
        </a>
        .
      </p>
      <div className="banner banner-warn mb-6" role="note">
        <strong className="font-medium">Security note —</strong> localStorage is readable by any
        script on this origin. Only use Embercore on <code className="font-mono">localhost</code>,
        and rotate the key if you ever paste it into an untrusted browser.
      </div>
      <input
        type="password"
        value={key}
        onChange={(e) => setKey(e.target.value)}
        onKeyDown={(e) => {
          if (e.key === 'Enter') save();
        }}
        placeholder="sk-ant-..."
        aria-label="Anthropic API key"
        className="field"
      />
      <div className="mt-5 flex items-center gap-3">
        <button className="btn-solid" onClick={save}>
          Save key
        </button>
        <button className="btn-dotted" onClick={clear}>
          Clear
        </button>
        <a className="btn-dotted" href="/app/plan">
          Go to plan →
        </a>
        {saved && <span className="meta">saved</span>}
      </div>
    </main>
  );
}
