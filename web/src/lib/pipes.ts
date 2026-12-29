export type TileFamilyMix = 'all' | 'elbows' | 'truchet' | 'hubs';

export type PipeTileKind =
  | 'empty'
  | 'truchet-arc'
  | 'truchet-dual'
  | 'truchet-cross'
  | 'truchet-tee'
  | 'elbow-single'
  | 'elbow-dual'
  | 'elbow-tee'
  | 'straight'
  | 'hub-cap'
  | 'hub-straight'
  | 'hub-elbow'
  | 'hub-tee'
  | 'hub-cross';

export interface PipePalette {
  id: string;
  name: string;
  bg: string;
  pipe: string;
  gold: string;
  grid: string;
}

export const PIPE_PALETTES: PipePalette[] = [
  {
    id: 'cover-mint',
    name: 'Cover Mint',
    bg: '#F0FFEF',
    pipe: '#44955B',
    gold: '#D99A26',
    grid: 'rgba(22, 50, 29, 0.08)',
  },
  {
    id: 'deep-pine',
    name: 'Deep Pine',
    bg: '#112418',
    pipe: '#58B473',
    gold: '#F9C75C',
    grid: 'rgba(236, 250, 238, 0.07)',
  },
  {
    id: 'warm-paper',
    name: 'Warm Paper',
    bg: '#FBFFF8',
    pipe: '#2E6F42',
    gold: '#F2B059',
    grid: 'rgba(22, 50, 29, 0.07)',
  },
  {
    id: 'gold-accent',
    name: 'Gold Accent',
    bg: '#16321D',
    pipe: '#F9C75C',
    gold: '#6CC484',
    grid: 'rgba(249, 199, 92, 0.12)',
  },
];

export interface PipeGeneratorOptions {
  seed: number;
  cols: number;
  rows: number;
  cellSize?: number;
  noiseScale?: number;
  density?: number;
  hubFrequency?: number;
  goldFrequency?: number;
  familyMix?: TileFamilyMix;
  showGrid?: boolean;
}

export interface PipePathSpec {
  d: string;
  stroke: 'pipe' | 'gold';
}

export interface PipeCircleSpec {
  cx: number;
  cy: number;
  r: number;
  stroke: 'pipe' | 'gold';
  fillBg: boolean;
}

export interface PipeCell {
  row: number;
  col: number;
  /** Bitmask: 1=N, 2=E, 4=S, 8=W */
  mask: number;
  kind: PipeTileKind;
  isHub: boolean;
  isGold: boolean;
  paths: PipePathSpec[];
  circles: PipeCircleSpec[];
}

export interface PipeGrid {
  cols: number;
  rows: number;
  cellSize: number;
  strokeWidth: number;
  width: number;
  height: number;
  /** Horizontal edges: rows x (cols + 1) */
  hEdges: boolean[][];
  /** Vertical edges: (rows + 1) x cols */
  vEdges: boolean[][];
  cells: PipeCell[];
}

function mulberry32(seed: number): () => number {
  let state = seed >>> 0;
  return () => {
    state = (state + 0x6d2b79f5) | 0;
    let t = Math.imul(state ^ (state >>> 15), 1 | state);
    t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t;
    return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
  };
}

function hash2D(ix: number, iy: number, seed: number): number {
  let h = (ix * 374761393 + iy * 668265263 + seed * 1442695041) | 0;
  h = Math.imul(h ^ (h >>> 13), 1274126177);
  return ((h ^ (h >>> 16)) >>> 0) / 4294967296;
}

function smoothstep(t: number): number {
  return t * t * (3 - 2 * t);
}

/** Deterministic 2D value noise in [0, 1]. */
export function valueNoise2D(x: number, y: number, seed: number): number {
  const x0 = Math.floor(x);
  const y0 = Math.floor(y);
  const fx = smoothstep(x - x0);
  const fy = smoothstep(y - y0);

  const n00 = hash2D(x0, y0, seed);
  const n10 = hash2D(x0 + 1, y0, seed);
  const n01 = hash2D(x0, y0 + 1, seed);
  const n11 = hash2D(x0 + 1, y0 + 1, seed);

  const nx0 = n00 + (n10 - n00) * fx;
  const nx1 = n01 + (n11 - n01) * fx;
  return nx0 + (nx1 - nx0) * fy;
}

