# animcheck

采样动画循环检查工具（纯 Go 标准库，无外部依赖）。抽检动画时间样本，
防止循环角色因越界采样或首尾帧不连续而闪回。

## 用法

```sh
go build -o animcheck .

# 校验并渲染报告（seam.png / timeline.png / loop_strip.png）
./animcheck check -in anim.json -out report/

# 补帧：仅在缺失网格时刻插入线性插值帧，原事件时刻保持不变
./animcheck fill -in anim.json -out filled.json

# 生成四个示例片段（正常 / 坏接缝 / 缺帧 / 重复时间戳）
./animcheck demo -out examples/
```

`check` 发现致命问题时退出码为 1。

## 输入格式

```json
{
  "name": "WALK", "fps": 8, "start": 0, "end": 1,
  "loop": true, "seamTolerance": 8,
  "samples": [{"t": 0, "angle": 40, "x": 0, "y": 0, "event": "START"}]
}
```

## 检查项

- `OUT_OF_RANGE`（致命）：样本越过声明的 `[start, end]` 范围，拒绝。
- `DUPLICATE_TIME`（致命）：重复时间戳，拒绝；`fill` 也会拒绝补帧。
- `MISSING_FRAME`（警告）：按 `fps` 网格检测缺失帧。
- `LOOP_SEAM`（致命）：循环片段首尾姿态差超过 `seamTolerance`，判定闪回风险。

## 输出图

- `seam.png`：首尾帧拼图，标注接缝姿态差与通过/失败。
- `timeline.png`：时间轴图，绿=样本、红=缺失帧、黄=事件。
- `loop_strip.png`：循环播放缩略帧条，末尾回绕重放前两帧；
  绿框=原始样本，黄框=插值补帧，接缝断裂时末帧标红。

## 测试

```sh
go test ./...
```
