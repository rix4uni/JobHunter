package banner

import (
	"fmt"
)

// prints the version message
const version = "v0.0.1"

func PrintVersion() {
	fmt.Printf("Current JobHunter version %s\n", version)
}

// Prints the Colorful banner
func PrintBanner() {
	banner := `
       __        __     __  __               __             
      / /____   / /_   / / / /__  __ ____   / /_ ___   _____
 __  / // __ \ / __ \ / /_/ // / / // __ \ / __// _ \ / ___/
/ /_/ // /_/ // /_/ // __  // /_/ // / / // /_ /  __// /    
\____/ \____//_.___//_/ /_/ \__,_//_/ /_/ \__/ \___//_/
`
	fmt.Printf("%s\n%60s\n\n", banner, "Current JobHunter version "+version)
}
