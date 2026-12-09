package main

import (
    "fmt"
    "image"
    "image/color"
    "image/png"
    "os"
)

func main() {
    const width, height = 256, 256
    img1 := image.NewRGBA(image.Rect(0, 0, width, height))
    img2 := image.NewRGBA(image.Rect(0, 0, width, height))

    // Draw on img1
    for x := 0; x < width; x++ {
        for y := 0; y < height; y++ {
            img1.Set(x, y, color.RGBA{uint8(x), uint8(y), uint8((x+y)/2), 255})
        }
    }

    // Swap buffers
    img1, img2 = img2, img1

    // Save img2
    f, err := os.Create("output.png")
    if err != nil {
        fmt.Println("Error creating file:", err)
        return
    }
    defer f.Close()

    err = png.Encode(f, img2)
    if err != nil {
        fmt.Println("Error encoding image:", err)
    }
}