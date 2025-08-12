package main

import (
	"auth-example-api/internal/auth"
	"auth-example-api/internal/config"
	"auth-example-api/internal/controllers"
	"auth-example-api/internal/repository"
	"flag"
	"github.com/gin-gonic/gin"
)

func main() {

	configFilenamePointer := flag.String("config", "config.yaml", "path to config file")
	flag.Parse()
	configFilename := *configFilenamePointer

	conf, err := config.New(configFilename)
	if err != nil {
		panic(err)
	}

	au := new(auth.Auth)

	r := new(repository.Repo)

	ctrl := controllers.New(r, au)

	router := gin.Default()

	ctrl.RegisterRoutes(router)

	err = router.Run(conf.Address)
	if err != nil {
		panic(err)
	}

}
