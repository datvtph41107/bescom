package main

import (
    "context"
    "encoding/json"
    "net/http"
    "strconv"
    "strings"
    "unicode/utf8"

    db "github.com/datvtph41107/bescom/db/sqlc"
)

// First working slice: personal authored text only. Do not infer a team
// audience or a resource grant from membership, a selected ID, or a client flag.
func personalMaterialAccess(ctx context.Context,q *db.Queries,id int64,s db.UserSession,action string) error {
    role,kind,err:=workspaceAccess(ctx,q,id,s,action)
    if err!=nil{return err}
    if kind!="personal"||role!="owner"{return requestProblem(403,"personal_reader_only")}
    return nil
}

func validMaterialText(value string, max int) bool {
    return utf8.ValidString(value)&&len(value)<=max&&!strings.ContainsRune(value,0)&&strings.TrimSpace(value)!=""
}

func materialIDs(w http.ResponseWriter,r *http.Request)(int64,int64,bool){
    id,ok:=workspaceID(r.PathValue("id"));if !ok{writeStatus(w,400,"invalid_workspace");return 0,0,false}
    rid,ok:=workspaceID(r.PathValue("resourceId"));if !ok{writeStatus(w,400,"invalid_request");return 0,0,false}
    return id,rid,true
}

func (a *authService) listOwnMaterials(w http.ResponseWriter,r *http.Request){
    a.workspaceRequest(w,r,"resource_list",func(ctx context.Context,q *db.Queries,s db.UserSession)(any,error){
        items,err:=q.ListOwnResources(ctx,s.UserID);if err!=nil{return nil,err}
        return map[string]any{"resources":rawObjects(items)},nil
    })
}

func (a *authService) getOwnMaterial(w http.ResponseWriter,r *http.Request){
    rid,ok:=workspaceID(r.PathValue("resourceId"));if !ok{writeStatus(w,400,"invalid_request");return}
    a.workspaceRequest(w,r,"resource_read",func(ctx context.Context,q *db.Queries,s db.UserSession)(any,error){
        data,err:=q.GetOwnResource(ctx,db.GetOwnResourceParams{ResourceID:rid,UserID:s.UserID})
        if err!=nil{return nil,err};return json.RawMessage(data),nil
    })
}

func (a *authService) listWorkspaceMaterials(w http.ResponseWriter,r *http.Request){
    id,ok:=workspaceID(r.PathValue("id"));if !ok{writeStatus(w,400,"invalid_workspace");return}
    a.workspaceRequest(w,r,"workspace_material_list",func(ctx context.Context,q *db.Queries,s db.UserSession)(any,error){
        if err:=personalMaterialAccess(ctx,q,id,s,"read");err!=nil{return nil,err}
        items,err:=q.ListWorkspaceResources(ctx,db.ListWorkspaceResourcesParams{WorkspaceID:id,UserID:s.UserID});if err!=nil{return nil,err}
        return map[string]any{"workspaceId":strconv.FormatInt(id,10),"resources":rawObjects(items)},nil
    })
}

func (a *authService) createWorkspaceMaterial(w http.ResponseWriter,r *http.Request){
    id,ok:=workspaceID(r.PathValue("id"));if !ok{writeStatus(w,400,"invalid_workspace");return}
    var req struct{Title string `json:"title"`;Body string `json:"body"`;Language string `json:"language"`}
    if !readAuthJSON(w,r,&req){return};req.Title=strings.TrimSpace(req.Title)
    if !workspaceName(req.Title)||!validMaterialText(req.Body,6000)||(req.Language!="en"&&req.Language!="vi"&&req.Language!="und"){writeStatus(w,400,"invalid_request");return}
    a.workspaceRequest(w,r,"workspace_material_create",func(ctx context.Context,q *db.Queries,s db.UserSession)(any,error){
        if err:=personalMaterialAccess(ctx,q,id,s,"edit");err!=nil{return nil,err}
        n,err:=q.CountOwnResources(ctx,s.UserID);if err!=nil{return nil,err}
        if n>=100{return nil,requestProblem(409,"resource_limit")}
        rid,err:=q.CreateOwnedResource(ctx,db.CreateOwnedResourceParams{UserID:s.UserID,Title:req.Title,Body:req.Body,Language:req.Language});if err!=nil{return nil,err}
        if _,err=q.AttachOwnedResource(ctx,db.AttachOwnedResourceParams{WorkspaceID:id,ResourceID:rid,UserID:s.UserID});err!=nil{return nil,err}
        return map[string]string{"id":strconv.FormatInt(rid,10),"status":"resource_created"},nil
    })
}

func (a *authService) attachWorkspaceMaterial(w http.ResponseWriter,r *http.Request){
    id,rid,ok:=materialIDs(w,r);if !ok{return}
    a.workspaceRequest(w,r,"workspace_material_attach",func(ctx context.Context,q *db.Queries,s db.UserSession)(any,error){
        if err:=personalMaterialAccess(ctx,q,id,s,"edit");err!=nil{return nil,err}
        if _,err:=q.AttachOwnedResource(ctx,db.AttachOwnedResourceParams{WorkspaceID:id,ResourceID:rid,UserID:s.UserID});err!=nil{return nil,err}
        return map[string]string{"status":"resource_attached"},nil
    })
}

