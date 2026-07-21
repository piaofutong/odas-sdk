package odas

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
)

type DoOption struct {
	Token string
}

func NewDoOption() *DoOption {
	return &DoOption{}
}

type Option func(options *DoOption)

func WithToken(token string) Option {
	return func(options *DoOption) {
		options.Token = token
	}
}

type IAM struct {
	AccessId  string
	AccessKey string
	baseURL   string // 实例级别 baseURL，为空时使用包级全局变量

	mutex   sync.Mutex
	Builder IBuilder
	Client  IClient
}

func (o *IAM) SetBuilder(builder IBuilder) {
	o.mutex.Lock()
	defer o.mutex.Unlock()
	o.Builder = builder
}

func (o *IAM) Do(req IRequest, v any, opts ...Option) error {
	if o.Builder == nil {
		o.mutex.Lock()
		if o.Builder == nil {
			if o.baseURL != "" {
				o.Builder = NewBuilderWithBaseURL(o.AccessKey, o.baseURL)
			} else {
				o.Builder = NewBuilder(o.AccessKey)
			}
		}
		o.mutex.Unlock()
	}
	var options = NewDoOption()
	for _, opt := range opts {
		opt(options)
	}
	if options.Token != "" {
		o.Builder.WithToken(options.Token)
	}
	request, err := o.Builder.Build(req)
	if err != nil {
		return err
	}
	return o.Client.Do(request, v)
}

// IAMOption IAM 实例配置选项
type IAMOption func(*IAM)

// WithIAMBaseURL 设置实例级别的 baseURL，优先于全局 baseURL
func WithIAMBaseURL(url string) IAMOption {
	return func(iam *IAM) {
		iam.baseURL = url
	}
}

func NewIAM(accessId, accessKey string, opts ...IAMOption) *IAM {
	iam := &IAM{
		AccessId:  accessId,
		AccessKey: accessKey,
		Client:    NewClient(),
	}
	for _, opt := range opts {
		opt(iam)
	}
	if iam.baseURL != "" {
		iam.Builder = NewBuilderWithBaseURL(accessKey, iam.baseURL)
	} else {
		iam.Builder = NewBuilder(accessKey)
	}
	return iam
}

type IClient interface {
	Do(req *http.Request, v any) error
}

type Client struct {
}

func (o *Client) Do(request *http.Request, v any) error {
	cli := http.Client{}
	response, err := cli.Do(request)
	if err != nil {
		return err
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		respBytes, err := io.ReadAll(response.Body)
		if err != nil {
			return fmt.Errorf("status code %d, body read error: %w", response.StatusCode, err)
		}
		var reply Response
		err = json.Unmarshal(respBytes, &reply)
		if err != nil {
			return fmt.Errorf("status code %d, body unmarshal error: %w", response.StatusCode, err)
		}

		return fmt.Errorf("status code %d, error: %d, message: %s", response.StatusCode, reply.GetCode(), reply.GetMsg())
	}
	respBytes, err := io.ReadAll(response.Body)
	if err != nil {
		return err
	}
	var reply Response
	err = json.Unmarshal(respBytes, &reply)
	if err != nil {
		return err
	}
	if !reply.IsOk() {
		return fmt.Errorf("code %d, message: %s", reply.Code, reply.GetMsg())
	}
	err = json.Unmarshal(reply.GetResult(), &v)
	if err != nil {
		return err
	}
	return nil
}

func NewClient() *Client {
	return &Client{}
}
