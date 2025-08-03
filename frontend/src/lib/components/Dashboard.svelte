<script lang="ts">
	import { authStore } from '../stores';
	import { goto } from '$app/navigation';
	import { onMount } from 'svelte';

	let user: any = null;

	onMount(() => {
		// Suscribirse al store de autenticación
		const unsubscribe = authStore.subscribe((value) => {
			user = value;
		});

		// Inicializar el store
		authStore.initialize();

		return unsubscribe;
	});

	function handleLogout() {
		authStore.logout();
		goto('/login');
	}
</script>

<div class="dashboard-container">
	<header class="dashboard-header">
		<div class="header-content">
			<h1>Panel de Control</h1>
			<div class="user-info">
				<span>Bienvenido, {user?.username || 'Usuario'}</span>
				<button class="logout-btn" on:click={handleLogout}>
					Cerrar Sesión
				</button>
			</div>
		</div>
	</header>

	<main class="dashboard-main">
		<div class="welcome-card">
			<div class="welcome-icon">👋</div>
			<h2>¡Bienvenido a tu Panel de Control!</h2>
			<p>Hola <strong>{user?.username || 'Usuario'}</strong>, has iniciado sesión correctamente.</p>
			<p>Este es un mock del panel de control. En una aplicación real, aquí verías:</p>
			
			<div class="features-grid">
				<div class="feature-card">
					<div class="feature-icon">📊</div>
					<h3>Estadísticas</h3>
					<p>Métricas y análisis de datos</p>
				</div>
				
				<div class="feature-card">
					<div class="feature-icon">👥</div>
					<h3>Usuarios</h3>
					<p>Gestión de usuarios del sistema</p>
				</div>
				
				<div class="feature-card">
					<div class="feature-icon">⚙️</div>
					<h3>Configuración</h3>
					<p>Ajustes y preferencias</p>
				</div>
				
				<div class="feature-card">
					<div class="feature-icon">📝</div>
					<h3>Reportes</h3>
					<p>Generación de informes</p>
				</div>
			</div>
		</div>
	</main>
</div>

<style>
	.dashboard-container {
		min-height: 100vh;
		background: linear-gradient(135deg, #f5f7fa 0%, #c3cfe2 100%);
	}

	.dashboard-header {
		background: white;
		box-shadow: 0 2px 10px rgba(0, 0, 0, 0.1);
		padding: 1rem 0;
	}

	.header-content {
		max-width: 1200px;
		margin: 0 auto;
		padding: 0 2rem;
		display: flex;
		justify-content: space-between;
		align-items: center;
	}

	h1 {
		color: #333;
		margin: 0;
		font-size: 1.8rem;
		font-weight: 600;
	}

	.user-info {
		display: flex;
		align-items: center;
		gap: 1rem;
	}

	.user-info span {
		color: #666;
		font-weight: 500;
	}

	.logout-btn {
		background: #e53e3e;
		color: white;
		border: none;
		padding: 0.5rem 1rem;
		border-radius: 6px;
		cursor: pointer;
		font-weight: 500;
		transition: background-color 0.2s ease;
	}

	.logout-btn:hover {
		background: #c53030;
	}

	.dashboard-main {
		max-width: 1200px;
		margin: 0 auto;
		padding: 2rem;
	}

	.welcome-card {
		background: white;
		border-radius: 12px;
		padding: 3rem;
		box-shadow: 0 10px 25px rgba(0, 0, 0, 0.1);
		text-align: center;
	}

	.welcome-icon {
		font-size: 4rem;
		margin-bottom: 1rem;
	}

	h2 {
		color: #333;
		margin-bottom: 1rem;
		font-size: 2rem;
		font-weight: 600;
	}

	p {
		color: #666;
		line-height: 1.6;
		margin-bottom: 1rem;
	}

	.features-grid {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(250px, 1fr));
		gap: 2rem;
		margin-top: 3rem;
	}

	.feature-card {
		background: #f8fafc;
		padding: 2rem;
		border-radius: 8px;
		text-align: center;
		transition: transform 0.2s ease;
		border: 1px solid #e2e8f0;
	}

	.feature-card:hover {
		transform: translateY(-5px);
		box-shadow: 0 5px 15px rgba(0, 0, 0, 0.1);
	}

	.feature-icon {
		font-size: 2.5rem;
		margin-bottom: 1rem;
	}

	.feature-card h3 {
		color: #333;
		margin-bottom: 0.5rem;
		font-size: 1.2rem;
		font-weight: 600;
	}

	.feature-card p {
		color: #666;
		margin: 0;
		font-size: 0.9rem;
	}

	@media (max-width: 768px) {
		.header-content {
			flex-direction: column;
			gap: 1rem;
			text-align: center;
		}

		.user-info {
			flex-direction: column;
			gap: 0.5rem;
		}

		.dashboard-main {
			padding: 1rem;
		}

		.welcome-card {
			padding: 2rem;
		}

		.features-grid {
			grid-template-columns: 1fr;
			gap: 1rem;
		}

		h1 {
			font-size: 1.5rem;
		}

		h2 {
			font-size: 1.5rem;
		}
	}
</style> 