// The staircase of versions: every release is a step, as high as the number
// it raised. Red risers are releases that break something.
import { el, svg, hint, unhint, plural, day } from "./dom.js";

const RISE = { major: 46, minor: 20, patch: 8, none: 8 };
const MOST = 30;

export function stairs(book, nextTag) {
  const steps = [...book.releases].reverse().slice(-MOST);
  const list = steps.map((r, i) => ({ tag: r.tag, rise: RISE[r.step], breaks: r.level === "major", big: i === 0 || r.step !== "patch" && r.step !== "none", r }));
  if (nextTag) {
    const kind = /-/.test(nextTag) ? "patch" : /\.0\.0$/.test(nextTag) ? "major" : /\.0$/.test(nextTag) ? "minor" : "patch";
    list.push({ tag: nextTag, rise: RISE[kind], breaks: book.next.level === "major", big: true, open: true });
  }
  if (list.length === 0) return null;
  const w = Math.max(44, Math.min(74, Math.floor(700 / list.length)));
  const total = list.reduce((n, s) => n + s.rise, 0), height = total + 34, width = w * list.length + 10;
  let y = height - 6;
  const marks = list.map((s, i) => {
    const x = 4 + i * w, from = y;
    y -= s.rise;
    const open = s.open ? " open" : "";
    const tell = (e) => hint(e, s.tag, s.open ? "not out yet" : `${day(s.r.date)}, ${plural(s.r.commits, "commit")}`, s.r?.verdict && s.r.verdict !== "fits" ? `number ${s.r.verdict}, ${s.r.expected} would fit` : null);
    return svg("a", { href: s.open ? "#/next" : "#/releases/" + encodeURIComponent(s.tag), "aria-label": s.tag, onpointermove: tell, onpointerleave: unhint, onfocus: tell, onblur: unhint },
      svg("rect", { class: "hit", x, y: Math.max(0, y - 22), width: w, height: height - Math.max(0, y - 22) }),
      svg("line", { class: "rise" + (s.breaks ? " breaks" : "") + open, x1: x, x2: x, y1: from + 1, y2: y - 1 }),
      svg("line", { class: "run" + open, x1: x, x2: x + w, y1: y, y2: y }),
      svg("text", { x: x + 4, y: y - 6, class: s.big ? "" : "minor" }, s.big ? s.tag : s.tag.replace(/^.*\./, ".")));
  });
  const box = el("div", { class: "stairs" }, svg("svg", { width, height, viewBox: `0 0 ${width} ${height}`, role: "group", "aria-label": "Releases as steps" }, marks));
  requestAnimationFrame(() => { box.scrollLeft = box.scrollWidth; });
  return box;
}
