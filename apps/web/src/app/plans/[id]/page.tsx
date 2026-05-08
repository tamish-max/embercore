'use client';

import { useState } from 'react';
import Link from 'next/link';
import { useParams } from 'next/navigation';
import { getPlan, getAgent, getAgentColor, type Step } from '@/lib/mock-data';

export default function PlanDetailPage() {
  const params = useParams();
  const plan = getPlan(params.id as string);
  const [selectedStep, setSelectedStep] = useState<string | null>(null);

  if (!plan) {
    return (
      <div className="max-w-6xl mx-auto py-12 text-center">
        <h1 className="text-2xl font-bold text-text-heading">Plan not found</h1>
        <Link href="/plans" className="text-ember hover:underline mt-4 inline-block">
          ← Back to Plans
        </Link>
      </div>
    );
  }

  const selected = plan.steps.find((s) => s.id === selectedStep);

  return (
    <div className="max-w-6xl mx-auto space-y-6">
      {/* Header */}
      <div className="flex items-start justify-between">
        <div>
          <Link
            href="/plans"
            className="text-sm text-text-muted hover:text-ember transition-colors"
          >
            ← Back to Plans
          </Link>
          <div className="flex items-center gap-3 mt-2">
            <h1 className="text-2xl font-bold text-text-heading">{plan.name}</h1>
            <StatusBadge status={plan.status} />
          </div>
          <p className="text-sm text-text-muted mt-1">{plan.description}</p>
        </div>
      </div>

      <div className="grid md:grid-cols-5 gap-6">
        {/* Pipeline */}
        <div className="md:col-span-3 space-y-0">
          <h2 className="text-lg font-semibold text-text-heading mb-4">Pipeline</h2>
          <div className="space-y-0">
            {plan.steps.map((step, i) => (
              <div key={step.id}>
                <StepCard
                  step={step}
                  isSelected={selectedStep === step.id}
                  onClick={() => setSelectedStep(selectedStep === step.id ? null : step.id)}
                />
                {i < plan.steps.length - 1 && <Connector step={step} />}
              </div>
            ))}
          </div>
        </div>

        {/* Detail Panel */}
        <div className="md:col-span-2">
          <h2 className="text-lg font-semibold text-text-heading mb-4">Step Detail</h2>
          {selected ? (
            <StepDetail step={selected} />
          ) : (
            <div className="bg-navy border border-border rounded-xl p-6 text-center text-text-muted text-sm">
              Click a step to view details
            </div>
          )}
        </div>
      </div>
    </div>
  );
}

function StepCard({
  step,
  isSelected,
  onClick,
}: {
  step: Step;
  isSelected: boolean;
  onClick: () => void;
}) {
  const agent = getAgent(step.agent);
  const agentColor = getAgentColor(step.agent);

  return (
    <button
      onClick={onClick}
      className={`
        w-full text-left bg-navy border rounded-xl p-4 transition-all
        ${isSelected ? 'border-ember ring-1 ring-ember/30' : 'border-border hover:border-ember/30'}
      `}
    >
      <div className="flex items-center gap-3">
        <StepStatusIcon status={step.status} />
        <div className="flex-1 min-w-0">
          <div className="flex items-center gap-2">
            <span className="text-sm font-medium text-text-heading truncate">{step.name}</span>
            {step.checkpoint && (
              <span className="text-xs text-blue-400" title="Checkpoint — requires approval">
                ⏸
              </span>
            )}
          </div>
          <div className="flex items-center gap-2 mt-0.5">
            <span
              className="text-[10px] font-mono uppercase tracking-wider px-1.5 py-0.5 rounded"
              style={{ background: `${agentColor}20`, color: agentColor }}
            >
              {agent?.emoji} {agent?.name}
            </span>
            {step.dependsOn.length > 0 && (
              <span className="text-[10px] text-text-muted">
                depends on: {step.dependsOn.join(', ')}
              </span>
            )}
          </div>
        </div>
        {step.duration && (
          <span className="text-xs text-text-muted shrink-0">{step.duration}s</span>
        )}
      </div>
    </button>
  );
}

function Connector({ step }: { step: Step }) {
  const isCompleted = step.status === 'completed';
  return (
    <div className="flex justify-start ml-6">
      <div
        className={`w-0.5 h-4 ${isCompleted ? 'bg-emerald-500/50' : 'border-l border-dashed border-border'}`}
      />
    </div>
  );
}

