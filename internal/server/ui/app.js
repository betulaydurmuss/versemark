// Finds the page for the address and draws it again when the repository
// changes.
import { el, show } from "./dom.js";
import { get, listen } from "./api.js";
import { nextPage } from "./next.js";
import { releasesPage } from "./releases.js";
import { commitsPage } from "./commits.js";
import { changelogPage } from "./changelog.js";
import { messagePage } from "./message.js";
import { rulesPage } from "./rules.js";
import { aboutPage } from "./about.js";

export const book = { state: {}, config: { types: [] }, version: "" };

const pages = [
  ["next", "Next", nextPage],
  ["releases", "Releases", releasesPage],
  ["commits", "Commits", commitsPage],
  ["changelog", "Changelog", changelogPage],
  ["message", "Message", messagePage],
  ["rules", "Rules", rulesPage],
  ["about", "About", aboutPage],
];

const $ = (id) => document.getElementById(id);
const main = $("main");
let online = true, trouble = "";

function notice() {
  const text = !online ? "The server does not answer. Trying again." : trouble || (book.state.error ? "The repository could not be read again: " + book.state.error : "");
  $("notice").textContent = text;
  $("notice").hidden = !text;
}

function frame(name) {
  show($("book"), book.state.name, book.state.branch ? `, ${book.state.branch}` : "");
  show($("nav"), pages.map(([id, title]) => el("a", { href: "#/" + id, "aria-current": id === name ? "page" : null }, title)));
  show($("foot"), `versemark ${book.version}`, book.mode === "demo" ? ", showing a made-up repository" : "", book.state.shallow ? ", from a shallow clone: older releases may be missing" : "");
}

async function draw(moved) {
  const [name, arg] = location.hash.replace(/^#\/?/, "").split("/");
  const page = pages.find(([id]) => id === name) ?? pages[0];
  frame(page[0]);
  document.title = `${page[1]} - versemark`;
  trouble = "";
  try {
    await page[2](main, arg ? decodeURIComponent(arg) : "");
  } catch (e) {
    trouble = e.message;
    if (moved) show(main);
  }
  notice();
  if (moved && !(page[0] === "rules" && arg)) scrollTo(0, 0);
}

async function load() {
  const m = await get("meta");
  Object.assign(book, { state: m.state, config: m.config, version: m.version, mode: m.mode });
}

addEventListener("hashchange", () => { draw(true); main.focus({ preventScroll: true }); });
try {
  await load();
  await draw(true);
} catch (e) {
  trouble = e.message;
  notice();
}
listen(async (state) => {
  if (state.count === book.state.count && state.read === book.state.read) return;
  await load();
  // A message that is being written is not taken away.
  if (location.hash.startsWith("#/message")) { frame("message"); notice(); } else draw(false);
}, (ok) => { online = ok; notice(); });
