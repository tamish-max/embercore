'use client';

import { agents } from '@/lib/mock-data';

export default function AgentsPage() {
  return (
    <div className="max-w-6xl mx-auto space-y-6">
      <div>
        <h1 className="text-2xl font-bold text-text-heading">Agents</h1>
        <p className="text-sm text-text-muted mt-1">
          The Greek pantheon powering your marketing campaigns
        </p>
      </div>

      <div className="grid sm:grid-cols-2 lg:grid-cols-3 gap-4">
        {agents.map((agent) => (
          <div
            key={agent.id}
            className={`
              bg-navy border border-border rounded-xl p-6 transition-all
              ${agent.status === 'coming-soon' ? 'opacity-60' : 'hover:border-ember/40'}
            `}
          >
            <div className="flex items-start justify-between mb-4">
              <span className="text-4xl">{agent.emoji}</span>
              <span
                className={`
                  text-[10px] font-mono uppercase tracking-wider px-2 py-0.5 rounded-full
                  ${
                    agent.status === 'active'
                      ? 'bg-emerald-500/20 text-emerald-400'
                      : 'bg-gray-500/20 text-gray-400'
                  }
                `}
              >
                {agent.status === 'active' ? 'Active' : 'Coming Soon'}
              </span>
            </div>

            <h2 className="text-lg font-semibold text-text-heading">{agent.name}</h2>
            <p className="text-xs font-mono uppercase tracking-wider text-ember mt-0.5">
              {agent.role}
            </p>
            <p className="text-sm text-text-muted mt-3 leading-relaxed">{agent.description}</p>
          </div>
        ))}
      </div>
    </div>
  );
}
