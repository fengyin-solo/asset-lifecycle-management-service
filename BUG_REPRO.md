# Bug

构建 panic 恢复后把半初始化资产发布到缓存，后续同 key 请求读到残留。

# Trigger

先以 fail=true 创建 broken，再读取 broken，随后创建并读取 healthy。

# Error

partial draft leaked into next request: summary="building" err=<nil>

