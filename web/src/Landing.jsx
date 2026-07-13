import { useState } from "react";

export default function Landing({ onCreate, onJoin }) {
  const [code, setCode] = useState("");
  const [error, setError] = useState(null);

  async function join(e) {
    e.preventDefault();
    setError(null);
    try {
      await onJoin(code.trim().toUpperCase());
    } catch (err) {
      setError(err.message);
    }
  }

  return (
    <div className="landing">
      <p className="lead">Make a grocery list, share the code, shop together.</p>

      <button className="primary big" onClick={onCreate}>
        Create a new list
      </button>

      <div className="divider">or</div>

      <form onSubmit={join} className="join">
        <input
          placeholder="Enter a code"
          value={code}
          maxLength={6}
          onChange={(e) => setCode(e.target.value)}
        />
        <button type="submit">Join</button>
      </form>
      {error && <p className="error">{error}</p>}
    </div>
  );
}
