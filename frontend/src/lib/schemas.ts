import { z } from 'zod';
import {
	TICKET_PRIORITY_VALUES,
	TICKET_STATUS_VALUES,
	TICKET_TITLE_MAX_LENGTH,
	TICKET_TYPE_VALUES,
	TICKET_VIEW_VALUES
} from '#lib/constants.ts';
import type { CreateTicketInput, TicketFilter, TicketView, UpdateTicketInput } from '#lib/types.ts';

const ticketStatusSchema = z.enum(TICKET_STATUS_VALUES, { error: 'Invalid ticket status' });
const ticketPrioritySchema = z.enum(TICKET_PRIORITY_VALUES, { error: 'Invalid ticket priority' });
const ticketTypeSchema = z.enum(TICKET_TYPE_VALUES, { error: 'Invalid ticket type' });

export const createTicketSchema = z.object({
	title: z
		.string()
		.trim()
		.min(4, 'Title must be at least 4 characters')
		.max(TICKET_TITLE_MAX_LENGTH, `Title must be at most ${TICKET_TITLE_MAX_LENGTH} characters`),
	description: z.string().trim().min(10, 'Description must be at least 10 characters'),
	type: ticketTypeSchema,
	priority: ticketPrioritySchema,
	reporter: z
		.string()
		.trim()
		.min(2, 'Reporter name must be at least 2 characters')
		.max(100, 'Reporter name must be at most 100 characters'),
	assignee: z.string().trim().max(100, 'Assignee name must be at most 100 characters').optional()
}) satisfies z.ZodType<CreateTicketInput>;

export const updateTicketSchema = createTicketSchema
	.omit({ reporter: true })
	.partial()
	.extend({ status: ticketStatusSchema.optional() }) satisfies z.ZodType<UpdateTicketInput>;

/** Parses URL search params; invalid values are dropped instead of failing the page. */
export const ticketFilterSchema = z.object({
	status: ticketStatusSchema.optional().catch(undefined),
	type: ticketTypeSchema.optional().catch(undefined),
	priority: ticketPrioritySchema.optional().catch(undefined),
	q: z.string().trim().optional().catch(undefined)
}) satisfies z.ZodType<TicketFilter>;

/** Parses `?view=`; anything missing or invalid falls back to the list view. */
export const ticketViewSchema = z
	.enum(TICKET_VIEW_VALUES)
	.catch('list') satisfies z.ZodType<TicketView>;
