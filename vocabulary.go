package main

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"

	db "github.com/datvtph41107/bescom/db/sqlc"
	"github.com/jackc/pgx/v5"
)

type languageView struct {
	ID string `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
}

func (a *authService) listLanguages(w http.ResponseWriter, r *http.Request) {
	a.workspaceRequestTx(w, r, "language_list", func(ctx context.Context, tx pgx.Tx, _ *db.Queries, _ db.UserSession) (any, error) {
		rows, err := tx.Query(ctx, "SELECT id::text, code, name FROM languages ORDER BY id")
		if err != nil { return nil, err }
		defer rows.Close()
		items := make([]languageView, 0)
		for rows.Next() {
			var item languageView
			if err := rows.Scan(&item.ID, &item.Code, &item.Name); err != nil { return nil, err }
			items = append(items, item)
		}
		if err := rows.Err(); err != nil { return nil, err }
		return map[string]any{"languages": items}, nil
	})
}

type vocabularyInput struct {
	LanguageID string `json:"languageId"`
	MeaningLanguageID string `json:"meaningLanguageId"`
	Expression string `json:"expression"`
	Meaning string `json:"meaning"`
	Example string `json:"example"`
	Revision int32 `json:"revision"`
}

type vocabularyView struct {
	ID string `json:"id"`
	WorkspaceID string `json:"workspaceId"`
	LanguageID string `json:"languageId"`
	MeaningLanguageID string `json:"meaningLanguageId,omitempty"`
	Expression string `json:"expression"`
	Meaning string `json:"meaning"`
	Example string `json:"example,omitempty"`
	Revision int32 `json:"revision"`
}

// Validate a private, user-authored entry. Same spelling is not a unique identity.
func (in *vocabularyInput) validate() (int64, *int64, bool) {
	in.Expression = strings.TrimSpace(in.Expression)
	in.Meaning = strings.TrimSpace(in.Meaning)
	in.Example = strings.TrimSpace(in.Example)
	id, ok := workspaceID(in.LanguageID)
	if !ok || !validMaterialText(in.Expression, 500) || !validMaterialText(in.Meaning, 2000) ||
		(in.Example != "" && !validMaterialText(in.Example, 3000)) {
		return 0, nil, false
	}
	if in.MeaningLanguageID == "" { return id, nil, true }
	mid, ok := workspaceID(in.MeaningLanguageID)
	if !ok { return 0, nil, false }
	return id, &mid, true
}

func checkVocabularyLanguages(ctx context.Context, tx pgx.Tx, id int64, meaningID *int64) error {
	var valid bool
	err := tx.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM languages WHERE id=$1) AND ($2::bigint IS NULL OR EXISTS (SELECT 1 FROM languages WHERE id=$2))", id, meaningID).Scan(&valid)
	if err != nil { return err }
	if !valid { return requestProblem(400, "invalid_language") }
	return nil
}

// The language catalog is read-only. Personal Workspace membership is
// checked and locked using the existing active session transaction.
func (a *authService) listVocabulary(w http.ResponseWriter, r *http.Request) {
	wid, ok := workspaceID(r.PathValue("id"))
	if !ok { writeStatus(w, 400, "invalid_workspace"); return }
	var after int64
	if value := r.URL.Query().Get("after"); value != "" {
		after, ok = workspaceID(value)
		if !ok { writeStatus(w, 400, "invalid_request"); return }
	}
	a.workspaceRequestTx(w, r, "vocabulary_list", func(ctx context.Context, tx pgx.Tx, q *db.Queries, s db.UserSession) (any, error) {
		if err := personalMaterialAccess(ctx, q, wid, s, "read"); err != nil { return nil, err }
		rows, err := tx.Query(ctx, `
			SELECT id::text, origin_workspace_id::text, language_id::text,
			       COALESCE(meaning_language_id::text,''), expression, meaning, COALESCE(example,''), revision
			FROM vocabulary_items
			WHERE origin_workspace_id=$1 AND user_id=$2 AND visibility='private' AND id>$3
			ORDER BY id LIMIT 101`, wid, s.UserID, after)
		if err != nil { return nil, err }
		defer rows.Close()
		items := make([]vocabularyView, 0, 101)
		for rows.Next() {
			var item vocabularyView
			if err := rows.Scan(&item.ID, &item.WorkspaceID, &item.LanguageID, &item.MeaningLanguageID, &item.Expression, &item.Meaning, &item.Example, &item.Revision); err != nil { return nil, err }
			items = append(items, item)
		}
		if err := rows.Err(); err != nil { return nil, err }
		next := ""
		if len(items) > 100 {
			items = items[:100]
			next = items[99].ID
		}
		return map[string]any{"workspaceId": strconv.FormatInt(wid,10), "items":items, "nextAfter":next}, nil
	})
}

func (a *authService) createVocabulary(w http.ResponseWriter, r *http.Request) {
	wid, ok := workspaceID(r.PathValue("id"))
	if !ok { writeStatus(w,400,"invalid_workspace"); return }
	var in vocabularyInput
	if !readAuthJSON(w,r,&in) { return }
	languageID, meaningID, ok := in.validate()
	if !ok || in.Revision != 0 { writeStatus(w,400,"invalid_request"); return }
	a.workspaceRequestTx(w,r,"vocabulary_create",func(ctx context.Context,tx pgx.Tx,q *db.Queries,s db.UserSession)(any,error){
		if err := personalMaterialAccess(ctx,q,wid,s,"edit"); err != nil { return nil,err }
		if err := checkVocabularyLanguages(ctx,tx,languageID,meaningID); err != nil { return nil,err }
		var id int64
		err := tx.QueryRow(ctx,`
			INSERT INTO vocabulary_items (origin_workspace_id,user_id,language_id,meaning_language_id,expression,meaning,example)
			VALUES ($1,$2,$3,$4,$5,$6,NULLIF($7,'')) RETURNING id`,
			wid,s.UserID,languageID,meaningID,in.Expression,in.Meaning,in.Example).Scan(&id)
		if err != nil { return nil,err }
		return map[string]any{"id":strconv.FormatInt(id,10),"revision":1,"status":"vocabulary_created"},nil
	})
}

func (a *authService) updateVocabulary(w http.ResponseWriter,r *http.Request) {
	wid,ok := workspaceID(r.PathValue("id"))
	id,validID := workspaceID(r.PathValue("itemId"))
	if !ok || !validID { writeStatus(w,400,"invalid_request"); return }
	var in vocabularyInput
	if !readAuthJSON(w,r,&in) { return }
	languageID,meaningID,ok := in.validate()
	if !ok || in.Revision <= 0 || in.Revision == 2147483647 { writeStatus(w,400,"invalid_request"); return }
	a.workspaceRequestTx(w,r,"vocabulary_update",func(ctx context.Context,tx pgx.Tx,q *db.Queries,s db.UserSession)(any,error){
		if err := personalMaterialAccess(ctx,q,wid,s,"edit"); err != nil { return nil,err }
		if err := checkVocabularyLanguages(ctx,tx,languageID,meaningID); err != nil { return nil,err }
		var revision int32
		err := tx.QueryRow(ctx,`
			UPDATE vocabulary_items SET language_id=$1,meaning_language_id=$2,expression=$3,meaning=$4,
			    example=NULLIF($5,''),revision=revision+1,updated_at=now()
			WHERE id=$6 AND origin_workspace_id=$7 AND user_id=$8 AND visibility='private' AND revision=$9
			RETURNING revision`,languageID,meaningID,in.Expression,in.Meaning,in.Example,id,wid,s.UserID,in.Revision).Scan(&revision)
		if errors.Is(err,pgx.ErrNoRows) { return nil,vocabularyConflict(ctx,tx,id,wid,s.UserID) }
		if err != nil { return nil,err }
		return map[string]any{"id":strconv.FormatInt(id,10),"revision":revision,"status":"vocabulary_updated"},nil
	})
}

func vocabularyConflict(ctx context.Context,tx pgx.Tx,id,wid,userID int64) error {
	var exists bool
	err := tx.QueryRow(ctx,`SELECT EXISTS (SELECT 1 FROM vocabulary_items WHERE id=$1 AND origin_workspace_id=$2 AND user_id=$3 AND visibility='private')`,id,wid,userID).Scan(&exists)
	if err != nil { return err }
	if !exists { return requestProblem(404,"vocabulary_not_found") }
	return requestProblem(409,"vocabulary_changed")
}

func (a *authService) deleteVocabulary(w http.ResponseWriter,r *http.Request) {
	wid,ok := workspaceID(r.PathValue("id"))
	id,validID := workspaceID(r.PathValue("itemId"))
	revision,err := strconv.ParseInt(r.URL.Query().Get("revision"),10,32)
	if !ok || !validID || err != nil || revision <= 0 { writeStatus(w,400,"invalid_request"); return }
	a.workspaceRequestTx(w,r,"vocabulary_delete",func(ctx context.Context,tx pgx.Tx,q *db.Queries,s db.UserSession)(any,error){
		if err := personalMaterialAccess(ctx,q,wid,s,"edit"); err != nil { return nil,err }
		tag,err := tx.Exec(ctx,`DELETE FROM vocabulary_items WHERE id=$1 AND origin_workspace_id=$2 AND user_id=$3 AND visibility='private' AND revision=$4`,id,wid,s.UserID,int32(revision))
		if err != nil { return nil,err }
		if tag.RowsAffected()!=1 { return nil,vocabularyConflict(ctx,tx,id,wid,s.UserID) }
		return map[string]string{"status":"vocabulary_deleted"},nil
	})
}
