package constrain

import (
	"context"

	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/nbvghost/dandelion/constrain/key"
	"github.com/nbvghost/dandelion/library/dao"
)

// 用于注入的回调方法
type IMappingCallback interface {
	Mapping(context IContext, handler any) error
	AddMapping(mapping IMapping) IMappingCallback
	//todo 好像没有用
	//ViewAfter(context IContext, r IViewResult) error
}

type IService any
type IServiceContext interface {
	context.Context
	Redis() IRedis
	Etcd() IEtcd
	Logger() *zap.Logger
	Cache() ICache
	Destroy()
	GetDB() *gorm.DB
}
type IContext interface {
	IServiceContext
	UID() dao.PrimaryKey
	AppName() string
	Route() string
	Token() string
	Mode() key.Mode
	Mapping(v any)
	//DomainName() string
	//SelectFileServer() string
}
