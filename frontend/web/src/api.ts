import i18n from "./i18n";
import type { AboutBlock, Blocks, ServiceBlock } from "./blocks";

// Types mirror the Go API in backend/internal/models.

export type Lang = "ky" | "ru" | "en";

/** A master's texts in one more language (#12); empty fields fall back to the main text. */
export interface MasterText {
  bio?: string;
  about?: Blocks<AboutBlock>;
}

/** A service's texts in one more language (#12). */
export interface ServiceText {
  name?: string;
  description?: string;
  details?: Blocks<ServiceBlock>;
}

export type Translations<T> = Partial<Record<Lang, T>>;

export interface User {
  id: number;
  email: string;
  locale: Lang;
  created_at: string;
}

export interface Master {
  id: number;
  slug: string;
  display_name: string;
  bio: string;
  about: Blocks<AboutBlock>;
  translations: Translations<MasterText>;
  phone: string;
  address: string;
  instagram: string;
  timezone: string;
  locale: Lang;
  slot_step_min: number;
  booking_horizon_days: number;
  min_notice_min: number;
  is_published: boolean;
}

export type MasterInput = Pick<
  Master,
  "slug" | "display_name" | "bio" | "phone" | "address" | "instagram" | "locale" | "slot_step_min" | "is_published"
> & { about?: Blocks<AboutBlock>; translations?: Translations<MasterText> };

export interface Service {
  id: number;
  name: string;
  description: string;
  details: Blocks<ServiceBlock>;
  translations: Translations<ServiceText>;
  price: number;
  duration_min: number;
  is_active: boolean;
  sort_order: number;
}

export type ServiceInput = Omit<Service, "id">;

export interface WorkingHours {
  weekday: number; // ISO, 1 = Monday
  start: string; // "HH:MM"
  end: string;
}

export interface TimeOff {
  id: number;
  starts_at: string;
  ends_at: string;
  reason: string;
}

export type ScheduleTemplate = "5/2" | "6/1" | "2/2" | "evening" | "custom";

/** Shift pattern: `on` working days, then `off` days off, from `start` (a working day, YYYY-MM-DD). */
export interface Cycle {
  on: number;
  off: number;
  start: string;
}

export interface Schedule {
  timezone: string;
  template: ScheduleTemplate;
  cycle: Cycle | null;
  working_hours: WorkingHours[];
  time_off: TimeOff[];
}

export type BookingStatus = "confirmed" | "cancelled_client" | "cancelled_master" | "completed" | "no_show";

export interface Booking {
  id: number;
  service_id: number | null;
  service_name: string;
  price: number;
  duration_min: number;
  client_name: string;
  client_phone: string;
  client_note: string;
  client_locale: Lang;
  starts_at: string;
  ends_at: string;
  status: BookingStatus;
  source: "online" | "manual";
  created_at: string;
  /** What the master wrote to the client when moving or cancelling. */
  master_message: string;
  /** The start before the master moved it, until the client answers. */
  moved_from: string | null;
  /** The secret of the client's page /b/<token>; only in the cabinet. */
  client_token?: string;
  /** Stars of the client's review of this visit, if they left one. */
  review_rating: number | null;
}

/** A client's rating of one visit and the master's answer. */
export interface Review {
  id: number;
  rating: number;
  text: string;
  /** Full name in the cabinet, "Айгерим К." on the public page. */
  author: string;
  /** Only in the cabinet. */
  client_phone?: string;
  service_name: string;
  created_at: string;
  reply: string;
  replied_at: string | null;
  /** Why the master hid the text, "" if shown. The public page then gets only stars, date and service. */
  hidden_reason: HideReason | "";
}

export type HideReason = "rude" | "personal" | "off_topic";

/** Every review counts, hidden ones too. The public page gets no average below 3 reviews. */
export interface RatingSummary {
  average: number | null;
  count: number;
}

export interface ReviewPage {
  reviews: Review[];
  more: boolean;
}

