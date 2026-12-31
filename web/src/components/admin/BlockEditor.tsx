import { useId, useRef, useState } from 'react';
import {
  ArrowDown,
  ArrowUp,
  Bold,
  Code,
  GripVertical,
  ImagePlus,
  Italic,
  Link2,
  Plus,
  Trash2,
} from 'lucide-react';
import type {
  CalloutTone,
  HeadingLevel,
  InlineNode,
  IssueBlock,
  LinkCardKind,
} from '@/lib/blocks';
import type { AdminMediaItem } from '@/lib/adminApi';
import {
  BTN_ICON,
  BTN_SECONDARY,
  generateBlockId,
  INPUT_CLS,
  LABEL_CLS,
  SELECT_CLS,
  TEXTAREA_CLS,
} from './adminUi';

/** Serializes InlineNode[] to a simple markdown-like string for comfortable textarea editing. */
export function inlineNodesToText(nodes: InlineNode[] | undefined): string {
  if (!nodes || nodes.length === 0) return '';
  return nodes
    .map((n) => {
      if (n.type === 'link') {
        const inner = inlineNodesToText(n.children);
        return `[${inner}](${n.href})`;
      }
      let s = n.text;
      if (n.marks?.includes('code')) s = `\`${s}\``;
      if (n.marks?.includes('italic')) s = `*${s}*`;
      if (n.marks?.includes('bold')) s = `**${s}**`;
      return s;
    })
    .join('');
}

