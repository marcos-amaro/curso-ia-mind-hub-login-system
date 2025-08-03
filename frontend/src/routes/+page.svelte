<script lang="ts">
	import { goto } from '$app/navigation';
	import { onMount } from 'svelte';
	import { authStore } from '$lib/stores';

	onMount(() => {
		// Inicializar el store
		authStore.initialize();
		
		// Suscribirse al store para verificar si el usuario está autenticado
		const unsubscribe = authStore.subscribe((user) => {
			if (user) {
				// Si está autenticado, redirigir al dashboard
				goto('/dashboard');
			} else {
				// Si no está autenticado, redirigir al login
				goto('/login');
			}
		});

		return unsubscribe;
	});
</script>

<div class="loading-container">
	<div class="loading-spinner"></div>
	<p>Cargando...</p>
</div>

<style>
	.loading-container {
		display: flex;
		flex-direction: column;
		justify-content: center;
		align-items: center;
		min-height: 100vh;
		background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
		color: white;
	}

	.loading-spinner {
		width: 40px;
		height: 40px;
		border: 4px solid rgba(255, 255, 255, 0.3);
		border-top: 4px solid white;
		border-radius: 50%;
		animation: spin 1s linear infinite;
		margin-bottom: 1rem;
	}

	@keyframes spin {
		0% { transform: rotate(0deg); }
		100% { transform: rotate(360deg); }
	}

	p {
		font-size: 1.1rem;
		font-weight: 500;
	}
</style>
