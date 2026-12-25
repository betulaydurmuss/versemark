// What the next release would be: its number, the reason and its notes.
import { el, plural, field, copyButton, show } from "./dom.js";
import { get } from "./api.js";
import { stairs } from "./stairs.js";
import { verse } from "./verse.js";

let channel = "";

// chapterBody lists the sections of a release and what its notes leave out.
export function chapterBody(x) {
  const of = new Map(x.verses.map((v) => [v.hash, v]));
  const shown = new Set(x.sections.flatMap((s) => s.entries.map((c) => c.hash)));
  const rest = x.verses.filter((v) => !shown.has(v.hash));
  return [
    x.sections.map((s) => [
      el("h2", { class: s.title === "Breaking changes" ? "red" : null }, s.title),
      s.entries.map((c) => verse(of.get(c.hash), { note: s.title === "Breaking changes" && c.message.notes ? c.message.notes.join(" ") : c.message.description })),
    ]),
    rest.length > 0 && [el("h2", {}, "Left out of the notes"), rest.map((v) => verse(v))],
  ];
}

export async function nextPage(main) {
  const [x, book] = await Promise.all([get("next", { pre: channel }), get("releases")]);
  const pick = el("select", { onchange: (e) => { channel = e.target.value; nextPage(main); } },
    [["", "a normal release"], ["alpha", "an alpha"], ["beta", "a beta"], ["rc", "a release candidate"]].map(([v, t]) => el("option", { value: v, selected: v === channel }, t)));
  const why = x.why[0].toUpperCase() + x.why.slice(1) + ".";
  show(main,
    el("h1", {}, x.tag || "No release needed"),
    el("p", { class: "lead" }, x.tag && x.from ? `Follows ${x.from}. ` : "", why, x.taken ? el("span", { class: "red" }, " The tag exists on another branch already.") : null),
    stairs(book, x.tag),
    el("div", { class: "bar" }, field("Make it", pick), x.notes && copyButton("Copy the notes", () => x.notes), x.tag && copyButton("Copy the tag", () => x.tag)),
    x.verses.length > 0 ? chapterBody(x) : el("p", { class: "lead soft" }, "There are no commits since the last release."),
    x.verses.length > 0 && el("p", { class: "caption" }, plural(x.verses.length, "commit") + " so far. Numbers in the margin are chapter and verse: release and commit."));
}
