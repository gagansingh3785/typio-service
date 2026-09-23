package response

import "net/http"

type OptionsResponse struct{}

func (r *OptionsResponse) GetStatus() int {
	return http.StatusOK
}
