package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
	_ "time/tzdata"

	"github.com/optionfactory/stan/brief"
	"github.com/optionfactory/stan/calendar"
	"github.com/optionfactory/stan/config"
	"github.com/optionfactory/stan/report"
	"github.com/optionfactory/stan/research"
	"github.com/optionfactory/stan/site"
)

// version is set by the build, from VERSION in the Makefile.
var version = "dev"

const usage = `uso:
  stan report --config FILE [--week AAAA-MM-GG]
      scrive il report della settimana, datato al suo lunedì, con le notizie
      della settimana prima, e lo archivia;
      --week prende un giorno qualsiasi della settimana, senza è quella di oggi;
      con la sezione [publish] pubblica anche il sito dei report su walt
  stan publish --config FILE
      pubblica su walt il sito di tutti i report archiviati, senza chiamare l'API
  stan check --config FILE
      controlla configurazione e brief, senza chiamare l'API
  stan --version
      stampa la versione
`

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	code := run(ctx, os.Args[1:], os.Stdout, os.Stderr)
	stop()
	os.Exit(code)
}

func run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return 1
	}
	switch args[0] {
	case "report":
		return writeReport(ctx, args[1:], stdout, stderr)
	case "publish":
		return publish(ctx, args[1:], stdout, stderr)
	case "check":
		return check(args[1:], stdout, stderr)
	case "--version":
		fmt.Fprintf(stdout, "stan %s\n", version)
		return 0
	default:
		fmt.Fprintf(stderr, "comando sconosciuto %q\n%s", args[0], usage)
		return 1
	}
}

// writeReport runs the whole week: research, synthesis, archive and site. Its exit code
// follows docs/decisions/0010.
func writeReport(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("report", flag.ContinueOnError)
	flags.SetOutput(stderr)
	configPath := flags.String("config", "", "file di configurazione (TOML)")
	week := flags.String("week", "", "un giorno qualsiasi della settimana del report, AAAA-MM-GG (predefinito: oggi)")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 1
	}
	if *configPath == "" || flags.NArg() > 0 {
		fmt.Fprint(stderr, usage)
		return 1
	}
	cfg, err := config.Load(*configPath)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	b, err := brief.Load(cfg.Brief)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	day := calendar.DateOf(time.Now())
	if *week != "" {
		if day, err = calendar.ParseDate(*week); err != nil {
			fmt.Fprintf(stderr, "--week: %v\n", err)
			return 1
		}
	}
	date := calendar.MondayOfWeek(day)

	slog.SetDefault(slog.New(slog.NewTextHandler(stderr, nil)))
	slog.Info("report started", "date", date, "model", cfg.Model, "publish", cfg.Publish != nil)
	// Read before the research, so that an unreadable archive costs no API calls.
	history, err := report.LoadHistory(cfg.Reports, date)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}

	client := research.NewClient(cfg.AnthropicAPIKey)
	researcher := research.New(client, cfg.Model)
	var news []research.NewsResult
	var radar []research.RadarResult
	var wg sync.WaitGroup
	wg.Go(func() { news = researcher.News(ctx, b, date) })
	wg.Go(func() { radar = researcher.Radar(ctx, b, date) })
	wg.Wait()
	failed := 0
	var researchUsage research.Usage
	for _, n := range news {
		researchUsage = researchUsage.Plus(n.Usage)
		if n.Err != nil {
			failed++
		}
	}
	for _, rr := range radar {
		researchUsage = researchUsage.Plus(rr.Usage)
		if rr.Err != nil {
			failed++
		}
	}
	slog.Info("research done", "calls", len(news)+len(radar), "failed", failed, "usage", researchUsage)
	if failed == len(news)+len(radar) {
		fmt.Fprintf(stderr, "nessun report: tutte le %d ricerche sono fallite, la sintesi non avrebbe niente su cui lavorare\n", failed)
		return 1
	}

	r, err := report.Compose(ctx, client, cfg.Model, report.Input{Brief: b, Date: date, News: news, Radar: radar, History: history})
	if err != nil {
		fmt.Fprintf(stderr, "nessun report: %v\n", err)
		return 1
	}
	folder, err := report.Save(cfg.Reports, r)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	htmlPath, err := report.WriteHTML(folder, r)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	slog.Info("report written", "path", htmlPath, "usage", r.Usage)
	fmt.Fprintf(stdout, "Report scritto in %s\n", htmlPath)
	if failed > 0 {
		fmt.Fprintf(stderr, "%d ricerche su %d non riuscite: le elenca la nota in fondo al report\n", failed, len(news)+len(radar))
	}
	if r.BelowMinimum() {
		fmt.Fprintf(stderr, "il report ha solo %d temi validi: la nota in fondo al report dice quali temi sono stati scartati\n", len(r.Themes))
	}

	if cfg.Publish == nil {
		slog.Info("site not published: the configuration has no [publish] section")
		return exitCode(r, failed > 0, false)
	}
	if err := publishSite(ctx, cfg); err != nil {
		slog.Error("site not published", "error", err)
		fmt.Fprintf(stderr, "sito non pubblicato, il report resta in %s: %v\n", htmlPath, err)
		return exitCode(r, failed > 0, true)
	}
	slog.Info("site published", "url", cfg.Publish.URL)
	fmt.Fprintf(stdout, "Sito pubblicato su %s\n", cfg.Publish.URL)
	return exitCode(r, failed > 0, false)
}

