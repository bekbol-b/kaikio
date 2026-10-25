import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { BrowserRouter, Route, Routes } from "react-router";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import "./i18n";
import "./index.css";
import { ApiError } from "./api";
import { isAppHost, isStaging } from "./hosts";
import { applyTheme } from "./theme";
import LoginPage from "./pages/LoginPage";
import { ConfirmEmailPage, ForgotPage, ResetPage } from "./pages/PasswordPages";
import CabinetLayout from "./pages/cabinet/CabinetLayout";
import Split from "./pages/cabinet/Split";
import TodayPage from "./pages/cabinet/TodayPage";
import CalendarPage from "./pages/cabinet/CalendarPage";
import ClientsPage from "./pages/cabinet/ClientsPage";
import ClientPage from "./pages/cabinet/ClientPage";
import ServicesPage from "./pages/cabinet/ServicesPage";
import ProfilePage from "./pages/cabinet/ProfilePage";
import SchedulePage from "./pages/cabinet/SchedulePage";
import PhotosPage from "./pages/cabinet/PhotosPage";
import ReviewsPage from "./pages/cabinet/ReviewsPage";
import SharePage from "./pages/cabinet/SharePage";
import AccountPage from "./pages/cabinet/AccountPage";
import BookPage from "./pages/book/BookPage";
import DonePage from "./pages/book/DonePage";
import ChatsPage, { ChatPage } from "./pages/cabinet/ChatsPage";
import MyPage from "./pages/book/MyPage";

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
if (isAppHost && import.meta.env.PROD) {
  import("virtual:pwa-register").then(({ registerSW }) => registerSW({ immediate: true }));
}

applyTheme();

createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <QueryClientProvider client={queryClient}>
      {isStaging && (
        <div className="pointer-events-none fixed top-0 left-1/2 z-50 -translate-x-1/2 rounded-b-md bg-ink px-2 py-0.5 text-[10px] tracking-wider text-accent uppercase">
          staging
        </div>
      )}
      <BrowserRouter>
        <Routes>
          <Route path="/login" element={<LoginPage />} />
          <Route path="/forgot" element={<ForgotPage />} />
          <Route path="/reset" element={<ResetPage />} />
          <Route path="/confirm-email" element={<ConfirmEmailPage />} />
          <Route path="/" element={<CabinetLayout />}>
            <Route index element={<TodayPage />} />
            <Route path="calendar" element={<CalendarPage />} />
            <Route path="clients" element={<Split list={<ClientsPage />} empty="split_client" />} />
            <Route
              path="clients/:phone"
              element={<Split list={<ClientsPage />} detail={<ClientPage />} empty="split_client" />}
            />
            <Route path="services" element={<ServicesPage />} />
            <Route path="profile" element={<ProfilePage />} />
            <Route path="schedule" element={<SchedulePage />} />
            <Route path="photos" element={<PhotosPage />} />
            <Route path="reviews" element={<ReviewsPage />} />
            <Route path="share" element={<SharePage />} />
            <Route path="account" element={<AccountPage />} />
            <Route path="messages" element={<Split list={<ChatsPage />} empty="split_chat" />} />
            <Route path="messages/:id" element={<Split list={<ChatsPage />} detail={<ChatPage />} empty="split_chat" />} />
          </Route>
          <Route path="/b/:token" element={<DonePage />} />
          <Route path="/my" element={<MyPage />} />
          <Route path="/:slug" element={<BookPage />} />
        </Routes>
      </BrowserRouter>
    </QueryClientProvider>
  </StrictMode>,
);
