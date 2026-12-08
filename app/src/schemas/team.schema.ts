import { z } from 'zod';
import { isBoundedID, isDate } from '../core/http/contract.ts';
import { workspaceNameIssue, taglineIssue } from '../core/validation/workspace.js';

// Shared domain constraints: creation and profile editing use the same name and color schema.
export const createTeamSchema = z.object({
    name: z.string().superRefine((value, context) => {
        const issue = workspaceNameIssue(value);
        if (issue) context.addIssue({ code: 'custom', message: issue });
    }),
    logoColor: z.enum(['pink', 'orange', 'blue', 'purple', 'green']),
});

export type CreateTeamValues = z.infer<typeof createTeamSchema>;

export const teamProfileSchema = createTeamSchema.extend({
    tagline: z.string().superRefine((value, context) => {
        const issue = taglineIssue(value);
        if (issue) context.addIssue({ code: 'custom', message: issue });
    }),
});

export type TeamProfileValues = z.infer<typeof teamProfileSchema>;


export const teamRoleSchema = z.enum(['owner','admin','member']);
export const teamMemberRoleSchema = z.enum(['admin','member']);
const id = z.string().refine(isBoundedID);
const date = z.string().refine(isDate);

export const teamSummarySchema = z.object({
    id, name: z.string(), tagline: z.string(), logoColor: z.string(), ownerID: id, role: teamRoleSchema,
});
export const teamMemberSchema = z.object({
    userID: id, username: z.string(), displayName: z.string(), role: teamRoleSchema,
});
export const teamInvitationSchema = z.object({
    id, role: teamMemberRoleSchema, expiresAt: date,
});
export const ownTeamInvitationSchema = teamInvitationSchema.extend({
    teamID: id, name: z.string(),
});
export const teamMembersSchema = z.object({
    members: z.array(teamMemberSchema),
    invitations: z.array(teamInvitationSchema.extend({userID: id, username: z.string(), displayName: z.string()})),
}).refine(({members,invitations}) =>
    new Set(members.map(m=>m.userID)).size===members.length &&
    new Set(invitations.map(i=>i.id)).size===invitations.length &&
    members.filter(m=>m.role==='owner').length===1
);
export const createdTeamSchema = z.object({id,workspaceID:id,status:z.literal('team_created')});
export type TeamSummary = z.infer<typeof teamSummarySchema>;
export type TeamMemberRole = z.infer<typeof teamMemberRoleSchema>;
