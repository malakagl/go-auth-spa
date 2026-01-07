export interface User {
  id: number;
  email: string;
}

export interface AuthResponse extends User {
  token: string;
}

export interface ErrorResponse {
  error: string;
}

export type ApiError = {
  message: string;
  status?: number;
};
