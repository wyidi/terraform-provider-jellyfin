package main

import (
	// Import providerserver package from terraform-plugin-framework module
	"github.com/hashicorp/terraform-plugin-framework/providerserver"

	// Import internal provider package
	"github.com/wyidi/terraform-provider-jellyfin/internal/provider"

	// Import built-in packages
	"context"
    "log"
)

var (
    version string = "dev"
)

func main () {
	opts := providerserver.ServeOpts{
        Address: "registry.terraform.io/wyidi/jellyfin",
    }

	err := providerserver.Serve(context.Background(), provider.New(version), opts)

	if err != nil {
        log.Fatal(err.Error())
    }
}
