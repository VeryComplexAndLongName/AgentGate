import { memo, useEffect, useRef, useState, type ReactNode } from "react";
import { Check, Copy, AlertCircle } from "lucide-react";
import Markdown, { type Components } from "react-markdown";
import remarkGfm from "remark-gfm";
import "./markdown.css";

function CodeBlock({ source, language }: { source: string; language: string }) {
  const [feedback, setFeedback] = useState<"Copied" | "Copy failed">();
  const timer = useRef<number>(undefined);
  const [tokens, setTokens] = useState<{
    source: string;
    language: string;
    content: ReactNode;
  }>();
  useEffect(() => () => window.clearTimeout(timer.current), []);
  useEffect(() => {
    if (!source || source.length > (language ? 50000 : 4000)) return;
    let active = true;
    import("./highlight")
      .then(({ highlight }) => {
        if (active)
          setTokens({ source, language, content: highlight(source, language) });
      })
      .catch(() => {
        /* The plain code stays visible if the chunk is unavailable. */
      });
    return () => {
      active = false;
    };
  }, [source, language]);
  async function copy() {
    try {
      await navigator.clipboard.writeText(source);
      setFeedback("Copied");
    } catch {
      setFeedback("Copy failed");
    }
    window.clearTimeout(timer.current);
    timer.current = window.setTimeout(() => setFeedback(undefined), 2200);
  }
  return (
    <div className="code-block">
      <div className="code-bar">
        <span>{language || "Code"}</span>
        <span role="status">{feedback}</span>
        <button
          type="button"
          className="icon"
          title="Copy code"
          aria-label="Copy code"
          onClick={copy}
        >
          {feedback === "Copied" ? (
            <Check />
          ) : feedback ? (
            <AlertCircle />
          ) : (
            <Copy />
          )}
        </button>
      </div>
      <pre>
        <code className={language ? "language-" + language : undefined}>
          {tokens?.source === source && tokens.language === language
            ? tokens.content
            : source}
        </code>
      </pre>
    </div>
  );
}

const components: Components = {
  pre({ node, children }) {
    const code = node?.children[0];
    if (code?.type !== "element" || code.tagName !== "code")
      return <pre>{children}</pre>;
    const text = code.children[0];
    const lang =
      String(code.properties.className ?? "").match(
        /^language-([^,\s]+)/,
      )?.[1] ?? "";
    // Markdown adds one line feed to the end of each code element.
    return (
      <CodeBlock
        source={text?.type === "text" ? text.value.replace(/\n$/, "") : ""}
        language={lang}
      />
    );
  },
  a({ href, children }) {
    if (!href || !/^https?:\/\//i.test(href)) return <>{children}</>;
    return (
      <a href={href} target="_blank" rel="noopener noreferrer">
        {children}
      </a>
    );
  },
  // A transcript must never fetch resources specified in a message.
  img: ({ alt }) => <span>{alt || "[image]"}</span>,
  table: ({ children }) => (
    <div className="table-scroll">
      <table>{children}</table>
    </div>
  ),
};

export const ChatMarkdown = memo(function ChatMarkdown({
  body,
}: {
  body: string;
}) {
  return (
    <div className="markdown">
      <Markdown remarkPlugins={[remarkGfm]} components={components}>
        {body}
      </Markdown>
    </div>
  );
});
