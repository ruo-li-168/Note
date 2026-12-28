# 代码框架
## cmd/admin/main.go
1. 首先通过WithAppContext函数获得app结构体和带有woa.multiApp键的上下文ctx，`其值为app`，app是一个指针
```go
type App struct {

	cancelFunc context.CancelFunc//取消的上下文函数
	config     *AppConfig//app的配置
	mutex      sync.Mutex
	shareDbs   map[*xmysql.Database]xmysqlv2.DB
	dbs        []xmysqlv2.DB

	shareRedis  map[*nosqlWrapper.ClusterConfig]*knosql.RedisClusterV5
	redisStores []knosql.Store

	serviceConfDir string
	appConfDir     string
	g              *errgroup.Group//带有错误收集的线程执行函数
}
```
2. 然后通过app.Init来进行初始化。主要是通过从环境变量中加载配置来初始化app中的config（通过toml文件，环境变量为toml文件的位置），以及启动trace
3. 最后通过 `app中的g然后Go启动线程执行woa.Run`（也就是主要的业务）

## woa/woa.go
```go
// 1. Main 是一个空接口（标记接口）
type Main interface{}

// 2. InstanceOf[T] 接口要求实现 implements(T) 方法
type InstanceOf[T any] interface {
    implements(T)  // 小写，包私有方法
}

// 3. Implements[T] 结构体实现了 implements 方法
type Implements[T any] struct {}

func (Implements[T]) implements(T) {}  // ← 实现了 InstanceOf[T] 接口

// 4. PointerToMain 组合了两个约束
type PointerToMain[T any] interface {
    *T                // 必须是 *T 指针类型
    InstanceOf[Main]  // 必须实现 InstanceOf[Main] 接口
}
// 5. Run框架
func Run[T any, P PointerToMain[T]](ctx context.Context, app func(context.Context, *T) error) error
```
- 主要业务框架，通过泛型实现
	1. 首先会通过 `codegen.Registered` 加载globalregistry的所有信息
	2. 通过该信息执行 `NewAppService`，得到AppService的所有配置，通过该配置创建和启动http服务
	3. 通过 `service.GetImpl` 初始化admin结构体的配置，然后通过传入的app这个函数执行（这里是执行admin.Main）
## woa/service.go
```go
type AppService struct {
	// Registrations.
	regs       []*codegen.Registration                // registered components
	regsByName map[string]*codegen.Registration       // registrations by component name
	regsByIntf map[reflect.Type]*codegen.Registration // registrations by component interface type
	regsByImpl map[reflect.Type]*codegen.Registration // registrations by component implementation type

	Name string
	// Options, config, and metadata.
	opts   AppServiceAppOptions // options
	config *Config
	kms    *libKms.KmsMeta
	app    *App

	deploymentId string    // globally unique deployment id
	id           string    // globally unique weavelet id
	createdAt    time.Time // time at which the weavelet was created

	//stats  *imetrics.StatsProcessor // metrics aggregator

	// Components
	mu            sync.Mutex     // guards the following fields
	components    map[string]any // components, by name
	https         map[string]*http.Server
	grpcs         map[string]*grpc.Server
	redisClusters map[string]nosql.Store
	conns         map[string]*grpc.ClientConn
	producers     map[string]*async.Producer
	consumers     map[string]*async.Consumer
	DeployEnv     string
}
```
- 这里给出了AppService结构体的配置
- `service.GetImpl` 加载对应的admin的配置，依赖注入数据库，redis和http等设置
## registry.go
- woa基础设施：管理，储存所有应用的注册信息，提供组件的注册，查询和依赖管理功能
- 通过一个globalregistry来进行管理（单例）
```go
type registry struct {
	m          sync.Mutex
	components map[reflect.Type]*Registration // the set of registered components, by their interface types
	byName     map[string]*Registration       // map from full component name to registration
	main       []*Registration                // main entry point
}

// Registration is the configuration needed to register a Service Weaver component.
type Registration struct {
	Name    string       // full package-prefixed component name
	Iface   reflect.Type // interface type for the component
	Impl    reflect.Type // implementation type (struct)
	Routed  bool         // True if calls to this component should be routed
	Https   []string     // the names of any woa.HttpServer
	NoRetry []int        // indices of methods that should not be retried

	// RefData holds a string containing the result of MakeEdgeString(Name, Dst)
	// for all components named Dst used by this component.
	RefData string
}
```

### woa_gen.go
- 初始化globalregirstry：隐式初始化，通过init（主函数中引入了admin，admin "ksogit.kingsoft.net\/chat/admin/pkg/entrypoint/admin"）
```go
//编译检查，确保admin实现了woa.InstanceOf[woa.Main]接口，有"_"这个标志不需要手动检查，如果没实现就会错误
var _ woa.InstanceOf[woa.Main] = (*admin)(nil)//var _空白标识符，定义但不使用，不占用内存
```

## pkg/entrypoint/admin/admin.go
- 通过Main函数启动服务
- 通过 `http.New()` 初始化了http服务，将所有的服务注册在httpsrv的log下面，然后调用log的服务来实现
- 然后配置了http的路由 `d.httpServer.Serve(ctx)` 最后通过这个函数启动服务

## internal/service/service.go
- 所有的服务和连接都储存在`httpsrv的log`中，复用其连接，不用重复初始化
- 初始化流程
```go
hs := &HttpServer{
	cfg:   cfg,
	logic: service.New(cfg, database),//通过这里的service.New完成初始化
}
```
- 其实例化各个服务的结构体，然后可调用其方法来实现服务，包括数据库，grpc，还有业务服务等
## 三级缓存 
- 本地，在初始化时创建
- redis
- 数据库
### 缓存策略

|问题|解决方案|效果|
|---|---|---|
|缓存击穿|逻辑过期 + 异步刷新|过期数据也能返回，无阻塞|
|缓存穿透|空值缓存（10秒）|不存在的数据也缓存|
|缓存雪崩|随机过期时间（7-14天）|避免大量缓存同时失效|
|缓存并发|分布式锁 + 降级策略|只有一个进程查数据库|
|性能优化|双层缓存|本地缓存极速响应|
