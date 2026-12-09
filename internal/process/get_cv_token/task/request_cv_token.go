package task

import (
	"context"
)

type GatewayClient interface {
	RequestCVToken(ctx context.Context, code, lang, captchaID string) (string, error)
}

type RequestCVTokenTask struct {
	gatewayClient GatewayClient
}

func NewRequestCVTokenTask(gatewayClient GatewayClient) *RequestCVTokenTask {
	return &RequestCVTokenTask{
		gatewayClient: gatewayClient,
	}
}

func (t *RequestCVTokenTask) Execute(ctx context.Context, code, lang, captchaID string) (string, error) {
	return t.gatewayClient.RequestCVToken(ctx, code, lang, captchaID)
}
