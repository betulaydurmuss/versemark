// The rules for messages, each with an example.
import { el, show } from "./dom.js";
import { get } from "./api.js";
import { setDraft } from "./message.js";

const ranks = [["bad", "To be mended", "The changelog or the version would come out wrong."], ["warn", "Stumbling blocks", "People will stop at these."], ["info", "Matters of style", "Worth a look, never a reason to stop."]];

export async function rulesPage(main, code) {
  const rules = await get("rules");
  show(main, el("h1", {}, `${rules.length} rules`), el("p", { class: "lead" }, "For messages after Conventional Commits. Types, scopes and the longest first line come from ", el("code", {}, ".versemark.json"), "."),
    ranks.map(([level, title, why], i) => [
      el("h2", {}, title), el("p", { class: "lead soft" }, why),
      rules.filter((r) => r.level === level).map((r, k) => {
        return el("div", { class: "verse", id: "rule-" + r.code }, el("span", { class: "num" }, `${i + 1}:${k + 1}`),
          el("div", {}, r.title, ". ", el("span", { class: "soft" }, r.why, " ", el("code", {}, r.code)),
            el("dl", { class: "pair" }, el("dt", {}, "not"), el("dd", {}, el("pre", {}, r.bad)), el("dt", {}, "but"), el("dd", {}, el("pre", {}, r.good)),
              el("dt", {}, ""), el("dd", {}, el("a", { href: "#/message", onclick: () => setDraft(r.bad) }, "Try it")))));
      }),
    ]));
  if (code) document.getElementById("rule-" + code)?.scrollIntoView({ block: "center" });
}
