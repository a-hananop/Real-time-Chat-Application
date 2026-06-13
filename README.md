# Pulse - Real-Time Chat Application

Pulse is a modern, fast, and feature-rich real-time chat application built with a **Go** backend and a pure **Vanilla JS/HTML/CSS** frontend. It leverages WebSockets for instant, bi-directional communication, providing a seamless chatting experience without the need for complex frontend frameworks.

## ✨ Features

- **Real-Time Messaging:** Powered by `gorilla/websocket` for instant message delivery.
- **Channels:** Switch between multiple channels (e.g., `#general`, `#random`, `#announcements`) instantly.
- **Rich Media & Attachments:** Send and preview images natively within the chat stream (up to 4MB). Other file types are available for direct download.
- **Emoji Reactions:** Express yourself with a built-in emoji picker for messages and quick toolbar access.
- **Markdown Support:** Format your text with **bold** (`**text**`), _italic_ (`_text_`), and inline `code` (`` `text` ``).
- **User Mentions:** Tag other users in your messages with `@username`.
- **Light & Dark Mode:** Beautifully designed themes that respect your system preferences or can be toggled manually.
- **Fully Responsive:** Carefully crafted mobile experience with slide-over navigation panels, overlays, and touch-friendly controls.
- **Online Presence:** Real-time online member count and active user lists.

## 🚀 Getting Started

### Prerequisites
- [Go](https://go.dev/dl/) 1.18 or higher installed on your machine.

### Installation & Running

1. **Clone the repository** (if applicable) or navigate to the project directory.
2. **Install dependencies:**
   The project requires the Gorilla WebSocket package. Run:
   ```bash
   go get github.com/gorilla/websocket
   ```
3. **Start the server:**
   ```bash
   go run main.go connection.go hub.go
   ```
4. **Open the application:**
   Navigate to [http://localhost:8080](http://localhost:8080) in your web browser.

### Usage
- **Login:** Enter a username on the welcome screen.
- **Chat:** Select a channel from the left sidebar and start typing.
- **Attach Files:** Click the paperclip icon to upload images or files.
- **React:** Hover over any message and click the React (😊) button to add an emoji reaction.
- **Toggle Sidebars:** On mobile, use the hamburger menu to navigate channels and the top-right button to view online members.

## 🛠️ Tech Stack

- **Backend:** Go (Golang)
- **WebSockets:** [Gorilla WebSocket](https://github.com/gorilla/websocket)
- **Frontend:** HTML5, CSS3 (Custom Design System), Vanilla JavaScript
- **Icons:** Inline minimal SVG icons

## 📂 Project Structure

```text
├── main.go          # Entry point and HTTP server configuration
├── hub.go           # Core chat logic, connection state, and channel broadcasting
├── connection.go    # WebSocket upgrader, read/write pumps, and payload handling
└── static/
    └── index.html   # Entire frontend (UI layout, CSS styling, and client-side JS)
```

## 📝 License

This project was built as an educational/portfolio piece. Feel free to fork, modify, and use it as a learning resource or foundation for your own Go WebSocket projects.
