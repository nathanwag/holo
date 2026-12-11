// Gera os ícones do app (web/assets/icons): o contorno branco de uma carta
// sobre preto, com um brilho de quatro pontas no canto. Desenho vetorial
// rasterizado com 4×4 amostras por pixel. Rode da raiz: go run ./scripts/icon
package main

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"log"
	"math"
	"os"
)

var (
	fundo  = [3]float64{0x11, 0x11, 0x11}
	branco = [3]float64{0xff, 0xff, 0xff}
	cardW  = 0.35 // em fração do lado do ícone; proporção da carta 245×342
	cardH  = cardW * 342 / 245
	radius = 0.045
	traco  = 0.022
)

// sdf do retângulo de cantos arredondados centrado na origem: negativo dentro.
func roundRect(x, y, w, h, r float64) float64 {
	qx := math.Abs(x) - w/2 + r
	qy := math.Abs(y) - h/2 + r
	out := math.Hypot(math.Max(qx, 0), math.Max(qy, 0))
	return out + math.Min(math.Max(qx, qy), 0) - r
}

// brilho de quatro pontas (astroide) de raio r centrado em (cx, cy).
func sparkle(x, y, cx, cy, r float64) bool {
	return math.Pow(math.Abs(x-cx)/r, 0.55)+math.Pow(math.Abs(y-cy)/r, 0.55) < 1
}

// paint: a cor do ponto (x, y) em [0,1]².
func paint(x, y float64) [3]float64 {
	lx, ly := x-0.5, y-0.5
	if math.Abs(roundRect(lx, ly, cardW-traco, cardH-traco, radius-traco/2)) < traco/2 {
		return branco
	}
	if sparkle(lx, ly, cardW/2-0.085, -cardH/2+0.085, 0.05) {
		return branco
	}
	return fundo
}

func render(size int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	const ss = 4
	for py := 0; py < size; py++ {
		for px := 0; px < size; px++ {
			var sum [3]float64
			for j := 0; j < ss; j++ {
				for i := 0; i < ss; i++ {
					c := paint((float64(px)+(float64(i)+0.5)/ss)/float64(size), (float64(py)+(float64(j)+0.5)/ss)/float64(size))
					sum[0] += c[0]
					sum[1] += c[1]
					sum[2] += c[2]
				}
			}
			n := float64(ss * ss)
			img.Set(px, py, color.RGBA{uint8(sum[0]/n + .5), uint8(sum[1]/n + .5), uint8(sum[2]/n + .5), 255})
		}
	}
	return img
}

func main() {
	for _, s := range []int{180, 192, 512} {
		f, err := os.Create(fmt.Sprintf("web/assets/icons/icon-%d.png", s))
		if err != nil {
			log.Fatal(err)
		}
		if err := png.Encode(f, render(s)); err != nil {
			log.Fatal(err)
		}
		f.Close()
	}
}
