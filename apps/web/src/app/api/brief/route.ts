import { writeBrief } from '@/lib/workspace';

export const runtime = 'nodejs';

export async function POST(req: Request) {
  let body: { brief?: string };
  try {
    body = (await req.json()) as typeof body;
  } catch {
    return new Response('invalid json', { status: 400 });
  }
  if (!body.brief) return new Response('brief required', { status: 400 });
  const path = await writeBrief(body.brief);
  return Response.json({ ok: true, path });
}
