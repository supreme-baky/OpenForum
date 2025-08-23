HTTP Handlers: Primary adapters for HTTP requests and responses.
├── handler.go       # Главный обработчик, регистрирует роуты.
├── post_handlers.go # Обработчики для /catalog, /post/{id}.
├── middleware.go    # Middleware для проверки сессий (cookies).
└── server.go        # Код для запуска и graceful shutdown сервера.