'use client';

/**
 * Global error boundary — catches errors in the root layout itself.
 * Uses only inline styles (no Tailwind / CSS imports) so it renders
 * even when the layout's stylesheet fails to load.
 *
 * NOTE: Next.js 16.2.5 has a known upstream bug where prerendering
 * /_global-error fails with "workStore not initialized". This does
 * not affect `next dev`. See: https://github.com/vercel/next.js/issues/84994
 */
export default function GlobalError({
  reset,
}: {
  error: Error & { digest?: string };
  reset: () => void;
}) {
  return (
    <html lang="en">
      <body
        style={{
          fontFamily: 'system-ui, sans-serif',
          background: '#0D1B2A',
          color: '#E0E0E0',
          padding: '4rem 2rem',
          textAlign: 'center',
        }}
      >
        <h1 style={{ fontSize: '1.5rem', marginBottom: '1rem' }}>Something went wrong</h1>
        <p style={{ color: '#8899AA', marginBottom: '1.5rem' }}>
          Your run state is preserved in localStorage. Reload the page to continue.
        </p>
        <button
          onClick={() => reset()}
          style={{
            padding: '0.5rem 1.5rem',
            background: '#FF6B35',
            color: '#fff',
            border: 'none',
            borderRadius: '6px',
            cursor: 'pointer',
            fontSize: '0.875rem',
          }}
        >
          Try again
        </button>
      </body>
    </html>
  );
}
