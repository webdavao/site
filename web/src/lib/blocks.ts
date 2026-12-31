import { pickKindLabel, splitParagraphs } from './format';

export { pickKindLabel };

export type InlineMark = 'bold' | 'italic' | 'code';

export interface InlineTextNode {
  type: 'text';
  text: string;
  marks?: InlineMark[];
}

export interface InlineLinkNode {
  type: 'link';
  href: string;
  children: InlineNode[];
}

export type InlineNode = InlineTextNode | InlineLinkNode;

export type HeadingLevel = 2 | 3;
export type LinkCardKind = 'demo' | 'article' | 'launch' | 'link';
export type CalloutTone = 'note' | 'tip' | 'highlight';

export interface ParagraphBlock {
  id: string;
  type: 'paragraph';
  children: InlineNode[];
}

export interface HeadingBlock {
  id: string;
  type: 'heading';
  level: HeadingLevel;
  text: string;
}

export interface LinkCardBlock {
  id: string;
  type: 'linkCard';
  kind: LinkCardKind;
  title: string;
  url: string;
  note?: string;
  body?: InlineNode[][];
}

export interface ImageBlock {
  id: string;
  type: 'image';
  mediaFile: string;
  alt: string;
  caption?: string;
}

export interface CalloutBlock {
  id: string;
  type: 'callout';
  tone: CalloutTone;
  title?: string;
  children: InlineNode[];
}

export interface ListBlock {
  id: string;
  type: 'list';
  ordered: boolean;
  items: InlineNode[][];
}

export interface DividerBlock {
  id: string;
  type: 'divider';
}

export type IssueBlock =
  | ParagraphBlock
  | HeadingBlock
  | LinkCardBlock
  | ImageBlock
  | CalloutBlock
  | ListBlock
  | DividerBlock;

export interface IssueDocument {
  version: 1;
  blocks: IssueBlock[];
}

export interface LegacyPickLike {
  id?: string;
  kind: string;
  title: string;
  url: string;
  note?: string;
  content?: string;
}

const VALID_KINDS = new Set<LinkCardKind>(['demo', 'article', 'launch', 'link']);

export function isSafeHttpUrl(raw?: string | null): boolean {
  if (!raw) return false;
  const trimmed = raw.trim();
  if (!trimmed || /\s/.test(trimmed)) return false;
  try {
    const parsed = new URL(trimmed);
    return (parsed.protocol === 'https:' || parsed.protocol === 'http:') && parsed.host.length > 0;
  } catch {
    return false;
  }
}

/** Allows absolute http/https URLs and root-relative paths (rejecting protocol-relative // URLs). */
export function isSafeHref(raw?: string | null): boolean {
  if (!raw) return false;
  const trimmed = raw.trim();
  if (!trimmed || /\s/.test(trimmed)) return false;
  if (trimmed.startsWith('/') && !trimmed.startsWith('//')) {
    return true;
  }
  return isSafeHttpUrl(trimmed);
}

export function normalizeIssueDocument(
  doc?: IssueDocument | null,
  legacyIntro?: string,
  legacyPicks?: LegacyPickLike[],
): IssueDocument {
  if (doc && doc.version === 1 && Array.isArray(doc.blocks) && doc.blocks.length > 0) {
    return doc;
  }

  const blocks: IssueBlock[] = [];
  const introParas = splitParagraphs(legacyIntro || '');
  introParas.forEach((para, idx) => {
    blocks.push({
      id: `legacy-intro-${idx + 1}`,
      type: 'paragraph',
      children: [{ type: 'text', text: para }],
    });
  });

  if (legacyPicks && legacyPicks.length > 0) {
    blocks.push({
      id: 'legacy-picks-heading',
      type: 'heading',
      level: 2,
      text: 'From the web',
    });
    legacyPicks.forEach((pick, idx) => {
      const kind: LinkCardKind = VALID_KINDS.has(pick.kind as LinkCardKind)
        ? (pick.kind as LinkCardKind)
        : 'link';
      const bodyParas = splitParagraphs(pick.content || '').map(
        (para): InlineNode[] => [{ type: 'text', text: para }],
      );
      blocks.push({
        id: pick.id ? `legacy-pick-${pick.id}` : `legacy-pick-${idx + 1}`,
        type: 'linkCard',
        kind,
        title: pick.title,
        url: pick.url,
        note: pick.note || undefined,
        body: bodyParas.length > 0 ? bodyParas : undefined,
      });
    });
  }

  return { version: 1, blocks };
}
