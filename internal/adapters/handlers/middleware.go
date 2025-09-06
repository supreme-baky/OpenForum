package handlers

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"1337b04rd/config"
	"1337b04rd/internal/domain"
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
		var session *domain.Session

		// Получаем токен сессии из cookie
		cookie, err := r.Cookie(m.config.CookieName)

		if err == nil && cookie.Value != "" {
			// Ищем существующую сессию
			session, err = m.sessionRepo.FindByToken(ctx, cookie.Value)
			if err != nil {
				m.logger.Warn("failed to find session by token", "error", err)
				session = nil // Reset session if lookup failed
			}

			// Проверяем, что сессия не истекла
			if session != nil && time.Now().After(session.ExpiresAt) {
				m.logger.Info("session expired, will create new one")
				session = nil // Сессия истекла
			}
		}

		// Если сессии нет или она истекла - создаем новую
		if session == nil {
			m.logger.Info("creating new session")
			session, err = m.createNewSession(ctx)
			if err != nil {
				m.logger.Error("failed to create new session", "error", err)
				// Создаем временную сессию, чтобы не прерывать запрос
				session = &domain.Session{
					Token:      "temp-" + GenerateTempToken(),
					UserName:   "Anonymous",
					UserAvatar: "/static/default-avatar.png",
					CreatedAt:  time.Now(),
					ExpiresAt:  time.Now().Add(time.Hour * 24 * 7),
				}
			} else {
				// Устанавливаем cookie для новой сессии
				m.SetSessionCookie(w, session.Token)
				m.logger.Info("new session created", "token", session.Token[:8]+"...", "user", session.UserName)
			}
		} else {
			// Обновляем время истечения существующей сессии
			session.ExpiresAt = time.Now().Add(time.Duration(m.config.MaxAge) * time.Second)
			if err := m.sessionRepo.Save(ctx, session); err != nil {
				m.logger.Warn("failed to update session expiry", "error", err)
			}
			m.logger.Debug("existing session found", "token", session.Token[:8]+"...", "user", session.UserName)
		}

		// Убедимся что у сессии есть все необходимые поля
		if session.UserAvatar == "" {
			session.UserAvatar = "/static/default-avatar.png"
		}
		if session.UserName == "" {
			session.UserName = "Anonymous"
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

	// Пытаемся получить Rick & Morty персонажа
	var identity *domain.UserIdentity

	// Проверяем здоровье API сначала
	if err := m.avatarProvider.Health(ctx); err != nil {
		m.logger.Warn("Rick & Morty API is not available", "error", err)
		identity = &domain.UserIdentity{
			Name:      "Anonymous User",
			AvatarURL: "/static/default-avatar.png",
		}
	} else {
		// Получаем список уже используемых аватаров
		usedAvatars, err := m.sessionRepo.GetUsedAvatars(ctx)
		if err != nil {
			m.logger.Warn("failed to get used avatars, will try random identity", "error", err)
			usedAvatars = make(map[string]bool) // пустая карта
		}

		// Получаем случайную личность из Rick and Morty API
		identity, err = m.avatarProvider.GetUniqueIdentity(ctx, usedAvatars)
		if err != nil {
			m.logger.Warn("failed to get unique identity, trying random", "error", err)
			// Пробуем случайного
			identity, err = m.avatarProvider.GetRandomIdentity(ctx)
			if err != nil {
				m.logger.Error("failed to get random identity, using fallback", "error", err)
				// Fallback к дефолтному
				identity = &domain.UserIdentity{
					Name:      "Anonymous User",
					AvatarURL: "/static/default-avatar.png",
				}
			}
		}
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
		return nil, fmt.Errorf("failed to save session to database: %w", err)
	}

	m.logger.Info("session created successfully",
		"token", session.Token[:8]+"...",
		"username", session.UserName,
		"avatar", session.UserAvatar)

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
	m.logger.Debug("session cookie set", "name", cookie.Name, "max_age", cookie.MaxAge)
}

// GenerateSessionToken генерирует случайный токен сессии
func GenerateSessionToken() (string, error) {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}

// generateTempToken генерирует простой временный токен
func GenerateTempToken() string {
	return fmt.Sprintf("%d", time.Now().UnixNano())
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
