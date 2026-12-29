import { useMemo } from 'react';
import { generatePipeGrid } from '@/lib/pipes';

interface PipeSidePanelProps {
  seed: number;
  side: 'left' | 'right';
}

export function PipeSidePanel({ seed, side }: PipeSidePanelProps) {
  const grid = useMemo(
    () =>
      generatePipeGrid({
        seed,
        cols: 8,
        rows: 7,
        cellSize: 48,
        noiseScale: 0.72,
        density: 0.48,
        hubFrequency: 0.35,
        goldFrequency: 0.22,
        familyMix: 'all',
      }),
    [seed],
  );

  const gridLines = useMemo(() => {
    const lines: Array<{ x1: number; y1: number; x2: number; y2: number }> = [];
    for (let x = 0; x <= grid.cols; x++) {
      lines.push({ x1: x * grid.cellSize, y1: 0, x2: x * grid.cellSize, y2: grid.height });
    }
    for (let y = 0; y <= grid.rows; y++) {
      lines.push({ x1: 0, y1: y * grid.cellSize, x2: grid.width, y2: y * grid.cellSize });
    }
    return lines;
  }, [grid.cols, grid.rows, grid.cellSize, grid.width, grid.height]);

  return (
    <div
      className={side === 'left' ? 'hero-side hero-side-left' : 'hero-side hero-side-right'}
      aria-hidden="true"
    >
      <svg
        width={grid.width}
        height={grid.height}
        viewBox={`0 0 ${grid.width} ${grid.height}`}
        fill="none"
      >
        {gridLines.map((line, i) => (
          <line
            key={i}
            x1={line.x1}
            y1={line.y1}
            x2={line.x2}
            y2={line.y2}
            stroke="var(--pipe-grid-line)"
            strokeWidth={1}
          />
        ))}
        {grid.cells.map((cell) => {
          if (cell.mask === 0) return null;
          const tx = cell.col * grid.cellSize;
          const ty = cell.row * grid.cellSize;
          return (
            <g key={`${cell.row}-${cell.col}`} transform={`translate(${tx},${ty})`}>
              {cell.paths.map((p, idx) => (
                <path
                  key={idx}
                  d={p.d}
                  stroke={p.stroke === 'gold' ? 'var(--gold-warm)' : 'currentColor'}
                  strokeWidth={grid.strokeWidth}
                  fill="none"
                />
              ))}
              {cell.circles.map((c, idx) => (
                <circle
                  key={idx}
                  cx={c.cx}
                  cy={c.cy}
                  r={c.r}
                  stroke={c.stroke === 'gold' ? 'var(--gold-warm)' : 'currentColor'}
                  strokeWidth={grid.strokeWidth}
                  fill="var(--cover-bg)"
                />
              ))}
            </g>
          );
        })}
      </svg>
    </div>
  );
}
