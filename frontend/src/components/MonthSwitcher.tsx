import { ChevronLeft, ChevronRight } from 'lucide-react';
import { formatMonthLabel, shiftMonth } from '../lib/format';

interface MonthSwitcherProps {
  month: string;
  onChange: (nextMonth: string) => void;
}

export function MonthSwitcher({ month, onChange }: MonthSwitcherProps) {
  return (
    <div className="inline-flex items-center rounded-lg border border-line bg-surface">
      <button
        type="button"
        onClick={() => onChange(shiftMonth(month, -1))}
        aria-label="Previous month"
        className="p-2 text-ink-muted hover:text-ink hover:bg-surface-muted rounded-l-lg"
      >
        <ChevronLeft className="h-4 w-4" />
      </button>
      <span className="px-3 text-sm font-medium min-w-[140px] text-center tabular-nums">
        {formatMonthLabel(month)}
      </span>
      <button
        type="button"
        onClick={() => onChange(shiftMonth(month, 1))}
        aria-label="Next month"
        className="p-2 text-ink-muted hover:text-ink hover:bg-surface-muted rounded-r-lg"
      >
        <ChevronRight className="h-4 w-4" />
      </button>
    </div>
  );
}
