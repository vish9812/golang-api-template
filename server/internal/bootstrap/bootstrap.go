package bootstrap

import (
	"chalo/internal/api"
	"chalo/internal/domain/auth"
	"chalo/internal/domain/profile"
	"chalo/internal/infrastructure"
	"chalo/internal/workflows"
	"chalo/pkg/appconfig"
	"context"
)

// InitInfrastructure initializes and returns the infrastructure layer
func InitInfrastructure(ctx context.Context, app *appconfig.App) *infrastructure.Infrastructure {
	return infrastructure.NewInfrastructure(ctx, app)
}

// InitAPI initializes all APIs and returns the main API server
func InitAPI(app *appconfig.App, infra *infrastructure.Infrastructure) *api.API {
	// Init workFlows, commands and queries
	proCmd := profile.NewCommandHandlers(infra.Repository.Profile)
	proCmdRoot := profile.NewCommandsSanitizer(proCmd)
	proQrs := profile.NewQueryHandlers(infra.Repository.Profile)
	proQrsRoot := profile.NewQueriesSanitizer(proQrs)
	authCmd := auth.NewCommandHandlers(infra.Repository.Auth, infra.Auth)
	authCmdRoot := auth.NewCommandsSanitizer(authCmd)
	authQrs := auth.NewQueryHandlers(infra.Repository.Auth, infra.Auth)
	authQrsRoot := auth.NewQueriesSanitizer(authQrs)
	signUpFlow := workflows.NewSignUpFlow(app, authCmdRoot, infra.Repository.Auth, proCmdRoot, infra.Repository.Profile)
	signInFlow := workflows.NewSignInFlow(authCmdRoot, authQrsRoot, proCmdRoot, proQrsRoot)

	// Init API
	apiServer := api.NewAPI(app).InitRoutes(infra)
	apiServer.Auth = api.NewAuthAPI(apiServer, signUpFlow, signInFlow).InitRoutes()
	apiServer.Profile = api.NewProfileAPI(apiServer, proCmdRoot, proQrsRoot).InitRoutes()
	apiServer.System = api.NewSystemAPI(apiServer).InitRoutes()

	return apiServer
}

// InitSignUpFlow initializes and returns the signup workflow
func InitSignUpFlow(app *appconfig.App, infra *infrastructure.Infrastructure) *workflows.SignUpFlow {
	authCmd := auth.NewCommandHandlers(infra.Repository.Auth, infra.Auth)
	authCmdRoot := auth.NewCommandsSanitizer(authCmd)
	proCmd := profile.NewCommandHandlers(infra.Repository.Profile)
	proCmdRoot := profile.NewCommandsSanitizer(proCmd)
	return workflows.NewSignUpFlow(app, authCmdRoot, infra.Repository.Auth, proCmdRoot, infra.Repository.Profile)
}
