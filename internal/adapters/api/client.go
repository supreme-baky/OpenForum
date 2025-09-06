package api

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"math/rand"
	"net/http"
	"sync"
	"time"

	"1337b04rd/internal/domain"
)

const (
	baseURL       = "https://rickandmortyapi.com/api"
	charactersURL = baseURL + "/character"
	maxRetries    = 3
	retryDelay    = time.Second * 2
)

// Response структуры для API Rick and Morty
type CharacterResponse struct {
	Info struct {
		Count int    `json:"count"`
		Pages int    `json:"pages"`
		Next  string `json:"next"`
		Prev  string `json:"prev"`
	} `json:"info"`
	Results []Character `json:"results"`
}

type Character struct {
	ID       int      `json:"id"`
	Name     string   `json:"name"`
	Status   string   `json:"status"`
	Species  string   `json:"species"`
	Type     string   `json:"type"`
	Gender   string   `json:"gender"`
	Origin   Origin   `json:"origin"`
	Location Origin   `json:"location"`
	Image    string   `json:"image"`
	Episode  []string `json:"episode"`
	URL      string   `json:"url"`
	Created  string   `json:"created"`
}

type Origin struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

// RickMortyClient реализует интерфейс domain.AvatarProvider
type RickMortyClient struct {
	Client       *http.Client
	Logger       *slog.Logger
	CharactersMu sync.RWMutex
	Characters   []Character
	LastFetch    time.Time
	CacheTTL     time.Duration
}

// NewRickMortyClient создает новый клиент для Rick and Morty API
func NewRickMortyClient(logger *slog.Logger) *RickMortyClient {
	return &RickMortyClient{
		Client: &http.Client{
			Timeout: 30 * time.Second,
		},
		Logger:   logger,
		CacheTTL: 1 * time.Hour, // Кеш на 1 час
	}
}

// GetRandomIdentity возвращает случайную личность персонажа
func (c *RickMortyClient) GetRandomIdentity(ctx context.Context) (*domain.UserIdentity, error) {
	c.Logger.Info("fetching random identity from Rick and Morty API")
	
	characters, err := c.GetAllCharacters(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get characters: %w", err)
	}

	if len(characters) == 0 {
		return nil, fmt.Errorf("no characters available")
	}

	// Выбираем случайного персонажа
	randomIndex := rand.Intn(len(characters))
	character := characters[randomIndex]

	c.Logger.Info("selected random character",
		slog.Int("id", character.ID),
		slog.String("name", character.Name))

	return &domain.UserIdentity{
		Name:      character.Name,
		AvatarURL: character.Image,
	}, nil
}

// GetUniqueIdentity возвращает уникальную личность, не используемую другими пользователями
func (c *RickMortyClient) GetUniqueIdentity(ctx context.Context, usedAvatars map[string]bool) (*domain.UserIdentity, error) {
	characters, err := c.GetAllCharacters(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get characters: %w", err)
	}

	if len(characters) == 0 {
		return nil, fmt.Errorf("no characters available")
	}

	// Фильтруем неиспользованных персонажей
	var availableCharacters []Character
	for _, char := range characters {
		if !usedAvatars[char.Image] {
			availableCharacters = append(availableCharacters, char)
		}
	}

	// Если все аватары используются, возвращаем случайного
	if len(availableCharacters) == 0 {
		c.Logger.Warn("all avatars are in use, returning random character")
		return c.GetRandomIdentity(ctx)
	}

	// Выбираем случайного из доступных
	randomIndex := rand.Intn(len(availableCharacters))
	character := availableCharacters[randomIndex]

	c.Logger.Info("selected unique character",
		slog.Int("id", character.ID),
		slog.String("name", character.Name),
		slog.Int("available_count", len(availableCharacters)))

	return &domain.UserIdentity{
		Name:      character.Name,
		AvatarURL: character.Image,
	}, nil
}

