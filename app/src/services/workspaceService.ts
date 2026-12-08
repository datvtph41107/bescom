import { api } from '../core/http/api.ts';
import type { RequestOptions } from '../core/http/api.ts';
import { decodeWorkspace,decodeWorkspaceSettings,decodeWorkspaceList,decodeCreatedWorkspace,decodeWorkspaceAccess,decodeWorkspaceChange } from '../schemas/workspace.schema.ts';

type CreateWorkspaceRequest={kind:'personal';name:string};
type WorkspaceChangeRequest={action:'rename';name:string}|{action:'delete';currentPassword:string};

export const workspaceService={
    list:(sessionId:string,options?:RequestOptions)=>api.session(sessionId).get('/me/workspaces',options).then(decodeWorkspaceList),
    createWorkspace:(body:CreateWorkspaceRequest,sessionId:string)=>api.session(sessionId).post('/me/workspaces',body).then(decodeCreatedWorkspace),
    workspace:(id:string,sessionId:string,options?:RequestOptions)=>api.session(sessionId).get(`/me/workspaces/${encodeURIComponent(id)}`,options).then(data=>decodeWorkspace(data,id)),
    settings:(id:string,sessionId:string,options?:RequestOptions)=>api.session(sessionId).get(`/me/workspaces/${encodeURIComponent(id)}/settings`,options).then(data=>decodeWorkspaceSettings(data,id)),
    enterWorkspace:(id:string,sessionId:string)=>api.session(sessionId).post(`/me/workspaces/${encodeURIComponent(id)}/access`).then(decodeWorkspaceAccess),
    changeWorkspace:(id:string,body:WorkspaceChangeRequest,sessionId:string)=>api.session(sessionId).post(`/me/workspaces/${encodeURIComponent(id)}`,body).then(decodeWorkspaceChange),
};
