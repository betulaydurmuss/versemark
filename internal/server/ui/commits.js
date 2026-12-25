// Every commit, to search in.
import { el, plural, show, field } from "./dom.js";
import { get } from "./api.js";
import { book } from "./app.js";
import { verse } from "./verse.js";

const ask = { q: "", type: "", remarks: "" };
let turn = 0;

export function commitsPage(main) {
  const title = el("h1", {}), list = el("div", {}), more = el("div", { class: "bar" });
  let from = 0, last = null;
  const load = async (fresh) => {
    const mine = ++turn;
    if (fresh) from = 0;
    const x = await get("commits", { ...ask, from });
    if (mine !== turn) return;
    if (fresh) { list.replaceChildren(); last = null; }
    show(title, plural(x.found, "commit"));
    for (const v of x.commits) {
      if (v.chapter !== last) list.append(el("h2", {}, v.tag ? el("a", { href: "#/releases/" + encodeURIComponent(v.tag) }, v.tag) : "Not released"));
      last = v.chapter;
      list.append(verse(v));
    }
    from += x.commits.length;
    show(more, from < x.found && el("button", { type: "button", onclick: () => load(false) }, `Show ${Math.min(100, x.found - from)} more`));
    if (x.found === 0) list.replaceChildren(el("p", { class: "lead soft" }, "Nothing matches."));
  };
  let wait;
  const search = el("input", { type: "search", id: "q", value: ask.q, placeholder: "words, a name or a hash", oninput: (e) => { ask.q = e.target.value; clearTimeout(wait); wait = setTimeout(() => load(true), 200); } });
  const types = el("select", { id: "type", onchange: (e) => { ask.type = e.target.value; load(true); } },
    [["", "every type"], ...book.config.types.map((t) => [t.name, t.name]), ["none", "without a type"]].map(([v, t]) => el("option", { value: v, selected: v === ask.type }, t)));
  const only = el("input", { type: "checkbox", id: "remarks", checked: ask.remarks === "1", onchange: (e) => { ask.remarks = e.target.checked ? "1" : ""; load(true); } });
  show(main, title, el("div", { class: "bar" }, field("Find", search), field("Type", types), field("Only with remarks", only)), list, more);
  return load(true);
}
