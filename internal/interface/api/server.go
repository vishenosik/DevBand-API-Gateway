package graphql

import (
	"context"
	"errors"
	"net/http"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/extension"
	"github.com/99designs/gqlgen/graphql/handler/lru"
	"github.com/99designs/gqlgen/graphql/handler/transport"
	"github.com/99designs/gqlgen/graphql/playground"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/vektah/gqlparser/v2/ast"
	"github.com/vektah/gqlparser/v2/gqlerror"

	"github.com/vishenosik/devband-api-gateway/internal/app/interfaces"
	svc_middleware "github.com/vishenosik/devband-api-gateway/internal/app/services/middleware"
	"github.com/vishenosik/devband-api-gateway/internal/config"
	"github.com/vishenosik/devband-api-gateway/internal/domain/rbac"
	"github.com/vishenosik/devband-api-gateway/internal/domain/repositories"
	xerrors "github.com/vishenosik/devband-api-gateway/internal/domain/xerrors"
	"github.com/vishenosik/devband-api-gateway/internal/domain/xerrors/locales"
	"github.com/vishenosik/devband-api-gateway/internal/interface/api/graphql/generated"
	"github.com/vishenosik/devband-api-gateway/internal/interface/api/graphql/resolver"
	"github.com/vishenosik/devband-api-gateway/internal/interface/api/rest"
	"github.com/vishenosik/devband-api-gateway/pkg/i18n"
)

type Server struct {
	gqlHandler     http.Handler
	restHandler    http.Handler
	wsHandler      http.Handler
	env            config.Environment
	auth           config.AuthConfig
	authMiddleware func(http.Handler) http.Handler
}

type Option func(*Server)

