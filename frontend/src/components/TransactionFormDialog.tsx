import { useEffect } from 'react';
import { useForm } from 'react-hook-form';
import { z } from 'zod';
import { zodResolver } from '@hookform/resolvers/zod';
import { Dialog } from './Dialog';
import { getTodayISO, paiseToRupeesString, rupeesToPaise } from '../lib/format';
import type { Category, CategoryType, Transaction } from '../types/api';

const transactionSchema = z.object({
  type: z.enum(['expense', 'income']),
  categoryId: z.string().min(1, 'Select a category'),
  amount: z
    .string()
    .min(1, 'Amount is required')
    .refine((v) => {
      const n = Number(v);
      return Number.isFinite(n) && n > 0;
    }, 'Amount must be greater than 0'),
  occurredOn: z
    .string()
    .regex(/^\d{4}-\d{2}-\d{2}$/, 'Enter a valid date')
    .refine((v) => {
      const d = new Date(`${v}T00:00:00`);
      const max = new Date();
      max.setHours(0, 0, 0, 0);
      max.setFullYear(max.getFullYear() + 1);
      return d <= max;
    }, 'Date cannot be more than 1 year in the future'),
  note: z.string().max(500, 'Note must be 500 characters or less'),
});

type FormValues = z.infer<typeof transactionSchema>;

export interface TransactionFormPayload {
  type: CategoryType;
  categoryId: string;
  amountPaise: number;
  occurredOn: string;
  note: string;
}

interface TransactionFormDialogProps {
  open: boolean;
  onClose: () => void;
  onSubmit: (payload: TransactionFormPayload) => Promise<void> | void;
  categories: Category[];
  initialTransaction?: Transaction | null;
  isSubmitting?: boolean;
}

export function TransactionFormDialog({
  open,
  onClose,
  onSubmit,
  categories,
  initialTransaction,
  isSubmitting = false,
}: TransactionFormDialogProps) {
  const isEdit = Boolean(initialTransaction);

  const {
    register,
    handleSubmit,
    watch,
    setValue,
    reset,
    formState: { errors },
  } = useForm<FormValues>({
    resolver: zodResolver(transactionSchema),
    defaultValues: {
      type: 'expense',
      categoryId: '',
      amount: '',
      occurredOn: getTodayISO(),
      note: '',
    },
  });

  const selectedType = watch('type');
  const filteredCategories = categories.filter((c) => c.type === selectedType);

  useEffect(() => {
    if (!open) return;
    if (initialTransaction) {
      reset({
        type: initialTransaction.type,
        categoryId: initialTransaction.categoryId,
        amount: paiseToRupeesString(initialTransaction.amountPaise),
        occurredOn: initialTransaction.occurredOn,
        note: initialTransaction.note,
      });
    } else {
      const defaultExp = categories.find((c) => c.type === 'expense');
      reset({
        type: 'expense',
        categoryId: defaultExp?.id ?? '',
        amount: '',
        occurredOn: getTodayISO(),
        note: '',
      });
    }
  }, [open, initialTransaction, categories, reset]);

  const handleTypeChange = (nextType: CategoryType) => {
    setValue('type', nextType);
    const matching = categories.filter((c) => c.type === nextType);
    const currentCat = watch('categoryId');
    if (!matching.some((c) => c.id === currentCat)) {
      setValue('categoryId', matching[0]?.id ?? '');
    }
  };

  const submitForm = async (values: FormValues) => {
    await onSubmit({
      type: values.type,
      categoryId: values.categoryId,
      amountPaise: rupeesToPaise(values.amount),
      occurredOn: values.occurredOn,
      note: values.note.trim(),
    });
  };

  return (
    <Dialog
      open={open}
      onClose={onClose}
      title={isEdit ? 'Edit transaction' : 'Add transaction'}
    >
      <form onSubmit={handleSubmit(submitForm)} className="space-y-4" noValidate>
        <div>
          <label className="block text-xs font-medium text-ink-muted mb-1.5" htmlFor="tx-type">
            Type
          </label>
          <select
            id="tx-type"
            {...register('type')}
            onChange={(e) => handleTypeChange(e.target.value as CategoryType)}
            className="w-full rounded-lg border border-line bg-surface px-3 py-2 text-sm text-ink"
          >
            <option value="expense">Expense</option>
            <option value="income">Income</option>
          </select>
        </div>

        <div>
          <label className="block text-xs font-medium text-ink-muted mb-1.5" htmlFor="tx-category">
            Category
          </label>
          <select
            id="tx-category"
            {...register('categoryId')}
            className="w-full rounded-lg border border-line bg-surface px-3 py-2 text-sm text-ink"
          >
            <option value="">Select category</option>
            {filteredCategories.map((cat) => (
              <option key={cat.id} value={cat.id}>
                {cat.name}
              </option>
            ))}
          </select>
          {errors.categoryId && (
            <p className="mt-1 text-xs text-danger">{errors.categoryId.message}</p>
          )}
        </div>

        <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
          <div>
            <label className="block text-xs font-medium text-ink-muted mb-1.5" htmlFor="tx-amount">
              Amount (INR)
            </label>
            <input
              id="tx-amount"
              type="number"
              step="0.01"
              min="0.01"
              placeholder="0.00"
              {...register('amount')}
              className="w-full rounded-lg border border-line bg-surface px-3 py-2 text-sm text-ink tabular-nums"
            />
            {errors.amount && (
              <p className="mt-1 text-xs text-danger">{errors.amount.message}</p>
            )}
          </div>

          <div>
            <label className="block text-xs font-medium text-ink-muted mb-1.5" htmlFor="tx-date">
              Date
            </label>
            <input
              id="tx-date"
              type="date"
              {...register('occurredOn')}
              className="w-full rounded-lg border border-line bg-surface px-3 py-2 text-sm text-ink tabular-nums"
            />
            {errors.occurredOn && (
              <p className="mt-1 text-xs text-danger">{errors.occurredOn.message}</p>
            )}
          </div>
        </div>

        <div>
          <label className="block text-xs font-medium text-ink-muted mb-1.5" htmlFor="tx-note">
            Note
          </label>
          <input
            id="tx-note"
            type="text"
            placeholder="Optional description"
            {...register('note')}
            className="w-full rounded-lg border border-line bg-surface px-3 py-2 text-sm text-ink"
          />
          {errors.note && (
            <p className="mt-1 text-xs text-danger">{errors.note.message}</p>
          )}
        </div>

        <div className="flex items-center justify-end gap-3 pt-2">
          <button
            type="button"
            onClick={onClose}
            disabled={isSubmitting}
            className="rounded-lg border border-line px-4 py-2 text-sm font-medium text-ink hover:bg-surface-muted disabled:opacity-50"
          >
            Cancel
          </button>
          <button
            type="submit"
            disabled={isSubmitting}
            className="rounded-lg bg-accent px-4 py-2 text-sm font-medium text-accent-fg hover:bg-accent-hover disabled:opacity-50"
          >
            {isSubmitting ? 'Saving...' : isEdit ? 'Save changes' : 'Add transaction'}
          </button>
        </div>
      </form>
    </Dialog>
  );
}
