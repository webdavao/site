import { useMemo, useState } from 'react';
import { createFileRoute } from '@tanstack/react-router';
import { Download, Shuffle } from 'lucide-react';
import { SecondaryHeader } from '@/components/SiteHeader';
import { SiteFooter } from '@/components/SiteFooter';
import {
  PIPE_PALETTES,
  type TileFamilyMix,
  generatePipeGrid,
  renderPipeSvgString,
} from '@/lib/pipes';
import { pageHead } from '@/lib/seo';

export const Route = createFileRoute('/tools/patterns')({
  head: ({ match }) => pageHead(
    match.context.site.origin,
    '/tools/patterns',
    'Pipe pattern generator · webDavao',
    'Make a webDavao pipe pattern for a poster, cover, or social card. Download it as an SVG or PNG.',
  ),
  component: PatternsToolPage,
});

interface AspectPreset {
  id: string;
  label: string;
  cols: number;
  rows: number;
}

const ASPECT_PRESETS: AspectPreset[] = [
  { id: '1:1', label: '1:1 Event poster', cols: 10, rows: 10 },
  { id: '16:9', label: '16:9 Cover', cols: 16, rows: 9 },
  { id: 'og', label: 'Social card', cols: 19, rows: 10 },
  { id: '3:1', label: '3:1 Banner', cols: 18, rows: 6 },
];

const FAMILY_OPTIONS: Array<{ id: TileFamilyMix; label: string }> = [
  { id: 'all', label: 'All tiles' },
  { id: 'elbows', label: 'Circuit elbows' },
  { id: 'truchet', label: 'Truchet curves' },
  { id: 'hubs', label: 'Hubs + straight' },
];

