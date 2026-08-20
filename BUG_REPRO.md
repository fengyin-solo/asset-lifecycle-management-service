# Bug

请求取消没有控制异步任务，重试和结果写入持续到请求结束之后。

# Trigger

任务到达下游后立即取消，再以 25ms 等待关闭并观察调用数和结果通道。

# Error

shutdown timed out after the request was canceled; downstream retries continued after cancellation; canceled request left 5 result writes

