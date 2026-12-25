// All releases as chapters, and one of them in full.
import { el, plural, day, show, copyButton } from "./dom.js";
import { get } from "./api.js";
import { stairs } from "./stairs.js";
import { chapterBody } from "./next.js";

const words = { major: "breaking", minor: "minor", patch: "patch" };

function contents(c) {
  const said = ["major", "minor", "patch"].filter((l) => c.counts[l]).map((l) => `${c.counts[l]} ${words[l]}`);
  return plural(c.commits, "commit") + (said.length ? ": " + said.join(", ") : "");
}

export const judged = (r) => r.verdict && r.verdict !== "fits" ? `The number is ${r.verdict === "gap" ? "not the next one" : r.verdict}; ${r.expected} would fit.` : null;

export async function releasesPage(main, tag) {
  if (tag) return onePage(main, tag);
  const book = await get("releases");
  const odd = book.releases.filter(judged).length;
  if (book.releases.length === 0) return show(main, el("h1", {}, "No releases yet"), el("p", { class: "lead" }, "Tags such as v1.0.0 become chapters here."));
  show(main,
    el("h1", {}, plural(book.releases.length, "release")),
    el("p", { class: "lead" }, odd === 0 ? "Every number fits what its commits changed." : `${odd === 1 ? "One number does" : odd + " numbers do"} not fit what the commits changed.`),
    stairs(book, book.next.tag),
    el("p", { class: "caption" }, "High steps are major versions, middle ones minor, low ones patches. A red riser breaks something."),
    el("h2", {}, "Chapters"),
    book.releases.map((r) => el("div", { class: "chapter" },
      el("span", { class: "num" }, r.chapter),
      el("a", { href: "#/releases/" + encodeURIComponent(r.tag) }, r.tag),
      el("span", { class: "date" }, day(r.date)),
      el("span", { class: "what" }, contents(r), judged(r) && [el("br"), el("em", {}, judged(r))]))));
}

async function onePage(main, tag) {
  const x = await get("release", { tag });
  show(main,
    el("h1", {}, x.tag),
    el("p", { class: "lead" }, `Chapter ${x.chapter}, ${day(x.date)}. `, x.previous ? ["Follows ", el("a", { href: "#/releases/" + encodeURIComponent(x.previous) }, x.previous), ". "] : "The first release. ", judged(x) && el("em", {}, judged(x))),
    el("div", { class: "bar" }, copyButton("Copy the notes", () => x.notes), el("a", { href: "#/releases" }, "All releases")),
    chapterBody(x));
}
