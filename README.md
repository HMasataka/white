# white

4K解像度の真っ白い画像を生成するGoプログラムです。

## 概要

このプログラムは4K解像度 (3840x2160) の真っ白いPNG画像を生成します。

## 機能

- 4K解像度 (3840x2160ピクセル) の白画像を生成
- PNG形式で出力
- ファイル名: `white.png`

## 必要条件

- Go 1.24 or later

## インストール

```bash
git clone https://github.com/HMasataka/white.git
cd white
go mod tidy
```

## 使用方法

### プログラムの実行

```bash
go run main.go
```

実行すると、カレントディレクトリに `white.png` ファイルが作成されます。

### ビルドして実行

```bash
go build -o white
./white
```

## 出力

- **ファイル名**: `white.png`
- **解像度**: 3840 x 2160 (4K)
- **色**: 白 (RGB: 255, 255, 255)
- **フォーマット**: PNG
