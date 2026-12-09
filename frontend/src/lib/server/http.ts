import { API_BASE_URL } from '$app/env/private';

const DEFAULT_TIMEOUT_MS = 5_000;
const HEALTH_CHECK_TIMEOUT_MS = 2_000;

export class ApiError extends Error {
	readonly status: number;

	constructor(status: number, message: string) {
		super(message);
		this.name = 'ApiError';
		this.status = status;
	}
}

export async function apiRequest<T>(path: string, init?: RequestInit): Promise<T> {
	const url = `${API_BASE_URL}${path}`;

	let response: Response;
	try {
		response = await fetch(url, {
			...init,
			signal: init?.signal ?? AbortSignal.timeout(DEFAULT_TIMEOUT_MS),
			headers: {
				'Content-Type': 'application/json',
				...init?.headers
			}
		});
	} catch {
		throw new ApiError(503, 'Unable to connect to API server');
	}

	const payload: unknown = await response.json().catch(() => null);

	if (!response.ok) {
		const errorMessage =
			typeof payload === 'object' &&
			payload !== null &&
			'error' in payload &&
			typeof payload.error === 'string'
				? payload.error
				: `Request failed (${response.status})`;

		throw new ApiError(response.status, errorMessage);
	}

	return (payload as { data: T }).data;
}

export async function checkApiHealth(): Promise<boolean> {
	try {
		const res = await fetch(`${API_BASE_URL}/health`, {
			signal: AbortSignal.timeout(HEALTH_CHECK_TIMEOUT_MS)
		});

		return res.ok;
	} catch {
		return false;
	}
}
