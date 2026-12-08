import { z } from 'zod';
import { decodeSchema, isBoundedID, isDate } from '../core/http/contract.ts';
import { teamRoleSchema, teamSummarySchema, ownTeamInvitationSchema } from './team.schema.ts';

const id = z.string().refine(isBoundedID);
const date = z.string().refine(isDate);
const role = teamRoleSchema;

export const workspaceSummarySchema = z.object({
    id, name: z.string(), kind: z.enum(['personal','team']),
    tagline: z.string(), logoColor: z.string(), ownerTeamID: id.nullable(),
    role,
}).refine(w => w.kind==='personal' ? w.ownerTeamID===null && w.role==='owner' : w.ownerTeamID!==null);

export const workspaceListSchema = z.object({
    workspaces: z.array(workspaceSummarySchema),
    teams: z.array(teamSummarySchema),
    invitations: z.array(ownTeamInvitationSchema),
}).refine(({workspaces,teams,invitations}) =>
    new Set(workspaces.map(w=>w.id)).size===workspaces.length &&
    new Set(teams.map(t=>t.id)).size===teams.length &&
    new Set(invitations.map(i=>i.id)).size===invitations.length
);

const workspaceSettingsSchema = z.object({
    workspace: z.object({
        id, name:z.string(), kind:z.enum(['personal','team']), tagline:z.string(), logoColor:z.string(),
        ownerUserID:id.nullable(), ownerTeamID:id.nullable(),
    }),
    role,
    teamAccessExpiresAt: date.optional(),
}).refine(({workspace,role,teamAccessExpiresAt}) => workspace.kind==='personal'
    ? workspace.ownerUserID!==null && workspace.ownerTeamID===null && role==='owner' && teamAccessExpiresAt===undefined
    : workspace.ownerUserID===null && workspace.ownerTeamID!==null
);
const workspaceDetailSchema=workspaceSettingsSchema.refine(({workspace,teamAccessExpiresAt})=>workspace.kind!=='team'||teamAccessExpiresAt!==undefined);

export function decodeWorkspaceSettings(data:unknown,requestedId:string) {
    const result=decodeSchema(data,workspaceSettingsSchema);
    if(result.workspace.id!==requestedId)throw new Error('unexpected_response');
    return result;
}

const createdWorkspaceSchema=z.object({status:z.literal('workspace_created'),id});
const workspaceAccessSchema=z.object({status:z.literal('workspace_access_active'),teamAccessExpiresAt:date.optional()});
export type WorkspaceList=z.infer<typeof workspaceListSchema>;
export type WorkspaceDetail=z.infer<typeof workspaceDetailSchema>;

export function decodeWorkspaceList(data:unknown):WorkspaceList {return decodeSchema(data,workspaceListSchema);}
export function decodeWorkspace(data:unknown,requestedId?:string):WorkspaceDetail {
    const result=decodeSchema(data,workspaceDetailSchema);
    if(requestedId!==undefined&&result.workspace.id!==requestedId)throw new Error('unexpected_response');
    return result;
}
export function decodeCreatedWorkspace(data:unknown){return decodeSchema(data,createdWorkspaceSchema);}
export function decodeWorkspaceAccess(data:unknown){return decodeSchema(data,workspaceAccessSchema);}
export function decodeWorkspaceChange(data:unknown){return decodeSchema(data,z.object({status:z.literal('workspace_updated')}));}
