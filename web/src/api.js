const base = "/api";

export async function createRoom() {
  const res = await fetch(`${base}/rooms`, { method: "POST" });
  if (!res.ok) throw new Error("could not create list");
  return res.json();
}

export async function getRoom(code) {
  const res = await fetch(`${base}/rooms/${code}`);
  if (res.status === 404) return null;
  if (!res.ok) throw new Error("could not load list");
  return res.json();
}

export async function addItem(code, name, quantity) {
  const res = await fetch(`${base}/rooms/${code}/items`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ name, quantity }),
  });
  if (!res.ok) throw new Error("could not add item");
  return res.json();
}

export async function setChecked(id, checked) {
  await fetch(`${base}/items/${id}`, {
    method: "PATCH",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ checked }),
  });
}

export async function deleteItem(id) {
  await fetch(`${base}/items/${id}`, { method: "DELETE" });
}
