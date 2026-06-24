import { BrowserRouter, Route, Routes } from "react-router-dom";
import { AppShell } from "./components/AppShell";
import { IncidentsListPage } from "./pages/incidents/IncidentsListPage";
import { CreateIncidentPage } from "./pages/incidents/CreateIncidentPage";
import { IncidentDetailPage } from "./pages/incidents/IncidentDetailPage";

export default function App() {
  return (
    <BrowserRouter>
      <Routes>
        <Route element={<AppShell />}>
          <Route index element={<IncidentsListPage />} />
          <Route path="incidents" element={<IncidentsListPage />} />
          <Route path="incidents/new" element={<CreateIncidentPage />} />
          <Route path="incidents/:id" element={<IncidentDetailPage />} />
        </Route>
      </Routes>
    </BrowserRouter>
  );
}
