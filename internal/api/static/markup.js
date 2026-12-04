// Keep text nodes and explicit separators in sync with boardRenderedText.
const BoardMarkup = (() => {
  function links(parent, text) {
    let at = 0;
    for (const match of text.matchAll(/\bhttps?:\/\/[^\s<>"'`]+/gi)) {
      let address = match[0];
      const pairs = { ")": "(", "]": "[", "}": "{" };
      while (address) {
        const end = address.at(-1);
        const open = pairs[end];
        if (/[.,!?:;]/.test(end) || (open && address.split(end).length > address.split(open).length)) {
          address = address.slice(0, -1);
        } else {
          break;
        }
      }
      try {
        const url = new URL(address);
        if (!["http:", "https:"].includes(url.protocol) || !url.hostname) continue;
      } catch {
        continue;
      }
      parent.append(text.slice(at, match.index));
      const link = document.createElement("a");
      link.href = address;
      link.target = "_blank";
      link.rel = "noopener noreferrer";
      link.textContent = address;
      parent.append(link);
      at = match.index + address.length;
    }
    parent.append(text.slice(at));
    return parent;
  }

  function inline(parent, text) {
    let at = 0;
    for (const match of text.matchAll(/(`[^`]+`|\*\*[^*]+\*\*)/g)) {
      links(parent, text.slice(at, match.index));
      const bold = match[0].startsWith("**");
      const node = document.createElement(bold ? "strong" : "code");
      if (bold) inline(node, match[0].slice(2, -2));
      else node.textContent = match[0].slice(1, -1);
      parent.append(node);
      at = match.index + match[0].length;
    }
    return links(parent, text.slice(at));
  }

  function body(text) {
    const root = document.createElement("div");
    const lists = [];
    let paragraph;
    let blocks = 0;
    for (const line of text.split("\n")) {
      if (!line.trim()) {
        lists.length = 0;
        paragraph = null;
        continue;
      }
      const bullet = line.match(/^(\s*)(- |\d+\. )([^\r\u2028\u2029]*)$/);
      if (bullet) {
        const tag = bullet[2] === "- " ? "ul" : "ol";
        const depth = bullet[1].length;
        while (lists.length && lists.at(-1).depth > depth) lists.pop();
        if (lists.at(-1)?.depth === depth && lists.at(-1).tag !== tag) lists.pop();
        if (!lists.length || lists.at(-1).depth < depth) {
          const node = document.createElement(tag);
          (lists.at(-1)?.lastItem || root).append(node);
          lists.push({ depth, tag, node });
        }
        const current = lists.at(-1);
        if (blocks++) current.node.append("\n");
        const li = inline(document.createElement("li"), bullet[3]);
        current.node.append(li);
        current.lastItem = li;
        paragraph = null;
      } else {
        lists.length = 0;
        if (!paragraph) {
          paragraph = document.createElement("p");
          if (blocks++) root.append("\n");
          root.append(paragraph);
        } else {
          paragraph.append(" ");
        }
        inline(paragraph, line);
      }
    }
    return root;
  }

  return { inline, body };
})();