function buildElbowPath(
  from: 'N' | 'E' | 'S' | 'W',
  to: 'N' | 'E' | 'S' | 'W',
  size: number,
  radius: number,
): string {
  const mid = size / 2;
  const r = Math.min(radius, mid * 0.85);
  const pts: Record<'N' | 'E' | 'S' | 'W', [number, number]> = {
    N: [mid, 0],
    E: [size, mid],
    S: [mid, size],
    W: [0, mid],
  };
  const approach: Record<'N' | 'E' | 'S' | 'W', [number, number]> = {
    N: [mid, mid - r],
    E: [mid + r, mid],
    S: [mid, mid + r],
    W: [mid - r, mid],
  };
  const [sx, sy] = pts[from];
  const [ax, ay] = approach[from];
  const [bx, by] = approach[to];
  const [ex, ey] = pts[to];

  // Cross product determines sweep flag for rounded circuit fillet
  const v1x = mid - ax;
  const v1y = mid - ay;
  const v2x = bx - mid;
  const v2y = by - mid;
  const sweep = v1x * v2y - v1y * v2x > 0 ? 1 : 0;

  return `M${sx} ${sy} L${ax} ${ay} A${r} ${r} 0 0 ${sweep} ${bx} ${by} L${ex} ${ey}`;
}

function buildTruchetArc(
  from: 'N' | 'E' | 'S' | 'W',
  to: 'N' | 'E' | 'S' | 'W',
  size: number,
): string {
  const mid = size / 2;
  const pts: Record<'N' | 'E' | 'S' | 'W', [number, number]> = {
    N: [mid, 0],
    E: [size, mid],
    S: [mid, size],
    W: [0, mid],
  };
  const [sx, sy] = pts[from];
  const [ex, ey] = pts[to];

  const v1x = mid - sx;
  const v1y = mid - sy;
  const v2x = ex - mid;
  const v2y = ey - mid;
  const sweep = v1x * v2y - v1y * v2x > 0 ? 1 : 0;

  return `M${sx} ${sy} A${mid} ${mid} 0 0 ${sweep} ${ex} ${ey}`;
}

