import { baseApi } from './baseApi.ts';
import type { SessionQuery } from './baseApi.ts';
import { securityHistorySchema } from '~/schemas/account.schema.ts';
import type { SecurityHistory } from '~/schemas/account.schema.ts';

// Display-only account history, not fresh sign-in or export authorization.
export const accountApi = baseApi.injectEndpoints({
    endpoints: builder => ({
        getSecurityHistory: builder.query<SecurityHistory, SessionQuery>({
            query: ({ sessionId }) => ({ sessionId, url: '/me/security-history' }),
            responseSchema: securityHistorySchema,
        }),
    }),
});

export const { useGetSecurityHistoryQuery } = accountApi;