export interface ManualBookingInput {
  service_id: number;
  starts_at: string; // "YYYY-MM-DDTHH:MM" in the master's timezone
  client_name: string;
  client_phone: string;
  client_note: string;
}

/** One phone number from the master's bookings. */
export interface Client {
  phone: string;
  name: string;
  bookings: number;
  visits: number;
  no_shows: number;
  spent: number;
  first_at: string;
  last_visit: string | null;
  next_at: string | null;
  note: string;
}

/** A photo of the master's work; `url` is served by the API. */
export interface Photo {
  id: number;
  url: string;
  width: number;
  height: number;
}

export interface PublicMaster {
  slug: string;
  display_name: string;
  bio: string;
  about: Blocks<AboutBlock>;
  translations: Translations<MasterText>;
  phone: string;
  address: string;
  instagram: string;
  timezone: string;
  locale: Lang;
  services: Service[];
  photos: Photo[];
  rating: RatingSummary;
  /** The newest few visible reviews. */
  reviews: Review[];
}

/** A stretch of a day in minutes from midnight, [start, end). */
export interface Span {
  start: number;
  end: number;
}

export interface DaySlots {
  date: string;
  slots: { time: string; starts_at: string }[];
  open: Span[]; // working hours
  busy: Span[]; // taken parts of them
}

export interface ClientBooking extends Booking {
  cancel_token: string;
  master_name: string;
  master_slug: string;
  master_phone: string;
  address: string;
  timezone: string;
  review: Review | null;
  /** The visit happened recently and has no review yet. */
  can_review: boolean;
  /** The bot's username for "Remind me in Telegram"; "" when there is no bot. */
  telegram_bot: string;
  /** Reminders for this booking already go to a Telegram chat. */
  telegram: boolean;
}

export class ApiError extends Error {
  constructor(
    public status: number,
    public code: string,
    message: string,
  ) {
    super(message);
  }
}

const TOKEN_KEY = "kaikio_token";

export function getToken(): string | null {
  try {
    return localStorage.getItem(TOKEN_KEY);
  } catch {
    return null;
  }
}

export function setToken(token: string | null) {
  try {
    if (token) localStorage.setItem(TOKEN_KEY, token);
    else localStorage.removeItem(TOKEN_KEY);
  } catch {
    // storage blocked: the session just won't survive a reload
  }
}

// The client's own session from "Sign in with Telegram"; separate from the master's.
const CLIENT_SESSION_KEY = "kaikio_client_session";

export function getClientToken(): string | null {
  try {
    return localStorage.getItem(CLIENT_SESSION_KEY);
  } catch {
    return null;
  }
}

export function setClientToken(token: string | null) {
  try {
    if (token) localStorage.setItem(CLIENT_SESSION_KEY, token);
    else localStorage.removeItem(CLIENT_SESSION_KEY);
  } catch {
    // storage blocked: the client signs in again next time
  }
}

/** One booking in the client's "My bookings". */
export interface MyBooking {
  service_id: number | null;
  service_name: string;
  price: number;
  starts_at: string;
  ends_at: string;
  status: BookingStatus;
  cancel_token: string;
  master_name: string;
  master_slug: string;
  address: string;
  timezone: string;
}

/** A message in a booking's chat (#11). */
export interface Message {
  id: number;
  author: "client" | "master";
  body: string;
  created_at: string;
  /** When the other side saw it. */
  read_at: string | null;
}

/** One booking's conversation in the cabinet. */
export interface Chat {
  booking_id: number;
  client_name: string;
  service_name: string;
  starts_at: string;
  status: BookingStatus;
  last_author: "client" | "master";
  last_body: string;
  last_at: string;
  unread: number;
}

