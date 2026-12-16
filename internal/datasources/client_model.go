package datasources

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/pocket-id/terraform-provider-pocketid/internal/client"
)

// clientModel describes an OIDC client, for pocketid_client and for each client of pocketid_clients
type clientModel struct {
	ID                                  types.String                   `tfsdk:"id"`
	Name                                types.String                   `tfsdk:"name"`
	ClientType                          types.String                   `tfsdk:"client_type"`
	CallbackURLs                        types.List                     `tfsdk:"callback_urls"`
	LogoutCallbackURLs                  types.List                     `tfsdk:"logout_callback_urls"`
	IsPublic                            types.Bool                     `tfsdk:"is_public"`
	PkceEnabled                         types.Bool                     `tfsdk:"pkce_enabled"`
	AllowedUserGroups                   types.Set                      `tfsdk:"allowed_user_groups"`
	HasLogo                             types.Bool                     `tfsdk:"has_logo"`
	HasDarkLogo                         types.Bool                     `tfsdk:"has_dark_logo"`
	RequiresReauthentication            types.Bool                     `tfsdk:"requires_reauthentication"`
	RequiresPushedAuthorizationRequests types.Bool                     `tfsdk:"requires_pushed_authorization_requests"`
	LaunchURL                           types.String                   `tfsdk:"launch_url"`
	FederatedIdentities                 []clientFederatedIdentityModel `tfsdk:"federated_identities"`
	Notes                               types.String                   `tfsdk:"notes"`
	BackchannelLogoutURL                types.String                   `tfsdk:"backchannel_logout_url"`
	SkipConsent                         types.Bool                     `tfsdk:"skip_consent"`
	DeviceCodeEnabled                   types.Bool                     `tfsdk:"device_code_enabled"`
	TokenSigningAlg                     types.String                   `tfsdk:"token_signing_alg"`
	AccessTokenDurationMinutes          types.Int64                    `tfsdk:"access_token_duration_minutes"`
	RefreshTokenDurationMinutes         types.Int64                    `tfsdk:"refresh_token_duration_minutes"`
	ClaimMappingPolicyID                types.String                   `tfsdk:"claim_mapping_policy_id"`
	Disabled                            types.Bool                     `tfsdk:"disabled"`
}

type clientFederatedIdentityModel struct {
	Issuer           types.String           `tfsdk:"issuer"`
	Subject          types.String           `tfsdk:"subject"`
	Audience         types.String           `tfsdk:"audience"`
	JWKS             types.String           `tfsdk:"jwks"`
	PublicKeys       []jsontypes.Normalized `tfsdk:"public_keys"`
	ReplayProtection types.Bool             `tfsdk:"replay_protection"`
}

// clientAttributes returns the attributes of an OIDC client, which are all computed
func clientAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"id": schema.StringAttribute{
			Description: "The ID of the OIDC client.",
			Computed:    true,
		},
		"name": schema.StringAttribute{
			Description: "The display name of the OIDC client.",
			Computed:    true,
		},
		"client_type": schema.StringAttribute{
			Description: "How the client was registered: \"standard\" for a client an admin created, or \"cimd\" for a client known by the URL of its Client ID Metadata Document.",
			Computed:    true,
		},
		"callback_urls": schema.ListAttribute{
			Description: "List of allowed callback URLs for the OIDC client.",
			Computed:    true,
			ElementType: types.StringType,
		},
		"logout_callback_urls": schema.ListAttribute{
			Description: "List of allowed logout callback URLs for the OIDC client.",
			Computed:    true,
			ElementType: types.StringType,
		},
		"is_public": schema.BoolAttribute{
			Description: "Whether this is a public client (no client secret).",
			Computed:    true,
		},
		"requires_reauthentication": schema.BoolAttribute{
			Description: "Whether this client requires reauthentication on each authorization.",
			Computed:    true,
		},
		"requires_pushed_authorization_requests": schema.BoolAttribute{
			Description: "Whether this client must send its authorization requests with pushed authorization requests (PAR).",
			Computed:    true,
		},
		"launch_url": schema.StringAttribute{
			Description: "Optional launch URL associated with the client.",
			Computed:    true,
		},
		"federated_identities": schema.ListNestedAttribute{
			Description: "List of federated identities (workload identity federation) allowed to authenticate as this client.",
			Computed:    true,
			NestedObject: schema.NestedAttributeObject{
				Attributes: map[string]schema.Attribute{
					"issuer": schema.StringAttribute{
						Description: "The issuer of the federated identity token.",
						Computed:    true,
					},
					"subject": schema.StringAttribute{
						Description: "The expected subject of the federated identity token.",
						Computed:    true,
					},
					"audience": schema.StringAttribute{
						Description: "The expected audience of the federated identity token.",
						Computed:    true,
					},
					"jwks": schema.StringAttribute{
						Description: "URL of the JWKS used to validate the federated identity token.",
						Computed:    true,
					},
					"public_keys": schema.ListAttribute{
						Description: "Public keys used to validate the federated identity token, each a JSON Web Key (JWK).",
						Computed:    true,
						ElementType: jsontypes.NormalizedType{},
					},
					"replay_protection": schema.BoolAttribute{
						Description: "Whether a federated identity token can be used only once.",
						Computed:    true,
					},
				},
			},
		},
		"pkce_enabled": schema.BoolAttribute{
			Description: "Whether PKCE is enabled for this client.",
			Computed:    true,
		},
		"allowed_user_groups": schema.SetAttribute{
			Description: "Set of user group IDs that are allowed to use this client.",
			Computed:    true,
			ElementType: types.StringType,
		},
		"has_logo": schema.BoolAttribute{
			Description: "Whether the client has a logo configured.",
			Computed:    true,
		},
		"has_dark_logo": schema.BoolAttribute{
			Description: "Whether the client has a dark-mode logo configured.",
			Computed:    true,
		},
		"notes": schema.StringAttribute{
			Description: "Notes about the client, which only admins see.",
			Computed:    true,
		},
		"backchannel_logout_url": schema.StringAttribute{
			Description: "URL Pocket ID sends a logout token to when a user loses access to the client.",
			Computed:    true,
		},
		"skip_consent": schema.BoolAttribute{
			Description: "Whether users sign in to this client without being asked for their consent.",
			Computed:    true,
		},
		"device_code_enabled": schema.BoolAttribute{
			Description: "Whether this client may use the device authorization grant.",
			Computed:    true,
		},
		"token_signing_alg": schema.StringAttribute{
			Description: "Algorithm that signs the tokens this client receives, empty when it follows the algorithm of the instance's default key.",
			Computed:    true,
		},
		"access_token_duration_minutes": schema.Int64Attribute{
			Description: "Lifetime of the access tokens issued to this client, in minutes.",
			Computed:    true,
		},
		"refresh_token_duration_minutes": schema.Int64Attribute{
			Description: "Lifetime of the refresh tokens issued to this client, in minutes.",
			Computed:    true,
		},
		"claim_mapping_policy_id": schema.StringAttribute{
			Description: "ID of the claim mapping policy of this client, empty when it follows the default policy.",
			Computed:    true,
		},
		"disabled": schema.BoolAttribute{
			Description: "Whether the client is disabled.",
			Computed:    true,
		},
	}
}

