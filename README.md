# 令牌桶限流器

HTTP 入口 → 门禁 Gate → 令牌桶 Bucket → 简易指标。演示服务侧限流。

## 测试

```bash
set GOTOOLCHAIN=local
go test ./... -count=1
```