function resolveCellGeometry(
  mask: number,
  size: number,
  rand: () => number,
  hubFrequency: number,
  goldFrequency: number,
  familyMix: TileFamilyMix,
): {
  kind: PipeTileKind;
  isHub: boolean;
  isGold: boolean;
  paths: PipePathSpec[];
  circles: PipeCircleSpec[];
} {
  if (mask === 0) {
    return { kind: 'empty', isHub: false, isGold: false, paths: [], circles: [] };
  }

  const mid = size / 2;
  const ringR = size * 0.154;
  const elbowR = size * 0.2;

  const isCap = mask === 1 || mask === 2 || mask === 4 || mask === 8;
  const isStraight = mask === 5 || mask === 10;
  const isCorner = mask === 3 || mask === 6 || mask === 9 || mask === 12;
  const isTee = mask === 7 || mask === 11 || mask === 13 || mask === 14;
  const isCross = mask === 15;

  let isHub = false;
  if (isCap) {
    isHub = true;
  } else if (familyMix === 'hubs') {
    isHub = isCross || isTee || (isCorner && rand() < 0.55) || (isStraight && rand() < 0.45);
  } else if (familyMix === 'elbows' || familyMix === 'truchet') {
    isHub = isCross && rand() < hubFrequency * 0.5;
  } else {
    isHub =
      (isCross && rand() < Math.max(0.4, hubFrequency)) ||
      (isTee && rand() < hubFrequency * 0.75) ||
      (isCorner && rand() < hubFrequency * 0.35) ||
      (isStraight && rand() < hubFrequency * 0.3);
  }

  const isGold = isHub && rand() < goldFrequency;
  const paths: PipePathSpec[] = [];
  const circles: PipeCircleSpec[] = [];

  if (isHub) {
    const gap = ringR;
    if (mask & 1) paths.push({ d: `M${mid} 0 V${mid - gap}`, stroke: 'pipe' });
    if (mask & 2) paths.push({ d: `M${mid + gap} ${mid} H${size}`, stroke: 'pipe' });
    if (mask & 4) paths.push({ d: `M${mid} ${mid + gap} V${size}`, stroke: 'pipe' });
    if (mask & 8) paths.push({ d: `M0 ${mid} H${mid - gap}`, stroke: 'pipe' });
    circles.push({
      cx: mid,
      cy: mid,
      r: ringR,
      stroke: isGold ? 'gold' : 'pipe',
      fillBg: true,
    });

    const kind: PipeTileKind = isCap
      ? 'hub-cap'
      : isStraight
        ? 'hub-straight'
        : isCorner
          ? 'hub-elbow'
          : isTee
            ? 'hub-tee'
            : 'hub-cross';

    return { kind, isHub: true, isGold, paths, circles };
  }

  if (isStraight) {
    if (mask === 10) paths.push({ d: `M0 ${mid} H${size}`, stroke: 'pipe' });
    else paths.push({ d: `M${mid} 0 V${size}`, stroke: 'pipe' });
    return { kind: 'straight', isHub: false, isGold: false, paths, circles };
  }

  const useElbow =
    familyMix === 'elbows' ||
    (familyMix !== 'truchet' && rand() < 0.48);

  if (isCorner) {
    const pairs: Record<number, ['N' | 'E' | 'S' | 'W', 'N' | 'E' | 'S' | 'W']> = {
      3: ['N', 'E'],
      6: ['E', 'S'],
      9: ['W', 'N'],
      12: ['W', 'S'],
    };
    const pair = pairs[mask]!;
    paths.push({
      d: useElbow
        ? buildElbowPath(pair[0], pair[1], size, elbowR)
        : buildTruchetArc(pair[0], pair[1], size),
      stroke: 'pipe',
    });
    return {
      kind: useElbow ? 'elbow-single' : 'truchet-arc',
      isHub: false,
      isGold: false,
      paths,
      circles,
    };
  }

  if (isTee) {
    if (mask === 7) {
      // N, E, S
      paths.push({ d: `M${mid} 0 V${size}`, stroke: 'pipe' });
      paths.push({
        d: useElbow ? buildElbowPath('N', 'E', size, elbowR) : buildTruchetArc('N', 'E', size),
        stroke: 'pipe',
      });
      paths.push({
        d: useElbow ? buildElbowPath('E', 'S', size, elbowR) : buildTruchetArc('E', 'S', size),
        stroke: 'pipe',
      });
    } else if (mask === 11) {
      // N, E, W
      paths.push({ d: `M0 ${mid} H${size}`, stroke: 'pipe' });
      paths.push({
        d: useElbow ? buildElbowPath('W', 'N', size, elbowR) : buildTruchetArc('W', 'N', size),
        stroke: 'pipe',
      });
      paths.push({
        d: useElbow ? buildElbowPath('N', 'E', size, elbowR) : buildTruchetArc('N', 'E', size),
        stroke: 'pipe',
      });
    } else if (mask === 13) {
      // N, S, W
      paths.push({ d: `M${mid} 0 V${size}`, stroke: 'pipe' });
      paths.push({
        d: useElbow ? buildElbowPath('W', 'N', size, elbowR) : buildTruchetArc('W', 'N', size),
        stroke: 'pipe',
      });
      paths.push({
        d: useElbow ? buildElbowPath('W', 'S', size, elbowR) : buildTruchetArc('W', 'S', size),
        stroke: 'pipe',
      });
    } else {
      // 14: E, S, W
      paths.push({ d: `M0 ${mid} H${size}`, stroke: 'pipe' });
      paths.push({
        d: useElbow ? buildElbowPath('W', 'S', size, elbowR) : buildTruchetArc('W', 'S', size),
        stroke: 'pipe',
      });
      paths.push({
        d: useElbow ? buildElbowPath('E', 'S', size, elbowR) : buildTruchetArc('E', 'S', size),
        stroke: 'pipe',
      });
    }
    return {
      kind: useElbow ? 'elbow-tee' : 'truchet-tee',
      isHub: false,
      isGold: false,
      paths,
      circles,
    };
  }

  // 4-way cross (mask === 15)
  const flipDiag = rand() < 0.5;
  if (useElbow) {
    if (flipDiag) {
      paths.push({ d: buildElbowPath('W', 'S', size, elbowR), stroke: 'pipe' });
      paths.push({ d: buildElbowPath('N', 'E', size, elbowR), stroke: 'pipe' });
    } else {
      paths.push({ d: buildElbowPath('W', 'N', size, elbowR), stroke: 'pipe' });
      paths.push({ d: buildElbowPath('E', 'S', size, elbowR), stroke: 'pipe' });
    }
    return { kind: 'elbow-dual', isHub: false, isGold: false, paths, circles };
  }

  if (rand() < 0.55) {
    if (flipDiag) {
      paths.push({ d: buildTruchetArc('W', 'S', size), stroke: 'pipe' });
      paths.push({ d: buildTruchetArc('N', 'E', size), stroke: 'pipe' });
    } else {
      paths.push({ d: buildTruchetArc('W', 'N', size), stroke: 'pipe' });
      paths.push({ d: buildTruchetArc('E', 'S', size), stroke: 'pipe' });
    }
    return { kind: 'truchet-dual', isHub: false, isGold: false, paths, circles };
  }

  // Full 4-way rounded cross (clip2)
  paths.push({ d: buildTruchetArc('W', 'N', size), stroke: 'pipe' });
  paths.push({ d: buildTruchetArc('N', 'E', size), stroke: 'pipe' });
  paths.push({ d: buildTruchetArc('E', 'S', size), stroke: 'pipe' });
  paths.push({ d: buildTruchetArc('W', 'S', size), stroke: 'pipe' });
  return { kind: 'truchet-cross', isHub: false, isGold: false, paths, circles };
}

