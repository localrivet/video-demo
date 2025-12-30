<script lang="ts">
	import { page } from '$app/state';
	import { onMount, onDestroy } from 'svelte';
	import { goto } from '$app/navigation';
	import { videoChat } from '$lib/webrtc/peer';
	import {
		localStream,
		remotePeers,
		isAudioMuted,
		isVideoMuted,
		connectionStatus,
		error as errorStore
	} from '$lib/stores/room';

	let localVideoEl: HTMLVideoElement;
	let copied = $state(false);

	$effect(() => {
		if (localVideoEl && $localStream) {
			localVideoEl.srcObject = $localStream;
		}
	});

	onMount(() => {
		const roomId = page.params.id;
		if (!roomId) {
			goto('/');
			return;
		}
		videoChat.init(roomId);
	});

	onDestroy(() => {
		videoChat.disconnect();
	});

	function toggleAudio() {
		isAudioMuted.update((v) => {
			const newValue = !v;
			videoChat.toggleAudio(newValue);
			return newValue;
		});
	}

	function toggleVideo() {
		isVideoMuted.update((v) => {
			const newValue = !v;
			videoChat.toggleVideo(newValue);
			return newValue;
		});
	}

	function leaveRoom() {
		videoChat.disconnect();
		goto('/');
	}

	async function copyLink() {
		await navigator.clipboard.writeText(window.location.href);
		copied = true;
		setTimeout(() => (copied = false), 2000);
	}

	function setVideoSrc(el: HTMLVideoElement, stream: MediaStream | null) {
		if (el && stream) {
			el.srcObject = stream;
		}
	}
</script>

<main class="room">
	{#if $errorStore}
		<div class="error-banner">{$errorStore}</div>
	{/if}

	<div class="video-grid" class:single={$remotePeers.size === 0}>
		<!-- Local video -->
		<div class="video-container local">
			<video
				bind:this={localVideoEl}
				autoplay
				muted
				playsinline
			></video>
			<span class="label">You {$isVideoMuted ? '(video off)' : ''}</span>
		</div>

		<!-- Remote videos -->
		{#each [...$remotePeers.values()] as peer (peer.id)}
			<div class="video-container">
				<video
					autoplay
					playsinline
					use:setVideoSrc={peer.stream}
				></video>
				<span class="label">Participant</span>
			</div>
		{/each}
	</div>

	<div class="controls">
		<div class="status">
			{#if $connectionStatus === 'connecting'}
				<span class="status-dot connecting"></span> Connecting...
			{:else if $connectionStatus === 'connected'}
				<span class="status-dot connected"></span> Connected
			{:else}
				<span class="status-dot disconnected"></span> Disconnected
			{/if}
		</div>

		<div class="buttons">
			<button
				class="control-btn"
				class:active={$isAudioMuted}
				onclick={toggleAudio}
				title={$isAudioMuted ? 'Unmute' : 'Mute'}
			>
				{$isAudioMuted ? '🔇' : '🔊'}
			</button>

			<button
				class="control-btn"
				class:active={$isVideoMuted}
				onclick={toggleVideo}
				title={$isVideoMuted ? 'Turn on camera' : 'Turn off camera'}
			>
				{$isVideoMuted ? '📷' : '🎥'}
			</button>

			<button
				class="control-btn copy"
				onclick={copyLink}
				title="Copy room link"
			>
				{copied ? '✓' : '🔗'}
			</button>

			<button
				class="control-btn leave"
				onclick={leaveRoom}
				title="Leave room"
			>
				📞
			</button>
		</div>

		<div class="participants">
			{$remotePeers.size + 1} participant{$remotePeers.size !== 0 ? 's' : ''}
		</div>
	</div>
</main>
