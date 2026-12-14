import { request } from "@crowbar/pane-sdk";

const ENTRIES = ["notes", "tab", "confirm"];
const PING_ACTION = "panel.ping";

const entry = ENTRIES.find((name) => name === location.hash.slice(1)) ?? ENTRIES[0];
document.getElementById("app").textContent = entry;

export function ping() {
  return request(PING_ACTION, {});
}