export function generatePipeGrid(options: PipeGeneratorOptions): PipeGrid {
  const {
    seed,
    cols,
    rows,
    cellSize = 48,
    noiseScale = 0.7,
    density = 0.48,
    hubFrequency = 0.35,
    goldFrequency = 0.22,
    familyMix = 'all',
  } = options;

  const rand = mulberry32(seed);
  const strokeWidth = Number((cellSize * 0.114).toFixed(2));
  const threshold = 1 - Math.min(0.95, Math.max(0.05, density));

  const hEdges: boolean[][] = [];
  for (let r = 0; r < rows; r++) {
    const rowEdges: boolean[] = [];
    for (let c = 0; c <= cols; c++) {
      const n = valueNoise2D(c * noiseScale, r * noiseScale, seed);
      const jitter = (rand() - 0.5) * 0.28;
      rowEdges.push(n + jitter > threshold);
    }
    hEdges.push(rowEdges);
  }

  const vEdges: boolean[][] = [];
  for (let r = 0; r <= rows; r++) {
    const rowEdges: boolean[] = [];
    for (let c = 0; c < cols; c++) {
      const n = valueNoise2D((c + 17.3) * noiseScale, (r + 31.7) * noiseScale, seed + 101);
      const jitter = (rand() - 0.5) * 0.28;
      rowEdges.push(n + jitter > threshold);
    }
    vEdges.push(rowEdges);
  }

  const cells: PipeCell[] = [];
  for (let r = 0; r < rows; r++) {
    for (let c = 0; c < cols; c++) {
      let mask = 0;
      if (vEdges[r]?.[c]) mask |= 1; // N
      if (hEdges[r]?.[c + 1]) mask |= 2; // E
      if (vEdges[r + 1]?.[c]) mask |= 4; // S
      if (hEdges[r]?.[c]) mask |= 8; // W

      const geom = resolveCellGeometry(
        mask,
        cellSize,
        rand,
        hubFrequency,
        goldFrequency,
        familyMix,
      );

      cells.push({
        row: r,
        col: c,
        mask,
        ...geom,
      });
    }
  }

  return {
    cols,
    rows,
    cellSize,
    strokeWidth,
    width: cols * cellSize,
    height: rows * cellSize,
    hEdges,
    vEdges,
    cells,
  };
}

export function renderPipeSvgString(
  grid: PipeGrid,
  palette: PipePalette,
  options: { showGrid?: boolean; includeBackground?: boolean } = {},
): string {
  const { showGrid = true, includeBackground = true } = options;
  const parts: string[] = [];
  parts.push(
    `<svg xmlns="http://www.w3.org/2000/svg" width="${grid.width}" height="${grid.height}" viewBox="0 0 ${grid.width} ${grid.height}" fill="none">`,
  );

  if (includeBackground) {
    parts.push(`<rect width="${grid.width}" height="${grid.height}" fill="${palette.bg}" />`);
  }

  if (showGrid) {
    for (let x = 0; x <= grid.cols; x++) {
      const px = x * grid.cellSize;
      parts.push(
        `<line x1="${px}" y1="0" x2="${px}" y2="${grid.height}" stroke="${palette.grid}" stroke-width="1" />`,
      );
    }
    for (let y = 0; y <= grid.rows; y++) {
      const py = y * grid.cellSize;
      parts.push(
        `<line x1="0" y1="${py}" x2="${grid.width}" y2="${py}" stroke="${palette.grid}" stroke-width="1" />`,
      );
    }
  }

  for (const cell of grid.cells) {
    if (cell.mask === 0) continue;
    const tx = cell.col * grid.cellSize;
    const ty = cell.row * grid.cellSize;
    parts.push(`<g transform="translate(${tx},${ty})">`);
    for (const p of cell.paths) {
      const stroke = p.stroke === 'gold' ? palette.gold : palette.pipe;
      parts.push(
        `<path d="${p.d}" stroke="${stroke}" stroke-width="${grid.strokeWidth}" stroke-linecap="butt" fill="none" />`,
      );
    }
    for (const c of cell.circles) {
      const stroke = c.stroke === 'gold' ? palette.gold : palette.pipe;
      const fill = c.fillBg ? palette.bg : 'none';
      parts.push(
        `<circle cx="${c.cx}" cy="${c.cy}" r="${c.r}" stroke="${stroke}" stroke-width="${grid.strokeWidth}" fill="${fill}" />`,
      );
    }
    parts.push('</g>');
  }

  parts.push('</svg>');
  return parts.join('\n');
}
