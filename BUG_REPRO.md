# Bug

库存快照暴露 store 内部指针，后续写入改变旧报告并形成数据竞争。

# Trigger

先抓取数量 7 的报告，写为 11，再用两个 goroutine 对逃逸指针并发读写。

# Error

prepared report changed after inventory write: 11; cached report changed after inventory write: 11; race detected during execution of test

