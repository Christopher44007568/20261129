# 水墨渲染器

纯 Go 标准库实现的程序化水墨渲染器，输出山水、近石、雾景三张 PNG。

![山水](artifacts/landscape.png)
![近石](artifacts/rocks.png)
![雾景](artifacts/mist.png)

## 运行

```bash
go run ./cmd/inkwash
```

默认以 `1600x1000` 渲染全部场景到 `artifacts/`。也可以单独渲染或调整尺寸：

```bash
go run ./cmd/inkwash -scene landscape
go run ./cmd/inkwash -scene rocks -width 2000 -height 1250
go run ./cmd/inkwash -scene mist -out output
```

## 实现要点

- **深度分层**：每层先建立独立的遮挡掩膜，再按远、中、近顺序合成。近层先以纸色覆盖其遮挡区域，前景墨色不会与后方层叠成泥。
- **受限扩散**：墨量在每层自己的缓冲内做多次邻域扩散，每一轮都乘回本层掩膜，因此扩散不可能越过遮挡边界。
- **深度感知墨线**：边线宽度、浓度、湿度和颜料色随深度变化；远山使用细而淡的墨线，仍保留完整山脊，近景使用更重、更湿的边线。
- **纸张吸水**：纸张预计算低频云斑、纤维和高频纸齿，形成吸墨率场；最终墨量与纸齿共同决定颗粒和浓淡。
- **背景留白**：天空、水面和雾区不铺满墨色，以雾层和未落墨纸张形成负形。

测试包含遮挡边界不泄漏、远近墨色关系和三个场景的渲染冒烟检查：

```bash
go test ./...
```
