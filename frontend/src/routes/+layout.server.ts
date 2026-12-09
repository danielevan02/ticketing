import type { LayoutServerLoad } from './$types';
import { getTickets } from '#lib/server/ticket.ts';
import { checkApiHealth } from '#lib/server/http.ts';
import type { TicketCounts } from '#lib/types.ts';

export const load: LayoutServerLoad = async () => {
	const [ticketsResult, healthResult] = await Promise.allSettled([getTickets(), checkApiHealth()]);

	const tickets = ticketsResult.status === 'fulfilled' ? ticketsResult.value : [];

	const counts: TicketCounts = {
		all: tickets.length,
		open: 0,
		in_progress: 0,
		in_review: 0,
		done: 0
	};

	for (const ticket of tickets) {
		counts[ticket.status] += 1;
	}

	const isApiHealth = healthResult.status === 'fulfilled' ? healthResult.value : false;

	return { counts, isApiHealth };
};
