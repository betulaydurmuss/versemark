// A commit as a verse, with its number in the margin.
import { el, day, prose } from "./dom.js";
import { book } from "./app.js";

export const commitLink = (v) => {
  const web = book.state.web;
  if (!web) return el("code", {}, v.hash.slice(0, 7));
  const dash = /^https:\/\/gitlab\./.test(web) ? "/-" : "";
  return el("a", { href: `${web}${dash}/commit/${v.hash}`, target: "_blank", rel: "noreferrer noopener" }, el("code", {}, v.hash.slice(0, 7)));
};

export const said = (m) => [m.scope && el("span", { class: "scope" }, m.scope), prose(m.description || "(no message)")];

export function finding(p) {
  return el("p", {}, p.message, " ", el("a", { class: "soft", href: "#/rules/" + p.code }, p.code));
}

// verse opens to the whole message. note replaces the description.
export function verse(v, { note, open = false } = {}) {
  const m = v.message;
  const full = el("div", { class: "full", hidden: !open });
  const unfold = () => {
    full.replaceChildren(el("pre", {}, v.text), ...v.problems.map(finding),
      ...(v.undone ? [el("p", {}, `Taken back within the same release, see ${v.undone}.`)] : []),
      el("p", { class: "soft" }, `${v.author}, ${day(v.date)}, `, commitLink(v)));
  };
  if (open) unfold();
  const line = el("button", { type: "button", class: "plain said", "aria-expanded": String(open), onclick: () => {
    full.hidden = !full.hidden;
    line.setAttribute("aria-expanded", String(!full.hidden));
    if (!full.hidden) unfold();
  } }, note ? [m.scope && el("span", { class: "scope" }, m.scope), prose(note)] : said(m));
  const kind = v.merge ? "merge" : m.type || "no type";
  const n = v.problems.length;
  return el("div", { class: "verse" + (m.breaking ? " breaks" : "") + (v.undone ? " gone" : "") },
    el("span", { class: "num" }, `${v.chapter}:${v.verse}`),
    el("div", {}, line, " ", el("span", { class: "by" }, note ? "" : kind, n ? `${note ? "" : ", "}${n} ${n === 1 ? "remark" : "remarks"}` : ""), full));
}