// newClientModel maps an OIDC client Pocket ID returned to the model
func newClientModel(ctx context.Context, c *client.OIDCClient) (clientModel, diag.Diagnostics) {
	var diags diag.Diagnostics
	model := clientModel{
		ID:                                  types.StringValue(c.ID),
		Name:                                types.StringValue(c.Name),
		ClientType:                          types.StringValue(c.ClientType),
		IsPublic:                            types.BoolValue(c.IsPublic),
		PkceEnabled:                         types.BoolValue(c.PkceEnabled),
		HasLogo:                             types.BoolValue(c.HasLogo),
		HasDarkLogo:                         types.BoolValue(c.HasDarkLogo),
		RequiresReauthentication:            types.BoolValue(c.RequiresReauthentication),
		RequiresPushedAuthorizationRequests: types.BoolValue(c.RequiresPushedAuthorizationRequests),
		LaunchURL:                           types.StringNull(),
		LogoutCallbackURLs:                  types.ListNull(types.StringType),
		AllowedUserGroups:                   types.SetNull(types.StringType),
		Notes:                               types.StringValue(c.Notes),
		BackchannelLogoutURL:                types.StringValue(c.BackchannelLogoutURL),
		SkipConsent:                         types.BoolValue(c.SkipConsent),
		DeviceCodeEnabled:                   types.BoolValue(c.DeviceCodeEnabled),
		TokenSigningAlg:                     types.StringValue(c.TokenSigningAlg),
		AccessTokenDurationMinutes:          types.Int64Value(c.AccessTokenDurationMinutes),
		RefreshTokenDurationMinutes:         types.Int64Value(c.RefreshTokenDurationMinutes),
		ClaimMappingPolicyID:                types.StringValue(c.ClaimMappingPolicyID),
		Disabled:                            types.BoolValue(c.Disabled),
	}

	// Leave the optional values null when Pocket ID has none, as the resource does
	if c.LaunchURL != "" {
		model.LaunchURL = types.StringValue(c.LaunchURL)
	}
	var d diag.Diagnostics
	model.CallbackURLs, d = types.ListValueFrom(ctx, types.StringType, c.CallbackURLs)
	diags.Append(d...)
	if len(c.LogoutCallbackURLs) > 0 {
		model.LogoutCallbackURLs, d = types.ListValueFrom(ctx, types.StringType, c.LogoutCallbackURLs)
		diags.Append(d...)
	}
	if len(c.AllowedUserGroups) > 0 {
		groupIDs := make([]string, 0, len(c.AllowedUserGroups))
		for _, group := range c.AllowedUserGroups {
			groupIDs = append(groupIDs, group.ID)
		}
		model.AllowedUserGroups, d = types.SetValueFrom(ctx, types.StringType, groupIDs)
		diags.Append(d...)
	}

	// Map the federated identities, whose optional values are empty strings in the API
	for _, identity := range c.Credentials.FederatedIdentities {
		var publicKeys []jsontypes.Normalized
		for _, key := range identity.PublicKeys {
			publicKeys = append(publicKeys, jsontypes.NewNormalizedValue(string(key)))
		}
		model.FederatedIdentities = append(model.FederatedIdentities, clientFederatedIdentityModel{
			Issuer:           types.StringValue(identity.Issuer),
			Subject:          stringOrNull(identity.Subject),
			Audience:         stringOrNull(identity.Audience),
			JWKS:             stringOrNull(identity.JWKS),
			PublicKeys:       publicKeys,
			ReplayProtection: types.BoolValue(identity.ReplayProtection),
		})
	}

	return model, diags
}

func stringOrNull(value string) types.String {
	if value == "" {
		return types.StringNull()
	}
	return types.StringValue(value)
}
