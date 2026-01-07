import { AuthResponse, User, ErrorResponse, ApiError } from '../types/auth.types';

const API_BASE = (import.meta.env.VITE_API_BASE_URL as string) || 'http://localhost:8080';

export class ApiClient {
  private async request<T>(
    endpoint: string,
    options: RequestInit = {}
  ): Promise<T> {
    const token = localStorage.getItem('token');

    const config: RequestInit = {
      ...options,
      headers: {
        'Content-Type': 'application/json',
        ...(token && { Authorization: `Bearer ${token}` }),
        ...options.headers,
      },
    };

    try {
      const response = await fetch(`${API_BASE}${endpoint}`, config);
      const data = await response.json();

      if (!response.ok) {
        const error = data as ErrorResponse;
        throw {
          message: error.error || 'Request failed',
          status: response.status,
        } as ApiError;
      }

      return data as T;
    } catch (error) {
      if ((error as ApiError).message) {
        throw error;
      }
      throw {
        message: 'Network error. Please check your connection.',
      } as ApiError;
    }
  }

  async signUp(email: string, password: string): Promise<AuthResponse> {
    return this.request<AuthResponse>('/api/auth/signup', {
      method: 'POST',
      body: JSON.stringify({ email, password }),
    });
  }

  async signIn(email: string, password: string): Promise<AuthResponse> {
    return this.request<AuthResponse>('/api/auth/signin', {
      method: 'POST',
      body: JSON.stringify({ email, password }),
    });
  }

  async getMe(): Promise<User> {
    return this.request<User>('/api/me');
  }

  async signOut(): Promise<void> {
    await this.request('/api/auth/signout', { method: 'POST' });
  }
}

export const api = new ApiClient();
