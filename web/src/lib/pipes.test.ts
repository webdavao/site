import { describe, expect, it } from 'vitest';
import {
  PIPE_PALETTES,
  generatePipeGrid,
  renderPipeSvgString,
} from './pipes';

describe('pipes generator', () => {
  it('is deterministic for a given seed and options', () => {
    const a = generatePipeGrid({ seed: 2026, cols: 8, rows: 7, cellSize: 48 });
    const b = generatePipeGrid({ seed: 2026, cols: 8, rows: 7, cellSize: 48 });
    expect(a).toEqual(b);

    const c = generatePipeGrid({ seed: 8000, cols: 8, rows: 7, cellSize: 48 });
    expect(c.cells).not.toEqual(a.cells);
  });

  it('maintains port-connectivity invariants across all adjacent cells', () => {
    const grid = generatePipeGrid({
      seed: 4242,
      cols: 10,
      rows: 8,
      cellSize: 48,
      density: 0.55,
    });

    const at = (r: number, c: number) => grid.cells[r * grid.cols + c]!;

    for (let r = 0; r < grid.rows; r++) {
      for (let c = 0; c < grid.cols; c++) {
        const cell = at(r, c);
        if (c + 1 < grid.cols) {
          const right = at(r, c + 1);
          const hasEast = Boolean(cell.mask & 2);
          const rightHasWest = Boolean(right.mask & 8);
          expect(hasEast).toBe(rightHasWest);
        }
        if (r + 1 < grid.rows) {
          const bottom = at(r + 1, c);
          const hasSouth = Boolean(cell.mask & 4);
          const bottomHasNorth = Boolean(bottom.mask & 1);
          expect(hasSouth).toBe(bottomHasNorth);
        }
      }
    }
  });

  it('renders a valid standalone SVG string with dimensions and palette colors', () => {
    const grid = generatePipeGrid({ seed: 2026, cols: 6, rows: 6, cellSize: 48 });
    const palette = PIPE_PALETTES[0]!;
    const svg = renderPipeSvgString(grid, palette, { showGrid: true, includeBackground: true });

    expect(svg.startsWith('<svg ')).toBe(true);
    expect(svg.endsWith('</svg>')).toBe(true);
    expect(svg).toContain('width="288" height="288"');
    expect(svg).toContain(`fill="${palette.bg}"`);
    expect(svg).toContain(`stroke="${palette.pipe}"`);
  });
});
