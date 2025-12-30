import Peer, { type MediaConnection } from 'peerjs';
import {
	localStream,
	myPeerId,
	connectionStatus,
	error,
	addRemotePeer,
	updateRemotePeerStream,
	removeRemotePeer,
	resetRoomState
} from '$lib/stores/room';
import { get } from 'svelte/store';

interface SignalingMessage {
	type: string;
	roomId?: string;
	peerId?: string;
	peers?: string[];
	fromPeer?: string;
	data?: unknown;
}

class VideoChat {
	private ws: WebSocket | null = null;
	private peer: Peer | null = null;
	private connections: Map<string, MediaConnection> = new Map();
	private roomId: string | null = null;

	async init(roomId: string) {
		this.roomId = roomId;
		resetRoomState();
		connectionStatus.set('connecting');

		try {
			// Get local media stream
			const stream = await navigator.mediaDevices.getUserMedia({
				video: true,
				audio: true
			});
			localStream.set(stream);

			// Initialize PeerJS with custom config
			this.peer = new Peer({
				config: {
					iceServers: [
						{ urls: 'stun:stun.l.google.com:19302' },
						{ urls: 'stun:stun1.l.google.com:19302' }
					]
				}
			});

			this.peer.on('open', (id) => {
				myPeerId.set(id);
				this.connectToSignaling(roomId);
			});

			this.peer.on('call', (call) => {
				const currentStream = get(localStream);
				if (currentStream) {
					call.answer(currentStream);
					this.handleCall(call);
				}
			});

			this.peer.on('error', (err) => {
				console.error('PeerJS error:', err);
				error.set(`Connection error: ${err.message}`);
			});
		} catch (err) {
			console.error('Failed to get media:', err);
			error.set('Failed to access camera/microphone. Please ensure permissions are granted.');
			connectionStatus.set('disconnected');
		}
	}

	private connectToSignaling(roomId: string) {
		const wsUrl = import.meta.env.DEV
			? `ws://${window.location.hostname}:8080/ws`
			: `wss://${window.location.host}/ws`;

		this.ws = new WebSocket(wsUrl);

		this.ws.onopen = () => {
			this.ws?.send(JSON.stringify({ type: 'join', roomId }));
		};

		this.ws.onmessage = (event) => {
			const msg: SignalingMessage = JSON.parse(event.data);
			this.handleSignalingMessage(msg);
		};

		this.ws.onclose = () => {
			connectionStatus.set('disconnected');
		};

		this.ws.onerror = () => {
			error.set('Failed to connect to signaling server');
			connectionStatus.set('disconnected');
		};
	}

	private handleSignalingMessage(msg: SignalingMessage) {
		switch (msg.type) {
			case 'room_state':
				connectionStatus.set('connected');
				// Call existing peers
				if (msg.peers) {
					for (const peerId of msg.peers) {
						this.callPeer(peerId);
					}
				}
				break;

			case 'peer_joined':
				if (msg.peerId) {
					addRemotePeer(msg.peerId, null);
					// New peer will call us, we just wait
				}
				break;

			case 'peer_left':
				if (msg.peerId) {
					const conn = this.connections.get(msg.peerId);
					if (conn) {
						conn.close();
						this.connections.delete(msg.peerId);
					}
					removeRemotePeer(msg.peerId);
				}
				break;

			case 'signal':
				// PeerJS handles signaling internally, this is for custom signaling if needed
				break;
		}
	}

	private callPeer(peerId: string) {
		if (!this.peer) return;

		const currentStream = get(localStream);
		if (!currentStream) return;

		addRemotePeer(peerId, null);

		const call = this.peer.call(peerId, currentStream);
		this.handleCall(call);
	}

	private handleCall(call: MediaConnection) {
		this.connections.set(call.peer, call);

		call.on('stream', (remoteStream) => {
			updateRemotePeerStream(call.peer, remoteStream);
		});

		call.on('close', () => {
			this.connections.delete(call.peer);
			removeRemotePeer(call.peer);
		});

		call.on('error', (err) => {
			console.error('Call error:', err);
			this.connections.delete(call.peer);
			removeRemotePeer(call.peer);
		});
	}

	toggleAudio(muted: boolean) {
		const stream = get(localStream);
		if (stream) {
			stream.getAudioTracks().forEach((track) => {
				track.enabled = !muted;
			});
		}
	}

	toggleVideo(muted: boolean) {
		const stream = get(localStream);
		if (stream) {
			stream.getVideoTracks().forEach((track) => {
				track.enabled = !muted;
			});
		}
	}

	disconnect() {
		// Close all peer connections
		for (const conn of this.connections.values()) {
			conn.close();
		}
		this.connections.clear();

		// Close WebSocket
		if (this.ws) {
			this.ws.close();
			this.ws = null;
		}

		// Close PeerJS
		if (this.peer) {
			this.peer.destroy();
			this.peer = null;
		}

		// Stop local stream
		const stream = get(localStream);
		if (stream) {
			stream.getTracks().forEach((track) => track.stop());
		}

		resetRoomState();
	}
}

export const videoChat = new VideoChat();
