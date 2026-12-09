import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { TransactionFormDialog } from './TransactionFormDialog';
import type { Category } from '../types/api';

const categories: Category[] = [
  {
    id: 'cat-food',
    userId: 'user-1',
    name: 'Food',
    type: 'expense',
    color: '#18181B',
    createdAt: '2026-12-01T00:00:00Z',
  },
  {
    id: 'cat-salary',
    userId: 'user-1',
    name: 'Salary',
    type: 'income',
    color: '#15803D',
    createdAt: '2026-12-01T00:00:00Z',
  },
];

describe('TransactionFormDialog', () => {
  it('validates positive amount and submits converted paise payload', async () => {
    const user = userEvent.setup();
    const onSubmit = vi.fn().mockResolvedValue(undefined);

    render(
      <TransactionFormDialog
        open={true}
        onClose={vi.fn()}
        onSubmit={onSubmit}
        categories={categories}
      />,
    );

    await user.click(screen.getByRole('button', { name: /add transaction/i }));
    expect(await screen.findByText(/amount is required/i)).toBeInTheDocument();
    expect(onSubmit).not.toHaveBeenCalled();

    await user.type(screen.getByLabelText(/amount/i), '450.50');
    await user.type(screen.getByLabelText(/note/i), 'Swiggy lunch');
    await user.click(screen.getByRole('button', { name: /add transaction/i }));

    await waitFor(() => {
      expect(onSubmit).toHaveBeenCalledWith(
        expect.objectContaining({
          type: 'expense',
          categoryId: 'cat-food',
          amountPaise: 45050,
          note: 'Swiggy lunch',
        }),
      );
    });
  });

  it('switches categories when transaction type changes to income', async () => {
    const user = userEvent.setup();
    const onSubmit = vi.fn().mockResolvedValue(undefined);

    render(
      <TransactionFormDialog
        open={true}
        onClose={vi.fn()}
        onSubmit={onSubmit}
        categories={categories}
      />,
    );

    await user.selectOptions(screen.getByLabelText(/type/i), 'income');
    await user.type(screen.getByLabelText(/amount/i), '50000');
    await user.click(screen.getByRole('button', { name: /add transaction/i }));

    await waitFor(() => {
      expect(onSubmit).toHaveBeenCalledWith(
        expect.objectContaining({
          type: 'income',
          categoryId: 'cat-salary',
          amountPaise: 5000000,
        }),
      );
    });
  });
});