func NewServer(cfg *config.Config, tokenVerifier repositories.TokenVerifier, opts ...Option) *Server {
	s := &Server{
		env:            cfg.Build.Env,
		auth:           cfg.Auth,
		authMiddleware: svc_middleware.Auth(tokenVerifier),
	}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

// NewHealthHandler serves liveness routes that must listen before the rest of the
// app (and the database) is ready.
func NewHealthHandler(cfg *config.Config, healthUC interfaces.HealthUseCase) http.Handler {
	r := chi.NewRouter()
	r.Use(
		middleware.Recoverer,
		middleware.RequestID,
		i18n.Middleware,
	)
	r.Route("/api/service", func(r chi.Router) {
		r.Method(http.MethodGet, "/healthz", rest.HealthCheckHandler(healthUC))
		r.Method(http.MethodGet, "/build", rest.BuildInfoHandler())
		r.Method(http.MethodGet, "/keycloak", rest.KeycloakHandler(cfg.Auth))
		r.Method(http.MethodGet, "/auth", rest.AuthHandler(cfg.Auth))
	})
	return r
}

func (s *Server) Routes() http.Handler {
	r := chi.NewRouter()
	r.Use(
		middleware.Recoverer,
		middleware.RequestID,
		i18n.Middleware,
		s.authMiddleware,
	)

	// API
	r.Route("/api", func(r chi.Router) {
		if s.gqlHandler != nil {
			r.With(svc_middleware.RequireAuth).Handle("/graphql", s.gqlHandler)
		}
		if s.restHandler != nil {
			r.Mount("/", s.restHandler)
		}
	})

	if s.env.IsDev() {
		r.Handle("/ui/playground", playground.Handler("GraphQL Playground", "/api/graphql"))
	}

	if s.wsHandler != nil {
		r.With(
			svc_middleware.RequireAuth,
			svc_middleware.RequireAnyPermission(
				rbac.PermissionServicesView,
				rbac.PermissionWikiView,
			),
		).Handle("/ws", s.wsHandler)
	}

	return r
}

func WithGraphQLHandler(r *resolver.Resolver) Option {
	return func(s *Server) {
		srv := handler.New(generated.NewExecutableSchema(generated.Config{
			Resolvers: r,
			Directives: generated.DirectiveRoot{
				Require: resolver.Require,
			},
		}))
		srv.AddTransport(transport.Options{})
		srv.AddTransport(transport.GET{})
		srv.AddTransport(transport.POST{})
		srv.SetQueryCache(lru.New[*ast.QueryDocument](1000))
		srv.Use(extension.FixedComplexityLimit(300))

		if s.env.IsDev() {
			srv.Use(extension.Introspection{})
		}

		srv.SetErrorPresenter(presentGraphQLError)

		s.gqlHandler = srv
	}
}

func WithRestHandler(
	healthUC interfaces.HealthUseCase,
	pushUC interfaces.PushUseCase,
	telegramUC interfaces.TelegramUseCase,
	mediaUC interfaces.MediaUseCase,
	brandingUC interfaces.BrandingUseCase,
) Option {
	return func(s *Server) {
		r := chi.NewRouter()

		r.Route("/service", func(r chi.Router) {
			r.Method(http.MethodGet, "/healthz", rest.HealthCheckHandler(healthUC))
			r.Method(http.MethodGet, "/build", rest.BuildInfoHandler())
			r.Method(http.MethodGet, "/keycloak", rest.KeycloakHandler(s.auth))
			r.Method(http.MethodGet, "/auth", rest.AuthHandler(s.auth))

			if brandingUC != nil {
				brandingHandler := rest.NewBrandingHandler(brandingUC)
				r.Method(http.MethodGet, "/branding", brandingHandler.Get())
				r.Method(http.MethodGet, "/branding/logo", brandingHandler.GetLogo())
				r.Method(http.MethodGet, "/branding/logo-dark", brandingHandler.GetLogoDark())
				r.Method(http.MethodGet, "/branding/favicon", brandingHandler.GetFavicon())
			}
		})

		r.Group(func(r chi.Router) {
			r.Method(http.MethodGet, "/me", rest.MeHandler())

			if pushUC != nil {
				pushHandler := rest.NewPushHandler(pushUC)
				r.Route("/push", func(r chi.Router) {
					r.Use(svc_middleware.RequireAuth)
					r.Method(http.MethodGet, "/vapid-public-key", pushHandler.VAPIDPublicKey())
					r.Method(http.MethodPost, "/subscriptions", pushHandler.Subscribe())
					r.Method(http.MethodDelete, "/subscriptions", pushHandler.Unsubscribe())
				})
			}

			if telegramUC != nil {
				telegramHandler := rest.NewTelegramHandler(telegramUC)
				r.Route("/telegram", func(r chi.Router) {
					r.Use(svc_middleware.RequireAuth)
					r.Use(svc_middleware.RequirePermissions(rbac.PermissionTelegramSettings))
					r.Method(http.MethodGet, "/bot", telegramHandler.GetBot())
					r.Method(http.MethodPost, "/bot/validate", telegramHandler.ValidateBot())
					r.Method(http.MethodGet, "/chats", telegramHandler.ListChats())
					r.Method(http.MethodPatch, "/chats/{id}", telegramHandler.SetChatEnabled())
					r.Method(http.MethodDelete, "/chats/{id}", telegramHandler.DeleteChat())
					r.Method(http.MethodGet, "/templates", telegramHandler.ListTemplates())
					r.Method(http.MethodGet, "/templates/{purpose}", telegramHandler.GetTemplate())
					r.Method(http.MethodPut, "/templates/{purpose}", telegramHandler.UpsertTemplate())
					r.Method(http.MethodPost, "/templates/{purpose}/preview", telegramHandler.PreviewTemplate())
				})
			}

			if mediaUC != nil {
				mediaHandler := rest.NewMediaHandler(mediaUC)
				r.Route("/media", func(r chi.Router) {
					r.Use(svc_middleware.RequireAuth)
					r.With(svc_middleware.RequirePermissions(rbac.PermissionWikiEdit)).
						Method(http.MethodPost, "/{kind}", mediaHandler.Upload())
					r.With(svc_middleware.RequirePermissions(rbac.PermissionWikiView)).
						Method(http.MethodGet, "/{kind}/*", mediaHandler.Get())
				})
			}

			if brandingUC != nil {
				brandingHandler := rest.NewBrandingHandler(brandingUC)
				r.Route("/branding", func(r chi.Router) {
					r.Use(svc_middleware.RequireAuth)
					r.Use(svc_middleware.RequirePermissions(rbac.PermissionBrandingSettings))
					r.Method(http.MethodPost, "/", brandingHandler.Update())
					r.Method(http.MethodPut, "/logo", brandingHandler.UploadLogo())
					r.Method(http.MethodDelete, "/logo", brandingHandler.ClearLogo())
					r.Method(http.MethodPut, "/logo-dark", brandingHandler.UploadLogoDark())
					r.Method(http.MethodDelete, "/logo-dark", brandingHandler.ClearLogoDark())
				})
			}
		})

		s.restHandler = r
	}
}

func WithWebSocketHandler(h http.Handler) Option {
	return func(s *Server) {
		s.wsHandler = h
	}
}

func presentGraphQLError(ctx context.Context, err error) *gqlerror.Error {
	if err == nil {
		return &gqlerror.Error{
			Message: i18n.Translate(ctx, locales.GetBundle(), xerrors.ToI18nID(xerrors.ErrInternal)),
			Extensions: map[string]any{
				"code": xerrors.ToGQLCode(xerrors.ErrInternal),
			},
		}
	}

	gqlErr, ok := errors.AsType[*gqlerror.Error](err)
	if !ok {
		gqlErr = gqlerror.Wrap(err)
	}

	if keepGraphQLClientError(gqlErr) {
		return gqlErr
	}

	presented := presentableError(gqlErr)
	gqlErr.Message = localizePresentedError(ctx, presented)
	if gqlErr.Extensions == nil {
		gqlErr.Extensions = map[string]any{}
	}
	gqlErr.Extensions["code"] = xerrors.ToGQLCode(presented)
	return gqlErr
}

func presentableError(gqlErr *gqlerror.Error) error {
	if gqlErr != nil && gqlErr.Err != nil {
		return gqlErr.Err
	}
	return gqlErr
}

func localizePresentedError(ctx context.Context, err error) string {
	localizable, ok := errors.AsType[*xerrors.LocalizableError](err)
	if ok {
		return xerrors.Localize(ctx, localizable)
	}
	return i18n.Translate(ctx, locales.GetBundle(), xerrors.ToI18nID(err))
}

func keepGraphQLClientError(err *gqlerror.Error) bool {
	if err == nil {
		return false
	}
	if err.Rule != "" {
		return true
	}
	return len(err.Locations) > 0 && len(err.Path) == 0
}
