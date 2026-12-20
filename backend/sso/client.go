// Package sso communicates with the private Domyshev authentication service.
package sso

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const CookieName = "__Host-domyshev_sso"

var ErrUnauthorized = errors.New("authentication rejected")
var ErrRateLimited = errors.New("authentication rate limited")

type Identity struct {
	ID        string `json:"id"`
	Email     string `json:"email"`
	ExpiresAt int64  `json:"expires_at"`
	Token     string `json:"token"`
}
type Client struct {
	base, client, secret string
	http                 *http.Client
}

func New(base, client, secret string) (*Client, error) {
	u, err := url.Parse(base)
	if err != nil || u.Scheme != "http" || u.Host != "domyshev-auth:8080" || u.Path != "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || len(secret) < 32 || !strings.Contains("|dw|health|download|", "|"+client+"|") {
		return nil, errors.New("invalid SSO configuration")
	}
	return &Client{base: base, client: client, secret: secret, http: &http.Client{Timeout: 15 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}, nil
}
func (c *Client) call(ctx context.Context, action string, body map[string]string, out *Identity) error {
	data, err := json.Marshal(body)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.base+"/internal/"+c.client+"/"+action, bytes.NewReader(data))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.secret)
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	switch resp.StatusCode {
	case 401:
		return ErrUnauthorized
	case 429:
		return ErrRateLimited
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("authentication service status %d", resp.StatusCode)
	}
	if out != nil {
		if err = json.NewDecoder(resp.Body).Decode(out); err != nil {
			return err
		}
		if out.Email == "" || out.ID == "" || out.ExpiresAt <= time.Now().Unix() {
			return ErrUnauthorized
		}
	}
	return nil
}
func (c *Client) Request(ctx context.Context, email string) error {
	return c.call(ctx, "request", map[string]string{"email": email}, nil)
}
func (c *Client) Verify(ctx context.Context, email, code string) (Identity, error) {
	var i Identity
	err := c.call(ctx, "verify", map[string]string{"email": email, "code": code}, &i)
	if err == nil && i.Token == "" {
		err = ErrUnauthorized
	}
	return i, err
}
func (c *Client) Session(ctx context.Context, token string) (Identity, error) {
	var i Identity
	err := c.call(ctx, "session", map[string]string{"token": token}, &i)
	return i, err
}
func (c *Client) Logout(ctx context.Context, token string) error {
	return c.call(ctx, "logout", map[string]string{"token": token}, nil)
}
