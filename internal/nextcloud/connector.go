package nextcloud

import (
	"github.com/jmoiron/sqlx"
	"github.com/pkg/errors"
)

type Connector struct {
	db       *sqlx.DB
	rootPath string
}

func NewConnector(driver, dsn string, rootPath string) (*Connector, error) {
	db, err := sqlx.Connect(driver, dsn)
	if err != nil {
		return nil, errors.Wrap(err, "connect to database")
	}

	return &Connector{
		db:       db,
		rootPath: rootPath,
	}, nil
}
