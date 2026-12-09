export const TICKET_STATUS_VALUES = ['open', 'in_progress', 'in_review', 'done'] as const;

export const TICKET_PRIORITY_VALUES = ['low', 'medium', 'high', 'urgent'] as const;

export const TICKET_TYPE_VALUES = ['bug', 'ui_ux', 'feature', 'improvement'] as const;

export const TICKET_STATUS_OPTIONS = [
	{ value: 'open', label: 'Open' },
	{ value: 'in_progress', label: 'In Progress' },
	{ value: 'in_review', label: 'In Review' },
	{ value: 'done', label: 'Done' }
] as const;

export const TICKET_PRIORITY_OPTIONS = [
	{ value: 'low', label: 'Low' },
	{ value: 'medium', label: 'Medium' },
	{ value: 'high', label: 'High' },
	{ value: 'urgent', label: 'Urgent' }
] as const;

export const TICKET_TYPE_OPTIONS = [
	{ value: 'bug', label: 'Bug', description: "Something's broken" },
	{ value: 'ui_ux', label: 'UI/UX', description: 'Appearance & flow' },
	{ value: 'feature', label: 'Feature', description: 'New capability' },
	{ value: 'improvement', label: 'Improvement', description: 'Improve existing' }
] as const;

export const TICKET_TITLE_MAX_LENGTH = 200;
