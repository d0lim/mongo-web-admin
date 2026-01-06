import type { LoginInput, LoginResponse, User, ApiResponse } from '../types';

const BASE_URL = '/api/v1';

export async function login(input: LoginInput): Promise<ApiResponse<LoginResponse>> {
  const response = await fetch(`${BASE_URL}/auth/login`, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
    },
    credentials: 'include',
    body: JSON.stringify(input),
  });
  return response.json();
}

export async function logout(): Promise<ApiResponse<{ message: string }>> {
  const response = await fetch(`${BASE_URL}/auth/logout`, {
    method: 'POST',
    credentials: 'include',
  });
  return response.json();
}

export async function getMe(token: string): Promise<ApiResponse<User>> {
  const response = await fetch(`${BASE_URL}/auth/me`, {
    method: 'GET',
    headers: {
      'Authorization': `Bearer ${token}`,
    },
    credentials: 'include',
  });
  return response.json();
}