function StepDetail({ step }: { step: Step }) {
  const agent = getAgent(step.agent);
  const agentColor = getAgentColor(step.agent);

  return (
    <div className="bg-navy border border-border rounded-xl p-5 space-y-4">
      <div>
        <h3 className="text-base font-semibold text-text-heading">{step.name}</h3>
        <div className="flex items-center gap-2 mt-1">
          <StepStatusBadge status={step.status} />
          {step.checkpoint && (
            <span className="text-[10px] font-mono uppercase tracking-wider text-blue-400 bg-blue-500/10 px-1.5 py-0.5 rounded">
              ⏸ Checkpoint
            </span>
          )}
        </div>
      </div>

      <div className="space-y-3">
        <div>
          <label className="text-[10px] font-mono uppercase tracking-wider text-text-muted block mb-1">
            Agent
          </label>
          <span
            className="inline-flex items-center gap-1.5 text-sm px-2 py-1 rounded-lg"
            style={{ background: `${agentColor}15`, color: agentColor }}
          >
            {agent?.emoji} {agent?.name} — {agent?.role}
          </span>
        </div>

        {step.duration !== undefined && (
          <div>
            <label className="text-[10px] font-mono uppercase tracking-wider text-text-muted block mb-1">
              Duration
            </label>
            <span className="text-sm text-text-body">{step.duration}s</span>
          </div>
        )}

        {step.dependsOn.length > 0 && (
          <div>
            <label className="text-[10px] font-mono uppercase tracking-wider text-text-muted block mb-1">
              Dependencies
            </label>
            <div className="flex flex-wrap gap-1">
              {step.dependsOn.map((dep) => (
                <span
                  key={dep}
                  className="text-xs bg-navy-deep border border-border rounded px-2 py-0.5 text-text-muted"
                >
                  {dep}
                </span>
              ))}
            </div>
          </div>
        )}

        {step.config && Object.keys(step.config).length > 0 && (
          <div>
            <label className="text-[10px] font-mono uppercase tracking-wider text-text-muted block mb-1">
              Config
            </label>
            <div className="bg-navy-deep rounded-lg p-3 text-xs font-mono space-y-1">
              {Object.entries(step.config).map(([k, v]) => (
                <div key={k}>
                  <span className="text-text-muted">{k}:</span>{' '}
                  <span className="text-ember">{v}</span>
                </div>
              ))}
            </div>
          </div>
        )}

        {step.output && (
          <div>
            <label className="text-[10px] font-mono uppercase tracking-wider text-text-muted block mb-1">
              Output
            </label>
            <div className="bg-navy-deep rounded-lg p-3 text-xs text-text-body leading-relaxed">
              {step.output}
            </div>
          </div>
        )}
      </div>
    </div>
  );
}

function StepStatusIcon({ status }: { status: string }) {
  const baseClasses = 'w-5 h-5 rounded-full border-2 flex items-center justify-center shrink-0';
  switch (status) {
    case 'completed':
      return (
        <div className={`${baseClasses} border-emerald-500 bg-emerald-500/20`}>
          <svg
            className="w-3 h-3 text-emerald-400"
            fill="none"
            viewBox="0 0 24 24"
            stroke="currentColor"
            strokeWidth={3}
          >
            <path strokeLinecap="round" strokeLinejoin="round" d="M5 13l4 4L19 7" />
          </svg>
        </div>
      );
    case 'running':
      return (
        <div className={`${baseClasses} border-amber-500 bg-amber-500/20 animate-pulse`}>
          <div className="w-2 h-2 rounded-full bg-amber-400" />
        </div>
      );
    case 'failed':
      return (
        <div className={`${baseClasses} border-red-500 bg-red-500/20`}>
          <svg
            className="w-3 h-3 text-red-400"
            fill="none"
            viewBox="0 0 24 24"
            stroke="currentColor"
            strokeWidth={3}
          >
            <path strokeLinecap="round" strokeLinejoin="round" d="M6 18L18 6M6 6l12 12" />
          </svg>
        </div>
      );
    default:
      return <div className={`${baseClasses} border-border bg-navy-deep`} />;
  }
}

function StepStatusBadge({ status }: { status: string }) {
  const styles: Record<string, string> = {
    pending: 'bg-gray-500/20 text-gray-400',
    running: 'bg-amber-500/20 text-amber-400',
    completed: 'bg-emerald-500/20 text-emerald-400',
    failed: 'bg-red-500/20 text-red-400',
    skipped: 'bg-gray-500/20 text-gray-500',
  };
  return (
    <span
      className={`text-[10px] font-mono uppercase tracking-wider px-2 py-0.5 rounded-full ${styles[status] ?? styles.pending}`}
    >
      {status}
    </span>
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
