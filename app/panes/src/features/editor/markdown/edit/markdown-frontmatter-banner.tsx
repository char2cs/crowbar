interface MarkdownFrontmatterBannerProps {
  frontmatter: string
}

export function MarkdownFrontmatterBanner({ frontmatter }: MarkdownFrontmatterBannerProps) {
  const display = frontmatter.replace(/\r?\n$/, '')
  return (
    <div className="crowbar-markdown-editor__frontmatter shrink-0 border-b border-border bg-muted/40 py-3">
      <div className="mb-1 flex items-center gap-1.5 text-[0.6875rem] text-muted-foreground/80">
        <span className="font-medium uppercase tracking-wider">Frontmatter</span>
        <span aria-hidden>·</span>
        <span>Read-only here — edit in Source view</span>
      </div>
      <pre className="overflow-x-auto whitespace-pre-wrap font-mono text-xs leading-relaxed text-muted-foreground">
        {display}
      </pre>
    </div>
  )
}
