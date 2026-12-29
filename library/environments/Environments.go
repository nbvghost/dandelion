package environments

import (
	"flag"
	"fmt"
	"log"
	_ "net/http/pprof"
	"os"
	"strings"

	"github.com/nbvghost/tool/object"
)

var env environments

type environments struct {
	release       bool
	listenIP      string
	listenPort    int
	etcdAble      bool
	redisAble     bool
	etcdEndpoints []string
	etcdUsername  string
	etcdPassword  string

	RedisAddr     string
	RedisUsername string
	RedisPassword string
	RedisDB       int
}

func init() {
	flag.BoolVar(&env.release, "release", true, "release")
	flag.StringVar(&env.listenIP, "ip", "", "ip")
	flag.IntVar(&env.listenPort, "port", 0, "port")

	etcdEndpoints := GetENV("ETCD_ENDPOINTS", "127.0.0.1:23791,127.0.0.1:23792,127.0.0.1:23793")
	env.etcdEndpoints = strings.Split(etcdEndpoints, ",")
	env.etcdUsername = GetENV("ETCD_USERNAME", "")
	env.etcdPassword = GetENV("ETCD_PASSWORD", "")
	env.etcdAble = GetENV("ETCD_ABLE", "true") == "true"
	env.redisAble = GetENV("REDIS_ABLE", "true") == "true"

	env.RedisAddr = GetENV("REDIS_ADDR", "127.0.0.1:6379")
	env.RedisUsername = GetENV("REDIS_USERNAME", "")
	env.RedisPassword = GetENV("REDIS_PASSWORD", "")
	env.RedisDB = object.ParseInt(GetENV("REDIS_DB", "0"))
}
func Print() {
	log.Println("FLAG release", env.release)
	log.Println("FLAG ip", env.listenIP)
	log.Println("FLAG port", env.listenPort)

	log.Println("FLAG REDIS_ADDR", env.RedisAddr)
	log.Println("FLAG REDIS_USERNAME", env.RedisUsername)
	log.Println("FLAG REDIS_PASSWORD", env.RedisPassword)
	log.Println("FLAG REDIS_DB", env.RedisDB)
}
func IP() string {
	return env.listenIP
}
func Port() int {
	return env.listenPort
}
func Release() bool {
	return env.release
}
func EtcdAble() bool {
	return env.etcdAble
}
func RedisAble() bool {
	return env.redisAble
}
func EtcdEndpoints() []string {
	return env.etcdEndpoints
}
func EtcdUsername() string {
	return env.etcdUsername
}
func EtcdPassword() string {
	return env.etcdPassword
}
func GetRedisAddr() string     { return env.RedisAddr }
func GetRedisUsername() string { return env.RedisUsername }
func GetRedisPassword() string { return env.RedisPassword }
func GetRedisDB() int          { return env.RedisDB }

var envMap = map[string]string{}

func GetENV(key, defaultValue string) string {
	if v, ok := envMap[key]; ok {
		return v
	}
	value := os.Getenv(key)
	if value == "" {
		value = defaultValue
	}
	log.Println(fmt.Sprintf("env %s %s", key, value))
	envMap[key] = value
	return value
}
