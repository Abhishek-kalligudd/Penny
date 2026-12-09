import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { BudgetRow } from './BudgetRow';
import type { Budget } from '../types/api';

const baseBudget: Budget = {
  id: 'b-1',
  userId: 'u-1',
  categoryId: 'c-food',
  categoryName: 'Food',
  categoryColor: '#18181B',
  month: '2026-12',
  limitPaise: 800000,
  spentPaise: 640000,
  remainingPaise: 160000,
  percentUsed: 80,
  status: 'warning',
  createdAt: '2026-12-01T00:00:00Z',
};

describe('BudgetRow', () => {
  it('renders INR formatted figures, progress bar, and calls onEdit on click', async () => {
    const user = userEvent.setup();
    const onEdit = vi.fn();

    render(<BudgetRow budget={baseBudget} onEdit={onEdit} />);

    expect(screen.getByText('Food')).toBeInTheDocument();
    expect(screen.getByText('₹6,400 / ₹8,000')).toBeInTheDocument();
    expect(screen.getByText('80%')).toBeInTheDocument();

    const bar = screen.getByRole('progressbar');
    expect(bar).toHaveAttribute('aria-valuenow', '80');
    expect(bar.firstElementChild).toHaveClass('bg-warning-bar');

    await user.click(screen.getByRole('button'));
    expect(onEdit).toHaveBeenCalledWith(baseBudget);
  });

  it('uses neutral bar under 80% and red bar at 100% or more', () => {
    const { rerender } = render(
      <BudgetRow
        budget={{ ...baseBudget, spentPaise: 400000, percentUsed: 50, status: 'ok' }}
        onEdit={vi.fn()}
      />,
    );
    expect(screen.getByRole('progressbar').firstElementChild).toHaveClass('bg-ink');

    rerender(
      <BudgetRow
        budget={{ ...baseBudget, spentPaise: 900000, percentUsed: 112.5, status: 'over' }}
        onEdit={vi.fn()}
      />,
    );
    expect(screen.getByRole('progressbar').firstElementChild).toHaveClass('bg-danger-bar');
  });
});