// GetAllCharacters получает всех персонажей с кешированием
func (c *RickMortyClient) GetAllCharacters(ctx context.Context) ([]Character, error) {
	c.CharactersMu.RLock()
	// Проверяем актуальность кеша
	if len(c.Characters) > 0 && time.Since(c.LastFetch) < c.CacheTTL {
		defer c.CharactersMu.RUnlock()
		return c.Characters, nil
	}
	c.CharactersMu.RUnlock()

	// Обновляем кеш
	c.CharactersMu.Lock()
	defer c.CharactersMu.Unlock()

	// Двойная проверка после получения блокировки
	if len(c.Characters) > 0 && time.Since(c.LastFetch) < c.CacheTTL {
		return c.Characters, nil
	}

	c.Logger.Info("fetching characters from Rick and Morty API")

	characters, err := c.FetchAllCharacters(ctx)
	if err != nil {
		return nil, err
	}

	c.Characters = characters
	c.LastFetch = time.Now()

	c.Logger.Info("characters cache updated",
		slog.Int("count", len(characters)))

	return characters, nil
}

// FetchAllCharacters загружает всех персонажей из API
func (c *RickMortyClient) FetchAllCharacters(ctx context.Context) ([]Character, error) {
	var allCharacters []Character
	currentURL := charactersURL

	for currentURL != "" {
		var resp CharacterResponse

		err := c.MakeRequestWithRetry(ctx, currentURL, &resp)
		if err != nil {
			return nil, fmt.Errorf("failed to fetch characters from %s: %w", currentURL, err)
		}

		allCharacters = append(allCharacters, resp.Results...)
		currentURL = resp.Info.Next

		c.Logger.Debug("fetched page of characters",
			slog.Int("page_count", len(resp.Results)),
			slog.Int("total_count", len(allCharacters)),
			slog.String("next_url", currentURL))

		// Небольшая задержка между запросами
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(100 * time.Millisecond):
		}
	}

	return allCharacters, nil
}

// MakeRequestWithRetry выполняет HTTP запрос с повторными попытками
func (c *RickMortyClient) MakeRequestWithRetry(ctx context.Context, url string, target interface{}) error {
	var lastErr error

	for attempt := 0; attempt < maxRetries; attempt++ {
		if attempt > 0 {
			c.Logger.Warn("retrying request",
				slog.String("url", url),
				slog.Int("attempt", attempt+1))

			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(retryDelay):
			}
		}

		req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
		if err != nil {
			lastErr = fmt.Errorf("failed to create request: %w", err)
			continue
		}

		req.Header.Set("User-Agent", "1337b04rd/1.0")

		resp, err := c.Client.Do(req)
		if err != nil {
			lastErr = fmt.Errorf("failed to execute request: %w", err)
			continue
		}

		if resp.StatusCode != http.StatusOK {
			resp.Body.Close()
			lastErr = fmt.Errorf("unexpected status code: %d", resp.StatusCode)
			continue
		}

		err = json.NewDecoder(resp.Body).Decode(target)
		resp.Body.Close()

		if err != nil {
			lastErr = fmt.Errorf("failed to decode response: %w", err)
			continue
		}

		return nil
	}

	return fmt.Errorf("failed after %d attempts: %w", maxRetries, lastErr)
}

// GetCharacterByID получает персонажа по ID
func (c *RickMortyClient) GetCharacterByID(ctx context.Context, id int) (*Character, error) {
	url := fmt.Sprintf("%s/%d", charactersURL, id)

	var character Character
	err := c.MakeRequestWithRetry(ctx, url, &character)
	if err != nil {
		return nil, fmt.Errorf("failed to get character by ID %d: %w", id, err)
	}

	return &character, nil
}

// GetTotalCharacters возвращает общее количество персонажей
func (c *RickMortyClient) GetTotalCharacters(ctx context.Context) (int, error) {
	var resp CharacterResponse
	err := c.MakeRequestWithRetry(ctx, charactersURL, &resp)
	if err != nil {
		return 0, fmt.Errorf("failed to get total characters count: %w", err)
	}

	return resp.Info.Count, nil
}

// Health проверяет доступность API
func (c *RickMortyClient) Health(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	var resp CharacterResponse
	err := c.MakeRequestWithRetry(ctx, charactersURL+"?page=1", &resp)
	if err != nil {
		return fmt.Errorf("Rick and Morty API health check failed: %w", err)
	}

	return nil
}
