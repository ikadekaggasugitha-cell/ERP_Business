export type AppLocale = 'id' | 'en';
export type AppTheme = 'light' | 'dark';
export type PortalMode = 'backoffice' | 'admin' | 'reporting';

export interface ApiFieldError {
  field?: string;
  issue: string;
}

export interface ApiError {
  code: string;
  message: string;
  correlationId?: string;
  details?: ApiFieldError[];
}

export interface ApiErrorResponse {
  error: ApiError;
}

export interface PageMeta {
  number: number;
  size: number;
  totalElements: number;
  totalPages: number;
}

export interface PaginatedResponse<T> {
  data: T[];
  page: PageMeta;
}

export type ListEnvelope<T> = PaginatedResponse<T>;

export interface PageQueryParams {
  page?: number;
  size?: number;
  sort?: string;
  filters?: Record<string, string | number | boolean | null | undefined>;
}

export interface MoneyValue {
  amount: string;
  currency: string;
}

export interface RealtimeEvent<T = unknown> {
  eventId: string;
  eventType: string;
  topic?: string;
  aggregateType: string;
  aggregateId: string;
  organizationId: string;
  correlationId: string;
  timestamp: string;
  payload: T;
}
