import { Link } from '@tanstack/react-router';
import { Moon, Sun } from 'lucide-react';
import { useTheme } from '@/lib/theme';

interface SiteHeaderProps {
  /** Inside the homepage unified hero band, borders use --hero-border and background is inherited. */
  inHero?: boolean;
}

export function SiteNavBar({ inHero = false }: SiteHeaderProps) {
  const { theme, toggle } = useTheme();

  return (
    <header
      className={
        inHero
          ? 'flex flex-wrap items-center justify-between gap-2 pb-3.5 border-b border-[var(--hero-border)] sm:gap-4'
          : 'flex flex-wrap items-center justify-between gap-2 py-4 border-b border-[var(--border)] sm:gap-4'
      }
    >
      <Link
        to="/"
        aria-label="webDavao home"
        className="inline-flex items-center no-underline shrink-0"
      >
        <img
          src="/brand/webdavao.svg"
          alt="webDavao"
          className="block h-7 w-auto sm:h-8"
        />
      </Link>

      <div className="flex items-center gap-2 sm:gap-5">
        <nav className="flex items-center gap-2 sm:gap-5 text-[0.9375rem]" aria-label="Primary">
          <Link
            to="/newsletter"
            className="text-[var(--ink)] no-underline font-medium hover:text-[var(--accent)] [&.active]:text-[var(--accent-strong)] [&.active]:underline"
          >
            Newsletter
          </Link>
          <Link
            to="/events"
            className="text-[var(--ink)] no-underline font-medium hover:text-[var(--accent)] [&.active]:text-[var(--accent-strong)] [&.active]:underline"
          >
            Events
          </Link>
          <Link
            to="/submit"
            className="text-[var(--ink)] no-underline font-medium hover:text-[var(--accent)] [&.active]:text-[var(--accent-strong)] [&.active]:underline"
          >
            Submit
          </Link>
        </nav>

        <button
          type="button"
          onClick={toggle}
          aria-label={theme === 'dark' ? 'Switch to light mode' : 'Switch to dark mode'}
          title="Toggle light/dark mode"
          className="inline-flex items-center justify-center w-8 h-8 rounded-[0.45rem] border border-[var(--border)] bg-[var(--surface)] text-[var(--ink-muted)] hover:text-[var(--ink)] cursor-pointer transition-colors"
        >
          {theme === 'dark' ? <Sun size={15} strokeWidth={1.75} /> : <Moon size={15} strokeWidth={1.75} />}
        </button>
      </div>
    </header>
  );
}

export function SecondaryHeader() {
  return (
    <div className="max-w-[44rem] mx-auto px-5 sm:px-6">
      <SiteNavBar />
    </div>
  );
}
