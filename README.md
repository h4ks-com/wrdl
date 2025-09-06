# WRDL - Vocabulary Memorization Tool

A comprehensive, self-hostable vocabulary memorization application with a modern web interface and a beautiful terminal user interface. Built with Go, React, and designed for language learners who want to build and manage their vocabulary effectively.

## Features

### 🌐 Web Application
- **Modern React Frontend** with Vite and TypeScript
- **Responsive Design** that works on desktop and mobile
- **Multi-language Support** - manage vocabulary in multiple languages
- **Smart Search** with search count tracking
- **Example Sentences** and **Translations**
- **User Authentication** with JWT tokens
- **API Token Generation** for CLI access

### 🖥️ Terminal User Interface (TUI)
- **Beautiful CLI** built with Bubbletea and Charm libraries
- **Interactive Navigation** with vim-like keybindings
- **Full Feature Parity** with web interface
- **Offline-First Design** once authenticated
- **Cross-Platform** binary distribution

### 🔧 API & Backend
- **RESTful API** built with Go and HUMA v2
- **SQLite Database** with GORM ORM
- **OpenAPI/Swagger Documentation** auto-generated
- **JWT and API Token Authentication**
- **CORS Support** for web integration

### 🚀 DevOps & Deployment
- **Docker Compose** setup for easy deployment
- **Multi-stage Docker builds** for optimized containers
- **Pre-commit Hooks** for code quality and client generation
- **GitHub Actions** CI/CD with automated testing and releases
- **Cross-platform Binary Releases**

## Architecture

```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   React Web     │    │   CLI TUI       │    │   Mobile App    │
│   Frontend      │    │   (Bubbletea)   │    │   (Future)      │
└─────────────────┘    └─────────────────┘    └─────────────────┘
         │                       │                       │
         └───────────────────────┼───────────────────────┘
                                 │
         ┌─────────────────────────────────────────────────────┐
         │              WRDL REST API                          │
         │              (Go + HUMA)                            │
         └─────────────────────────────────────────────────────┘
                                 │
         ┌─────────────────────────────────────────────────────┐
         │              SQLite Database                        │
         │              (GORM ORM)                             │
         └─────────────────────────────────────────────────────┘
```

## Quick Start

### Using Docker Compose (Recommended)

1. **Clone the repository**
   ```bash
   git clone https://github.com/matheus/wrdl.git
   cd wrdl
   ```

2. **Start the services**
   ```bash
   docker compose up -d
   ```

3. **Access the application**
   - Web UI: http://localhost:3000
   - API Documentation: http://localhost:8080/docs
   - OpenAPI Spec: http://localhost:8080/openapi.json

### Installing the CLI

#### Using the install script (Linux/macOS)
```bash
curl -sSL https://raw.githubusercontent.com/matheus/wrdl/main/scripts/install-cli.sh | bash
```

#### Manual installation
```bash
go install github.com/matheus/wrdl/cli@latest
```

