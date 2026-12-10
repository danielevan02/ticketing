import type {
	TICKET_PRIORITY_VALUES,
	TICKET_STATUS_VALUES,
	TICKET_TYPE_VALUES,
	TICKET_VIEW_VALUES
} from '#lib/constants.ts';

export type TicketStatus = (typeof TICKET_STATUS_VALUES)[number];
export type TicketPriority = (typeof TICKET_PRIORITY_VALUES)[number];
export type TicketType = (typeof TICKET_TYPE_VALUES)[number];
export type TicketView = (typeof TICKET_VIEW_VALUES)[number];

export type Ticket = {
	id: number;
	title: string;
	description: string;
	type: TicketType;
	priority: TicketPriority;
	status: TicketStatus;
	reporter: string;
	assignee: string;
	createdAt: string;
	updatedAt: string;
};

export type CreateTicketInput = {
	title: string;
	description: string;
	type: TicketType;
	priority: TicketPriority;
	reporter: string;
	assignee?: string;
};

export type UpdateTicketInput = Partial<Omit<CreateTicketInput, 'reporter'>> & {
	status?: TicketStatus;
};

export type TicketFilter = {
	status?: TicketStatus;
	type?: TicketType;
	priority?: TicketPriority;
	q?: string;
};

export type TicketCounts = Record<'all' | TicketStatus, number>;
