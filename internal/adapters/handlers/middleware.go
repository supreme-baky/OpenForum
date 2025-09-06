package handlers

import (
	"1337b04rd/config"
	"1337b04rd/internal/domain"
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log/slog"
	"net/http"
	"time"
)

// ContextKey тип для ключей контекста
type ContextKey string

const (
	SessionContextKey ContextKey = "session"
	UserContextKey    ContextKey = "user"
)

// SessionMiddleware middleware для управления сессиями
type SessionMiddleware struct {
	sessionRepo    domain.SessionRepository
	avatarProvider domain.AvatarProvider
	config         *config.SessionConfig
	logger         *slog.Logger
}

// NewSessionMiddleware создает новый middleware для сессий
func NewSessionMiddleware(
	sessionRepo domain.SessionRepository,
	avatarProvider domain.AvatarProvider,
	config *config.SessionConfig,
	logger *slog.Logger,
) *SessionMiddleware {
	return &SessionMiddleware{
		sessionRepo:    sessionRepo,
		avatarProvider: avatarProvider,
		config:         config,
		logger:         logger,
	}
}

// Middleware обрабатывает сессии пользователей
func (m *SessionMiddleware) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		// Получаем токен сессии из cookie
		cookie, err := r.Cookie(m.config.CookieName)
		var session *domain.Session

		if err != nil || cookie.Value == "" {
			// Создаем новую сессию
			session, err = m.createNewSession(ctx)
			if err != nil {
				m.logger.Error("failed to create new session", "error", err)
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
				return
			}

			// Устанавливаем cookie
			m.SetSessionCookie(w, session.Token)
			m.logger.Info("created new session", "token", session.Token[:8]+"...")
		} else {
			// Ищем существующую сессию
			session, err = m.sessionRepo.FindByToken(ctx, cookie.Value)
			if err != nil || session == nil || time.Now().After(session.ExpiresAt) {
				// Сессия не найдена или истекла - создаем новую
				session, err = m.createNewSession(ctx)
				if err != nil {
					m.logger.Error("failed to create new session after expired", "error", err)
					http.Error(w, "Internal Server Error", http.StatusInternalServerError)
					return
				}

				m.SetSessionCookie(w, session.Token)
				m.logger.Info("created new session after expiry", "token", session.Token[:8]+"...")
			}
		}

		// Добавляем сессию в контекст
		ctx = context.WithValue(ctx, SessionContextKey, session)
		ctx = context.WithValue(ctx, UserContextKey, &domain.UserIdentity{
			Name:      GetDisplayName(session),
			AvatarURL: session.UserAvatar,
		})

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// createNewSession создает новую сессию пользователя
func (m *SessionMiddleware) createNewSession(ctx context.Context) (*domain.Session, error) {
	// Генерируем токен сессии
	token, err := GenerateSessionToken()
	if err != nil {
		return nil, fmt.Errorf("failed to generate session token: %w", err)
	}

	// Получаем случайную личность из Rick and Morty API
	identity, err := m.avatarProvider.GetRandomIdentity(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get random identity: %w", err)
	}

	// Создаем сессию
	session := &domain.Session{
		Token:      token,
		UserName:   identity.Name,
		UserAvatar: identity.AvatarURL,
		CustomName: "", // Пользователь может изменить имя позже
		CreatedAt:  time.Now(),
		ExpiresAt:  time.Now().Add(time.Duration(m.config.MaxAge) * time.Second),
	}

	// Сохраняем в базе данных
	if err := m.sessionRepo.Save(ctx, session); err != nil {
		return nil, fmt.Errorf("failed to save session: %w", err)
	}

	return session, nil
}

// SetSessionCookie устанавливает cookie сессии
func (m *SessionMiddleware) SetSessionCookie(w http.ResponseWriter, token string) {
	cookie := &http.Cookie{
		Name:     m.config.CookieName,
		Value:    token,
		MaxAge:   m.config.MaxAge,
		Secure:   m.config.Secure,
		HttpOnly: m.config.HTTPOnly,
		SameSite: http.SameSiteLaxMode,
		Path:     "/",
	}

	http.SetCookie(w, cookie)
}

// GenerateSessionToken генерирует случайный токен сессии
func GenerateSessionToken() (string, error) {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}

// GetDisplayName возвращает отображаемое имя пользователя
func GetDisplayName(session *domain.Session) string {
	if session.CustomName != "" {
		return session.CustomName
	}
	return session.UserName
}

// LoggingMiddleware middleware для логирования запросов
func LoggingMiddleware(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()

			// Создаем wrapper для ResponseWriter чтобы захватить status code
			wrapped := &ResponseWriter{ResponseWriter: w, StatusCode: http.StatusOK}

			next.ServeHTTP(wrapped, r)

			duration := time.Since(start)

			logger.Info("http request",
				slog.String("method", r.Method),
				slog.String("path", r.URL.Path),
				slog.String("remote_addr", r.RemoteAddr),
				slog.String("user_agent", r.UserAgent()),
				slog.Int("status_code", wrapped.StatusCode),
				slog.Duration("duration", duration))
		})
	}
}

// ResponseWriter wrapper для захвата status code
type ResponseWriter struct {
	http.ResponseWriter
	StatusCode int
}

func (rw *ResponseWriter) WriteHeader(code int) {
	rw.StatusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

// RecoveryMiddleware middleware для обработки паник
func RecoveryMiddleware(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if err := recover(); err != nil {
					logger.Error("panic recovered",
						slog.String("method", r.Method),
						slog.String("path", r.URL.Path),
						slog.Any("panic", err))

					http.Error(w, "Internal Server Error", http.StatusInternalServerError)
				}
			}()

			next.ServeHTTP(w, r)
		})
	}
}

// GetSessionFromContext извлекает сессию из контекста
func GetSessionFromContext(ctx context.Context) (*domain.Session, bool) {
	session, ok := ctx.Value(SessionContextKey).(*domain.Session)
	return session, ok
}

// GetUserFromContext извлекает пользователя из контекста
func GetUserFromContext(ctx context.Context) (*domain.UserIdentity, bool) {
	user, ok := ctx.Value(UserContextKey).(*domain.UserIdentity)
	return user, ok
}
