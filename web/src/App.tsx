import { BrowserRouter, Navigate, Route, Routes } from "react-router-dom";
import { AppLayout } from "@/components/layout/AppLayout";
import { RequireConnected } from "@/components/RequireConnected";
import { ThemeProvider } from "@/lib/theme";
import { ApplicationDetailPage } from "@/pages/ApplicationDetailPage";
import { ApplicationsListPage } from "@/pages/ApplicationsListPage";
import { ConnectPage } from "@/pages/ConnectPage";
import { SettingsPage } from "@/pages/SettingsPage";

export default function App() {
  return (
    <ThemeProvider>
      <BrowserRouter>
        <Routes>
          <Route path="/connect" element={<ConnectPage />} />
          <Route element={<RequireConnected />}>
            <Route element={<AppLayout />}>
              <Route index element={<ApplicationsListPage />} />
              <Route path="applications" element={<Navigate to="/" replace />} />
              <Route path="board" element={<Navigate to="/" replace />} />
              <Route path="applications/:id" element={<ApplicationDetailPage />} />
              <Route path="settings" element={<SettingsPage />} />
            </Route>
          </Route>
          <Route path="*" element={<Navigate to="/" replace />} />
        </Routes>
      </BrowserRouter>
    </ThemeProvider>
  );
}
