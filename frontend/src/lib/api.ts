const API_BASE_URL = 'http://localhost:8080/api';

export interface RegisterRequest {
	username: string;
	email: string;
	password: string;
	confirm_password: string;
}

export interface LoginRequest {
	username: string;
	password: string;
}

export interface LoginResponse {
	token: string;
	username: string;
	message: string;
}

export interface APIResponse {
	success: boolean;
	message: string;
	data?: LoginResponse;
	error?: string;
}

export class AuthService {
	static async register(data: RegisterRequest): Promise<APIResponse> {
		try {
			const response = await fetch(`${API_BASE_URL}/register`, {
				method: 'POST',
				headers: {
					'Content-Type': 'application/json',
				},
				body: JSON.stringify(data),
			});

			const result = await response.json();
			return result;
		} catch (error) {
			return {
				success: false,
				message: 'Error de conexión',
				error: error instanceof Error ? error.message : 'Error desconocido',
			};
		}
	}

	static async login(data: LoginRequest): Promise<APIResponse> {
		try {
			const response = await fetch(`${API_BASE_URL}/login`, {
				method: 'POST',
				headers: {
					'Content-Type': 'application/json',
				},
				body: JSON.stringify(data),
			});

			const result = await response.json();
			return result;
		} catch (error) {
			return {
				success: false,
				message: 'Error de conexión',
				error: error instanceof Error ? error.message : 'Error desconocido',
			};
		}
	}

	static saveToken(token: string): void {
		localStorage.setItem('auth_token', token);
	}

	static getToken(): string | null {
		return localStorage.getItem('auth_token');
	}

	static removeToken(): void {
		localStorage.removeItem('auth_token');
	}

	static isAuthenticated(): boolean {
		return !!this.getToken();
	}
} 