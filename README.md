# 🐊 Gator CLI

Gator is a command-line RSS feed reader built in Go. It allows users to:

- Register and log in as users
- Add and follow RSS feeds
- Aggregate posts in the background
- Browse recent posts from followed feeds
- Unfollow feeds
- Reset the database (for development/testing)

---

## 🚀 Requirements

To run Gator, you’ll need the following installed:

- **[Go](https://go.dev/doc/install)** (v1.18 or later recommended)
- **[PostgreSQL](https://www.postgresql.org/download/)** (running locally)

---

## 🛠 Installation

To install the `gator` CLI globally on your machine:

```bash
go install github.com/TrollsonSpeaks/gator@latest

## ⚙️ Configuration

Gator uses a configuration file to remember the current user and database connection info.

After registering or logging in for the first time, this config file will be created automatically at:

Here’s an example of what it looks like:

```json
{
  "current_user": "your_username",
  "db_url": "postgres://localhost:5432/gator?sslmode=disable"
}

---

### ✅ USAGE IN DEVELOPMENT

```markdown
## 💻 Development Usage

You can run the program using:

```bash
go run .

To build the binary manually:

go build -o gator

---

### ✅ PRODUCTION USAGE

```markdown
## 📦 Production Usage

Once you’re done with development, install or build:

```bash
go install github.com/TrollsonSpeaks/gator@latest

---

### ✅ COMMON COMMANDS

```markdown
## 📚 Available Commands

| Command                          | Description                                      |
|----------------------------------|--------------------------------------------------|
| `register <username>`           | Create a new user                                |
| `login <username>`              | Log in as a user                                 |
| `whoami`                        | Show the current logged-in user                  |
| `addfeed <name> <url>`          | Add and follow a new RSS feed                    |
| `follow <url>`                  | Follow an existing feed                          |
| `unfollow <url>`                | Unfollow a feed                                  |
| `following`                     | List feeds the user is following                 |
| `feeds`                         | List all feeds in the database                   |
| `browse [limit]`                | Browse recent posts from followed feeds          |
| `agg <duration>`                | Start feed aggregation (e.g., `agg 10s`)         |
| `reset`                         | Wipe all users and data (for development only)   |

## 🧪 Example Usage

```bash
gator register trollson
gator login trollson
gator addfeed "Boot.dev Blog" https://blog.boot.dev/index.xml
gator follow https://news.ycombinator.com/rss
gator following
gator agg 10s
gator browse 5
gator unfollow https://news.ycombinator.com/rss
gator reset

---

### ✅ SAMPLE RSS FEEDS

```markdown
## 📝 Testing Feeds

Here are some example RSS feeds to try out:

- [Boot.dev Blog](https://blog.boot.dev/index.xml)  
- [Hacker News](https://news.ycombinator.com/rss)  
- [Wagslane.dev](https://www.wagslane.dev/index.xml)

## 📂 Repository

Project GitHub URL:  
[https://github.com/TrollsonSpeaks/gator](https://github.com/TrollsonSpeaks/gator)

## 🧼 Resetting the Database

For testing and development, you can wipe everything using:

```bash
gator reset
