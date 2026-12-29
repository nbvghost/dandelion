package constrain

import (
	"github.com/nbvghost/dandelion/config"
)

type IEtcd interface {
	Close() error
	Register(desc *config.MicroServerConfig) (*config.MicroServerConfig, error)
	SelectInsideServer(appName *config.MicroServer) (string, error)
	SelectOutsideServer(appName *config.MicroServer) (string, error)
	//SelectInsideGrpcServer(appName config.MicroServer) (*grpc.ClientConn, error)
	//GetDNSName(localName key.MicroServer) (string, error)
	//GetDNSLocalName(domainName string) (config.MicroServer, error)
	GetMicroServer(fullDomainName string) (*config.MicroServer, error)
	CheckDomain(fullDomainName string) error
	ObtainRedis() (*config.RedisOptions, error)
	ObtainPostgresql(serverName *config.MicroServer) (string, error)
}

type IEtcdAdmin interface {
	RegisterRedis(config *config.RedisOptions) error
	RegisterPostgresql(dsn string, serverName *config.MicroServer) error
	RegisterDNS(dns []ServerDNS) error
	AddDNS(newDNS []ServerDNS) error
	AddDomains(domainName string, domainNames []string) error
	RegisterDomains(domainNames []DomainName) error
}
