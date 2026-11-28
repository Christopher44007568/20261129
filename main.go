package main

import (
	"flag"
	"fmt"
	"os"
)

func printReport(sk *Skeleton, rep *Report) {
	fmt.Printf("=== 校验报告: %d 根骨骼, %d 个顶点, 根数量 %d ===\n",
		len(sk.Bones), len(sk.Vertices), rep.RootCount)
	if len(rep.Defects) == 0 {
		fmt.Println("  未发现问题：拓扑为单根树，骨名唯一，逆绑定矩阵全部有效。")
		return
	}
	for i, d := range rep.Defects {
		fmt.Printf("  [%d] (%s) %s\n", i+1, d.Kind, d.Message)
	}
}

// isTerminal 粗略检测 stdout 是否为终端（避免依赖 x/term）。
func isTerminal() bool {
	fi, err := os.Stdout.Stat()
	if err != nil {
		return false
	}
	return fi.Mode()&os.ModeCharDevice != 0
}

func main() {
	in := flag.String("in", "testdata/broken_skeleton.json", "输入骨架 JSON 文件")
	fix := flag.String("fix", "", "修复后写出的 JSON 文件路径（为空则不修复）")
	noColor := flag.Bool("no-color", false, "禁用 ANSI 颜色")
	maxRows := flag.Int("max-vertices", 24, "权重图最多显示的顶点行数（0 为不限）")
	flag.Parse()

	sk, err := LoadSkeleton(*in)
	if err != nil {
		fmt.Fprintln(os.Stderr, "加载失败:", err)
		os.Exit(1)
	}

	color := !*noColor && isTerminal()
	rep := Validate(sk)
	printReport(sk, rep)

	r := NewRenderer(os.Stdout, sk, rep, color)
	r.RenderTree(sk)
	fmt.Println()
	r.RenderWeights(sk, *maxRows)

	if *fix == "" {
		if len(rep.Defects) > 0 {
			fmt.Printf("\n检测到 %d 处缺陷。使用 -fix <输出文件> 执行保绑定姿态修复。\n", len(rep.Defects))
			os.Exit(2)
		}
		fmt.Println("\n骨架健康，无需修复。")
		return
	}

	fmt.Println("\n=== 修复（约束：不改变绑定姿态）===")
	res := Repair(sk)
	for _, a := range res.Actions {
		fmt.Println("  -", a)
	}
	rep2 := Validate(sk)
	printReport(sk, rep2)
	r2 := NewRenderer(os.Stdout, sk, rep2, color)
	r2.RenderTree(sk)
	if err := sk.Save(*fix); err != nil {
		fmt.Fprintln(os.Stderr, "写出失败:", err)
		os.Exit(1)
	}
	fmt.Printf("\n修复结果已写入 %s（剩余缺陷 %d 处）\n", *fix, len(rep2.Defects))
	if len(rep2.Defects) > 0 {
		os.Exit(2)
	}
}
