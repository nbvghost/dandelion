package constrain

import (
	"github.com/nbvghost/dandelion/config"
)

type ServerDNS struct {
	DomainName  string
	MicroServer *config.MicroServer //用于etcd服务发现
}
type SubDomain struct {
	Sub         string
	MicroServer *config.MicroServer
}
type DomainName struct {
	DomainName string
	Subs       []SubDomain
}
