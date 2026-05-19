function escapeHTML(value) {
  return String(value)
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;")
    .replaceAll("'", "&#39;");
}

function parseHeading(line) {
  for (let level = 6; level >= 1; level -= 1) {
    const prefix = `${"#".repeat(level)} `;
    if (line.startsWith(prefix)) {
      return { level, text: line.slice(prefix.length).trim() };
    }
  }
  return null;
}

function renderInline(text) {
  let html = escapeHTML(text);
  html = html.replace(
    /\[(.+?)\]\((https?:\/\/[^\s)]+)\)/g,
    '<a href="$2" target="_blank" rel="noreferrer">$1</a>',
  );
  html = html.replace(/`([^`]+)`/g, "<code>$1</code>");
  html = html.replace(/\*\*(.+?)\*\*/g, "<strong>$1</strong>");
  html = html.replace(/\*(.+?)\*/g, "<em>$1</em>");
  return html;
}

export function renderMarkdown(markdown) {
  const lines = markdown.replaceAll("\r\n", "\n").split("\n");
  let html = "";
  let paragraph = [];
  let listItems = [];
  let inCode = false;
  let codeLines = [];

  const flushParagraph = () => {
    if (!paragraph.length) {
      return;
    }
    html += `<p>${renderInline(paragraph.join(" "))}</p>`;
    paragraph = [];
  };

  const flushList = () => {
    if (!listItems.length) {
      return;
    }
    html += `<ul>${listItems.map((item) => `<li>${renderInline(item)}</li>`).join("")}</ul>`;
    listItems = [];
  };

  const flushCode = () => {
    if (!inCode) {
      return;
    }
    html += `<pre><code>${escapeHTML(codeLines.join("\n"))}</code></pre>`;
    inCode = false;
    codeLines = [];
  };

  for (const line of lines) {
    const trimmed = line.trim();
    if (trimmed.startsWith("```")) {
      flushParagraph();
      flushList();
      if (inCode) {
        flushCode();
      } else {
        inCode = true;
      }
      continue;
    }

    if (inCode) {
      codeLines.push(line);
      continue;
    }

    if (!trimmed) {
      flushParagraph();
      flushList();
      continue;
    }

    const heading = parseHeading(trimmed);
    if (heading) {
      flushParagraph();
      flushList();
      html += `<h${heading.level}>${renderInline(heading.text)}</h${heading.level}>`;
      continue;
    }

    if (trimmed.startsWith("- ") || trimmed.startsWith("* ")) {
      flushParagraph();
      listItems.push(trimmed.slice(2).trim());
      continue;
    }

    if (trimmed.startsWith("> ")) {
      flushParagraph();
      flushList();
      html += `<blockquote><p>${renderInline(trimmed.slice(2).trim())}</p></blockquote>`;
      continue;
    }

    paragraph.push(trimmed);
  }

  flushParagraph();
  flushList();
  flushCode();
  return html;
}