func (a *authService) getWorkspaceMaterial(w http.ResponseWriter,r *http.Request){
    id,rid,ok:=materialIDs(w,r);if !ok{return}
    a.workspaceRequest(w,r,"workspace_material_read",func(ctx context.Context,q *db.Queries,s db.UserSession)(any,error){
        if err:=personalMaterialAccess(ctx,q,id,s,"read");err!=nil{return nil,err}
        data,err:=q.GetWorkspaceResource(ctx,db.GetWorkspaceResourceParams{WorkspaceID:id,ResourceID:rid,UserID:s.UserID});if err!=nil{return nil,err}
        return json.RawMessage(data),nil
    })
}

func (a *authService) addWorkspaceNote(w http.ResponseWriter,r *http.Request){
    id,rid,ok:=materialIDs(w,r);if !ok{return}
    var req struct{Quote string `json:"quote"`;Body string `json:"body"`}
    if !readAuthJSON(w,r,&req){return}
    if !validMaterialText(req.Body,2000)||len(req.Quote)>1000||strings.ContainsRune(req.Quote,0){writeStatus(w,400,"invalid_request");return}
    a.workspaceRequest(w,r,"workspace_note_create",func(ctx context.Context,q *db.Queries,s db.UserSession)(any,error){
        if err:=personalMaterialAccess(ctx,q,id,s,"edit");err!=nil{return nil,err}
        body,err:=q.GetWorkspaceResourceBody(ctx,db.GetWorkspaceResourceBodyParams{WorkspaceID:id,ResourceID:rid,UserID:s.UserID});if err!=nil{return nil,err}
        // No ambiguous automatic anchor. Empty quote is a resource-level note.
        if req.Quote!="" {
            first:=strings.Index(body,req.Quote)
            if first<0||strings.Contains(body[first+1:],req.Quote){return nil,requestProblem(409,"quote_not_unique")}
        }
        n,err:=q.CountResourceNotes(ctx,db.CountResourceNotesParams{WorkspaceID:id,ResourceID:rid});if err!=nil{return nil,err}
        if n>=100{return nil,requestProblem(409,"note_limit")}
        nid,err:=q.CreateWorkspaceNote(ctx,db.CreateWorkspaceNoteParams{WorkspaceID:id,ResourceID:rid,UserID:s.UserID,Quote:req.Quote,Body:req.Body});if err!=nil{return nil,err}
        return map[string]string{"id":strconv.FormatInt(nid,10),"status":"note_created"},nil
    })
}

func (a *authService) deleteWorkspaceNote(w http.ResponseWriter,r *http.Request){
    id,rid,ok:=materialIDs(w,r);if !ok{return}
    nid,ok:=workspaceID(r.PathValue("noteId"));if !ok{writeStatus(w,400,"invalid_request");return}
    a.workspaceRequest(w,r,"workspace_note_delete",func(ctx context.Context,q *db.Queries,s db.UserSession)(any,error){
        if err:=personalMaterialAccess(ctx,q,id,s,"edit");err!=nil{return nil,err}
        n,err:=q.DeleteOwnWorkspaceNote(ctx,db.DeleteOwnWorkspaceNoteParams{NoteID:nid,WorkspaceID:id,ResourceID:rid,UserID:s.UserID});if err!=nil{return nil,err}
        if n!=1{return nil,requestProblem(404,"note_not_found")}
        return map[string]string{"status":"note_deleted"},nil
    })
}

func (a *authService) detachWorkspaceMaterial(w http.ResponseWriter,r *http.Request){
    id,rid,ok:=materialIDs(w,r);if !ok{return}
    a.workspaceRequest(w,r,"workspace_material_detach",func(ctx context.Context,q *db.Queries,s db.UserSession)(any,error){
        if err:=personalMaterialAccess(ctx,q,id,s,"edit");err!=nil{return nil,err}
        n,err:=q.DetachWorkspaceResource(ctx,db.DetachWorkspaceResourceParams{WorkspaceID:id,ResourceID:rid,UserID:s.UserID});if err!=nil{return nil,err}
        if n!=1{return nil,requestProblem(409,"resource_still_in_use")}
        return map[string]string{"status":"resource_detached"},nil
    })
}

func (a *authService) deleteOwnMaterial(w http.ResponseWriter,r *http.Request){
    rid,ok:=workspaceID(r.PathValue("resourceId"));if !ok{writeStatus(w,400,"invalid_request");return}
    a.workspaceRequest(w,r,"resource_delete",func(ctx context.Context,q *db.Queries,s db.UserSession)(any,error){
        n,err:=q.DeleteUnusedOwnedResource(ctx,db.DeleteUnusedOwnedResourceParams{ResourceID:rid,UserID:s.UserID});if err!=nil{return nil,err}
        if n!=1{return nil,requestProblem(409,"resource_still_in_use")}
        return map[string]string{"status":"resource_deleted"},nil
    })
}
