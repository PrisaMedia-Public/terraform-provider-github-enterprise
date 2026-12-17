package main

import (
	"context"
	"flag"
	"log"

	"github.com/PrisaMedia-Public/terraform-provider-github-enterprise/internal/provider"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
)

var version = "dev"

func main() {
	debug := flag.Bool("debug", false, "Enable debugger support")
	flag.Parse()
	if err := providerserver.Serve(context.Background(), provider.New(version), providerserver.ServeOpts{
		Address: "registry.terraform.io/prisamedia-public/github-enterprise", Debug: *debug,
	}); err != nil {
		log.Fatal(err)
	}
}
