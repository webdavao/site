import type { ReactNode } from 'react';
import { Heading, Hr, Img, Link, Section, Text } from 'react-email';
import {
  type CalloutTone,
  type InlineMark,
  type InlineNode,
  type IssueBlock,
  type IssueDocument,
  isSafeHttpUrl,
  pickKindLabel,
} from '../lib/blocks';
import { extractDomain } from '../lib/dates';

function renderEmailMarks(text: string, marks: InlineMark[] | undefined, key: string): ReactNode {
  let node: ReactNode = text;
  if (!marks || marks.length === 0) return node;
  if (marks.includes('code')) {
    node = (
      <code
        style={{
          backgroundColor: '#EDF9EE',
          border: '1px solid #D4E6D6',
          borderRadius: '4px',
          padding: '1px 4px',
          fontFamily: "ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace",
          fontSize: '13px',
          color: '#16321D',
        }}
      >
        {node}
      </code>
    );
  }
  if (marks.includes('italic')) {
    node = <em>{node}</em>;
  }
  if (marks.includes('bold')) {
    node = <strong style={{ fontWeight: 700 }}>{node}</strong>;
  }
  return <span key={key}>{node}</span>;
}

function renderEmailInlineNodes(nodes: InlineNode[] | undefined, keyPrefix: string): ReactNode {
  if (!nodes || nodes.length === 0) return null;
  return nodes.map((node, idx) => {
    const key = `${keyPrefix}-${idx}`;
    if (node.type === 'text') {
      return renderEmailMarks(node.text, node.marks, key);
    }
    if (node.type === 'link') {
      if (!isSafeHttpUrl(node.href)) {
        return <span key={key}>{renderEmailInlineNodes(node.children, key)}</span>;
      }
      return (
        <Link key={key} href={node.href} className="text-[#2E6F42] underline">
          {renderEmailInlineNodes(node.children, key)}
        </Link>
      );
    }
    return null;
  });
}

function emailCalloutAccentColor(tone: CalloutTone): string {
  switch (tone) {
    case 'tip':
      return '#2E6F42';
    case 'highlight':
      return '#F2B059';
    default:
      return '#9BB89F';
  }
}

export interface EmailBlocksProps {
  document: IssueDocument;
  mediaUrls?: Record<string, string>;
}

export function EmailBlocks({ document, mediaUrls = {} }: EmailBlocksProps) {
  if (!document.blocks || document.blocks.length === 0) {
    return null;
  }

  return (
    <Section>
      {document.blocks.map((block: IssueBlock) => {
        switch (block.type) {
          case 'paragraph':
            return (
              <Text key={block.id} className="m-0 mb-[12px] text-[15px] leading-[24px] text-[#4A6650]">
                {renderEmailInlineNodes(block.children, block.id)}
              </Text>
            );

          case 'heading':
            if (block.level === 3) {
              return (
                <Heading
                  key={block.id}
                  as="h3"
                  className="m-0 mt-[14px] mb-[8px] text-[16px] leading-[22px] font-bold text-[#16321D]"
                >
                  {block.text}
                </Heading>
              );
            }
            return (
              <Heading
                key={block.id}
                as="h2"
                className="m-0 mt-[18px] mb-[12px] text-[18px] leading-[24px] font-bold text-[#16321D]"
              >
                {block.text}
              </Heading>
            );

          case 'linkCard': {
            const safeUrl = isSafeHttpUrl(block.url) ? block.url : '';
            return (
              <Section key={block.id} className="mb-[16px]">
                <Text className="m-0 text-[15px] leading-[22px] font-semibold text-[#16321D]">
                  <span className="rounded-[4px] border border-solid border-[#D4E6D6] bg-[#EDF9EE] px-[6px] py-[2px] text-[11px] font-semibold text-[#2E6F42]">
                    {pickKindLabel(block.kind)}
                  </span>{' '}
                  {safeUrl ? (
                    <Link href={safeUrl} className="text-[#16321D] underline">
                      {block.title}
                    </Link>
                  ) : (
                    block.title
                  )}
                </Text>
                {safeUrl ? (
                  <Text className="m-0 mt-[2px] text-[12px] leading-[17px] text-[#4A6650]">
                    {extractDomain(safeUrl)}
                  </Text>
                ) : null}
                {block.note ? (
                  <Text className="m-0 mt-[4px] text-[14px] leading-[21px] text-[#16321D]">
                    {block.note}
                  </Text>
                ) : null}
                {block.body && block.body.length > 0
                  ? block.body.map((para, i) => (
                      <Text
                        key={`${block.id}-body-${i}`}
                        className="m-0 mt-[4px] text-[14px] leading-[21px] text-[#4A6650]"
                      >
                        {renderEmailInlineNodes(para, `${block.id}-body-${i}`)}
                      </Text>
                    ))
                  : null}
              </Section>
            );
          }

          case 'image': {
            const src = mediaUrls[block.mediaFile];
            if (!src || src.toLowerCase().endsWith('.svg')) return null;
            return (
              <Section key={block.id} className="mb-[14px]">
                <Img
                  src={src}
                  alt={block.alt}
                  width="524"
                  className="block h-auto w-full max-w-[524px] rounded-[6px] border border-solid border-[#D4E6D6] text-[13px] font-semibold text-[#16321D]"
                />
                {block.caption ? (
                  <Text className="m-0 mt-[6px] text-[12px] leading-[18px] text-[#4A6650]">
                    {block.caption}
                  </Text>
                ) : null}
              </Section>
            );
          }

          case 'callout':
            return (
              <Section
                key={block.id}
                className="mb-[14px] rounded-[6px] border border-solid border-[#D4E6D6] bg-[#EDF9EE] px-[14px] py-[12px]"
                style={{ borderLeft: `3px solid ${emailCalloutAccentColor(block.tone)}` }}
              >
                {block.title ? (
                  <Text className="m-0 mb-[4px] text-[14px] leading-[20px] font-bold text-[#16321D]">
                    {block.title}
                  </Text>
                ) : null}
                {block.children && block.children.length > 0 ? (
                  <Text className="m-0 text-[14px] leading-[21px] text-[#4A6650]">
                    {renderEmailInlineNodes(block.children, block.id)}
                  </Text>
                ) : null}
              </Section>
            );

          case 'list': {
            const ListTag = block.ordered ? 'ol' : 'ul';
            return (
              <Section key={block.id} className="mb-[12px]">
                <ListTag
                  style={{
                    margin: 0,
                    paddingLeft: '20px',
                    color: '#4A6650',
                    fontSize: '15px',
                    lineHeight: '24px',
                  }}
                >
                  {block.items.map((item, i) => (
                    <li key={`${block.id}-item-${i}`} style={{ marginBottom: '4px' }}>
                      {renderEmailInlineNodes(item, `${block.id}-item-${i}`)}
                    </li>
                  ))}
                </ListTag>
              </Section>
            );
          }

          case 'divider':
            return <Hr key={block.id} className="my-[16px] border-[#D4E6D6]" />;

          default:
            return null;
        }
      })}
    </Section>
  );
}
