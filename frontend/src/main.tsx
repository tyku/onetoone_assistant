import { createRoot } from "react-dom/client";
import "./style.css";

function App() {
  return (
    <main>
      <h1>Встречи 1:1</h1>
      <p>Локальная база готова к работе.</p>
    </main>
  );
}

const root = document.getElementById("root");
if (!root) {
  throw new Error("Missing application root");
}
createRoot(root).render(<App />);
