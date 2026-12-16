package datasources

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/pocket-id/terraform-provider-pocketid/internal/client"
)

// customClaimsMap converts custom claims to a map of claim name to value, which is null without claims like the custom_claims of the resources
func customClaimsMap(ctx context.Context, claims []client.CustomClaim) (types.Map, diag.Diagnostics) {
	if len(claims) == 0 {
		return types.MapNull(types.StringType), nil
	}
	values := make(map[string]string, len(claims))
	for _, claim := range claims {
		values[claim.Key] = claim.Value
	}
	return types.MapValueFrom(ctx, types.StringType, values)
}
