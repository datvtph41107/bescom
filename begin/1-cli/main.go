package main

import (
	"fmt"
	"os"
)

func main() {
	for index, arg := range os.Args {
		fmt.Printf("args[%d] = %q\n", index, arg)
	}
}

/**
 * go build -o app main.go

./app
./app web
./app --version
./app web --config app.ini
./app admin user create

bop@DESKTOP-1IG43PD:~/projects/bescom/begin$ ./app
args[0] = "./app"
bop@DESKTOP-1IG43PD:~/projects/bescom/begin$ ./app web
args[0] = "./app"
args[1] = "web"
*/
