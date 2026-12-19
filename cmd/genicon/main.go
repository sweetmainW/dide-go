// genicon 生成 resources/icon.png：macOS 蓝对角渐变方块上的白色 D 字标志。
// 几何与界面里的标志同用 internal/logo，改了那里跑一遍即可同步：
//
//	go run ./cmd/genicon
package main

import (
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"strconv"
	"strings"

	"dide-go/internal/logo"
)

const (
	size = 1024 // 输出边长
	ss   = 4    // 超采样倍数：先按 4096 画再平均，得到抗锯齿边缘
)

func main() {
	out := "resources/icon.png"
	if len(os.Args) > 1 {
		out = os.Args[1]
	}
	top, bottom := hex(logo.Top), hex(logo.Bottom)

	// 标志按超采样大图的尺寸计算，与输出同中心。
	big := float32(size * ss)
	g := logo.Centered(big/2, big/2, big*0.56)

	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			var r, gg, b, a float64
			// 每个输出像素取 ss×ss 个采样点平均，D 字边缘因此平滑。
			for sy := 0; sy < ss; sy++ {
				for sx := 0; sx < ss; sx++ {
					px := float64(x*ss+sx) + 0.5
					py := float64(y*ss+sy) + 0.5
					var c [4]float64
					if g.InD(px, py) {
						c = [4]float64{1, 1, 1, 1}
					} else {
						// 对角渐变：左上 → 右下。
						t := (px/float64(size*ss) + py/float64(size*ss)) / 2
						c = [4]float64{
							lerp(float64(top[0]), float64(bottom[0]), t) / 255,
							lerp(float64(top[1]), float64(bottom[1]), t) / 255,
							lerp(float64(top[2]), float64(bottom[2]), t) / 255,
							1,
						}
					}
					r += c[0]
					gg += c[1]
					b += c[2]
					a += c[3]
				}
			}
			n := float64(ss * ss)
			img.SetNRGBA(x, y, color.NRGBA{
				R: uint8(math.Round(r / n * 255)),
				G: uint8(math.Round(gg / n * 255)),
				B: uint8(math.Round(b / n * 255)),
				A: uint8(math.Round(a / n * 255)),
			})
		}
	}

	f, err := os.Create(out)
	if err != nil {
		fail(err)
	}
	if err := png.Encode(f, img); err != nil {
		f.Close()
		fail(err)
	}
	if err := f.Close(); err != nil {
		fail(err)
	}
}

// hex 把 "#rrggbb" 解析为 RGB 三元组。
func hex(s string) [3]uint8 {
	v, err := strconv.ParseUint(strings.TrimPrefix(s, "#"), 16, 32)
	if err != nil {
		fail(err)
	}
	return [3]uint8{uint8(v >> 16), uint8(v >> 8), uint8(v)}
}

func lerp(a, b, t float64) float64 { return a + (b-a)*t }

func fail(err error) {
	os.Stderr.WriteString("genicon: " + err.Error() + "\n")
	os.Exit(1)
}
