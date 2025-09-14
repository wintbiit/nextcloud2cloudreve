package migrate

import (
	"context"

	"github.com/wintbiit/nextcloud2cloudreve/internal/cloudreve"
	"github.com/wintbiit/nextcloud2cloudreve/internal/nextcloud"
)

type Migrator struct {
	Cloudreve *cloudreve.Connector
	Nextcloud *nextcloud.Connector
}

func (m *Migrator) MigrateSingleUserById(ctx context.Context, id string) error {
	return nil
}
