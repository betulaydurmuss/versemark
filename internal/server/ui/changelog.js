// The changelog file as it would be, with what is new marked.
import { el, show, field, copyButton } from "./dom.js";
import { get } from "./api.js";

let next = true;

// stretches cuts the text at its headings and tells which are new.
export function stretches(text, added) {
  const out = [];
  for (const line of text.split("\n")) {
    if (line.startsWith("## ") || out.length === 0) {
      const v = /^## +\[?[vV]?(\d+\.\d+\.\d+[^\]\s]*)/.exec(line)?.[1];
      out.push({ fresh: v !== undefined && added.some((t) => t.endsWith(v) && /^\D*$/.test(t.slice(0, -v.length))), lines: [] });
    }
    out.at(-1).lines.push(line);
  }
  return out;
}

export async function changelogPage(main) {
  const x = await get("changelog", { next: next ? "1" : "" });
  const save = () => {
    const link = el("a", { href: URL.createObjectURL(new Blob([x.text], { type: "text/markdown" })), download: x.file });
    link.click();
    setTimeout(() => URL.revokeObjectURL(link.href), 10_000);
  };
  const count = x.added.length;
  show(main,
    el("h1", {}, x.file),
    el("p", { class: "lead" }, x.there ? "The file is there. " : "The file does not exist yet. ",
      count === 0 ? "It has all releases." : `${count} ${count === 1 ? "release" : "releases"} would be added${x.there ? "; what is there already stays as it is" : ""}.`),
    el("div", { class: "bar" },
      field("With the next release", el("input", { type: "checkbox", id: "with-next", checked: next, onchange: (e) => { next = e.target.checked; changelogPage(main); } })),
      copyButton("Copy", () => x.text), el("button", { type: "button", onclick: save }, "Download")),
    el("div", { class: "file" }, stretches(x.text.trimEnd(), x.added).map((s) => el("div", { class: "stretch" + (s.fresh || !x.there ? "" : " old") },
      el("span", { class: "mark" }, s.fresh ? "new" : ""), el("pre", {}, s.lines.join("\n").trimEnd())))),
    el("p", { class: "caption" }, "The panel does not write. Run ", el("code", {}, "versemark changelog -write" + (next ? " -release" : "")), " to change the file."));
}
