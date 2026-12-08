import { z } from 'zod';
import { api } from '../core/http/api.ts';
import type { RequestOptions } from '../core/http/api.ts';
import { decodeSchema,isBoundedID } from '../core/http/contract.ts';
import { createdTeamSchema,teamSummarySchema,teamMembersSchema } from '../schemas/team.schema.ts';
import type { CreateTeamValues,TeamProfileValues,TeamMemberRole } from '../schemas/team.schema.ts';
import { workspaceSummarySchema } from '../schemas/workspace.schema.ts';

type TeamCommand=
    |({action:'update_team_profile'}&TeamProfileValues)
    |{action:'invite';identifier:string;role:TeamMemberRole}
    |{action:'change_role';targetID:string;role:TeamMemberRole}
    |{action:'remove_member'|'revoke_invite';targetID:string}
    |{action:'transfer';targetID:string;currentPassword:string}
    |{action:'leave'}
    |{action:'leave_and_delete';name:string;currentPassword:string};

const teamPath=(id:string)=>`/me/teams/${encodeURIComponent(id)}` as const;
const detailSchema=z.intersection(
    z.object({team:teamSummarySchema,workspaces:z.array(workspaceSummarySchema)}),
    teamMembersSchema,
).refine(value=>value.members.some(member=>member.userID===value.team.ownerID&&member.role==='owner'));
const status=(data:unknown,expected:string)=>decodeSchema(data,z.object({status:z.literal(expected)}));

export const teamService={
    create:(body:CreateTeamValues,sessionId:string)=>api.session(sessionId).post('/me/teams',body).then(data=>decodeSchema(data,createdTeamSchema)),
    detail:async(id:string,sessionId:string,options?:RequestOptions)=>{
        const value=decodeSchema(await api.session(sessionId).get(teamPath(id),options),detailSchema);
        if(value.team.id!==id||value.workspaces.some(w=>w.kind!=='team'||w.ownerTeamID!==id))throw new Error('unexpected_response');
        return value;
    },
    createWorkspace:(id:string,body:{name:string;logoColor?:string},sessionId:string)=>api.session(sessionId).post(`${teamPath(id)}/workspaces`,body).then(data=>{
        const result=decodeSchema(data,z.object({id:z.string().refine(isBoundedID),ownerTeamID:z.string().refine(isBoundedID),status:z.literal('workspace_created')}));
        if(result.ownerTeamID!==id)throw new Error('unexpected_response');
        return result;
    }),
    members:(id:string,sessionId:string,options?:RequestOptions)=>api.session(sessionId).get(`${teamPath(id)}/members`,options).then(data=>decodeSchema(data,teamMembersSchema)),
    change:async(id:string,body:TeamCommand,sessionId:string)=>{
        const client=api.session(sessionId),path=teamPath(id);
        switch(body.action){
            case 'update_team_profile':return status(await client.put(path,{name:body.name,tagline:body.tagline,logoColor:body.logoColor}),'team_updated');
            case 'invite':return decodeSchema(await client.post(`${path}/invitations`,{identifier:body.identifier,role:body.role}),z.object({status:z.literal('invitation_created'),id:z.string().refine(isBoundedID)}));
            case 'change_role':return status(await client.put(`${path}/members/${encodeURIComponent(body.targetID)}`,{role:body.role}),'team_member_updated');
            case 'remove_member':return status(await client.delete(`${path}/members/${encodeURIComponent(body.targetID)}`),'team_member_removed');
            case 'revoke_invite':return status(await client.delete(`${path}/invitations/${encodeURIComponent(body.targetID)}`),'invitation_revoked');
            case 'transfer':return status(await client.post(`${path}/transfer`,{targetID:body.targetID,currentPassword:body.currentPassword}),'team_owner_transferred');
            case 'leave':return status(await client.post(`${path}/leave`),'team_member_removed');
            case 'leave_and_delete':return status(await client.post(`${path}/delete`,{name:body.name,currentPassword:body.currentPassword}),'team_deleted');
        }
    },
    respond:(id:string,action:'accept'|'decline',sessionId:string)=>api.session(sessionId).post(`/me/team-invitations/${encodeURIComponent(id)}/${action}`).then(data=>status(data,action==='accept'?'invitation_accepted':'invitation_declined')),
    revokeSessions:(id:string,sessionId:string)=>api.session(sessionId).post(`${teamPath(id)}/sessions/revoke`).then(data=>status(data,'team_sessions_revoked')),
};
