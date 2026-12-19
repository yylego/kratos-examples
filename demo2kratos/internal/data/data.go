package data

import (
	"log/slog"

	"github.com/google/wire"
	"github.com/yylego/kratos-examples/demo2kratos/internal/conf"
	"github.com/yylego/must"
	"github.com/yylego/rese"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var ProviderSet = wire.NewSet(NewData)

type Data struct {
	db          *gorm.DB
	autoMigrate bool
}

// Migrate applies schema changes when auto_migrate is enabled.
// Migrate 仅在启用 auto_migrate 时同步表结构。
func (d *Data) Migrate(models ...any) error {
	if !d.autoMigrate {
		return nil
	}
	return d.db.Transaction(func(tx *gorm.DB) error {
		// Both services hold the same lock throughout schema changes.
		// 两个服务共用同一把锁，事务结束时自动释放。
		if err := tx.Exec("SELECT pg_advisory_xact_lock(hashtext('kratos_examples.migrate'))").Error; err != nil {
			return err
		}
		return tx.AutoMigrate(models...)
	})
}

// DB exposes the underlying gorm handle so the biz code can run true queries.
//
// DB 暴露底层 gorm 句柄，供 biz 层执行真实的数据库读写
func (d *Data) DB() *gorm.DB {
	return d.db
}

func NewData(c *conf.Data, logger *slog.Logger) (*Data, func(), error) {
	must.Same(c.Database.Driver, "postgres")
	db, err := gorm.Open(postgres.Open(c.Database.Source), &gorm.Config{})
	if err != nil {
		return nil, nil, err
	}
	if c.Database.Debug {
		db = db.Debug()
	}
	cleanup := func() {
		logger.Info("closing the data resources")
		_ = rese.P1(db.DB()).Close()
	}
	return &Data{
		db:          db,
		autoMigrate: c.Database.AutoMigrate,
	}, cleanup, nil
}
