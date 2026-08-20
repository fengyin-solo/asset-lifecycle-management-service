# Bug

批次切片在响应、延迟导出和缓存之间共享，调用方修改输入后会污染已提交批次。

# Trigger

提交 batch-1 后阻塞导出，修改原输入 Items，再放行导出并读取缓存。

# Error

response changed after caller reused input; delayed export observed later input; cached first batch was polluted

