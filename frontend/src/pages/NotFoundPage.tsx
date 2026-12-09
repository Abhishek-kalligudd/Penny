import { Link } from 'react-router-dom';

export function NotFoundPage() {
  return (
    <div className="min-h-[60vh] flex items-center justify-center p-6">
      <div className="text-center space-y-3">
        <p className="text-sm font-medium text-ink-muted tabular-nums">404</p>
        <h1 className="text-xl font-semibold">Page not found</h1>
        <p className="text-sm text-ink-muted">The page you requested does not exist.</p>
        <div className="pt-2">
          <Link
            to="/"
            className="inline-block rounded-lg bg-accent px-4 py-2 text-sm font-medium text-accent-fg hover:bg-accent-hover"
          >
            Back to dashboard
          </Link>
        </div>
      </div>
    </div>
  );
}
