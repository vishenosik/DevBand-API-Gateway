package dto

const (
	MessageTypeServices = "services"
	MessageTypeService  = "service"
)

type Message struct {
	Type string    `json:"type"`
	Data []Service `json:"data"`
}

type ServiceMessage struct {
	Type string  `json:"type"`
	Data Service `json:"data"`
}
