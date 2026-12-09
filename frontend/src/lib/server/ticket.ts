import { apiRequest } from '#lib/server/http.ts';
import type { CreateTicketInput, Ticket, TicketFilter, UpdateTicketInput } from '#lib/types.ts';

const TICKET_ENDPOINT = '/api/v1/tickets';

export async function getTickets(filters?: TicketFilter) {
	const params = new URLSearchParams();

	if (filters?.status) params.set('status', filters.status);
	if (filters?.type) params.set('type', filters.type);
	if (filters?.priority) params.set('priority', filters.priority);
	if (filters?.q?.trim()) params.set('q', filters.q.trim());

	const query = params.toString();
	const path = query ? `${TICKET_ENDPOINT}?${query}` : TICKET_ENDPOINT;

	return await apiRequest<Ticket[]>(path);
}

export async function getTicketById(id: string | number) {
	return await apiRequest<Ticket>(`${TICKET_ENDPOINT}/${id}`);
}

export async function createTicket(ticket: CreateTicketInput) {
	return await apiRequest<Ticket>(TICKET_ENDPOINT, {
		method: 'POST',
		body: JSON.stringify(ticket)
	});
}

export async function updateTicket(id: string | number, ticket: UpdateTicketInput) {
	return await apiRequest<Ticket>(`${TICKET_ENDPOINT}/${id}`, {
		method: 'PATCH',
		body: JSON.stringify(ticket)
	});
}

export async function deleteTicketById(id: string | number) {
	return await apiRequest<{ deleted: boolean }>(`${TICKET_ENDPOINT}/${id}`, {
		method: 'DELETE'
	});
}
