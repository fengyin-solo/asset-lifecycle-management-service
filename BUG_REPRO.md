# Bug

请求取消链被切断，并且后续资产查询复用前一次结果。

# Trigger

启动 asset-A 查询并等下游开始，取消请求后再查询 asset-B。

# Error

canceled request kept waiting for the backend; canceled request returned success; fresh request did not reach the backend; fresh request inherited old state

