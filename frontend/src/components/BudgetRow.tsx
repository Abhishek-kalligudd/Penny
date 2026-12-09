import { formatINRCompact } from '../lib/format';
import type { Budget } from '../types/api';

interface BudgetRowProps {
  budget: Budget;
  onEdit: (budget: Budget) => void;
}

export function BudgetRow({ budget, onEdit }: BudgetRowProps) {
  const barWidth = Math.min(100, Math.max(0, budget.percentUsed));

  const barColorClass =
    budget.status === 'over'
      ? 'bg-danger-bar'
      : budget.status === 'warning'
        ? 'bg-warning-bar'
        : 'bg-ink';

  const statusTextClass =
    budget.status === 'over'
      ? 'text-danger'
      : budget.status === 'warning'
        ? 'text-warning'
        : 'text-ink-muted';

  return (
    <button
      type="button"
      onClick={() => onEdit(budget)}
      className="w-full text-left rounded-lg border border-line bg-surface px-4 py-3.5 hover:bg-surface-muted transition-colors"
    >
      <div className="flex items-center justify-between gap-4 mb-2">
        <span className="text-sm font-medium text-ink">{budget.categoryName}</span>
        <div className="flex items-center gap-3 text-sm tabular-nums">
          <span className="text-ink">
            {formatINRCompact(budget.spentPaise)} / {formatINRCompact(budget.limitPaise)}
          </span>
          <span className={`text-xs font-medium min-w-[44px] text-right ${statusTextClass}`}>
            {Math.round(budget.percentUsed)}%
          </span>
        </div>
      </div>

      <div
        role="progressbar"
        aria-valuenow={Math.round(budget.percentUsed)}
        aria-valuemin={0}
        aria-valuemax={100}
        aria-label={`${budget.categoryName} budget usage`}
        className="h-1.5 w-full rounded-full bg-surface-muted overflow-hidden"
      >
        <div
          className={`h-full rounded-full ${barColorClass}`}
          style={{ width: `${barWidth}%` }}
        />
      </div>
    </button>
  );
}
