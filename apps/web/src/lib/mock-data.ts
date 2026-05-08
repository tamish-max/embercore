// ── Types ──

export interface Plan {
  id: string;
  name: string;
  description: string;
  status: 'draft' | 'running' | 'paused' | 'completed' | 'failed';
  steps: Step[];
  createdAt: string;
  updatedAt: string;
}

export interface Step {
  id: string;
  name: string;
  agent: string;
  dependsOn: string[];
  checkpoint: boolean;
  status: 'pending' | 'running' | 'completed' | 'failed' | 'skipped';
  output?: string;
  duration?: number;
  config?: Record<string, string>;
}

export interface Agent {
  id: string;
  name: string;
  emoji: string;
  role: string;
  description: string;
  status: 'active' | 'coming-soon';
}

export interface Activity {
  id: string;
  message: string;
  timestamp: string;
  type: 'plan' | 'run' | 'checkpoint' | 'agent';
}

// ── Agents ──

export const agents: Agent[] = [
  {
    id: 'athena',
    name: 'Athena',
    emoji: '🦉',
    role: 'Planner',
    description:
      'Strategic planner that researches your market, identifies ICPs, and builds a step-by-step marketing plan with checkpoints.',
    status: 'active',
  },
  {
    id: 'hermes',
    name: 'Hermes',
    emoji: '🏃',
    role: 'Executor',
    description:
      'Runs plan steps in order, respecting dependencies and pausing at checkpoints for human approval before continuing.',
    status: 'active',
  },
  {
    id: 'hestia',
    name: 'Hestia',
    emoji: '🏠',
    role: 'Storage',
    description:
      'Manages artifacts, state, and file I/O. Persists plan outputs, checkpoint data, and run history to the local workspace.',
    status: 'active',
  },
  {
    id: 'apollo',
    name: 'Apollo',
    emoji: '🎵',
    role: 'Copywriter',
    description:
      'Generates marketing copy — landing pages, social posts, email sequences, ad variants — tuned to your positioning.',
    status: 'active',
  },
  {
    id: 'hephaestus',
    name: 'Hephaestus',
    emoji: '🔨',
    role: 'Builder',
    description:
      'Creates visual assets, banners, and templates. Integrates with design tools to produce campaign-ready creatives.',
    status: 'active',
  },
];

// ── Plans ──

