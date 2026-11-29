import { createRoot } from "react-dom/client";
import "./style.css";
import { Workspace } from "./features/team/Workspace";

const root = document.getElementById("root");
if (!root) {
  throw new Error("Missing application root");
}
createRoot(root).render(<Workspace />);
