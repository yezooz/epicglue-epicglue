package main

import (
	"gitlab.com/epicglue/epicglue/app/api/api"
	"gitlab.com/epicglue/epicglue/app/connection"
)

func main() {
	connection.SystemCheck()

	api.Run()
}
