# Bug

批处理资源未归还，错误事务被提交且审计提前标成功，池耗尽覆盖业务错误。

# Trigger

依次处理 asset-A、broken-asset、asset-C，资源池上限为 2。

# Error

original business error was lost: asset connection pool exhausted; failed transaction left writes; batch returned with 2 resources still held; audit published the wrong final state

