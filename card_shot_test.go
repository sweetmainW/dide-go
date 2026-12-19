package main

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestCardScreenshot(t *testing.T) {
	a := newApp()
	a.page.Set(pageProjects)
	a.user.Set(&User{ID: 1, Name: "张三", UserName: "zhangsan"})
	a.setStore(&fakeStore{projects: []Project{
		{ID: 3, Name: "北京项目", Code: "BJ-001", CreateTime: 1700000000000, LastTime: 1700000001000},
		{ID: 2, Name: "上海项目", Code: "SH-002"},
		{ID: 1, Name: "Alpha", Code: "AL-003"},
	}})

	tt := ui.NewTester(a.view, 1000, 720)
	if !runFrames(t, tt, func() bool { return tt.HasText("北京项目") }) {
		t.Fatalf("项目未加载: %v", tt.Texts())
	}
	tt.Frame()
	img := tt.Image()
	// 放大第一张卡片区域，便于肉眼检查字间距。
	r, ok := tt.Find("北京项目")
	if !ok {
		t.Fatal("找不到卡片")
	}
	x0, y0 := int(r.X)-6, int(r.Y)-6
	x1, y1 := int(r.X+r.W)+6, int(r.Y+r.H)+6
	if x0 < 0 {
		x0 = 0
	}
	if y0 < 0 {
		y0 = 0
	}
	if x1 > img.Bounds().Dx() {
		x1 = img.Bounds().Dx()
	}
	if y1 > img.Bounds().Dy() {
		y1 = img.Bounds().Dy()
	}
	crop := image.NewRGBA(image.Rect(0, 0, (x1-x0)*3, (y1-y0)*3))
	for y := 0; y < (y1-y0)*3; y++ {
		for x := 0; x < (x1-x0)*3; x++ {
			crop.SetRGBA(x, y, img.RGBAAt(x0+x/3, y0+y/3))
		}
	}
	img = crop
	out := filepath.Join(os.TempDir(), "dide_cards.png")
	f, err := os.Create(out)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
	t.Log(out)
}
