package dto

type RoutingResponse struct {
	Payload []byte `json:"payload"`
	Name    string `json:"name"`
}
