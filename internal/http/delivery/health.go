package delivery

import (
	"html/template"
	"time"

	appContext "github.com/canonflow/backend-starter/internal/app/context"
	"github.com/canonflow/backend-starter/internal/config"
	"github.com/canonflow/backend-starter/lang"
	"github.com/gofiber/fiber/v3"
)

var startTime = time.Now()

type pageData struct {
	Title   string
	Status  string
	Healthy bool
	Time    string
	Uptime  string
	Lang    string
}

type HealthRoute struct {
	App fiber.Router
}

func NewHealtRoute(app fiber.Router) *HealthRoute {
	return &HealthRoute{
		App: app,
	}
}

var tmpl = template.Must(template.New("health").Parse(`
<!DOCTYPE html>
<html>
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>{{.Title}}</title>
  <style>
    :root {
      --bg: #f4f5f7;
      --card: #ffffff;
      --text: #0f172a;
      --muted: #64748b;
      --border: #e2e8f0;
      --tile: #f8fafc;
      --ok: #16a34a;
      --ok-soft: #dcfce7;
      --fail: #dc2626;
      --fail-soft: #fee2e2;
    }
    @media (prefers-color-scheme: dark) {
      :root {
        --bg: #0b0f17;
        --card: #121826;
        --text: #e5e7eb;
        --muted: #94a3b8;
        --border: #1f2937;
        --tile: #0f1522;
        --ok-soft: rgba(22, 163, 74, .15);
        --fail-soft: rgba(220, 38, 38, .15);
      }
    }

    * { box-sizing: border-box; }

    body {
      margin: 0;
      min-height: 100vh;
      display: grid;
      place-items: center;
      padding: 1.5rem;
      font-family: ui-sans-serif, system-ui, -apple-system, "Segoe UI", sans-serif;
      background:
        radial-gradient(60rem 30rem at 50% -10%, var(--ok-soft), transparent 60%),
        var(--bg);
      color: var(--text);
    }

    .card {
      width: 100%;
      max-width: 440px;
      background: var(--card);
      border: 1px solid var(--border);
      border-radius: 20px;
      padding: 1.75rem;
      box-shadow: 0 10px 30px rgba(0, 0, 0, .06);
    }

    .header {
      display: flex;
      align-items: center;
      justify-content: space-between;
      gap: 1rem;
    }

    h1 {
      margin: 0;
      font-size: 1.1rem;
      font-weight: 600;
      letter-spacing: -.01em;
    }

    .lang {
      font-size: .7rem;
      font-weight: 600;
      letter-spacing: .08em;
      text-transform: uppercase;
      color: var(--muted);
      border: 1px solid var(--border);
      border-radius: 6px;
      padding: .2rem .5rem;
    }

    .status {
      margin: 1.5rem 0;
      display: flex;
      align-items: center;
      gap: .9rem;
      padding: 1rem 1.1rem;
      border-radius: 14px;
    }
    .status.ok   { background: var(--ok-soft);   color: var(--ok); }
    .status.fail { background: var(--fail-soft); color: var(--fail); }

    .dot {
      position: relative;
      width: 12px;
      height: 12px;
      border-radius: 50%;
      background: currentColor;
      flex: none;
    }
    .dot::after {
      content: "";
      position: absolute;
      inset: 0;
      border-radius: 50%;
      background: currentColor;
      animation: pulse 2s ease-out infinite;
    }
    @keyframes pulse {
      0%   { transform: scale(1);   opacity: .6; }
      100% { transform: scale(2.8); opacity: 0; }
    }
    @media (prefers-reduced-motion: reduce) {
      .dot::after { animation: none; }
    }

    .status strong {
      font-size: 1.35rem;
      letter-spacing: .02em;
    }

    .grid {
      display: grid;
      grid-template-columns: 1fr 1fr;
      gap: .75rem;
    }

    .tile {
      background: var(--tile);
      border: 1px solid var(--border);
      border-radius: 12px;
      padding: .85rem 1rem;
    }
    .tile.wide { grid-column: span 2; }

    .label {
      font-size: .7rem;
      font-weight: 500;
      letter-spacing: .06em;
      text-transform: uppercase;
      color: var(--muted);
    }
    .value {
      margin-top: .3rem;
      font-size: 1rem;
      font-weight: 600;
      font-variant-numeric: tabular-nums;
    }

    @media (max-width: 380px) {
      .grid { grid-template-columns: 1fr; }
      .tile.wide { grid-column: auto; }
    }
  </style>
</head>
<body>
  <main class="card">
    <div class="header">
      <h1>{{.Title}}</h1>
      <span class="lang">{{.Lang}}</span>
    </div>

    <div class="status {{if .Healthy}}ok{{else}}fail{{end}}">
      <span class="dot"></span>
      <strong>{{.Status}}</strong>
    </div>

    <div class="grid">
      <div class="tile">
        <div class="label">Uptime</div>
        <div class="value">{{.Uptime}}</div>
      </div>
      <div class="tile">
        <div class="label">Status</div>
        <div class="value">{{if .Healthy}}Operational{{else}}Degraded{{end}}</div>
      </div>
      <div class="tile wide">
        <div class="label">Server time</div>
        <div class="value">{{.Time}}</div>
      </div>
    </div>
  </main>
</body>
</html>
`))

func (r *HealthRoute) Setup() {
	r.App.Get("/health", func(c fiber.Ctx) error {
		trans := appContext.TranslatorFromContext(c.Context())
		healthy := true
		status := "UP"
		code := fiber.StatusOK
		data := pageData{
			Title: trans.Get("welcome.title", lang.Replace{
				"app_name": config.Get[string](config.AppName),
			}),
			Lang:    trans.CurrentLocale(),
			Status:  status,
			Healthy: healthy,
			Time:    time.Now().Format(time.RFC1123),
			Uptime:  time.Since(startTime).Round(time.Second).String(),
		}

		// JSON for monitoring tools, HTML for browsers
		if c.Accepts(fiber.MIMETextHTML, fiber.MIMEApplicationJSON) == fiber.MIMEApplicationJSON {
			return c.Status(code).JSON(data)
		}

		c.Status(code)
		c.Type("html", "utf-8")
		return tmpl.Execute(c, data)
	})
}
