# 20261129

Repository initialized for 20261129.

## skelcheck — 骨骼层级校验 / 修复 / 可视化工具

纯 Go 标准库实现，无第三方依赖。解决骨骼层级出现多个根或循环父链时
蒙皮矩阵全部失效的问题。

### 功能

- 父子拓扑检查：多根、缺失父级、循环父链（指出首个冲突节点）
- 重复骨名检查
- 逆绑定矩阵检查：IBM 必须等于全局绑定矩阵的逆且非奇异
- 权重引用检查：剔除指向不存在骨骼的权重并归一化
- 渲染骨架树、影响权重图，缺陷骨骼红色高亮
- 保绑定姿态修复：重设父级时保持每根骨骼的全局绑定矩阵不变

### 用法

```sh
go run . -in testdata/broken_skeleton.json          # 校验并渲染
go run . -fix fixed.json                            # 校验 + 修复并写出
go test ./...                                       # 运行测试
```

输入 JSON 格式：`bones[]` 含 `name` / `parent` / `local` / `inverseBind`
（行主序 4x4），`vertices[].weights[]` 含 `bone` / `weight`。
