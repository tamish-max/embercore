import { readArtifact } from '@/lib/herald';
import { workspaceDir } from '@/lib/workspace';

export const runtime = 'nodejs';

const ALLOWED = new Set([
  'pm_brief_for_agent1.md',
  '01_research.md',
  '02_brand_messaging.md',
  '03_ux.md',
  '04_go_to_market.md',
  'final_product_plan.md',
  'checkpoint_H1.md',
  'checkpoint_H2.md',
  'checkpoint_H3.md',
  'checkpoint_H4.md',
]);

export async function GET(req: Request) {
  const url = new URL(req.url);
  const name = url.searchParams.get('name') ?? '';
  if (!ALLOWED.has(name)) {
    return new Response('not allowed', { status: 400 });
  }
  const text = await readArtifact(workspaceDir(), name);
  if (text === null) return new Response('not found', { status: 404 });
  return new Response(text, {
    headers: { 'content-type': 'text/plain; charset=utf-8' },
  });
}
