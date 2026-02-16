package systems

import (
	"sqas/frontend/config"
	"sqas/package/client"
	"sqas/package/util"

	"github.com/yudai/pp"
)

const (
	SqasBaseUrl = "http://127.0.0.1:4601/library/api/v1"
)

var LibraryClient *client.Client

func Init() {
	pp.Printf("Initialising Library Client...\n")
	cfg, _ := config.New()

	//LIBRARYFRONTEND
	librarySystem := "library_frontend"
	libraryKey, err := cfg.GetSystemPrivateKey(librarySystem)
	if util.IsError(err) {
		panic("system is not well started")
	}

	LibraryClient, err = client.New(SqasBaseUrl, libraryKey, "library_frontend")
	if util.IsError(err) {
		panic("library client could not be initiated")
	}

	pp.Printf("LIBRARY FRONTEND Client Initialised...\n")
}
