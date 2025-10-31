package main

import (
	"image"
	"image/color"
	"image/png"
	"log"
	"os"
)

func main() {
	// 4K解像度 (3840x2160)
	width := 3840
	height := 2160

	// 真っ白の画像を作成
	img := image.NewRGBA(image.Rect(0, 0, width, height))

	// 全ピクセルを白色 (255, 255, 255, 255) に設定
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			img.Set(x, y, color.RGBA{255, 255, 255, 255})
		}
	}

	// ファイルを作成
	file, err := os.Create("white.png")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	// PNGとして保存
	err = png.Encode(file, img)
	if err != nil {
		log.Fatal(err)
	}

	log.Println("4K白画像 'white.png' を作成しました")
}
