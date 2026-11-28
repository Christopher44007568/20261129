# Fixed-surface water caustics

纯 Go 水面焦散渲染器，只使用标准库。水面高度场在初始化时由固定相位的多方向波叠加而成，不读取时钟、随机数或帧序号；相同坐标在每次运行中都返回相同高度和法线。

## 运行

```bash
go run . -out artifacts -size 600
```

也可以先构建再执行：

```bash
go build -o caustics .
./caustics -out artifacts
```

参数：

- `-out`：输出目录，默认 `artifacts`
- `-size`：每张正方形图片的边长，默认 `600`

## 输出

- `artifacts/crests.png`：固定高度场的斜视表面渲染，显示波峰、波谷和反射高光
- `artifacts/caustics.png`：同一池底在四个固定光向下的折射焦散，四格共享同一个水面高度场
- `artifacts/caustics_off.png`：关闭焦散累积后的池底基线，只有水体与瓷砖环境光

## 实现

- `heightfield.go`：固定相位波场及解析高度/梯度/法线
- `caustics.go`：从水面密集采样平行入射光，按 Snell 定律折射，落到池底后做双线性能量累积
- `render_crests.go`：斜视光线与高度场求交，使用 Fresnel 反射、太阳高光和距离雾
- `render_pool.go`：池底瓷砖、水体色调与 HDR 焦散合成
- `sheets.go`：四光向对照图和关闭态对照图

光源只改变入射方向，水面本身不变。因而移动光源会改变焦散光网，而静止水面不会产生逐帧随机亮点。

## 验证

```bash
go test ./...
```

测试覆盖高度场确定性、焦散累积确定性、光向变化敏感性，以及斜视求交正确性。
