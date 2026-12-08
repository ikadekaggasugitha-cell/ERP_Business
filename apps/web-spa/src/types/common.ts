export type AppLocale = 'id' | 'en';
export type AppTheme = 'light' | 'dark';
export type AppDensity = 'compact' | 'cozy';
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

export interface PagedResult<T> {
  items: T[];
  page: PageMeta;
}

export type ListEnvelope<T> = PaginatedResponse<T>;

export interface PageQueryParams {
  page?: number;
  size?: number;
  sort?: string;
  filters?: Record<string, string | number | boolean | null | undefined>;
}
