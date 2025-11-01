# 📤 Temporary File Sharing Service

A modern, secure, and user-friendly temporary file sharing web application built with Go and TypeScript. Upload files and get shareable links that expire after 2 hours - no registration required!

![License](https://img.shields.io/badge/license-MIT-blue.svg)
![Go Version](https://img.shields.io/badge/go-1.23-blue.svg)
![TypeScript Version](https://img.shields.io/badge/typescript-5.0-blue.svg)
![Node Version](https://img.shields.io/badge/node-18+-green.svg)

## ✨ Features

### Core Features
- ✅ **No Registration Required** - Upload and share files instantly
- ✅ **Drag & Drop Support** - Intuitive file upload interface
- ✅ **Temporary Share Links** - 2-hour validity for all shared files
- ✅ **Zero Setup Database** - SQLite out of the box (no PostgreSQL needed)
- ✅ **Automatic Cleanup** - Expired files are automatically deleted every 30 minutes
- ✅ **File Preview** - Preview images and PDFs before downloading
- ✅ **QR Code Generation** - Generate QR codes for easy mobile sharing
- ✅ **Countdown Timer** - Real-time countdown showing link expiration time
- ✅ **Progress Bar** - Visual upload progress with percentage indicator
- ✅ **Toast Notifications** - User-friendly success/error notifications
- ✅ **Clipboard API** - One-click link copying
- ✅ **Responsive Design** - Works seamlessly on desktop, tablet, and mobile

### Security Features
- ✅ **Rate Limiting** - IP-based rate limiting (60 requests/minute)
- ✅ **Security Headers** - CSP, X-Frame-Options, X-Content-Type-Options, Referrer-Policy
- ✅ **CORS Configuration** - Configurable CORS policies
- ✅ **File Validation**:
  - File size limit (100MB)
  - MIME type validation
  - Magic number verification (executable detection)
  - Extension blacklist (.exe, .bat, .sh, etc.)
- ✅ **Request Logging** - All requests are logged for monitoring

### Modern UI/UX
- ✅ **Glassmorphism Design** - Modern frosted glass effect UI
- ✅ **Gradient Backgrounds** - Animated mesh gradients
- ✅ **Micro-interactions** - Smooth hover effects and animations
- ✅ **Dark Theme Optimized** - Beautiful dark theme by default
- ✅ **Loading States** - Elegant loading spinners and skeletons
- ✅ **Error Handling** - User-friendly error messages
- ✅ **Accessibility** - WCAG 2.1 AA compliant

## 🚀 Tech Stack

### Backend
- **Language**: [Go 1.23](https://go.dev/) - High-performance, compiled language
- **Web Framework**: [Chi Router](https://github.com/go-chi/chi) - Lightweight, fast HTTP router
- **Database**: [SQLite](https://www.sqlite.org/) via [modernc.org/sqlite](https://modernc.org/sqlite) - Zero-configuration database
- **UUID Generation**: [google/uuid](https://github.com/google/uuid) - Secure token generation
- **Rate Limiting**: [golang.org/x/time](https://pkg.go.dev/golang.org/x/time) - Token bucket algorithm
- **CORS**: [go-chi/cors](https://github.com/go-chi/cors) - CORS middleware

### Frontend
- **Language**: [TypeScript 5.0](https://www.typescriptlang.org/) - Type-safe JavaScript
- **Build Tool**: [Vite 5.0](https://vitejs.dev/) - Fast development and optimized production builds
- **Styling**: 
  - [Tailwind CSS 3.4](https://tailwindcss.com/) - Utility-first CSS framework
  - Custom CSS with Glassmorphism and modern animations
- **Code Quality**:
  - [Prettier 3.6](https://prettier.io/) - Code formatting
  - TypeScript strict mode - Full type safety
- **QR Code**: [qrcode-generator](https://github.com/kazuhikoarase/qrcode-generator) - QR code generation

### Architecture
- **Design Pattern**: Clean Architecture with separation of concerns
  - Handlers (HTTP layer)
  - Services (Business logic)
  - Repository (Data access layer)
  - Models (Data structures)
  - Middleware (Cross-cutting concerns)

## 📋 Prerequisites

- **Go 1.21+** ([Download](https://go.dev/dl/))
- **Node.js 18+** ([Download](https://nodejs.org/))
- **npm** or **yarn** package manager

**Note**: PostgreSQL is NOT required! The application uses SQLite, which requires zero configuration.

## 🛠️ Installation

### 1. Clone the Repository

```bash
git clone https://github.com/your-username/file-sharing-service.git
cd file-sharing-service
```

### 2. Backend Setup

```bash
cd backend
go mod tidy
```

### 3. Frontend Setup

```bash
cd frontend
npm install
```

## 🚀 Running the Application

### Development Mode

**Terminal 1 - Backend:**
```bash
cd backend
go run cmd/api/main_simple.go
```

The backend will start on `http://localhost:8080`

**Terminal 2 - Frontend:**
```bash
cd frontend
npm run dev
```

The frontend will start on `http://localhost:3000`

### Production Build

**Build Frontend:**
```bash
cd frontend
npm run build
```

The production build will be in the `frontend/dist` directory.

**Run Backend (Production):**
```bash
cd backend
go build -o server cmd/api/main_simple.go
./server
```

## 📁 Project Structure

```
file-sharing-service/
├── backend/                    # Go Backend
│   ├── cmd/
│   │   └── api/
│   │       └── main_simple.go  # Application entry point
│   ├── internal/
│   │   ├── config/             # Configuration management
│   │   ├── handlers/           # HTTP request handlers
│   │   │   ├── file_handler_simple.go
│   │   └── helpers.go
│   │   ├── middleware/         # HTTP middleware
│   │   │   ├── cors.go         # CORS configuration
│   │   │   ├── rate_limit_chi.go  # Rate limiting
│   │   │   └── security.go     # Security headers
│   │   ├── models/             # Data models
│   │   │   └── file_simple.go
│   │   ├── repository/         # Data access layer
│   │   │   ├── database.go     # Database connection
│   │   │   └── file_repository_simple.go
│   │   ├── services/           # Business logic
│   │   │   └── file_service_simple.go
│   │   └── utils/              # Utility functions
│   ├── migrations/             # Database migrations
│   │   └── 001_initial_schema_sqlite.sql
│   ├── uploads/                # Uploaded files directory
│   ├── data/                   # SQLite database files
│   ├── go.mod                   # Go module dependencies
│   └── go.sum                   # Go dependency checksums
│
└── frontend/                    # TypeScript Frontend
    ├── src/
    │   ├── api/
    │   │   └── client.ts        # API client for backend communication
    │   ├── components/          # UI components
    │   │   ├── DownloadPage.ts  # Download page component
    │   │   ├── FileUploader.ts  # File upload component
    │   │   └── ImagePreview.ts  # Image preview component
    │   ├── services/            # Frontend services
    │   ├── types/               # TypeScript type definitions
    │   │   └── index.ts
    │   ├── utils/               # Utility functions
    │   │   ├── countdown.ts     # Countdown timer logic
    │   │   ├── formatters.ts    # Data formatting utilities
    │   │   ├── qrcode.ts        # QR code generation
    │   │   └── toast.ts         # Toast notification manager
    │   ├── styles/
    │   │   └── main.css        # Main stylesheet with Tailwind
    │   └── main.ts              # Application entry point
    ├── index.html               # HTML template
    ├── package.json             # Node.js dependencies
    ├── tsconfig.json            # TypeScript configuration
    ├── vite.config.ts           # Vite build configuration
    └── tailwind.config.js       # Tailwind CSS configuration
```

## 🔌 API Endpoints

### Upload File
**POST** `/api/upload`

Upload a file and get a shareable link.

**Request:**
- Content-Type: `multipart/form-data`
- Body: `file` (file to upload)

**Response (201 Created):**
```json
{
  "success": true,
  "data": {
    "id": "a4a0885a38bd47dc",
    "downloadUrl": "http://localhost:3000/d/a4a0885a38bd47dc",
    "expiresAt": "2024-01-01T14:00:00Z",
    "filename": "document.pdf",
    "size": 1024000
  }
}
```

### Get File Info
**GET** `/api/download/{token}`

Get file information for the download page.

**Response (200 OK):**
```json
{
  "success": true,
  "data": {
    "filename": "document.pdf",
    "size": 1024000,
    "mimeType": "application/pdf",
    "expiresAt": "2024-01-01T14:00:00Z"
  }
}
```

**Error Responses:**
- `404 Not Found` - File not found
- `410 Gone` - Link expired

### Download File
**GET** `/api/file/{token}`

Download the actual file.

**Query Parameters:**
- `preview=true` - Display file in browser (for images/PDFs) instead of downloading

**Response:**
- Content-Type: Based on file MIME type
- Content-Disposition: `attachment; filename="..."` or `inline; filename="..."`
- File binary stream

### Health Check
**GET** `/health`

Health check endpoint.

**Response (200 OK):**
```json
{
  "status": "ok"
}
```

## 🔒 Security Features

### Rate Limiting
- **Algorithm**: Token bucket
- **Limit**: 60 requests per minute per IP
- **Purpose**: Prevent abuse and DDoS attacks

### Security Headers
The application sets the following security headers:
- `Content-Security-Policy` - Prevents XSS attacks
- `X-Frame-Options: DENY` - Prevents clickjacking
- `X-Content-Type-Options: nosniff` - Prevents MIME type sniffing
- `Referrer-Policy` - Controls referrer information

### File Validation
- **Size Limit**: 100MB maximum
- **MIME Type Validation**: Ensures file type matches extension
- **Magic Number Verification**: Detects executable files even if renamed
- **Extension Blacklist**: Blocks dangerous file types (.exe, .bat, .sh, etc.)

### Automatic Cleanup
- Expired files are automatically deleted every 30 minutes
- Prevents disk space issues
- Ensures privacy compliance

## 🎨 Frontend Features

### Modern UI Components

**Upload Zone:**
- Glassmorphism design with backdrop blur
- Drag & drop support with visual feedback
- Hover effects and animations
- File type and size validation

**Progress Indicator:**
- Real-time upload progress
- Percentage display
- Shimmer animation effect
- Cancel button support

**Success State:**
- Shareable link display
- QR code generation
- Copy to clipboard functionality
- Countdown timer for link expiration

**Download Page:**
- File preview (images and PDFs)
- Responsive image display
- Download button with progress
- "Back to Upload" navigation button

### Design System

**Colors:**
- Primary: Indigo (#6366f1)
- Secondary: Purple (#8b5cf6)
- Success: Emerald (#10b981)
- Error: Red (#ef4444)
- Gradient accents for modern look

**Typography:**
- Font Family: Poppins (Google Fonts)
- Font Weights: 300, 400, 500, 600, 700, 800, 900
- Responsive font sizes

**Animations:**
- Fade-in animations
- Hover effects with transform
- Loading spinners
- Toast notifications with slide-in effect

## ⚙️ Configuration

### Backend Environment Variables

```bash
PORT=8080                                    # Server port
DATABASE_PATH=./data/files.db                # SQLite database path
UPLOAD_PATH=./uploads                        # Upload directory
MAX_FILE_SIZE=104857600                      # Max file size in bytes (100MB)
ALLOWED_MIME_TYPES=*                         # Comma-separated MIME types (* for all)
RATE_LIMIT_PER_MINUTE=60                     # Rate limit requests per minute
DEFAULT_EXPIRY_HOURS=2                       # Link expiration in hours
SERVER_HOST=http://localhost:8080            # Server host URL
FRONTEND_HOST=http://localhost:3000          # Frontend host URL
```

### Frontend Configuration

The frontend uses Vite configuration (`vite.config.ts`):
- Development server port: `3000`
- API proxy: `/api` → `http://localhost:8080`
- Build output: `dist/`

## 📦 Dependencies

### Backend Dependencies
```go
github.com/go-chi/chi/v5        // HTTP router
github.com/go-chi/cors          // CORS middleware
github.com/google/uuid          // UUID generation
golang.org/x/time               // Rate limiting
modernc.org/sqlite              // SQLite driver
```

### Frontend Dependencies
```json
{
  "dependencies": {
  "qrcode-generator": "^1.5.2"    // QR code generation
},
"devDependencies": {
  "@types/node": "^20.10.5",           // Node.js types
  "autoprefixer": "^10.4.16",          // CSS autoprefixer
  "postcss": "^8.4.32",                // CSS processor
  "prettier": "^3.6.2",                // Code formatter
  "tailwindcss": "^3.4.0",             // CSS framework
  "typescript": "^5.0.0",               // TypeScript compiler
  "vite": "^5.0.0"                     // Build tool
}
}
```

## 🧪 Development

### Code Formatting

```bash
# Format frontend code
cd frontend
npm run format

# Check formatting
npm run format:check
```

### Building for Production

```bash
# Build frontend
cd frontend
npm run build

# Build backend
cd backend
go build -o server cmd/api/main_simple.go
```

### Running Tests

```bash
# Backend tests (if implemented)
cd backend
go test ./...

# Frontend tests (if implemented)
cd frontend
npm test
```

## 📝 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 🤝 Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## 📧 Support

For issues, questions, or contributions, please open an issue on the GitHub repository.

## 🙏 Acknowledgments

- Built with [Go](https://go.dev/) and [TypeScript](https://www.typescriptlang.org/)
- UI inspired by modern design trends (Glassmorphism, Neumorphism)
- Icons and design elements from modern web applications

---

Made with ❤️ using Go and TypeScript
# file-transfer
