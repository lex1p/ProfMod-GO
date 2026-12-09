package main

import (
	// "fmt"
	// "github.com/lex1p/profmod-go/app"
	"github.com/lex1p/profmod-go/api"
)

//
var badWord = "Fuck this shitty, goddamn mess of a situation, piss off  their arrogant crap, their endless whining, and their ridiculous nonsense while every lazy-ass motherfucker keeps pretending that everything is perfectly fine when it's obviously a massive pile of horseshit. Son of a bitch piece Of shit"

func main(){
	// ProfMod := &app.ProfMod{}
	// fmt.Println(ProfMod.Test(badWord))
	// fmt.Println(ProfMod.Show(badWord))
	// fmt.Println(ProfMod.Sanitize(badWord))

	api.Routes()

}