#### Using pre-built binaries
Download from the [releases page](https://github.com/matheus/wrdl/releases) and add to your PATH.

## CLI Usage

### Authentication

#### Using API Token (Recommended)
1. Generate an API token in the web interface (Settings → Generate API Token)
2. Set the environment variable:
   ```bash
   export WRDL_API_TOKEN="your-api-token-here"
   ```

#### Using Interactive Login
```bash
wrdl
# Follow the login prompts
```

### Configuration
```bash
# Set custom API URL
export WRDL_API_URL="https://your-wrdl-instance.com"

# Or use command line flags
wrdl --api-url="https://your-wrdl-instance.com" --api-token="your-token"
```

### CLI Features
- **Interactive Navigation** - Use arrow keys or vim-like keys (j/k)
- **Multi-language Management** - Switch between languages seamlessly
- **Word Management** - Add, edit, search, and delete words
- **Rich Details** - View examples, translations, and usage statistics
- **Search Functionality** - Find words quickly with full-text search

## API Documentation

The API is fully documented with OpenAPI/Swagger. Once the server is running, visit:
- Interactive Documentation: `http://localhost:8080/docs`
- OpenAPI JSON: `http://localhost:8080/openapi.json`

### Authentication Methods

1. **JWT Tokens** (Web frontend)
   ```
   Authorization: Bearer <jwt-token>
   ```

2. **API Tokens** (CLI and integrations)
   ```
   Authorization: Token <api-token>
   ```

## Development

### Prerequisites
- Go 1.21+
- Node.js 18+
- pnpm (preferred) or npm
- Docker and Docker Compose (optional)

### Local Development Setup

1. **Backend Development**
   ```bash
   # Start the API server
   go run cmd/api/main.go

   # Run tests
   go test ./...

   # Generate OpenAPI spec
   go run scripts/extract-openapi.go > openapi.json
   ```

2. **Frontend Development**
   ```bash
   cd frontend
   pnpm install
   pnpm run dev
   ```

3. **CLI Development**
   ```bash
   cd cli
   go run main.go
   ```

### Pre-commit Hooks

```bash
# Install pre-commit
pip install pre-commit

# Install hooks
pre-commit install

# Run manually
pre-commit run --all-files
```

## Database Schema

### Core Entities

- **Users** - User accounts with authentication
- **Languages** - Language configurations per user
- **Words** - Vocabulary entries with definitions
- **Examples** - Example sentences for words
- **Translations** - Word translations to other languages

### Relationships

```
User (1) ──── (N) Language (1) ──── (N) Word (1) ──── (N) Example
                                        │
                                        └── (N) Translation
```

## Environment Variables

### API Server
- `DB_PATH` - SQLite database file path (default: `./data/wrdl.db`)
- `JWT_SECRET` - Secret for JWT token signing
- `PORT` - Server port (default: `8080`)
- `CORS_ORIGINS` - Allowed CORS origins

### Frontend
- `VITE_API_URL` - API server URL (default: `http://localhost:8080`)

### CLI
- `WRDL_API_URL` - API server URL (default: `http://localhost:8080`)
- `WRDL_API_TOKEN` - API token for authentication

## Deployment

### Docker Compose (Production)

1. **Create production compose file**
   ```yaml
   # compose.prod.yml
   version: '3.8'
   services:
     api:
       image: your-registry/wrdl-api:latest
       environment:
         - JWT_SECRET=your-production-secret
         - DB_PATH=/app/data/wrdl.db
       volumes:
         - wrdl_data:/app/data
       restart: unless-stopped

     frontend:
       image: your-registry/wrdl-frontend:latest
       environment:
         - VITE_API_URL=https://api.yourdomain.com
       restart: unless-stopped
   ```

2. **Deploy with reverse proxy**
   ```bash
   docker compose -f compose.prod.yml up -d
   ```

### Manual Deployment

1. **Build binaries**
   ```bash
   # API
   go build -o wrdl-api cmd/api/main.go

   # CLI
   cd cli && go build -o wrdl main.go

   # Frontend
   cd frontend && pnpm build
   ```

2. **Deploy to your infrastructure**

## Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Make your changes
4. Run tests (`go test ./...`)
5. Run pre-commit hooks (`pre-commit run --all-files`)
6. Commit your changes (`git commit -m 'Add amazing feature'`)
7. Push to the branch (`git push origin feature/amazing-feature`)
8. Open a Pull Request

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## Roadmap

- [ ] **Mobile Applications** (React Native or Flutter)
- [ ] **Spaced Repetition System** for better memorization
- [ ] **Audio Pronunciation** support
- [ ] **Import/Export** functionality (Anki, CSV, etc.)
- [ ] **Collaborative Learning** features
- [ ] **Statistics Dashboard** with learning progress
- [ ] **Plugin System** for extensibility
- [ ] **Multiple Database Backends** (PostgreSQL, MySQL)

## Support

- 📧 **Issues**: [GitHub Issues](https://github.com/matheus/wrdl/issues)
- 📖 **Documentation**: [Wiki](https://github.com/matheus/wrdl/wiki)
- 💬 **Discussions**: [GitHub Discussions](https://github.com/matheus/wrdl/discussions)

---

**Happy Learning!** 🎓📚
