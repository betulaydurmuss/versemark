// Small helpers for building the page. Text from commits only ever enters it
// as text nodes and attributes.

const SVG = "http://www.w3.org/2000/svg";

function fill(node, attrs, kids) {
  for (const [k, v] of Object.entries(attrs ?? {})) {
    if (v === null || v === undefined || v === false) continue;
    if (k.startsWith("on")) node.addEventListener(k.slice(2), v);
    else if (k in node && typeof v !== "string") node[k] = v;
    else node.setAttribute(k, v === true ? "" : v);
  }
  for (const kid of kids.flat(9)) {
    if (kid === null || kid === undefined || kid === false) continue;
    node.append(kid instanceof Node ? kid : String(kid));
  }
  return node;
}

export const el = (tag, attrs, ...kids) => fill(document.createElement(tag), attrs, kids);

export function svg(tag, attrs, ...kids) {
  const node = document.createElementNS(SVG, tag);
  for (const [k, v] of Object.entries(attrs ?? {})) {
    if (k.startsWith("on")) node.addEventListener(k.slice(2), v);
    else if (v !== null && v !== undefined && v !== false) node.setAttribute(k, v);
  }
  node.append(...kids.flat(9).filter((k) => k !== null && k !== undefined && k !== false));
  return node;
}

export const show = (node, ...kids) => node.replaceChildren(...kids.flat(9).filter((k) => k !== null && k !== undefined && k !== false));

export const plural = (n, noun) => `${n} ${noun}${n === 1 ? "" : "s"}`;

const tip = document.getElementById("tip");

// hint shows lines beside the pointer; a line may hold text and nodes.
export function hint(event, ...lines) {
  show(tip, lines.filter(Boolean).map((l) => el("div", {}, l)));
  tip.hidden = false;
  const box = event.currentTarget?.getBoundingClientRect?.() ?? event.target.getBoundingClientRect();
  const x = event.clientX || box.left, y = event.clientY || box.bottom;
  tip.style.left = Math.max(6, Math.min(x + 14, innerWidth - tip.offsetWidth - 8)) + "px";
  tip.style.top = (y + tip.offsetHeight + 26 > innerHeight ? y - tip.offsetHeight - 10 : y + 18) + "px";
}

export const unhint = () => { tip.hidden = true; };
addEventListener("scroll", unhint, true);
addEventListener("hashchange", unhint);

// prose shows what stands in backticks as code.
export const prose = (text) => text.split(/(`[^`]+`)/).map((t) => (t.length > 2 && t.startsWith("`") && t.endsWith("`") ? el("code", {}, t.slice(1, -1)) : t));

export const day = (iso) => new Date(iso).toLocaleDateString("en-GB", { day: "numeric", month: "long", year: "numeric" });

// field puts a label beside a control.
export const field = (label, control) => el("label", { class: "field" }, el("span", {}, label), control);

// copy puts text on the clipboard and says so on the button.
export const copyButton = (label, text) => el("button", { type: "button", onclick: async (e) => {
  const b = e.currentTarget;
  try { await navigator.clipboard.writeText(text()); b.textContent = "Copied"; } catch { b.textContent = "The browser refused"; }
  setTimeout(() => { b.textContent = label; }, 1500);
} }, label);
