import { writable } from 'svelte/store';
import type { WSMessage } from './types';

export const wsMessages = writable<WSMessage | null>(null);
export const wsConnected = writable(false);

let socket: WebSocket | null = null;
let reconnectTimer: ReturnType<typeof setTimeout> | null = null;
let attempt = 0;

export function connectWS(token: string) {
	if (typeof window === 'undefined') return;
	if (socket && socket.readyState <= WebSocket.OPEN) return;

	const proto = window.location.protocol === 'https:' ? 'wss' : 'ws';
	const url = `${proto}://${window.location.host}/ws?token=${encodeURIComponent(token)}`;

	socket = new WebSocket(url);

	socket.onopen = () => {
		wsConnected.set(true);
		attempt = 0;
	};

	socket.onmessage = (e) => {
		try {
			const msg: WSMessage = JSON.parse(e.data);
			wsMessages.set(msg);
		} catch {
			// ignore malformed messages
		}
	};

	socket.onclose = () => {
		wsConnected.set(false);
		socket = null;
		scheduleReconnect(token);
	};

	socket.onerror = () => {
		socket?.close();
	};
}

function scheduleReconnect(token: string) {
	if (reconnectTimer) clearTimeout(reconnectTimer);
	const delay = Math.min(1000 * 2 ** attempt, 30000);
	attempt++;
	reconnectTimer = setTimeout(() => connectWS(token), delay);
}

export function disconnectWS() {
	if (reconnectTimer) clearTimeout(reconnectTimer);
	socket?.close();
	socket = null;
	wsConnected.set(false);
}
