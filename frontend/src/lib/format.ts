import dayjs from 'dayjs';
import relativeTime from 'dayjs/plugin/relativeTime';

dayjs.extend(relativeTime);

export function formatTicketCode(id: string | number): string {
	return `TKT-${String(id).padStart(4, '0')}`;
}

export function formatRelativeTime(isoDate: string): string {
	return dayjs(isoDate).fromNow();
}

export function formatDateTime(isoDate: string): string {
	return dayjs(isoDate).format('DD MMM YYYY, HH:mm');
}

export function getOptionLabel<T extends string>(
	options: ReadonlyArray<{ readonly value: T; readonly label: string }>,
	value: T
): string {
	return options.find((item) => item.value === value)?.label ?? value;
}
