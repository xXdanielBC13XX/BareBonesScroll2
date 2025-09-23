package main

import (
	"fmt"
	_ "image/png"
	"io"
	"log"
	"os"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
)

type gameState int

const (
	gameStateStart gameState = iota
	gameStatePlay
)

type scrollDemo struct {
	player          *ebiten.Image
	background      *ebiten.Image
	backgroundXView int
	state           gameState
	font            font.Face
}

func (demo *scrollDemo) Update() error {
	if demo.state == gameStateStart {

		return nil
	} else {
		backgroundWidth := demo.background.Bounds().Dx()
		maxX := backgroundWidth * 2
		demo.backgroundXView -= 4
		demo.backgroundXView %= maxX
		inpututil.IsKeyJustPressed(ebiten.KeyLeft)
		return nil
	}
}

func (demo *scrollDemo) Draw(screen *ebiten.Image) {
	if demo.state == gameStateStart {

	} else {
		drawOps := ebiten.DrawImageOptions{}
		const repeat = 3
		backgroundWidth := demo.background.Bounds().Dx()
		for count := 0; count < repeat; count += 1 {
			drawOps.GeoM.Reset()
			drawOps.GeoM.Translate(float64(backgroundWidth*count),
				float64(-1000))
			drawOps.GeoM.Translate(float64(demo.backgroundXView), 0)
			screen.DrawImage(demo.background, &drawOps)
		}
	}
}

func (s scrollDemo) Layout(outsideWidth, outsideHeight int) (screenWidth, screenHeight int) {
	return outsideWidth, outsideHeight
}

func main() {
	//	ebiten.SetWindowSize(1000, 1000)
	ebiten.SetFullscreen(true)
	ebiten.SetWindowTitle("Scroller Example")
	//New image from file returns image as image.Image (_) and ebiten.Image
	backgroundPict, _, err := ebitenutil.NewImageFromFile("background.png")
	if err != nil {
		fmt.Println("Unable to load background image:", err)
	}

	demo := scrollDemo{
		player:     nil,
		background: backgroundPict,
	}
	err = ebiten.RunGame(&demo)
	if err != nil {
		fmt.Println("Failed to run game", err)
	}
}

func LoadFont(fontFile string, size float64) font.Face {
	fileHandle, err := os.Open(fontFile)
	if err != nil {
		log.Fatal(err)
	}
	fontData, err := io.ReadAll(fileHandle)
	if err != nil {
		log.Fatal(err)
	}
	ttFont, err := opentype.Parse(fontData)
	if err != nil {
		log.Fatal(err)
	}
	fontFace, err := opentype.NewFace(ttFont, &opentype.FaceOptions{
		Size:    size,
		DPI:     72,
		Hinting: font.HintingFull,
	})
	return fontFace
}