export const plans: Plan[] = [
  {
    id: 'launch-campaign',
    name: 'Product Launch Campaign',
    description:
      'Full launch campaign for SaaS product: research, positioning, content creation, and multi-channel distribution.',
    status: 'running',
    createdAt: '2025-01-15T10:00:00Z',
    updatedAt: '2025-01-16T14:30:00Z',
    steps: [
      {
        id: 'research',
        name: 'Market Research',
        agent: 'athena',
        dependsOn: [],
        checkpoint: false,
        status: 'completed',
        output:
          'Identified 3 ICPs: indie hackers (high reach), startup CTOs (high value), and agency owners (medium both). Competitor analysis covers 12 tools.',
        duration: 45,
        config: { depth: 'thorough', sources: 'web,reddit,hn' },
      },
      {
        id: 'icp-selection',
        name: 'ICP Selection',
        agent: 'athena',
        dependsOn: ['research'],
        checkpoint: true,
        status: 'completed',
        output:
          'Selected ICP: indie hackers. Rationale: highest reachability via Twitter/HN, lowest CAC, strong word-of-mouth potential.',
        duration: 12,
      },
      {
        id: 'positioning',
        name: 'Positioning & Messaging',
        agent: 'athena',
        dependsOn: ['icp-selection'],
        checkpoint: true,
        status: 'completed',
        output:
          'Tagline: "Marketing for people who hate marketing." Value prop: Plan-first AI agents that do the research before writing a single post.',
        duration: 28,
      },
      {
        id: 'content-draft',
        name: 'Content Drafts',
        agent: 'hermes',
        dependsOn: ['positioning'],
        checkpoint: false,
        status: 'running',
        duration: 15,
        config: { channels: 'twitter,linkedin,hn,email' },
      },
      {
        id: 'review',
        name: 'Content Review',
        agent: 'hermes',
        dependsOn: ['content-draft'],
        checkpoint: true,
        status: 'pending',
      },
      {
        id: 'publish',
        name: 'Publish & Distribute',
        agent: 'hermes',
        dependsOn: ['review'],
        checkpoint: false,
        status: 'pending',
        config: { schedule: '2-week-drip' },
      },
    ],
  },
  {
    id: 'newsletter',
    name: 'Weekly Newsletter Pipeline',
    description:
      'Automated pipeline for curating, writing, and sending a weekly developer newsletter.',
    status: 'completed',
    createdAt: '2025-01-10T08:00:00Z',
    updatedAt: '2025-01-14T16:00:00Z',
    steps: [
      {
        id: 'curate',
        name: 'Content Curation',
        agent: 'athena',
        dependsOn: [],
        checkpoint: false,
        status: 'completed',
        output:
          'Curated 24 links across AI, DevTools, and Open Source categories. Ranked by relevance score.',
        duration: 20,
        config: { topics: 'ai,devtools,oss', maxLinks: '30' },
      },
      {
        id: 'summarize',
        name: 'Summarize & Editorialize',
        agent: 'hermes',
        dependsOn: ['curate'],
        checkpoint: false,
        status: 'completed',
        output:
          'Generated summaries with editorial commentary for top 8 links. Tone: casual-expert.',
        duration: 18,
      },
      {
        id: 'draft-email',
        name: 'Draft Newsletter',
        agent: 'hermes',
        dependsOn: ['summarize'],
        checkpoint: true,
        status: 'completed',
        output: 'Newsletter draft ready: "This Week in Dev — Issue #47". 1,200 words, 8 sections.',
        duration: 22,
      },
      {
        id: 'store-output',
        name: 'Store Artifacts',
        agent: 'hestia',
        dependsOn: ['draft-email'],
        checkpoint: false,
        status: 'completed',
        output: 'Saved newsletter_issue_47.md and metadata.json to workspace/output/',
        duration: 2,
      },
    ],
  },
  {
    id: 'social-blitz',
    name: 'Social Media Blitz',
    description:
      'Rapid 48-hour social media campaign across Twitter, LinkedIn, and Reddit for a feature announcement.',
    status: 'draft',
    createdAt: '2025-01-17T09:00:00Z',
    updatedAt: '2025-01-17T09:00:00Z',
    steps: [
      {
        id: 'angle-research',
        name: 'Angle Research',
        agent: 'athena',
        dependsOn: [],
        checkpoint: false,
        status: 'pending',
        config: { focus: 'feature-differentiation' },
      },
      {
        id: 'hook-generation',
        name: 'Hook Generation',
        agent: 'athena',
        dependsOn: ['angle-research'],
        checkpoint: true,
        status: 'pending',
      },
      {
        id: 'twitter-thread',
        name: 'Twitter Thread',
        agent: 'hermes',
        dependsOn: ['hook-generation'],
        checkpoint: false,
        status: 'pending',
        config: { length: '8-tweets', style: 'builder-story' },
      },
      {
        id: 'linkedin-post',
        name: 'LinkedIn Post',
        agent: 'hermes',
        dependsOn: ['hook-generation'],
        checkpoint: false,
        status: 'pending',
        config: { style: 'professional-casual' },
      },
      {
        id: 'reddit-post',
        name: 'Reddit Post',
        agent: 'hermes',
        dependsOn: ['hook-generation'],
        checkpoint: false,
        status: 'pending',
        config: { subreddits: 'r/SaaS,r/startups,r/webdev' },
      },
      {
        id: 'blitz-review',
        name: 'Final Review',
        agent: 'hermes',
        dependsOn: ['twitter-thread', 'linkedin-post', 'reddit-post'],
        checkpoint: true,
        status: 'pending',
      },
    ],
  },
];

// ── Recent Activity ──

export const recentActivity: Activity[] = [
  {
    id: 'a1',
    message: 'Content Drafts step started for Product Launch Campaign',
    timestamp: '2 minutes ago',
    type: 'run',
  },
  {
    id: 'a2',
    message: 'Checkpoint approved: Positioning & Messaging',
    timestamp: '18 minutes ago',
    type: 'checkpoint',
  },
  {
    id: 'a3',
    message: 'Weekly Newsletter Pipeline completed successfully',
    timestamp: '1 hour ago',
    type: 'plan',
  },
  {
    id: 'a4',
    message: 'Social Media Blitz plan created as draft',
    timestamp: '3 hours ago',
    type: 'plan',
  },
  {
    id: 'a5',
    message: 'Athena agent finished Market Research in 45s',
    timestamp: '5 hours ago',
    type: 'agent',
  },
];

// ── Stats ──

export const stats = {
  plans: 3,
  runs: 5,
  agents: 5,
  checkpoints: 12,
};

// ── Helpers ──

export function getPlan(id: string): Plan | undefined {
  return plans.find((p) => p.id === id);
}

export function getAgent(id: string): Agent | undefined {
  return agents.find((a) => a.id === id);
}

export function getAgentColor(agentId: string): string {
  const colors: Record<string, string> = {
    athena: '#A78BFA',
    hermes: '#FF6B35',
    hestia: '#34D399',
    apollo: '#F7C948',
    hephaestus: '#F87171',
  };
  return colors[agentId] ?? '#6B7280';
}

export function getStatusColor(status: string): string {
  const colors: Record<string, string> = {
    draft: '#6B7280',
    running: '#F59E0B',
    paused: '#3B82F6',
    completed: '#10B981',
    failed: '#EF4444',
    pending: '#6B7280',
    skipped: '#9CA3AF',
  };
  return colors[status] ?? '#6B7280';
}
