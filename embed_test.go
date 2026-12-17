package golangdatabase

import (
	_ "embed"
	"fmt"
	"io/fs"
	"os"
	"testing"
)

//go:embed version.txt
var version string // masukin komentar di atas itu

func TestEmbed(t *testing.T) {
	fmt.Println(version)
}

//go:embed hero.jpg
var image []byte

func TestByte(t *testing.T) {
	err := os.WriteFile("hero_copy.jpg", image, fs.ModePerm)
	if err != nil {
		panic(err)
	}
}
