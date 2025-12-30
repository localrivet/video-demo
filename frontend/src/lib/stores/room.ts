import { writable } from 'svelte/store';

export interface PeerConnection {
	id: string;
	stream: MediaStream | null;
}

export const localStream = writable<MediaStream | null>(null);
export const remotePeers = writable<Map<string, PeerConnection>>(new Map());
export const myPeerId = writable<string | null>(null);
export const isAudioMuted = writable(false);
export const isVideoMuted = writable(false);
export const connectionStatus = writable<'connecting' | 'connected' | 'disconnected'>('disconnected');
export const error = writable<string | null>(null);

export function addRemotePeer(id: string, stream: MediaStream | null) {
	remotePeers.update((peers) => {
		peers.set(id, { id, stream });
		return new Map(peers);
	});
}

export function updateRemotePeerStream(id: string, stream: MediaStream) {
	remotePeers.update((peers) => {
		const peer = peers.get(id);
		if (peer) {
			peer.stream = stream;
		} else {
			peers.set(id, { id, stream });
		}
		return new Map(peers);
	});
}

export function removeRemotePeer(id: string) {
	remotePeers.update((peers) => {
		peers.delete(id);
		return new Map(peers);
	});
}

export function resetRoomState() {
	localStream.set(null);
	remotePeers.set(new Map());
	myPeerId.set(null);
	isAudioMuted.set(false);
	isVideoMuted.set(false);
	connectionStatus.set('disconnected');
	error.set(null);
}
