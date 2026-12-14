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
	"github.com/vishenosik/devband-api-gateway/internal/config"
	xerrors "github.com/vishenosik/devband-api-gateway/internal/domain/xerrors"
	"github.com/vishenosik/devband-api-gateway/internal/domain/xerrors/locales"
	"github.com/vishenosik/devband-api-gateway/internal/interface/api/graphql/generated"
	"github.com/vishenosik/devband-api-gateway/internal/interface/api/graphql/resolver"
	"github.com/vishenosik/devband-api-gateway/internal/interface/api/rest"
	"github.com/vishenosik/devband-api-gateway/pkg/i18n"
)

type Server struct {
	gqlHandler  http.Handler
	restHandler http.Handler
	wsHandler   http.Handler
	env         config.Environment
}

type Option func(*Server)

func NewServer(cfg *config.Config, opts ...Option) *Server {
	s := &Server{
		env: cfg.Build.Env,
	}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

func (s *Server) Routes() http.Handler {
	r := chi.NewRouter()
	r.Use(
		middleware.Recoverer,
		middleware.RequestID,
	)

	r.Use(i18n.Middleware)

	// API
	r.Route("/api", func(r chi.Router) {
		r.Handle("/graphql", s.gqlHandler)
		r.Mount("/", s.restHandler)
	})

	if s.env.IsDev() {
		r.Handle("/ui/playground", playground.Handler("GraphQL Playground", "/api/graphql"))
	}

	if s.wsHandler != nil {
		r.Handle("/ws", s.wsHandler)
	}

	return r
}

func WithGraphQLHandler(r *resolver.Resolver) Option {
	return func(s *Server) {
		srv := handler.New(generated.NewExecutableSchema(generated.Config{Resolvers: r}))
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

func WithRestHandler(pushUC interfaces.PushUseCase, telegramUC interfaces.TelegramUseCase, mediaUC interfaces.MediaUseCase) Option {
	return func(s *Server) {
		r := chi.NewRouter()

		r.Route("/service", func(r chi.Router) {
			r.Method(http.MethodGet, "/healthz", rest.HealthCheckHandler())
			r.Method(http.MethodGet, "/build", rest.BuildInfoHandler())
		})

		if pushUC != nil {
			pushHandler := rest.NewPushHandler(pushUC)
			r.Route("/push", func(r chi.Router) {
				r.Method(http.MethodGet, "/vapid-public-key", pushHandler.VAPIDPublicKey())
				r.Method(http.MethodPost, "/subscriptions", pushHandler.Subscribe())
				r.Method(http.MethodDelete, "/subscriptions", pushHandler.Unsubscribe())
			})
		}

		if telegramUC != nil {
			telegramHandler := rest.NewTelegramHandler(telegramUC)
			r.Route("/telegram", func(r chi.Router) {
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
				r.Method(http.MethodPost, "/{kind}", mediaHandler.Upload())
				r.Method(http.MethodGet, "/{kind}/*", mediaHandler.Get())
			})
		}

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
			Message: i18n.TranslateBundle(ctx, locales.GetBundle(), xerrors.ToI18nID(xerrors.ErrInternal)),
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
	return i18n.TranslateBundle(ctx, locales.GetBundle(), xerrors.ToI18nID(err))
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
