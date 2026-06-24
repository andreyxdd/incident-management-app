import { BrowserRouter, Route, Routes } from "react-router-dom";
import { AppShell } from "./components/AppShell";
import { Dashboard } from "./pages/demo/Dashboard";
import { DemoItems } from "./pages/demo/DemoItems";
import { DemoRecords } from "./pages/demo/DemoRecords";
import { DemoLive } from "./pages/demo/DemoLive";

export default function App() {
  return (
    <BrowserRouter>
      <Routes>
        <Route element={<AppShell />}>
          <Route index element={<Dashboard />} />
          <Route path="items" element={<DemoItems />} />
          <Route path="records" element={<DemoRecords />} />
          <Route path="live" element={<DemoLive />} />
        </Route>
      </Routes>
    </BrowserRouter>
  );
}
