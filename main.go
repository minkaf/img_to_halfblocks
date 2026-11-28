package main

import (
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"log"
	"math"
	"net/http"
	"os"
	"strconv"
	"time"

	_ "golang.org/x/image/webp"
)

type IntOrUint32 interface {
	int | uint32
}

type color[T IntOrUint32] struct {
	r T
	g T
	b T
}

func newColor[T IntOrUint32](r, g, b T) color[T] {
	return color[T]{
		r: r,
		g: g,
		b: b,
	}
}

func setForegroundColor[T IntOrUint32](c color[T]) string {
	return fmt.Sprintf("\x1b[38;2;%d;%d;%dm", c.r, c.g, c.b)
}

func setBackgroundColor[T IntOrUint32](c color[T]) string {
	return fmt.Sprintf("\x1b[48;2;%d;%d;%dm", c.r, c.g, c.b)
}

func setColor[T IntOrUint32](fg, bg color[T]) string {
	return fmt.Sprintf("%s%s", setForegroundColor(fg), setBackgroundColor(bg))
}

func getHalfBlock[T IntOrUint32](fg, bg color[T]) string {
	half_blocks := "▀"
	colored := fmt.Sprintf("%s%s\x1b[0m", setColor(fg, bg), half_blocks)
	return colored
}

func drawChecker[T IntOrUint32](c1 color[T], c2 color[T]) {
	fg := c1
	bg := c2
	row := 10
	col := 20
	for range row {
		for range col {
			fg, bg = bg, fg
			block := getHalfBlock(fg, bg)
			fmt.Print(block)
		}
		fmt.Println()
	}
	fmt.Println()
}

func normalize16BitColor(r, g, b, a uint32) (uint32, uint32, uint32, uint32) {
	rgba := []uint32{r, g, b, a}
	max := math.Pow(2, 16) - 1
	rgbaNorm := [4]uint32{}
	for i, v := range rgba {
		normColor := v * 255 / uint32(max)
		rgbaNorm[i] = normColor
	}
	return rgbaNorm[0], rgbaNorm[1], rgbaNorm[2], rgbaNorm[3]
}

func generateBound(size uint32) [][]int {
	var bound [][]int

	offset := size / 2

	for y := 0; y < int(size); y++ {
		for x := 0; x < int(size); x++ {
			bound = append(bound, []int{
				y - int(offset),
				x - int(offset),
			})
		}
	}

	return bound
}

func averageColorNKernel(img image.Image, x, y int, kernelSize uint32) (uint32, uint32, uint32, uint32) {
	size := kernelSize * kernelSize
	var totalR uint32 = 0
	var totalG uint32 = 0
	var totalB uint32 = 0
	var totalA uint32 = 0
	bound := generateBound(kernelSize)
	for _, row := range bound {
		offsetX := x + row[0]
		offsetY := y + row[1]
		var r, g, b, a uint32
		if offsetX >= 0 && offsetY >= 0 && offsetX < img.Bounds().Max.X && offsetY < img.Bounds().Max.Y {
			r, g, b, a = img.At(offsetX, offsetY).RGBA()
		}
		totalR += r
		totalG += g
		totalB += b
		totalA += a
	}
	totalR /= size
	totalG /= size
	totalB /= size
	totalA /= size

	return totalR, totalG, totalB, totalA
}

var httpClient = &http.Client{Timeout: 15 * time.Second}

func getImageOnline(url string) (image.Image, string, error) {
	resp, err := httpClient.Get(url)
	if err != nil {
		return nil, "", err
	}
	defer resp.Body.Close()
	img, format, err := image.Decode(resp.Body)
	if err != nil {
		return nil, "", err
	}
	return img, format, nil
}

func getImageLocal(filepath string) (image.Image, string, error) {
	file, err := os.Open(filepath)
	if err != nil {
		return nil, "", err
	}
	defer file.Close()

	img, format, err := image.Decode(file)
	return img, format, err
}

func main() {
	// orange := newColor(255, 140, 66)
	// indigo := newColor(45, 27, 105)
	// drawChecker(orange, indigo)

	args := os.Args[1:]
	if len(args) < 2 {
		log.Fatalf("Usage: img_to_haflblocks <filepath to image or url> <kernel size>")
	}

	imgPath := args[0]

	img, format, err := getImageLocal(imgPath)
	if err != nil {
		img, format, err = getImageOnline(imgPath)
		if err != nil {
			log.Fatal(err)
		}
	}

	kernelSize, err := strconv.Atoi(args[1])
	if err != nil {
		log.Fatal("Kernel need to be an integer")
	}
	if kernelSize < 0 {
		log.Fatal("Kernel need to be a positive number")
	}
	bounds := img.Bounds()
	fmt.Printf("Format: %s, Width: %d, Height: %d\n", format, bounds.Dx(), bounds.Dy())

	var colors [][][]uint32

	for y := bounds.Min.Y; y < bounds.Max.Y; y += kernelSize {
		var rowColors [][]uint32
		for x := bounds.Min.X; x < bounds.Max.X; x += kernelSize {
			r, g, b, a := img.At(x, y).RGBA()
			r, g, b, a = averageColorNKernel(img, x, y, uint32(kernelSize))
			r, g, b, a = normalize16BitColor(r, g, b, a)
			// fmt.Printf("Top-left pixel RGBA: %d, %d, %d, %d\n", r, g, b, a)
			rowColors = append(rowColors, []uint32{r, g, b, a})
		}
		colors = append(colors, rowColors)
	}

	for i := 0; i < len(colors)-2; i += 2 {
		tRow := colors[i]
		uRow := colors[i+1]
		for j := range len(tRow) {
			t := tRow[j]
			u := uRow[j]
			tColor := newColor(t[0], t[1], t[2])
			uColor := newColor(u[0], u[1], u[2])
			fmt.Print(getHalfBlock(tColor, uColor))
		}
		fmt.Println()
	}
	fmt.Println()
}
