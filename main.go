// Command trial-app is a throwaway that tries the CI of escarcelle.
package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	fmt.Println("Hello, dear " + strings.Join(os.Args[1:], " ") + "!")
}