/** Parses simple markdown-like inline syntax (**bold**, *italic*, `code`, [text](https://...)) into InlineNode[]. */
export function textToInlineNodes(raw: string): InlineNode[] {
  const nodes: InlineNode[] = [];
  const pattern = /(\[[^\]]+\]\([^)\s]+\)|\*\*[^*]+\*\*|`[^`]+`|\*[^*]+\*)/g;
  let lastIndex = 0;
  let match: RegExpExecArray | null;

  while ((match = pattern.exec(raw)) !== null) {
    if (match.index > lastIndex) {
      nodes.push({ type: 'text', text: raw.slice(lastIndex, match.index) });
    }
    const token = match[0];
    if (token.startsWith('[') && token.includes('](')) {
      const sep = token.indexOf('](');
      const label = token.slice(1, sep);
      const href = token.slice(sep + 2, -1);
      nodes.push({
        type: 'link',
        href,
        children: textToInlineNodes(label).filter((c) => c.type === 'text'),
      });
    } else if (token.startsWith('**') && token.endsWith('**')) {
      nodes.push({ type: 'text', text: token.slice(2, -2), marks: ['bold'] });
    } else if (token.startsWith('`') && token.endsWith('`')) {
      nodes.push({ type: 'text', text: token.slice(1, -1), marks: ['code'] });
    } else if (token.startsWith('*') && token.endsWith('*')) {
      nodes.push({ type: 'text', text: token.slice(1, -1), marks: ['italic'] });
    } else {
      nodes.push({ type: 'text', text: token });
    }
    lastIndex = match.index + token.length;
  }

  if (lastIndex < raw.length) {
    nodes.push({ type: 'text', text: raw.slice(lastIndex) });
  }
  return nodes.length > 0 ? nodes : [{ type: 'text', text: '' }];
}

function wrapSelection(
  el: HTMLTextAreaElement | null,
  value: string,
  prefix: string,
  suffix: string,
  placeholder: string,
  onChange: (next: string) => void,
) {
  if (!el) {
    onChange(`${value}${prefix}${placeholder}${suffix}`);
    return;
  }
  const start = el.selectionStart ?? value.length;
  const end = el.selectionEnd ?? value.length;
  const selected = value.slice(start, end) || placeholder;
  const next = `${value.slice(0, start)}${prefix}${selected}${suffix}${value.slice(end)}`;
  onChange(next);
  requestAnimationFrame(() => {
    el.focus();
    el.setSelectionRange(start + prefix.length, start + prefix.length + selected.length);
  });
}

function InlineRichTextarea({
  label,
  value,
  rows = 3,
  placeholder,
  onChange,
}: {
  label: string;
  value: string;
  rows?: number;
  placeholder?: string;
  onChange: (next: string) => void;
}) {
  const ref = useRef<HTMLTextAreaElement | null>(null);
  const textareaId = useId();
  return (
    <div className="grid gap-1.5">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <label className={LABEL_CLS} htmlFor={textareaId}>
          {label}
        </label>
        <div className="flex items-center gap-1">
          <button
            type="button"
            className={BTN_ICON}
            title="Bold (**text**)"
            aria-label="Wrap selection in bold"
            onClick={() => wrapSelection(ref.current, value, '**', '**', 'bold text', onChange)}
          >
            <Bold size={14} />
          </button>
          <button
            type="button"
            className={BTN_ICON}
            title="Italic (*text*)"
            aria-label="Wrap selection in italic"
            onClick={() => wrapSelection(ref.current, value, '*', '*', 'italic text', onChange)}
          >
            <Italic size={14} />
          </button>
          <button
            type="button"
            className={BTN_ICON}
            title="Inline code (`code`)"
            aria-label="Wrap selection in inline code"
            onClick={() => wrapSelection(ref.current, value, '`', '`', 'code', onChange)}
          >
            <Code size={14} />
          </button>
          <button
            type="button"
            className={BTN_ICON}
            title="Link ([label](https://...))"
            aria-label="Insert hyperlink"
            onClick={() =>
              wrapSelection(ref.current, value, '[', '](https://)', 'link text', onChange)
            }
          >
            <Link2 size={14} />
          </button>
        </div>
      </div>
      <textarea
        id={textareaId}
        ref={ref}
        rows={rows}
        value={value}
        placeholder={placeholder}
        onChange={(e) => onChange(e.target.value)}
        className={TEXTAREA_CLS}
      />
    </div>
  );
}

const BLOCK_TYPE_OPTIONS: Array<{ type: IssueBlock['type']; label: string }> = [
  { type: 'paragraph', label: 'Paragraph' },
  { type: 'heading', label: 'Heading' },
  { type: 'linkCard', label: 'Link card' },
  { type: 'image', label: 'Image' },
  { type: 'callout', label: 'Callout' },
  { type: 'list', label: 'List' },
  { type: 'divider', label: 'Divider' },
];

function createEmptyBlock(type: IssueBlock['type'], firstMedia?: string): IssueBlock {
  const id = generateBlockId(type);
  switch (type) {
    case 'heading':
      return { id, type: 'heading', level: 2, text: '' };
    case 'linkCard':
      return { id, type: 'linkCard', kind: 'link', title: '', url: 'https://', note: '' };
    case 'image':
      return { id, type: 'image', mediaFile: firstMedia || '', alt: '', caption: '' };
    case 'callout':
      return {
        id,
        type: 'callout',
        tone: 'note',
        title: '',
        children: [{ type: 'text', text: '' }],
      };
    case 'list':
      return { id, type: 'list', ordered: false, items: [[{ type: 'text', text: '' }]] };
    case 'divider':
      return { id, type: 'divider' };
    default:
      return { id, type: 'paragraph', children: [{ type: 'text', text: '' }] };
  }
}

export interface BlockEditorProps {
  blocks: IssueBlock[];
  media: AdminMediaItem[];
  onChange: (next: IssueBlock[]) => void;
  onUploadMedia: (file: File) => Promise<string>;
  onDeleteMedia: (filename: string) => Promise<void>;
}

export function BlockEditor({
  blocks,
  media,
  onChange,
  onUploadMedia,
  onDeleteMedia,
}: BlockEditorProps) {
  const [dragIndex, setDragIndex] = useState<number | null>(null);
  const [dragOverIndex, setDragOverIndex] = useState<number | null>(null);
  const [uploadingFor, setUploadingFor] = useState<string | null>(null);
  const [mediaError, setMediaError] = useState<string | null>(null);
  const [addMenuOpen, setAddMenuOpen] = useState(false);

  const updateBlock = (index: number, nextBlock: IssueBlock) => {
    const next = [...blocks];
    next[index] = nextBlock;
    onChange(next);
  };

  const moveBlock = (from: number, to: number) => {
    if (to < 0 || to >= blocks.length || from === to) return;
    const next = [...blocks];
    const [item] = next.splice(from, 1);
    if (!item) return;
    next.splice(to, 0, item);
    onChange(next);
  };

  const removeBlock = (index: number) => {
    onChange(blocks.filter((_, i) => i !== index));
  };

  const addBlock = (type: IssueBlock['type']) => {
    const next = [...blocks, createEmptyBlock(type, media[0]?.filename)];
    onChange(next);
    setAddMenuOpen(false);
  };

  const handleFileUpload = async (blockIndex: number, file: File | null) => {
    if (!file) return;
    setMediaError(null);
    const block = blocks[blockIndex];
    if (!block) return;
    setUploadingFor(block.id);
    try {
      const filename = await onUploadMedia(file);
      if (block.type === 'image') {
        updateBlock(blockIndex, { ...block, mediaFile: filename });
      }
    } catch (err) {
      setMediaError(err instanceof Error ? err.message : 'Upload failed.');
    } finally {
      setUploadingFor(null);
    }
  };

  return (
    <div className="grid gap-3">
      {mediaError ? (
        <div
          role="alert"
          className="px-3 py-2 rounded-[0.5rem] border border-[var(--danger)] text-[var(--danger)] text-[0.86rem]"
        >
          {mediaError}
        </div>
      ) : null}

      {blocks.length === 0 ? (
        <div className="rounded-[0.65rem] border border-dashed border-[var(--border)] bg-[var(--secondary)] px-4 py-6 text-center text-[0.9rem] text-[var(--ink-muted)]">
          No blocks yet. Add a paragraph, heading, link card, image, callout, list, or divider below.
        </div>
      ) : null}

      <div className="grid gap-3">
        {blocks.map((block, index) => {
          const isDragOver = dragOverIndex === index && dragIndex !== index;
          return (
            <div
              key={block.id}
              id={`block-${block.id}`}
              data-block-id={block.id}
              draggable
              onDragStart={(e) => {
                setDragIndex(index);
                e.dataTransfer.effectAllowed = 'move';
                e.dataTransfer.setData('text/plain', String(index));
              }}
              onDragOver={(e) => {
                e.preventDefault();
                e.dataTransfer.dropEffect = 'move';
                setDragOverIndex(index);
              }}
              onDragLeave={() => {
                if (dragOverIndex === index) setDragOverIndex(null);
              }}
              onDrop={(e) => {
                e.preventDefault();
                const from = dragIndex ?? Number(e.dataTransfer.getData('text/plain'));
                if (!Number.isNaN(from)) {
                  moveBlock(from, index);
                }
                setDragIndex(null);
                setDragOverIndex(null);
              }}
              onDragEnd={() => {
                setDragIndex(null);
                setDragOverIndex(null);
              }}
              onKeyDown={(e) => {
                if (e.altKey && e.key === 'ArrowUp') {
                  e.preventDefault();
                  moveBlock(index, index - 1);
                } else if (e.altKey && e.key === 'ArrowDown') {
                  e.preventDefault();
                  moveBlock(index, index + 1);
                }
              }}
              className={`rounded-[0.7rem] border bg-[var(--surface)] p-3.5 grid gap-3 ${
                isDragOver ? 'border-[var(--accent-strong)]' : 'border-[var(--border)]'
              }`}
            >
              <div className="flex items-center justify-between gap-2 pb-2 border-b border-[var(--border)]">
                <div className="flex items-center gap-2">
                  <span
                    className="inline-flex items-center justify-center text-[var(--ink-muted)] cursor-grab"
                    title="Drag to reorder or use Alt+ArrowUp / Alt+ArrowDown"
                    aria-hidden="true"
                  >
                    <GripVertical size={16} />
                  </span>
                  <span className="text-[0.82rem] font-semibold text-[var(--ink)] capitalize">
                    {block.type === 'linkCard' ? 'Link card' : block.type}
                  </span>
                  <span className="text-[0.76rem] text-[var(--ink-muted)] tabular-nums">
                    #{index + 1}
                  </span>
                </div>

                <div className="flex items-center gap-1">
                  <button
                    type="button"
                    className={BTN_ICON}
                    disabled={index === 0}
                    onClick={() => moveBlock(index, index - 1)}
                    aria-label={`Move block ${index + 1} up`}
                    title="Move up (Alt+Up)"
                  >
                    <ArrowUp size={14} />
                  </button>
                  <button
                    type="button"
                    className={BTN_ICON}
                    disabled={index === blocks.length - 1}
                    onClick={() => moveBlock(index, index + 1)}
                    aria-label={`Move block ${index + 1} down`}
                    title="Move down (Alt+Down)"
                  >
                    <ArrowDown size={14} />
                  </button>
                  <button
                    type="button"
                    className={`${BTN_ICON} hover:text-[var(--danger)] hover:border-[var(--danger)]`}
                    onClick={() => removeBlock(index)}
                    aria-label={`Delete block ${index + 1}`}
                    title="Delete block"
                  >
                    <Trash2 size={14} />
                  </button>
                </div>
              </div>

              {block.type === 'paragraph' ? (
                <InlineRichTextarea
                  label="Text"
                  value={inlineNodesToText(block.children)}
                  rows={3}
                  placeholder="Write a paragraph. Use **bold**, *italic*, `code`, or [link](https://...)."
                  onChange={(next) =>
                    updateBlock(index, { ...block, children: textToInlineNodes(next) })
                  }
                />
              ) : null}

              {block.type === 'heading' ? (
                <div className="grid sm:grid-cols-[120px_1fr] gap-2.5 items-end">
                  <div>
                    <label className={LABEL_CLS} htmlFor={`heading-lvl-${block.id}`}>
                      Level
                    </label>
                    <select
                      id={`heading-lvl-${block.id}`}
                      className={`${SELECT_CLS} w-full`}
                      value={block.level}
                      onChange={(e) =>
                        updateBlock(index, {
                          ...block,
                          level: Number(e.target.value) as HeadingLevel,
                        })
                      }
                    >
                      <option value={2}>H2</option>
                      <option value={3}>H3</option>
                    </select>
                  </div>
                  <div>
                    <label className={LABEL_CLS} htmlFor={`heading-txt-${block.id}`}>
                      Heading text
                    </label>
                    <input
                      id={`heading-txt-${block.id}`}
                      type="text"
                      className={INPUT_CLS}
                      value={block.text}
                      placeholder="From the web"
                      onChange={(e) => updateBlock(index, { ...block, text: e.target.value })}
                    />
                  </div>
                </div>
              ) : null}

              {block.type === 'linkCard' ? (
                <div className="grid gap-2.5">
                  <div className="grid sm:grid-cols-[130px_1fr] gap-2.5">
                    <div>
                      <label className={LABEL_CLS} htmlFor={`lc-kind-${block.id}`}>
                        Kind
                      </label>
                      <select
                        id={`lc-kind-${block.id}`}
                        className={`${SELECT_CLS} w-full`}
                        value={block.kind}
                        onChange={(e) =>
                          updateBlock(index, {
                            ...block,
                            kind: e.target.value as LinkCardKind,
                          })
                        }
                      >
                        <option value="demo">Demo</option>
                        <option value="article">Article</option>
                        <option value="launch">Launch</option>
                        <option value="link">Link</option>
                      </select>
                    </div>
                    <div>
                      <label className={LABEL_CLS} htmlFor={`lc-title-${block.id}`}>
                        Title
                      </label>
                      <input
                        id={`lc-title-${block.id}`}
                        type="text"
                        className={INPUT_CLS}
                        value={block.title}
                        placeholder="SQLite in the browser"
                        onChange={(e) => updateBlock(index, { ...block, title: e.target.value })}
                      />
                    </div>
                  </div>
                  <div>
                    <label className={LABEL_CLS} htmlFor={`lc-url-${block.id}`}>
                      URL
                    </label>
                    <input
                      id={`lc-url-${block.id}`}
                      type="url"
                      className={INPUT_CLS}
                      value={block.url}
                      placeholder="https://example.org"
                      onChange={(e) => updateBlock(index, { ...block, url: e.target.value })}
                    />
                  </div>
                  <div>
                    <label className={LABEL_CLS} htmlFor={`lc-note-${block.id}`}>
                      Summary note
                    </label>
                    <textarea
                      id={`lc-note-${block.id}`}
                      rows={2}
                      className={TEXTAREA_CLS}
                      value={block.note || ''}
                      placeholder="Why this link is worth clicking."
                      onChange={(e) => updateBlock(index, { ...block, note: e.target.value })}
                    />
                  </div>
                  <InlineRichTextarea
                    label="Extended body (optional, blank line for paragraphs)"
                    value={(block.body || []).map((p) => inlineNodesToText(p)).join('\n\n')}
                    rows={2}
                    placeholder="Optional commentary shown under the summary note."
                    onChange={(next) => {
                      const paras = next
                        .split(/\n{2,}/)
                        .map((s) => s.trim())
                        .filter(Boolean)
                        .map(textToInlineNodes);
                      updateBlock(index, {
                        ...block,
                        body: paras.length > 0 ? paras : undefined,
                      });
                    }}
                  />
                </div>
              ) : null}

              {block.type === 'image' ? (
                <div className="grid gap-2.5">
                  <div className="grid sm:grid-cols-[1fr_auto] gap-2 items-end">
                    <div>
                      <label className={LABEL_CLS} htmlFor={`img-file-${block.id}`}>
                        Image file
                      </label>
                      <select
                        id={`img-file-${block.id}`}
                        className={`${SELECT_CLS} w-full`}
                        value={block.mediaFile}
                        onChange={(e) =>
                          updateBlock(index, { ...block, mediaFile: e.target.value })
                        }
                      >
                        <option value="">Select uploaded image…</option>
                        {media.map((m) => (
                          <option key={m.filename} value={m.filename}>
                            {m.filename}
                          </option>
                        ))}
                      </select>
                    </div>
                    <label className={`${BTN_SECONDARY} cursor-pointer`}>
                      <ImagePlus size={15} />
                      <span>{uploadingFor === block.id ? 'Uploading…' : 'Upload'}</span>
                      <input
                        type="file"
                        accept="image/png,image/jpeg,image/gif,image/webp"
                        className="sr-only"
                        disabled={uploadingFor === block.id}
                        onChange={(e) => {
                          const file = e.target.files?.[0] || null;
                          void handleFileUpload(index, file);
                          e.target.value = '';
                        }}
                      />
                    </label>
                  </div>

                  {block.mediaFile ? (
                    (() => {
                      const item = media.find((m) => m.filename === block.mediaFile);
                      return item ? (
                        <img
                          src={item.url}
                          alt={block.alt || item.filename}
                          className="max-h-40 w-auto rounded-[0.45rem] border border-[var(--border)] object-contain bg-[var(--secondary)]"
                        />
                      ) : null;
                    })()
                  ) : null}

                  <div>
                    <label className={LABEL_CLS} htmlFor={`img-alt-${block.id}`}>
                      Alt text (required)
                    </label>
                    <input
                      id={`img-alt-${block.id}`}
                      type="text"
                      className={INPUT_CLS}
                      value={block.alt}
                      placeholder="Describe what appears in the image for screen readers and blocked email images"
                      onChange={(e) => updateBlock(index, { ...block, alt: e.target.value })}
                    />
                    {!block.alt.trim() ? (
                      <p className="m-0 mt-1 text-[0.78rem] text-[var(--danger)]">
                        Alt text is required before sending.
                      </p>
                    ) : null}
                  </div>
                  <div>
                    <label className={LABEL_CLS} htmlFor={`img-cap-${block.id}`}>
                      Caption (optional)
                    </label>
                    <input
                      id={`img-cap-${block.id}`}
                      type="text"
                      className={INPUT_CLS}
                      value={block.caption || ''}
                      placeholder="Short caption displayed below the image"
                      onChange={(e) => updateBlock(index, { ...block, caption: e.target.value })}
                    />
                  </div>
                </div>
              ) : null}

              {block.type === 'callout' ? (
                <div className="grid gap-2.5">
                  <div className="grid sm:grid-cols-[130px_1fr] gap-2.5">
                    <div>
                      <label className={LABEL_CLS} htmlFor={`co-tone-${block.id}`}>
                        Tone
                      </label>
                      <select
                        id={`co-tone-${block.id}`}
                        className={`${SELECT_CLS} w-full`}
                        value={block.tone}
                        onChange={(e) =>
                          updateBlock(index, {
                            ...block,
                            tone: e.target.value as CalloutTone,
                          })
                        }
                      >
                        <option value="note">Note</option>
                        <option value="tip">Tip</option>
                        <option value="highlight">Highlight</option>
                      </select>
                    </div>
                    <div>
                      <label className={LABEL_CLS} htmlFor={`co-title-${block.id}`}>
                        Title (optional)
                      </label>
                      <input
                        id={`co-title-${block.id}`}
                        type="text"
                        className={INPUT_CLS}
                        value={block.title || ''}
                        placeholder="CFP closing soon"
                        onChange={(e) => updateBlock(index, { ...block, title: e.target.value })}
                      />
                    </div>
                  </div>
                  <InlineRichTextarea
                    label="Body"
                    value={inlineNodesToText(block.children)}
                    rows={2}
                    placeholder="Details for this callout."
                    onChange={(next) =>
                      updateBlock(index, { ...block, children: textToInlineNodes(next) })
                    }
                  />
                </div>
              ) : null}

              {block.type === 'list' ? (
                <div className="grid gap-2.5">
                  <label className="inline-flex items-center gap-2 text-[0.86rem] font-semibold text-[var(--ink)] cursor-pointer">
                    <input
                      type="checkbox"
                      checked={block.ordered}
                      onChange={(e) => updateBlock(index, { ...block, ordered: e.target.checked })}
                    />
                    Numbered list
                  </label>
                  <div>
                    <label className={LABEL_CLS} htmlFor={`list-${block.id}`}>
                      Items (one per line; supports **bold**, *italic*, `code`, [links](https://...))
                    </label>
                    <textarea
                      id={`list-${block.id}`}
                      rows={Math.max(3, block.items.length)}
                      className={TEXTAREA_CLS}
                      value={block.items.map((item) => inlineNodesToText(item)).join('\n')}
                      placeholder={'First item\nSecond item'}
                      onChange={(e) => {
                        const items = e.target.value.split('\n').map(textToInlineNodes);
                        updateBlock(index, { ...block, items });
                      }}
                    />
                  </div>
                </div>
              ) : null}

              {block.type === 'divider' ? (
                <hr className="border-0 border-t border-[var(--border)] my-1" />
              ) : null}
            </div>
          );
        })}
      </div>

      {/* Add block menu */}
      <div className="relative">
        <button
          type="button"
          className={BTN_SECONDARY}
          onClick={() => setAddMenuOpen((open) => !open)}
          aria-expanded={addMenuOpen}
        >
          <Plus size={15} />
          Add block
        </button>

        {addMenuOpen ? (
          <div
            role="menu"
            className="mt-2 p-1.5 rounded-[0.6rem] border border-[var(--border)] bg-[var(--surface)] flex flex-wrap gap-1.5"
          >
            {BLOCK_TYPE_OPTIONS.map((opt) => (
              <button
                key={opt.type}
                type="button"
                role="menuitem"
                className="px-3 py-1.5 rounded-[0.45rem] border border-[var(--border)] bg-[var(--secondary)] text-[0.84rem] font-semibold text-[var(--ink)] hover:border-[var(--accent-strong)] cursor-pointer"
                onClick={() => addBlock(opt.type)}
              >
                {opt.label}
              </button>
            ))}
          </div>
        ) : null}
      </div>

      {/* Media library strip */}
      {media.length > 0 ? (
        <div className="mt-2 pt-3 border-t border-[var(--border)] grid gap-2">
          <p className="m-0 text-[0.8rem] font-semibold text-[var(--ink)] tabular-nums">
            Issue media ({media.length}/20)
          </p>
          <div className="flex flex-wrap gap-2">
            {media.map((m) => (
              <div
                key={m.filename}
                className="flex items-center gap-2 rounded-[0.45rem] border border-[var(--border)] bg-[var(--surface)] px-2 py-1 text-[0.78rem]"
              >
                <img
                  src={m.url}
                  alt={m.filename}
                  className="w-7 h-7 rounded-[3px] object-cover border border-[var(--border)]"
                />
                <span className="max-w-[140px] truncate text-[var(--ink-muted)]" title={m.filename}>
                  {m.filename}
                </span>
                <button
                  type="button"
                  disabled={m.inUse}
                  title={m.inUse ? 'Referenced by an image block' : 'Delete unused image'}
                  aria-label={`Delete ${m.filename}`}
                  className="inline-flex items-center justify-center text-[var(--ink-muted)] hover:text-[var(--danger)] disabled:opacity-30 cursor-pointer disabled:cursor-not-allowed bg-transparent border-0 p-0"
                  onClick={async () => {
                    setMediaError(null);
                    try {
                      await onDeleteMedia(m.filename);
                    } catch (err) {
                      setMediaError(err instanceof Error ? err.message : 'Failed to delete media.');
                    }
                  }}
                >
                  <Trash2 size={13} />
                </button>
              </div>
            ))}
          </div>
        </div>
      ) : null}
    </div>
  );
}
