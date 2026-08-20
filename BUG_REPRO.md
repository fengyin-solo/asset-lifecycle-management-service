# Bug

错误分类丢失后，业务拒绝和临时失败都被错误重试并提交副作用。

# Trigger

先让 ledger 返回 RejectError，再让另一 ledger 首次返回 TemporaryError、第二次成功。

# Error

business rejection mapped to status 503; calls=2 writes=2; successful retry still reported status 503

