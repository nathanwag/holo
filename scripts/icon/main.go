// Gera os ícones do app (web/assets/icons): duas cartas em leque sobre o
// roxo-noite, a de trás com o verso listrado e a da frente com borda holo e
// um check limão (o hábito feito vira carta). Desenho vetorial rasterizado
// com 4×4 amostras por pixel. Rode da raiz: go run ./scripts/icon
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

func hex(s string) [3]float64 {
	var r, g, b uint8
	fmt.Sscanf(s, "#%02x%02x%02x", &r, &g, &b)
	return [3]float64{float64(r), float64(g), float64(b)}
}

// Cores do DESIGN.md (B · Vitrine).
var (
	noite  = hex("#15101f")
	alta   = hex("#2a1f45")
	linha  = hex("#33284f")
	borda  = hex("#3a2e58")
	vitr   = hex("#211936")
	limao  = hex("#c6f432")
	holo   = [][3]float64{hex("#ff7ad9"), hex("#7af0ff"), hex("#c6f432"), hex("#ffd36e")}
	cardW  = 0.40 // em fração do lado do ícone; proporção da carta 245×342
	cardH  = cardW * 342 / 245
	radius = 0.045
)

type card struct {
	cx, cy, angle float64 // centro e rotação (graus)
}

// local leva o ponto para o sistema da carta (origem no centro, sem rotação).
func (c card) local(x, y float64) (float64, float64) {
	a := -c.angle * math.servidor / 180
	dx, dy := x-c.cx, y-c.cy
	return dx*math.Cos(a) - dy*math.Sin(a), dx*math.Sin(a) + dy*math.Cos(a)
}

// sdf do retângulo de cantos arredondados: negativo dentro.
func roundRect(x, y, w, h, r float64) float64 {
	qx := math.Abs(x) - w/2 + r
	qy := math.Abs(y) - h/2 + r
	out := math.Hypot(math.Max(qx, 0), math.Max(qy, 0))
	return out + math.Min(math.Max(qx, qy), 0) - r
}

func lerp(a, b [3]float64, t float64) [3]float64 {
	return [3]float64{a[0] + (b[0]-a[0])*t, a[1] + (b[1]-a[1])*t, a[2] + (b[2]-a[2])*t}
}

func holoAt(t float64) [3]float64 {
	t = math.Max(0, math.Min(1, t)) * float64(len(holo)-1)
	i := int(t)
	if i >= len(holo)-1 {
		return holo[len(holo)-1]
	}
	return lerp(holo[i], holo[i+1], t-float64(i))
}

// distância do ponto ao segmento ab.
func segDist(px, py, ax, ay, bx, by float64) float64 {
	vx, vy := bx-ax, by-ay
	t := math.Max(0, math.Min(1, ((px-ax)*vx+(py-ay)*vy)/(vx*vx+vy*vy)))
	return math.Hypot(px-ax-t*vx, py-ay-t*vy)
}

var (
	back  = card{0.41, 0.50, -13}
	front = card{0.585, 0.52, 9}
)

// paint: a cor do ponto (x, y) em [0,1]², de baixo para cima.
func paint(x, y float64) [3]float64 {
	c := noite
	// Carta de trás: verso listrado.
	if lx, ly := back.local(x, y); roundRect(lx, ly, cardW, cardH, radius) < 0 {
		c = borda
		if roundRect(lx, ly, cardW-0.02, cardH-0.02, radius-0.01) < 0 {
			if math.Mod(math.Abs(lx+ly)/0.045, 2) < 1 {
				c = alta
			} else {
				c = linha
			}
		}
	}
	// Carta da frente: borda holo, miolo vitrine, check limão.
	if lx, ly := front.local(x, y); roundRect(lx, ly, cardW, cardH, radius) < 0 {
		c = holoAt((lx/cardW + ly/cardH + 1) / 2)
		if roundRect(lx, ly, cardW-0.034, cardH-0.034, radius-0.017) < 0 {
			c = vitr
			d := math.Min(segDist(lx, ly, -0.095, 0.0, -0.025, 0.075), segDist(lx, ly, -0.025, 0.075, 0.105, -0.075))
			if d < 0.034 {
				c = limao
			}
		}
	}
	return c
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
