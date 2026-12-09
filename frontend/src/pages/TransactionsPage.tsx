import { useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { ArrowDown, ArrowUp, Download, Pencil, Plus, Trash2 } from 'lucide-react';
import { categoryApi, transactionApi, type TransactionFilters } from '../api/endpoints';
import { getApiErrorMessage } from '../api/client';
import { ConfirmDialog } from '../components/ConfirmDialog';
import { Skeleton } from '../components/Skeleton';
import { useToast } from '../components/Toast';
import {
  TransactionFormDialog,
  type TransactionFormPayload,
} from '../components/TransactionFormDialog';
import { formatDateShort, formatINR } from '../lib/format';
import type { CategoryType, Transaction } from '../types/api';

export function TransactionsPage() {
  const queryClient = useQueryClient();
  const { showToast } = useToast();

  const [filters, setFilters] = useState<TransactionFilters>({
    type: '',
    categoryId: '',
    from: '',
    to: '',
    q: '',
    sortBy: 'date',
    sortDir: 'desc',
    page: 1,
    size: 15,
  });

  const [dialogOpen, setDialogOpen] = useState(false);
  const [editingTx, setEditingTx] = useState<Transaction | null>(null);
  const [deletingTx, setDeletingTx] = useState<Transaction | null>(null);
  const [isExporting, setIsExporting] = useState(false);

  const categoriesQuery = useQuery({
    queryKey: ['categories'],
    queryFn: () => categoryApi.list(),
  });

  const txQuery = useQuery({
    queryKey: ['transactions', filters],
    queryFn: () => transactionApi.list(filters),
  });

  const invalidateAll = () => {
    void queryClient.invalidateQueries({ queryKey: ['transactions'] });
    void queryClient.invalidateQueries({ queryKey: ['reports'] });
    void queryClient.invalidateQueries({ queryKey: ['budgets'] });
  };

  const createMutation = useMutation({
    mutationFn: (payload: TransactionFormPayload) => transactionApi.create(payload),
    onSuccess: () => {
      invalidateAll();
      setDialogOpen(false);
      showToast('Transaction added');
    },
    onError: (err) => showToast(getApiErrorMessage(err, 'Failed to add transaction'), 'error'),
  });

  const updateMutation = useMutation({
    mutationFn: ({ id, payload }: { id: string; payload: TransactionFormPayload }) =>
      transactionApi.update(id, payload),
    onSuccess: () => {
      invalidateAll();
      setEditingTx(null);
      setDialogOpen(false);
      showToast('Transaction updated');
    },
    onError: (err) => showToast(getApiErrorMessage(err, 'Failed to update transaction'), 'error'),
  });

  const deleteMutation = useMutation({
    mutationFn: (id: string) => transactionApi.remove(id),
    onSuccess: () => {
      invalidateAll();
      setDeletingTx(null);
      showToast('Transaction deleted');
    },
    onError: (err) => showToast(getApiErrorMessage(err, 'Failed to delete transaction'), 'error'),
  });

  const handleOpenAdd = () => {
    setEditingTx(null);
    setDialogOpen(true);
  };

  const handleOpenEdit = (tx: Transaction) => {
    setEditingTx(tx);
    setDialogOpen(true);
  };

  const handleSubmitDialog = async (payload: TransactionFormPayload) => {
    if (editingTx) {
      await updateMutation.mutateAsync({ id: editingTx.id, payload });
    } else {
      await createMutation.mutateAsync(payload);
    }
  };

  const handleExport = async () => {
    setIsExporting(true);
    try {
      const blob = await transactionApi.exportCsv(filters);
      const url = URL.createObjectURL(blob);
      const a = document.createElement('a');
      a.href = url;
      a.download = 'transactions.csv';
      document.body.appendChild(a);
      a.click();
      a.remove();
      URL.revokeObjectURL(url);
      showToast('CSV exported');
    } catch (err) {
      showToast(getApiErrorMessage(err, 'Export failed'), 'error');
    } finally {
      setIsExporting(false);
    }
  };

  const updateFilter = <K extends keyof TransactionFilters>(key: K, value: TransactionFilters[K]) => {
    setFilters((prev) => ({
      ...prev,
      [key]: value,
      page: key === 'page' ? (value as number) : 1,
    }));
  };

  const toggleSort = (col: 'date' | 'amount') => {
    setFilters((prev) => ({
      ...prev,
      sortBy: col,
      sortDir: prev.sortBy === col && prev.sortDir === 'desc' ? 'asc' : 'desc',
      page: 1,
    }));
  };

  const items = txQuery.data?.items ?? [];
  const totalPages = txQuery.data?.totalPages ?? 0;
  const currentPage = txQuery.data?.page ?? 1;

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <h1 className="text-2xl font-semibold tracking-tight">Transactions</h1>
        <div className="flex items-center gap-3">
          <button
            type="button"
            onClick={handleExport}
            disabled={isExporting}
            className="inline-flex items-center gap-2 rounded-lg border border-line bg-surface px-3.5 py-2 text-sm font-medium text-ink hover:bg-surface-muted disabled:opacity-50"
          >
            <Download className="h-4 w-4" />
            <span>{isExporting ? 'Exporting...' : 'Export CSV'}</span>
          </button>
          <button
            type="button"
            onClick={handleOpenAdd}
            className="inline-flex items-center gap-2 rounded-lg bg-accent px-3.5 py-2 text-sm font-medium text-accent-fg hover:bg-accent-hover"
          >
            <Plus className="h-4 w-4" />
            <span>Add transaction</span>
          </button>
        </div>
      </div>

      {/* Filters row */}
      <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-5 gap-3 rounded-lg border border-line bg-surface p-3">
        <select
          aria-label="Filter by type"
          value={filters.type ?? ''}
          onChange={(e) => updateFilter('type', e.target.value as '' | CategoryType)}
          className="rounded-lg border border-line bg-surface px-3 py-2 text-sm text-ink"
        >
          <option value="">All types</option>
          <option value="expense">Expense</option>
          <option value="income">Income</option>
        </select>

        <select
          aria-label="Filter by category"
          value={filters.categoryId ?? ''}
          onChange={(e) => updateFilter('categoryId', e.target.value)}
          className="rounded-lg border border-line bg-surface px-3 py-2 text-sm text-ink"
        >
          <option value="">All categories</option>
          {(categoriesQuery.data ?? []).map((cat) => (
            <option key={cat.id} value={cat.id}>
              {cat.name}
            </option>
          ))}
        </select>

        <input
          type="date"
          aria-label="From date"
          value={filters.from ?? ''}
          onChange={(e) => updateFilter('from', e.target.value)}
          className="rounded-lg border border-line bg-surface px-3 py-2 text-sm text-ink tabular-nums"
        />

        <input
          type="date"
          aria-label="To date"
          value={filters.to ?? ''}
          onChange={(e) => updateFilter('to', e.target.value)}
          className="rounded-lg border border-line bg-surface px-3 py-2 text-sm text-ink tabular-nums"
        />

        <input
          type="search"
          aria-label="Search notes"
          placeholder="Search notes..."
          value={filters.q ?? ''}
          onChange={(e) => updateFilter('q', e.target.value)}
          className="rounded-lg border border-line bg-surface px-3 py-2 text-sm text-ink"
        />
      </div>

      {/* Table */}
      <div className="rounded-lg border border-line bg-surface overflow-hidden">
        {txQuery.isLoading ? (
          <div className="p-4 space-y-3">
            <Skeleton className="h-10" />
            <Skeleton className="h-10" />
            <Skeleton className="h-10" />
            <Skeleton className="h-10" />
          </div>
        ) : items.length === 0 ? (
          <div className="p-8 text-center text-sm text-ink-muted">
            No transactions yet.{' '}
            <button
              type="button"
              onClick={handleOpenAdd}
              className="text-income font-medium hover:underline"
            >
              Add your first one.
            </button>
          </div>
        ) : (
          <div className="overflow-x-auto">
            <table className="w-full text-sm text-left">
              <thead className="border-b border-line bg-surface-muted/60 text-xs font-medium text-ink-muted">
                <tr>
                  <th
                    className="px-4 py-3"
                    aria-sort={
                      filters.sortBy === 'date'
                        ? filters.sortDir === 'asc'
                          ? 'ascending'
                          : 'descending'
                        : 'none'
                    }
                  >
                    <button
                      type="button"
                      onClick={() => toggleSort('date')}
                      className="inline-flex items-center gap-1 hover:text-ink"
                    >
                      <span>Date</span>
                      {filters.sortBy === 'date' &&
                        (filters.sortDir === 'asc' ? (
                          <ArrowUp className="h-3 w-3" />
                        ) : (
                          <ArrowDown className="h-3 w-3" />
                        ))}
                    </button>
                  </th>
                  <th className="px-4 py-3">Category</th>
                  <th className="px-4 py-3">Note</th>
                  <th
                    className="px-4 py-3 text-right"
                    aria-sort={
                      filters.sortBy === 'amount'
                        ? filters.sortDir === 'asc'
                          ? 'ascending'
                          : 'descending'
                        : 'none'
                    }
                  >
                    <button
                      type="button"
                      onClick={() => toggleSort('amount')}
                      className="inline-flex items-center gap-1 hover:text-ink"
                    >
                      <span>Amount</span>
                      {filters.sortBy === 'amount' &&
                        (filters.sortDir === 'asc' ? (
                          <ArrowUp className="h-3 w-3" />
                        ) : (
                          <ArrowDown className="h-3 w-3" />
                        ))}
                    </button>
                  </th>
                  <th className="px-4 py-3 text-right">Actions</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-line">
                {items.map((tx) => (
                  <tr key={tx.id} className="hover:bg-surface-muted/40">
                    <td className="px-4 py-3 whitespace-nowrap tabular-nums text-ink-muted">
                      {formatDateShort(tx.occurredOn)}
                    </td>
                    <td className="px-4 py-3 whitespace-nowrap text-ink">{tx.categoryName}</td>
                    <td className="px-4 py-3 text-ink max-w-xs truncate">{tx.note || '—'}</td>
                    <td
                      className={`px-4 py-3 whitespace-nowrap text-right font-medium tabular-nums ${
                        tx.type === 'income' ? 'text-income' : 'text-expense'
                      }`}
                    >
                      {tx.type === 'income' ? '+' : '-'}
                      {formatINR(tx.amountPaise)}
                    </td>
                    <td className="px-4 py-3 whitespace-nowrap text-right">
                      <div className="inline-flex items-center gap-1">
                        <button
                          type="button"
                          onClick={() => handleOpenEdit(tx)}
                          aria-label={`Edit transaction ${tx.note || tx.categoryName}`}
                          className="rounded-lg p-1.5 text-ink-muted hover:bg-surface-muted hover:text-ink"
                        >
                          <Pencil className="h-4 w-4" />
                        </button>
                        <button
                          type="button"
                          onClick={() => setDeletingTx(tx)}
                          aria-label={`Delete transaction ${tx.note || tx.categoryName}`}
                          className="rounded-lg p-1.5 text-ink-muted hover:bg-surface-muted hover:text-ink"
                        >
                          <Trash2 className="h-4 w-4" />
                        </button>
                      </div>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </div>

      {/* Pagination */}
      {totalPages > 1 && (
        <div className="flex items-center justify-between text-sm">
          <span className="text-ink-muted tabular-nums">
            Page {currentPage} of {totalPages}
          </span>
          <div className="flex items-center gap-2">
            <button
              type="button"
              disabled={currentPage <= 1}
              onClick={() => updateFilter('page', currentPage - 1)}
              className="rounded-lg border border-line bg-surface px-3 py-1.5 text-sm font-medium text-ink hover:bg-surface-muted disabled:opacity-50"
            >
              Previous
            </button>
            <button
              type="button"
              disabled={currentPage >= totalPages}
              onClick={() => updateFilter('page', currentPage + 1)}
              className="rounded-lg border border-line bg-surface px-3 py-1.5 text-sm font-medium text-ink hover:bg-surface-muted disabled:opacity-50"
            >
              Next
            </button>
          </div>
        </div>
      )}

      <TransactionFormDialog
        open={dialogOpen}
        onClose={() => {
          setDialogOpen(false);
          setEditingTx(null);
        }}
        onSubmit={handleSubmitDialog}
        categories={categoriesQuery.data ?? []}
        initialTransaction={editingTx}
        isSubmitting={createMutation.isPending || updateMutation.isPending}
      />

      <ConfirmDialog
        open={Boolean(deletingTx)}
        onClose={() => setDeletingTx(null)}
        onConfirm={() => deletingTx && deleteMutation.mutate(deletingTx.id)}
        title="Delete transaction?"
        description="This transaction will be permanently removed."
        isLoading={deleteMutation.isPending}
      />
    </div>
  );
}
