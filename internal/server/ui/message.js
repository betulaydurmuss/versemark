// A place to write a commit message and see what comes of it.
import { el, show } from "./dom.js";
import { get, post } from "./api.js";

let draft = "Added a whistle to the kettle.";
export const setDraft = (t) => { draft = t; };

function effect(x) {
  const { level, before, after } = x;
  if (level === "none") return "It would raise no number and stay out of the notes.";
  if (before.tag === after.tag) return `It asks for a ${level} step; the next release stays ${after.tag}.`;
  return `It asks for a ${level} step: the next release would be ${after.tag}${before.tag ? " instead of " + before.tag : ""}.`;
}

export async function messagePage(main) {
  const rules = new Map((await get("rules")).map((r) => [r.code, r]));
  const out = el("div", { "aria-live": "polite" });
  let turn = 0, wait;
  const check = async () => {
    const mine = ++turn;
    if (!draft.trim()) return show(out, el("p", { class: "lead soft" }, "Write something above."));
    const x = await post("message", { text: draft });
    if (mine !== turn) return;
    show(out,
      el("p", { class: "lead" }, x.problems.length === 0 ? "Nothing to remark. " : "", effect(x)),
      x.suggestion && el("div", { class: "verse" }, el("span", { class: "num" }, "try"), el("div", {}, el("span", { class: "better" }, x.suggestion), " ",
        el("button", { type: "button", onclick: () => { draft = [x.suggestion, ...draft.trimStart().split("\n").slice(1)].join("\n"); box.value = draft; box.focus(); check(); } }, "Use it"))),
      x.problems.map((p) => el("div", { class: "verse finding" },
        el("button", { type: "button", class: "plain num", title: "Show the place", onclick: () => point(p) }, p.level === "bad" ? el("b", {}, `${p.line}:${p.from}`) : `${p.line}:${p.from}`),
        el("div", {}, el("a", { href: "#/rules/" + p.code }, p.title), ": ", p.message, el("br"), el("span", { class: "why" }, rules.get(p.code)?.why ?? "")))));
  };
  const point = (p) => {
    // The server counts from the first letter that is not a space.
    const text = box.value.trimStart(), lines = text.split("\n");
    const lead = box.value.length - text.length;
    const at = lead + lines.slice(0, p.line - 1).reduce((n, l) => n + l.length + 1, 0);
    const units = (n) => [...lines[p.line - 1] ?? ""].slice(0, n - 1).join("").length;
    box.focus();
    box.setSelectionRange(at + units(p.from), at + units(p.to));
  };
  const box = el("textarea", { id: "draft", spellcheck: false, "aria-label": "Commit message", oninput: () => { draft = box.value; clearTimeout(wait); wait = setTimeout(check, 200); } });
  box.value = draft;
  show(main, el("h1", {}, "Write a message"), el("p", { class: "lead" }, "It is checked as you write, and stays on this machine."), el("div", { class: "sheet" }, box), el("div", { class: "bar" }), out);
  await check();
}
