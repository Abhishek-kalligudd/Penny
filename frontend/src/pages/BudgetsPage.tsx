import { useEffect, useState } from 'react';
import { useForm } from 'react-hook-form';
import { z } from 'zod';
import { zodResolver } from '@hookform/resolvers/zod';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Plus } from 'lucide-react';
import { budgetApi, categoryApi } from '../api/endpoints';
import { getApiErrorMessage } from '../api/client';
import { BudgetRow } from '../components/BudgetRow';
import { Dialog } from '../components/Dialog';
import { MonthSwitcher } from '../components/MonthSwitcher';
import { Skeleton } from '../components/Skeleton';
import { useToast } from '../components/Toast';
import { getCurrentMonth, paiseToRupeesString, rupeesToPaise } from '../lib/format';
import type { Budget } from '../types/api';

const budgetSchema = z.object({
  categoryId: z.string().min(1, 'Select a category'),
  limit: z
    .string()
    .min(1, 'Limit is required')
    .refine((v) => {
      const n = Number(v);
      return Number.isFinite(n) && n >= 0;
    }, 'Limit must be 0 or greater'),
});

type BudgetFormValues = z.infer<typeof budgetSchema>;

export function BudgetsPage() {
  const queryClient = useQueryClient();
  const { showToast } = useToast();

  const [month, setMonth] = useState(getCurrentMonth);
  const [dialogOpen, setDialogOpen] = useState(false);
  const [editingBudget, setEditingBudget] = useState<Budget | null>(null);

  const budgetsQuery = useQuery({
    queryKey: ['budgets', month],
    queryFn: () => budgetApi.list(month),
  });

  const categoriesQuery = useQuery({
    queryKey: ['categories', 'expense'],
    queryFn: () => categoryApi.list('expense'),
  });

  const upsertMutation = useMutation({
    mutationFn: (payload: { categoryId: string; month: string; limitPaise: number }) =>
      budgetApi.upsert(payload),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ['budgets', month] });
      setDialogOpen(false);
      setEditingBudget(null);
      showToast('Budget saved');
    },
    onError: (err) => showToast(getApiErrorMessage(err, 'Failed to save budget'), 'error'),
  });

  const {
    register,
    handleSubmit,
    reset,
    formState: { errors },
  } = useForm<BudgetFormValues>({
    resolver: zodResolver(budgetSchema),
  });

  useEffect(() => {
    if (!dialogOpen) return;
    if (editingBudget) {
      reset({
        categoryId: editingBudget.categoryId,
        limit: paiseToRupeesString(editingBudget.limitPaise),
      });
    } else {
      const expenseCats = categoriesQuery.data ?? [];
      const budgetedIds = new Set((budgetsQuery.data ?? []).map((b) => b.categoryId));
      const firstUnbudgeted = expenseCats.find((c) => !budgetedIds.has(c.id)) ?? expenseCats[0];
      reset({
        categoryId: firstUnbudgeted?.id ?? '',
        limit: '',
      });
    }
  }, [dialogOpen, editingBudget, categoriesQuery.data, budgetsQuery.data, reset]);

  const handleOpenAdd = () => {
    setEditingBudget(null);
    setDialogOpen(true);
  };

  const handleOpenEdit = (budget: Budget) => {
    setEditingBudget(budget);
    setDialogOpen(true);
  };

  const onSubmit = (values: BudgetFormValues) => {
    upsertMutation.mutate({
      categoryId: values.categoryId,
      month,
      limitPaise: rupeesToPaise(values.limit),
    });
  };

  const budgets = budgetsQuery.data ?? [];

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <h1 className="text-2xl font-semibold tracking-tight">Budgets</h1>
        <div className="flex flex-wrap items-center gap-3">
          <MonthSwitcher month={month} onChange={setMonth} />
          <button
            type="button"
            onClick={handleOpenAdd}
            className="inline-flex items-center gap-2 rounded-lg bg-accent px-3.5 py-2 text-sm font-medium text-accent-fg hover:bg-accent-hover"
          >
            <Plus className="h-4 w-4" />
            <span>Add budget</span>
          </button>
        </div>
      </div>

      {budgetsQuery.isLoading ? (
        <div className="space-y-3">
          <Skeleton className="h-16" />
          <Skeleton className="h-16" />
          <Skeleton className="h-16" />
        </div>
      ) : budgets.length === 0 ? (
        <div className="rounded-lg border border-line bg-surface p-8 text-center text-sm text-ink-muted">
          No budgets for this month.{' '}
          <button
            type="button"
            onClick={handleOpenAdd}
            className="text-income font-medium hover:underline"
          >
            Add your first one.
          </button>
        </div>
      ) : (
        <div className="space-y-3">
          {budgets.map((b) => (
            <BudgetRow key={b.id} budget={b} onEdit={handleOpenEdit} />
          ))}
        </div>
      )}

      <Dialog
        open={dialogOpen}
        onClose={() => {
          setDialogOpen(false);
          setEditingBudget(null);
        }}
        title={editingBudget ? `Edit ${editingBudget.categoryName} budget` : 'Add budget'}
      >
        <form onSubmit={handleSubmit(onSubmit)} className="space-y-4" noValidate>
          <div>
            <label htmlFor="budget-cat" className="block text-xs font-medium text-ink-muted mb-1.5">
              Category
            </label>
            <select
              id="budget-cat"
              disabled={Boolean(editingBudget)}
              {...register('categoryId')}
              className="w-full rounded-lg border border-line bg-surface px-3 py-2 text-sm text-ink disabled:opacity-60"
            >
              <option value="">Select category</option>
              {(categoriesQuery.data ?? []).map((cat) => (
                <option key={cat.id} value={cat.id}>
                  {cat.name}
                </option>
              ))}
            </select>
            {errors.categoryId && (
              <p className="mt-1 text-xs text-danger">{errors.categoryId.message}</p>
            )}
          </div>

          <div>
            <label htmlFor="budget-limit" className="block text-xs font-medium text-ink-muted mb-1.5">
              Monthly limit (INR)
            </label>
            <input
              id="budget-limit"
              type="number"
              step="1"
              min="0"
              placeholder="8000"
              {...register('limit')}
              className="w-full rounded-lg border border-line bg-surface px-3 py-2 text-sm text-ink tabular-nums"
            />
            {errors.limit && <p className="mt-1 text-xs text-danger">{errors.limit.message}</p>}
          </div>

          <div className="flex items-center justify-end gap-3 pt-2">
            <button
              type="button"
              onClick={() => {
                setDialogOpen(false);
                setEditingBudget(null);
              }}
              className="rounded-lg border border-line px-4 py-2 text-sm font-medium text-ink hover:bg-surface-muted"
            >
              Cancel
            </button>
            <button
              type="submit"
              disabled={upsertMutation.isPending}
              className="rounded-lg bg-accent px-4 py-2 text-sm font-medium text-accent-fg hover:bg-accent-hover disabled:opacity-50"
            >
              {upsertMutation.isPending ? 'Saving...' : 'Save budget'}
            </button>
          </div>
        </form>
      </Dialog>
    </div>
  );
}
