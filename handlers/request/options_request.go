package request

type OptionsRequest struct{}

func (r *OptionsRequest) Validate() error {
	return nil
}
