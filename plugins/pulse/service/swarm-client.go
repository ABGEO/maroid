package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"golang.org/x/time/rate"
	"resty.dev/v3"

	"github.com/abgeo/maroid/plugins/pulse/config"
	"github.com/abgeo/maroid/plugins/pulse/dto"
	"github.com/abgeo/maroid/plugins/pulse/errs"
	"github.com/abgeo/maroid/plugins/pulse/model"
)

const (
	// SwarmPageSize is the count of Swarm check-ins that one page asks for, the most
	// that Swarm gives.
	SwarmPageSize = 250

	swarmInterval    = time.Second
	swarmRefusedType = "invalid_auth"
)

// SwarmWindow names one page of the Swarm check-ins: the moments after After, and
// before Before when it is set, oldest first, from the item Offset.
type SwarmWindow struct {
	After  time.Time
	Before *time.Time
	Offset int
}

// SwarmPage is one page of the Swarm check-ins. Read counts the items that Swarm
// answered, and Checkins holds those that pulse records.
type SwarmPage struct {
	Checkins []model.SwarmCheckin
	Read     int
	Skipped  int
}

// SwarmSource reads the Swarm account and the Swarm check-ins of a person.
type SwarmSource interface {
	Exchange(ctx context.Context, code string, redirect string) (string, error)
	Self(ctx context.Context, token string) (string, error)
	Checkins(ctx context.Context, token string, window SwarmWindow) (SwarmPage, error)
}

// SwarmClient reads Swarm with the app of Maroid of the configuration.
type SwarmClient struct {
	api     *resty.Client
	auth    *resty.Client
	cfg     config.SwarmConfig
	limiter *rate.Limiter
}

var _ SwarmSource = (*SwarmClient)(nil)

// NewSwarmClient creates a SwarmClient. Every request of the client waits on one
// limiter, so the process builds one client.
func NewSwarmClient(cfg config.SwarmConfig) *SwarmClient {
	build := func(base string) *resty.Client {
		return resty.New().
			SetContentDecompresserKeys([]string{offeredEncoding}).
			SetBaseURL(base).
			SetHeader("Accept", "application/json").
			SetResponseBodyLimit(maxAnswerBytes).
			SetTimeout(cfg.Timeout)
	}

	return &SwarmClient{
		api:  build(cfg.APIURL),
		auth: build(cfg.AuthURL),
		cfg:  cfg,
		// PULSE-NFR-011: one request a second for the process.
		limiter: rate.NewLimiter(rate.Every(swarmInterval), 1),
	}
}

// Exchange trades the authorization code for the Swarm token. The return address
// is the one that the connect sent.
func (c *SwarmClient) Exchange(ctx context.Context, code string, redirect string) (string, error) {
	body, err := c.send(ctx, c.auth.R().SetQueryParams(map[string]string{
		"client_id":     c.cfg.ClientID,
		"client_secret": c.cfg.ClientSecret,
		"grant_type":    "authorization_code",
		"redirect_uri":  redirect,
		"code":          code,
	}), "/oauth2/access_token")
	if err != nil {
		return "", err
	}

	var answer dto.SwarmTokenAnswer
	if err = json.Unmarshal(body, &answer); err != nil || answer.AccessToken == "" {
		return "", fmt.Errorf("%w: the exchange answered no token", errs.ErrSwarmSource)
	}

	return answer.AccessToken, nil
}

// Self answers the Swarm user id of the person who holds the token.
func (c *SwarmClient) Self(ctx context.Context, token string) (string, error) {
	body, err := c.send(ctx, c.authorized(token), "/v2/users/self")
	if err != nil {
		return "", err
	}

	var answer dto.SwarmSelfAnswer
	if err = json.Unmarshal(body, &answer); err != nil || answer.Response.User.ID == "" {
		return "", fmt.Errorf("%w: the answer names no user", errs.ErrSwarmSource)
	}

	return answer.Response.User.ID, nil
}

// Checkins reads one page of the Swarm check-ins of the window, oldest first.
//
// PULSE-DD-059: Swarm does not document afterTimestamp, so the client keeps only the
// items inside the window.
func (c *SwarmClient) Checkins(
	ctx context.Context,
	token string,
	window SwarmWindow,
) (SwarmPage, error) {
	query := map[string]string{
		"limit":          strconv.Itoa(SwarmPageSize),
		"offset":         strconv.Itoa(window.Offset),
		"sort":           "oldestfirst",
		"afterTimestamp": strconv.FormatInt(window.After.Unix(), 10),
	}
	if window.Before != nil {
		query["beforeTimestamp"] = strconv.FormatInt(window.Before.Unix(), 10)
	}

	body, err := c.send(ctx, c.authorized(token).SetQueryParams(query), "/v2/users/self/checkins")
	if err != nil {
		return SwarmPage{}, err
	}

	var answer dto.SwarmCheckinsAnswer
	if err = json.Unmarshal(body, &answer); err != nil {
		return SwarmPage{}, fmt.Errorf(
			"%w: decoding the Swarm check-ins: %w",
			errs.ErrSwarmSource,
			err,
		)
	}

	items := answer.Response.Checkins.Items
	result := SwarmPage{Read: len(items)}

	for _, item := range items {
		checkin, kept := item.Model()
		if !kept {
			result.Skipped++

			continue
		}

		if !checkin.OccurredAt.After(window.After) ||
			(window.Before != nil && !checkin.OccurredAt.Before(*window.Before)) {
			continue
		}

		result.Checkins = append(result.Checkins, checkin)
	}

	return result, nil
}

func (c *SwarmClient) authorized(token string) *resty.Request {
	return c.api.R().
		SetHeader("Authorization", "Bearer "+token).
		SetQueryParam("v", c.cfg.Version)
}

// send waits on the limiter and runs the request. An error names the status and the
// kind of error of Swarm, never the address or the body, which can carry a secret.
//
// PULSE-INV-012: no error carries the token, the code, or the client secret.
func (c *SwarmClient) send(
	ctx context.Context,
	request *resty.Request,
	path string,
) ([]byte, error) {
	if err := c.limiter.Wait(ctx); err != nil {
		return nil, fmt.Errorf("waiting for Swarm: %w", err)
	}

	resp, err := request.SetContext(ctx).Get(path)
	if err != nil {
		if requestErr, isRequestErr := errors.AsType[*url.Error](err); isRequestErr {
			err = requestErr.Err
		}

		return nil, fmt.Errorf("%w: %w", errs.ErrSwarmSource, err)
	}

	if resp.StatusCode() == http.StatusOK {
		return resp.Bytes(), nil
	}

	var answer struct {
		Meta dto.SwarmMeta `json:"meta"`
	}

	_ = json.Unmarshal(resp.Bytes(), &answer)

	// PULSE-FR-113: Swarm refused the token, and only a new connect gives another.
	if resp.StatusCode() == http.StatusUnauthorized && answer.Meta.ErrorType == swarmRefusedType {
		return nil, errs.ErrSwarmRefused
	}

	return nil, fmt.Errorf(
		"%w: [%d] %s",
		errs.ErrSwarmSource,
		resp.StatusCode(),
		answer.Meta.ErrorType,
	)
}
