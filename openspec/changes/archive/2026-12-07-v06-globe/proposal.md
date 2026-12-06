# v0.6 globe

## Why

地图页的等距圆柱点阵图只能静态展示一张被裁掉两极的平面图，用户无法看到另一半球，视觉上也不像世界地图。首页流量曲线用 `Painter.Line` 逐段绘制，而该 API 只画水平/垂直线段，斜线段会退化成方框边，曲线因此不连贯。

## What Changes

- 地图改为正射投影地球仪：只绘制朝向用户的半球，陆地由 Natural Earth 110m 海岸线填充，并在 z=0 处裁剪到可见半球。
- 支持鼠标左右拖动旋转，经度在 ±180° 环绕；双击回到当前节点/选中地区；点击右侧地区自动转到该地区。
- 流量曲线改为 `StrokePolyline` 连续绘制，增加面积渐变、网格、峰值与时间标签；短历史也铺满卡片宽度。
- 不新增演示订阅、假节点或假流量。

## Capabilities

### New Capabilities

- 无

### Modified Capabilities

- `native-shell`: 地图地球仪交互与流量曲线绘制契约。

## Impact

- 代码：`internal/ui/worldmap.go`、新增 `internal/ui/worldglobe.go`、`internal/ui/worldmap_data.go`、`internal/ui/widgets.go`、`internal/ui/theme.go`、`internal/ui/ui.go`。
- 地图数据来自 Natural Earth 110m land（public domain），离线使用，不请求 GeoIP。
- 不改订阅 YAML、内核版本、导航页数量与安装包形态。
