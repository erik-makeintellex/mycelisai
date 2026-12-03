"use client";

import React, { useState } from "react";
import ReactMarkdown from "react-markdown";
import remarkGfm from "remark-gfm";
import { Check, Copy, ExternalLink } from "lucide-react";

function extractTextContent(node: React.ReactNode): string {
    if (typeof node === "string" || typeof node === "number") return String(node);
    if (Array.isArray(node)) return node.map(extractTextContent).join("");
    if (React.isValidElement<{ children?: React.ReactNode }>(node)) {
        return extractTextContent(node.props.children);
    }
    return "";
}

function CopyablePreBlock({ children }: { children?: React.ReactNode }) {
    const [copied, setCopied] = useState(false);

    const handleCopy = async () => {
        const text = extractTextContent(children).replace(/\n$/, "");
        if (!text) return;
        try {
            await navigator.clipboard?.writeText(text);
            setCopied(true);
            window.setTimeout(() => setCopied(false), 1500);
        } catch {
            // Clipboard access may be blocked in restricted browser contexts.
        }
    };

    return (
        <div className="relative group my-2">
            <button
                type="button"
                data-testid="markdown-copy-block-btn"
                onClick={handleCopy}
                title="Copy quoted block"
                className="absolute right-2 top-2 z-10 inline-flex items-center gap-1 rounded-md border border-cortex-border bg-cortex-surface/90 px-2 py-0.5 text-[10px] font-mono text-cortex-text-muted opacity-80 transition-opacity hover:border-cortex-primary/40 hover:text-cortex-primary group-hover:opacity-100"
            >
                {copied ? <Check className="h-3 w-3 text-cortex-success" /> : <Copy className="h-3 w-3" />}
                <span>{copied ? "Copied" : "Copy"}</span>
            </button>
            <pre className="bg-cortex-bg border border-cortex-border rounded-lg p-3 pr-16 overflow-x-auto text-[11px] leading-relaxed max-h-64 overflow-y-auto [&_code]:block [&_code]:border-0 [&_code]:bg-transparent [&_code]:p-0 [&_code]:text-cortex-text-main [&_code]:font-mono">
                {children}
            </pre>
        </div>
    );
}

export default function MissionControlMarkdown({ content }: { content: string }) {
    return (
        <ReactMarkdown
            remarkPlugins={[remarkGfm]}
            components={{
                a: ({ href, children }) => (
                    <a
                        href={href}
                        target="_blank"
                        rel="noopener noreferrer"
                        className="text-cortex-primary hover:text-cortex-primary/80 underline underline-offset-2 decoration-cortex-primary/30 hover:decoration-cortex-primary/60 transition-colors inline-flex items-center gap-0.5"
                    >
                        {children}
                        <ExternalLink className="w-2.5 h-2.5 inline-block flex-shrink-0" />
                    </a>
                ),
                pre: ({ children }) => <CopyablePreBlock>{children}</CopyablePreBlock>,
                code: ({ children, className }) => {
                    const isBlock = Boolean(className?.includes("language-")) || String(children).includes("\n");
                    if (isBlock) {
                        return <code className="font-mono text-cortex-text-main">{children}</code>;
                    }
                    return (
                        <code className="font-mono text-[11px] px-1 py-0.5 rounded bg-cortex-bg border border-cortex-border text-cortex-primary">
                            {children}
                        </code>
                    );
                },
                h1: ({ children }) => (
                    <h1 className="text-sm font-bold text-cortex-text-main mt-3 mb-1.5 first:mt-0 pb-1 border-b border-cortex-border/50">{children}</h1>
                ),
                h2: ({ children }) => (
                    <h2 className="text-xs font-bold text-cortex-text-main mt-3 mb-1.5 first:mt-0 uppercase tracking-wide text-cortex-primary">{children}</h2>
                ),
                h3: ({ children }) => (
                    <h3 className="text-xs font-semibold text-cortex-text-main mt-2 mb-1 first:mt-0">{children}</h3>
                ),
                p: ({ children }) => <p className="mb-2 last:mb-0 leading-relaxed">{children}</p>,
                ul: ({ children }) => <ul className="list-disc list-outside space-y-1.5 mb-2.5 pl-4 marker:text-cortex-primary">{children}</ul>,
                ol: ({ children }) => <ol className="list-decimal list-outside space-y-2.5 mb-2.5 pl-5 marker:font-mono marker:font-bold marker:text-cortex-primary">{children}</ol>,
                li: ({ children }) => <li className="text-cortex-text-main pl-1 leading-relaxed">{children}</li>,
                table: ({ children }) => (
                    <div className="overflow-x-auto my-2 border border-cortex-border rounded-lg">
                        <table className="w-full text-[10px] font-mono">{children}</table>
                    </div>
                ),
                thead: ({ children }) => (
                    <thead className="bg-cortex-surface/50 border-b border-cortex-border">{children}</thead>
                ),
                th: ({ children }) => (
                    <th className="px-2 py-1.5 text-left font-bold text-cortex-text-muted uppercase tracking-wider">{children}</th>
                ),
                td: ({ children }) => (
                    <td className="px-2 py-1.5 border-t border-cortex-border/50 text-cortex-text-main">{children}</td>
                ),
                blockquote: ({ children }) => (
                    <blockquote className="border-l-2 border-cortex-primary/40 pl-3 my-1.5 text-cortex-text-muted italic">
                        {children}
                    </blockquote>
                ),
                hr: () => <hr className="border-cortex-border my-2" />,
                strong: ({ children }) => <strong className="font-bold text-cortex-text-main">{children}</strong>,
                em: ({ children }) => <em className="italic text-cortex-text-main/80">{children}</em>,
                img: ({ src, alt }) => (
                    <span className="block my-2">
                        {/* eslint-disable-next-line @next/next/no-img-element */}
                        <img
                            src={src}
                            alt={alt || ""}
                            className="max-w-full max-h-80 rounded-lg border border-cortex-border object-contain"
                        />
                    </span>
                ),
            }}
        >
            {content}
        </ReactMarkdown>
    );
}
