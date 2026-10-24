import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { BrowserRouter, Route, Routes } from "react-router";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import "./i18n";
import "./index.css";
import { ApiError } from "./api";
import LoginPage from "./pages/LoginPage";
import CabinetLayout from "./pages/CabinetLayout";
import BookingsPage from "./pages/BookingsPage";
import ServicesPage from "./pages/ServicesPage";
import SchedulePage from "./pages/SchedulePage";
import ProfilePage from "./pages/ProfilePage";
import BookPage from "./pages/BookPage";
import ClientBookingPage from "./pages/ClientBookingPage";

const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      retry: (count, err) => !(err instanceof ApiError && err.status < 500) && count < 2,
      refetchOnWindowFocus: true,
    },
  },
});

// The service worker belongs to the cabinet (app.kaikio.com); the client
// booking page on kaikio.com stays a plain page.
const isLandingHost = /^(www\.)?kaikio\.com$/.test(location.hostname) || location.port === "3000";
if (!isLandingHost && import.meta.env.PROD) {
  import("virtual:pwa-register").then(({ registerSW }) => registerSW({ immediate: true }));
}

createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <QueryClientProvider client={queryClient}>
      <BrowserRouter>
        <Routes>
          <Route path="/login" element={<LoginPage />} />
          <Route path="/" element={<CabinetLayout />}>
            <Route index element={<BookingsPage />} />
            <Route path="services" element={<ServicesPage />} />
            <Route path="schedule" element={<SchedulePage />} />
            <Route path="profile" element={<ProfilePage />} />
          </Route>
          <Route path="/b/:token" element={<ClientBookingPage />} />
          <Route path="/:slug" element={<BookPage />} />
        </Routes>
      </BrowserRouter>
    </QueryClientProvider>
  </StrictMode>,
);
