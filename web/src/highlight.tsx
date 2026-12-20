import { common, createLowlight } from "lowlight";
import powershell from "highlight.js/lib/languages/powershell";
import type { ReactNode } from "react";

const parser = createLowlight({ ...common, powershell });
parser.registerAlias({
  powershell: ["ps1", "pwsh"],
  typescript: ["tsx"],
  csharp: ["c#"],
});

function render(
  nodes: ReturnType<typeof parser.highlight>["children"],
): ReactNode {
  return nodes.map((node, i) => {
    if (node.type === "text") return node.value;
    if (node.type !== "element") return null;
    const classes = node.properties.className;
    return (
      <span
        key={i}
        className={Array.isArray(classes) ? classes.join(" ") : undefined}
      >
        {render(node.children)}
      </span>
    );
  });
}

export function highlight(source: string, language: string) {
  const name = language.toLowerCase();
  if (name && !parser.registered(name)) return source;
  const tree = name
    ? parser.highlight(name, source)
    : parser.highlightAuto(source, {
        subset: [
          "javascript",
          "python",
          "go",
          "bash",
          "json",
          "sql",
          "xml",
          "powershell",
          "csharp",
        ],
      });
  return !name && (tree.data?.relevance ?? 0) < 3
    ? source
    : render(tree.children);
}
