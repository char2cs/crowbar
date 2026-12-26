import { popShellMenu, request } from "@crowbar/pane-sdk";

const ENTRIES = ["notes", "tab", "confirm"];
const PING_ACTION = "panel.ping";
const PING_ITEM = 0;
const MENU = [{ kind: "item", label: "Ping", enabled: true }];

const entry = ENTRIES.find((name) => name === location.hash.slice(1)) ?? ENTRIES[0];
document.getElementById("app").textContent = entry;

export function ping() {
  return request(PING_ACTION, {});
}

export async function openMenu(at) {
  const path = await popShellMenu(MENU, at);
  return path?.[0] === PING_ITEM ? ping() : null;
}

document.addEventListener("contextmenu", (event) => {
  event.preventDefault();
  void openMenu({ x: event.clientX, y: event.clientY });
});
