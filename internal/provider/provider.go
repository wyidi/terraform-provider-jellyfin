package provider

import (
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/resource"

	"context"
)

var _ provider.Provider = &JellyfinProvider{}

type JellyfinProvider struct {
	version string
}

/*
type JellyfinProviderModel struct {
	
}
*/

func New(version string) func() provider.Provider {
	return func() provider.Provider {
        return &JellyfinProvider{
            version: version,
        }
    }
}

func (p *JellyfinProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "jellyfin"
	resp.Version  = p.version
}


func (p *JellyfinProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{

        },
	}
}


func (p *JellyfinProvider) Configure(
	ctx context.Context, 
	req provider.ConfigureRequest,
	resp *provider.ConfigureResponse,
) {

}

func (p *JellyfinProvider) DataSources(_ context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{

	}
}

func (p *JellyfinProvider) Resources(_ context.Context) []func() resource.Resource {
    return []func() resource.Resource{

    }
}