function PatternsToolPage() {
  const [seed, setSeed] = useState(2026);
  const [aspectId, setAspectId] = useState('1:1');
  const [cols, setCols] = useState(10);
  const [rows, setRows] = useState(10);
  const [cellSize, setCellSize] = useState(64);
  const [noiseScale, setNoiseScale] = useState(0.72);
  const [density, setDensity] = useState(0.5);
  const [hubFrequency, setHubFrequency] = useState(0.35);
  const [goldFrequency, setGoldFrequency] = useState(0.24);
  const [familyMix, setFamilyMix] = useState<TileFamilyMix>('all');
  const [paletteId, setPaletteId] = useState(PIPE_PALETTES[0]!.id);
  const [showGrid, setShowGrid] = useState(true);

  const palette = useMemo(
    () => PIPE_PALETTES.find((p) => p.id === paletteId) ?? PIPE_PALETTES[0]!,
    [paletteId],
  );

  const grid = useMemo(
    () =>
      generatePipeGrid({
        seed,
        cols,
        rows,
        cellSize,
        noiseScale,
        density,
        hubFrequency,
        goldFrequency,
        familyMix,
        showGrid,
      }),
    [seed, cols, rows, cellSize, noiseScale, density, hubFrequency, goldFrequency, familyMix, showGrid],
  );

  const svgString = useMemo(
    () => renderPipeSvgString(grid, palette, { showGrid, includeBackground: true }),
    [grid, palette, showGrid],
  );

  function applyAspect(preset: AspectPreset) {
    setAspectId(preset.id);
    setCols(preset.cols);
    setRows(preset.rows);
  }

  function handleDownloadSvg() {
    const blob = new Blob([svgString], { type: 'image/svg+xml;charset=utf-8' });
    const url = URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = url;
    a.download = `webdavao-pipes-${seed}.svg`;
    a.click();
    URL.revokeObjectURL(url);
  }

  function handleDownloadPng() {
    const scale = 2;
    const canvas = document.createElement('canvas');
    canvas.width = grid.width * scale;
    canvas.height = grid.height * scale;
    const ctx = canvas.getContext('2d');
    if (!ctx) return;

    const svgBlob = new Blob([svgString], { type: 'image/svg+xml;charset=utf-8' });
    const url = URL.createObjectURL(svgBlob);
    const img = new Image();
    img.onload = () => {
      ctx.drawImage(img, 0, 0, canvas.width, canvas.height);
      URL.revokeObjectURL(url);
      canvas.toBlob((pngBlob) => {
        if (!pngBlob) return;
        const pngUrl = URL.createObjectURL(pngBlob);
        const a = document.createElement('a');
        a.href = pngUrl;
        a.download = `webdavao-pipes-${seed}.png`;
        a.click();
        URL.revokeObjectURL(pngUrl);
      }, 'image/png');
    };
    img.src = url;
  }

  return (
    <>
      <SecondaryHeader />

      <main className="max-w-[44rem] mx-auto px-5 sm:px-6 pt-9 pb-14 grid gap-7">
        <header className="grid gap-2">
          <h1 className="text-[clamp(1.65rem,3.5vw,2.15rem)] leading-[1.2] font-bold">
            Pipe pattern generator
          </h1>
          <p className="text-[var(--ink-muted)] max-w-[60ch]">
            Make a pipe pattern for a poster, cover, or social card. Download an SVG or a 2× PNG.
            Use the same seed and settings to make the pattern again.
          </p>
        </header>

        <section className="bg-[var(--surface)] border border-[var(--border)] rounded-[0.85rem] p-4 sm:p-5 grid gap-5">
          <div className="flex flex-wrap items-end gap-3">
            <div className="grid gap-1 flex-1 min-w-[9rem]">
              <label htmlFor="pipe-seed" className="text-[0.82rem] font-semibold text-[var(--ink)]">
                Seed
              </label>
              <input
                id="pipe-seed"
                type="number"
                value={seed}
                onChange={(e) => setSeed(Number(e.target.value) || 0)}
                className="h-[2.4rem] rounded-[0.45rem] border border-[var(--input-border)] bg-[var(--bg)] text-[var(--ink)] px-3 text-[0.9rem] tabular-nums"
              />
            </div>

            <button
              type="button"
              onClick={() => setSeed(Math.floor(Math.random() * 90000) + 1000)}
              className="inline-flex items-center gap-1.5 h-[2.4rem] px-3.5 rounded-[0.45rem] border border-[var(--border)] bg-[var(--secondary)] text-[var(--ink)] font-medium text-[0.875rem] cursor-pointer hover:border-[var(--accent)]"
            >
              <Shuffle size={14} strokeWidth={1.75} aria-hidden="true" />
              Randomize
            </button>
          </div>

          <div className="grid gap-1.5">
            <span className="text-[0.82rem] font-semibold text-[var(--ink)]">Aspect preset</span>
            <div className="flex flex-wrap gap-2">
              {ASPECT_PRESETS.map((preset) => (
                <button
                  key={preset.id}
                  type="button"
                  onClick={() => applyAspect(preset)}
                  className={
                    aspectId === preset.id
                      ? 'h-[2.1rem] px-3 rounded-[0.45rem] border border-[var(--accent-strong)] bg-[var(--secondary)] text-[var(--ink)] font-semibold text-[0.82rem] cursor-pointer'
                      : 'h-[2.1rem] px-3 rounded-[0.45rem] border border-[var(--border)] bg-[var(--bg)] text-[var(--ink-muted)] font-medium text-[0.82rem] cursor-pointer hover:text-[var(--ink)]'
                  }
                >
                  {preset.label}
                </button>
              ))}
            </div>
          </div>

          <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
            <div className="grid gap-1">
              <label htmlFor="pipe-cols" className="text-[0.82rem] font-semibold text-[var(--ink)]">
                Columns ({cols})
              </label>
              <input
                id="pipe-cols"
                type="range"
                min={4}
                max={24}
                value={cols}
                onChange={(e) => setCols(Number(e.target.value))}
              />
            </div>
            <div className="grid gap-1">
              <label htmlFor="pipe-rows" className="text-[0.82rem] font-semibold text-[var(--ink)]">
                Rows ({rows})
              </label>
              <input
                id="pipe-rows"
                type="range"
                min={4}
                max={24}
                value={rows}
                onChange={(e) => setRows(Number(e.target.value))}
              />
            </div>
            <div className="grid gap-1">
              <label htmlFor="pipe-cell" className="text-[0.82rem] font-semibold text-[var(--ink)]">
                Cell size ({cellSize}px)
              </label>
              <input
                id="pipe-cell"
                type="range"
                min={36}
                max={120}
                step={4}
                value={cellSize}
                onChange={(e) => setCellSize(Number(e.target.value))}
              />
            </div>
            <div className="grid gap-1">
              <label htmlFor="pipe-noise" className="text-[0.82rem] font-semibold text-[var(--ink)]">
                Noise scale ({noiseScale.toFixed(2)})
              </label>
              <input
                id="pipe-noise"
                type="range"
                min={0.2}
                max={2}
                step={0.05}
                value={noiseScale}
                onChange={(e) => setNoiseScale(Number(e.target.value))}
              />
            </div>
            <div className="grid gap-1">
              <label htmlFor="pipe-density" className="text-[0.82rem] font-semibold text-[var(--ink)]">
                Pipe density ({Math.round(density * 100)}%)
              </label>
              <input
                id="pipe-density"
                type="range"
                min={0.15}
                max={0.85}
                step={0.02}
                value={density}
                onChange={(e) => setDensity(Number(e.target.value))}
              />
            </div>
            <div className="grid gap-1">
              <label htmlFor="pipe-hubs" className="text-[0.82rem] font-semibold text-[var(--ink)]">
                Hub frequency ({Math.round(hubFrequency * 100)}%)
              </label>
              <input
                id="pipe-hubs"
                type="range"
                min={0}
                max={1}
                step={0.05}
                value={hubFrequency}
                onChange={(e) => setHubFrequency(Number(e.target.value))}
              />
            </div>
            <div className="grid gap-1">
              <label htmlFor="pipe-gold" className="text-[0.82rem] font-semibold text-[var(--ink)]">
                Gold hub accent ({Math.round(goldFrequency * 100)}%)
              </label>
              <input
                id="pipe-gold"
                type="range"
                min={0}
                max={1}
                step={0.05}
                value={goldFrequency}
                onChange={(e) => setGoldFrequency(Number(e.target.value))}
              />
            </div>
            <div className="flex items-center gap-2 pt-4">
              <input
                id="pipe-grid"
                type="checkbox"
                checked={showGrid}
                onChange={(e) => setShowGrid(e.target.checked)}
                className="w-4 h-4"
              />
              <label htmlFor="pipe-grid" className="text-[0.875rem] font-medium text-[var(--ink)]">
                Show grid
              </label>
            </div>
          </div>

          <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
            <div className="grid gap-1.5">
              <span className="text-[0.82rem] font-semibold text-[var(--ink)]">Tile family mix</span>
              <div className="flex flex-wrap gap-1.5">
                {FAMILY_OPTIONS.map((opt) => (
                  <button
                    key={opt.id}
                    type="button"
                    onClick={() => setFamilyMix(opt.id)}
                    className={
                      familyMix === opt.id
                        ? 'h-[2rem] px-2.5 rounded-[0.4rem] border border-[var(--accent-strong)] bg-[var(--secondary)] text-[var(--ink)] font-semibold text-[0.8rem] cursor-pointer'
                        : 'h-[2rem] px-2.5 rounded-[0.4rem] border border-[var(--border)] bg-[var(--bg)] text-[var(--ink-muted)] font-medium text-[0.8rem] cursor-pointer hover:text-[var(--ink)]'
                    }
                  >
                    {opt.label}
                  </button>
                ))}
              </div>
            </div>

            <div className="grid gap-1.5">
              <span className="text-[0.82rem] font-semibold text-[var(--ink)]">Palette</span>
              <div className="flex flex-wrap gap-1.5">
                {PIPE_PALETTES.map((pal) => (
                  <button
                    key={pal.id}
                    type="button"
                    onClick={() => setPaletteId(pal.id)}
                    className={
                      paletteId === pal.id
                        ? 'inline-flex items-center gap-1.5 h-[2rem] px-2.5 rounded-[0.4rem] border border-[var(--accent-strong)] bg-[var(--secondary)] text-[var(--ink)] font-semibold text-[0.8rem] cursor-pointer'
                        : 'inline-flex items-center gap-1.5 h-[2rem] px-2.5 rounded-[0.4rem] border border-[var(--border)] bg-[var(--bg)] text-[var(--ink-muted)] font-medium text-[0.8rem] cursor-pointer hover:text-[var(--ink)]'
                    }
                  >
                    <span
                      className="w-3 h-3 rounded-full border border-[var(--border)]"
                      style={{ backgroundColor: pal.bg }}
                      aria-hidden="true"
                    />
                    {pal.name}
                  </button>
                ))}
              </div>
            </div>
          </div>
        </section>

        <section className="grid gap-3">
          <div className="flex flex-wrap items-center justify-between gap-3">
            <span className="text-[0.84rem] text-[var(--ink-muted)] tabular-nums">
              {grid.width} × {grid.height}px ({cols} × {rows} tiles)
            </span>
            <div className="flex flex-wrap gap-2.5">
              <button
                type="button"
                onClick={handleDownloadSvg}
                className="inline-flex items-center gap-1.5 h-[2.4rem] px-3.5 rounded-[0.45rem] border border-[var(--border)] bg-[var(--surface)] text-[var(--ink)] font-semibold text-[0.85rem] cursor-pointer hover:border-[var(--accent)]"
              >
                <Download size={14} strokeWidth={1.75} aria-hidden="true" />
                Download SVG
              </button>
              <button
                type="button"
                onClick={handleDownloadPng}
                className="inline-flex items-center gap-1.5 h-[2.4rem] px-3.5 rounded-[0.45rem] bg-[var(--gold)] text-[var(--gold-ink)] border border-[rgba(22,50,29,0.14)] font-semibold text-[0.85rem] cursor-pointer hover:brightness-95"
              >
                <Download size={14} strokeWidth={1.75} aria-hidden="true" />
                Download PNG (2×)
              </button>
            </div>
          </div>

          <div
            className="border border-[var(--border)] rounded-[0.75rem] overflow-hidden flex items-center justify-center"
            style={{ backgroundColor: palette.bg }}
          >
            <div
              className="w-full [&>svg]:w-full [&>svg]:h-auto [&>svg]:block"
              dangerouslySetInnerHTML={{ __html: svgString }}
            />
          </div>
        </section>
      </main>

      <SiteFooter />
    </>
  );
}
