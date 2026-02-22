// Fever check. Not used for task

package validation

import "fmt"
import "github.com/fatih/color"

func CheckFever() {
	var suhu int

	fmt.Print("masukkan suhu badan: ")
	fmt.Scan(&suhu)

	if suhu >= 37 {
		color.Red("demam")
	} else {
		color.Green("sehat")
	}
}
