package golangdatabase

import (
	_ "embed"
	"fmt"
	"testing"
)

//go:embed version.txt
var version string // masukin komentar di atas itu

func TestEmbed(t *testing.T) {
	fmt.Println(version)
}
