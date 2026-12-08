import { api } from '../core/http/api.ts';
import type { RequestOptions, ApiPath } from '../core/http/api.ts';
import { decodeOwnResources,decodeOwnResource,decodeWorkspaceResources,decodeWorkspaceResource,decodeResourceCreated,decodeNoteCreated,decodeMaterialStatus } from '../schemas/resource.schema.ts';

type ResourceInput={title:string;body:string;language:'en'|'vi'|'und'};
type NoteInput={quote:string;body:string};
const own=(id:string):ApiPath=>`/me/resources/${encodeURIComponent(id)}`;
const workspace=(id:string):ApiPath=>`/me/workspaces/${encodeURIComponent(id)}/resources`;
const resource=(wid:string,rid:string):ApiPath=>`${workspace(wid)}/${encodeURIComponent(rid)}`;
export const resourceService={
    list:(sid:string,options?:RequestOptions)=>api.session(sid).get('/me/resources',options).then(decodeOwnResources),
    own:(rid:string,sid:string,options?:RequestOptions)=>api.session(sid).get(own(rid),options).then(data=>decodeOwnResource(data,rid)),
    remove:(rid:string,sid:string)=>api.session(sid).delete(own(rid)).then(data=>decodeMaterialStatus(data,'resource_deleted')),
    workspaceList:(wid:string,sid:string,options?:RequestOptions)=>api.session(sid).get(workspace(wid),options).then(data=>decodeWorkspaceResources(data,wid)),
    workspaceResource:(wid:string,rid:string,sid:string,options?:RequestOptions)=>api.session(sid).get(resource(wid,rid),options).then(data=>decodeWorkspaceResource(data,wid,rid)),
    create:(wid:string,body:ResourceInput,sid:string)=>api.session(sid).post(workspace(wid),body).then(decodeResourceCreated),
    attach:(wid:string,rid:string,sid:string)=>api.session(sid).put(resource(wid,rid),{}).then(data=>decodeMaterialStatus(data,'resource_attached')),
    detach:(wid:string,rid:string,sid:string)=>api.session(sid).delete(resource(wid,rid)).then(data=>decodeMaterialStatus(data,'resource_detached')),
    addNote:(wid:string,rid:string,body:NoteInput,sid:string)=>api.session(sid).post(`${resource(wid,rid)}/notes`,body).then(decodeNoteCreated),
    removeNote:(wid:string,rid:string,nid:string,sid:string)=>api.session(sid).delete(`${resource(wid,rid)}/notes/${encodeURIComponent(nid)}`).then(data=>decodeMaterialStatus(data,'note_deleted')),
};
