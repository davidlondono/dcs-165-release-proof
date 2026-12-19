package generated

import (
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/davidlondono/dcs-165-release-proof/internal/appmodules/base"
	"github.com/davidlondono/dcs-165-release-proof/internal/bootstrap"
	"github.com/davidlondono/dcs-165-release-proof/internal/httpapi"
	"github.com/davidlondono/dcs-165-release-proof/internal/i18n"
	"github.com/davidlondono/dcs-165-release-proof/internal/identity"
	identityusecases "github.com/davidlondono/dcs-165-release-proof/internal/identity/usecases"
	appmail "github.com/davidlondono/dcs-165-release-proof/internal/platform/mail"
	"github.com/davidlondono/dcs-165-release-proof/internal/realtime"
	"github.com/davidlondono/dcs-165-release-proof/internal/uiapi"
	"github.com/davidlondono/dcs-165-release-proof/internal/usecases"
	"github.com/davidlondono/dcs-165-release-proof/internal/platform/database"
	"github.com/davidlondono/dcs-165-release-proof/internal/appmodules/core"
	coremigrations "github.com/davidlondono/dcs-165-release-proof/internal/appmodules/core/migrations"
	"github.com/davidlondono/dcs-165-release-proof/internal/managementinput"
	domainlistviews "github.com/davidlondono/dcs-165-release-proof/internal/listviews"
	domainscheduling "github.com/davidlondono/dcs-165-release-proof/internal/scheduling"
	domainwebhooks "github.com/davidlondono/dcs-165-release-proof/internal/webhooks"

)

