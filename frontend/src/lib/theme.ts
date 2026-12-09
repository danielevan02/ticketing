export type Theme = 'light' | 'dark';

/** Must match the key read by the inline script in `src/app.html`. */
export const THEME_STORAGE_KEY = 'dt-theme';

export function getCurrentTheme(): Theme {
	return document.documentElement.dataset.theme === 'dark' ? 'dark' : 'light';
}

export function applyTheme(theme: Theme): void {
	document.documentElement.dataset.theme = theme;
	localStorage.setItem(THEME_STORAGE_KEY, theme);
}
