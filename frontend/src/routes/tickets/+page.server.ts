import { fail } from '@sveltejs/kit';
import { z } from 'zod';
import { createTicketSchema, ticketFilterSchema, ticketViewSchema } from '#lib/schemas.ts';
import { ApiError } from '#lib/server/http.ts';
import { createTicket, deleteTicketById, getTickets } from '#lib/server/ticket.ts';
import type { Actions, PageServerLoad } from './$types';

function failFromError(err: unknown, fallbackMessage: string) {
	if (err instanceof ApiError) {
		return fail(err.status, { error: err.message });
	}
	return fail(500, { error: fallbackMessage });
}

export const load: PageServerLoad = async ({ url }) => {
	const filters = ticketFilterSchema.parse(Object.fromEntries(url.searchParams));
	const view = ticketViewSchema.parse(url.searchParams.get('view') ?? undefined);

	// Board columns are the statuses, so a status filter would hide every other column.
	const apiFilters = view === 'board' ? { ...filters, status: undefined } : filters;

	try {
		const tickets = await getTickets(apiFilters);
		return { tickets, filters, view, loadError: null };
	} catch (err) {
		const message = err instanceof ApiError ? err.message : 'Failed to load tickets';
		return { tickets: [], filters, view, loadError: message };
	}
};

export const actions: Actions = {
	create: async ({ request }) => {
		const formData = await request.formData();
		const parsed = createTicketSchema.safeParse(Object.fromEntries(formData));

		if (!parsed.success) {
			return fail(400, { fieldErrors: z.flattenError(parsed.error).fieldErrors });
		}

		try {
			await createTicket(parsed.data);
			return { created: true };
		} catch (err) {
			return failFromError(err, 'Failed to create ticket');
		}
	},

	delete: async ({ request }) => {
		const formData = await request.formData();
		const id = formData.get('id');

		if (typeof id !== 'string' || !id) {
			return fail(400, { error: 'Ticket ID is required' });
		}

		try {
			await deleteTicketById(id);
			return { deleted: true };
		} catch (err) {
			return failFromError(err, 'Failed to delete ticket');
		}
	}
};
