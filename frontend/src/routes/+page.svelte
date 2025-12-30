<script lang="ts">
	import { goto } from '$app/navigation';

	let isCreating = false;

	async function createRoom() {
		isCreating = true;
		try {
			const apiUrl = import.meta.env.DEV
				? `http://${window.location.hostname}:8080/api/rooms`
				: '/api/rooms';

			const response = await fetch(apiUrl, {
				method: 'POST'
			});

			if (!response.ok) {
				throw new Error('Failed to create room');
			}

			const { roomId } = await response.json();
			goto(`/room/${roomId}`);
		} catch (err) {
			console.error('Failed to create room:', err);
			alert('Failed to create room. Please try again.');
		} finally {
			isCreating = false;
		}
	}
</script>

<main class="home">
	<div class="hero">
		<h1>Video Chat</h1>
		<p>Simple, browser-based video calls. No login required.</p>

		<button class="create-btn" onclick={createRoom} disabled={isCreating}>
			{isCreating ? 'Creating...' : 'Create Room'}
		</button>
	</div>

	<div class="features">
		<div class="feature">
			<span class="icon">🔗</span>
			<h3>Share a Link</h3>
			<p>Create a room and share the URL with others</p>
		</div>
		<div class="feature">
			<span class="icon">👥</span>
			<h3>Up to 8 People</h3>
			<p>Support for small group video calls</p>
		</div>
		<div class="feature">
			<span class="icon">🔒</span>
			<h3>No Account</h3>
			<p>Jump in instantly, no signup required</p>
		</div>
	</div>
</main>
