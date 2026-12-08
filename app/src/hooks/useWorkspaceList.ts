import { skipToken } from '@reduxjs/toolkit/query';
import { workspaceApi, useGetWorkspacesQuery } from '~/redux/api/workspace.api.ts';
import { useQueryRead } from './useQueryRead.ts';
import type { useAccountScope } from './useAccountScope.ts';

type WorkspaceScope = Pick<ReturnType<typeof useAccountScope>,
    'record' | 'cacheKey' | 'current' | 'onInvalidSession'>;

// One session-scoped catalog is shared by SettingsLayout and management views.
export function useWorkspaceList(scope: WorkspaceScope, enabled = true) {
    const args = enabled && scope.record && scope.cacheKey !== null
        ? { sessionId: scope.record.id, scopeKey: scope.cacheKey }
        : skipToken;
    const query = useGetWorkspacesQuery(args, { refetchOnMountOrArgChange: 30 });
    return useQueryRead({
        args, query,
        select: workspaceApi.endpoints.getWorkspaces.select(args),
        current: scope.current,
        onInvalidSession: scope.onInvalidSession,
    });
}
