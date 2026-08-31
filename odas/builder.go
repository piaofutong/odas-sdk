package odas

import (
	"bytes"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/piaofutong/odas-sdk/odas/utils"
)

type IBuilder interface {
	WithToken(token string)
	Build(req IRequest) (*http.Request, error)
}

type RequestBuilder struct {
	token     string
	accessKey string
	baseURL   string // 实例级别 baseURL，为空时使用包级全局变量
}

func (r *RequestBuilder) WithToken(token string) {
	r.token = token
}

func (r *RequestBuilder) WithAccessKey(accessKey string) *RequestBuilder {
	r.accessKey = accessKey
	return r
}

func (r *RequestBuilder) Build(req IRequest) (*http.Request, error) {
	if req.AuthRequired() && r.token == "" {
		return nil, fmt.Errorf("token is required")
	}

	// 优先使用实例级别 baseURL，否则使用包级全局变量
	bu := r.baseURL
	if bu == "" {
		bu = baseURL
	}
	u := fmt.Sprintf("%s%s", bu, req.Api())
	request, err := http.NewRequest(req.Method(), u, bytes.NewBuffer(req.Body()))
	if err != nil {
		return nil, err
	}

	request.Header.Set("Content-Type", req.ContentType())

	if r.token != "" {
		timestamp := strconv.Itoa(int(time.Now().UnixMilli()))
		request.Header.Set("X-TOKEN", r.token)
		request.Header.Set("X-TIMESTAMP", timestamp)
		uri, _ := url.PathUnescape(req.Api())
		signature := utils.Signature{
			AccessKey: r.accessKey,
			Method:    req.Method(),
			Uri:       uri,
			Token:     r.token,
			Timestamp: timestamp,
		}
		request.Header.Set("X-SIGNATURE", signature.Sign())
	}

	return request, nil
}

func NewBuilder(accessKey string) IBuilder {
	builder := &RequestBuilder{}
	builder.WithAccessKey(accessKey)
	return builder
}

// NewBuilderWithBaseURL 创建带有自定义 baseURL 的 Builder
func NewBuilderWithBaseURL(accessKey, bu string) IBuilder {
	builder := &RequestBuilder{
		baseURL: bu,
	}
	builder.WithAccessKey(accessKey)
	return builder
}
