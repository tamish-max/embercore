import { join } from 'node:path';
import { mkdir, writeFile } from 'node:fs/promises';

const ROOT = process.env.HELARD_WORKSPACE
  ? process.env.HELARD_WORKSPACE
  : join(process.cwd(), 'apps-web-workspace');

export function workspaceDir(): string {
  return ROOT;
}

export async function ensureWorkspace(): Promise<string> {
  await mkdir(join(ROOT, 'output'), { recursive: true });
  await mkdir(join(ROOT, '.herald-state'), { recursive: true });
  return ROOT;
}

export async function writeBrief(brief: string): Promise<string> {
  await ensureWorkspace();
  const path = join(ROOT, 'product_brief.md');
  await writeFile(path, brief, 'utf8');
  return path;
}

export async function writeCheckpoint(
  checkpoint: 'H1' | 'H2' | 'H3' | 'H4',
  body: string,
): Promise<void> {
  await ensureWorkspace();
  const path = join(ROOT, 'output', `checkpoint_${checkpoint}.md`);
  await writeFile(path, body, 'utf8');
}
