import { useEffect, useState } from "react";
import { createRoom, getRoom } from "./api.js";
import Landing from "./Landing.jsx";
import List from "./List.jsx";

// Room code lives in the URL hash (#/ABC123) so a list is shareable by link.
function codeFromHash() {
  const m = window.location.hash.match(/^#\/([A-Za-z0-9]+)/);
  return m ? m[1].toUpperCase() : null;
}

export default function App() {
  const [code, setCode] = useState(codeFromHash());

  useEffect(() => {
    const onHash = () => setCode(codeFromHash());
    window.addEventListener("hashchange", onHash);
    return () => window.removeEventListener("hashchange", onHash);
  }, []);

  function open(c) {
    window.location.hash = `/${c}`;
  }

  async function onCreate() {
    const { code } = await createRoom();
    open(code);
  }

  async function onJoin(c) {
    const room = await getRoom(c);
    if (!room) throw new Error("No list with that code");
    open(c);
  }

  return (
    <main>
      <h1 onClick={() => (window.location.hash = "")} className="title">
        🛒 grocer
      </h1>
      {code ? (
        <List code={code} onLeave={() => (window.location.hash = "")} />
      ) : (
        <Landing onCreate={onCreate} onJoin={onJoin} />
      )}
    </main>
  );
}
