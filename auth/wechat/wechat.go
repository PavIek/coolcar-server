package wechat

import (
	"fmt"

	"github.com/medivhzhan/weapp/v3"
	"github.com/medivhzhan/weapp/v3/auth"
)

type Service struct {
	AppID     string
	AppSecret string
}

func (s *Service) Resolve(code string) (string, error) {
	sdk := weapp.NewClient(s.AppID, s.AppSecret)
	cli := sdk.NewAuth()
	resp, err := cli.Code2Session(&auth.Code2SessionRequest{
		Appid:     s.AppID,
		Secret:    s.AppSecret,
		JsCode:    code,
		GrantType: "authorization_code",
	})
	if err != nil {
		return "", fmt.Errorf("weapp.Login: %v", err)
	}
	if err := resp.GetResponseError(); err != nil {
		return "", fmt.Errorf("weapp response error: %v", err)
	}
	return resp.Openid, nil
}
