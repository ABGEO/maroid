package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"

	"resty.dev/v3"

	"github.com/abgeo/maroid/plugins/pulse/config"
	"github.com/abgeo/maroid/plugins/pulse/dto"
	"github.com/abgeo/maroid/plugins/pulse/errs"
	"github.com/abgeo/maroid/plugins/pulse/model"
)

const (
	// placeUserAgent names the client, as the usage policy of the default place
	// source demands.
	placeUserAgent = "Maroid/%s (pulse place lookup)"
	// cityZoom asks the place source for the city and nothing finer.
	cityZoom = "10"
	// offeredEncoding leaves out deflate. Resty v3.0.0-rc.4 reads deflate as raw
	// DEFLATE, while RFC 9110 and Open-Meteo send it inside zlib, so the body reads
	// empty.
	offeredEncoding = "gzip"
	maxAnswerBytes  = 1 << 20
	maxBodyInError  = 256
	cellDecimals    = 2
)

// PlaceSource names the place of a cell.
type PlaceSource interface {
	Reverse(ctx context.Context, cell model.Cell) (model.Place, error)
}

// PlaceClient reads the places from the place source of the configuration.
type PlaceClient struct {
	client *resty.Client
}

var _ PlaceSource = (*PlaceClient)(nil)

// NewPlaceClient creates a PlaceClient that names the plugin version in its user
// agent. It sends no credential and no identity of a person.
func NewPlaceClient(cfg config.PlaceConfig, version string) *PlaceClient {
	client := resty.New().
		SetContentDecompresserKeys([]string{offeredEncoding}).
		SetBaseURL(cfg.BaseURL).
		SetHeaders(map[string]string{
			"User-Agent":      fmt.Sprintf(placeUserAgent, version),
			"Accept":          "application/json",
			"Accept-Language": "en",
		}).
		SetResponseBodyLimit(maxAnswerBytes).
		SetTimeout(cfg.Timeout)

	return &PlaceClient{client: client}
}

// Reverse names the place of the cell, or answers errs.ErrNoPlace.
func (c *PlaceClient) Reverse(ctx context.Context, cell model.Cell) (model.Place, error) {
	body, err := get(ctx, c.client, errs.ErrPlaceSource, "/reverse", map[string]string{
		"lat":            degrees(cell.Latitude),
		"lon":            degrees(cell.Longitude),
		"format":         "jsonv2",
		"zoom":           cityZoom,
		"layer":          "address",
		"addressdetails": "1",
	})
	if err != nil {
		return model.Place{}, err
	}

	var answer dto.Reverse
	if err = json.Unmarshal(body, &answer); err != nil {
		return model.Place{}, fmt.Errorf("%w: decoding the place: %w", errs.ErrPlaceSource, err)
	}

	switch {
	case answer.Found():
		return answer.ToModel(cell), nil
	case answer.Error != "", answer.Address != nil:
		return model.Place{}, errs.ErrNoPlace
	default:
		return model.Place{}, fmt.Errorf("%w: the answer names no address", errs.ErrPlaceSource)
	}
}

// get reads the path with the query, and answers the body of a status 200.
func get(
	ctx context.Context,
	client *resty.Client,
	sentinel error,
	path string,
	query map[string]string,
) ([]byte, error) {
	resp, err := client.R().SetContext(ctx).SetQueryParams(query).Get(path)
	if err != nil {
		if requestErr, isRequestErr := errors.AsType[*url.Error](err); isRequestErr {
			// The address carries the cell, and a log line never carries a coordinate.
			err = requestErr.Err
		}

		return nil, fmt.Errorf("%w: %w", sentinel, err)
	}

	if resp.StatusCode() != http.StatusOK {
		body := resp.Bytes()
		if len(body) > maxBodyInError {
			body = body[:maxBodyInError]
		}

		return nil, fmt.Errorf("%w: [%d] %s", sentinel, resp.StatusCode(), body)
	}

	return resp.Bytes(), nil
}

// degrees formats a cell coordinate with no more than two decimals.
func degrees(value float64) string {
	return strconv.FormatFloat(value, 'f', cellDecimals, 64)
}
