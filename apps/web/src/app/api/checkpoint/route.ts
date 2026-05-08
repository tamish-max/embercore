import { writeCheckpoint } from '@/lib/workspace';

export const runtime = 'nodejs';

export async function POST(req: Request) {
  let body: { checkpoint?: string; body?: string };
  try {
    body = (await req.json()) as typeof body;
  } catch {
    return new Response('invalid json', { status: 400 });
  }
  const cp = body.checkpoint;
  if (cp !== 'H1' && cp !== 'H2' && cp !== 'H3' && cp !== 'H4') {
    return new Response('checkpoint must be H1..H4', { status: 400 });
  }
  if (!body.body) return new Response('body is required', { status: 400 });
  await writeCheckpoint(cp, body.body);
  return Response.json({ ok: true });
}
