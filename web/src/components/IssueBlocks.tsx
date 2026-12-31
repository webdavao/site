import type { ReactNode } from 'react';
import {
  type CalloutTone,
  type InlineMark,
  type InlineNode,
  type IssueBlock,
  type IssueDocument,
  isSafeHttpUrl,
  pickKindLabel,
} from '@/lib/blocks';
import { extractDomain } from '@/lib/dates';

function renderMarks(text: string, marks: InlineMark[] | undefined, key: string): ReactNode {
  let node: ReactNode = text;
  if (!marks || marks.length === 0) return node;
  if (marks.includes('code')) {
    node = (
      <code className="px-1.5 py-0.5 rounded-[4px] bg-[var(--secondary)] border border-[var(--border)] text-[0.88em] font-mono">
        {node}
      </code>
    );
  }
  if (marks.includes('italic')) {
    node = <em>{node}</em>;
  }
  if (marks.includes('bold')) {
    node = <strong className="font-semibold">{node}</strong>;
  }
  return <span key={key}>{node}</span>;
}

function renderInlineNodes(nodes: InlineNode[] | undefined, keyPrefix: string): ReactNode {
  if (!nodes || nodes.length === 0) return null;
  return nodes.map((node, idx) => {
    const key = `${keyPrefix}-${idx}`;
    if (node.type === 'text') {
      return renderMarks(node.text, node.marks, key);
    }
    if (node.type === 'link') {
      if (!isSafeHttpUrl(node.href)) {
        return <span key={key}>{renderInlineNodes(node.children, key)}</span>;
      }
      return (
        <a
          key={key}
          href={node.href}
          target="_blank"
          rel="noreferrer"
          className="text-[var(--accent-strong)] underline hover:text-[var(--ink)]"
        >
          {renderInlineNodes(node.children, key)}
        </a>
      );
    }
    return null;
  });
}

function calloutBorderClass(tone: CalloutTone): string {
  switch (tone) {
    case 'tip':
      return 'border-l-[var(--accent-strong)]';
    case 'highlight':
      return 'border-l-[var(--gold)]';
    default:
      return 'border-l-[var(--border)]';
  }
}

export interface IssueBlocksProps {
  document: IssueDocument;
  mediaUrls?: Record<string, string>;
}

export function IssueBlocks({ document, mediaUrls = {} }: IssueBlocksProps) {
  if (!document.blocks || document.blocks.length === 0) {
    return null;
  }

  return (
    <div className="grid gap-4">
      {document.blocks.map((block: IssueBlock) => {
        switch (block.type) {
          case 'paragraph':
            return (
              <p key={block.id} className="m-0 text-[var(--ink-muted)] leading-[1.65]">
                {renderInlineNodes(block.children, block.id)}
              </p>
            );

          case 'heading':
            if (block.level === 3) {
              return (
                <h3 key={block.id} className="text-[1.08rem] font-bold pt-2 m-0">
                  {block.text}
                </h3>
              );
            }
            return (
              <h2 key={block.id} className="text-[1.25rem] font-bold pt-3 m-0">
                {block.text}
              </h2>
            );

          case 'linkCard': {
            const safeUrl = isSafeHttpUrl(block.url) ? block.url : '';
            return (
              <article
                key={block.id}
                className="grid gap-1.5 pb-4 border-b border-[var(--border)] last:border-b-0 last:pb-0"
              >
                <div className="flex flex-wrap items-baseline gap-2">
                  <span className="inline-flex items-center px-2 py-0.5 rounded-[4px] text-[0.72rem] font-semibold bg-[var(--secondary)] text-[var(--accent-strong)] border border-[var(--border)]">
                    {pickKindLabel(block.kind)}
                  </span>
                  {safeUrl ? (
                    <a
                      href={safeUrl}
                      target="_blank"
                      rel="noreferrer"
                      className="font-semibold text-[1.02rem] text-[var(--ink)] hover:text-[var(--accent-strong)]"
                    >
                      {block.title}
                    </a>
                  ) : (
                    <span className="font-semibold text-[1.02rem] text-[var(--ink)]">
                      {block.title}
                    </span>
                  )}
                </div>

                {safeUrl ? (
                  <p className="m-0 text-[0.8rem] text-[var(--ink-muted)]">
                    {extractDomain(safeUrl)}
                  </p>
                ) : null}

                {block.note ? (
                  <p className="text-[0.94rem] text-[var(--ink)] m-0">{block.note}</p>
                ) : null}

                {block.body && block.body.length > 0 ? (
                  <div className="grid gap-2 text-[0.9rem] text-[var(--ink-muted)]">
                    {block.body.map((para, i) => (
                      <p key={`${block.id}-body-${i}`} className="m-0">
                        {renderInlineNodes(para, `${block.id}-body-${i}`)}
                      </p>
                    ))}
                  </div>
                ) : null}
              </article>
            );
          }

          case 'image': {
            const src = mediaUrls[block.mediaFile];
            if (!src) return null;
            return (
              <figure key={block.id} className="m-0 grid gap-2">
                <img
                  src={src}
                  alt={block.alt}
                  loading="lazy"
                  className="h-auto w-full rounded-[0.5rem] border border-[var(--border)]"
                />
                {block.caption ? (
                  <figcaption className="text-[0.82rem] text-[var(--ink-muted)]">
                    {block.caption}
                  </figcaption>
                ) : null}
              </figure>
            );
          }

          case 'callout':
            return (
              <aside
                key={block.id}
                className={`bg-[var(--secondary)] border border-[var(--border)] border-l-[3px] ${calloutBorderClass(block.tone)} rounded-[0.5rem] px-4 py-3 grid gap-1`}
              >
                {block.title ? (
                  <p className="m-0 text-[0.94rem] font-bold text-[var(--ink)]">{block.title}</p>
                ) : null}
                {block.children && block.children.length > 0 ? (
                  <p className="m-0 text-[0.92rem] text-[var(--ink-muted)]">
                    {renderInlineNodes(block.children, block.id)}
                  </p>
                ) : null}
              </aside>
            );

          case 'list': {
            const ListTag = block.ordered ? 'ol' : 'ul';
            return (
              <ListTag
                key={block.id}
                className={`m-0 pl-5 grid gap-1.5 text-[var(--ink-muted)] ${block.ordered ? 'list-decimal' : 'list-disc'}`}
              >
                {block.items.map((item, i) => (
                  <li key={`${block.id}-item-${i}`} className="leading-[1.55]">
                    {renderInlineNodes(item, `${block.id}-item-${i}`)}
                  </li>
                ))}
              </ListTag>
            );
          }

          case 'divider':
            return (
              <hr key={block.id} className="border-0 border-t border-[var(--border)] my-2" />
            );

          default:
            return null;
        }
      })}
    </div>
  );
}
