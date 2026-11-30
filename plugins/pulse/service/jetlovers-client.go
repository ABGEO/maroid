package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"time"

	"golang.org/x/time/rate"
	"resty.dev/v3"

	"github.com/abgeo/maroid/plugins/pulse/config"
	"github.com/abgeo/maroid/plugins/pulse/dto"
	"github.com/abgeo/maroid/plugins/pulse/errs"
	"github.com/abgeo/maroid/plugins/pulse/model"
)

const jetLoversInterval = time.Second

// JetLoversPage is one page of the flights of a person. Read counts the items that
// JetLovers answered, Flights holds those that pulse records, and TotalPages is the
// count of pages that JetLovers holds.
type JetLoversPage struct {
	Flights    []model.JetLoversFlight
	Read       int
	Skipped    int
	TotalPages int
}

// JetLoversSource signs a person in at JetLovers and reads their flights.
type JetLoversSource interface {
	SignIn(ctx context.Context, email string, password string) (string, int64, error)
	SignOut(ctx context.Context, token string) error
	Flights(ctx context.Context, token string, userID int64, page int) (JetLoversPage, error)
}

// JetLoversClient reads JetLovers at the address of the configuration.
type JetLoversClient struct {
	api     *resty.Client
	limiter *rate.Limiter
}

var _ JetLoversSource = (*JetLoversClient)(nil)

// NewJetLoversClient creates a JetLoversClient. Every request of the client waits on
// one limiter, so the process builds one client.
func NewJetLoversClient(cfg config.JetLoversConfig) *JetLoversClient {
	return &JetLoversClient{
		api: resty.New().
			SetContentDecompresserKeys([]string{offeredEncoding}).
			SetBaseURL(cfg.APIURL).
			SetHeader("Accept", "application/json").
			SetResponseBodyLimit(maxAnswerBytes).
			SetTimeout(cfg.Timeout),
		limiter: rate.NewLimiter(rate.Every(jetLoversInterval), 1),
	}
}

// SignIn signs the person in with the email and the password, and answers the
// JetLovers token and the JetLovers user id.
func (c *JetLoversClient) SignIn(
	ctx context.Context,
	email string,
	password string,
) (string, int64, error) {
	request := c.api.R().
		SetHeader("Content-Type", "application/json").
		SetBody(map[string]string{"email": email, "password": password})

	body, err := c.send(ctx, request, http.MethodPost, "/login/email",
		http.StatusUnauthorized, http.StatusUnprocessableEntity)
	if err != nil {
		return "", 0, err
	}

	var answer dto.JetLoversSignInAnswer
	if err = json.Unmarshal(body, &answer); err != nil {
		return "", 0, fmt.Errorf("%w: decoding the sign in: %w", errs.ErrJetLoversSource, err)
	}

	if answer.Token == "" || answer.User.ID <= 0 {
		return "", 0, fmt.Errorf("%w: the sign in answered no token", errs.ErrJetLoversSource)
	}

	return answer.Token, answer.User.ID, nil
}

// SignOut ends the session of the token at JetLovers.
func (c *JetLoversClient) SignOut(ctx context.Context, token string) error {
	_, err := c.send(ctx, c.authorized(token), http.MethodDelete, "/login")

	return err
}

// Flights reads one page of the flights of the person, the oldest date first. The
// first page is 1.
func (c *JetLoversClient) Flights(
	ctx context.Context,
	token string,
	userID int64,
	page int,
) (JetLoversPage, error) {
	request := c.authorized(token).SetQueryParams(map[string]string{
		"page":      strconv.Itoa(page),
		"order_by":  "dt",
		"order_dir": "asc",
	})

	path := "/users/" + strconv.FormatInt(userID, 10) + "/flights"

	body, err := c.send(ctx, request, http.MethodGet, path, http.StatusForbidden)
	if err != nil {
		return JetLoversPage{}, err
	}

	var answer dto.JetLoversFlightsAnswer
	if err = json.Unmarshal(body, &answer); err != nil {
		return JetLoversPage{}, fmt.Errorf(
			"%w: decoding the flights: %w",
			errs.ErrJetLoversSource,
			err,
		)
	}

	result := JetLoversPage{Read: len(answer.Data), TotalPages: answer.Meta.Pagination.TotalPages}

	for i := range answer.Data {
		flight, kept := answer.Data[i].Model()
		if !kept {
			result.Skipped++

			continue
		}

		result.Flights = append(result.Flights, flight)
	}

	return result, nil
}

// authorized sets the token with no scheme, as the site of JetLovers sends it.
func (c *JetLoversClient) authorized(token string) *resty.Request {
	return c.api.R().SetHeader("Authorization", token)
}

// send waits on the limiter and runs the request. A status of refused answers
// errs.ErrJetLoversRefused. An error names the status alone, never the address or the
// body, which can carry a secret.
func (c *JetLoversClient) send(
	ctx context.Context,
	request *resty.Request,
	method string,
	path string,
	refused ...int,
) ([]byte, error) {
	if err := c.limiter.Wait(ctx); err != nil {
		return nil, fmt.Errorf("waiting for JetLovers: %w", err)
	}

	resp, err := request.SetContext(ctx).Execute(method, path)
	if err != nil {
		if requestErr, isRequestErr := errors.AsType[*url.Error](err); isRequestErr {
			err = requestErr.Err
		}

		return nil, fmt.Errorf("%w: %w", errs.ErrJetLoversSource, err)
	}

	status := resp.StatusCode()
	if status >= http.StatusOK && status < http.StatusMultipleChoices {
		return resp.Bytes(), nil
	}

	if slices.Contains(refused, status) {
		return nil, errs.ErrJetLoversRefused
	}

	return nil, fmt.Errorf("%w: [%d]", errs.ErrJetLoversSource, status)
}
