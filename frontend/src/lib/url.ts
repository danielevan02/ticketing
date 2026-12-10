export type SearchString = '' | `?${string}`;

/**
 * Returns `search` with `updates` applied: a value sets the param, an empty value removes it.
 *
 * @example updateSearch('?type=bug', { view: 'board' }) // '?type=bug&view=board'
 */
export function updateSearch(
	search: string,
	updates: Record<string, string | null | undefined>
): SearchString {
	const params = new URLSearchParams(search);

	for (const [key, value] of Object.entries(updates)) {
		if (value) params.set(key, value);
		else params.delete(key);
	}

	const query = params.toString();
	return query ? `?${query}` : '';
}
