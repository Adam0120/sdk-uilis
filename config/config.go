// Package config 负责配置信息
package config

import (
	"bytes"
	"flag"
	"fmt"
	"github.com/Adam0120/sdk-uilis/helpers"
	"github.com/spf13/cast"
	viperlib "github.com/spf13/viper"
	_ "github.com/spf13/viper/remote"
	clientv3 "go.etcd.io/etcd/client/v3"
	"golang.org/x/net/context"
	"google.golang.org/grpc"
	"io/ioutil"
	"log"
	"sync"
	"time"
)

func init() {
	ConfigFuncs = make(map[string]ConfigFunc)
}

// ServiceDiscovery 服务发现
type ServiceDiscovery struct {
	lock      sync.RWMutex
	cli       *clientv3.Client
	revision  int64 // 保存最新的 revision 号
	prefix    string
	cancel    context.CancelFunc
	eventChan chan *clientv3.Event // 返回给上层的数据 channel
	viper     *viperlib.Viper
}

// ConfigFunc 动态加载配置信息
type ConfigFunc func() map[string]interface{}

// ConfigFuncs 先加载到此数组，loadConfig 在动态生成配置信息
var ConfigFuncs map[string]ConfigFunc

var nsd *ServiceDiscovery
var env *string

// InitConfig 初始化配置信息，完成对环境变量以及 config 信息的加载
func InitConfig() {
	host := flag.String("ETCD_HOST", "127.0.0.1:2379", "etcd hosts")
	name := flag.String("ETCD_USERNAME", "", "etcd username")
	pwd := flag.String("ETCD_PASSWORD", "", "etcd password")
	env = flag.String("ETCD_PATH", "local", "etcd path")
	flag.Parse()
	// 1. 加载环境变量
	nsd = NewServiceDiscovery([]string{*host}, *name, *pwd)
	err := nsd.WatchService()
	if err != nil {
		log.Fatal(err)
	}
}

func loadConfig() {
	for name, fn := range ConfigFuncs {
		nsd.viper.Set(name, fn())
	}
}

// NewServiceDiscovery  新建发现服务
func NewServiceDiscovery(hosts []string, name, pwd string) *ServiceDiscovery {
	cli, err := clientv3.New(clientv3.Config{
		Endpoints: hosts,
		DialOptions: []grpc.DialOption{
			grpc.WithBlock(),
		},
		Username: name,
		Password: pwd,
	})
	if err != nil {
		log.Fatal(err)
	}
	return &ServiceDiscovery{
		cli:       cli,
		eventChan: make(chan *clientv3.Event, 64),
		viper:     viperlib.New(),
		prefix:    fmt.Sprintf("/%s/%s.toml", *env, "base"),
	}
}

// WatchService 初始化服务列表和监视
func (s *ServiceDiscovery) WatchService() error {
	//根据前缀获取现有的key
	ctx, cancel := context.WithCancel(context.Background())
	s.cancel = cancel
	s.viper.SetConfigType("toml")
	ev, err := s.cli.Get(ctx, s.prefix, clientv3.WithPrefix())
	if err != nil {
		return err
	}
	err = s.viper.ReadConfig(bytes.NewReader(ev.Kvs[0].Value))
	if err != nil {
		return err
	}
	loadConfig()
	err = s.loadDynamicConfigs()
	if err != nil {
		return err
	}
	go s.handlerEvent(ctx)
	go s.watchNodes(s.prefix)
	return nil
}
func (s *ServiceDiscovery) Stop() {
	s.cli.Close()
	s.cancel()
}

func (s *ServiceDiscovery) loadDynamicConfigs() error {
	appIDs := s.viper.GetStringSlice("app_ids")
	if len(appIDs) == 0 {
		return nil
	}

	for _, appID := range appIDs {
		configKey := fmt.Sprintf("/%s/%s.toml", *env, appID)
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		resp, err := s.cli.Get(ctx, configKey)
		if err != nil {
			log.Printf("failed to load config for %s: %v", appID, err)
			continue
		}

		if len(resp.Kvs) > 0 {
			subViper := viperlib.New()
			subViper.SetConfigType("toml")
			err = subViper.ReadConfig(bytes.NewReader(resp.Kvs[0].Value))
			if err != nil {
				log.Printf("failed to parse config for %s: %v", appID, err)
				continue
			}

			// 将配置按前缀存储
			for key, value := range subViper.AllSettings() {
				s.viper.Set(fmt.Sprintf("%s.%s", appID, key), value)
			}
		}
	}

	return nil
}

