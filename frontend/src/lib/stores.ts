import { writable } from 'svelte/store';
import { AuthService } from './api';

export interface User {
	username: string;
	token: string;
}

function createAuthStore() {
	const { subscribe, set, update } = writable<User | null>(null);

	return {
		subscribe,
		login: (user: User) => {
			AuthService.saveToken(user.token);
			set(user);
		},
		logout: () => {
			AuthService.removeToken();
			set(null);
		},
		initialize: () => {
			const token = AuthService.getToken();
			if (token) {
				// En un caso real, aquí validarías el token con el backend
				// Por ahora, asumimos que si hay token, el usuario está autenticado
				set({ username: 'Usuario', token });
			}
		}
	};
}

export const authStore = createAuthStore(); 