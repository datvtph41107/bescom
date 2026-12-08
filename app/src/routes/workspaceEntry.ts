import { isBoundedID } from '../core/http/contract.ts';
import { routePrivate } from '../config/routes.config.ts';
import type { RouteTarget } from './location.ts';

export type WorkspaceEntry = Readonly<{ kind: 'personal' | 'team' | 'team-workspace'; id: string; ownerTeamID?: string | null }>;

// Team entries are Team summaries, not Team Workspace records.
// The caller supplies the ID for the declared domain; this is navigation only.
export function workspaceEntryTarget(entry: WorkspaceEntry): RouteTarget {
    if (!isBoundedID(entry?.id)) return { page: routePrivate.workspaces.id, teamId: null };
    if (entry.kind === 'team') return { page: routePrivate.teamProfile.id, teamId: entry.id };
    if (entry.kind === 'team-workspace' && isBoundedID(entry.ownerTeamID)) return {page:routePrivate.teamWorkspaceDetail.id,teamId:entry.ownerTeamID,workspaceId:entry.id};
    if (entry.kind === 'personal') return { page: routePrivate.personalWorkspaceDetail.id, teamId: null, workspaceId: entry.id };
    return { page: routePrivate.workspaces.id, teamId: null };
}
