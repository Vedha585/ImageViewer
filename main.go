package main

import (
	"bufio"
	"image/color"
	"log"
	"os"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
)

func readingFile() ([][][]int, int, int) {

	file, err := os.Open("tanjiro_image_ppm.ppm")

	if err != nil {
		log.Fatal("error reading the file: ", err)
	}

	defer file.Close()
	var col, row int
	i, j := 0, 0
	scanner := bufio.NewScanner(file)

	scanner.Scan() // Header

	scanner.Scan() // widht & height

	val := strings.Split(scanner.Text(), " ")
	row, _ = strconv.Atoi(val[1])
	col, _ = strconv.Atoi(val[0])

	scanner.Scan()

	file.Seek(0, 0)
	scanner2 := bufio.NewScanner(file)

	scanner2.Scan() // Header
	scanner2.Scan() // heigh width
	scanner2.Scan() // maxval
	var batch []int

	rgb := make([][][]int, row)
	for i := range rgb {
		rgb[i] = make([][]int, col)
	}

	for scanner2.Scan() {
		val, _ := strconv.Atoi(scanner2.Text())
		batch = append(batch, val)

		if len(batch) == 3 {
			if i >= row {
				break
			}

			pixel := make([]int, 3)
			copy(pixel, batch)
			rgb[i][j] = pixel

			batch = batch[:0]
			j++
			if j == col {
				j = 0
				i++
			}
		}
	}

	return rgb, row, col
}

func main() {

	myApp := app.New()
	w := myApp.NewWindow("Image Viewer")

	rgb, row, col := readingFile()
	// fmt.Println("rgb: ",rgb)
	w.Resize(fyne.NewSize(float32(col), float32(row)))
	raster := canvas.NewRasterWithPixels(
		func(x, y, w, h int) color.Color {

			if y >= row || x >= col {
				return color.Black
			}

			pixel := rgb[y][x]
			return color.RGBA{R: uint8(pixel[0]),
				G: uint8(pixel[1]),
				B: uint8(pixel[2]), A: 0xff}
		})
	w.SetContent(raster)

	w.ShowAndRun()
}
