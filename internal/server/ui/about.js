// Facts about the repository, its settings and the program.
import { el, show, plural, day } from "./dom.js";
import { book } from "./app.js";

const fact = (k, ...v) => [el("dt", {}, k), el("dd", {}, v)];

export function aboutPage(main) {
  const { state, config } = book;
  const shown = config.types.filter((t) => t.section).map((t) => `${t.name} (${t.section}, ${t.bump})`).join(", ");
  show(main,
    el("h1", {}, "About"),
    el("p", { class: "lead" }, "versemark reads the history of a repository from its .git folder and works out versions, notes and the changelog. It runs no other program, sends nothing and leaves the history alone."),
    el("h2", {}, "The repository"),
    el("dl", { class: "facts" }, fact("Name", state.name), fact("Branch", state.branch || "none, a commit is checked out"), fact("Commits", state.commits), fact("Links go to", state.web || "nowhere; set repository"),
      fact("Read", `${plural(state.count, "time")}, last on ${day(state.read)} at ${new Date(state.read).toLocaleTimeString("en-GB")}`), state.shallow && fact("Shallow", "Older history is missing from this clone, so releases may be, too.")),
    el("h2", {}, "The settings"),
    el("dl", { class: "facts" }, fact("Tags start with", config.prefix || "the number itself"), fact("In the notes", shown), fact("Left out", config.types.filter((t) => !t.section).map((t) => t.name).join(", ") || "nothing"),
      fact("Scopes", config.scopes?.join(", ") || "any"), fact("Before 1.0.0", `a breaking change raises the ${config.zeroMajor} number`), fact("First line", `at most ${config.maxHeader} letters`)),
    el("div", { class: "text" }, el("h2", { class: "flush" }, "At the command line"),
      el("p", {}, "Check every message as it is written, with this in ", el("code", {}, ".git/hooks/commit-msg"), ":"),
      el("pre", {}, "#!/bin/sh\nexec versemark check -message \"$1\""),
      el("p", {}, "And release:"),
      el("pre", {}, "tag=$(versemark next -tag) || exit 0\nversemark changelog -write -release\ngit commit -am \"chore: release $tag\" && git tag \"$tag\"")),
    el("p", { class: "caption" }, `versemark ${book.version}`));
}
