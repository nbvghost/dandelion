package redis

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/nbvghost/dandelion/config"
	"github.com/nbvghost/dandelion/constrain"
	"github.com/nbvghost/dandelion/constrain/key"
	"github.com/nbvghost/dandelion/library/util"
	"github.com/nbvghost/tool/object"
)

var _ constrain.IEtcd = &ServiceDiscovery{}
var _ constrain.IEtcdAdmin = &ServiceDiscoveryAdmin{}

type ServiceDiscovery struct {
	client redis.Cmdable
}

func (s *ServiceDiscovery) Close() error {
	return nil
}

var once sync.Once

func (s *ServiceDiscovery) Register(desc *config.MicroServerConfig) (*config.MicroServerConfig, error) {
	var err error
	ctx := context.Background()
	var ip = desc.IP
	var port = desc.Port
	if ip == "" {
		ip = util.NetworkIP()
		if ip == "" {
			return nil, errors.New("无法获取本机ip")
		}
	}
	if port == 0 {
		port, err = util.RandomNetworkPort()
		if err != nil {
			return nil, err
		}
	}

	desc.IP = ip
	desc.Port = port
	desc.Addr = fmt.Sprintf("%s:%d", ip, port)
	serverKey := fmt.Sprintf("%s:%s:%s:%d", "server", desc.MicroServer.Name, desc.IP, desc.Port)

	once.Do(func() {
		go func() {
			ticker := time.NewTicker(5 * time.Second)
			defer ticker.Stop()
			for {
				// 1. 尝试直接续期；如果 Key 已存在，Expire 会返回 true，无需先 Exists 再 Expire
				exist, err := s.client.Expire(ctx, serverKey, 10*time.Second).Result()
				if err != nil {
					log.Printf("redis expire error: %v", err)
				}
				if !exist {
					pipe := s.client.TxPipeline()
					pipe.HSet(ctx, serverKey, map[string]string{
						"Name":       desc.MicroServer.Name,
						"ServerType": string(desc.MicroServer.ServerType),
						"IP":         desc.IP,
						"Port":       object.ParseString(desc.Port),
					})
					pipe.Expire(ctx, serverKey, 10*time.Second)

					if _, err := pipe.Exec(ctx); err != nil {
						log.Printf("redis register pipeline error: %v", err)
					}
				}
				select {
				case <-ctx.Done():
					return
				case <-ticker.C:
				}
			}
		}()
	})
	return desc, nil
}

func (s *ServiceDiscovery) SelectInsideServer(appName *config.MicroServer) (string, error) {
	ctx := context.Background()

	serverKey := fmt.Sprintf("%s:%s:*", "server", appName.Name)

	keyList, err := s.client.Keys(ctx, serverKey).Result()
	if err != nil {
		return "", err
	}
	if len(keyList) == 0 {
		return "", errors.New(fmt.Sprintf("没有可用的[%s]服务", appName.Name))
	}
	fullServerKey := keyList[key.Random.Intn(len(keyList))]

	result, err := s.client.HGetAll(ctx, fullServerKey).Result()
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%s:%s", result["IP"], result["Port"]), nil
}

func (s *ServiceDiscovery) SelectOutsideServer(appName *config.MicroServer) (string, error) {
	ctx := context.Background()
	k := fmt.Sprintf("ServerDNS:MicroServer:%s", appName.Name)
	result, err := s.client.HGet(ctx, k, "DomainName").Result()
	if err != nil {
		return "", err
	}
	return result, err
}

func (s *ServiceDiscovery) GetMicroServer(fullDomainName string) (*config.MicroServer, error) {
	ctx := context.Background()
	fullDomainName = strings.Split(fullDomainName, ":")[0]
	prefixes, domainName := util.ParseDomain(fullDomainName)

	k := fmt.Sprintf("ServerDNS:Domain:%s", domainName)
	result, err := s.client.HGet(ctx, k, strings.Join(prefixes, ".")).Result()
	if err != nil {
		return nil, err
	}

	k = fmt.Sprintf("ServerDNS:MicroServer:%s", result)
	resultMap, err := s.client.HGetAll(ctx, k).Result()
	if err != nil {
		return nil, err
	}

	return &config.MicroServer{
		Name:       resultMap["Name"],
		ServerType: config.ServerType(resultMap["ServerType"]),
		DBName:     resultMap["DBName"],
	}, err

}

