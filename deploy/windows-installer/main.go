package main

import (
	"fmt"
	"log"
	"os"

	"exitnode/internal/buildinfo"
	"exitnode/internal/versionicon"
)

// GPT: Share one version and icon between the Windows shortcuts and the installer.
func main() {
	if len(os.Args) != 2 {
		log.Fatal("usage: go run ./deploy/windows-installer ICON_PATH")
	}
	if err := os.WriteFile(os.Args[1], versionicon.ICO(buildinfo.Version), 0o644); err != nil {
		log.Fatal(err)
	}
	fmt.Println(buildinfo.Version)
}
