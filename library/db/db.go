package db

import (
	"context"
	"errors"

	"github.com/nbvghost/dandelion/config"
	"github.com/nbvghost/dandelion/constrain"

	"gorm.io/gorm"

	"github.com/nbvghost/dandelion/server/postgres"
)

var instance struct {
	pq postgres.IPostgres
}

func GetDB(ctx context.Context) *gorm.DB {
	if instance.pq == nil {
		panic(errors.New("请初化数据库"))
	}
	return instance.pq.Orm().WithContext(ctx)
}
func ConnectWithout(dsn string) error {
	pq := postgres.New(dsn)
	instance.pq = pq
	return nil
}
func Connect(etcd constrain.IEtcd, dbName *config.MicroServer) error {
	var err error
	var dsn string
	if dsn, err = etcd.ObtainPostgresql(dbName); err != nil {
		return err
	}
	pq := postgres.New(dsn)
	instance.pq = pq
	return nil
}