func (s *ServiceDiscovery) CheckDomain(fullDomainName string) error {
	ctx := context.Background()

	fullDomainName = strings.Split(fullDomainName, ":")[0]
	prefixes, domainName := util.ParseDomain(fullDomainName)

	k := fmt.Sprintf("ServerDNS:Domain:%s", domainName)

	exists, err := s.client.HExists(ctx, k, strings.Join(prefixes, ".")).Result()
	if err != nil {
		return err
	}
	if !exists {
		return errors.New(fmt.Sprintf("域名不允许:%s", domainName))
	}
	return nil
}

func (s *ServiceDiscovery) ObtainRedis() (*config.RedisOptions, error) {
	//TODO implement me
	panic("implement me")
	return nil, nil
}

func (s *ServiceDiscovery) ObtainPostgresql(serverName *config.MicroServer) (string, error) {
	ctx := context.Background()
	result, err := s.client.HGet(ctx, "postgresql", serverName.DBName).Result()
	if err != nil {
		return "", err
	}
	return result, nil
}

func NewServiceDiscovery(c redis.Cmdable) *ServiceDiscovery {
	return &ServiceDiscovery{client: c}

}

type ServiceDiscoveryAdmin struct {
	client redis.Cmdable
}

func (s *ServiceDiscoveryAdmin) RegisterRedis(config *config.RedisOptions) error {
	//TODO implement me
	panic("implement me")
}

func (s *ServiceDiscoveryAdmin) RegisterPostgresql(dsn string, serverName *config.MicroServer) error {
	ctx := context.Background()
	_, err := s.client.HSet(ctx, "postgresql", map[string]string{serverName.DBName: dsn}).Result()
	if err != nil {
		return err
	}
	return nil
}

func (s *ServiceDiscoveryAdmin) RegisterDNS(dns []constrain.ServerDNS) error {
	//TODO implement me
	panic("implement me")
}

func (s *ServiceDiscoveryAdmin) AddDNS(newDNS []constrain.ServerDNS) error {
	//TODO implement me
	panic("implement me")
}

func (s *ServiceDiscoveryAdmin) AddDomains(domainName string, subDomains []string) error {
	//TODO implement me
	panic("implement me")
}

func (s *ServiceDiscoveryAdmin) RegisterDomains(domainNames []constrain.DomainName) error {
	ctx := context.Background()
	ServerDNSKeys, err := s.client.Keys(ctx, "ServerDNS:*").Result()
	if err != nil {
		return err
	}
	if len(ServerDNSKeys) > 0 {
		_, err = s.client.Del(ctx, ServerDNSKeys...).Result()
		if err != nil {
			return err
		}
	}

	temp := make(map[string]struct{})

	for _, domainName := range domainNames {
		k := fmt.Sprintf("ServerDNS:Domain:%s", domainName.DomainName)
		if _, ok := temp[k]; ok {
			return errors.New(fmt.Sprintf("duplicate domain:%s", domainName.DomainName))
		}

		for _, sub := range domainName.Subs {
			k = fmt.Sprintf("ServerDNS:Domain:%s", domainName.DomainName)
			_, err := s.client.HSet(ctx, k, map[string]string{sub.Sub: sub.MicroServer.Name}).Result()
			if err != nil {
				return err
			}
			temp[k] = struct{}{}

			k = fmt.Sprintf("ServerDNS:MicroServer:%s", sub.MicroServer.Name)
			_, err = s.client.HSet(ctx, k, map[string]string{"DomainName": fmt.Sprintf("%s.%s", sub.Sub, domainName.DomainName), "Name": sub.MicroServer.Name, "DBName": sub.MicroServer.DBName, "ServerType": string(sub.MicroServer.ServerType)}).Result()
			if err != nil {
				return err
			}
			temp[k] = struct{}{}
		}
	}

	return nil

	/*ctx := context.Background()
	k := fmt.Sprintf("Domains:%s", domainName)

	_, err := s.client.Del(ctx, k).Result()
	if err != nil {
		return err
	}

	for _, domain := range subDomains {
		_, err = s.client.HSet(ctx, k, map[string]string{domain: time.Now().String()}).Result()
		if err != nil {
			return err
		}
	}*/
}

func NewServiceDiscoveryAdmin(c redis.Cmdable) *ServiceDiscoveryAdmin {
	return &ServiceDiscoveryAdmin{client: c}
}
