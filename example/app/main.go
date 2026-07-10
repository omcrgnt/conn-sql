package main

import (
	"log"

	_ "github.com/omcrgnt/conn-sql/postgres"

	connsql "github.com/omcrgnt/conn-sql"
	"github.com/omcrgnt/app"
	"github.com/omcrgnt/res/unique"
)

const envPrefix = "CONN_SQL_EXAMPLE"

type catalog struct {
	DB *connsql.DB `ecfg:"DB"`
}

func main() {
	c := catalog{}
	pipeline := app.Pipeline{
		Registry:  unique.Global(),
		EnvPrefix: envPrefix,
	}
	if err := app.Run(&c, pipeline); err != nil {
		log.Fatal(err)
	}
}
