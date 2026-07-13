import { useEffect, useState } from "react";
import { addItem, deleteItem, getRoom, setChecked } from "./api.js";

export default function List({ code, onLeave }) {
  const [items, setItems] = useState([]);
  const [name, setName] = useState("");
  const [qty, setQty] = useState("");
  const [copied, setCopied] = useState(false);
  const [missing, setMissing] = useState(false);

  async function refresh() {
    const room = await getRoom(code);
    if (!room) {
      setMissing(true);
      return;
    }
    setItems(room.items);
  }

  // Poll so everyone sharing the code sees each other's changes.
  useEffect(() => {
    refresh();
    const id = setInterval(refresh, 2000);
    return () => clearInterval(id);
  }, [code]);

  async function add(e) {
    e.preventDefault();
    if (!name.trim()) return;
    await addItem(code, name.trim(), qty.trim());
    setName("");
    setQty("");
    refresh();
  }

  async function toggle(item) {
    // Optimistic update, then reconcile with the server.
    setItems((cur) =>
      cur.map((i) => (i.id === item.id ? { ...i, checked: !i.checked } : i))
    );
    await setChecked(item.id, !item.checked);
  }

  async function remove(item) {
    setItems((cur) => cur.filter((i) => i.id !== item.id));
    await deleteItem(item.id);
  }

  function copyCode() {
    navigator.clipboard?.writeText(code);
    setCopied(true);
    setTimeout(() => setCopied(false), 1500);
  }

  if (missing) {
    return (
      <div className="list">
        <p className="error">This list no longer exists.</p>
        <button onClick={onLeave}>Back</button>
      </div>
    );
  }

  const remaining = items.filter((i) => !i.checked).length;

  return (
    <div className="list">
      <div className="code-bar">
        <span className="code-label">Share code</span>
        <button className="code" onClick={copyCode} title="Click to copy">
          {code} {copied ? "✓" : "⧉"}
        </button>
      </div>

      <form onSubmit={add} className="add">
        <input
          placeholder="Add an item…"
          value={name}
          onChange={(e) => setName(e.target.value)}
        />
        <input
          className="qty"
          placeholder="qty"
          value={qty}
          onChange={(e) => setQty(e.target.value)}
        />
        <button type="submit">Add</button>
      </form>

      <ul className="items">
        {items.map((item) => (
          <li key={item.id} className={item.checked ? "done" : ""}>
            <label>
              <input
                type="checkbox"
                checked={item.checked}
                onChange={() => toggle(item)}
              />
              <span className="name">{item.name}</span>
              {item.quantity && <span className="qty-tag">{item.quantity}</span>}
            </label>
            <button className="del" onClick={() => remove(item)} aria-label="delete">
              ×
            </button>
          </li>
        ))}
      </ul>

      {items.length === 0 ? (
        <p className="muted">Nothing here yet — add the first item.</p>
      ) : (
        <p className="muted">{remaining} left to buy</p>
      )}
    </div>
  );
}
