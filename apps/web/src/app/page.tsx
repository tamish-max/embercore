'use client';

import Link from 'next/link';
import { plans, agents, recentActivity, stats } from '@/lib/mock-data';

export default function Dashboard() {
  const activePlans = plans.filter((p) => p.status === 'running');

  return (
    <div className="space-y-8">
      {/* Hero */}
      <section className="rounded-xl bg-gradient-to-br from-navy via-navy-light to-dark-card border border-border p-8">
        <p className="text-ember font-mono text-xs uppercase tracking-widest mb-2">Dashboard</p>
        <h1 className="text-3xl font-bold text-text-heading mb-2">Welcome to Embercore</h1>
        <p className="text-text-muted max-w-xl">
          Your AI marketing agents are standing by. Create a plan, assign agents, and watch your
          pipeline come to life.
        </p>
      </section>

      {/* Stats */}
      <div className="grid grid-cols-2 lg:grid-cols-4 gap-4">
        {[
          { label: 'Active Plans', value: stats.plans, color: 'text-ember' },
          { label: 'Agents Online', value: stats.agents, color: 'text-success' },
          { label: 'Total Runs', value: stats.runs, color: 'text-gold' },
          { label: 'Checkpoints', value: stats.checkpoints, color: 'text-ember-light' },
        ].map((s) => (
          <div key={s.label} className="rounded-lg bg-dark-card border border-border p-5">
            <p className="text-text-muted text-xs font-mono uppercase tracking-wider">{s.label}</p>
            <p className={`text-3xl font-bold mt-1 ${s.color}`}>{s.value}</p>
          </div>
        ))}
      </div>

      {/* Quick Actions */}
      <div className="grid grid-cols-1 sm:grid-cols-3 gap-4">
        <Link
          href="/plans"
          className="rounded-lg bg-ember/10 border border-ember/30 p-5 hover:bg-ember/20 transition-colors group"
        >
          <span className="text-2xl mb-2 block">📋</span>
          <p className="text-text-heading font-semibold group-hover:text-ember transition-colors">
            View Plans
          </p>
          <p className="text-text-muted text-sm">Manage marketing plans</p>
        </Link>
        <Link
          href="/agents"
          className="rounded-lg bg-gold/10 border border-gold/30 p-5 hover:bg-gold/20 transition-colors group"
        >
          <span className="text-2xl mb-2 block">🤖</span>
          <p className="text-text-heading font-semibold group-hover:text-gold transition-colors">
            Browse Agents
          </p>
          <p className="text-text-muted text-sm">See available AI agents</p>
        </Link>
        <div className="rounded-lg bg-navy-light/50 border border-border p-5 opacity-60 cursor-not-allowed">
          <span className="text-2xl mb-2 block">⚡</span>
          <p className="text-text-heading font-semibold">New Plan</p>
          <p className="text-text-muted text-sm">Coming in v1</p>
        </div>
      </div>

      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
        {/* Active Plans */}
        <section className="rounded-lg bg-dark-card border border-border p-6">
          <h2 className="text-lg font-semibold text-text-heading mb-4">Active Plans</h2>
          <div className="space-y-3">
            {activePlans.map((plan) => {
              const doneSteps = plan.steps.filter((s) => s.status === 'completed').length;
              const pct = Math.round((doneSteps / plan.steps.length) * 100);
              return (
                <Link
                  key={plan.id}
                  href={`/plans/${plan.id}`}
                  className="block rounded-md bg-dark-surface border border-border p-4 hover:border-ember/50 transition-colors"
                >
                  <div className="flex justify-between items-center mb-2">
                    <p className="text-text-heading font-medium">{plan.name}</p>
                    <span className="text-xs font-mono text-ember">{pct}%</span>
                  </div>
                  <div className="w-full h-1.5 rounded-full bg-navy-light overflow-hidden">
                    <div
                      className="h-full rounded-full bg-ember transition-all"
                      style={{ width: `${pct}%` }}
                    />
                  </div>
                </Link>
              );
            })}
          </div>
        </section>

        {/* Recent Activity */}
        <section className="rounded-lg bg-dark-card border border-border p-6">
          <h2 className="text-lg font-semibold text-text-heading mb-4">Recent Activity</h2>
          <div className="space-y-3">
            {recentActivity.slice(0, 5).map((a) => {
              const icon =
                a.type === 'plan'
                  ? '📋'
                  : a.type === 'run'
                    ? '▶️'
                    : a.type === 'checkpoint'
                      ? '🏁'
                      : '🤖';
              return (
                <div
                  key={a.id}
                  className="flex items-start gap-3 rounded-md bg-dark-surface border border-border p-3"
                >
                  <span className="text-lg mt-0.5">{icon}</span>
                  <div className="flex-1 min-w-0">
                    <p className="text-text-body text-sm">{a.message}</p>
                    <p className="text-text-muted text-xs mt-0.5">{a.timestamp}</p>
                  </div>
                </div>
              );
            })}
          </div>
        </section>
      </div>

      {/* Agents status bar */}
      <section className="rounded-lg bg-dark-card border border-border p-6">
        <h2 className="text-lg font-semibold text-text-heading mb-4">Agent Status</h2>
        <div className="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-5 gap-3">
          {agents.map((agent) => (
            <div
              key={agent.id}
              className={`rounded-md border p-3 text-center ${
                agent.status === 'active'
                  ? 'bg-success/5 border-success/30'
                  : 'bg-navy-light/30 border-border opacity-60'
              }`}
            >
              <span className="text-xl block mb-1">{agent.emoji}</span>
              <p className="text-text-heading text-sm font-medium">{agent.name}</p>
              <p
                className={`text-xs font-mono mt-0.5 ${
                  agent.status === 'active' ? 'text-success' : 'text-text-muted'
                }`}
              >
                {agent.status === 'active' ? '● Online' : '○ Coming Soon'}
              </p>
            </div>
          ))}
        </div>
      </section>
    </div>
  );
}
