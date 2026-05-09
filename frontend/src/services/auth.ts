import api from './api';

export interface LoginRequest {
  username: string;
  password: string;
}

export interface RegisterRequest {
  username: string;
  password: string;
  name: string;
  phone?: string;
  email?: string;
}

export interface User {
  id: string;
  username: string;
  name: string;
  phone?: string;
  email?: string;
  avatar?: string;
  status: string;
  is_super_admin: boolean;
  roles?: string[];
  created_at: string;
  updated_at: string;
}

export interface LoginResponse {
  token: string;
  user: User;
}

export interface ApiResponse<T> {
  code: number;
  message: string;
  data?: T;
}

export const login = async (credentials: LoginRequest): Promise<LoginResponse> => {
  const response = await api.post('/auth/login', credentials) as unknown as ApiResponse<LoginResponse>;
  return response.data as LoginResponse;
};

export const register = async (data: RegisterRequest): Promise<User> => {
  const response = await api.post('/auth/register', data) as unknown as ApiResponse<User>;
  return response.data as User;
};

export const getProfile = async (): Promise<User> => {
  const response = await api.get('/profile') as unknown as ApiResponse<User>;
  return response.data as User;
};

export const saveAuth = (token: string, user: User) => {
  localStorage.setItem('token', token);
  localStorage.setItem('user', JSON.stringify(user));
};

export const clearAuth = () => {
  localStorage.removeItem('token');
  localStorage.removeItem('user');
};

export const getToken = (): string | null => {
  return localStorage.getItem('token');
};

export const getCurrentUser = (): User | null => {
  const userStr = localStorage.getItem('user');
  if (userStr) {
    return JSON.parse(userStr);
  }
  return null;
};

export const isAuthenticated = (): boolean => {
  return !!getToken();
};

export const hasRole = (roles: string[]): boolean => {
  const user = getCurrentUser();
  if (!user || !user.roles) {
    return false;
  }
  return roles.some(role => user.roles?.includes(role));
};