func (s *ServiceDiscovery) handlerEvent(ctx context.Context) {
	for {
		select {
		case event := <-s.eventChan:
			switch event.Type {
			case clientv3.EventTypePut:
				s.lock.Lock()
				err := s.viper.ReadConfig(bytes.NewReader(event.Kv.Value))
				if err == nil {
					loadConfig()
					s.loadDynamicConfigs()
				}
				s.lock.Unlock()
			case clientv3.EventTypeDelete:
				fmt.Printf("ServiceWatcher:[%s] %q : %q \n", event.Type, event.Kv.Key, event.Kv.Value)
			}
		case <-ctx.Done():
			return
		}
	}
}

func (s *ServiceDiscovery) watchNodes(prefix string) {
	ctx, cancel := context.WithCancel(context.Background())
	s.cancel = cancel // 注意：给外部的 cancel 方法，用于取消下面的 watch
	rch := s.cli.Watch(ctx, prefix, clientv3.WithPrefix(), clientv3.WithRev(s.revision))
	for {
		for w := range rch {
			// 一般情况下，协程的逻辑会阻塞在此
			if w.CompactRevision > s.revision {
				s.revision = w.CompactRevision
			}
			// 是否需要更新当前的最新的 revision
			if w.Header.GetRevision() > s.revision {
				s.revision = w.Header.GetRevision()
			}
			if err := w.Err(); err != nil {
				continue
			}
			for _, ev := range w.Events {
				select {
				// 将事件 event 通过 eventChan 通知上层
				case s.eventChan <- ev:
					//default:
					//	zaplog.Printf("ServiceWatcher watch etcd with prefix block event chan, drop event message error\n")
				}
			}
		}

		// 当 watch() 被上层取消时，逻辑会走到此
		ctx, cancel = context.WithCancel(context.Background())
		s.cancel = cancel // 注意：给外部的 cancel 方法，用于取消下面的 watch
		if s.revision > 0 {
			// 如果 revision 非 0，那么使用 WithRev 从 revision 的位置开始监听好了
			rch = s.cli.Watch(ctx, prefix, clientv3.WithPrefix(), clientv3.WithCreatedNotify(), clientv3.WithRev(s.revision))
		} else {
			rch = s.cli.Watch(ctx, prefix, clientv3.WithPrefix(), clientv3.WithCreatedNotify())
		}
	}
}

// Env 读取环境变量，支持默认值
func Env(envName string, defaultValue ...interface{}) interface{} {
	if len(defaultValue) > 0 {
		return internalGet(envName, defaultValue[0])
	}
	return internalGet(envName)
}

// Add 新增配置项
func Add(name string, configFn ConfigFunc) {
	ConfigFuncs[name] = configFn
}

// Get 获取配置项
// 第一个参数 path 允许使用点式获取，如：app.name
// 第二个参数允许传参默认值
func Get(path string, defaultValue ...interface{}) string {
	return GetString(path, defaultValue...)
}

func GetToPath(path string, defaultValue ...interface{}) string {
	p := GetString(path, defaultValue...)
	fd, err := ioutil.ReadFile(p)
	if err != nil {
		return ""
	}
	return string(fd)
}

func internalGet(path string, defaultValue ...interface{}) interface{} {
	// config 或者环境变量不存在的情况
	if !nsd.viper.IsSet(path) || helpers.Empty(nsd.viper.Get(path)) {
		if len(defaultValue) > 0 {
			return defaultValue[0]
		}
		return nil
	}
	return nsd.viper.Get(path)
}

// GetString 获取 String 类型的配置信息
func GetString(path string, defaultValue ...interface{}) string {
	return cast.ToString(internalGet(path, defaultValue...))
}

// GetInt 获取 Int 类型的配置信息
func GetInt(path string, defaultValue ...interface{}) int {
	return cast.ToInt(internalGet(path, defaultValue...))
}

// GetFloat64 获取 float64 类型的配置信息
func GetFloat64(path string, defaultValue ...interface{}) float64 {
	return cast.ToFloat64(internalGet(path, defaultValue...))
}

// GetInt64 获取 Int64 类型的配置信息
func GetInt64(path string, defaultValue ...interface{}) int64 {
	return cast.ToInt64(internalGet(path, defaultValue...))
}

// GetUint 获取 Uint 类型的配置信息
func GetUint(path string, defaultValue ...interface{}) uint {
	return cast.ToUint(internalGet(path, defaultValue...))
}

// GetBool 获取 Bool 类型的配置信息
func GetBool(path string, defaultValue ...interface{}) bool {
	return cast.ToBool(internalGet(path, defaultValue...))
}

// GetStringMapString 获取结构数据
func GetStringMapString(path string) map[string]string {
	return nsd.viper.GetStringMapString(path)
}
func GetStringSlice(path string) []string {
	return nsd.viper.GetStringSlice(path)
}
