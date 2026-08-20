# Bug

缺省策略首次写入未保存，typed-nil 校验器又放行不支持状态。

# Trigger

用缺省 loader 创建服务，添加 requires-approval 后查询，再校验 retired。

# Error

first rule disappeared after the request returned; unsupported asset status passed validation

