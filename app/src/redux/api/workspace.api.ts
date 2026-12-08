import { baseApi } from './baseApi.ts';
import type { SessionQuery } from './baseApi.ts';
import { workspaceListSchema } from '~/schemas/workspace.schema.ts';
import type { WorkspaceList } from '~/schemas/workspace.schema.ts';

// Settings catalog only. A list never authorizes a command or working grant.
export const workspaceApi = baseApi.injectEndpoints({
    endpoints: builder => ({
        getWorkspaces: builder.query<WorkspaceList, SessionQuery>({
            keepUnusedDataFor: 60,
            providesTags: (_result, _error, { sessionId }) => [{ type: 'Workspaces', id: sessionId }],
            query: ({ sessionId }) => ({ sessionId, url: '/me/workspaces' }),
            responseSchema: workspaceListSchema,
        }),
    }),
});

export const { useGetWorkspacesQuery } = workspaceApi;
