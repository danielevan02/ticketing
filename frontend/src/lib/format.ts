export function formatTicketCode(id: string | number): string {
	return `TKT-${String(id).padStart(4, '0')}`;
}

export function getOptionLabel<T extends string>(
	options: ReadonlyArray<{ readonly value: T; readonly label: string }>,
	value: T
): string {
	return options.find((item) => item.value === value)?.label ?? value;
}
