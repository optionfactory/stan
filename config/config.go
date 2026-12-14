package config

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"
)

const DefaultModel = "claude-opus-5-5"

type Config struct {
	Brief           string   `toml:"brief"`
	Reports         string   `toml:"reports"`
	Model           string   `toml:"model"`
	AnthropicAPIKey string   `toml:"anthropic_api_key"`
	Publish         *Publish `toml:"publish"`
}

// Publish is nil when the configuration has no [publish] section: the reports are then
// archived, not published.
type Publish struct {
	// URL is the base address of the walt server that serves the site.
	URL   string `toml:"url"`
	Token string `toml:"token"`
}

// Load reads the TOML file at path and rejects unknown keys, so that a typo
// does not silently fall back to a default. It refuses a file every user of the
// machine can read: it holds the API key and the publish token.
//
// Relative brief and reports paths resolve against the directory of the
// configuration file, not the working directory: the same file then works
// from a shell, a systemd unit or a container.
func Load(path string) (Config, error) {
	info, err := os.Stat(path)
	if err != nil {
		return Config{}, fmt.Errorf("configurazione %s non leggibile: %w", path, err)
	}
	if info.Mode().Perm()&0o004 != 0 {
		return Config{}, fmt.Errorf("configurazione %s leggibile da tutti gli utenti della macchina (permessi %o): contiene la chiave API, toglile la lettura per gli altri, ad esempio con chmod 640", path, info.Mode().Perm())
	}
	var c Config
	md, err := toml.DecodeFile(path, &c)
	if err != nil {
		return Config{}, fmt.Errorf("configurazione %s non leggibile: %w", path, err)
	}
	var problems []error
	for _, key := range md.Undecoded() {
		problems = append(problems, fmt.Errorf("chiave sconosciuta %q", key.String()))
	}
	if c.Brief == "" {
		problems = append(problems, errors.New(`manca "brief", il percorso del file brief`))
	}
	if c.Reports == "" {
		problems = append(problems, errors.New(`manca "reports", la cartella dove archiviare i report`))
	}
	if c.AnthropicAPIKey == "" {
		problems = append(problems, errors.New(`manca "anthropic_api_key", la chiave per l'API di Claude`))
	}
	if c.Publish != nil {
		problems = append(problems, c.Publish.validate()...)
	}
	if len(problems) > 0 {
		return Config{}, fmt.Errorf("configurazione %s non valida:\n%w", path, errors.Join(problems...))
	}
	if c.Model == "" {
		c.Model = DefaultModel
	}
	dir := filepath.Dir(path)
	if !filepath.IsAbs(c.Brief) {
		c.Brief = filepath.Join(dir, c.Brief)
	}
	if !filepath.IsAbs(c.Reports) {
		c.Reports = filepath.Join(dir, c.Reports)
	}
	return c, nil
}

// validate accepts plain http only towards the machine itself: the token travels in the request.
func (p Publish) validate() []error {
	var problems []error
	u, err := url.Parse(p.URL)
	switch {
	case p.URL == "":
		problems = append(problems, errors.New(`manca "publish.url", l'indirizzo di walt`))
	case err != nil || u.Host == "":
		problems = append(problems, fmt.Errorf(`"publish.url" %q non è un indirizzo valido`, p.URL))
	case u.Scheme == "https":
	case u.Scheme == "http" && (u.Hostname() == "localhost" || net.ParseIP(u.Hostname()).IsLoopback()):
	default:
		problems = append(problems, fmt.Errorf(`"publish.url" %q deve usare https, http solo verso questa macchina (localhost, 127.0.0.1, ::1)`, p.URL))
	}
	if p.Token == "" {
		problems = append(problems, errors.New(`manca "publish.token", il token di pubblicazione di walt`))
	}
	return problems
}