// exitCode gives an unpublished site precedence over a partial report: the site is what the
// readers miss.
func exitCode(r report.Report, researchFailed, unpublished bool) int {
	switch {
	case unpublished:
		return 3
	case researchFailed, r.BelowMinimum():
		return 2
	}
	return 0
}

// publish sends walt the site of every archived report: for the first publication, and
// after a change to the pages.
func publish(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("publish", flag.ContinueOnError)
	flags.SetOutput(stderr)
	configPath := flags.String("config", "", "file di configurazione (TOML)")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 1
	}
	if *configPath == "" || flags.NArg() > 0 {
		fmt.Fprint(stderr, usage)
		return 1
	}
	cfg, err := config.Load(*configPath)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	if cfg.Publish == nil {
		fmt.Fprintf(stderr, "la configurazione %s non ha la sezione [publish]: aggiungila per pubblicare il sito\n", *configPath)
		return 1
	}
	if err := publishSite(ctx, cfg); err != nil {
		fmt.Fprintf(stderr, "sito non pubblicato: %v\n", err)
		return 1
	}
	fmt.Fprintf(stdout, "Sito pubblicato su %s\n", cfg.Publish.URL)
	return 0
}

func publishSite(ctx context.Context, cfg config.Config) error {
	files, err := site.Build(cfg.Reports)
	if err != nil {
		return err
	}
	return site.Publish(ctx, *cfg.Publish, files)
}

func check(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("check", flag.ContinueOnError)
	flags.SetOutput(stderr)
	configPath := flags.String("config", "", "file di configurazione (TOML)")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 1
	}
	if *configPath == "" || flags.NArg() > 0 {
		fmt.Fprint(stderr, usage)
		return 1
	}
	cfg, err := config.Load(*configPath)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	b, err := brief.Load(cfg.Brief)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	searches := len(b.News) + len(b.Regulations) + len(b.Discovery)
	fmt.Fprintf(stdout, "Configurazione e brief corretti.\n")
	fmt.Fprintf(stdout, "Brief: %s\n", cfg.Brief)
	fmt.Fprintf(stdout, "Ricerche: %d (%d di notizie, %d di normative, %d per scoprire temi nuovi)\n",
		searches, len(b.News), len(b.Regulations), len(b.Discovery))
	fmt.Fprintf(stdout, "Indicatori delle card: %d\n", len(b.Indicators))
	if cfg.Publish == nil {
		fmt.Fprintln(stdout, "Pubblicazione: non configurata")
	} else {
		fmt.Fprintf(stdout, "Pubblicazione: configurata (%s)\n", cfg.Publish.URL)
	}
	return 0
}
