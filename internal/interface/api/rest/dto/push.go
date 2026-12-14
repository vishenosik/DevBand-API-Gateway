package dto

type VAPIDPublicKeyResponse struct {
	PublicKey string `json:"public_key"`
}

type PushSubscriptionRequest struct {
	Endpoint string          `json:"endpoint"`
	Keys     PushKeysRequest `json:"keys"`
}

type PushKeysRequest struct {
	P256dh string `json:"p256dh"`
	Auth   string `json:"auth"`
}

type UnsubscribePushRequest struct {
	Endpoint string `json:"endpoint"`
}

type PushSubscriptionResponse struct {
	ID        string `json:"id"`
	Endpoint  string `json:"endpoint"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}
