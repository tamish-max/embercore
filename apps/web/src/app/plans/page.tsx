'use client';

import Link from 'next/link';
import { plans } from '@/lib/mock-data';

export default function PlansPage() {
  return (
    <div className="max-w-6xl mx-auto space-y-6">
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-bold text-text-heading">Plans</h1>
          <p className="text-sm text-text-muted mt-1">Marketing campaign plans and workflows</p>
        </div>
      </div>

      <div className="grid gap-4">
        {plans.map((plan) => (
          <Link
            key={plan.id}
            href={`/plans/${plan.id}`}
            className="block bg-navy border border-border rounded-xl p-5 hover:border-ember/40 transition-all group"
          >
            <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
              <div className="flex-1 min-w-0">
                <div className="flex items-center gap-3">
                  <h2 className="text-lg font-semibold text-text-heading group-hover:text-ember transition-colors">
                    {plan.name}
                  </h2>
                  <StatusBadge status={plan.status} />
                </div>
                <p className="text-sm text-text-muted mt-1 line-clamp-2">{plan.description}</p>
              </div>
              <div className="flex items-center gap-6 text-sm text-text-muted shrink-0">
                <div className="text-center">
                  <div className="text-lg font-semibold text-text-body">{plan.steps.length}</div>
                  <div className="text-xs">Steps</div>
                </div>
                <div className="text-center">
                  <div className="text-lg font-semibold text-text-body">
                    {plan.steps.filter((s) => s.status === 'completed').length}
                  </div>
                  <div className="text-xs">Done</div>
                </div>
                <div className="text-center hidden sm:block">
                  <div className="text-xs">{new Date(plan.createdAt).toLocaleDateString()}</div>
                  <div className="text-xs">Created</div>
                </div>
              </div>
            </div>

            {/* Progress bar */}
            <div className="mt-4 h-1.5 bg-navy-deep rounded-full overflow-hidden">
              <div
                className="h-full rounded-full transition-all"
                style={{
                  width: `${(plan.steps.filter((s) => s.status === 'completed').length / plan.steps.length) * 100}%`,
                  background:
                    plan.status === 'completed'
                      ? '#10B981'
                      : plan.status === 'failed'
                        ? '#EF4444'
                        : '#FF6B35',
                }}
              />
            </div>
          </Link>
        ))}
      </div>
    </div>
  );
}

function StatusBadge({ status }: { status: string }) {
  const styles: Record<string, string> = {
    draft: 'bg-gray-500/20 text-gray-400',
    running: 'bg-amber-500/20 text-amber-400',
    paused: 'bg-blue-500/20 text-blue-400',
    completed: 'bg-emerald-500/20 text-emerald-400',
    failed: 'bg-red-500/20 text-red-400',
  };
  return (
    <span
      className={`text-[10px] font-mono uppercase tracking-wider px-2 py-0.5 rounded-full ${styles[status] ?? styles.draft}`}
    >
      {status}
    </span>
  );
}
