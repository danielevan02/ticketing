import { defineEnvVars } from '@sveltejs/kit/env';
import { z } from 'zod';

// Server-only by default: import these from `$app/env/private`.
export const variables = defineEnvVars({
	API_BASE_URL: {
		description: 'Base URL of the Go REST API, e.g. http://localhost:8080',
		schema: z.url().default('http://localhost:8080')
	}
});
