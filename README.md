# goFlix - Self-Hosted Media Server

goFlix is a self-hosted media server written in Go.

## Development setup

Use Go 1.21 or later and PostgreSQL 14 or later. Set `DATABASE_URL` to the connection string for an existing database. The server runs migrations at startup. Set `JWT_SECRET` to a random secret before starting the server. Install FFmpeg and ffprobe for media files.

```sh
cd backend
go run ./cmd/server
```

The API listens on [localhost:8080](http://localhost:8080/api/health) by default.

To run the Next.js web app, open a second terminal at the repository root and use Node.js 20.

```sh
cd frontend
npm ci
npm run dev
```

Open [the login page](http://localhost:3000/login) to create the first administrator account or sign in.

## Docker Compose

Set `JWT_SECRET` in a local `.env` file. Run `docker-compose up --build` from the repository root to start PostgreSQL, the Go server and the web app together.

See the [setup guide](docs/SETUP.md) for configuration and `make help` for the available commands.

## Libraries

Open **Settings → Libraries** to add folders. In Docker, the server sees the local `media` directory at `/media`.

Configure a TMDB key in the metadata settings to look up film details and artwork.

Library scans and metadata refreshes run in the background. Follow their progress in the web app.

The home page shows recent additions for each library. The video player remembers where you stopped.

TV libraries group episodes by series and season. Configure a TVDB key to look up series metadata. Open a series and select a season to play an episode.

## Contributing

We would greatly appreciate all help to make this project something really cool! 🚀

This is an open-source project in early development, and we welcome contributions of all kinds:

- **Bug Reports**: Found an issue? Please open an issue with details
- **Feature Requests**: Have ideas for improvements? We'd love to hear them
- **Code Contributions**: Pull requests are welcome! Check out the codebase and pick an area to improve
- **Documentation**: Help us improve docs, add examples, or translate content
- **Testing**: Help us test features and report bugs
- **Feedback**: Share your thoughts and experiences using goFlix

Every contribution, no matter how small, helps make goFlix better. Together, we can build a fast, clean, and powerful alternative to existing media server solutions.

Thank you for your interest and support! 🙏

## License

MIT License

