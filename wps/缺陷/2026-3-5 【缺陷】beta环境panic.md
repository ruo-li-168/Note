# 2026-3-5 【缺陷】beta环境panic

# bug描述

## 日志

"panic: runtime error: invalid memory address or nil pointer dereference Traceback:/build-dir/internal/grpc/server.go:161 (0xce6245b)]|/build-dir/vendor/github.com/grpc-ecosystem/go-grpc-middleware/recovery/interceptors.go:61 (0x879904f)]|/build-dir/vendor/github.com/grpc-ecosystem/go-grpc-middleware/recovery/interceptors.go:29 (0x8798cf4)]|/usr/local/go/src/runtime/panic.go:791 (0x532f771)]|/usr/local/go/src/runtime/panic.go:262 (0x53327b8)]|/usr/local/go/src/runtime/signal_unix.go:917 (0x5332788)]|/build-dir/internal/service/app/service.go:1672 (0xc7f42a5)]|/build-dir/internal/service/app/service.go:1642 (0xc7fd110)]|/build-dir/internal/service/app/service.go:2557 (0xc7fd111)]|/build-dir/internal/grpc/app.go:43 (0xce39319)]|/build-dir/vendor/ksogit.kingsoft.net/chat/idl-go/api/api/app/api.app_grpc.pb.go:370 (0xc66abaa)]|/build-dir/vendor/ksogit.kingsoft.net/chat/lib/transports/grpc/rateLimit.go:137 (0xce61e4b)]|/build-dir/vendor/github.com/grpc-ecosystem/go-grpc-middleware/chain.go:48 (0xce61a44)]|/build-dir/vendor/ksogit.kingsoft.net/chat/lib/degrade/interceptor.go:42 (0xce620d1)]|/build-dir/vendor/github.com/grpc-ecosystem/go-grpc-middleware/chain.go:48 (0xce61a44)]|/build-dir/vendor/ksogit.kingsoft.net/open-std/kso/internal/token/grpc.go:98 (0x5bea344)]|/build-dir/vendor/ksogit.kingsoft.net/chat/lib/transports/grpc/kso_token.go:78 (0xce62208)]|/build-dir/vendor/github.com/grpc-ecosystem/go-grpc-middleware/chain.go:48 (0xce61a44)]|/build-dir/vendor/ksogit.kingsoft.net/chat/lib/transports/grpc/metadata.go:144 (0xce64904)]|/build-dir/vendor/github.com/grpc-ecosystem/go-grpc-middleware/chain.go:48 (0xce61a44)]|/build-dir/vendor/ksogit.kingsoft.net/chat/lib/transports/grpc/metadata.go:123 (0xce64804)]|/build-dir/vendor/github.com/grpc-ecosystem/go-grpc-middleware/chain.go:48 (0xce61a44)]|/build-dir/vendor/ksogit.kingsoft.net/chat/lib/transports/grpc/metadata.go:102 (0xce64704)]|/build-dir/vendor/github.com/grpc-ecosystem/go-grpc-middleware/chain.go:48 (0xce61a44)]|/build-dir/vendor/ksogit.kingsoft.net/chat/lib/transports/grpc/error.go:201 (0xce6454d)]|/build-dir/vendor/github.com/grpc-ecosystem/go-grpc-middleware/chain.go:48 (0xce61a44)]|/build-dir/vendor/ksogit.kingsoft.net/chat/lib/transports/grpc/jaeger_disabled.go:33 (0xce64464)]|/build-dir/vendor/github.com/grpc-ecosystem/go-grpc-middleware/chain.go:48 (0xce61a44)]|/build-dir/vendor/ksogit.kingsoft.net/chat/lib/transports/grpc/error.go:174 (0xce6238d)]|/build-dir/vendor/github.com/grpc-ecosystem/go-grpc-middleware/chain.go:48 (0xce61a44)]|/build-dir/vendor/ksogit.kingsoft.net/chat/lib/tracing/grpc_handle.go:80 (0xce6435c)]|/build-dir/vendor/github.com/grpc-ecosystem/go-grpc-middleware/chain.go:48 (0xce61a44)]|/build-dir/vendor/ksogit.kingsoft.net/chat/lib/transports/grpc/jaeger_disabled.go:23 (0xce6420e)]|/build-dir/vendor/github.com/grpc-ecosystem/go-grpc-middleware/chain.go:48 (0xce61a44)]|/build-dir/vendor/ksogit.kingsoft.net/chat/lib/jaeger/grpc.go:70 (0xce63c26)]|/build-dir/vendor/github.com/grpc-ecosystem/go-grpc-middleware/chain.go:48 (0xce61a44)]|/build-dir/vendor/ksogit.kingsoft.net/chat/lib/promutils/rpc/common.go:71 (0x879ae0e)]|/build-dir/vendor/github.com/grpc-ecosystem/go-grpc-middleware/chain.go:48 (0xce61a44)]|/build-dir/vendor/github.com/grpc-ecosystem/go-grpc-middleware/recovery/interceptors.go:33 (0x8798bbd)]|/build-dir/vendor/github.com/grpc-ecosystem/go-grpc-middleware/chain.go:53 (0xce619a2)]|/build-dir/vendor/ksogit.kingsoft.net/chat/idl-go/api/api/app/api.app_grpc.pb.go:372 (0xc66aa02)]|/build-dir/vendor/google.golang.org/grpc/server.go:1405 (0x5bb98ba)]|/build-dir/vendor/google.golang.org/grpc/server.go:1815 (0x5bbe9c9)]|/build-dir/vendor/google.golang.org/grpc/server.go:1035 (0x5bb739e)]|/usr/local/go/src/runtime/asm_amd64.s:1700 (0x5338ea0)]|"

## 日志分析

错误类型：空指针

错误链路：grpc/app.go:43 → service.go:2557 → service.go:1642 → service.go:1672 → panic

# 问题代码

![](assets/image_1797563387530.png)

分析：apps中的v值为空

![](assets/image_1797563386839.png)

分析：apps的传入，说明robot是nil

![](assets/image_1797563386952.png)

报错返回条件为错误且错误不为ErrAppIDNotExists，导致robot以nil的形式进入后续中

# 问题原因

![](assets/image_1797563387278.png)

# 修改

```go
    if err != nil  {
        if !errors.Is(err, admin.ErrAppIDNotExists) {
            log.ErrorCtx(c, "RawAppInfoByAppId, appID:%v, err:%v", appId, err)
        } 
        return nil, err
    }
```

正式环境没有这个判断，不会报错，为了少输出无意义的日志也可以添加上面的修改逻辑，正式环境代码如下：

![](assets/image_1797563386579.png)
