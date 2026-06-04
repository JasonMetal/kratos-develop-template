package data

// ============================================================================
// Gin -> Kratos 迁移说明：grpcPool.go 不需要
// ============================================================================
//
// Gin 项目中有 `submodule/support-go.git/bootstrap/grpcPool.go`，是一个手动管理的
// gRPC 连接池（chan + InitialCap/MaxCap + 空闲超时 + 健康检查）。
//
// 在 Kratos v2 中，这个连接池**不需要**，原因：
//
//  1. gRPC 底层基于 HTTP/2，天然支持多路复用（multiplexing）
//     - 一个 grpc.ClientConn 可同时承载数千个并发 stream
//     - 不需要手动维护多个连接
//
//  2. Kratos v2 内置中间件已覆盖 Gin grpcPool.go 的全部功能：
//     - Gin: grpc_retry (重试)          -> Kratos: middleware.Retry()
//     - Gin: TimeoutUnaryClientInterceptor -> Kratos: middleware.Timeout()
//     - Gin: RPCConnectMonitor (健康检查)  -> Kratos: 服务发现 + 内置状态管理
//     - Gin: 手动负载均衡                -> Kratos: 内置 P2C/WRR 负载均衡
//
//  3. 手动连接池反而会带来问题：
//     - 增加复杂度，容易连接泄露
//     - 与 gRPC 自身的连接管理机制冲突
//     - 不符合 Go gRPC 官方推荐模式
//
// 结论：Gin 的 grpcPool.go 不需要迁移，使用 Kratos 官方推荐的单个 ClientConn 模式即可。
// ============================================================================
//
// Kratos v2 官方推荐写法：
//
//   import (
//       "github.com/go-kratos/kratos/v2/transport/grpc"
//       "github.com/go-kratos/kratos/v2/middleware/recovery"
//       "github.com/go-kratos/kratos/v2/middleware/retry"
//       "github.com/go-kratos/kratos/v2/middleware/timeout"
//   )
//
//   // 创建一个 ClientConn（全局单例，Wire 注入）
//   conn, err := grpc.NewClient(
//       context.Background(),
//       grpc.WithEndpoint("discovery:///user-service"),
//       grpc.WithMiddleware(
//           recovery.Recovery(),
//           retry.Retry(retry.WithMax(3)),
//           timeout.Timeout(2*time.Second),
//       ),
//   )
//
//   // 用 conn 创建服务客户端（线程安全，并发调用无需池）
//   userClient := pb.NewUserServiceClient(conn)
//   resp, err := userClient.GetUser(ctx, &pb.UserReq{Id: 1})
//
// Gin grpcPool.go 中的功能 -> Kratos 内置替代对照表：
// +------------------------------+-----------------------------------+
// | Gin grpcPool.go              | Kratos v2                         |
// +------------------------------+-----------------------------------+
// | 手动 ChannelPool(chan)       | 不需要，HTTP/2 多路复用           |
// | InitialCap / MaxCap          | 不需要，单个 ClientConn 即可      |
// | grpc_retry.WithMax(3)        | retry.WithMax(3)                  |
// | TimeoutUnaryClientInterceptor| timeout.Timeout(d)                |
// | RPCConnectMonitor            | 服务发现自动健康检查              |
// | KeepaliveParams              | grpc.WithKeepaliveParams(...)     |
// | 手动连接归还 (Put)           | 不需要，无需手动管理              |
// +------------------------------+-----------------------------------+
