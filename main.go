package main

import (
	"image/color"
	"ImageViewer/parseppm"
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"
	"fyne.io/fyne/v2/dialog"
	"fmt"
)


func main() {

	myApp := app.New()
	w := myApp.NewWindow("Image Viewer")

	file_path := ""
	content := widget.NewButton("Browse",func(){
		dialog.ShowFileOpen(func(f fyne.URIReadCloser, err error) {
        if err != nil {
            dialog.ShowError(err, w)
            return
        }
        if f == nil {
            return
        }
        file_path = f.URI().Path()
		fmt.Println("selected file path: ",file_path)
		

		rgb, row, col := parseppm.ReadingFile(file_path)
		w2 := myApp.NewWindow("Image Viewer")
		w2.Resize(fyne.NewSize(float32(col), float32(row)))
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
		
		defer f.Close()
		w2.SetContent(raster)
		w2.ShowAndRun()
        
    }, w)
	})

	w.SetContent(content)
	w.Resize(fyne.NewSize(500,500))
	w.ShowAndRun()
}
