package main

import "strings"

var (
	colBG       = hexRGBA("#080c11")
	colPanel    = hexRGBA("#0e151d")
	colPanel2   = hexRGBA("#111a23")
	colCard     = hexRGBA("#121c26")
	colNode     = hexRGBA("#17222d")
	colGrid     = rgba(122, 154, 173, 16)
	colLine     = rgba(114, 144, 161, 44)
	colText     = hexRGBA("#eef5f5")
	colMuted    = hexRGBA("#8ea2ae")
	colDim      = hexRGBA("#566b78")
	colGreen    = hexRGBA("#54dfb5")
	colCyan     = hexRGBA("#66d8ee")
	colRed      = hexRGBA("#ff5f72")
	colAmber    = hexRGBA("#ffb75e")
	colPurple   = hexRGBA("#b49cff")
	colDead     = hexRGBA("#687884")
	colPink     = hexRGBA("#f08fb5")
	colBlue     = hexRGBA("#74a7ff")
	colValidDim = hexRGBA("#1d3c39")
)

func modeAccent(mode string) RGBA {
	switch mode {
	case "valid":
		return colGreen
	case "diagnostic-cycle":
		return colRed
	case "diagnostic-type":
		return colAmber
	case "diagnostic-missing":
		return colPurple
	case "diagnostic-topology":
		return colPurple
	default:
		return colDead
	}
}

func modeLabel(mode string) string {
	switch mode {
	case "valid":
		return "VALID"
	case "diagnostic-cycle":
		return "CYCLE"
	case "diagnostic-type":
		return "TYPE"
	case "diagnostic-missing":
		return "MISSING"
	case "diagnostic-topology":
		return "BROKEN"
	default:
		return "DEAD"
	}
}

func portColor(t PortType) RGBA {
	switch t {
	case TypeFloat:
		return colAmber
	case TypeColor:
		return colPink
	case TypeVector:
		return colBlue
	case TypeMaterial:
		return colGreen
	default:
		return colMuted
	}
}

func shortPort(name string) string {
	switch name {
	case "Base Color":
		return "BASE"
	case "Roughness":
		return "ROUGH"
	case "Metallic":
		return "METAL"
	case "Surface":
		return "SURF"
	case "Factor":
		return "FACT"
	case "Vector":
		return "VEC"
	case "Value":
		return "VAL"
	case "Distance":
		return "DIST"
	default:
		return strings.ToUpper(name)
	}
}

func kindLabel(n *Node) string {
	switch n.Kind {
	case NodeUV:
		return "COORD / VEC"
	case NodeNoise:
		return "TEXTURE / FLOAT"
	case NodeRamp:
		return "COLOR RAMP"
	case NodeValue:
		return "CONST / FLOAT"
	case NodeMath:
		return "MATH / " + strings.ToUpper(n.Op)
	case NodeClamp:
		return "MATH / CLAMP"
	case NodePrincipled:
		return "SHADER / BSDF"
	case NodeOutput:
		return "MATERIAL OUT"
	case NodeVoronoi:
		return "TEXTURE / FLOAT"
	default:
		return "NODE"
	}
}

func (g *Graph) laneName(group string) string {
	switch group {
	case "A":
		return "A / VALID SUBSURFACE"
	case "B":
		return "B / TOPOLOGY LOOP"
	case "C":
		return "C / PORT TYPE CONFLICT"
	case "D":
		return "D / DEAD ISLAND"
	default:
		return group
	}
}
