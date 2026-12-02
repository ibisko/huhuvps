```sh
go tool air
```

个人 vps 上的常驻服务

要改为golang实现
同步修改配置

# Feature

通过 pnpm-workspace 来选择性安装

## server 必要的基础服务

- ~~状态监控~~ (Prometheus足够具体好用了)

- 配置kv配置同步，用nats-server获取同步配置
  - 主机ipv6节点同步
- sing-box 节点
  - 指定的域名走指定的出口
  - 监听本地规则集更新 rule set
    - 远程同步更新本地规则集
- nginx 配置更新
- storage 配置同步
  - 如同步geo.srs
  - 如同步mtls证书
- storage 存储
  - 证书的同步
    - 证书分发是 acme.sh 触发的，执行脚本

- service设置

- 在 inbound 机子上的代理转发服务

## 代理服务

- 接三方的 webhooks 回调
  - outbound服务主动响应
    - 接nats-server消费?
- 指定地址列表拉取资源
- 爬虫脚本任务
  - 这个实际还是放在macmini上跑，只是将具体的爬取任务发到vps上
  - 可上传到oss
- 临时资源图床
  - 可上传到oss
- 服务转发？

---

grsai async

https://qmy27nhsd9.apifox.cn/452392911e0

`/v1/api/result?id=xxxxxxx`

```ts
// 响应
type Response = {
  id: string; // "14-5f3cf761-a4bb-486a-8016-77f490998f80",
  status: "succeeded" | "running" | "violation" | "failed";
  results: {
    url: string; // "https://file1.aitohumanize.com/file/fcdd2d07449d438d9d69d450f5626976.png"
  }[];
};
```
