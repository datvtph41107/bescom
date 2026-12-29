package context

import (
	"encoding/json"
	"net/http"
)

type APIContext struct {
	Resp http.ResponseWriter
	Req  *http.Request
}

func APIHandler(handler func(*APIContext)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		handler(&APIContext{
			Resp: w,
			Req:  r,
		})
	}
}

func (ctx *APIContext) JSON(status int, data any) {
	body, err := json.Marshal(data)
	if err != nil {
		status = http.StatusInternalServerError
		body = []byte(`{"message":"Internal Server Error"}`)
	}

	ctx.Resp.Header().Set("Content-Type", "application/json")
	ctx.Resp.WriteHeader(status)

	_, _ = ctx.Resp.Write(append(body, '\n'))
}

type APIError struct {
	Message string `json:"message"`
}

func (ctx *APIContext) Error(status int, message string) {
	ctx.JSON(status, APIError{
		Message: message,
	})
}
