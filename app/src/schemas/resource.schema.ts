import { z } from 'zod';
import { decodeSchema, isBoundedID, isDate } from '../core/http/contract.ts';

const id = z.string().refine(isBoundedID);
const date = z.string().refine(isDate);
export const resourceSummarySchema = z.object({
    id, title: z.string(), language: z.enum(['en','vi','und']), createdAt: date, version: z.literal(1),
});
const resourceSchema = resourceSummarySchema.extend({body:z.string()});
const notesSchema = z.array(z.object({id,quote:z.string(),body:z.string(),createdAt:date}))
    .refine(notes=>new Set(notes.map(n=>n.id)).size===notes.length);
const resourceListSchema = z.array(resourceSummarySchema).refine(items=>new Set(items.map(r=>r.id)).size===items.length);
export function decodeOwnResources(data:unknown){return decodeSchema(data,z.object({resources:resourceListSchema}))}
export function decodeOwnResource(data:unknown,rid:string){
    const result=decodeSchema(data,resourceSchema);
    if(result.id!==rid)throw new Error('unexpected_response');
    return result;
}
export function decodeWorkspaceResources(data:unknown,wid:string){
    const result=decodeSchema(data,z.object({workspaceId:id,resources:resourceListSchema}));
    if(result.workspaceId!==wid)throw new Error('unexpected_response');
    return result;
}
export function decodeWorkspaceResource(data:unknown,wid:string,rid:string){
    const result=decodeSchema(data,z.object({workspaceId:id,resource:resourceSchema,notes:notesSchema}));
    if(result.workspaceId!==wid||result.resource.id!==rid)throw new Error('unexpected_response');
    return result;
}
export function decodeResourceCreated(data:unknown){return decodeSchema(data,z.object({id,status:z.literal('resource_created')}))}
export function decodeNoteCreated(data:unknown){return decodeSchema(data,z.object({id,status:z.literal('note_created')}))}
export function decodeMaterialStatus(data:unknown,status:'resource_attached'|'resource_detached'|'resource_deleted'|'note_deleted'){
    return decodeSchema(data,z.object({status:z.literal(status)}));
}
