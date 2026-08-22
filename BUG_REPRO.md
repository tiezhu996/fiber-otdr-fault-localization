# BUG_REPRO: 轨迹算法原地改写输入切片

## Bug 是什么

- `internal/algorithm` 的去噪 `MovingMedian` 直接把输入切片 `points[start:end]` 当排序桶用，`sort.Float64s` 原地打乱调用方保留的原始采样点；同时把输出 `filtered` 别名到输入切片，逐点写入又进一步污染原始数据。
- `MovingAverage` 把输出别名到输入切片后原位写入，原始点被平均结果覆盖；且去掉了窗口上限校验，`window > len(points)` 时静默算出错误结果。
- `EstimateNoiseFloor` 把输入尾部 `points[start:]` 直接排序，污染原始轨迹尾部。
- `MergePeaks` 把合并输出 `merged := peaks[:0]` 别名到输入峰值切片，`append` 覆盖仍在迭代的元素，相邻峰被错误合并、事件错乱。

## 如何触发

1. 启动后端：`cd backend && go run ./cmd/server`（SQLite 内存库即可）。
2. 导入一条轨迹后再次读取：库里的 `raw_points_json` 与上传时不一致，去噪处理后尾部被排序。
3. 执行事件检测：检测出的事件与输入不符，两个相邻峰可能被合成一个。
4. 用大于采样数的窗口调用滑动平均：不报错，返回错误结果。

## 错误信息

无显式报错，表现为数据被原地改写：

- 导入轨迹后再读，`raw_points_json` 尾部已按升序排序；
- 相同输入调用 `MergePeaks` 前后，输入峰值切片内容改变；
- 期望 1 个 splice 事件时检测出 2 个（峰值被错误合并/分裂）。
