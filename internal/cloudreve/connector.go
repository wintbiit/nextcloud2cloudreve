package cloudreve

import (
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/pkg/errors"
	"resty.dev/v3"
)

type Connector struct {
	db     *sqlx.DB
	client *resty.Client
}

func NewConnector(driver, dsn string, accessToken, baseUrl string) (*Connector, error) {
	db, err := sqlx.Connect(driver, dsn)
	if err != nil {
		return nil, errors.Wrap(err, "failed to connect to connector")
	}

	client := resty.New().
		SetRetryCount(3).
		SetRetryWaitTime(5 * time.Second).
		SetRetryMaxWaitTime(30 * time.Second).
		SetAuthToken(accessToken).
		SetBaseURL(baseUrl)

	_, err = client.R().Get("/site/ping")
	if err != nil {
		return nil, errors.Wrap(err, "could not connect to site")
	}

	return &Connector{
		db:     db,
		client: client,
	}, nil
}
