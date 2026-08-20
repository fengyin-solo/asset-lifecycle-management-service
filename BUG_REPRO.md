# Bug

重试使用不同副作用键，旧版本回调又覆盖成功终态与缓存。

# Trigger

按 Start、Retry、Late 顺序处理 retire-9。

# Error

external retirement ran 2 times; detail regressed after late callback: processing; list cache disagrees with detail: processing

