// Package gs
package gs

import (
	"os"
	"os/exec"
)

func ConvertTEXT(inpFilePDF string) string {
	var outputFileTEXT string

	cmd := exec.Command("gs", "-sDEVICE=txtwrite",
		"-dBATCH",
		"-dNOPAUSE",
		"-dQUIET",
		"-sOutputFile="+inpFilePDF+".txt",
		inpFilePDF)
	err := cmd.Run()
	if err != nil {
		return ""
	}

	textFile, err := os.ReadFile(inpFilePDF + ".txt")
	if err != nil {
		return ""
	}

	outputFileTEXT = string(textFile)

	return outputFileTEXT
}
