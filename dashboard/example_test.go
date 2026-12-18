package dashboard_test

import (
	"log"
	"net/http"

	"github.com/getcortexlabs/kiln"
	"github.com/getcortexlabs/kiln/dashboard"
	"github.com/getcortexlabs/kiln/memstore"
)

func ExampleNew() {
	client := kiln.NewClient(memstore.New())

	dash := dashboard.New(client, dashboard.Options{
		Prefix: "/kiln",
		Authorize: func(r *http.Request) dashboard.Access {
			if r.Header.Get("Authorization") == "Bearer devtoken" {
				return dashboard.ReadWrite
			}
			return dashboard.ReadOnly
		},
	})

	mux := http.NewServeMux()
	mux.Handle("/kiln/", dash)

	log.Fatal(http.ListenAndServe(":8080", mux))
}