func Compose(baseServices *base.Services) error {
	coreServices, err := core.Compose(baseServices)
	if err != nil {
		return err
	}
	coreServices.Portability.AddSource(coreServices.Scheduling)




	useCaseRegistry := usecases.NewRegistry()
	for _, declaration := range identity.PermissionDeclarations() {
		if err := useCaseRegistry.DeclarePermission(declaration); err != nil {
			return fmt.Errorf("declare permission %q: %w", declaration.Permission, err)
		}
	}
	groups := []struct {
		name string
		load func() ([]*usecases.Descriptor, error)
	}{
		{"currency assistant use cases", coreServices.Currency.AssistantUseCases},
		{"scheduling use cases", coreServices.Scheduling.UseCases},
		{"identity use cases", func() ([]*usecases.Descriptor, error) {
			return identityusecases.UseCases(baseServices.Identity)
		}},
		{"account use cases", func() ([]*usecases.Descriptor, error) {
			return identityusecases.AccountUseCases(baseServices.Identity)
		}},
		{"invitation token use cases", func() ([]*usecases.Descriptor, error) {
			return identityusecases.InvitationTokenUseCases(baseServices.Identity)
		}},
		{"workspace email use cases", coreServices.Mailer.UseCases},
		{"list view use cases", func() ([]*usecases.Descriptor, error) {
			return coreServices.ListViews.UseCases(coreServices.ListPreferences, nil)
		}},
		{"webhook use cases", coreServices.Webhooks.UseCases},
		{"workspace lifecycle use cases", func() ([]*usecases.Descriptor, error) {
			return managementinput.WorkspaceLifecycleUseCases(baseServices.Identity)
		}},
		{"managed workspace use cases", func() ([]*usecases.Descriptor, error) {
			return managementinput.ManagedWorkspaceUseCases(baseServices.Identity)
		}},
		{"managed connection use cases", func() ([]*usecases.Descriptor, error) {
			return managementinput.ManagedConnectionUseCases(coreServices.Mailer)
		}},
		{"portability use cases", coreServices.Portability.UseCases},
	}
	registered := make(map[string][]*usecases.Descriptor, len(groups))
	for _, group := range groups {
		descriptors, err := group.load()
		if err != nil {
			return err
		}
		registered[group.name] = descriptors
		for _, descriptor := range descriptors {
			if err := useCaseRegistry.Register(descriptor); err != nil {
				return err
			}
		}
	}
	batchGroups := []struct {
		name    string
		parents []*usecases.Descriptor
		load    func([]*usecases.Descriptor) ([]*usecases.Descriptor, error)
	}{
		{"scheduling batch use cases", registered["scheduling use cases"], domainscheduling.BatchUseCases},
		{"identity batch use cases", registered["identity use cases"], identityusecases.BatchUseCases},
		{"management batch use cases", append(append(append([]*usecases.Descriptor(nil), registered["workspace lifecycle use cases"]...), registered["managed workspace use cases"]...), registered["managed connection use cases"]...), managementinput.BatchUseCases},
		{"webhook batch use cases", registered["webhook use cases"], domainwebhooks.BatchUseCases},
		{"list view batch use cases", registered["list view use cases"], domainlistviews.BatchUseCases},
	}
	for _, group := range batchGroups {
		descriptors, err := group.load(group.parents)
		if err != nil {
			return err
		}
		for _, descriptor := range descriptors {
			if err := useCaseRegistry.Register(descriptor); err != nil {
				return err
			}
		}
	}
	baseServices.Identity.SetPermissionCatalog(useCaseRegistry.RoleCatalog())
	exposure, err := usecases.LoadExposureFromEnv(os.LookupEnv)
	if err != nil {
		return err
	}
	idempotencyStore, err := usecases.NewSQLIdempotencyStore(baseServices.DB, baseServices.Config.Database.Driver, nil)
	if err != nil {
		return err
	}
	auditSink, err := usecases.NewSQLAuditSink(baseServices.DB, baseServices.Config.Database.Driver, nil)
	if err != nil {
		return err
	}
	useCaseKernel, err := usecases.NewKernel(useCaseRegistry, baseServices.Identity,
		usecases.WithExposure(exposure),
		usecases.WithIdempotencyStore(idempotencyStore, 24*time.Hour),
		usecases.WithAuditSink(auditSink),
	)
	if err != nil {
		return err
	}
	if err := httpapi.MountUseCaseAPIRoutes(baseServices.Router, useCaseRegistry, useCaseKernel, exposure); err != nil {
		return err
	}
	catalog, err := i18n.New()
	if err != nil {
		return err
	}
	streams := realtime.New(baseServices.Identity, baseServices.Config.HTTP)
	if err := baseServices.Router.Handle("/notifications/events", http.HandlerFunc(streams.Notifications)); err != nil {
		return err
	}

	opts := []uiapi.Option{
		uiapi.WithUseCaseExposure(func(id string) bool {
			descriptor, ok := useCaseRegistry.Get(id)
			return ok && exposure.Allows(useCaseRegistry, descriptor, usecases.SurfacePrivateUI)
		}),
		uiapi.WithRealtime(streams.Notifications, nil),
		uiapi.WithSetupToken(baseServices.Config.Bootstrap.SetupToken),
		uiapi.WithOIDC(baseServices.OIDC),
		uiapi.WithPasswordResetDelivery(baseServices.Mailer, catalog, baseServices.Config.PublicURL),
		uiapi.WithPresetInvitationDelivery(baseServices.Mailer, catalog, baseServices.Config.PublicURL, appmail.Enabled(baseServices.Mailer)),
		uiapi.WithInvitationDelivery(baseServices.Mailer, catalog, baseServices.Config.PublicURL),
		uiapi.WithManagedConnections(coreServices.Mailer),
		uiapi.WithWebhooks(coreServices.Webhooks),
		uiapi.WithWorkspaceEmail(coreServices.Mailer),
		uiapi.WithWorkspaceExport(coreServices.Portability),

		uiapi.WithProvisioningPublicURL(baseServices.Config.PublicURL),
		uiapi.WithCurrencySettings(coreServices.Currency),
		uiapi.WithListViews(coreServices.ListViews, coreServices.ListPreferences),
		uiapi.WithRoleDetail(baseServices.Identity),
	}
	handler := uiapi.New(baseServices.Identity, baseServices.Config.PrivateUIServiceCredential, baseServices.Config.PublicURL, opts...)
	uiMux := http.NewServeMux()
	uiMux.Handle("/_internal/ui/v1/", handler)
	if err := base.MountUseCasePrivateUIRoutes(baseServices, useCaseRegistry, useCaseKernel, exposure, uiMux); err != nil {
		return err
	}
	if err := baseServices.Router.Handle("/_internal/ui/v1/", uiMux); err != nil {
		return err
	}
	return nil
}

func Migrations() []database.MigrationSource {
	return []database.MigrationSource{
		coremigrations.Migrations(),

	}
}

func Plan() bootstrap.Plan {
	return bootstrap.Plan{
		Migrations: Migrations(),
		Compose: func(baseServices *base.Services) error {
			return Compose(baseServices)
		},
	}
}
