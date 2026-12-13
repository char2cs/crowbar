const ENTRIES = ["notes", "tab", "confirm"];
const OWN_ID = "panel";

const entry = ENTRIES.find((name) => name === location.hash.slice(1)) ?? ENTRIES[0];
document.getElementById("app").textContent = entry;

export async function ping() {
  const response = await fetch(`/v1/ext/${OWN_ID}/action`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ id: "panel.ping", origin: "page" }),
  });
  return response.json();
}