async function request<T>(method: string, path: string, body?: unknown): Promise<T> {
  const headers: Record<string, string> = { "X-Lang": i18n.language };
  // A FormData body (a photo upload) sets its own multipart Content-Type.
  const form = body instanceof FormData;
  if (body !== undefined && !form) headers["Content-Type"] = "application/json";
  const token = getToken();
  if (token) headers.Authorization = `Bearer ${token}`;
  const clientToken = getClientToken();
  if (clientToken) headers["X-Client-Token"] = clientToken;

  const res = await fetch(path, {
    method,
    headers,
    body: body === undefined ? undefined : form ? body : JSON.stringify(body),
  });
  if (res.status === 204) return undefined as T;
  const data = await res.json().catch(() => ({}));
  if (!res.ok) {
    // The session ended: expired, or the password or email was changed on
    // another device. Back to sign-in instead of an error on every screen.
    if (res.status === 401 && token && data.error === "token_invalid") {
      setToken(null);
      location.replace("/login");
    }
    if (res.status === 401 && clientToken && path.startsWith("/api/client/")) setClientToken(null);
    throw new ApiError(res.status, data.error ?? "internal", data.message ?? i18n.t("error_generic"));
  }
  return data as T;
}

export const api = {
  register: (email: string, password: string, locale: string) =>
    request<{ token: string; user: User }>("POST", "/api/register", { email, password, locale }),
  login: (email: string, password: string) => request<{ token: string; user: User }>("POST", "/api/login", { email, password }),
  forgotPassword: (email: string) => request<void>("POST", "/api/password/forgot", { email }),
  resetPassword: (token: string, password: string) =>
    request<{ token: string; user: User }>("POST", "/api/password/reset", { token, password }),

  me: () => request<User>("GET", "/api/me"),
  // Returns a fresh token: the change signs out every other device.
  changePassword: (current_password: string, new_password: string) =>
    request<{ token: string; user: User }>("POST", "/api/me/password", { current_password, new_password }),
  // Only sends a confirmation link to the new address.
  changeEmail: (email: string, password: string) =>
    request<{ pending_email: string }>("POST", "/api/me/email", { email, password }),
  confirmEmail: (token: string) => request<{ token: string; user: User }>("POST", "/api/email/confirm", { token }),

  master: () => request<Master>("GET", "/api/master"),
  saveMaster: (m: MasterInput) => request<Master>("PUT", "/api/master", m),

  services: () => request<Service[]>("GET", "/api/master/services"),
  createService: (s: ServiceInput) => request<Service>("POST", "/api/master/services", s),
  updateService: (id: number, s: ServiceInput) => request<Service>("PUT", `/api/master/services/${id}`, s),
  deleteService: (id: number) => request<void>("DELETE", `/api/master/services/${id}`),

  schedule: () => request<Schedule>("GET", "/api/master/schedule"),
  saveHours: (body: Pick<Schedule, "working_hours" | "template" | "cycle">) =>
    request<Schedule>("PUT", "/api/master/schedule/hours", body),
  addTimeOff: (starts_at: string, ends_at: string, reason: string) =>
    request<TimeOff>("POST", "/api/master/time-off", { starts_at, ends_at, reason }),
  deleteTimeOff: (id: number) => request<void>("DELETE", `/api/master/time-off/${id}`),

  bookings: (from: string, to: string) => request<Booking[]>("GET", `/api/master/bookings?from=${from}&to=${to}`),
  setBookingStatus: (id: number, status: BookingStatus, message = "") =>
    request<Booking>("PATCH", `/api/master/bookings/${id}`, { status, message }),
  moveBooking: (id: number, starts_at: string, message: string) =>
    request<Booking>("POST", `/api/master/bookings/${id}/move`, { starts_at, message }),
  createBooking: (b: ManualBookingInput) => request<Booking>("POST", "/api/master/bookings", b),

  photos: () => request<Photo[]>("GET", "/api/master/photos"),
  uploadPhoto: (photo: Blob) => {
    const form = new FormData();
    form.append("photo", photo, "photo.jpg");
    return request<Photo>("POST", "/api/master/photos", form);
  },
  orderPhotos: (ids: number[]) => request<Photo[]>("PUT", "/api/master/photos/order", { ids }),
  deletePhoto: (id: number) => request<void>("DELETE", `/api/master/photos/${id}`),

  telegram: () => request<{ bot: string; connected: boolean }>("GET", "/api/master/telegram"),
  linkTelegram: () => request<{ url: string }>("POST", "/api/master/telegram/link"),
  unlinkTelegram: () => request<void>("DELETE", "/api/master/telegram"),
  reviews: (before = 0) => request<ReviewPage & { rating: RatingSummary }>("GET", `/api/master/reviews?before=${before}`),
  updateReview: (id: number, change: { reply?: string; hidden_reason?: HideReason | "" }) =>
    request<Review>("PATCH", `/api/master/reviews/${id}`, change),

  clients: () => request<Client[]>("GET", "/api/master/clients"),
  chats: () => request<Chat[]>("GET", "/api/master/chats"),
  bookingMessages: (id: number) => request<Message[]>("GET", `/api/master/bookings/${id}/messages`),
  sendBookingMessage: (id: number, body: string) => request<Message>("POST", `/api/master/bookings/${id}/messages`, { body }),
  client: (phone: string) =>
    request<{ client: Client; bookings: Booking[] }>("GET", `/api/master/clients/${encodeURIComponent(phone)}`),
  saveClientNote: (phone: string, note: string) =>
    request<{ note: string }>("PUT", `/api/master/clients/${encodeURIComponent(phone)}/note`, { note }),

  publicMaster: (slug: string) => request<PublicMaster>("GET", `/api/public/masters/${encodeURIComponent(slug)}`),
  slots: (slug: string, serviceId: number, date: string, days: number) =>
    request<{ timezone: string; days: DaySlots[] }>(
      "GET",
      `/api/public/masters/${encodeURIComponent(slug)}/slots?service_id=${serviceId}&date=${date}&days=${days}`,
    ),
  book: (
    slug: string,
    b: { service_id: number; starts_at: string; client_name: string; client_phone: string; client_note: string; locale: string },
  ) => request<ClientBooking>("POST", `/api/public/masters/${encodeURIComponent(slug)}/bookings`, b),
  clientBooking: (token: string) => request<ClientBooking>("GET", `/api/public/bookings/${token}`),
  cancelClientBooking: (token: string) => request<ClientBooking>("POST", `/api/public/bookings/${token}/cancel`),
  clientMessages: (token: string) => request<Message[]>("GET", `/api/public/bookings/${token}/messages`),
  sendClientMessage: (token: string, body: string) =>
    request<Message>("POST", `/api/public/bookings/${token}/messages`, { body }),
  acceptClientBooking: (token: string) => request<ClientBooking>("POST", `/api/public/bookings/${token}/accept`),
  reviewClientBooking: (token: string, rating: number, text: string) =>
    request<ClientBooking>("POST", `/api/public/bookings/${token}/review`, { rating, text }),
  publicReviews: (slug: string, before = 0) =>
    request<ReviewPage>("GET", `/api/public/masters/${encodeURIComponent(slug)}/reviews?before=${before}`),
  startClientLogin: () => request<{ code: string; secret: string; url: string }>("POST", "/api/client/login"),
  // 202 (pending) has no token yet.
  checkClientLogin: (code: string, secret: string) =>
    request<{ status?: "pending"; token?: string; phone?: string }>("POST", "/api/client/login/check", { code, secret }),
  clientMe: () => request<{ phone: string; name: string }>("GET", "/api/client/me"),
  clientBookings: () => request<MyBooking[]>("GET", "/api/client/bookings"),
  clientLogout: () => request<void>("POST", "/api/client/logout"),
  rescheduleClientBooking: (token: string, starts_at: string) =>
    request<ClientBooking>("POST", `/api/public/bookings/${token}/reschedule`, { starts_at }),
};
