<script lang="ts">
	import { AuthService, type RegisterRequest } from '../api';
	import { authStore } from '../stores';

	let username = '';
	let email = '';
	let password = '';
	let confirmPassword = '';
	let loading = false;
	let error = '';
	let success = '';

	async function handleSubmit() {
		// Validaciones del lado del cliente
		if (!username.trim() || !email.trim() || !password || !confirmPassword) {
			error = 'Todos los campos son obligatorios';
			return;
		}

		if (password !== confirmPassword) {
			error = 'Las contraseñas no coinciden';
			return;
		}

		if (password.length < 6) {
			error = 'La contraseña debe tener al menos 6 caracteres';
			return;
		}

		// Validación básica de email
		const emailRegex = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;
		if (!emailRegex.test(email)) {
			error = 'Por favor ingresa un email válido';
			return;
		}

		loading = true;
		error = '';
		success = '';

		try {
			const data: RegisterRequest = {
				username: username.trim(),
				email: email.trim(),
				password,
				confirm_password: confirmPassword
			};

			const response = await AuthService.register(data);

			if (response.success) {
				success = response.message;
				// Limpiar formulario
				username = '';
				email = '';
				password = '';
				confirmPassword = '';
			} else {
				error = response.message;
			}
		} catch (err) {
			error = 'Error de conexión. Por favor intenta de nuevo.';
		} finally {
			loading = false;
		}
	}
</script>

<div class="auth-container">
	<div class="auth-card">
		<h2>Registro</h2>
		
		{#if error}
			<div class="error-message">
				{error}
			</div>
		{/if}

		{#if success}
			<div class="success-message">
				{success}
			</div>
		{/if}

		<form on:submit|preventDefault={handleSubmit}>
			<div class="form-group">
				<label for="username">Nombre de usuario</label>
				<input
					type="text"
					id="username"
					bind:value={username}
					placeholder="Ingresa tu nombre de usuario"
					required
					disabled={loading}
				/>
			</div>

			<div class="form-group">
				<label for="email">Email</label>
				<input
					type="email"
					id="email"
					bind:value={email}
					placeholder="Ingresa tu email"
					required
					disabled={loading}
				/>
			</div>

			<div class="form-group">
				<label for="password">Contraseña</label>
				<input
					type="password"
					id="password"
					bind:value={password}
					placeholder="Ingresa tu contraseña"
					required
					disabled={loading}
				/>
			</div>

			<div class="form-group">
				<label for="confirm-password">Confirmar contraseña</label>
				<input
					type="password"
					id="confirm-password"
					bind:value={confirmPassword}
					placeholder="Confirma tu contraseña"
					required
					disabled={loading}
				/>
			</div>

			<button type="submit" class="btn-primary" disabled={loading}>
				{loading ? 'Registrando...' : 'Registrarse'}
			</button>
		</form>

		<div class="auth-links">
			<a href="/login">¿Ya tienes cuenta? Inicia sesión</a>
		</div>
	</div>
</div>

<style>
	.auth-container {
		display: flex;
		justify-content: center;
		align-items: center;
		min-height: 100vh;
		background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
		padding: 20px;
	}

	.auth-card {
		background: white;
		padding: 2rem;
		border-radius: 12px;
		box-shadow: 0 10px 25px rgba(0, 0, 0, 0.1);
		width: 100%;
		max-width: 400px;
	}

	h2 {
		text-align: center;
		color: #333;
		margin-bottom: 2rem;
		font-size: 1.8rem;
		font-weight: 600;
	}

	.form-group {
		margin-bottom: 1.5rem;
	}

	label {
		display: block;
		margin-bottom: 0.5rem;
		color: #555;
		font-weight: 500;
	}

	input {
		width: 100%;
		padding: 0.75rem;
		border: 2px solid #e1e5e9;
		border-radius: 8px;
		font-size: 1rem;
		transition: border-color 0.3s ease;
		box-sizing: border-box;
	}

	input:focus {
		outline: none;
		border-color: #667eea;
	}

	input:disabled {
		background-color: #f5f5f5;
		cursor: not-allowed;
	}

	.btn-primary {
		width: 100%;
		padding: 0.75rem;
		background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
		color: white;
		border: none;
		border-radius: 8px;
		font-size: 1rem;
		font-weight: 600;
		cursor: pointer;
		transition: transform 0.2s ease;
	}

	.btn-primary:hover:not(:disabled) {
		transform: translateY(-2px);
	}

	.btn-primary:disabled {
		opacity: 0.7;
		cursor: not-allowed;
	}

	.error-message {
		background-color: #fee;
		color: #c53030;
		padding: 0.75rem;
		border-radius: 8px;
		margin-bottom: 1rem;
		border: 1px solid #feb2b2;
	}

	.success-message {
		background-color: #f0fff4;
		color: #38a169;
		padding: 0.75rem;
		border-radius: 8px;
		margin-bottom: 1rem;
		border: 1px solid #9ae6b4;
	}

	.auth-links {
		text-align: center;
		margin-top: 1.5rem;
	}

	.auth-links a {
		color: #667eea;
		text-decoration: none;
		font-weight: 500;
	}

	.auth-links a:hover {
		text-decoration: underline;
	}

	@media (max-width: 480px) {
		.auth-card {
			padding: 1.5rem;
		}

		h2 {
			font-size: 1.5rem;
		}
	}
</style> 