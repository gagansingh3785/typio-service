package handlers

import (
	"context"
	"net/http"

	"github.com/gagansingh3785/typio-service/handlers/request"
	"github.com/gagansingh3785/typio-service/handlers/response"
)

func OptionsHandler() http.HandlerFunc {
	return Handler(
		func(ctx context.Context, r *http.Request) (*request.OptionsRequest, error) {
			return &request.OptionsRequest{}, nil
		},
		func(ctx context.Context, r *request.OptionsRequest) (any, error) {
			return nil, nil
		},
		func(ctx context.Context, _ any) *response.OptionsResponse {
			return &response.OptionsResponse{}
		},
	)
}
