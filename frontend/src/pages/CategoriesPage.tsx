import { useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Pencil, Plus, Trash2 } from 'lucide-react';
import { categoryApi } from '../api/endpoints';
import { getApiErrorMessage } from '../api/client';
import { ConfirmDialog } from '../components/ConfirmDialog';
import { Dialog } from '../components/Dialog';
import { Skeleton } from '../components/Skeleton';
import { useToast } from '../components/Toast';
import type { Category, CategoryType } from '../types/api';

export function CategoriesPage() {
  const queryClient = useQueryClient();
  const { showToast } = useToast();

  const [addOpen, setAddOpen] = useState(false);
  const [newName, setNewName] = useState('');
  const [newType, setNewType] = useState<CategoryType>('expense');

  const [renaming, setRenaming] = useState<Category | null>(null);
  const [renameValue, setRenameValue] = useState('');
  const [deleting, setDeleting] = useState<Category | null>(null);

  const categoriesQuery = useQuery({
    queryKey: ['categories'],
    queryFn: () => categoryApi.list(),
  });

  const invalidate = () => {
    void queryClient.invalidateQueries({ queryKey: ['categories'] });
    void queryClient.invalidateQueries({ queryKey: ['transactions'] });
    void queryClient.invalidateQueries({ queryKey: ['budgets'] });
  };

  const createMutation = useMutation({
    mutationFn: () => categoryApi.create({ name: newName.trim(), type: newType }),
    onSuccess: () => {
      invalidate();
      setAddOpen(false);
      setNewName('');
      showToast('Category added');
    },
    onError: (err) => showToast(getApiErrorMessage(err, 'Failed to add category'), 'error'),
  });

  const renameMutation = useMutation({
    mutationFn: () => categoryApi.rename(renaming!.id, renameValue.trim()),
    onSuccess: () => {
      invalidate();
      setRenaming(null);
      showToast('Category renamed');
    },
    onError: (err) => showToast(getApiErrorMessage(err, 'Failed to rename category'), 'error'),
  });

  const deleteMutation = useMutation({
    mutationFn: (id: string) => categoryApi.remove(id),
    onSuccess: () => {
      invalidate();
      setDeleting(null);
      showToast('Category deleted');
    },
    onError: (err) => {
      setDeleting(null);
      showToast(getApiErrorMessage(err, 'Failed to delete category'), 'error');
    },
  });

  const categories = categoriesQuery.data ?? [];

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <h1 className="text-2xl font-semibold tracking-tight">Categories</h1>
        <button
          type="button"
          onClick={() => setAddOpen(true)}
          className="inline-flex items-center gap-2 rounded-lg bg-accent px-3.5 py-2 text-sm font-medium text-accent-fg hover:bg-accent-hover"
        >
          <Plus className="h-4 w-4" />
          <span>Add category</span>
        </button>
      </div>

      {categoriesQuery.isLoading ? (
        <div className="space-y-3">
          <Skeleton className="h-12" />
          <Skeleton className="h-12" />
          <Skeleton className="h-12" />
        </div>
      ) : categories.length === 0 ? (
        <div className="rounded-lg border border-line bg-surface p-8 text-center text-sm text-ink-muted">
          No categories yet.{' '}
          <button
            type="button"
            onClick={() => setAddOpen(true)}
            className="text-income font-medium hover:underline"
          >
            Add your first one.
          </button>
        </div>
      ) : (
        <div className="rounded-lg border border-line bg-surface divide-y divide-line">
          {categories.map((cat) => (
            <div key={cat.id} className="px-4 py-3 flex items-center justify-between gap-4">
              <div className="flex items-center gap-3 min-w-0">
                <span className="text-sm font-medium text-ink truncate">{cat.name}</span>
                <span
                  className={`rounded-lg border border-line px-2 py-0.5 text-xs capitalize ${
                    cat.type === 'income' ? 'text-income' : 'text-ink-muted'
                  }`}
                >
                  {cat.type}
                </span>
              </div>
              <div className="flex items-center gap-1 shrink-0">
                <button
                  type="button"
                  onClick={() => {
                    setRenaming(cat);
                    setRenameValue(cat.name);
                  }}
                  aria-label={`Rename ${cat.name}`}
                  className="rounded-lg p-1.5 text-ink-muted hover:bg-surface-muted hover:text-ink"
                >
                  <Pencil className="h-4 w-4" />
                </button>
                <button
                  type="button"
                  onClick={() => setDeleting(cat)}
                  aria-label={`Delete ${cat.name}`}
                  className="rounded-lg p-1.5 text-ink-muted hover:bg-surface-muted hover:text-ink"
                >
                  <Trash2 className="h-4 w-4" />
                </button>
              </div>
            </div>
          ))}
        </div>
      )}

      <Dialog open={addOpen} onClose={() => setAddOpen(false)} title="Add category">
        <form
          onSubmit={(e) => {
            e.preventDefault();
            if (!newName.trim()) return;
            createMutation.mutate();
          }}
          className="space-y-4"
        >
          <div>
            <label htmlFor="cat-name" className="block text-xs font-medium text-ink-muted mb-1.5">
              Name
            </label>
            <input
              id="cat-name"
              type="text"
              required
              value={newName}
              onChange={(e) => setNewName(e.target.value)}
              className="w-full rounded-lg border border-line bg-surface px-3 py-2 text-sm text-ink"
            />
          </div>
          <div>
            <label htmlFor="cat-type" className="block text-xs font-medium text-ink-muted mb-1.5">
              Type
            </label>
            <select
              id="cat-type"
              value={newType}
              onChange={(e) => setNewType(e.target.value as CategoryType)}
              className="w-full rounded-lg border border-line bg-surface px-3 py-2 text-sm text-ink"
            >
              <option value="expense">Expense</option>
              <option value="income">Income</option>
            </select>
          </div>
          <div className="flex justify-end gap-3 pt-2">
            <button
              type="button"
              onClick={() => setAddOpen(false)}
              className="rounded-lg border border-line px-4 py-2 text-sm font-medium text-ink hover:bg-surface-muted"
            >
              Cancel
            </button>
            <button
              type="submit"
              disabled={createMutation.isPending || !newName.trim()}
              className="rounded-lg bg-accent px-4 py-2 text-sm font-medium text-accent-fg hover:bg-accent-hover disabled:opacity-50"
            >
              {createMutation.isPending ? 'Adding...' : 'Add category'}
            </button>
          </div>
        </form>
      </Dialog>

      <Dialog open={Boolean(renaming)} onClose={() => setRenaming(null)} title="Rename category">
        <form
          onSubmit={(e) => {
            e.preventDefault();
            if (!renameValue.trim() || !renaming) return;
            renameMutation.mutate();
          }}
          className="space-y-4"
        >
          <div>
            <label htmlFor="rename-cat" className="block text-xs font-medium text-ink-muted mb-1.5">
              Name
            </label>
            <input
              id="rename-cat"
              type="text"
              required
              value={renameValue}
              onChange={(e) => setRenameValue(e.target.value)}
              className="w-full rounded-lg border border-line bg-surface px-3 py-2 text-sm text-ink"
            />
          </div>
          <div className="flex justify-end gap-3 pt-2">
            <button
              type="button"
              onClick={() => setRenaming(null)}
              className="rounded-lg border border-line px-4 py-2 text-sm font-medium text-ink hover:bg-surface-muted"
            >
              Cancel
            </button>
            <button
              type="submit"
              disabled={renameMutation.isPending || !renameValue.trim()}
              className="rounded-lg bg-accent px-4 py-2 text-sm font-medium text-accent-fg hover:bg-accent-hover disabled:opacity-50"
            >
              {renameMutation.isPending ? 'Saving...' : 'Save'}
            </button>
          </div>
        </form>
      </Dialog>

      <ConfirmDialog
        open={Boolean(deleting)}
        onClose={() => setDeleting(null)}
        onConfirm={() => deleting && deleteMutation.mutate(deleting.id)}
        title="Delete category?"
        description={`Delete "${deleting?.name ?? ''}"? Categories with existing transactions cannot be deleted.`}
        isLoading={deleteMutation.isPending}
      />
    </div>
  );
}
