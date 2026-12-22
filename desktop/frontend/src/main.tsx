import React from "react";
import { createRoot } from "react-dom/client";
import "@fontsource-variable/outfit";
import "@fontsource-variable/plus-jakarta-sans";
import "@fontsource/dancing-script/600.css";
import "./style.css";
import App from "./App";
import { initApi } from "./api/client";

const container = document.getElementById("root");
const root = createRoot(container!);

initApi().finally(() => {
  root.render(
    <React.StrictMode>
      <App />
    </React.StrictMode>,
  );
});
